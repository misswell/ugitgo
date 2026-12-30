package repository

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func professionalLFSTestRepo(t *testing.T) (string, *gitSession) {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "LFS test")
	runGit(t, dir, "config", "user.email", "test@example.invalid")
	if err := os.WriteFile(filepath.Join(dir, "asset.bin"), []byte("original content"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitattributes"), []byte("# existing rules\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.txt"), []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--", "asset.bin", ".gitattributes", "other.txt")
	runGit(t, dir, "commit", "-qm", "initial")
	return dir, openHistoryForTest(t, dir)
}

func TestProfessionalLFSLiteralPath(t *testing.T) {
	for _, name := range []string{"asset.bin", "sub/a-b_1.dat", "-leading"} {
		if !professionalLFSLiteralPath(name) {
			t.Errorf("rejected %q", name)
		}
	}
	for _, name := range []string{"", "../secret", "/tmp/a", "a/../b", "a/*", "[x]", "a b", "a\\b", ".git/config", "a\nfile", ".gitattributes", "sub/.gitattributes"} {
		if professionalLFSLiteralPath(name) {
			t.Errorf("accepted unsafe path %q", name)
		}
	}
}

func TestProfessionalLFSTrackingPreservesIndexAndUserFiles(t *testing.T) {
	if _, err := exec.LookPath("git-lfs"); err != nil {
		t.Skip("git-lfs is unavailable")
	}
	dir, session := professionalLFSTestRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "other.txt"), []byte("staged user's work"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--", "other.txt")
	before := gitOutput(t, dir, "diff", "--cached", "--binary")
	if err := session.ProfessionalLFSTrack(t.Context(), "asset.bin", true); err != nil {
		t.Fatal(err)
	}
	if got := gitOutput(t, dir, "diff", "--cached", "--binary"); got != before {
		t.Fatal("tracking changed the index")
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "asset.bin")); string(got) != "original content" {
		t.Fatal("tracking changed the file content")
	}
	attrs, _ := os.ReadFile(filepath.Join(dir, ".gitattributes"))
	if !strings.Contains(string(attrs), "asset.bin filter=lfs diff=lfs merge=lfs -text") {
		t.Fatalf("missing exact LFS rule: %s", attrs)
	}
	// A second operation must not overwrite the first operation's unstaged rule.
	if err := session.ProfessionalLFSTrack(t.Context(), "asset.bin", false); err == nil {
		t.Fatal("changed dirty .gitattributes")
	}
	if got, _ := os.ReadFile(filepath.Join(dir, ".gitattributes")); string(got) != string(attrs) {
		t.Fatal("dirty attributes were modified")
	}
	if got := gitOutput(t, dir, "diff", "--cached", "--binary"); got != before {
		t.Fatal("refused untrack changed the index")
	}
}

func TestProfessionalLFSUntrackRequiresUniqueExactRule(t *testing.T) {
	if _, err := exec.LookPath("git-lfs"); err != nil {
		t.Skip("git-lfs is unavailable")
	}
	dir, session := professionalLFSTestRepo(t)
	attrs := filepath.Join(dir, ".gitattributes")
	if err := os.WriteFile(attrs, []byte("*.bin filter=lfs diff=lfs merge=lfs -text\n"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--", ".gitattributes")
	runGit(t, dir, "commit", "-qm", "broad rule")
	if err := session.ProfessionalLFSTrack(t.Context(), "asset.bin", false); err == nil {
		t.Fatal("removed a broad rule")
	}
	if err := os.WriteFile(attrs, []byte("asset.bin filter=lfs diff=lfs merge=lfs -text\n"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--", ".gitattributes")
	runGit(t, dir, "commit", "-qm", "exact rule")
	if err := os.WriteFile(attrs, []byte("asset.bin filter=lfs diff=lfs merge=lfs -text\nasset.bin custom=value\n"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--", ".gitattributes")
	runGit(t, dir, "commit", "-qm", "same-file attributes")
	if err := session.ProfessionalLFSTrack(t.Context(), "asset.bin", false); err == nil {
		t.Fatal("removed a rule alongside other same-file attributes")
	}
	if data, _ := os.ReadFile(attrs); !strings.Contains(string(data), "custom=value") {
		t.Fatal("lost unrelated same-file attributes")
	}
	if err := os.WriteFile(attrs, []byte("asset.bin filter=lfs diff=lfs merge=lfs -text\n"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--", ".gitattributes")
	runGit(t, dir, "commit", "-qm", "restore exact rule")
	before := gitOutput(t, dir, "diff", "--cached", "--binary")
	if err := session.ProfessionalLFSTrack(t.Context(), "asset.bin", false); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(attrs)
	if strings.Contains(string(data), "asset.bin filter=lfs") {
		t.Fatalf("exact rule remains: %s", data)
	}
	if got := gitOutput(t, dir, "diff", "--cached", "--binary"); got != before {
		t.Fatal("untrack changed the index")
	}
}

func TestProfessionalLFSLockDoesNotForceAndRequiresRemote(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell stub")
	}
	dir, session := professionalLFSTestRepo(t)
	bin := t.TempDir()
	log := filepath.Join(t.TempDir(), "args")
	program := "#!/bin/sh\ncase \"$1\" in lock|unlock) ;; *) exit 91 ;; esac\nprintf '%s\\n' \"$@\" >> \"$LFS_TEST_LOG\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git-lfs"), []byte(program), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LFS_TEST_LOG", log)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	// Git normally searches its own exec-path before PATH. Force dispatch to
	// the stub even on machines that have a real git-lfs installed.
	t.Setenv("GIT_EXEC_PATH", bin)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	if err := session.ProfessionalLFSLock(t.Context(), "asset.bin", "", false); err == nil {
		t.Fatal("allowed a missing remote")
	}
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Fatal("invoked LFS without a remote")
	}
	runGit(t, dir, "remote", "add", "origin", filepath.Join(t.TempDir(), "offline-remote"))
	if err := session.ProfessionalLFSLock(t.Context(), "asset.bin", "origin", false); err != nil {
		t.Fatal(err)
	}
	if err := session.ProfessionalLFSLock(t.Context(), "asset.bin", "origin", true); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "--force") || !strings.Contains(string(data), "lock\n--remote=origin\n--\nasset.bin") || !strings.Contains(string(data), "unlock\n--remote=origin\n--\nasset.bin") {
		t.Fatalf("wrong LFS commands: %q", data)
	}
}

func TestProfessionalLFSMissingToolDoesNotChangeWorktree(t *testing.T) {
	dir, session := professionalLFSTestRepo(t)
	before, err := os.ReadFile(filepath.Join(dir, ".gitattributes"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if err := session.ProfessionalLFSTrack(t.Context(), "asset.bin", true); err == nil {
		t.Fatal("tracking succeeded without git-lfs")
	}
	if err := session.ProfessionalLFSLock(t.Context(), "asset.bin", "origin", false); err == nil {
		t.Fatal("lock succeeded without git-lfs")
	}
	after, err := os.ReadFile(filepath.Join(dir, ".gitattributes"))
	if err != nil || string(after) != string(before) {
		t.Fatal("missing tool changed attributes")
	}
}

func TestProfessionalLFSProtectsDirtyOrSymlinkedAttributes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell stub and symlink")
	}
	dir, session := professionalLFSTestRepo(t)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git-lfs"), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	attrs := filepath.Join(dir, ".gitattributes")
	runGit(t, dir, "update-index", "--assume-unchanged", "--", ".gitattributes")
	hidden := []byte("# hidden user changes\n")
	if err := os.WriteFile(attrs, hidden, 0600); err != nil {
		t.Fatal(err)
	}
	if err := session.ProfessionalLFSTrack(t.Context(), "asset.bin", true); err == nil {
		t.Fatal("accepted assume-unchanged user edits")
	}
	if data, err := os.ReadFile(attrs); err != nil || string(data) != string(hidden) {
		t.Fatal("overwrote hidden user edits")
	}
	runGit(t, dir, "update-index", "--no-assume-unchanged", "--", ".gitattributes")
	changed := []byte("# staged user's attributes\n")
	if err := os.WriteFile(attrs, changed, 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--", ".gitattributes")
	before := gitOutput(t, dir, "diff", "--cached", "--binary")
	if err := session.ProfessionalLFSTrack(t.Context(), "asset.bin", true); err == nil {
		t.Fatal("accepted staged attributes")
	}
	if got := gitOutput(t, dir, "diff", "--cached", "--binary"); got != before {
		t.Fatal("changed staged attributes")
	}
	if data, err := os.ReadFile(attrs); err != nil || string(data) != string(changed) {
		t.Fatal("changed user's attributes")
	}
	runGit(t, dir, "reset", "-q", "HEAD", "--", ".gitattributes")
	if err := os.Remove(attrs); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "other.txt")
	if err := os.Symlink(target, attrs); err != nil {
		t.Fatal(err)
	}
	if err := session.ProfessionalLFSTrack(t.Context(), "asset.bin", true); err == nil {
		t.Fatal("accepted a symlinked attributes file")
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "original" {
		t.Fatal("changed symlink target")
	}
}
