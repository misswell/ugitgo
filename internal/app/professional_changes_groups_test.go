package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalChangeGroupMenuCreateAndCancel(t *testing.T) {
	h, calls, session := parityPendingHarness(t, parityPendingSnapshot().Files)
	a := h.app
	before := slices.Clone(a.snapshot.Files)
	open := func() {
		t.Helper()
		h.rightClick(t, "example.go")
		h.requireMenuLabels(t, "Move to", "Copy file path", "Show in repository tree", fileManagerName(),
			"Open in external editor", "Open with default application", "Add to pending commit")
		if h.tester.SystemMenu() != nil {
			if err := h.tester.ChooseMenuItem("Move to", "Create group"); err != nil {
				t.Fatal(err)
			}
		} else if !clickDrawnItem(h.tester, "Move to") || !clickDrawnItem(h.tester, "Create group") {
			t.Fatalf("no create group action: %q", h.texts())
		}
		h.refresh()
		if !h.tester.HasText("Selected files will move to the new group.") {
			t.Fatal("missing move hint")
		}
		if err := h.tester.Click("Group name"); err != nil {
			t.Fatal(err)
		}
		h.tester.Type("UI review")
		h.refresh()
	}
	open()
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if a.professionalPending.groups.open || len(a.professionalPending.groups.names) != 0 {
		t.Fatal("Escape applied a draft")
	}
	open()
	if err := h.tester.Click("OK"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	groups := &a.professionalPending.groups
	if groups.open || len(groups.byPath) != 1 || groups.byPath["example.go"] != "UI review" {
		t.Fatalf("unexpected groups: %+v", groups)
	}
	for _, label := range []string{"Collapse Default", "Collapse UI review"} {
		if button, ok := h.tester.AccessByRole(ui.RoleButton, label); !ok || button.Offscreen {
			t.Fatalf("group missing: %s", label)
		}
	}
	if pending, work := paritySectionCounts(a.changeRows); pending != 0 || work != 4 ||
		!slices.Equal(before, a.snapshot.Files) || len(session.recordedRequests()) != 0 {
		t.Fatalf("group creation changed pending or index state: %d/%d", work, pending)
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalChangeGroupInlineFoldAndPendingRoundTrip(t *testing.T) {
	h, calls, session := parityPendingHarness(t, parityPendingSnapshot().Files)
	a := h.app
	before := slices.Clone(a.snapshot.Files)
	if len(a.changesRows) != 4 || !a.changesRows[0].isFile() {
		t.Fatal("ungrouped layout changed")
	}
	pick := a.professionalPickChanges("example.go", false)
	for _, invalid := range []string{" ", "Default", "bad\nname"} {
		if a.assignProfessionalChangeGroup(pick, invalid, true) {
			t.Fatalf("accepted %q", invalid)
		}
	}
	if !a.assignProfessionalChangeGroup(pick, "UI review", true) || a.assignProfessionalChangeGroup(a.professionalPickChanges("example.go", false), " ui REVIEW ", true) {
		t.Fatal("group creation or duplicate check failed")
	}
	h.refresh()
	checkRows := func() {
		t.Helper()
		rows := a.changesRows
		if len(rows) != 6 || !rows[0].groupHeader || rows[0].group != defaultChangeGroup || rows[0].count != 3 ||
			!rows[4].groupHeader || rows[4].group != "UI review" || rows[4].count != 1 || rows[5].file.Path != "example.go" {
			t.Fatalf("unexpected order: %+v", rows)
		}
		if p, w := paritySectionCounts(a.changeRows); p != 0 || w != 4 {
			t.Fatalf("counts %d/%d", p, w)
		}
	}
	checkRows()
	if err := h.tester.Click("Collapse UI review"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if len(a.changesRows) != 5 || !a.changesRows[4].folded || a.changesSelected != 4 || changeRowIndex(a.changeRows, "example.go", false) >= 0 {
		t.Fatal("group click did not fold just the selected group")
	}
	if _, ok := a.selectedChange(); ok {
		t.Fatal("group became a file")
	}
	if p, w := paritySectionCounts(a.changeRows); p != 0 || w != 4 || a.shownChangeFiles() != 3 {
		t.Fatalf("fold counts pending=%d changes=%d visible=%d", p, w, a.shownChangeFiles())
	}
	a.keyboardEnter("changes")
	h.refresh()
	checkRows()
	doubleClickAt(t, h.tester, "example.go")
	h.refresh()
	if !a.professionalPendingContains("example.go") || len(a.stagedRows) != 1 || !a.stagedRows[0].isFile() || len(a.changesRows) != 5 {
		t.Fatal("double click moved the wrong file or lost a group header")
	}
	if empty := a.changesRows[4]; !empty.groupHeader || empty.group != "UI review" || empty.count != 0 || changeCheckable(empty) {
		t.Fatalf("missing empty group: %+v", empty)
	}
	if p, w := paritySectionCounts(a.changeRows); p != 1 || w != 3 || a.shownChangeFiles() != 4 {
		t.Fatalf("empty header changed counts: %d/%d", p, w)
	}
	doubleClickAt(t, h.tester, "example.go")
	h.refresh()
	checkRows()
	if !slices.Equal(before, a.snapshot.Files) || len(session.recordedRequests()) != 0 {
		t.Fatal("group changed snapshot or submitted files")
	}
	pick = a.professionalPickChanges("example.go", false)
	a.snapshot.HeadHash = "new-head"
	h.refresh()
	if len(a.professionalPending.groups.names) != 0 || a.assignProfessionalChangeGroup(pick, "old", true) {
		t.Fatal("old group or menu survived a changed HEAD")
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalChangeGroupEmptyHeadersAndReturnToDefault(t *testing.T) {
	h, calls, session := parityPendingHarness(t, parityPendingSnapshot().Files)
	a := h.app
	before := slices.Clone(a.snapshot.Files)
	if !a.assignProfessionalChangeGroup(a.professionalPickChanges("example.go", false), "UI review", true) {
		t.Fatal("create group")
	}
	if !a.assignProfessionalChangeGroup(a.professionalPickChanges("example.go", false), "", false) {
		t.Fatal("move back to Default")
	}
	checkDefault := func() {
		t.Helper()
		rows := a.changesRows
		if len(rows) != 6 || !rows[0].groupHeader || rows[0].group != defaultChangeGroup || rows[0].count != 4 ||
			!rows[5].groupHeader || rows[5].group != "UI review" || rows[5].count != 0 || len(a.professionalPending.groups.byPath) != 0 {
			t.Fatalf("return to Default: %+v", rows)
		}
		if p, w := paritySectionCounts(a.changeRows); p != 0 || w != 4 || len(a.checkableChangePaths(false)) != 4 {
			t.Fatalf("header counted as file: %d/%d", p, w)
		}
	}
	checkDefault()
	a.fileSearch = "README"
	a.syncChangesPane()
	if len(a.changesRows) != 2 || a.changesRows[0].group != defaultChangeGroup || a.changesRows[1].file.Path != "README.md" {
		t.Fatal("search retained an empty group")
	}
	a.fileSearch = ""
	a.fileStatusFilter = changesStatusUntracked
	a.syncChangesPane()
	if len(a.changesRows) != 2 || a.changesRows[1].file.Path != "notes.txt" {
		t.Fatal("status filter retained an empty group")
	}
	a.fileStatusFilter = changesStatusAll
	a.changesExpanded = false
	a.syncChangesPane()
	if len(a.changesRows) != 0 {
		t.Fatal("group leaked out of collapsed section")
	}
	a.changesExpanded = true
	a.syncChangesPane()
	checkDefault()
	paths := a.checkableChangePaths(false)
	if err := a.professionalPendingMovePaths(paths, true); err != nil {
		t.Fatal(err)
	}
	a.syncChangesPane()
	rows := a.changesRows
	if len(rows) != 2 || !rows[0].groupHeader || rows[0].group != defaultChangeGroup || rows[0].count != 0 ||
		!rows[1].groupHeader || rows[1].group != "UI review" || rows[1].count != 0 || len(a.checkableChangePaths(false)) != 0 {
		t.Fatalf("all pending: %+v", rows)
	}
	if p, w := paritySectionCounts(a.changeRows); p != 4 || w != 0 || a.shownChangeFiles() != 4 {
		t.Fatalf("all pending counts: %d/%d", p, w)
	}
	a.fileSearch = ".txt"
	a.syncChangesPane()
	if len(a.changesRows) != 0 || len(a.stagedRows) != 2 {
		t.Fatal("pending-only search retained work headers")
	}
	a.fileSearch = ""
	if err := a.professionalPendingMovePaths(paths, false); err != nil {
		t.Fatal(err)
	}
	a.syncChangesPane()
	checkDefault()
	if !slices.Equal(a.snapshot.Files, before) || len(session.recordedRequests()) != 0 {
		t.Fatal("returning to Default changed Git state")
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalChangeGroupFoldSearchAndCheckedDrop(t *testing.T) {
	h, calls, _ := parityPendingHarness(t, parityPendingSnapshot().Files)
	a := h.app
	a.changesBatch = changeBatch{mode: true, paths: map[string]bool{"notes.txt": true, "selected.txt": true}}
	if !a.assignProfessionalChangeGroup(a.professionalPickChanges("notes.txt", false), "UI review", true) {
		t.Fatal("assign checked files")
	}
	a.changesBatch.paths["README.md"] = true
	stale := a.professionalPickChanges("README.md", false)
	a.toggleProfessionalChangeGroup(a.changesRows[3])
	a.dropProfessionalPending(stale, true)
	if len(a.professionalPendingPaths()) > 0 || !slices.Equal(a.checkableChangePaths(false), []string{"README.md", "example.go"}) {
		t.Fatal("fold leaked into pending or select all")
	}
	if selected := a.selectedChangeFiles(false); len(selected) != 1 || selected[0].Path != "README.md" {
		t.Fatalf("hidden checks %v", selected)
	}
	a.selectAllChanges(false, true)
	if len(a.selectedChangeFiles(false)) != 2 {
		t.Fatal("select all crossed a folded group")
	}
	a.selectAllChanges(false, false)
	if len(a.selectedChangeFiles(false)) != 0 || !a.changesBatch.paths["notes.txt"] || !a.changesBatch.paths["selected.txt"] {
		t.Fatal("clear visible lost hidden checks")
	}
	a.toggleChangeForBatch(false, "README.md")
	a.fileSearch = ".txt"
	a.syncChangesPane()
	if len(a.changesRows) != 3 || a.changesRows[0].folded || len(a.selectedChangeFiles(false)) != 2 {
		t.Fatalf("search rows %+v", a.changesRows)
	}
	a.navigateChangeSearch(1)
	row, ok := a.selectedChange()
	if !ok || row.group != "UI review" {
		t.Fatal("search selected a header or a hidden file")
	}
	a.fileSearch = ""
	a.syncChangesPane()
	if len(a.changesRows) != 4 || !a.changesRows[3].folded {
		t.Fatal("search discarded fold")
	}
	pick := a.professionalPickChanges("README.md", false)
	a.dropProfessionalPending(pick, true)
	if !slices.Equal(a.professionalPendingPaths(), []string{"README.md"}) || !a.changesBatch.paths["notes.txt"] || !a.changesBatch.paths["selected.txt"] {
		t.Fatal("drag crossed a fold or forgot hidden checks")
	}
	a.dropProfessionalPending(a.professionalPickChanges("README.md", true), false)
	if len(a.professionalPendingPaths()) != 0 || len(a.changesRows) != 4 || !a.changesRows[3].folded {
		t.Fatal("return expanded an unrelated group")
	}
	a.cancelChangeSelection(false)
	a.stageAllShown()
	if !slices.Equal(a.professionalPendingPaths(), []string{"README.md", "example.go"}) {
		t.Fatalf("bulk move reached folded files: %v", a.professionalPendingPaths())
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalChangeGroupKeyboardMenu(t *testing.T) {
	h, calls, _ := parityPendingHarness(t, parityPendingSnapshot().Files)
	a := h.app
	if !a.assignProfessionalChangeGroup(a.professionalPickChanges("example.go", false), "UI review", true) {
		t.Fatal("assign group")
	}
	h.refresh()
	a.fileList.chooseRow(4)
	a.fileList.Focus()
	h.refresh()
	h.tester.Key(ui.Shift, ui.KeyF10)
	h.refresh()
	h.requireMenuLabels(t, "Collapse UI review")
	if h.tester.HasText("Add to pending commit") || h.tester.HasText("Move to") {
		t.Fatal("header inherited a file menu")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	a.fileList.Focus()
	h.refresh()
	h.tester.Key(0, ui.KeyJ)
	h.refresh()
	if file, ok := a.selectedChange(); !ok || file.file.Path != "example.go" {
		t.Fatalf("wrong selection after header: %+v", file)
	}
	h.tester.Key(ui.Shift, ui.KeyF10)
	h.refresh()
	h.requireMenuLabels(t, "Move to", "Copy file path", "Show in repository tree", "Add to pending commit")
	h.chooseMenuItem(t, "Add to pending commit")
	if !slices.Equal(a.professionalPendingPaths(), []string{"example.go"}) {
		t.Fatalf("keyboard menu acted on %v", a.professionalPendingPaths())
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalChangeGroupTreeScopes(t *testing.T) {
	files := parityPendingSnapshot().Files
	for i := range files {
		files[i].Path = "dir/" + files[i].Path
	}
	h, calls, _ := parityPendingHarness(t, files)
	a := h.app
	a.fileTreeMode = true
	a.professionalPending.listOrder = changeOrderName
	a.syncChangesPane()
	if !a.assignProfessionalChangeGroup(a.professionalPickChanges("dir/example.go", false), "UI review", true) {
		t.Fatal("assign group")
	}
	rows := a.changesRows
	if len(rows) != 8 || !rows[1].isDirectory() || !rows[6].isDirectory() || rows[1].treeScope() == rows[6].treeScope() || changeKey(rows, 1) == changeKey(rows, 6) {
		t.Fatalf("directory identities: %+v", rows)
	}
	a.toggleFileTreeDirectory(rows[6].treeScope(), "dir")
	a.syncChangesPane()
	if changeRowIndex(a.changeRows, "dir/example.go", false) >= 0 || changeRowIndex(a.changeRows, "dir/README.md", false) < 0 || len(a.checkableChangePaths(false)) != 3 {
		t.Fatal("same directory folded in both groups")
	}
	a.professionalPendingEnterIndexMode()
	a.syncChangesPane()
	if slices.ContainsFunc(a.changeRows, func(r changeRow) bool { return r.groupHeader || r.group != "" }) {
		t.Fatal("group rows leaked into Git index mode")
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalChangeLocalFileRejectsEscape(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "a b.txt")
	if err := os.WriteFile(file, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := professionalChangeLocalFile(root, "a b.txt"); err != nil || got != file {
		t.Fatalf("regular file: %q %v", got, err)
	}
	for _, name := range []string{"", ".", "../a b.txt", file, ".git/config", "missing"} {
		if _, err := professionalChangeLocalFile(root, name); err == nil {
			t.Fatalf("accepted %q", name)
		}
	}
	if err := os.Symlink(root, filepath.Join(root, "alias")); err == nil {
		if _, err := professionalChangeLocalFile(root, "alias/a b.txt"); err == nil {
			t.Fatal("accepted a symlink in a parent directory")
		}
	}
}
