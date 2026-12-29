package app

import (
	"context"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalHistoryJumpStopsScrollingAfterLayout(t *testing.T) {
	scrolls := 0
	tt := ui.NewTester(func() {
		newUI()
		navButton(tr("History")).OnClick(handler(func() {
			scrollAfterFrames(func() { scrolls++ })
		}))
	}, 480, 240)
	t.Cleanup(tt.Close)
	for jump := 1; jump <= 3; jump++ {
		if err := tt.Click(tr("History")); err != nil {
			t.Fatal(err)
		}
		tt.Advance(100 * time.Millisecond)
		if scrolls != jump*3 {
			t.Fatalf("jump %d: got %d scrolls, want one immediate and two layout corrections per jump", jump, scrolls)
		}
		before := uiRevision().Peek()
		for range 120 {
			tt.Frame()
		}
		if scrolls != jump*3 || uiRevision().Peek() != before {
			t.Fatalf("idle history scheduled more scrolling or redraws after jump %d", jump)
		}
	}
}

type drawerHistorySession struct {
	fakeSession
	tip     repository.Commit
	started chan struct{}
	release chan struct{}
}

func (s drawerHistorySession) SearchCommits(ctx context.Context, f repository.CommitFilter) ([]repository.Commit, error) {
	if f.Branch != "refs/heads/feature/guide" {
		return s.fakeSession.SearchCommits(ctx, f)
	}
	if f.Limit == 1 {
		s.calls.record("tip:" + f.Branch)
		if s.started != nil {
			close(s.started)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-s.release:
			}
		}
		return []repository.Commit{s.tip}, nil
	}
	return []repository.Commit{s.tip, s.snapshot.Commits[0]}, nil
}

func drawerHistoryHarness(t *testing.T, offPage bool) (*harness, *callRecorder) {
	t.Helper()
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Branches[1] = repository.Branch{Name: "feature/guide"}
	tip := repository.Commit{Hash: "ddd07f87", ShortHash: "ddd07f87", Subject: "Guide"}
	if !offPage {
		a.snapshot.Commits[1] = tip
	}
	a.snapshotSeq++
	a.historyFilter.reset()
	a.session = drawerHistorySession{fakeSession: fakeSession{snapshot: a.snapshot, calls: calls}, tip: tip}
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	if a.workspaceTab != sectionHistory {
		t.Fatal("opening the branch drawer did not show History")
	}
	// Exercise row actions with Changes in front and the drawer still open.
	clickProfessionalButton(t, h.tester, "Changes")
	h.settle(t)
	return h, calls
}

func TestProfessionalBranchDrawerRightClickKeepsPreview(t *testing.T) {
	h, calls := drawerHistoryHarness(t, false)
	a := h.app
	parityBranchSwitchClick(t, h.tester, ui.RoleListItem, "feature/guide")
	h.waitFor(t, "feature history", func() bool {
		return a.workspaceTab == sectionHistory && commitHashAt(a.visibleCommits(), a.selectedCommit) == "ddd07f87"
	})
	h.rightClick(t, "main (local)")
	h.requireMenuLabels(t, "Push", "Rename")
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	b, ok := a.branchAt(a.selectedBranchRow)
	if !ok || b.Name != "feature/guide" || commitHashAt(a.visibleCommits(), a.selectedCommit) != "ddd07f87" || calls.has("checkout:main") {
		t.Fatalf("opening the current branch menu changed the preview: %+v", b)
	}
}

func TestProfessionalBranchDrawerClickLocatesHistoryWithoutCheckout(t *testing.T) {
	for _, test := range []struct {
		name            string
		offPage, double bool
	}{
		{"visible", false, false}, {"outside history", true, false}, {"double-click preference", false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			h, calls := drawerHistoryHarness(t, test.offPage)
			a := h.app
			a.professionalBranchSwitch.doubleClickSwitch = test.double
			before := a.snapshot.HeadHash
			parityBranchSwitchClick(t, h.tester, ui.RoleListItem, "feature/guide")
			h.waitFor(t, "selected branch tip in history", func() bool {
				return a.workspaceTab == sectionHistory && !a.historyFilter.loading && commitHashAt(a.visibleCommits(), a.selectedCommit) == "ddd07f87"
			})
			if !a.professionalBranchDrawer() || a.workspacePaneCollapsed[sectionBranches] || a.snapshot.Branch != "main" ||
				a.snapshot.HeadHash != before || calls.has("checkout:feature/guide") || a.confirm != nil || !calls.has("tip:refs/heads/feature/guide") {
				t.Fatalf("navigation changed checkout or dismissed drawer: %q", calls.all())
			}
			if len(a.visibleCommits()) != 2 || a.historyFilter.applied.OnlyCommit || test.offPage != (a.historyFilter.applied.Branch == "refs/heads/feature/guide") {
				t.Fatalf("lost history context: %+v", a.historyFilter.applied)
			}
		})
	}
}

func TestProfessionalBranchDrawerNavigationDoesNotOpenHistory(t *testing.T) {
	for _, mode := range []string{"menu", "batch", "keyboard"} {
		t.Run(mode, func(t *testing.T) {
			h, calls := drawerHistoryHarness(t, false)
			a := h.app
			switch mode {
			case "menu":
				h.rightClick(t, "feature/guide")
				h.requireMenuLabels(t, "Checkout")
			case "batch":
				a.toggleBranchSelectionMode()
				h.refresh()
				parityBranchSwitchClick(t, h.tester, ui.RoleListItem, "feature/guide")
				if !a.branchSelection["feature/guide"] {
					t.Fatal("branch was not checked")
				}
			case "keyboard":
				parityBranchSwitchClick(t, h.tester, ui.RoleListItem, "main (local)")
				for range 2 {
					h.tester.Key(0, ui.KeyDown)
					h.refresh()
				}
				if b, ok := a.branchAt(a.selectedBranchRow); !ok || b.Name != "feature/guide" {
					t.Fatal("arrow keys did not select the second branch")
				}
			}
			h.settle(t)
			if a.workspaceTab != sectionChanges || a.professionalBranchSwitch.drawerHistory != nil || calls.has("tip:refs/heads/feature/guide") || calls.has("checkout:feature/guide") {
				t.Fatalf("non-activation changed page or checked out a branch: %q", calls.all())
			}
		})
	}
}

func pendingDrawerHistoryHarness(t *testing.T) (*harness, *callRecorder, chan struct{}) {
	t.Helper()
	h, calls := drawerHistoryHarness(t, false)
	a := h.app
	session := a.session.(drawerHistorySession)
	session.started, session.release = make(chan struct{}), make(chan struct{})
	a.session = session
	parityBranchSwitchClick(t, h.tester, ui.RoleListItem, "feature/guide")
	select {
	case <-session.started:
	case <-time.After(3 * time.Second):
		t.Fatal("branch read did not start")
	}
	return h, calls, session.release
}

func TestProfessionalBranchDrawerMenuCancelsPendingHistory(t *testing.T) {
	h, calls, release := pendingDrawerHistoryHarness(t)
	defer close(release)
	h.rightClick(t, "feature/guide")
	h.requireMenuLabels(t, "Checkout")
	if h.app.professionalBranchSwitch.drawerHistory != nil || h.app.workspaceTab != sectionChanges || calls.has("checkout:feature/guide") {
		t.Fatal("same-row context menu did not cancel the pending single click")
	}
}

func TestProfessionalBranchDrawerDropsStaleHistoryRead(t *testing.T) {
	h, calls, release := pendingDrawerHistoryHarness(t)
	a := h.app
	a.snapshotSeq++
	close(release)
	h.waitFor(t, "discarded stale branch tip", func() bool { return a.professionalBranchSwitch.drawerHistory == nil })
	if a.workspaceTab != sectionChanges || calls.has("checkout:feature/guide") {
		t.Fatal("an old snapshot navigated the current page")
	}
}
