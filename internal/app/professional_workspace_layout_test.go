package app

import (
	"math"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalWorkspaceTreeAndPathCentersAcrossWidths(t *testing.T) {
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"file.go": "package example"}, true, 1040)
	s := &h.app.professionalWorkspace
	h.waitFor(t, "directory tree ready", func() bool { return s.treeOpen && len(s.tree.rows) == 2 })
	for _, width := range []float32{820, 960, 1040, 1280, 1440} {
		h.tester.Resize(width, 700)
		h.refresh()
		tree := parityBranchSwitchAccessible(t, h.tester, ui.RoleRegion, tr("Directory tree")).Bounds
		var refresh ui.Rect
		for _, item := range h.tester.AccessAll() {
			b := item.Bounds
			if item.Role == ui.RoleButton && item.Name == tr("Refresh") && !item.Offscreen &&
				b.X >= tree.X && b.X+b.W <= tree.X+tree.W {
				refresh = b
				break
			}
		}
		toggle := professionalButtonBounds(t, h.tester, tr("Hide directory tree"))
		grid := professionalButtonBounds(t, h.tester, tr("Grid view"))
		list := professionalButtonBounds(t, h.tester, tr("List view"))
		editor := professionalButtonBounds(t, h.tester, tr("Editor"))
		center := func(r ui.Rect) float32 { return r.Y + r.H/2 }
		if refresh.W != 24 || refresh.H != 24 || math.Abs(float64(center(refresh)-tree.Y-15)) > 0.5 ||
			center(toggle) != tree.Y+25 {
			t.Errorf("width %v: tree=%+v refresh=%+v toggle=%+v", width, tree, refresh, toggle)
		}
		if list.X-grid.X-grid.W != 8 || grid.X-editor.X-editor.W < 8 ||
			center(editor) != center(grid) || center(grid) != center(list) || list.X+list.W > width-20 {
			t.Errorf("width %v: editor=%+v grid=%+v list=%+v", width, editor, grid, list)
		}
	}
}

func TestProfessionalWorkspaceLongBreadcrumbAndPreviewActions(t *testing.T) {
	leaf := strings.Repeat("very-long-folder-", 6)
	file := "parent/nested/deeper/" + leaf + "/" + strings.Repeat("长文件名", 10) + ".go"
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{file: "package example"}, true, 1040)
	h.app.revealProfessionalWorkspaceFile(file)
	s := &h.app.professionalWorkspace
	h.waitFor(t, "nested file preview", func() bool {
		return s.loaded && s.preview != nil && s.preview.path == file && s.preview.state != nil
	})
	// Exercise both sides of the compact toolbar breakpoint with the tree open.
	for _, width := range []float32{820, 889, 960, 1040, 1280, 1440} {
		h.tester.Resize(width, 700)
		h.refresh()
		root := professionalButtonBounds(t, h.tester, "repo")
		last := professionalButtonBounds(t, h.tester, leaf)
		field := parityBranchSwitchAccessible(t, h.tester, ui.RoleTextField, tr("Path")).Bounds
		if root.W < 32 || last.W < 32 || root.X+root.W >= last.X || last.X+last.W > field.X || field.W < 70 {
			t.Fatalf("width %v: root=%+v last=%+v field=%+v", width, root, last, field)
		}
		for _, label := range []string{"Editor", "Grid view", "List view"} {
			if !testControlFullyVisible(h.tester, tr(label)) {
				t.Fatalf("width %v: path obscured %s", width, label)
			}
		}
		blame := professionalButtonBounds(t, h.tester, tr("Blame"))
		history := professionalButtonBounds(t, h.tester, tr("View File History"))
		var closeButton ui.Rect
		for _, info := range h.tester.AccessAll() {
			if info.Role == ui.RoleButton && info.Name == tr("Close") && info.Bounds.Y == history.Y && !info.Offscreen {
				closeButton = info.Bounds
				break
			}
		}
		if history.Y != blame.Y || history.X-blame.X-blame.W != 4 || closeButton.X-history.X-history.W != 4 ||
			closeButton.X+closeButton.W != width-28 || closeButton.W != blame.W || !h.tester.HasText("UTF-8") {
			t.Fatalf("width %v: blame=%+v history=%+v close=%+v", width, blame, history, closeButton)
		}
	}
}

func TestProfessionalWorkspaceStatusFitsListAndClearsGridChip(t *testing.T) {
	h, _ := professionalWorkspaceTestApp(t, map[string]string{"main.go": "package example"})
	h.tester.Resize(820, 700)
	h.app.snapshot.Files = []repository.File{{Path: "main.go", Status: "??"}}
	h.app.snapshotSeq++
	h.refresh()
	header := professionalButtonBounds(t, h.tester, tr("Status"))
	value := parityBranchSwitchAccessible(t, h.tester, ui.RoleText, tr("Untracked")).Bounds
	if header.W < 84 || value.X < header.X || value.X+value.W > header.X+header.W+0.5 {
		t.Fatalf("status escaped its column: header=%+v value=%+v", header, value)
	}
	clickProfessionalButton(t, h.tester, tr("Grid view"))
	h.refresh()
	card := professionalButtonBounds(t, h.tester, "main.go")
	dot, ok := h.tester.Find(tr("Untracked"))
	chipRight := card.X + card.W/2 + 18
	if !ok || card.W != 96 || dot.W != 8 || dot.H != 8 || dot.X-chipRight != 4 || dot.X+dot.W > card.X+card.W {
		t.Fatalf("card=%+v chipRight=%v status=%+v", card, chipRight, dot)
	}
}
