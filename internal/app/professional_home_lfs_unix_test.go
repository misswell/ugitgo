//go:build unix

package app

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfessionalLFSMissingLeavesNoTarget(t *testing.T) {
	parent := professionalSafeTestDir(t)
	t.Setenv("PATH", parent)
	target := filepath.Join(parent, "new")
	files, err := professionalCreationFiles(false, "Unity", "Unity")
	if err != nil {
		t.Fatal(err)
	}
	started, cleanup, err := professionalCreateLFSRepository(context.Background(), target, files)
	defer cleanup(false)
	if started || !errors.Is(err, professionalCreationProblem(professionalLFSMissing)) {
		t.Fatalf("missing git-lfs was not reported: %v", err)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Fatal("created a target before verifying git-lfs")
	}
}

func TestProfessionalLFSExclusiveTargetAndConflict(t *testing.T) {
	parent := professionalSafeTestDir(t)
	target := filepath.Join(parent, "new")
	var dir *os.File
	cleanup, err := professionalPrepareTarget(target, true, &dir)
	defer cleanup(false)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	var second *os.File
	release, err := professionalPrepareTarget(target, true, &second)
	release(true)
	if err == nil || second != nil {
		t.Fatal("accepted an existing empty directory")
	}
	files, err := professionalCreationFiles(true, "Unity", "Common")
	if err != nil {
		t.Fatal(err)
	}
	if err := professionalCreateInitialFiles(target, files, nil); err == nil {
		t.Fatal("ordinary creation path allowed LFS writes")
	}
	existing := filepath.Join(target, ".gitattributes")
	if err := os.WriteFile(existing, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := professionalWriteInitialFiles(dir, files, true, func() error {
		t.Fatal("started git despite an existing attributes file")
		return nil
	}); err == nil {
		t.Fatal("overwrote an attributes file")
	}
	if data, err := os.ReadFile(existing); err != nil || string(data) != "keep" {
		t.Fatal("attributes changed")
	}
	if entries, err := os.ReadDir(target); err != nil || len(entries) != 1 {
		t.Fatal("partial files left behind")
	}
	link := filepath.Join(parent, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	release, err = professionalPrepareTarget(filepath.Join(link, "child"), true, &second)
	release(true)
	if err == nil {
		t.Fatal("followed symlinked parent")
	}
}

// Exercise the real local filters and pre-push hook when both tools are
// available. No remotes, commits or global installation are involved.
func TestProfessionalLFSLocalInstall(t *testing.T) {
	for _, tool := range []string{"git", "git-lfs"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s unavailable", tool)
		}
	}
	parent := professionalSafeTestDir(t)
	target := filepath.Join(parent, "new project")
	outside := filepath.Join(parent, "outside")
	for _, name := range []string{"HOME", "GIT_DIR", "GIT_WORK_TREE", "GIT_TEMPLATE_DIR", "GIT_CONFIG_GLOBAL"} {
		t.Setenv(name, outside)
	}
	files, err := professionalCreationFiles(false, "Unity", "Unity")
	if err != nil {
		t.Fatal(err)
	}
	started, cleanup, err := professionalCreateLFSRepository(context.Background(), target, files)
	defer cleanup(false)
	if !started || err != nil {
		t.Fatalf("local install failed: %v", err)
	}
	for name, expected := range files {
		data, err := os.ReadFile(filepath.Join(target, name))
		if err != nil || string(data) != expected {
			t.Fatalf("unexpected %s: %v", name, err)
		}
	}
	for _, name := range []string{"config", "hooks/pre-push"} {
		data, err := os.ReadFile(filepath.Join(target, ".git", name))
		if err != nil || !strings.Contains(string(data), "git-lfs") {
			t.Fatalf("missing local LFS setup in %s: %v", name, err)
		}
	}
	if _, err := os.Lstat(outside); !os.IsNotExist(err) {
		t.Fatal("inherited Git environment redirected setup")
	}
}

func TestProfessionalLFSRuleWriteAndRollback(t *testing.T) {
	root := filepath.Join(professionalSafeTestDir(t), "new")
	var dir *os.File
	cleanup, err := professionalPrepareTarget(root, true, &dir)
	defer cleanup(false)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	files, err := professionalCreationFiles(false, "UnrealEngine", "UnrealEngine")
	if err != nil {
		t.Fatal(err)
	}
	stop := errors.New("stop before initialization")
	err = professionalWriteInitialFiles(dir, files, true, func() error {
		for name, content := range files {
			written, err := os.ReadFile(filepath.Join(root, name))
			if err != nil || string(written) != content {
				t.Fatalf("wrong %s contents: %v", name, err)
			}
		}
		return stop
	})
	if !errors.Is(err, stop) {
		t.Fatalf("expected pre-init failure, got %v", err)
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatalf("incomplete rollback: %v", err)
	}
}
