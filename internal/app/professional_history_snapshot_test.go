package app

import (
	"context"
	"fmt"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

type snapshotHistorySession struct{ fakeSession }

func (s snapshotHistorySession) CommitTreePaths(_ context.Context, hash string) ([]string, error) {
	if hash != s.snapshot.Commits[0].Hash {
		return nil, fmt.Errorf("unexpected commit %s", hash)
	}
	return []string{"one.txt", "two.txt", "docs/untouched.md"}, nil
}
func (s snapshotHistorySession) CommitTreeText(_ context.Context, hash, path string) (string, error) {
	if hash != s.snapshot.Commits[0].Hash || path != "docs/untouched.md" {
		return "", fmt.Errorf("unexpected file %s:%s", hash, path)
	}
	return "content at commit", nil
}

func TestProfessionalHistorySnapshotToggleAndPreview(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	a, tt := h.app, h.tester
	a.session = snapshotHistorySession{a.session.(fakeSession)}
	h.openSection(t, sectionHistory)
	h.waitFor(t, "changed files", func() bool { return len(a.commitFiles) == 2 && !a.commitFilesLoading })
	h.refresh()
	initialMode := a.fileTreeMode
	clickProfessionalButton(t, tt, "Show every file")
	h.waitFor(t, "snapshot paths", func() bool { return tt.HasText("untouched.md") })
	if len(a.commitFiles) != 2 || tt.HasText("Show files as a flat list") {
		t.Fatal("snapshot changed the diff or kept the flat list switch")
	}
	if err := tt.Click("Collapse directory docs"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if tt.HasText("untouched.md") {
		t.Fatal("snapshot fold did not hide child")
	}
	if err := tt.Click("Expand directory docs"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	field, ok := tt.AccessByRole(ui.RoleTextField, "Find a file")
	if !ok {
		t.Fatal("missing snapshot finder")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	tt.Type("*.md")
	h.refresh()
	if tt.HasText("one.txt") || !tt.HasText("untouched.md") {
		t.Fatalf("wrong filtered snapshot: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	h.refresh()
	if err := tt.Click("untouched.md"); err != nil {
		t.Fatal(err)
	}
	h.waitFor(t, "preview of committed file", func() bool { _, ok := tt.AccessNamed("Preview"); return ok && a.historyFilter.filePreview.snapshot })
	if a.commitDiffPath != "" || a.commitDiffState != nil {
		t.Fatal("read-only preview inherited a diff")
	}
	clickProfessionalButton(t, tt, "Close file preview")
	h.refresh()
	if err := tt.Click("two.txt"); err != nil {
		t.Fatal(err)
	}
	h.waitFor(t, "changed file diff", func() bool {
		return a.historyFilter.filePreview.open && !a.historyFilter.filePreview.snapshot && a.commitDiffPath == "two.txt" && a.commitDiffState != nil
	})
	clickProfessionalButton(t, tt, "Close file preview")
	clickProfessionalButton(t, tt, "Show changed files")
	h.refresh()
	if a.fileTreeMode != initialMode || tt.HasText("untouched.md") || !tt.HasText("one.txt") || !tt.HasText("two.txt") {
		t.Fatalf("could not restore changed files: %q", tt.Texts())
	}
}

func TestProfessionalHistoryGroupsUseFileStatus(t *testing.T) {
	files := []repository.CommitFile{{Status: "A"}, {Status: "M"}, {Status: "R100"}, {Status: "A"}, {Status: "D"}, {Status: "C98"}}
	if got := historyFileGroups(files); got != "2 added files  1 modified files  1 deleted files  1 renamed files  1 copied files" {
		t.Fatalf("wrong file status totals: %q", got)
	}
}
