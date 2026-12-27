package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestProfessionalWorkspaceTreePreviewAndParent(t *testing.T) {
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"docs/usage.md": "# hello\n", "another.txt": "gone\n", "notes.txt": "untracked\n"}, true, 1024)
	a := h.app
	s := &a.professionalWorkspace
	s.index.tracked = workspaceTrackedPaths([]string{"docs/usage.md", "another.txt"})
	a.applyWorkspaceFilter()
	if professionalWorkspaceEntryIndex(s.ordered, "notes.txt") >= 0 || professionalWorkspaceEntryIndex(s.ordered, "docs") < 0 {
		t.Fatal("tracked view did not filter only the untracked file")
	}
	a.setWorkspaceTab(sectionChanges)
	h.refresh()
	a.revealProfessionalWorkspaceFile("another.txt")
	a.revealProfessionalWorkspaceFile("docs/usage.md")
	h.waitFor(t, "preview from Changes", func() bool {
		return s.preview != nil && s.preview.path == "docs/usage.md" && s.preview.state != nil && s.loaded && s.tree.selected > 0 && s.tree.rows[s.tree.selected].Entry.Path == "docs/usage.md"
	})
	if !s.treeOpen || s.path != "docs" || !s.preview.state.ReadOnly || s.preview.state.Buffer.String() != "# hello\n" || a.code.active == "docs/usage.md" || a.workspaceTab != sectionCode {
		t.Fatal("tree preview changed the editor, content or selection")
	}
	if !h.tester.HasText("UTF-8") {
		t.Fatal("missing preview encoding")
	}
	clickProfessionalButton(t, h.tester, "docs")
	h.waitFor(t, "return to directory", func() bool { return s.path == "docs" && s.preview == nil && s.loaded })
	a.revealProfessionalWorkspaceFile("notes.txt")
	h.waitFor(t, "untracked file revealed explicitly", func() bool {
		return s.preview != nil && s.preview.state != nil && s.loaded && s.selected >= 0 && s.ordered[s.selected].Path == "notes.txt"
	})
	if !s.index.showAll || s.preview.state.Buffer.String() != "untracked\n" {
		t.Fatal("explicit reveal was lost to tracked-only mode")
	}
	clickProfessionalButton(t, h.tester, "Grid view")
	h.refresh()
	if s.preview != nil || s.selected < 0 || s.ordered[s.selected].Path != "notes.txt" {
		t.Fatal("grid did not restore the previewed item")
	}
}

func TestProfessionalWorkspacePreviewReadBoundaries(t *testing.T) {
	root := t.TempDir()
	writeCodeTestFile(t, root, "doc.txt", "safe")
	outside := t.TempDir()
	writeCodeTestFile(t, outside, "doc.txt", "other")
	for _, bad := range []string{"", "../doc.txt", ".git/config", "path/.GIT/config", "path/.jj/state", outside, "."} {
		if _, err := readWorkspacePreview(nil, root, bad); err == nil {
			t.Fatalf("unexpected read %q", bad)
		}
	}
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Skip(err)
	}
	if _, err := readWorkspacePreview(nil, root, "link/doc.txt"); err == nil {
		t.Fatal("followed a parent symlink")
	}
	if err := os.Symlink("doc.txt", filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	if _, err := readWorkspacePreview(nil, root, "alias"); err == nil {
		t.Fatal("followed a file symlink")
	}
	if data, err := readWorkspacePreview(nil, root, "doc.txt"); err != nil || string(data) != "safe" {
		t.Fatalf("normal read: %q, %v", data, err)
	}
}

func TestProfessionalSubmoduleDrawerSelectionAndOpen(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.snapshot.Root = t.TempDir()
	writeCodeTestFile(t, a.snapshot.Root, "modules/helper/.git", "gitdir: ../../.git/modules/helper")
	a.snapshot.Submodules = []repository.Submodule{{Name: "helper", Path: "modules/helper", URL: "../helper"}, {Name: "other", Path: "other"}}
	var opened string
	a.openTab = func(name string, policy openPolicy) {
		if policy == openGitOnly {
			opened = name
		}
	}
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	clickProfessionalButton(t, h.tester, "Submodules")
	h.refresh()
	h.clickAndSettle(t, "modules/helper")
	if !a.submoduleDrawer() || a.workspaceTab != sectionHistory || a.selectedSubmodule != 0 {
		t.Fatal("selecting a row left History")
	}
	h.rightClick(t, "modules/helper")
	h.chooseMenuItem(t, "Open submodule")
	if opened != filepath.Join(a.snapshot.Root, "modules", "helper") {
		t.Fatalf("opened wrong directory: %q", opened)
	}
	if a.submoduleLocation("other") != "" || a.submoduleLocation("../helper") != "" || a.submoduleLocation("modules/.git") != "" {
		t.Fatal("uninitialized or unsafe checkout accepted")
	}
	h.rightClick(t, "modules/helper")
	h.chooseMenuItem(t, "Details")
	if a.workspaceTab != sectionSubmodules || a.professionalAuxShown() {
		t.Fatal("explicit Details did not open the submodule page")
	}
}

func TestProfessionalTagDrawerSingleClickLocatesHistory(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.setWorkspaceTab(sectionChanges)
	h.refresh()
	clickProfessionalButton(t, h.tester, "Tags")
	h.refresh()
	h.clickAndSettle(t, "build/interim")
	h.waitFor(t, "tag target in history", func() bool {
		c, ok := a.selectedVisibleCommit()
		return a.workspaceTab == sectionHistory && ok && c.Hash == a.snapshot.HeadHash
	})
	if a.professionalAuxSectionForView() != sectionTags || a.snapshot.Branch != "main" || a.confirm != nil {
		t.Fatal("tag click must only select a commit, never check out or dismiss the drawer")
	}
	tag, ok := a.tagAt(a.selectedTagRow)
	if !ok || tag.Name != "build/interim" {
		t.Fatal("selected tag lost on jump")
	}
	// A read finishing after navigation must not pull the user back to History.
	a.setWorkspaceTab(sectionChanges)
	a.tagDetails.historyPage = sectionChanges
	a.tagDetails.historySnapshot = a.snapshotSeq
	a.snapshotSeq++
	a.runTagAction(tag, a.tagDetails.detail, tagActionShowInHistory)
	if a.workspaceTab != sectionChanges {
		t.Fatal("stale tag read caused navigation")
	}
}

func TestProfessionalWorkspacePreviewKeepsDirtyEditor(t *testing.T) {
	h, _ := professionalWorkspaceTestApp(t, map[string]string{"demo.txt": "disk\n"})
	a := h.app
	a.openProfessionalWorkspaceEditor()
	a.openCodeFile("demo.txt", 0)
	doc := waitForCodeDocument(t, h, "demo.txt")
	doc.state.Insert("local\n")
	before := doc.state.Buffer.String()
	a.revealProfessionalWorkspaceFile("demo.txt")
	h.refresh()
	p := a.professionalWorkspace.preview
	if p == nil || p.state == nil || p.state == doc.state || !p.state.ReadOnly || p.state.Buffer.String() != before {
		t.Fatal("tree preview missed or reused the dirty buffer")
	}
	a.openProfessionalWorkspaceEditor()
	h.refresh()
	if a.code.documents["demo.txt"] != doc || doc.state.ReadOnly || !codeDocumentModified(doc) || doc.state.Buffer.String() != before {
		t.Fatal("returning to the editor changed the unsaved file")
	}
}

func TestProfessionalSubmoduleQuickFormUsesCheckoutPath(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	clickProfessionalButton(t, h.tester, "Submodules")
	h.refresh()
	clickProfessionalButton(t, h.tester, "New submodule")
	h.refresh()
	if !a.submoduleQuickAdd || !a.showSubmoduleForm {
		t.Fatal("quick form not active")
	}
	if _, ok := h.tester.Find("Submodule name"); ok {
		t.Fatal("advanced name field visible in quick form")
	}
	a.submoduleName = "previous-form"
	a.submodulePath, a.submoduleURL = "modules/helper", "../helper"
	if name, _, _, _, ok := a.submoduleFormValues(); !ok || name != "modules/helper" {
		t.Fatalf("quick form used hidden name %q", name)
	}
	a.submodulePath = "../outside"
	if _, _, _, _, ok := a.submoduleFormValues(); ok {
		t.Fatal("accepted invalid path")
	}
	h.clickButton(t, "Cancel")
	if a.showSubmoduleForm || a.workspaceTab != sectionHistory {
		t.Fatal("cancelled form lost the original page")
	}
}
