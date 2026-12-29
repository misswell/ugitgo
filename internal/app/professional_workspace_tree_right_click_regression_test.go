package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Use the visible tree text rather than a same-named grid card or preview tab.
func rightClickWorkspaceTreeEntry(t *testing.T, h *harness, name string) {
	t.Helper()
	h.refresh()
	tree, ok := h.tester.AccessByRole(ui.RoleRegion, tr("Directory tree"))
	if !ok || tree.Offscreen {
		t.Fatal("directory tree is not visible")
	}
	for _, item := range h.tester.AccessAll() {
		r := item.Bounds
		if item.Name == name && !item.Offscreen && r.W > 0 && r.H > 0 &&
			r.X >= tree.Bounds.X && r.X+r.W <= tree.Bounds.X+tree.Bounds.W &&
			r.Y >= tree.Bounds.Y && r.Y+r.H <= tree.Bounds.Y+tree.Bounds.H {
			h.tester.RightClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			h.tester.Frame()
			h.settle(t)
			return
		}
	}
	t.Fatalf("tree entry %q not visible", name)
}

func workspaceTreeSelectedPath(a *app) string {
	tree := &a.professionalWorkspace.tree
	if tree.selected < 0 || tree.selected >= len(tree.rows) {
		return ""
	}
	return tree.rows[tree.selected].Entry.Path
}

func TestProfessionalWorkspaceTreeRightClickFromHistoryPreviewsFile(t *testing.T) {
	for _, dirty := range []bool{false, true} {
		name := "saved"
		if dirty {
			name = "unsaved"
		}
		t.Run(name, func(t *testing.T) {
			h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{
				"README.md": "original\n", "internal/a.go": "package internal\n",
			}, true, 1024)
			a := h.app
			h.waitFor(t, "tree entries", func() bool { return a.professionalWorkspace.treeOpen && len(a.professionalWorkspace.tree.rows) >= 3 })
			if dirty {
				clickProfessionalButton(t, h.tester, "Editor")
				a.openCodeFile("README.md", 0)
				doc := waitForCodeDocument(t, h, "README.md")
				doc.state.Insert("unsaved edit\n")
			}
			clickProfessionalButton(t, h.tester, "History")
			h.refresh()
			rightClickWorkspaceTreeEntry(t, h, "README.md")
			h.requireMenuLabels(t, "View File History", "Rename", "Delete")
			h.waitFor(t, "file preview", func() bool {
				s := &a.professionalWorkspace
				return a.workspaceTab == sectionCode && s.active && s.preview != nil && s.preview.path == "README.md" && s.preview.state != nil
			})
			p := a.professionalWorkspace.preview
			if !p.state.ReadOnly || workspaceTreeSelectedPath(a) != "README.md" {
				t.Fatalf("wrong tree selection or writable preview: selected=%q preview=%+v", workspaceTreeSelectedPath(a), p)
			}
			if dirty && (!strings.Contains(p.state.Buffer.String(), "unsaved edit") || !strings.Contains(a.code.documents["README.md"].state.Buffer.String(), "unsaved edit")) {
				t.Fatal("preview did not preserve the unsaved document")
			}
			// Rebuilding the open menu and redrawing must not start another preview.
			for range 3 {
				h.refresh()
			}
			h.requireMenuLabels(t, "View File History", "Rename", "Delete")
			if a.professionalWorkspace.preview != p {
				t.Fatal("menu rebuild started another preview")
			}
			h.tester.Key(0, ui.KeyEscape)
			h.refresh()
			if a.professionalWorkspace.preview != p || workspaceTreeSelectedPath(a) != "README.md" {
				t.Fatal("dismissing the menu lost the preview or tree selection")
			}
		})
	}
}

func TestProfessionalWorkspaceTreeRightClickNavigatesDirectory(t *testing.T) {
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{
		"README.md": "readme\n", "internal/a.go": "package internal\n",
	}, true, 1024)
	a := h.app
	h.waitFor(t, "tree entries", func() bool { return a.professionalWorkspace.treeOpen && len(a.professionalWorkspace.tree.rows) >= 3 })
	rightClickWorkspaceTreeEntry(t, h, "internal")
	h.requireMenuLabels(t, "Open folder", "Rename", "Delete")
	h.waitFor(t, "directory navigation", func() bool {
		s := &a.professionalWorkspace
		return a.workspaceTab == sectionCode && s.active && s.path == "internal" && s.loaded && !s.loading
	})
	if workspaceTreeSelectedPath(a) != "internal" {
		t.Fatalf("selected tree path %q", workspaceTreeSelectedPath(a))
	}
	// The asynchronous directory and tree refresh must not dismiss the menu.
	h.requireMenuLabels(t, "Open folder", "Rename", "Delete")
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if a.professionalWorkspace.path != "internal" || workspaceTreeSelectedPath(a) != "internal" {
		t.Fatal("dismissing directory menu lost navigation or selection")
	}
	// The original action remains actionable after navigation.
	rightClickWorkspaceTreeEntry(t, h, "internal")
	h.requireMenuLabels(t, "Open folder")
	h.chooseMenuItem(t, "Open folder")
	h.waitFor(t, "open folder action", func() bool {
		return a.professionalWorkspace.path == "internal" && a.professionalWorkspace.loaded && !a.professionalWorkspace.loading
	})
}
