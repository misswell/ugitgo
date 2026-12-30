package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalWorkspaceEditablePathAndCompactColumns(t *testing.T) {
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"docs/readme.txt": "hello"}, false, 1024)
	clickProfessionalButton(t, h.tester, "Show directory tree")
	h.refresh()
	if _, ok := h.tester.AccessByRole(ui.RoleTextField, tr("Path")); ok {
		t.Fatal("path input should start hidden")
	}
	if _, ok := h.tester.Find(tr("Locked by")); ok {
		t.Fatal("empty lock column should be hidden in a narrow workspace")
	}
	if _, ok := h.tester.Find(tr("Status")); ok {
		t.Fatal("empty status column should be hidden in a narrow workspace")
	}
	clickProfessionalButton(t, h.tester, "Edit path")
	h.refresh()
	if !h.tester.Focused(tr("Path")) {
		t.Fatal("path editor did not receive focus")
	}
	h.tester.Type("docs")
	h.tester.Key(0, ui.KeyEnter)
	h.waitFor(t, "path navigation", func() bool { return h.app.professionalWorkspace.path == "docs" && h.app.professionalWorkspace.loaded })
	h.refresh()
	if _, ok := h.tester.AccessByRole(ui.RoleTextField, tr("Path")); ok {
		t.Fatal("path editor remained open after submit")
	}
	clickProfessionalButton(t, h.tester, "docs")
	h.refresh()
	if !h.tester.Focused(tr("Path")) {
		t.Fatal("current breadcrumb did not open path editor")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if h.app.professionalWorkspace.pathEditing || h.app.professionalWorkspace.path != "docs" {
		t.Fatal("escape did not cancel path editing")
	}
	h.tester.Resize(1440, 660)
	h.refresh()
	if _, ok := h.tester.Find(tr("Locked by")); !ok {
		t.Fatal("wide workspace should retain lock column")
	}
}

func TestProfessionalWorkspaceCompactColumnsKeepPopulatedData(t *testing.T) {
	a := &app{}
	a.professionalWorkspace.tableWidth = 500
	if a.professionalWorkspaceShowLockColumn() || a.professionalWorkspaceShowStatusColumn() {
		t.Fatal("empty columns visible")
	}
	a.professionalWorkspace.ordered = []professionalWorkspaceEntry{{Lock: "owner", Status: professionalWorkspaceStatusModified}}
	if !a.professionalWorkspaceShowLockColumn() || !a.professionalWorkspaceShowStatusColumn() {
		t.Fatal("populated columns hidden")
	}
}

func TestProfessionalCompactListSpacingAndStatusIndicator(t *testing.T) {
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"main.go": "package main"}, false, 1024)
	h.app.snapshot.Files = []repository.File{{Path: "main.go", Status: "??"}}
	h.app.snapshotSeq++
	h.refresh()
	header := professionalButtonBounds(t, h.tester, tr("Name"))
	file, ok := h.tester.AccessByRole(ui.RoleText, "main.go")
	if !ok {
		t.Fatal("file row is missing")
	}
	center := file.Bounds.Y + file.Bounds.H/2
	want := header.Y + header.H + 20 + professionalWorkspaceListRowHeight/2
	if center < want-2 || center > want+2 {
		t.Fatalf("first row center = %v, want %v", center, want)
	}
	status := professionalButtonBounds(t, h.tester, tr("Status"))
	dot, ok := h.tester.Find(tr("Untracked"))
	if !ok || status.W != 32 || dot.W != 8 || dot.H != 8 || dot.X < status.X || dot.X+dot.W > status.X+status.W {
		t.Fatalf("compact status header=%+v dot=%+v found=%v", status, dot, ok)
	}
	clickProfessionalButton(t, h.tester, "Status")
	h.refresh()
	if h.app.professionalWorkspace.sort != professionalWorkspaceSortStatus {
		t.Fatal("compact status header lost sorting")
	}
}
