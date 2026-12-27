package app

import (
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalHistoryTitleCenteredOnHash(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "history files", func() bool { return len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading })
	h.refresh()
	edit, ok := h.tester.AccessNamed("Edit commit message")
	if !ok {
		t.Fatal("missing edit button")
	}
	var title, hash ui.AccessInfo
	for _, item := range h.tester.AccessAll() {
		if item.Role != ui.RoleText {
			continue
		}
		if item.Name == "Second commit" && math.Abs(float64(item.Bounds.Y-edit.Bounds.Y)) < 26 {
			title = item
		}
		if item.Name == historyShortHash(h.app.snapshot.Commits[0]) && item.Bounds.Y > edit.Bounds.Y && item.Bounds.Y < edit.Bounds.Y+60 {
			hash = item
		}
	}
	if title.Bounds.W == 0 || hash.Bounds.W == 0 {
		t.Fatalf("missing detail title or hash: title=%+v hash=%+v", title, hash)
	}
	if math.Abs(float64(title.Bounds.X+title.Bounds.W/2-hash.Bounds.X-hash.Bounds.W/2)) > 2 {
		t.Fatalf("title and hash are not centered together: title=%+v hash=%+v", title.Bounds, hash.Bounds)
	}
}

func TestProfessionalHistoryNarrowFileHeadingKeepsCountTogether(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "history files", func() bool { return len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading })
	h.tester.Resize(700, 800)
	h.app.historyFilter.paneSplitPercent = 70
	h.app.historyFilter.paneSplitReady = true
	h.refresh()
	title, ok := h.tester.AccessNamed("Commit files")
	if !ok || title.Bounds.W == 0 {
		t.Fatal("missing file heading")
	}
	found := false
	for _, item := range h.tester.AccessAll() {
		if item.Name == "2" && item.Bounds.X >= title.Bounds.X+title.Bounds.W-1 &&
			item.Bounds.X < title.Bounds.X+title.Bounds.W+16 &&
			math.Abs(float64(item.Bounds.Y+item.Bounds.H/2-title.Bounds.Y-title.Bounds.H/2)) < 3 {
			found = true
		}
	}
	if !found {
		t.Fatal("file count is not alongside its heading")
	}
	for _, name := range []string{"History file type", "Show files as a flat list", "Show files as tree", "Find a file", "More history detail actions"} {
		if item, ok := h.tester.AccessNamed(name); !ok || item.Offscreen || item.Bounds.W == 0 {
			t.Fatalf("missing narrow toolbar action %q", name)
		}
	}
}

func TestProfessionalCommitLongBranchFitsButton(t *testing.T) {
	snapshot := professionalCommitSnapshot()
	snapshot.Branch = "feature/" + strings.Repeat("very-long-branch-name-", 5)
	a := newApp(fakeOpener{})
	a.snapshot = snapshot
	a.session = fakeSession{snapshot: snapshot}
	tt := ui.NewTester(a.professionalCommitBox, 260, professionalCommitBoxMaxHeight)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	label := "Commit to " + snapshot.Branch
	button, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || !strings.Contains(button.Description, label) {
		t.Fatalf("missing button or full branch tooltip: %+v", button)
	}
	// Button children are folded into the accessible button. Inspect the
	// actual text pixels against the solid fill, including both padded edges.
	frame, r := tt.Image(), button.Bounds
	left, right := int(r.X)+4, int(r.X+r.W)-4
	top, bottom := int(r.Y)+6, int(r.Y+r.H)-6
	fill := frame.RGBAAt(left, (top+bottom)/2)
	first, last := right, left
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			c := frame.RGBAAt(x, y)
			if math.Abs(float64(c.R)-float64(fill.R))+math.Abs(float64(c.G)-float64(fill.G))+math.Abs(float64(c.B)-float64(fill.B)) > 75 {
				first, last = min(first, x), max(last, x)
			}
		}
	}
	if last <= first || first < left+6 || last >= right-6 {
		t.Fatalf("long label ink [%d,%d] missing or touching button padding: %+v", first, last, r)
	}
}
