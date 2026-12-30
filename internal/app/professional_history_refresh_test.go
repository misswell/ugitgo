package app

import (
	"slices"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestProfessionalHistorySortReplacesMiddleLanes(t *testing.T) {
	a := newApp(fakeOpener{})
	a.historyFilter.order = repository.CommitOrderTopological
	// The previous page is still visible while the sorted page loads.
	previous := traceHistory()
	layout, _ := a.historyGraphLayoutFor(previous)
	if got := layout.row(previous, 3).hash; got != "m2" {
		t.Fatalf("unexpected original lane %q", got)
	}
	sorted := slices.Clone(previous)
	sorted[3], sorted[4] = sorted[4], sorted[3]
	updated, _ := a.historyGraphLayoutFor(sorted)
	if got := updated.row(sorted, 3).hash; got != "t1" {
		t.Fatalf("sorted row still draws %q instead of t1", got)
	}
	if reused, _ := a.historyGraphLayoutFor(sorted); reused != updated {
		t.Fatal("unchanged sorted page did not reuse its layout")
	}
}

func TestProfessionalHistoryPreviewRestoresHashAfterPrepend(t *testing.T) {
	h, _ := historyHarness(t)
	a := h.app
	h.waitFor(t, "commit files", func() bool {
		return !a.historyFilter.loading && len(a.commitFiles) == 2 && !a.commitFilesLoading
	})
	if err := h.tester.Click("two.txt"); err != nil {
		t.Fatal(err)
	}
	h.waitFor(t, "preview", func() bool {
		return a.historyFilter.filePreview.open && !a.commitDiffLoading
	})
	hash := a.historyFilter.filePreview.commit.Hash
	commits := append([]repository.Commit{{Hash: "new-tip", Subject: "New tip"}}, a.visibleCommits()...)
	if a.historyFilter.narrows() {
		a.historyFilter.matches = commits
	} else {
		a.snapshot.Commits = commits
	}
	a.selectedCommit++
	h.refresh()
	if err := h.tester.Click("Close file preview"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if got := commitHashAt(a.visibleCommits(), a.selectedCommit); got != hash || a.historyFilter.filePreview.open {
		t.Fatalf("after prepend, close selected %q instead of %q", got, hash)
	}
}

func TestProfessionalHistoryPreviewReloadsOptionsForPinnedFile(t *testing.T) {
	h, _ := historyHarness(t)
	a := h.app
	h.waitFor(t, "commit files", func() bool {
		return !a.historyFilter.loading && len(a.commitFiles) == 2 && !a.commitFilesLoading
	})
	if err := h.tester.Click("two.txt"); err != nil {
		t.Fatal(err)
	}
	h.waitFor(t, "second file preview", func() bool {
		return a.historyFilter.filePreview.open && a.commitDiffPath == "two.txt" &&
			a.commitDiffState != nil && !a.commitDiffLoading
	})
	hash := a.commitDiffHash
	clickProfessionalHistoryFinder(t, h.tester)
	h.refresh()
	h.tester.Type("one*")
	h.refresh()
	if len(a.commitFileRows) != 1 || a.selectedCommitFile != 0 {
		t.Fatalf("finder did not move the selection to one.txt: %+v", a.commitFileRows)
	}
	wantWhitespace, wantWhole := !a.diffOptions.IgnoreWhitespace, a.diffWholeFile
	for _, action := range []string{"Toggle whitespace-only diff changes", "Show whole file"} {
		before := a.commitDiffState
		if action == "Show whole file" {
			wantWhole = !wantWhole
		}
		if err := h.tester.Click(action); err != nil {
			t.Fatal(err)
		}
		h.refresh()
		if a.diffOptions.IgnoreWhitespace != wantWhitespace || a.diffWholeFile != wantWhole {
			t.Fatalf("%s did not switch the requested option", action)
		}
		h.waitFor(t, action, func() bool {
			return a.commitDiffState != nil && a.commitDiffState != before && !a.commitDiffLoading
		})
		if !a.historyFilter.filePreview.open || a.commitDiffHash != hash || a.commitDiffPath != "two.txt" ||
			a.commitDiffOptions != a.diffOptions || a.historyFilter.fileSearchQuery != "one*" {
			t.Fatalf("%s lost preview or filter: %s:%s, query %q", action, a.commitDiffHash, a.commitDiffPath, a.historyFilter.fileSearchQuery)
		}
	}
}

func TestProfessionalHistoryRefreshesRefsWithoutChangingCommit(t *testing.T) {
	h, _ := historyHarness(t)
	a := h.app
	h.waitFor(t, "selected commit", func() bool {
		_, selected := a.selectedVisibleCommit()
		return selected && !a.historyFilter.loading && !a.commitFilesLoading
	})
	a.settings.CommitInfoCollapsed = false
	h.refresh()
	publish := func(marks *repository.CommitMarks) {
		commits := slices.Clone(a.visibleCommits())
		commits[a.selectedCommit].Marks = marks
		if a.historyFilter.narrows() {
			a.historyFilter.matches = commits
		} else {
			a.snapshot.Commits = commits
		}
		h.refresh()
	}
	publish(&repository.CommitMarks{
		Refs: []repository.CommitRef{{Name: "main", Head: true, Kind: repository.CommitRefBranch}},
		Tags: []string{"v2"},
	})
	branch, tag := "Branches: HEAD · main", "v2"
	if !h.hasExact("HEAD") || !h.hasExact("main") || !h.hasExact(tag) || h.hasExact(branch) {
		t.Fatalf("missing refreshed refs: %q", h.texts())
	}
	if err := h.tester.Click("Show branches"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if !h.hasExact(branch) || !h.hasExact(tag) {
		t.Fatalf("branch switch should leave tags visible: %q", h.texts())
	}
	publish(nil)
	if h.hasExact(tag) {
		t.Fatal("removed tag still visible on the same commit")
	}
}
