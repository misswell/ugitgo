package app

import (
	"slices"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func professionalChangesPointerFixture(t *testing.T) (*harness, *callRecorder, []repository.File) {
	t.Helper()
	beforeLanguage := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = beforeLanguage })
	files := []repository.File{
		{Path: "a.go", Status: " M", Unstaged: true, Tracked: true},
		{Path: "b.go", Status: " M", Unstaged: true, Tracked: true},
		{Path: "c.go", Status: " M", Unstaged: true, Tracked: true},
	}
	h, calls, _ := parityPendingHarness(t, files)
	a := h.app
	a.fileTreeMode = false
	a.settings.FontSize = 13
	a.syncChangesPane()
	h.refresh()
	if !a.professionalPendingIndependent() {
		t.Fatal("fixture does not support independent pending commits")
	}
	var order []string
	for _, row := range a.changesRows {
		if row.isFile() {
			order = append(order, row.file.Path)
		}
	}
	if !slices.Equal(order, []string{"a.go", "b.go", "c.go"}) {
		t.Fatalf("unexpected visible flat-list order: %v", order)
	}
	return h, calls, slices.Clone(a.snapshot.Files)
}

// Click the filename rather than a row-end hover action; spacing the clicks
// prevents the test from turning an intended selection into a double-click.
func professionalChangesPointerPoint(t *testing.T, h *harness, name string) ui.Point {
	t.Helper()
	h.refresh()
	r, ok := h.tester.Find(name)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("missing visible file %q", name)
	}
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func professionalChangesPointerClick(t *testing.T, h *harness, name string, modifiers ui.Modifiers) {
	t.Helper()
	point := professionalChangesPointerPoint(t, h, name)
	h.tester.Advance(time.Second)
	h.tester.HoldModifiers(modifiers)
	h.tester.ClickAt(point)
	h.tester.HoldModifiers(0)
	h.refresh()
}

func professionalChangesPointerRightClick(t *testing.T, h *harness, name string) {
	t.Helper()
	point := professionalChangesPointerPoint(t, h, name)
	h.tester.Advance(time.Second)
	h.tester.HoldModifiers(0)
	h.tester.RightClickAt(point)
	h.tester.Frame()
	h.settle(t)
}

func professionalChangesPointerPick(t *testing.T, h *harness, anchor string, pending bool, want ...string) {
	t.Helper()
	got := slices.Clone(h.app.professionalPickChanges(anchor, pending).paths)
	slices.Sort(got)
	want = slices.Clone(want)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("pick %q pending=%v: got %v, want %v", anchor, pending, got, want)
	}
}

func TestProfessionalChangesPointerContextTargetsSelectedFiles(t *testing.T) {
	h, calls, before := professionalChangesPointerFixture(t)
	a := h.app
	professionalChangesPointerClick(t, h, "a.go", 0)
	professionalChangesPointerClick(t, h, "c.go", ui.Cmd)
	professionalChangesPointerPick(t, h, "a.go", false, "a.go", "c.go")
	for _, name := range []string{"a.go", "c.go"} {
		if r, ok := h.tester.AccessByRole(ui.RoleListItem, name); !ok || !r.Selected {
			t.Fatalf("multi-selection not visible for %s", name)
		}
	}
	if !h.tester.HasText("2 files selected") {
		t.Fatal("multiple files still show an unrelated single-file diff")
	}

	professionalChangesPointerRightClick(t, h, "b.go")
	h.requireMenuLabels(t, "Add to pending commit")
	professionalChangesPointerPick(t, h, "a.go", false, "a.go", "c.go")
	h.chooseMenuItem(t, "Add to pending commit")
	h.waitFor(t, "only b.go moved to pending", func() bool {
		return a.professionalPendingContains("b.go") && !a.professionalPendingContains("a.go") && !a.professionalPendingContains("c.go")
	})
	professionalChangesPointerPick(t, h, "a.go", false, "a.go", "c.go")
	professionalChangesPointerRightClick(t, h, "a.go")
	h.requireMenuLabels(t, "Add 2 selected files to pending commit")
	h.chooseMenuItem(t, "Add 2 selected files to pending commit")
	h.waitFor(t, "selected files moved to pending", func() bool {
		return a.professionalPendingContains("a.go") && a.professionalPendingContains("b.go") && a.professionalPendingContains("c.go")
	})
	professionalChangesPointerClick(t, h, "a.go", 0)
	professionalChangesPointerClick(t, h, "c.go", ui.Cmd)
	professionalChangesPointerRightClick(t, h, "a.go")
	h.chooseMenuItem(t, "Remove 2 selected files from pending commit")
	h.waitFor(t, "only b.go remains pending", func() bool {
		return !a.professionalPendingContains("a.go") && a.professionalPendingContains("b.go") && !a.professionalPendingContains("c.go")
	})
	if !slices.Equal(before, a.snapshot.Files) {
		t.Fatal("pending actions changed the Git snapshot")
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalChangesPointerHiddenAndStaleTargets(t *testing.T) {
	h, calls, _ := professionalChangesPointerFixture(t)
	a := h.app
	professionalChangesPointerClick(t, h, "a.go", 0)
	professionalChangesPointerClick(t, h, "c.go", ui.Shift)
	pick := a.professionalPickChanges("a.go", false)
	a.fileSearch = "a.go"
	a.syncChangesPane()
	a.dropProfessionalPending(pick, true)
	a.fileSearch = ""
	a.syncChangesPane()
	professionalChangesPointerPick(t, h, "a.go", false, "a.go")
	if len(a.professionalPending.paths) != 0 {
		t.Fatal("a stale drop moved hidden files")
	}
	professionalChangesPointerClick(t, h, "a.go", 0)
	// Cmd maps to Ctrl on non-Apple platforms. Ctrl-click is a macOS menu.
	professionalChangesPointerClick(t, h, "b.go", ui.Cmd)
	professionalChangesPointerPick(t, h, "a.go", false, "a.go", "b.go")
	a.snapshotSeq++
	a.syncChangesPane()
	professionalChangesPointerPick(t, h, "a.go", false, "a.go")
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalChangesPointerRangeToggleAndPlainClick(t *testing.T) {
	h, calls, before := professionalChangesPointerFixture(t)
	professionalChangesPointerClick(t, h, "a.go", 0)
	professionalChangesPointerClick(t, h, "c.go", ui.Shift)
	professionalChangesPointerPick(t, h, "a.go", false, "a.go", "b.go", "c.go")
	professionalChangesPointerClick(t, h, "c.go", ui.Cmd)
	professionalChangesPointerPick(t, h, "a.go", false, "a.go", "b.go")
	professionalChangesPointerClick(t, h, "c.go", ui.Cmd)
	professionalChangesPointerPick(t, h, "a.go", false, "a.go", "b.go", "c.go")
	professionalChangesPointerClick(t, h, "b.go", 0)
	professionalChangesPointerPick(t, h, "b.go", false, "b.go")
	professionalChangesPointerPick(t, h, "a.go", false, "a.go")
	if !slices.Equal(before, h.app.snapshot.Files) {
		t.Fatal("pointer selection changed the Git snapshot")
	}
	parityRequireNoGitStageCalls(t, calls)
}
