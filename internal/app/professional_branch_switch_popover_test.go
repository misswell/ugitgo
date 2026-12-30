package app

import (
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalBranchSwitchAnchoredPopoverAndSelectedMerge(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Branches = append(a.snapshot.Branches, repository.Branch{Name: "feature/demo", DisplayName: "feature/demo"})
	a.snapshotSeq++
	a.session = fakeSession{snapshot: a.snapshot, calls: calls}
	h.refresh()
	anchor := parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, "Switch branch")
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	panel := parityBranchSwitchAccessible(t, h.tester, ui.RoleDialog, "Switch branch")
	if panel.Bounds.W != 666 || absF(panel.Bounds.Center().X-anchor.Bounds.Center().X) > 1 || panel.Bounds.X > anchor.Bounds.X+anchor.Bounds.W || panel.Bounds.X+panel.Bounds.W < anchor.Bounds.X ||
		panel.Bounds.Y < anchor.Bounds.Y+anchor.Bounds.H-1 {
		t.Fatalf("branch panel %+v is not centered below its anchor %+v", panel.Bounds, anchor.Bounds)
	}
	if !h.tester.Focused("Search branches") {
		t.Fatal("branch filter did not receive focus")
	}
	merge := parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, "Merge into current")
	if !merge.Disabled {
		t.Fatal("merge was enabled for the current branch")
	}
	count := 0
	for _, node := range h.tester.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == "Merge into current" && !node.Offscreen {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("got %d visible merge buttons, want one", count)
	}
	h.tester.Type("feature/demo")
	h.refresh()
	merge = parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, "Merge into current")
	if merge.Disabled {
		t.Fatal("filtered non-current branch cannot be merged")
	}
	parityBranchSwitchClick(t, h.tester, ui.RoleButton, "Merge into current")
	h.refresh()
	if a.confirm == nil || !strings.Contains(a.confirm.message, "feature/demo") {
		t.Fatalf("merge confirmation does not target the selected full ref: %+v", a.confirm)
	}
	if calls.has("merge:feature/demo") {
		t.Fatal("merge ran before confirmation")
	}
	h.clickButton(t, "Cancel")
	h.refresh()
	if a.confirm != nil || !a.professionalBranchSwitch.open {
		t.Fatal("cancel did not return to the branch panel")
	}
	if err := h.tester.Click("Search branches"); err != nil {
		t.Fatalf("focus branch filter: %v", err)
	}
	h.tester.Key(ui.Cmd, ui.KeyA)
	h.tester.Type("no-such-branch")
	h.refresh()
	merge = parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, "Merge into current")
	if !merge.Disabled {
		t.Fatal("merge remained enabled with no matching branch")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if a.professionalBranchSwitch.open {
		t.Fatal("Escape did not close the branch panel")
	}
}

func TestProfessionalBranchSwitchToolActions(t *testing.T) {
	h := menuTestApp(t)
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	a := h.app
	click := func(label string) {
		t.Helper()
		if err := h.tester.Click(label); err != nil {
			t.Fatal(err)
		}
		h.refresh()
	}
	click("Sort branches")
	h.chooseMenuItem(t, "Name (A–Z)")
	if !a.professionalBranchSwitch.open || a.branchSortKey() != branchSortName ||
		parityBranchSwitchAccessible(t, h.tester, ui.RoleListItem, "feature").Bounds.Y >= parityBranchSwitchAccessible(t, h.tester, ui.RoleListItem, "main (local)").Bounds.Y {
		t.Fatal("sorting did not reorder the open picker")
	}
	click("Filter branches")
	click("Switch options")
	click("Filter by status")
	h.chooseMenuItem(t, "No upstream")
	if a.professionalBranchSwitch.status != "" {
		t.Fatal("status applied before confirmation")
	}
	click("Apply switch options")
	items := a.professionalBranchSwitchItems()
	if len(items) != 1 || items[0].Branch.Name != "feature" || a.professionalBranchSwitch.selected != "feature" || a.branchListFilterApplied.active() {
		t.Fatalf("filter must stay local and select a visible branch: %+v", items)
	}
	click("Filter branches")
	click("Switch options")
	click("Filter by status")
	h.chooseMenuItem(t, "Any state")
	click("Apply switch options")
	before := a.snapshotSeq
	click("Refresh branches")
	h.waitFor(t, "switcher refresh", func() bool { return !a.actionBusy && a.snapshotSeq > before })
	click("New branch")
	if !a.showBranchForm || a.professionalBranchSwitch.open || a.newBranchBase != "main" {
		t.Fatal("new branch did not open from HEAD")
	}
}

func TestProfessionalBranchSwitchFiveAlignedTools(t *testing.T) {
	h := menuTestApp(t)
	h.tester.Resize(1024, 660)
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	panel := parityBranchSwitchAccessible(t, h.tester, ui.RoleDialog, "Switch branch").Bounds
	labels := []string{"Sort branches", "New branch", "Refresh branches", "Filter branches", "Manage branches"}
	lastX, top := float32(-1), float32(-1)
	for _, label := range labels {
		count := 0
		var box ui.Rect
		for _, node := range h.tester.AccessAll() {
			if (node.Role == ui.RoleButton || node.Role == ui.RoleMenuButton) && node.Name == tr(label) && !node.Offscreen &&
				node.Bounds.X >= panel.X && node.Bounds.X+node.Bounds.W <= panel.X+panel.W &&
				node.Bounds.Y >= panel.Y && node.Bounds.Y < panel.Y+50 {
				count++
				box = node.Bounds
			}
		}
		if count != 1 || box.W < 20 || box.H < 20 || box.X <= lastX || (top >= 0 && absF(box.Y-top) > 1) {
			t.Fatalf("tool %q not aligned exactly once: count=%d bounds=%+v", label, count, box)
		}
		lastX, top = box.X, box.Y
	}
	for _, node := range h.tester.AccessAll() {
		if (node.Name == tr("Filter by status") || node.Name == tr("Switch options")) && !node.Offscreen && node.Bounds.Y >= panel.Y && node.Bounds.Y < panel.Y+50 {
			t.Fatalf("secondary action remains in toolbar: %+v", node)
		}
	}
}

func TestProfessionalBranchSwitchContextMenuAndManager(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	h.rightClick(t, "feature")
	h.requireMenuLabels(t, "Checkout", "Fast-forward", "Push to…", "Track remote branch", "Create branch", "Create tag", "Merge request", "Merge into current", "Rebase current onto this", "Compare with current branch", "Open in new worktree", "Remove branch worktree", "Rename", "Delete branch", "Open in graph", "Copy branch name")
	if calls.has("checkout:feature") {
		t.Fatal("right click switched branch")
	}
	if !a.professionalBranchSwitch.open {
		t.Fatal("opening the context menu closed the switcher")
	}
	h.chooseMenuItem(t, "Create tag")
	h.refresh()
	if !a.showTagForm || a.tagRef != "refs/heads/feature" || a.professionalBranchSwitch.open {
		t.Fatalf("tag action targeted wrong branch: ref=%q", a.tagRef)
	}
}

func TestProfessionalBranchSwitchRemoteFilterAndManager(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.snapshot.Remotes = nil
	a.snapshotSeq++
	h.refresh()
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	if err := h.tester.Click("Filter branches"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if !h.tester.HasText(tr("No Remote Found")) {
		t.Fatal("missing empty remote notice")
	}
	ok := parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, tr("OK"))
	if !ok.Disabled {
		t.Fatal("remote confirmation enabled without remotes")
	}
	if err := h.tester.Click(tr("Cancel")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	a.snapshot.Remotes = []repository.Remote{{Name: "origin"}, {Name: "upstream"}}
	a.snapshot.Branches[0].UpstreamRemote = "origin"
	a.snapshot.Branches[1].UpstreamRemote = "upstream"
	a.snapshotSeq++
	h.refresh()
	if err := h.tester.Click("Filter branches"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if err := h.tester.Click("upstream"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if a.professionalBranchSwitch.remote != "" {
		t.Fatal("remote applied before confirmation")
	}
	if err := h.tester.Click(tr("Cancel")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if a.professionalBranchSwitch.remote != "" {
		t.Fatal("cancel applied remote selection")
	}
	if err := h.tester.Click(tr("Filter branches")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if err := h.tester.Click("upstream"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	h.press(t, ui.KeyEscape)
	if a.professionalBranchSwitch.remote != "" || !a.professionalBranchSwitch.open {
		t.Fatal("Escape changed filter or closed the switcher")
	}
	if err := h.tester.Click(tr("Filter branches")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if err := h.tester.Click("upstream"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if err := h.tester.Click(tr("OK")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if items := a.professionalBranchSwitchItems(); len(items) != 1 || items[0].Branch.Name != "feature" {
		t.Fatalf("remote filter: %+v", items)
	}
	if err := h.tester.Click("Manage branches"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if a.branchManager == nil || a.professionalBranchSwitch.open {
		t.Fatal("gear did not open branch manager")
	}
}

func TestProfessionalBranchSwitchLocalOptionsWithoutRemotes(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.snapshot.Remotes = nil
	a.snapshotSeq++
	h.refresh()
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	openOptions := func() {
		t.Helper()
		if err := h.tester.Click(tr("Filter branches")); err != nil {
			t.Fatal(err)
		}
		h.refresh()
		if err := h.tester.Click(tr("Switch options")); err != nil {
			t.Fatal(err)
		}
		h.refresh()
	}
	openOptions()
	if err := h.tester.Click(tr("Filter by status")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	h.chooseMenuItem(t, tr("No upstream"))
	if err := h.tester.Click(tr("Double-click to switch branches")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if err := h.tester.Click(tr("Cancel")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if a.professionalBranchSwitch.status != "" || a.professionalBranchSwitch.doubleClickSwitch || a.settings.BranchSwitchDoubleClick {
		t.Fatal("cancel applied the local options")
	}
	openOptions()
	if err := h.tester.Click(tr("Filter by status")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	h.chooseMenuItem(t, tr("No upstream"))
	if err := h.tester.Click(tr("Double-click to switch branches")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if err := h.tester.Click(tr("Apply switch options")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if a.professionalBranchSwitch.status != "none" || !a.professionalBranchSwitch.doubleClickSwitch || !a.settings.BranchSwitchDoubleClick {
		t.Fatal("local options could not be applied without remotes")
	}
}

func TestProfessionalBranchSwitchResizeIsRemembered(t *testing.T) {
	h := menuTestApp(t)
	h.tester.Resize(1024, 660)
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	before := parityBranchSwitchAccessible(t, h.tester, ui.RoleDialog, "Switch branch").Bounds
	var handle ui.Rect
	for _, node := range h.tester.AccessAll() {
		if node.Name == tr("Drag to resize") && !node.Offscreen && node.Bounds.X >= before.X+before.W-24 && node.Bounds.Y >= before.Y+before.H-24 && node.Bounds.X+node.Bounds.W <= before.X+before.W && node.Bounds.Y+node.Bounds.H <= before.Y+before.H {
			handle = node.Bounds
		}
	}
	if handle.W < 14 || handle.H < 14 {
		t.Fatalf("resize handle is not usable at the panel corner: panel=%+v handle=%+v", before, handle)
	}
	start := ui.Point{X: before.X + before.W - 6, Y: before.Y + before.H - 6}
	h.tester.Drag(start, ui.Point{X: start.X + 30, Y: start.Y - 100})
	h.refresh()
	after := parityBranchSwitchAccessible(t, h.tester, ui.RoleDialog, "Switch branch").Bounds
	if after.W <= before.W || after.H >= before.H {
		t.Fatalf("resize: before=%+v after=%+v", before, after)
	}
	if h.app.settings.BranchSwitchWidth <= 0 || h.app.settings.BranchSwitchHeight <= 0 {
		t.Fatal("resized dimensions were not saved in settings")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	again := parityBranchSwitchAccessible(t, h.tester, ui.RoleDialog, "Switch branch").Bounds
	if again.W != after.W || again.H != after.H {
		t.Fatalf("size was not remembered: after=%+v reopened=%+v", after, again)
	}
}

func TestProfessionalBranchSwitchCompactShellSizeAndResize(t *testing.T) {
	shell, tester, _, _ := newShellShot(t, true, defaultTheme)
	tester.Resize(1024, 660)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyB)
	tester.Frame()
	before := parityBranchSwitchAccessible(t, tester, ui.RoleDialog, tr("Switch branch")).Bounds
	if before.W != 352 || before.H != 528 {
		t.Fatalf("compact shell switcher = %+v, want 352 x 528", before)
	}
	start := ui.Point{X: before.X + before.W - 6, Y: before.Y + before.H - 6}
	tester.Drag(start, ui.Point{X: start.X + 24, Y: start.Y - 80})
	tester.Frame()
	after := parityBranchSwitchAccessible(t, tester, ui.RoleDialog, tr("Switch branch")).Bounds
	if after.W <= before.W || after.H >= before.H {
		t.Fatalf("compact shell resize: before=%+v after=%+v", before, after)
	}
	if shell.activeApp().settings.BranchSwitchWidth <= 0 || shell.activeApp().settings.BranchSwitchHeight <= 0 {
		t.Fatal("compact shell resize was not saved")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyB)
	tester.Frame()
	reopened := parityBranchSwitchAccessible(t, tester, ui.RoleDialog, tr("Switch branch")).Bounds
	if reopened.W != after.W || reopened.H != after.H {
		t.Fatalf("compact shell size was not restored: after=%+v reopened=%+v", after, reopened)
	}
}
