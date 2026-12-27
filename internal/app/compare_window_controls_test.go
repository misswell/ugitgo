package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func comparisonControlsFixture(t *testing.T, files []repository.CommitFile) (*compareWindowHost, *parityCompareTestWindow, *ui.Tester) {
	t.Helper()
	h := menuTestApp(t)
	h.app.session = &parityCompareSession{fakeSession: h.app.session.(fakeSession), compareFiles: files}
	h.app.fileTreeMode = true
	factory := &parityCompareWindowFactory{}
	h.app.compare.windowFactory = factory.open
	h.app.compare.windowParentSize = func() (int, int) { return 1400, 900 }
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyB)
	h.refresh()
	w := factory.last(t)
	t.Cleanup(w.Close)
	child := parityCompareWindowTester(t, w)
	host := h.app.compare.window
	if host.state.appliedFrom == "" {
		if filter, ok := child.AccessNamed("Search files"); !ok || filter.Offscreen || !child.HasText("Choose two refs, then Compare.") {
			t.Fatal("initial comparison must keep both the file filter and the ref hint visible")
		}
	}
	host.fromSig.Set("HEAD~3")
	host.toSig.Set("topic/test")
	child.Frame()
	if err := child.Click("Compare"); err != nil {
		t.Fatal(err)
	}
	waitParityCompareWindow(t, w, child, "file results", func() bool {
		return host.state.appliedFrom == "HEAD~3" && host.state.appliedTo == "topic/test" &&
			!host.state.filesLoading && host.state.filesError == "" && !host.state.diffLoading
	})
	return host, w, child
}

func TestCompareWindowZeroFilesKeepsControlsAndSwap(t *testing.T) {
	host, w, child := comparisonControlsFixture(t, []repository.CommitFile{})
	if !child.HasText("No changes between these refs.") || !child.HasText("Files · 0") ||
		child.HasText("No files match this filter") || host.state.selected != -1 || host.state.diffState != nil {
		t.Fatalf("unexpected empty comparison: %q", child.Texts())
	}
	for _, label := range []string{"Search files", "Show files as a flat list", "Only in topic/test · 0"} {
		if item, ok := child.AccessNamed(label); !ok || item.Offscreen {
			t.Fatalf("empty comparison lost %q", label)
		}
	}
	if err := child.Click("Only in topic/test · 0"); err != nil {
		t.Fatal(err)
	}
	if host.effectiveTab() != compareTabAhead || !child.HasText("No commits only in topic/test.") {
		t.Fatal("empty commit tab did not show its own empty state")
	}
	if err := child.Click("Files · 0"); err != nil {
		t.Fatal(err)
	}
	if err := child.Click("Swap refs"); err != nil {
		t.Fatal(err)
	}
	waitParityCompareWindow(t, w, child, "swapped custom refs", func() bool {
		return !host.state.filesLoading && host.state.appliedFrom == "topic/test" && host.state.appliedTo == "HEAD~3"
	})
	if host.fromSig.Peek() != "topic/test" || host.toSig.Peek() != "HEAD~3" || host.effectiveTab() != compareTabFiles {
		t.Fatal("swap did not keep the inputs and file results in sync")
	}
}

func TestCompareWindowFilterTreeAndResizableList(t *testing.T) {
	host, w, child := comparisonControlsFixture(t, []repository.CommitFile{
		{Path: "one.txt"}, {Path: "src/two.txt", PreviousPath: "legacy.txt"},
	})
	dragged := false
	for _, node := range child.AccessAll() {
		if node.Role == ui.RoleSplitter && node.Bounds.H > node.Bounds.W {
			r := node.Bounds
			start := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			child.Drag(start, ui.Point{X: start.X + 65, Y: start.Y})
			dragged = true
			break
		}
	}
	width := host.listWidth.Peek()
	if !dragged || width <= compareWindowFileListWidth {
		t.Fatal("dragging the comparison divider did not widen the list")
	}
	if err := child.Focus("Search files"); err != nil {
		t.Fatal(err)
	}
	child.Type("legacy")
	waitParityCompareWindow(t, w, child, "renamed file", func() bool {
		return host.selectedFileName() == "src/two.txt" && host.state.diffState != nil && !host.state.diffLoading
	})
	for _, label := range []string{"Show files as a flat list", "Show files as tree"} {
		if err := child.Click(label); err != nil {
			t.Fatal(err)
		}
		if host.selectedFileName() != "src/two.txt" || host.state.fileSearch != "legacy" || host.listWidth.Peek() != width {
			t.Fatalf("%s lost the filtered file or divider position", label)
		}
	}
	if err := child.Focus("Search files"); err != nil {
		t.Fatal(err)
	}
	child.Type("missing")
	child.Frame()
	if !child.HasText("No files match this filter") || host.state.diffState != nil || host.state.selected != -1 {
		t.Fatal("an unmatched filter kept a stale diff or showed the wrong empty state")
	}
	child.Key(0, ui.KeyEscape)
	waitParityCompareWindow(t, w, child, "cleared file filter", func() bool {
		return host.state.fileSearch == "" && len(host.state.fileRows) == 3 && host.state.diffState != nil
	})
}
