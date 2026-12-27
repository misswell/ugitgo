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
		{2, 200, 28},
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
