package repository

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestProfessionalHistorySizesReadCommittedTree(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not allow tabs or newlines in file names")
	}
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "user.email", "test@example.com")
	name := "a\t[*]\nname.txt"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--all")
	runGit(t, dir, "commit", "-m", "first")
	hash := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD"))
	if err := os.WriteFile(filepath.Join(dir, name), []byte("changed worktree"), 0600); err != nil {
		t.Fatal(err)
	}
	s := parityOpenSelectedSession(t, dir)
	got, err := s.CommitFileSizes(t.Context(), hash, []string{name, "missing"})
	if err != nil {
		t.Fatal(err)
	}
	if got[name] != 5 || len(got) != 1 {
		t.Fatalf("sizes = %#v", got)
	}
	if _, err := s.CommitFileSizes(t.Context(), strings.Repeat("0", 40), []string{name}); err == nil {
		t.Fatal("missing commit accepted")
	}
	if _, err := s.CommitFileSizes(t.Context(), "", []string{name}); err == nil {
		t.Fatal("empty commit accepted")
	}
}

func TestProfessionalHistoryCommitTreeReadsSnapshot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not allow tabs or newlines in file names")
	}
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "user.email", "test@example.com")
	name := "nested/a \t[*]\nname.txt"
	if err := os.MkdirAll(filepath.Join(dir, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	for filename, content := range map[string][]byte{
		name:                   []byte("committed\n内容\n"),
		"empty.txt":            {},
		"--leading.txt":        []byte("leading dash"),
		":(glob)*.txt":         []byte("literal magic"),
		"nested/sibling.txt":   []byte("sibling"),
		"binary.dat":           {'a', 0, 'b'},
		"invalid-encoding.dat": {0xff, 0xfe},
	} {
		if err := os.WriteFile(filepath.Join(dir, filename), content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, dir, "add", "--all")
	runGit(t, dir, "commit", "-m", "files")
	first := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD"))
	// A gitlink exercises submodule entries without a network or a checkout.
	runGit(t, dir, "update-index", "--add", "--cacheinfo", "160000,"+first+",sub module")
	runGit(t, dir, "commit", "-m", "add gitlink")
	hash := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD"))
	if err := os.WriteFile(filepath.Join(dir, name), []byte("changed worktree"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("untracked"), 0600); err != nil {
		t.Fatal(err)
	}
	s := parityOpenSelectedSession(t, dir)
	paths, err := s.CommitTreePaths(t.Context(), hash)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(paths)
	want := []string{"--leading.txt", ":(glob)*.txt", "binary.dat", "empty.txt", "invalid-encoding.dat", name, "nested/sibling.txt", "sub module"}
	slices.Sort(want)
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("tree paths = %#v, want %#v", paths, want)
	}
	text, err := s.CommitTreeText(t.Context(), hash, name)
	if err != nil || text != "committed\n内容\n" {
		t.Fatalf("committed text = %q, error %v", text, err)
	}
	if text, err = s.CommitTreeText(t.Context(), hash, "empty.txt"); err != nil || text != "" {
		t.Fatalf("empty text = %q, error %v", text, err)
	}
	for filename, want := range map[string]string{"--leading.txt": "leading dash", ":(glob)*.txt": "literal magic"} {
		if got, err := s.CommitTreeText(t.Context(), hash, filename); err != nil || got != want {
			t.Errorf("literal path %q = %q, error %v", filename, got, err)
		}
	}
	sizes, err := s.CommitFileSizes(t.Context(), hash, []string{name, "sub module"})
	if err != nil || sizes[name] != int64(len("committed\n内容\n")) || len(sizes) != 1 {
		t.Fatalf("tree sizes = %#v, error %v", sizes, err)
	}
	for _, filename := range []string{"binary.dat", "invalid-encoding.dat"} {
		if _, err := s.CommitTreeText(t.Context(), hash, filename); !errors.Is(err, ErrCommitTreeTextBinary) {
			t.Errorf("binary %q: %v", filename, err)
		}
	}
	for _, filename := range []string{"sub module", "nested", "missing", "", "../empty.txt", "/empty.txt", "nested/../empty.txt", "empty.txt\x00bad"} {
		if _, err := s.CommitTreeText(t.Context(), hash, filename); err == nil {
			t.Errorf("accepted non-file or invalid path %q", filename)
		}
	}
	for _, invalid := range []string{"", "HEAD", strings.Repeat("z", 40), strings.Repeat("0", 40), strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD^{tree}"))} {
		if _, err := s.CommitTreePaths(t.Context(), invalid); err == nil {
			t.Errorf("accepted invalid commit %q", invalid)
		}
		if _, err := s.CommitTreeText(t.Context(), invalid, name); err == nil {
			t.Errorf("read text with invalid commit %q", invalid)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.CommitTreePaths(ctx, hash); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled paths: %v", err)
	}
	if _, err := s.CommitTreeText(ctx, hash, name); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled text: %v", err)
	}
}

func TestProfessionalHistoryCommitTreeRejectsOversizedBlob(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "user.email", "test@example.com")
	f, err := os.Create(filepath.Join(dir, "large.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(commitTreeTextLimit + 1); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "large.txt")
	runGit(t, dir, "commit", "-m", "large")
	hash := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD"))
	s := parityOpenSelectedSession(t, dir)
	sizes, err := s.CommitFileSizes(t.Context(), hash, []string{"large.txt"})
	if err != nil || sizes["large.txt"] != commitTreeTextLimit+1 {
		t.Fatalf("committed size = %#v, error %v", sizes, err)
	}
	if _, err := s.CommitTreeText(t.Context(), hash, "large.txt"); !errors.Is(err, ErrCommitTreeTextTooLarge) {
		t.Fatalf("oversized text: %v", err)
	}
}

func TestProfessionalHistoryCommitTreeListingRejectsMalformed(t *testing.T) {
	hash := strings.Repeat("a", 40)
	for _, output := range []string{
		"100644 blob " + hash + " 5\tfile",
		"100644 blob " + hash + " x\tfile\x00",
		"100644 blob bad 5\tfile\x00",
		"040000 tree " + hash + " -\tdirectory\x00",
	} {
		if _, err := parseProfessionalHistoryTree(context.Background(), output); err == nil {
			t.Errorf("accepted malformed listing %q", output)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := parseProfessionalHistoryTree(ctx, ""); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled listing parse: %v", err)
	}
}

func TestProfessionalHistoryCommitTreeWriterBoundsStreaming(t *testing.T) {
	w := &historyTreeTextWriter{limit: 4}
	if _, ok := any(w).(io.ReaderFrom); ok {
		t.Fatal("streaming writer must not expose an unbounded ReadFrom")
	}
	n, err := io.Copy(w, strings.NewReader("abcdef"))
	if n != 4 || !errors.Is(err, ErrCommitTreeTextTooLarge) || w.data.String() != "abcd" {
		t.Fatalf("bounded copy = %d, %q, %v", n, w.data.String(), err)
	}
}

func TestProfessionalHistorySizeListingRejectsTruncation(t *testing.T) {
	if _, err := parseProfessionalHistorySizes("100644 blob deadbeef 5\tfile", map[string]bool{"file": true}); err == nil {
		t.Fatal("accepted truncated listing")
	}
}
