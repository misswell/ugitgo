package app

import (
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalBranchSwitchLiveRelativeTime(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	now := time.Now()
	a.snapshot.Commits = []repository.Commit{
		{Hash: "different", UnixTimestamp: now.Add(-time.Hour).Unix()},
		{Hash: a.snapshot.HeadHash, UnixTimestamp: now.Add(-9 * time.Minute).Unix()},
	}
	a.branchTips = map[string]repository.BranchTip{}
	a.branchTipsSeq = a.snapshotSeq
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	if !h.tester.Focused(tr("Search branches")) || a.professionalBranchSwitch.selected != "main" ||
		!h.tester.HasText(trf("%d minutes ago", 9)) || !h.tester.HasText(trf("Select a branch to merge into %s", "main")) {
		t.Fatalf("unexpected initial popover: %q", h.texts())
	}
	a.branchTips = map[string]repository.BranchTip{"main": {Unix: now.Add(-12 * time.Minute).Unix()}}
	h.refresh()
	if !h.tester.HasText(trf("%d minutes ago", 12)) || !h.tester.Focused(tr("Search branches")) {
		t.Fatal("late branch time did not update in place with search focus")
	}
}

func TestProfessionalBranchCreateFilterAndWorktree(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.openBranchForm("")
	h.refresh()
	create := func() ui.AccessInfo {
		return parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, tr("Create branch"))
	}
	check := parityBranchSwitchAccessible(t, h.tester, ui.RoleCheckBox, tr("New worktree"))
	if !h.tester.Focused(tr("Branch name")) || !create().Disabled || a.newBranchBase != "main" || check.Checked {
		t.Fatal("expected name focus, main, disabled Create and unchecked worktree")
	}
	h.tester.Type("topic")
	h.refresh()
	h.clickAndSettle(t, tr("Search branches"))
	h.tester.Type("fea")
	h.refresh()
	if !create().Disabled || a.newBranchBase != "main" {
		t.Fatal("filtering silently selected a base or allowed submission")
	}
	h.clickAndSettle(t, "feature")
	if a.newBranchBase != "feature" || create().Disabled {
		t.Fatal("choosing the filtered base did not enable creation")
	}
	parityBranchSwitchClick(t, h.tester, ui.RoleCheckBox, tr("New worktree"))
	h.refresh()
	clickProfessionalButton(t, h.tester, tr("Create branch"))
	h.refresh()
	if a.showBranchForm || !a.showWorktreeForm || a.worktreeBranch != "topic" || a.worktreeBase != "refs/heads/feature" ||
		a.worktreeTrack || !a.worktreeOpenAfter || calls.has("branch:topic:feature") || calls.has("checkout:feature") {
		t.Fatal("expected a prefilled worktree confirmation without a branch mutation")
	}
}

func TestProfessionalBranchWorktreePreservesCommitBase(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Files = nil
	commit := repository.Commit{Hash: "0123456789abcdef0123456789abcdef01234567"}
	a.checkoutCommitAsBranch(commit)
	if !a.showBranchForm || a.newBranchBase != commit.Hash {
		t.Fatal("commit menu did not pass the selected commit to the branch form")
	}
	a.newBranchName = "topic"
	a.prepareProfessionalBranchWorktree()
	if !a.showWorktreeForm || a.worktreeBase != commit.Hash || a.worktreeBranch != "topic" ||
		a.worktreeTrack || !a.worktreeOpenAfter || calls.has("branch:topic:"+commit.Hash) {
		t.Fatalf("unexpected worktree preparation for commit: base=%q branch=%q", a.worktreeBase, a.worktreeBranch)
	}
}

func TestProfessionalBranchWorktreeBaseRefs(t *testing.T) {
	const fullHash = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	a := &app{}
	a.snapshot.Branch = "main"
	a.snapshot.Branches = []repository.Branch{{Name: "feature/demo"}, {Name: "deadbeef"}, {Name: fullHash}}
	for _, tc := range []struct{ base, want string }{
		{"main", "refs/heads/main"},
		{"feature/demo", "refs/heads/feature/demo"},
		{"deadbeef", "refs/heads/deadbeef"},
		{fullHash, fullHash},
		{"HEAD", "HEAD"},
		{"refs/heads/main", "refs/heads/main"},
		{"refs/tags/v1.2", "refs/tags/v1.2"},
		{"refs/remotes/origin/feature/demo", "refs/remotes/origin/feature/demo"},
		{"abc1234", "abc1234"},
		{"HEAD~2", "HEAD~2"},
	} {
		if got := a.professionalBranchWorktreeBase(tc.base); got != tc.want {
			t.Errorf("base %q became %q, want %q", tc.base, got, tc.want)
		}
	}
}

func TestProfessionalMergePickerRequiresExplicitSource(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	h.app.professionalShortcutChooseBranch(false)
	h.refresh()
	if h.app.confirm == nil || !h.app.confirm.disabled {
		t.Fatal("merge must wait for an explicit source")
	}
	h.tester.Key(0, ui.KeyEnter)
	h.refresh()
	if h.app.confirm == nil || !h.app.confirm.disabled || calls.has("merge:feature") {
		t.Fatal("Enter bypassed the empty-source guard")
	}
}
