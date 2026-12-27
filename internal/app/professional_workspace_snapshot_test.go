package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestProfessionalWorkspaceRejectsNestedGitDirectories(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "sub", ".git", "objects"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"sub/.git", "sub/.GIT/objects", "sub\\.git\\objects", "sub/.jj", "../outside"} {
		if _, ok := normalizeProfessionalWorkspacePath(input); ok {
			t.Errorf("accepted %q", input)
		}
	}
	if _, err := readProfessionalWorkspaceDir(context.Background(), nil, root, "sub/.git/objects", 10); err == nil {
		t.Fatal("directory reader exposed nested Git metadata")
	}
	for _, name := range []string{"sub/.github", " docs", "docs "} {
		if got, ok := normalizeProfessionalWorkspacePath(name); !ok || got != name {
			t.Errorf("folder %q became %q (valid %v)", name, got, ok)
		}
	}
}

func TestProfessionalWorkspaceSnapshotUpdatesListAndGrid(t *testing.T) {
	h, _ := professionalWorkspaceTestApp(t, map[string]string{"a.txt": "a", "b.txt": "b"})
	a := h.app
	s := &a.professionalWorkspace
	token := s.token
	a.selectProfessionalWorkspaceEntry(1, 0)
	a.snapshot.Files = []repository.File{{Path: "b.txt", Status: " M", Tracked: true, Unstaged: true}}
	a.snapshotSeq++
	h.refresh()
	if s.ordered[1].Status != professionalWorkspaceStatusModified || !h.tester.HasText(tr("Modified")) {
		t.Fatal("mounted list did not display the new status")
	}
	clickProfessionalButton(t, h.tester, "Grid view")
	h.refresh()
	if s.gridColumns < 2 {
		t.Fatal("fixture needs two cards in the same row")
	}
	before := s.list.Key(0)
	a.snapshot.Files = []repository.File{{Path: "b.txt", Status: "??"}}
	a.snapshotSeq++
	h.refresh()
	if s.list.Key(0) == before || s.ordered[1].Status != professionalWorkspaceStatusUntracked {
		t.Fatal("changing only the second card left the grid row stale")
	}
	if s.token != token || s.selected != 1 || s.gridRow != 0 {
		t.Fatal("status update reloaded the directory or lost the selected card")
	}
}
