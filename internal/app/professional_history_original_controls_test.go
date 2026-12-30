package app

import "testing"

func TestProfessionalHistoryOriginalControlsRemainVisibleWithPreview(t *testing.T) {
	h, _ := historyHarness(t)
	h.waitFor(t, "commit details", func() bool {
		return len(h.app.commitFiles) > 0 && h.app.commitDiffState != nil && !h.app.commitDiffLoading
	})
	h.refresh()
	for _, label := range []string{"Copy commit hash", "More commit actions", "Filter commits", "Show branches", "Show file sizes", "Show files as a flat list", "Show files as tree", "More history detail actions"} {
		if item, ok := h.tester.AccessNamed(label); !ok || item.Offscreen || item.Bounds.W <= 0 {
			t.Fatalf("original control %q is not directly available: %q", label, h.texts())
		}
	}
	if err := h.tester.Click("More commit actions"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	h.requireMenuLabels(t, "Cherry-pick this commit", "Create a branch here", "Compare commit with HEAD", "Commit details layout", "Diff view")
	if !clickDrawnItem(h.tester, "Diff view") {
		t.Fatal("diff options submenu is missing")
	}
	h.refresh()
	h.requireMenuLabels(t, "Toggle whitespace-only diff changes", "Toggle diff layout", "Toggle diff line wrapping", "Toggle moved-line notes", "Save diff")
	beforeWrap := h.app.diffWrap
	if !clickDrawnItem(h.tester, "Toggle diff line wrapping") {
		t.Fatal("cannot toggle wrapping from the diff menu")
	}
	h.refresh()
	if h.app.diffWrap == beforeWrap {
		t.Fatal("diff menu did not toggle wrapping")
	}
	if err := h.tester.Click("one.txt"); err != nil {
		t.Fatalf("open file preview: %v", err)
	}
	h.waitFor(t, "file preview", func() bool {
		return h.app.historyFilter.filePreview.open && h.app.commitDiffPath == "one.txt" && !h.app.commitDiffLoading
	})
	h.refresh()
	for _, label := range []string{"Copy commit hash", "More commit actions", "Close file preview"} {
		if item, ok := h.tester.AccessNamed(label); !ok || item.Offscreen || item.Bounds.W <= 0 {
			t.Fatalf("control %q disappeared with preview open", label)
		}
	}
	if err := h.tester.Click("More commit actions"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if !clickDrawnItem(h.tester, "Commit details layout") || !clickDrawnItem(h.tester, "Switch layout (Top/Bottom)") {
		t.Fatal("cannot switch history layout from the header menu")
	}
	h.refresh()
	if h.app.commitDetailsLayout != commitDetailsTopBottom || !h.app.historyFilter.filePreview.open || h.app.historyFilter.filePreview.file.Path != "one.txt" {
		t.Fatalf("layout switch lost the open preview: layout=%d preview=%+v", h.app.commitDetailsLayout, h.app.historyFilter.filePreview)
	}
}
