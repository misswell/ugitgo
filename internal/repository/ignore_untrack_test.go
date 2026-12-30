package repository

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestIgnoreUntrackConfirmedScopePreservesFiles(t *testing.T) {
	for _, extension := range []bool{false, true} {
		t.Run(map[bool]string{false: "file", true: "extension"}[extension], func(t *testing.T) {
			dir := newDiffOptionsRepository(t)
			writeDiffOptionsFixture(t, dir, "extra.txt", "untracked")
			writeDiffOptionsFixture(t, dir, "code.txt", "local edit\n")
			s := openHistoryForTest(t, dir)
			p, err := s.PreviewIgnoreUntrack(t.Context(), "code.txt", extension)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"code.txt"}
			if extension {
				want = append(want, "space.txt")
				if !slices.Equal(p.Untracked, []string{"extra.txt"}) {
					t.Fatalf("untracked scope: %q", p.Untracked)
				}
			}
			if !slices.Equal(p.Tracked, want) {
				t.Fatalf("tracked scope: %q", p.Tracked)
			}
			if err = s.ApplyIgnoreUntrack(t.Context(), p); err != nil {
				t.Fatal(err)
			}
			for _, name := range want {
				if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				}
			}
			if got := strings.TrimSpace(gitOutput(t, dir, "ls-files", "--", "code.txt")); got != "" {
				t.Fatalf("still indexed: %q", got)
			}
			other := strings.TrimSpace(gitOutput(t, dir, "ls-files", "--", "space.txt"))
			if (other == "") != extension {
				t.Fatalf("other index entry: %q", other)
			}
		})
	}
}

func TestIgnoreUntrackRejectsStagedAndChangedState(t *testing.T) {
	for _, scenario := range []string{"target staged", "ignore staged", "worktree changed", "index changed", "ignore changed", "symlink"} {
		t.Run(scenario, func(t *testing.T) {
			dir := newDiffOptionsRepository(t)
			s := openHistoryForTest(t, dir)
			if scenario == "target staged" {
				writeDiffOptionsFixture(t, dir, "code.txt", "staged\n")
				runGit(t, dir, "add", "code.txt")
			}
			if scenario == "ignore staged" {
				writeDiffOptionsFixture(t, dir, ".gitignore", "staged\n")
				runGit(t, dir, "add", ".gitignore")
			}
			if scenario == "symlink" {
				if err := os.Symlink("code.txt", filepath.Join(dir, ".gitignore")); err != nil {
					t.Skip(err)
				}
			}
			p, err := s.PreviewIgnoreUntrack(t.Context(), "code.txt", false)
			if scenario == "target staged" || scenario == "ignore staged" || scenario == "symlink" {
				if err == nil {
					t.Fatal("expected refusal")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "worktree changed":
				writeDiffOptionsFixture(t, dir, "code.txt", "changed after preview\n")
			case "index changed":
				writeDiffOptionsFixture(t, dir, "space.txt", "staged\n")
				runGit(t, dir, "add", "space.txt")
			case "ignore changed":
				writeDiffOptionsFixture(t, dir, ".gitignore", "other\n")
			}
			if err = s.ApplyIgnoreUntrack(t.Context(), p); err == nil {
				t.Fatal("expected stale preview refusal")
			}
			if got := strings.TrimSpace(gitOutput(t, dir, "ls-files", "--", "code.txt")); got != "code.txt" {
				t.Fatalf("index changed: %q", got)
			}
		})
	}
}

func TestIgnoreUntrackRollsBackRuleWhenNestedRuleOverrides(t *testing.T) {
	dir := newDiffOptionsRepository(t)
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0755); err != nil {
		t.Fatal(err)
	}
	writeDiffOptionsFixture(t, dir, "nested/a.txt", "a\n")
	writeDiffOptionsFixture(t, dir, "nested/.gitignore", "!a.txt\n")
	runGit(t, dir, "add", "nested/a.txt", "nested/.gitignore")
	runGit(t, dir, "commit", "-m", "nested")
	s := openHistoryForTest(t, dir)
	p, err := s.PreviewIgnoreUntrack(t.Context(), "nested/a.txt", false)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ApplyIgnoreUntrack(t.Context(), p); err == nil {
		t.Fatal("expected nested rule refusal")
	}
	if _, err := os.Lstat(filepath.Join(dir, ".gitignore")); !os.IsNotExist(err) {
		t.Fatalf("ignore rule was not rolled back: %v", err)
	}
	if got := strings.TrimSpace(gitOutput(t, dir, "ls-files", "--", "nested/a.txt")); got != "nested/a.txt" {
		t.Fatalf("index changed: %q", got)
	}
}

func TestIgnoreUntrackRejectsColonPath(t *testing.T) {
	dir := newDiffOptionsRepository(t)
	s := openHistoryForTest(t, dir)
	if _, err := s.PreviewIgnoreUntrack(t.Context(), ":danger.txt", false); err == nil {
		t.Fatal("colon path accepted")
	}
}

func TestIgnoreUntrackPreservesUnrelatedStagedEntries(t *testing.T) {
	for _, extension := range []bool{false, true} {
		t.Run(map[bool]string{false: "file", true: "extension"}[extension], func(t *testing.T) {
			dir := newDiffOptionsRepository(t)
			writeDiffOptionsFixture(t, dir, "README.md", "staged content\n")
			runGit(t, dir, "add", "README.md")
			before := gitOutput(t, dir, "ls-files", "--stage", "--", "README.md")
			s := openHistoryForTest(t, dir)
			plan, err := s.PreviewIgnoreUntrack(t.Context(), "code.txt", extension)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.ApplyIgnoreUntrack(t.Context(), plan); err != nil {
				t.Fatal(err)
			}
			if got := gitOutput(t, dir, "ls-files", "--stage", "--", "README.md"); got != before {
				t.Fatalf("unrelated index entry changed: before %q, after %q", before, got)
			}
			if got := strings.TrimSpace(gitOutput(t, dir, "diff", "--cached", "--name-only", "--", "README.md")); got != "README.md" {
				t.Fatalf("unrelated change no longer staged: %q", got)
			}
		})
	}
}

func TestIgnoreUntrackExtensionRejectsStagedMatchingFile(t *testing.T) {
	dir := newDiffOptionsRepository(t)
	writeDiffOptionsFixture(t, dir, "space.txt", "staged\n")
	runGit(t, dir, "add", "space.txt")
	s := openHistoryForTest(t, dir)
	if _, err := s.PreviewIgnoreUntrack(t.Context(), "code.txt", true); err == nil {
		t.Fatal("expected refusal for staged file within the extension scope")
	}
}

func TestIgnoreUntrackPreparedIndexMustMatchConfirmedPaths(t *testing.T) {
	before := "100644 a 0\t[ab].txt\x00100644 b 0\ta.txt\x00100644 c 0\tkeep.txt\x00"
	after := "100644 b 0\ta.txt\x00100644 c 0\tkeep.txt\x00"
	if !ignoreUntrackIndexMatches(before, after, []string{"[ab].txt"}) {
		t.Fatal("exact removal rejected")
	}
	if ignoreUntrackIndexMatches(before, "100644 c 0\tkeep.txt\x00", []string{"[ab].txt"}) {
		t.Fatal("unconfirmed removal accepted")
	}
	if ignoreUntrackIndexMatches(before, after, []string{"missing.txt"}) {
		t.Fatal("missing confirmed file accepted")
	}
}

func TestIgnoreUntrackRollbackDoesNotOverwriteConcurrentEdit(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, ".gitignore")
	if err := os.WriteFile(name, []byte("another writer\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := replaceIgnoreFile(name, []byte("our rule\n"), true, 0600, []byte("original\n")); err == nil {
		t.Fatal("concurrent edit accepted")
	}
	got, err := os.ReadFile(name)
	if err != nil || string(got) != "another writer\n" {
		t.Fatalf("concurrent content changed: %q %v", got, err)
	}
}
