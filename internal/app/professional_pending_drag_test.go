package app

import (
	"slices"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalPendingDragAcrossSections(t *testing.T) {
	files := parityPendingSnapshot().Files
	before := slices.Clone(files)
	h, calls, session := parityPendingHarness(t, files)
	drag := func(to string) {
		t.Helper()
		h.refresh()
		center := func(label string) ui.Point {
			r := requireRect(t, h.tester, label)
			if item, ok := h.tester.AccessByRole(ui.RoleListItem, label); ok {
				r = item.Bounds
			}
			return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
		}
		h.tester.Drag(center("README.md"), center(to))
		h.refresh()
	}
	drag("Changes toolbar")
	if len(h.app.professionalPendingPaths()) != 0 {
		t.Fatal("drop outside both sections changed pending files")
	}
	for i, target := range []string{"Collapse Pending Changes", "Collapse Changes"} {
		drag(target)
		row, ok := h.app.selectedChange()
		if !ok || row.file.Path != "README.md" || row.staged != (i == 0) ||
			h.app.professionalPendingContains("README.md") != (i == 0) {
			t.Fatalf("after drop on %s: selected %+v, pending %v", target, row, h.app.professionalPendingPaths())
		}
	}
	if !slices.Equal(before, h.app.snapshot.Files) || len(session.recordedRequests()) != 0 || calls.hasPrefix("push") {
		t.Fatalf("drag changed the real snapshot or submitted work: %v", calls.all())
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalPendingContextMenuSeparatesIndex(t *testing.T) {
	h, calls, _ := parityPendingHarness(t, parityPendingSnapshot().Files)
	for i, command := range []string{"Add to pending commit", "Remove from pending commit"} {
		h.rightClick(t, "README.md")
		h.chooseMenuItem(t, command)
		if h.app.professionalPendingContains("README.md") != (i == 0) || !h.app.snapshot.Files[0].Staged {
			t.Fatalf("wrong pending or physical state after %q", command)
		}
	}
	h.app.professionalPendingEnterIndexMode()
	h.refresh()
	h.rightClick(t, "README.md")
	h.requireMenuLabels(t, "Unstage")
	if h.tester.HasText("Remove from pending commit") || h.tester.HasText("Move to") {
		t.Fatal("index context menu offered an independent selection action")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalPendingDragUsesVisibleChecksOnly(t *testing.T) {
	h, calls, _ := parityPendingHarness(t, parityPendingSnapshot().Files)
	a := h.app
	a.changesBatch = changeBatch{mode: true, paths: map[string]bool{"notes.txt": true, "selected.txt": true, "README.md": true}}
	a.fileSearch = ".txt"
	h.refresh()
	pick := a.professionalPickChanges("notes.txt", false)
	if len(pick.paths) != 2 {
		t.Fatalf("wrong drag scope: %v", pick.paths)
	}
	a.dropProfessionalPending(pick, true)
	if !slices.Equal(a.professionalPendingPaths(), []string{"notes.txt", "selected.txt"}) ||
		!a.changesBatch.paths["README.md"] || a.changesBatch.paths["notes.txt"] {
		t.Fatalf("pending %v, checks %v", a.professionalPendingPaths(), a.changesBatch.paths)
	}
	a.dropProfessionalPending(pick, true)
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalPendingDropRejectsStaleSelectionAndPartialBatch(t *testing.T) {
	files := append(parityPendingSnapshot().Files, repository.File{Path: "part.txt", Status: "MM", Tracked: true, Staged: true, Unstaged: true})
	h, calls, _ := parityPendingHarness(t, files)
	a := h.app
	pick := a.professionalPickChanges("README.md", false)
	if len(pick.paths) != 1 {
		t.Fatal("drag source missing")
	}
	a.dropProfessionalPending(pick, false)
	a.professionalPendingEnterIndexMode()
	h.refresh()
	a.dropProfessionalPending(pick, true)
	if got := a.professionalPickChanges("example.go", false); len(got.paths) != 0 {
		t.Fatal("index list supplied a pending drag")
	}
	a.professionalPendingLeaveIndexMode()
	h.refresh()
	a.dropProfessionalPending(pick, true)
	pick = a.professionalPickChanges("README.md", false)
	a.snapshotSeq++
	a.dropProfessionalPending(pick, true)
	a.changesBatch = changeBatch{mode: true, paths: map[string]bool{"README.md": true, "part.txt": true}}
	h.refresh()
	pick = a.professionalPickChanges("README.md", false)
	if len(pick.paths) != 2 {
		t.Fatal("expected both checked rows")
	}
	a.dropProfessionalPending(pick, true)
	delete(a.changesBatch.paths, "part.txt")
	a.dropProfessionalPending(pick, true)
	if len(a.professionalPendingPaths()) != 0 || !a.changesBatch.paths["README.md"] || a.confirm != nil {
		t.Fatal("rejected drop changed the selection or entered a Git flow")
	}
	parityRequireNoGitStageCalls(t, calls)
}
