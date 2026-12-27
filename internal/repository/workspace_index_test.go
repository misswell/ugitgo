package repository

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSubmoduleBranchAndWorkspaceIndex(t *testing.T) {
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	initRepo := func() string {
		dir := t.TempDir()
		runGit(t, dir, "init", "--initial-branch=main")
		runGit(t, dir, "config", "user.name", "Workspace Test")
		runGit(t, dir, "config", "user.email", "test@example.invalid")
		runGit(t, dir, "commit", "--allow-empty", "-m", "base")
		return dir
	}
	sub, root := initRepo(), initRepo()
	runGit(t, sub, "checkout", "-b", "feature/docs")
	runGit(t, sub, "commit", "--allow-empty", "-m", "on feature")
	head := strings.TrimSpace(gitOutput(t, sub, "rev-parse", "HEAD"))
	runGit(t, sub, "checkout", "main")
	for _, name := range []string{"two words.txt", "notes.txt", ".gitignore", "ignored.tmp"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("*.tmp\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, root, "add", "two words.txt", ".gitignore")
	ctx := context.Background()
	session, err := (Opener{}).Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	s := session.(*gitSession)
	defer s.Close()
	for _, bad := range []string{"-c", "bad..branch", "bad ref"} {
		if err := s.AddSubmoduleBranch(ctx, "helper", "modules/helper", sub, bad); err == nil {
			t.Fatalf("accepted branch %q", bad)
		}
	}
	if err := s.AddSubmoduleBranch(ctx, "helper", "modules/helper", sub, "feature/docs"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(gitOutput(t, root, "config", "--blob=:.gitmodules", "--get", "submodule.helper.branch")); got != "feature/docs" {
		t.Fatalf("staged branch = %q", got)
	}
	if got := strings.TrimSpace(gitOutput(t, root, "rev-parse", ":modules/helper")); got != head {
		t.Fatalf("gitlink on %s, want %s", got, head)
	}
	names, err := s.WorkspaceIndexPaths(ctx)
	if err != nil || !slices.Equal(names, []string{".gitignore", ".gitmodules", "modules/helper", "two words.txt"}) {
		t.Fatalf("indexed paths %q, error %v", names, err)
	}
}
