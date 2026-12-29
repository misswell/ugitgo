package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type submoduleInspectFixture struct {
	parent, checkout, source string
	session                  *gitSession
	childHash, parentHash    string
}

func newSubmoduleInspectFixture(t *testing.T) submoduleInspectFixture {
	t.Helper()
	// The only transport used by this fixture is a path on this machine.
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
	if err := os.WriteFile(filepath.Join(source, "tracked.txt"), []byte("initial\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, source, "add", "tracked.txt")
	runGit(t, source, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgSign=false", "commit", "-m", "submodule initial")
	childHash := strings.TrimSpace(gitOutput(t, source, "rev-parse", "HEAD"))
	runGit(t, parent, "-c", "protocol.file.allow=always", "submodule", "add", "-b", "main", "--", source, "modules/lib")
	runGit(t, parent, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgSign=false", "commit", "-m", "parent initial")
	parentHash := strings.TrimSpace(gitOutput(t, parent, "rev-parse", "HEAD"))
	opened, err := (Opener{}).Open(context.Background(), parent)
	if err != nil {
		t.Fatal(err)
	}
	session, ok := opened.(*gitSession)
	if !ok {
		t.Fatal("local Git session lacks submodule inspection")
	}
	t.Cleanup(func() { _ = session.Close() })
	return submoduleInspectFixture{parent: parent, source: source, checkout: filepath.Join(parent, "modules", "lib"), session: session, childHash: childHash, parentHash: parentHash}
}

func (f submoduleInspectFixture) inspect(t *testing.T) SubmoduleInspection {
	t.Helper()
	result, err := f.session.InspectSubmodule(context.Background(), "modules/lib")
	if err != nil {
		t.Fatalf("inspect configured submodule: %v", err)
	}
	return result
}

func TestInspectSubmoduleSyncAndDirty(t *testing.T) {
	f := newSubmoduleInspectFixture(t)
	clean := f.inspect(t)
	if !clean.Initialized || !clean.SyncKnown || !clean.InSync || clean.Branch != "main" || clean.Hash != f.childHash || clean.Subject != "submodule initial" || clean.Date.IsZero() || clean.Date.After(time.Now().Add(time.Minute)) {
		t.Fatalf("clean submodule = %+v", clean)
	}
	if err := os.WriteFile(filepath.Join(f.checkout, "tracked.txt"), []byte("changed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dirty := f.inspect(t)
	if !dirty.Initialized || !dirty.SyncKnown || dirty.InSync || dirty.Hash != f.childHash {
		t.Fatalf("dirty submodule = %+v", dirty)
	}
	runGit(t, f.checkout, "add", "tracked.txt")
	staged := f.inspect(t)
	if !staged.SyncKnown || staged.InSync {
		t.Fatalf("staged change was not treated as dirty: %+v", staged)
	}
	runGit(t, f.checkout, "restore", "--staged", "--", "tracked.txt")
	runGit(t, f.checkout, "restore", "--", "tracked.txt")
	if err := os.WriteFile(filepath.Join(f.checkout, "untracked.txt"), []byte("new\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	untracked := f.inspect(t)
	if !untracked.SyncKnown || untracked.InSync {
		t.Fatalf("untracked file was not treated as dirty: %+v", untracked)
	}
	if err := os.Remove(filepath.Join(f.checkout, "untracked.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.checkout, "tracked.txt"), []byte("new commit\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, f.checkout, "add", "tracked.txt")
	runGit(t, f.checkout, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgSign=false", "commit", "-m", "different submodule head")
	moved := f.inspect(t)
	if !moved.Initialized || !moved.SyncKnown || moved.InSync || moved.Hash == f.childHash || moved.Subject != "different submodule head" {
		t.Fatalf("moved HEAD = %+v", moved)
	}
}

func TestInspectSubmoduleBranchMayBeUnset(t *testing.T) {
	f := newSubmoduleInspectFixture(t)
	runGit(t, f.parent, "config", "--file", ".gitmodules", "--unset", "submodule.modules/lib.branch")
	result := f.inspect(t)
	if result.Branch != "" || !result.Initialized || !result.SyncKnown || !result.InSync {
		t.Fatalf("submodule without a configured branch = %+v", result)
	}
}

func TestInspectSubmoduleUninitializedNeverReadsParentHead(t *testing.T) {
	f := newSubmoduleInspectFixture(t)
	runGit(t, f.parent, "submodule", "deinit", "--force", "--", "modules/lib")
	result := f.inspect(t)
	if result.Initialized || result.SyncKnown || result.InSync || result.Hash != "" || result.Subject != "" || !result.Date.IsZero() || result.Branch != "main" {
		t.Fatalf("uninitialized submodule = %+v, parent HEAD %s", result, f.parentHash)
	}
}

func TestInspectSubmoduleUnknownWithoutGitlink(t *testing.T) {
	f := newSubmoduleInspectFixture(t)
	runGit(t, f.parent, "update-index", "--force-remove", "--", "modules/lib")
	result := f.inspect(t)
	if !result.Initialized || result.Hash != f.childHash || result.SyncKnown || result.InSync {
		t.Fatalf("submodule without a gitlink = %+v", result)
	}
}

func TestInspectSubmoduleRejectsUnsafeAndUnconfiguredPaths(t *testing.T) {
	f := newSubmoduleInspectFixture(t)
	for _, name := range []string{"", ".", "../source", "/tmp/elsewhere", ".git", "modules/../lib", "modules/missing", "modules\\lib"} {
		result, err := f.session.InspectSubmodule(context.Background(), name)
		if err == nil || result.Hash != "" {
			t.Fatalf("unsafe or unconfigured path %q returned %+v, %v", name, result, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.session.InspectSubmodule(ctx, "modules/lib"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled inspection returned %v", err)
	}
}

func TestInspectSubmoduleRejectsSymlinksAndParentGitdir(t *testing.T) {
	for _, scenario := range []string{"worktree symlink", "gitfile symlink", "gitmodules symlink", "parent gitdir", "non-git directory", "object symlink"} {
		t.Run(scenario, func(t *testing.T) {
			f := newSubmoduleInspectFixture(t)
			marker := filepath.Join(f.checkout, ".git")
			switch scenario {
			case "worktree symlink":
				if err := os.RemoveAll(f.checkout); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(f.source, f.checkout); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			case "gitfile symlink":
				if err := os.Remove(marker); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(f.parent, ".git"), marker); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			case "gitmodules symlink":
				modules := filepath.Join(f.parent, ".gitmodules")
				original := filepath.Join(f.parent, "original-gitmodules")
				if err := os.Rename(modules, original); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(original, modules); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			case "parent gitdir":
				if err := os.WriteFile(marker, []byte("gitdir: ../../.git\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			case "non-git directory":
				if err := os.Remove(marker); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(marker, 0o700); err != nil {
					t.Fatal(err)
				}
			case "object symlink":
				gitDir := filepath.Join(f.parent, ".git", "modules", "modules", "lib")
				if err := os.Symlink(f.source, filepath.Join(gitDir, "objects", "unsafe-link")); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			}
			result, err := f.session.InspectSubmodule(context.Background(), "modules/lib")
			if err == nil || result.Hash != "" || result.Hash == f.parentHash {
				t.Fatalf("unsafe checkout returned %+v, %v", result, err)
			}
		})
	}
}

func TestInspectSubmoduleWithNestedGitlinkIsUnknown(t *testing.T) {
	f := newSubmoduleInspectFixture(t)
	runGit(t, f.checkout, "-c", "protocol.file.allow=always", "submodule", "add", "--", f.source, "nested/library")
	result := f.inspect(t)
	if !result.Initialized || result.Hash != f.childHash || result.SyncKnown || result.InSync {
		t.Fatalf("nested submodule status should be unknown: %+v", result)
	}
}

func TestInspectSubmoduleDoesNotRunExternalFilter(t *testing.T) {
	f := newSubmoduleInspectFixture(t)
	runGit(t, f.checkout, "config", "filter.inspect.clean", "sh -c 'touch FILTER_RAN; cat'")
	if err := os.WriteFile(filepath.Join(f.checkout, ".gitattributes"), []byte("tracked.txt filter=inspect\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.checkout, "tracked.txt"), []byte("changed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := f.inspect(t)
	if !result.Initialized || result.Hash != f.childHash || result.SyncKnown {
		t.Fatalf("filtered checkout should have unknown sync state: %+v", result)
	}
	if _, err := os.Lstat(filepath.Join(f.checkout, "FILTER_RAN")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("external filter was executed or could not be checked: %v", err)
	}
}
