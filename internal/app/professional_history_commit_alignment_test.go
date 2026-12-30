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
	header, ok := h.tester.AccessNamed("Commit header")
	if !ok || header.Offscreen {
		t.Fatal("missing commit header")
	}
	var title, hash ui.AccessInfo
	for _, item := range h.tester.AccessAll() {
		if item.Role != ui.RoleText {
			continue
		}
		if item.Name == "Second commit" && math.Abs(float64(item.Bounds.Y-edit.Bounds.Y)) < 26 {
			title = item
		}
		if item.Name == "commit: "+historyShortHash(h.app.snapshot.Commits[0]) {
			hash = item
		}
	}
	if title.Bounds.W == 0 || hash.Bounds.W == 0 {
		t.Fatalf("missing detail title or hash: title=%+v hash=%+v", title, hash)
	}
	historySpacingNear(t, "commit header height", header.Bounds.H, 44)
	historySpacingNear(t, "commit hash horizontal center", hash.Bounds.X+hash.Bounds.W/2, header.Bounds.X+header.Bounds.W/2)
	copy := historySpacingRect(t, h.tester, "Copy commit hash")
	more := historySpacingRect(t, h.tester, "More commit actions")
	if copy.X < header.Bounds.X || copy.X+copy.W > hash.Bounds.X+0.5 ||
		hash.Bounds.X+hash.Bounds.W > more.X+0.5 || more.X+more.W > header.Bounds.X+header.Bounds.W+1 {
		t.Fatalf("header hash and actions overlap: header=%+v hash=%+v copy=%+v more=%+v", header.Bounds, hash.Bounds, copy, more)
	}
	message, ok := h.tester.AccessNamed("Commit message")
	if !ok || message.Offscreen {
		t.Fatal("missing commit message box")
	}
	historySpacingNear(t, "message below header", message.Bounds.Y-header.Bounds.Y-header.Bounds.H, 10)
	if title.Bounds.X < message.Bounds.X+9 || title.Bounds.Y < message.Bounds.Y+9 ||
		title.Bounds.X+title.Bounds.W > message.Bounds.X+message.Bounds.W ||
		edit.Bounds.X+edit.Bounds.W > message.Bounds.X+message.Bounds.W {
		t.Fatalf("subject or edit button outside message box: message=%+v title=%+v edit=%+v", message.Bounds, title.Bounds, edit.Bounds)
	}
}

func TestProfessionalHistoryNarrowFileCountAndAccessibleList(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "history files", func() bool { return len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading })
	h.tester.Resize(700, 800)
	h.app.historyFilter.paneSplitPercent = 70
	h.app.historyFilter.paneSplitReady = true
	h.refresh()
	if title, ok := h.tester.AccessByRole(ui.RoleText, "Commit files"); ok && !title.Offscreen && title.Bounds.W > 0 {
		t.Fatalf("obsolete visual heading remains: %+v", title)
	}
	list, ok := h.tester.AccessByRole(ui.RoleList, "Commit files")
	if !ok || list.Offscreen || list.Bounds.W <= 0 || list.Bounds.H < 30 {
		t.Fatalf("accessible commit file list is missing: %+v", list)
	}
	count := historySpacingRect(t, h.tester, "2 files")
	modes := historySpacingRect(t, h.tester, "Show files as a flat list")
	if count.Y+count.H > modes.Y+1 || modes.Y+modes.H > list.Bounds.Y+1 {
		t.Fatalf("file count, controls and list are out of order: count=%+v modes=%+v list=%+v", count, modes, list.Bounds)
	}
	for _, name := range []string{"Show files as a flat list", "Show files as tree", "Find a file", "More history detail actions"} {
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
