package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalWorkspaceTreeIndentFitsAvailableWidth(t *testing.T) {
	for _, tc := range []struct {
		depth int
		width float32
		want  float32
	}{
		{0, 200, 0},
		{2, 200, 32},
		{20, 200, 104},
		{20, 120, 24},
		{20, 80, 0},
		{20, 0, 0},
	} {
		if got := professionalWorkspaceTreeIndent(tc.depth, tc.width); got != tc.want {
			t.Errorf("indent(%d, %v) = %v, want %v", tc.depth, tc.width, got, tc.want)
		}
	}
}

func TestProfessionalWorkspaceAlignsSiblingNames(t *testing.T) {
	for _, mode := range []string{"list", "tree"} {
		t.Run(mode, func(t *testing.T) {
			tree := mode == "tree"
			h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{
				"folder-align/inside.txt": "x",
				"sibling-align.txt":       "x",
			}, tree, 1024)
			if tree {
				h.waitFor(t, "directory tree rows", func() bool {
					return h.app.professionalWorkspace.treeOpen && !h.app.professionalWorkspace.tree.loading[""] && len(h.app.professionalWorkspace.tree.rows) >= 3
				})
				// Keep the workspace grid from contributing a second copy of the labels.
				clickProfessionalButton(t, h.tester, "History")
				h.refresh()
			}
			folder, folderOK := h.tester.AccessByRole(ui.RoleText, "folder-align")
			file, fileOK := h.tester.AccessByRole(ui.RoleText, "sibling-align.txt")
			if !folderOK || !fileOK {
				t.Fatalf("sibling labels missing: folder=%v file=%v", folderOK, fileOK)
			}
			if delta := folder.Bounds.X - file.Bounds.X; delta < -0.5 || delta > 0.5 {
				t.Fatalf("sibling text columns differ: folder=%+v file=%+v", folder.Bounds, file.Bounds)
			}
		})
	}
}

func TestProfessionalWorkspaceDirectoryReference(t *testing.T) {
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"docs/a.txt": "one", "b.txt": "two"}, true, 1024)
	h.waitFor(t, "directory row geometry", func() bool { return len(h.app.professionalWorkspace.tree.rows) >= 3 })
	clickProfessionalButton(t, h.tester, "History")
	h.refresh()
	pane := homeLayoutRect(t, h.tester, tr("Directory tree"), ui.RoleRegion)
	search := homeLayoutRect(t, h.tester, tr("Search directory tree"), ui.RoleTextField)
	if search.H != 25 || !homeLayoutAligned(search.Y-pane.Y, 31) || !homeLayoutAligned(search.X-pane.X, 5) || absF(pane.X+pane.W-search.X-search.W-6) > 1 {
		t.Errorf("search=%+v pane=%+v", search, pane)
	}
	folder := homeLayoutRect(t, h.tester, "docs", ui.RoleText)
	file := homeLayoutRect(t, h.tester, "b.txt", ui.RoleText)
	if !homeLayoutAligned(file.Center().Y-folder.Center().Y, 24) || !homeLayoutAligned(folder.X, file.X) {
		t.Fatalf("folder=%+v file=%+v", folder, file)
	}
}
