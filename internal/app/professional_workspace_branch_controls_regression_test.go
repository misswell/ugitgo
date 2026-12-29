package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalWorkspaceViewButtonsGeometryAndClick(t *testing.T) {
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"file.go": "package example"}, true, 1040)
	for _, width := range []float32{720, 1040} {
		h.tester.Resize(width, 700)
		h.refresh()
		grid := professionalButtonBounds(t, h.tester, tr("Grid view"))
		list := professionalButtonBounds(t, h.tester, tr("List view"))
		if grid.W != 40 || grid.H != 30 || list.W != 40 || list.H != 30 ||
			list.X-grid.X-grid.W != 8 || list.Y != grid.Y ||
			!testControlFullyVisible(h.tester, tr("Grid view")) || !testControlFullyVisible(h.tester, tr("List view")) {
			t.Fatalf("width %v: grid=%+v list=%+v", width, grid, list)
		}
		clickProfessionalButton(t, h.tester, tr("List view"))
		h.refresh()
		if h.app.professionalWorkspace.viewMode != professionalWorkspaceListView {
			t.Fatalf("width %v: list button did not select list view", width)
		}
		clickProfessionalButton(t, h.tester, tr("Grid view"))
		h.refresh()
		if h.app.professionalWorkspace.viewMode != professionalWorkspaceGridView {
			t.Fatalf("width %v: grid button did not select grid view", width)
		}
	}
}

func TestProfessionalBranchDrawerHeaderButtonSpacing(t *testing.T) {
	h := menuTestApp(t)
	h.app.professional.auxWidth = professionalAuxWidthDefault
	h.refresh()
	clickProfessionalButton(t, h.tester, tr("Branches"))
	h.settle(t)
	for _, width := range []float32{720, 1040} {
		h.tester.Resize(width, 700)
		h.refresh()
		var previous ui.Rect
		for _, label := range []string{"New branch", "Refresh branches", "Filter branches", "Branch tools"} {
			var bounds ui.Rect
			for _, role := range []ui.AccessRole{ui.RoleButton, ui.RoleMenuButton, ui.RolePopUpButton} {
				if item, ok := h.tester.AccessByRole(role, tr(label)); ok && !item.Offscreen {
					bounds = item.Bounds
					break
				}
			}
			if bounds.W != 26 || bounds.H != 26 ||
				previous.W != 0 && (bounds.X-previous.X-previous.W != 4 || bounds.Y != previous.Y) {
				t.Fatalf("width %v: %s previous=%+v bounds=%+v", width, label, previous, bounds)
			}
			previous = bounds
		}
	}
}
