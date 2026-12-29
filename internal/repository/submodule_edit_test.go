package repository

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type submoduleEditFixtureState struct {
	parent, checkout, source string
	session                  *gitSession
	childHash                string
}

func submoduleEditFixture(t *testing.T) (submoduleEditFixtureState, SubmoduleEdit) {
	t.Helper()
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
	base := t.TempDir()
	parent, source := filepath.Join(base, "parent"), filepath.Join(base, "source")
	for _, dir := range []string{parent, source} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		runGit(t, dir, "init", "--initial-branch=main")
	}
	if err := os.WriteFile(filepath.Join(source, "tracked.txt"), []byte("submodule\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, source, "add", "tracked.txt")
	runGit(t, source, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgSign=false", "commit", "-m", "submodule initial")
	childHash := strings.TrimSpace(gitOutput(t, source, "rev-parse", "HEAD"))
	runGit(t, parent, "-c", "protocol.file.allow=always", "submodule", "add", "--", source, "packages/Widget")
	for _, name := range []string{"README", "other.txt"} {
		if err := os.WriteFile(filepath.Join(parent, name), []byte("original "+name+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, parent, "add", ".gitmodules", "README", "other.txt")
	runGit(t, parent, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgSign=false", "commit", "-m", "prepare edit fixture")
	opened, err := (Opener{}).Open(context.Background(), parent)
	if err != nil {
		t.Fatal(err)
	}
	session, ok := opened.(*gitSession)
	if !ok {
		t.Fatal("local Git session lacks submodule editing")
	}
	t.Cleanup(func() { _ = session.Close() })
	f := submoduleEditFixtureState{parent: parent, checkout: filepath.Join(parent, "packages", "Widget"), source: source, session: session, childHash: childHash}
	url := strings.TrimSpace(gitOutput(t, parent, "config", "--file", ".gitmodules", "--get", "submodule.packages/Widget.url"))
	return f, SubmoduleEdit{Path: "packages/Widget", URL: RedactSecrets(url), NewPath: "packages/WidgetDemo", NewURL: RedactSecrets(url), NewBranch: "main"}
}

func TestEditSubmoduleMovesAndStagesOnlyRequestedPaths(t *testing.T) {
	f, edit := submoduleEditFixture(t)
	if err := os.WriteFile(filepath.Join(f.parent, "README"), []byte("already staged\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, f.parent, "add", "README")
	if err := os.WriteFile(filepath.Join(f.parent, "other.txt"), []byte("unstaged work\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.parent, "untracked.txt"), []byte("untracked work\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	readmeIndex := gitOutput(t, f.parent, "ls-files", "--stage", "--", "README")
	otherDiff := gitOutput(t, f.parent, "diff", "--", "other.txt")
	urlBefore := gitOutput(t, f.parent, "config", "--file", ".gitmodules", "--get", "submodule.packages/Widget.url")
	if err := f.session.EditSubmodule(context.Background(), edit); err != nil {
		t.Fatalf("edit submodule: %v", err)
	}
	if _, err := os.Lstat(f.checkout); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old checkout still exists: %v", err)
	}
	if info, err := os.Lstat(filepath.Join(f.parent, "packages", "WidgetDemo")); err != nil || !info.IsDir() {
		t.Fatalf("renamed checkout is missing: %v", err)
	}
	if got := gitOutput(t, f.parent, "ls-files", "--stage", "--", "packages/Widget"); got != "" {
		t.Fatalf("old gitlink remains indexed: %q", got)
	}
	if got := gitOutput(t, f.parent, "ls-files", "--stage", "--", "packages/WidgetDemo"); !strings.Contains(got, "160000 "+f.childHash+" 0\tpackages/WidgetDemo") {
		t.Fatalf("renamed gitlink = %q", got)
	}
	if got := strings.TrimSpace(gitOutput(t, f.parent, "config", "--blob=:.gitmodules", "--get", "submodule.packages/Widget.path")); got != "packages/WidgetDemo" {
		t.Fatalf("staged submodule path = %q", got)
	}
	runGitExpectFailure(t, f.parent, "config", "--blob=:.gitmodules", "--get", "submodule.packages/Widget.branch")
	if got := strings.TrimSpace(gitOutput(t, f.parent, "config", "--file", ".gitmodules", "--get", "submodule.packages/Widget.branch")); got != "main" {
		t.Fatalf("working-tree branch = %q", got)
	}
	if got := gitOutput(t, f.parent, "config", "--file", ".gitmodules", "--get", "submodule.packages/Widget.url"); got != urlBefore {
		t.Fatal("an unchanged URL was rewritten")
	}
	if got := gitOutput(t, f.parent, "ls-files", "--stage", "--", "README"); got != readmeIndex {
		t.Fatal("the pre-existing README index entry changed")
	}
	if got := gitOutput(t, f.parent, "diff", "--", "other.txt"); got != otherDiff {
		t.Fatal("unrelated unstaged work changed")
	}
	if data, err := os.ReadFile(filepath.Join(f.parent, "untracked.txt")); err != nil || string(data) != "untracked work\n" {
		t.Fatalf("untracked work changed: %q, %v", data, err)
	}
}

func TestEditSubmoduleRejectsStaleUnsafeOrDirtyInputs(t *testing.T) {
	for _, scenario := range []string{"stale path", "stale URL", "stale branch", "traversal", "other parent", "bad branch", "credential URL", "existing destination", "destination symlink", "indexed destination", "configured destination", "unstaged modules", "staged modules", "ambiguous path", "index lock", "modules lock", "gitfile symlink", "fake metadata", "uninitialized"} {
		t.Run(scenario, func(t *testing.T) {
			f, edit := submoduleEditFixture(t)
			switch scenario {
			case "stale path":
				edit.Path = "packages/missing"
			case "stale URL":
				edit.URL = "old-address"
			case "stale branch":
				edit.Branch = "old-branch"
			case "traversal":
				edit.NewPath = "../outside"
			case "other parent":
				edit.NewPath = "elsewhere/new"
			case "bad branch":
				edit.NewBranch = "not a branch"
			case "credential URL":
				edit.NewURL = "https://user:" + "fixture-value" + "@example.invalid/repo"
			case "existing destination":
				if err := os.WriteFile(filepath.Join(f.parent, "packages", "WidgetDemo"), []byte("keep"), 0o600); err != nil {
					t.Fatal(err)
				}
			case "destination symlink":
				if err := os.Symlink(f.source, filepath.Join(f.parent, "packages", "WidgetDemo")); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			case "indexed destination":
				name := filepath.Join(f.parent, "packages", "WidgetDemo")
				if err := os.WriteFile(name, []byte("staged"), 0o600); err != nil {
					t.Fatal(err)
				}
				runGit(t, f.parent, "add", "packages/WidgetDemo")
				if err := os.Remove(name); err != nil {
					t.Fatal(err)
				}
			case "configured destination":
				runGit(t, f.parent, "config", "--file", ".gitmodules", "submodule.other.path", "packages/WidgetDemo")
				runGit(t, f.parent, "config", "--file", ".gitmodules", "submodule.other.url", f.source)
				runGit(t, f.parent, "add", ".gitmodules")
				runGit(t, f.parent, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgSign=false", "commit", "-m", "configure another path")
			case "unstaged modules", "staged modules":
				file, err := os.OpenFile(filepath.Join(f.parent, ".gitmodules"), os.O_APPEND|os.O_WRONLY, 0)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := file.WriteString("# existing change\n"); err != nil {
					t.Fatal(err)
				}
				if err := file.Close(); err != nil {
					t.Fatal(err)
				}
				if scenario == "staged modules" {
					runGit(t, f.parent, "add", ".gitmodules")
				}
			case "ambiguous path":
				runGit(t, f.parent, "config", "--file", ".gitmodules", "--add", "submodule.other.path", "packages/Widget")
			case "index lock", "modules lock":
				name := filepath.Join(f.parent, ".git", "index.lock")
				if scenario == "modules lock" {
					name = filepath.Join(f.parent, ".gitmodules.lock")
				}
				if err := os.WriteFile(name, []byte("keep"), 0o600); err != nil {
					t.Fatal(err)
				}
			case "gitfile symlink":
				marker := filepath.Join(f.checkout, ".git")
				if err := os.Remove(marker); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(f.parent, ".git"), marker); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			case "fake metadata":
				if err := os.WriteFile(filepath.Join(f.checkout, ".git"), []byte("gitdir: ../../.git\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			case "uninitialized":
				runGit(t, f.parent, "submodule", "deinit", "--force", "--", "packages/Widget")
			}
			modulesBefore, err := os.ReadFile(filepath.Join(f.parent, ".gitmodules"))
			if err != nil {
				t.Fatal(err)
			}
			indexBefore, err := os.ReadFile(filepath.Join(f.parent, ".git", "index"))
			if err != nil {
				t.Fatal(err)
			}
			err = f.session.EditSubmodule(context.Background(), edit)
			if err == nil || strings.Contains(err.Error(), "fixture-value") {
				t.Fatalf("invalid edit returned %v", err)
			}
			modulesAfter, readErr := os.ReadFile(filepath.Join(f.parent, ".gitmodules"))
			indexAfter, indexErr := os.ReadFile(filepath.Join(f.parent, ".git", "index"))
			if readErr != nil || indexErr != nil || !bytes.Equal(modulesBefore, modulesAfter) || !bytes.Equal(indexBefore, indexAfter) {
				t.Fatal("rejected edit changed .gitmodules or the index")
			}
		})
	}
}

func TestEditSubmoduleBranchOnlyDoesNotRewriteURLConfig(t *testing.T) {
	f, edit := submoduleEditFixture(t)
	edit.NewPath = edit.Path
	config := filepath.Join(f.parent, ".git", "config")
	before, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.session.EditSubmodule(context.Background(), edit); err != nil {
		t.Fatalf("edit branch: %v", err)
	}
	after, err := os.ReadFile(config)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("branch-only edit rewrote the repository URL configuration")
	}
	if got := strings.TrimSpace(gitOutput(t, f.parent, "config", "--file", ".gitmodules", "--get", "submodule.packages/Widget.branch")); got != "main" {
		t.Fatalf("branch = %q", got)
	}
}

func TestEditSubmoduleRejectsConflictedGitmodules(t *testing.T) {
	f, edit := submoduleEditFixture(t)
	oid := strings.TrimSpace(gitOutput(t, f.parent, "rev-parse", "HEAD:.gitmodules"))
	runGit(t, f.parent, "update-index", "--force-remove", "--", ".gitmodules")
	cmd := exec.Command("git", "-C", f.parent, "update-index", "--index-info")
	cmd.Stdin = strings.NewReader("100644 " + oid + " 1\t.gitmodules\n100644 " + oid + " 2\t.gitmodules\n100644 " + oid + " 3\t.gitmodules\n")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("prepare conflicted index: %v: %s", err, output)
	}
	indexBefore, err := os.ReadFile(filepath.Join(f.parent, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.session.EditSubmodule(context.Background(), edit); err == nil {
		t.Fatal("edit accepted a conflicted .gitmodules")
	}
	indexAfter, err := os.ReadFile(filepath.Join(f.parent, ".git", "index"))
	if err != nil || !bytes.Equal(indexBefore, indexAfter) {
		t.Fatal("rejected edit changed the conflicted index")
	}
}

func TestEditSubmoduleCancelledAndNoopDoNotWrite(t *testing.T) {
	f, edit := submoduleEditFixture(t)
	modulesBefore, err := os.ReadFile(filepath.Join(f.parent, ".gitmodules"))
	if err != nil {
		t.Fatal(err)
	}
	indexBefore, err := os.ReadFile(filepath.Join(f.parent, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := f.session.EditSubmodule(ctx, edit); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled edit returned %v", err)
	}
	edit.NewPath, edit.NewBranch = edit.Path, edit.Branch
	if err := f.session.EditSubmodule(context.Background(), edit); err != nil {
		t.Fatalf("unchanged edit failed: %v", err)
	}
	modulesAfter, _ := os.ReadFile(filepath.Join(f.parent, ".gitmodules"))
	indexAfter, _ := os.ReadFile(filepath.Join(f.parent, ".git", "index"))
	if !bytes.Equal(modulesBefore, modulesAfter) || !bytes.Equal(indexBefore, indexAfter) {
		t.Fatal("cancelled or unchanged edit wrote repository data")
	}
}

func TestEditSubmoduleRejectsCredentialBearingConfiguration(t *testing.T) {
	f, edit := submoduleEditFixture(t)
	const unsafeURL = "https://user:" + "fixture-value" + "@example.invalid/repo"
	runGit(t, f.parent, "config", "--file", ".gitmodules", "submodule.packages/Widget.url", unsafeURL)
	runGit(t, f.parent, "add", ".gitmodules")
	runGit(t, f.parent, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgSign=false", "commit", "-m", "credential fixture")
	edit.URL, edit.NewURL = RedactSecrets(unsafeURL), RedactSecrets(unsafeURL)
	before, _ := os.ReadFile(filepath.Join(f.parent, ".gitmodules"))
	err := f.session.EditSubmodule(context.Background(), edit)
	if err == nil || strings.Contains(err.Error(), "fixture-value") {
		t.Fatalf("credential-bearing configuration returned %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(f.parent, ".gitmodules"))
	if !bytes.Equal(before, after) {
		t.Fatal("credential-bearing configuration was rewritten")
	}
}

func TestEditSubmoduleRejectsCredentialsInGitConfigBeforeMove(t *testing.T) {
	f, edit := submoduleEditFixture(t)
	unsafeURL := "https://user:" + "fixture-value" + "@example.invalid/repo"
	runGit(t, f.checkout, "remote", "set-url", "origin", unsafeURL)
	config := filepath.Join(f.parent, ".git", "modules", "packages", "Widget", "config")
	before, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	err = f.session.EditSubmodule(context.Background(), edit)
	if err == nil || strings.Contains(err.Error(), "fixture-value") {
		t.Fatalf("credential-bearing Git config returned %v", err)
	}
	after, err := os.ReadFile(config)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("credential-bearing Git configuration was rewritten")
	}
	if info, err := os.Lstat(f.checkout); err != nil || !info.IsDir() {
		t.Fatal("rejected edit moved the submodule")
	}
}

func TestEditSubmoduleUpdatesURLAndClearsBranch(t *testing.T) {
	f, edit := submoduleEditFixture(t)
	runGit(t, f.parent, "config", "--file", ".gitmodules", "submodule.packages/Widget.branch", "main")
	runGit(t, f.parent, "add", ".gitmodules")
	runGit(t, f.parent, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgSign=false", "commit", "-m", "prepare tracked branch")
	edit.Branch, edit.NewBranch = "main", ""
	edit.NewPath, edit.NewURL = edit.Path, "https://example.invalid/new-repository"
	indexBefore, err := os.ReadFile(filepath.Join(f.parent, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.session.EditSubmodule(context.Background(), edit); err != nil {
		t.Fatalf("edit URL and branch: %v", err)
	}
	if got := strings.TrimSpace(gitOutput(t, f.parent, "config", "--file", ".gitmodules", "--get", "submodule.packages/Widget.url")); got != edit.NewURL {
		t.Fatalf("working-tree URL = %q", got)
	}
	if got := strings.TrimSpace(gitOutput(t, f.parent, "config", "--get", "submodule.packages/Widget.url")); got != edit.NewURL {
		t.Fatalf("local submodule URL = %q", got)
	}
	runGitExpectFailure(t, f.parent, "config", "--file", ".gitmodules", "--get", "submodule.packages/Widget.branch")
	if got := strings.TrimSpace(gitOutput(t, f.checkout, "rev-parse", "HEAD")); got != f.childHash {
		t.Fatal("editing settings checked out another commit")
	}
	indexAfter, err := os.ReadFile(filepath.Join(f.parent, ".git", "index"))
	if err != nil || !bytes.Equal(indexBefore, indexAfter) {
		t.Fatal("URL/branch-only edit changed the index")
	}
}

func TestEditSubmoduleAllowsDotBranch(t *testing.T) {
	f, edit := submoduleEditFixture(t)
	edit.NewPath = edit.Path
	edit.NewBranch = "."
	if err := f.session.EditSubmodule(context.Background(), edit); err != nil {
		t.Fatalf("edit dot branch: %v", err)
	}
	if got := strings.TrimSpace(gitOutput(t, f.parent, "config", "--file", ".gitmodules", "--get", "submodule.packages/Widget.branch")); got != "." {
		t.Fatalf("branch = %q", got)
	}
}

func TestEditSubmoduleTreatsDestinationAsLiteral(t *testing.T) {
	f, edit := submoduleEditFixture(t)
	runGit(t, f.parent, "-c", "protocol.file.allow=always", "submodule", "add", "--", f.source, "packages/Widget1")
	runGit(t, f.parent, "add", ".gitmodules", "packages/Widget1")
	runGit(t, f.parent, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgSign=false", "commit", "-m", "add unrelated submodule")
	runGit(t, f.parent, "config", "submodule.packages/Widget1.url", "https://example.invalid/keep-parent")
	other := filepath.Join(f.parent, "packages", "Widget1")
	runGit(t, other, "config", "remote.origin.url", "https://example.invalid/keep-child")
	edit.NewPath = "packages/Widget[1]"
	edit.NewURL = "https://example.invalid/changed"
	edit.NewBranch = edit.Branch
	if err := f.session.EditSubmodule(context.Background(), edit); err != nil {
		t.Fatalf("edit literal path: %v", err)
	}
	if got := strings.TrimSpace(gitOutput(t, f.parent, "config", "--get", "submodule.packages/Widget1.url")); got != "https://example.invalid/keep-parent" {
		t.Fatalf("unrelated parent URL changed: %q", got)
	}
	if got := strings.TrimSpace(gitOutput(t, other, "config", "--get", "remote.origin.url")); got != "https://example.invalid/keep-child" {
		t.Fatalf("unrelated checkout URL changed: %q", got)
	}
	if info, err := os.Lstat(filepath.Join(f.parent, "packages", "Widget[1]")); err != nil || !info.IsDir() {
		t.Fatalf("literal destination missing: %v", err)
	}
}
