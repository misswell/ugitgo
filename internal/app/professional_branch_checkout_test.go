package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

type checkoutChoiceFixture struct {
	fakeSession
	plan repository.BranchSwitchBlock
}

func (f checkoutChoiceFixture) TrySwitchBranch(_ context.Context, name string) error {
	f.calls.record("try:" + name)
	if name != f.plan.Target {
		return errors.New("unexpected branch")
	}
	return fmt.Errorf("checkout: %w", &f.plan)
}

func (f checkoutChoiceFixture) ResolveBranchSwitch(_ context.Context, plan repository.BranchSwitchBlock, choice repository.BranchSwitchChoice) error {
	if plan != f.plan {
		return errors.New("plan changed")
	}
	f.calls.record(fmt.Sprintf("resolve:%s:%d", plan.Target, choice))
	return nil
}

func blockedBranchSwitch(t *testing.T, language string) (*harness, *callRecorder) {
	t.Helper()
	old := currentLanguage
	currentLanguage = language
	t.Cleanup(func() { currentLanguage = old })
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.settings.Language, currentLanguage = language, language
	target := "feature"
	if language == "zh-Hans" {
		target = "release"
		a.snapshot.Branches[1].Name, a.snapshot.Branches[1].DisplayName = target, target
	}
	a.session = checkoutChoiceFixture{
		fakeSession: fakeSession{snapshot: a.snapshot, calls: calls},
		plan:        repository.BranchSwitchBlock{Source: "main", Head: a.snapshot.HeadHash, Target: target, TargetHead: "new", State: "dirty"},
	}
	a.setWorkspaceTab(sectionChanges)
	h.refresh()
	h.settle(t)
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	parityBranchSwitchClick(t, h.tester, ui.RoleListItem, target)
	h.waitFor(t, "blocked checkout prompt", func() bool { return !a.actionBusy && calls.has("try:"+target) })
	h.refresh()
	h.settle(t)
	if a.actionError != "" || a.confirm == nil || !a.confirm.branchSwitch || *a.confirm.choice != 0 || a.professionalBranchSwitch.open {
		t.Fatalf("expected a single stash-first prompt, message=%q confirm=%+v", a.actionError, a.confirm)
	}
	return h, calls
}

func TestProfessionalBranchCheckoutChoiceDialog(t *testing.T) {
	for i, label := range []string{"Keep my changes in Stashed Changes", "Bring my changes to feature", "Discard local changes"} {
		t.Run(label, func(t *testing.T) {
			h, calls := blockedBranchSwitch(t, "en")
			a := h.app
			r := parityBranchSwitchAccessible(t, h.tester, ui.RoleRadio, label)
			h.tester.MoveTo(ui.Point{X: r.Bounds.X + 10, Y: r.Bounds.Y + 10})
			h.refresh()
			if *a.confirm.choice != 0 {
				t.Fatal("hover changed the pending action")
			}
			parityBranchSwitchClick(t, h.tester, ui.RoleRadio, label)
			h.refresh()
			call := fmt.Sprintf("resolve:feature:%d", i)
			if *a.confirm.choice != i || calls.has(call) || calls.has("checkout:feature") {
				t.Fatalf("choice ran before OK or targeted the wrong row: %v", calls.all())
			}
			h.clickButton(t, "OK")
			h.waitForCall(t, calls, call)
			if a.confirm != nil || parityBranchSwitchCallCount(calls, call) != 1 {
				t.Fatalf("incorrect submission: %v", calls.all())
			}
		})
	}
}

func TestProfessionalBranchCheckoutChineseDimensionsAndCancel(t *testing.T) {
	h, calls := blockedBranchSwitch(t, "zh-Hans")
	tt := h.tester
	if dir := os.Getenv("MYGO_SHOTS"); dir != "" {
		saveScreenshot(t, dir, "branch-switch-choices-zh", tt)
	}
	dialog := parityBranchSwitchAccessible(t, tt, ui.RoleDialog, "请选择")
	if dialog.Bounds.W != 500 || dialog.Bounds.Y != titleBarHeight+50 {
		t.Fatalf("branch dialog: %+v", dialog.Bounds)
	}
	bottom := dialog.Bounds.Y + 39 + 20 // Header and top inset.
	for i, label := range []string{"保留我的修改在“储藏的变更”中", "把我的修改带到release", "放弃变更"} {
		row := parityBranchSwitchAccessible(t, tt, ui.RoleRadio, label).Bounds
		// The first description takes one or two 18-point lines depending
		// on the available Chinese font. Only this row has a top border.
		validHeight := row.H == 57
		if i == 0 {
			validHeight = row.H == 58 || row.H == 76
		}
		if row.X != dialog.Bounds.X+20 || row.W != 460 || !validHeight || row.Y != bottom {
			t.Fatalf("%s row: %+v previous bottom %v", label, row, bottom)
		}
		bottom = row.Y + row.H
	}
	if bottom+20+46 != dialog.Bounds.Y+dialog.Bounds.H {
		t.Fatalf("unexpected bottom inset or footer height: list bottom=%v dialog=%+v", bottom, dialog.Bounds)
	}
	close := parityBranchSwitchAccessible(t, tt, ui.RoleButton, "关闭").Bounds
	ok := parityBranchSwitchAccessible(t, tt, ui.RoleButton, "确定").Bounds
	if ok.W != 120 || close.W != 120 || ok.H != 25 || close.H != 25 || ok.Y != close.Y || close.X+close.W+5 != ok.X || bottom >= close.Y {
		t.Fatalf("button placement: close=%+v ok=%+v list bottom=%v", close, ok, bottom)
	}
	parityBranchSwitchClick(t, tt, ui.RoleRadio, "放弃变更")
	h.refresh()
	h.clickButton(t, "关闭")
	h.settle(t)
	if h.app.confirm != nil || calls.has("resolve:release:2") || h.app.snapshot.Branch != "main" {
		t.Fatalf("close changed the worktree: %v", calls.all())
	}
}

func TestProfessionalBranchCheckoutStalePlanAndConflictNavigation(t *testing.T) {
	h, calls := blockedBranchSwitch(t, "en")
	a := h.app
	a.snapshot.HeadHash = "changed"
	a.acceptConfirm()
	h.refresh()
	if a.actionBusy || calls.has("resolve:feature:0") || a.handleBranchSwitchResult(errors.New("permission denied")) {
		t.Fatal("ran a stale plan or swallowed an unrelated failure")
	}
	a.snapshot.Files = []repository.File{{Path: "bootstrap.yml", Status: "UU", Unstaged: true, HasMergeConflicts: true, Tracked: true}}
	a.fileSearch = "unrelated"
	a.mergeExpanded = false
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	h.settle(t)
	if !a.handleBranchSwitchResult(repository.ErrBranchSwitchConflicts) {
		t.Fatal("carry conflict was not handled")
	}
	if got := a.checkoutConflictMessage(a.snapshot.Files[0]); got != "Current is main. Incoming is your local version from before the switch. A backup is in Stashed Changes." {
		t.Fatalf("missing conflict provenance: %s", got)
	}
	h.clickButton(t, "View conflicts")
	h.refresh()
	selected, ok := a.selectedChange()
	if !ok || a.workspaceTab != sectionChanges || !selected.merge || selected.file.Path != "bootstrap.yml" || calls.has("stage:bootstrap.yml") {
		t.Fatalf("conflict not safely revealed: %+v", selected)
	}
}

func TestProfessionalBranchCheckoutUntrackedRecovery(t *testing.T) {
	h, _ := reviewStashDrawer(t)
	a := h.app
	a.toggleProfessionalChangesStash()
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	h.settle(t)
	recovery := &repository.BranchSwitchRecovery{
		Backup: "bbbb2222", Cause: errors.New("could not restore untracked files"), Untracked: true,
	}
	a.repositoryDetailsLoading = true
	if !a.handleBranchSwitchResult(fmt.Errorf("checkout: %w", recovery)) {
		t.Fatal("untracked collision did not offer the saved files")
	}
	h.refresh()
	a.acceptConfirm()
	if a.confirm == nil || a.professionalChangesStashOpen {
		t.Fatal("opened a stale stash list while refresh was pending")
	}
	a.repositoryDetailsLoading = false
	h.refresh()
	h.clickButton(t, "Review backup")
	h.waitFor(t, "specific backup for review", func() bool {
		return a.professionalStashDrawer() && a.selectedStash == 1 && a.selectedStashRow == 1 && h.tester.HasText("older work")
	})
	a.toggleProfessionalChangesStash()
	h.refresh()
	h.settle(t)
	if !a.handleBranchSwitchResult(recovery) {
		t.Fatal("missing recovery on second attempt")
	}
	a.snapshot.Stashes = a.snapshot.Stashes[:1]
	a.acceptConfirm()
	if a.professionalChangesStashOpen || a.actionBusy {
		t.Fatal("opened another stash in place of a removed backup")
	}
}
