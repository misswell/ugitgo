package app

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

type reviewHistorySession struct {
	fakeSession
	lookup func(context.Context, repository.Commit) ([]string, error)
}

func (s reviewHistorySession) BranchesContaining(ctx context.Context, c repository.Commit) ([]string, error) {
	return s.lookup(ctx, c)
}

func TestProfessionalHistoryAncestorBranchesRejectLateResult(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	a := h.app
	base := a.session.(fakeSession)
	started, release := false, make(chan struct{})
	a.session = reviewHistorySession{base, func(ctx context.Context, c repository.Commit) ([]string, error) {
		if c.Hash == base.snapshot.HeadHash {
			h.updates.update(func() { started = true })
			// Model a session that returns after cancellation.
			select {
			case <-release:
				return []string{"obsolete"}, nil
			case <-t.Context().Done():
				return nil, context.Canceled
			}
		}
		return []string{"main", "feature/guide"}, nil
	}}
	a.settings.CommitInfoCollapsed = false
	h.openSection(t, sectionHistory)
	h.waitFor(t, "expand branches", func() bool { return h.tester.HasText("Show branches") })
	if err := h.tester.Click("Show branches"); err != nil {
		t.Fatal(err)
	}
	h.waitFor(t, "HEAD lookup", func() bool { return started })
	if err := h.tester.Click("Initial commit"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	label := "Branches: main, feature/guide"
	h.waitFor(t, "branches containing a non-tip", func() bool { return h.hasExact(label) })
	h.settle(t)
	close(release)
	h.updates.waitForPending(t, 1)
	h.refresh()
	if !h.hasExact(label) || h.tester.HasText("obsolete") {
		t.Fatalf("late branch lookup replaced ancestor labels: %q", h.texts())
	}
	if err := h.tester.Click("More history detail actions"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if !clickDrawnItem(h.tester, "Show branches") {
		t.Fatal("missing branch toggle in file menu")
	}
	h.refresh()
	if h.hasExact(label) {
		t.Fatal("branch list remained visible after hiding it")
	}
	options := newProfessionalHistoryDetailOptions(a)
	options.branches = historyContainingBranches{generation: a.generation, snapshot: a.snapshotSeq,
		hash: base.snapshot.HeadHash, names: []string{"main", "feature/guide"}}
	if got := options.branchLabel(base.snapshot.Commits[0]); got != "HEAD · main, feature/guide" {
		t.Fatalf("HEAD should be shown once alongside containing branches, got %q", got)
	}
}

func TestProfessionalHistoryCompareSelectedRange(t *testing.T) {
	h, calls := historyHarness(t)
	a := h.app
	factory := &parityCompareWindowFactory{}
	a.compare.windowFactory = factory.open
	a.compare.windowParentSize = func() (int, int) { return 1400, 900 }
	a.compare.mode = compareModeConflicts
	a.markedBaseCommit = a.snapshot.Commits[0]
	h.rightClick(t, "Initial commit")
	h.requireMenuLabels(t, "Select as start revision", "Select as end revision and compare", "Export change information…")
	h.chooseMenuItem(t, "Select as start revision")
	if a.historyRangeHash() != "c1c1c1c1" || a.compare.window != nil {
		t.Fatal("choosing the start must only record the start")
	}
	a.compareHistoryRange("c1c1c1c1")
	if a.compare.window != nil {
		t.Fatal("same endpoint opened a comparison")
	}
	a.historyFilter.reset()
	h.rightClick(t, "Second commit")
	h.chooseMenuItem(t, "Select as end revision and compare")
	host := a.compare.window
	if host == nil || a.workspaceTab != sectionHistory || host.state.mode != compareModeExact ||
		host.state.tab != compareTabFiles || host.state.appliedFrom != "c1c1c1c1" || host.state.appliedTo != "c2c2c2c2" {
		t.Fatal("expected an independent exact comparison from the initial to the second commit")
	}
	window := factory.last(t)
	child := parityCompareWindowTester(t, window)
	waitParityCompareWindow(t, window, child, "range diff", func() bool { return !host.state.filesLoading })
	if !slices.ContainsFunc(calls.all(), func(call string) bool {
		return strings.HasPrefix(call, "compare-files:c1c1c1c1:c2c2c2c2:")
	}) || a.markedBaseCommit.Hash != "c2c2c2c2" {
		t.Fatal("wrong comparison direction or changed rebase base")
	}
	window.Close()
	a.historyFilter.rangeStart.generation++
	if a.historyRangeHash() != "" {
		t.Fatal("a different repository inherited the range start")
	}
}

func TestProfessionalHistoryColumnOrderCompactAndAuthor(t *testing.T) {
	h, _ := historyHarness(t)
	a := h.app
	a.settings.HistoryRowsCompact = false
	commits := slices.Clone(a.visibleCommits())
	c := &commits[1]
	c.UnixTimestamp, c.AuthorName = time.Now().Add(-3*time.Hour).Unix(), "Row author"
	if a.historyFilter.narrows() {
		a.historyFilter.matches = commits
	} else {
		a.snapshot.Commits = commits
	}
	h.refresh()
	rowHeight := func() float32 {
		t.Helper()
		row, ok := h.tester.AccessByRole(ui.RoleListItem, c.Subject)
		if !ok {
			t.Fatal("missing history row")
		}
		return row.Bounds.H
	}
	normal := rowHeight()
	previous := float32(-1)
	for _, label := range []string{c.Subject, relTime(c.UnixTimestamp), c.AuthorName, historyShortHash(*c)} {
		rect, ok := h.tester.Find(label)
		if !ok || rect.X <= previous {
			t.Fatalf("column %q absent or out of order at %v after %v", label, rect, previous)
		}
		previous = rect.X
	}
	chooseHistoryMoreAction(t, h, "Show author")
	if h.hasExact(c.AuthorName) || !h.hasExact(historyShortHash(*c)) {
		t.Fatal("hiding authors should keep the SHA")
	}
	a.settings.HistoryRowsCompact = true
	h.refresh()
	if compact := rowHeight(); compact >= normal {
		t.Fatalf("compact row height %v, normal %v", compact, normal)
	}
}

func TestProfessionalHistoryJumpLeavesPreview(t *testing.T) {
	h, _ := historyHarness(t)
	a := h.app
	q := &a.historyFilter
	q.filePreview = historyFilePreview{open: true, commit: a.snapshot.Commits[0]}
	q.fileSearchOpen, q.fileSearchQuery = true, "*.go"
	a.workspacePaneCollapsed[sectionHistory] = true
	a.showCommitInHistory(a.snapshot.Commits[1].Hash)
	if a.selectedCommit != 1 || q.filePreview.open || q.fileSearchOpen || q.fileSearchQuery != "" || a.workspacePaneCollapsed[sectionHistory] {
		t.Fatal("history jump left the selected commit hidden behind the preview")
	}
	q.draft.Query = "Initial"
	a.applyHistoryQuickFilter()
	h.waitFor(t, "filtered commit", func() bool { return !q.loading && len(a.visibleCommits()) == 1 })
	a.showCommitInHistory(a.snapshot.HeadHash)
	h.waitFor(t, "jump outside filter", func() bool {
		return !q.loading && q.applied.OnlyCommit && commitHashAt(a.visibleCommits(), a.selectedCommit) == a.snapshot.HeadHash
	})
}

func TestProfessionalHistoryMultiTermOrderBeforePaging(t *testing.T) {
	h, _ := historyHarness(t)
	a := h.app
	for _, order := range []repository.CommitOrder{repository.CommitOrderTopological, repository.CommitOrderDate} {
		filter := repository.CommitFilter{Query: "Initial | Second | Initial |", Order: order, Limit: 1}
		commits, err := a.searchHistoryCommitFilter(t.Context(), a.session, filter, true)
		if err != nil || len(commits) != 1 || commits[0].Hash != "c2c2c2c2" {
			t.Fatalf("order %v did not bring the child before its parent: %v, %v", order, commits, err)
		}
	}
	if terms := historyQueryTerms(" Initial | Second | Initial | "); !slices.Equal(terms, []string{"Initial", "Second"}) {
		t.Fatalf("unexpected search terms %v", terms)
	}
}
