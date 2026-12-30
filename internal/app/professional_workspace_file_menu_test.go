package app

import (
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalWorkspaceHistoryChord(t *testing.T) {
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"notes.txt": "notes"}, false, 1024)
	if err := h.tester.Click("notes.txt"); err != nil {
		t.Fatal(err)
	}
	h.press(t, ui.KeyH)
	if h.app.fileHistoryOpen {
		t.Fatal("one H opened file history")
	}
	h.press(t, ui.KeyH)
	if !h.app.fileHistoryOpen || h.app.fileHistoryPath != "notes.txt" {
		t.Fatalf("hh did not open selected file history: %q, focused=%v", h.app.fileHistoryPath, h.app.professionalWorkspace.listFocused)
	}
}

func TestWorkspaceChangedFileDiscardRequiresConfirmation(t *testing.T) {
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"notes.txt": "changed\n"}, true, 1024)
	h.app.snapshot.Files = []repository.File{{Path: "notes.txt", Tracked: true, Staged: true, Unstaged: true}}
	h.app.snapshotSeq++
	h.waitFor(t, "workspace tree", func() bool {
		return h.app.professionalWorkspace.treeOpen && len(h.app.professionalWorkspace.tree.rows) >= 2
	})
	rightClickWorkspaceTreeEntry(t, h, "notes.txt")
	h.requireMenuLabels(t, "Discard changes", "Checkout", "Cancel checkout", "Ignore file and stop tracking", "Ignore .txt and stop tracking", "View File History")
	h.chooseMenuItem(t, "Discard changes")
	if h.app.confirm == nil || !strings.Contains(h.app.confirm.message, "notes.txt") || !strings.Contains(h.app.confirm.detail, "both staged and unstaged") {
		t.Fatalf("discard must identify the file and both sides: %+v", h.app.confirm)
	}
}

func TestChangesFileMenuPutsDiscardBeforePending(t *testing.T) {
	h, calls := changesTestApp(t, []repository.File{{Path: "notes.txt", Tracked: true, Unstaged: true}})
	if h.app.settings.ClassicLayout || h.app.professionalPendingAvailable() {
		t.Fatal("fixture must exercise the professional Git-index fallback")
	}
	checkChangesDiscardMenuOrder(t, h, "notes.txt", "Add to pending commit")
	if calls.has("discard:notes.txt") {
		t.Fatal("opening the menu discarded the file")
	}
	h.chooseMenuItem(t, "Discard changes")
	if h.app.confirm == nil || !strings.Contains(h.app.confirm.message, "notes.txt") {
		t.Fatal("discard did not ask for confirmation of the chosen file")
	}
}

func checkChangesDiscardMenuOrder(t *testing.T, h *harness, path, pending string) {
	t.Helper()
	h.refresh()
	if err := h.tester.RightClick(path); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	discard, hasDiscard := h.tester.AccessByRole(ui.RoleMenuItem, "Discard changes")
	other, hasPending := h.tester.AccessByRole(ui.RoleMenuItem, pending)
	if !hasDiscard || !hasPending || discard.Bounds.Y >= other.Bounds.Y {
		t.Fatalf("expected discard before %s: discard=%+v (%v), pending=%+v (%v)", pending, discard.Bounds, hasDiscard, other.Bounds, hasPending)
	}
	count := 0
	for _, item := range h.tester.AccessAll() {
		if item.Role == ui.RoleMenuItem && item.Name == "Discard changes" && !item.Offscreen {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected one discard menu item, got %d", count)
	}
}

func TestIndependentChangesFileMenuPutsDiscardBeforePending(t *testing.T) {
	h, _, _ := parityPendingHarness(t, []repository.File{{Path: "notes.txt", Tracked: true, Unstaged: true}})
	if !h.app.professionalPendingIndependent() {
		t.Fatal("fixture must support independent pending mode")
	}
	checkChangesDiscardMenuOrder(t, h, "notes.txt", "Add to pending commit")
}

func TestIndexChangesFileMenuPutsDiscardBeforeStage(t *testing.T) {
	h, _, _ := parityPendingHarness(t, []repository.File{{Path: "notes.txt", Tracked: true, Unstaged: true}})
	h.app.professionalPending.indexMode = true
	h.refresh()
	if !h.app.professionalPendingIndexMode() {
		t.Fatal("fixture must exercise explicit index mode")
	}
	checkChangesDiscardMenuOrder(t, h, "notes.txt", "Stage")
}
