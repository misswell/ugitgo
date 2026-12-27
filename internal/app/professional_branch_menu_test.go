package app

import (
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/hooks"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalBranchDrawerHeaderAndSearch(t *testing.T) {
	for _, test := range []struct {
		name  string
		width float32
		empty bool
	}{
		{"default", professionalAuxWidthDefault, false},
		{"empty", professionalAuxWidthDefault, true},
		{"minimum", paneMinSize, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := menuTestApp(t)
			a := h.app
			a.professional.auxWidth = test.width
			if test.empty {
				a.snapshot.Branches = nil
				a.snapshot.Remotes = nil
				a.snapshotSeq++
			}
			h.refresh()
			clickProfessionalButton(t, h.tester, "Branches")
			h.settle(t)
			field := parityBranchSwitchAccessible(t, h.tester, ui.RoleTextField, "Search branches")
			var previous ui.Rect
			var tools ui.Rect
			for _, label := range []string{"New branch", "Refresh branches", "Filter branches", "Branch tools"} {
				// PopoverMenuButton exposes the gear as a menu button.
				var box ui.Rect
				if label == "Branch tools" {
					for _, role := range []ui.AccessRole{ui.RoleMenuButton, ui.RolePopUpButton, ui.RoleButton} {
						if item, ok := h.tester.AccessByRole(role, label); ok && !item.Disabled && !item.Offscreen {
							tools = item.Bounds
							break
						}
					}
					box = tools
				} else {
					box = professionalButtonBounds(t, h.tester, label)
				}
				if box.Y+box.H > field.Bounds.Y || box.W < iconButtonWidth-1 || box.H < iconButtonHeight-1 {
					t.Fatalf("%s missing its full hit area above search: %+v", label, box)
				}
				if previous.W > 0 {
					sameLine := box.Y == previous.Y && box.X >= previous.X+previous.W
					wrapped := test.width == paneMinSize && box.Y >= previous.Y+previous.H
					if !sameLine && !wrapped {
						t.Fatalf("%s out of order: previous=%+v current=%+v", label, previous, box)
					}
				}
				previous = box
			}
			h.tester.ClickAt(ui.Point{X: tools.X + tools.W/2, Y: tools.Y + tools.H/2})
			h.tester.Frame()
			h.requireMenuLabels(t, "Manage branches", "Group by prefix")
			h.press(t, ui.KeyEscape)
			clickProfessionalButton(t, h.tester, "Filter branches")
			h.refresh()
			if !a.branchListFilterOpen {
				t.Fatal("filter did not open")
			}
			a.closeBranchListFilter()
			h.refresh()
			if !test.empty {
				before := a.snapshotSeq
				clickProfessionalButton(t, h.tester, "Refresh branches")
				h.waitFor(t, "branch refresh", func() bool { return !a.actionBusy && a.snapshotSeq > before })
			}
			clickProfessionalButton(t, h.tester, "New branch")
			h.refresh()
			if !a.showBranchForm || a.newBranchBase != "main" || !h.tester.Focused("Branch name") {
				t.Fatal("missing focused new branch form")
			}
		})
	}
}

func TestProfessionalBranchDrawerMenuOrderAndTagTarget(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Branches[1] = repository.Branch{Name: "feature/demo"}
	a.snapshotSeq++
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	h.rightClick(t, "feature/demo")
	want := []string{"Checkout", "Fast-forward", "Push to…", "Track remote branch", "Create branch", "Create tag", "Merge request",
		"Merge into current", "Rebase current onto this", "Compare with current branch", "Open in new worktree",
		"Remove branch worktree", "Rename", "Delete branch", "Open in graph", "Copy branch name"}
	h.requireMenuLabels(t, want...)
	var previous float32 = -1
	for _, label := range want {
		item := drawnMenuItemAccess(t, h.tester, label)
		if item.Bounds.Y <= previous {
			t.Fatalf("%s is out of order", label)
		}
		previous = item.Bounds.Y
		if (label == "Fast-forward" || label == "Remove branch worktree") && !item.Disabled {
			t.Fatalf("unsafe %s enabled", label)
		}
	}
	h.chooseMenuItem(t, "Create tag")
	if !a.showTagForm || a.tagRef != "refs/heads/feature/demo" {
		t.Fatalf("wrong target %q", a.tagRef)
	}
	a.tagName = "release"
	a.beginCreateTag()
	h.waitForCall(t, calls, "tag:release:refs/heads/feature/demo")
}

func TestProfessionalBranchDrawerUpstreamUsesClickedBranch(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Remotes[0].Branches = []repository.RemoteBranch{{Name: "feature/menus", RemoteName: "origin"}}
	a.snapshotSeq++
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	h.rightClick(t, "feature")
	h.chooseMenuItem(t, "Track remote branch")
	if a.confirm == nil || a.confirm.message != "feature" || calls.has("set-upstream:origin:feature/menus:feature") {
		t.Fatal("missing tracking confirmation")
	}
	a.acceptConfirm()
	h.waitForCall(t, calls, "set-upstream:origin:feature/menus:feature")
}

func TestProfessionalBranchManagerRemoteTagAndHeadDate(t *testing.T) {
	h, _ := branchManagerHarness(t)
	a := h.app
	delete(a.branchTips, "main")
	a.snapshot.Commits[1].Hash = a.snapshot.HeadHash
	a.snapshot.Commits[0].Hash = "other"
	a.snapshot.Commits[1].UnixTimestamp = 1234
	if rows := a.branchManager.list(a).rows; len(rows) == 0 || rows[0].unix != 1234 {
		t.Fatal("manager did not find the actual HEAD")
	}
	h.clickAndSettle(t, "Remote branches")
	h.clickAndSettle(t, "Branch actions for origin/topic/old")
	h.chooseMenuItem(t, "Create tag")
	if a.branchManager != nil || !a.showTagForm || a.tagRef != "refs/remotes/origin/topic/old" {
		t.Fatalf("unexpected tag target %q", a.tagRef)
	}
}

func TestProfessionalBranchPushReviewHonorsHooks(t *testing.T) {
	a, h, git := hookRepo(t)
	a.settings.Hooks = only(hooks.KindWIP, hooks.Block, nil)
	git("branch", "feature/topic")
	before := git("ls-remote", "origin")
	a.openProfessionalBranchPush("feature/topic")
	h.waitFor(t, "selected branch preview", func() bool { return a.confirm != nil && !a.confirm.disabled })
	if !strings.Contains(a.confirm.notice().text(), "origin/feature/topic") || !strings.Contains(a.confirm.notice().text(), "WIP") {
		t.Fatal("preview does not identify the selected branch and its commits")
	}
	a.acceptConfirm()
	h.waitFor(t, "push blocked", func() bool { return a.confirm != nil && a.confirm.settled })
	if !a.confirm.disabled || a.confirm.confirmLabel != "Blocked by a hook" || before != git("ls-remote", "origin") {
		t.Fatal("branch push bypassed the hook")
	}
}

func TestProfessionalBranchPushRemoteSelectionRereadsPreview(t *testing.T) {
	a, h, git := hookRepo(t)
	remote := t.TempDir()
	git("init", "-q", "--bare", "--initial-branch=main", remote)
	git("remote", "add", "second", remote)
	a.snapshot.Remotes = append(a.snapshot.Remotes, repository.Remote{Name: "second"})
	a.openProfessionalBranchPush("main")
	h.waitFor(t, "origin review", func() bool {
		return a.confirm != nil && !a.confirm.disabled && strings.Contains(a.confirm.notice().text(), "origin/main")
	})
	h.clickAndSettle(t, "Select a remote")
	h.clickAndSettle(t, "second")
	h.waitFor(t, "second review", func() bool {
		return a.confirm != nil && !a.confirm.disabled && strings.Contains(a.confirm.notice().text(), "second/main")
	})
	a.cancelConfirm()
	if git("ls-remote", "second") != "" {
		t.Fatal("changing the destination published the branch")
	}
}

func TestProfessionalBranchDrawerStaleMenuCannotTargetNewRow(t *testing.T) {
	h := menuTestApp(t)
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	h.rightClick(t, "feature")
	h.requireMenuLabels(t, "Create tag")
	h.app.snapshotSeq++
	h.chooseMenuItem(t, "Create tag")
	if h.app.showTagForm {
		t.Fatal("stale branch action opened a tag form")
	}
}

func TestProfessionalBranchDrawerOccupiedBranchKeepsSafeActions(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.snapshot.Worktrees = append(a.snapshot.Worktrees, repository.Worktree{
		Branch: "feature", Path: "/work/feature", Locked: true,
	})
	a.snapshotSeq++
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	h.rightClick(t, "feature")
	for _, label := range []string{"Checkout", "Remove branch worktree", "Delete branch"} {
		if !drawnMenuItemAccess(t, h.tester, label).Disabled {
			t.Fatalf("%s enabled for an occupied, locked branch", label)
		}
	}
	h.chooseMenuItem(t, "Create branch")
	if !a.showBranchForm || a.newBranchBase != "refs/heads/feature" || a.snapshot.Branch != "main" {
		t.Fatal("creating a new branch lost the clicked base or switched HEAD")
	}
}
