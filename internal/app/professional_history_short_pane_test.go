package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalHistoryShortPaneKeepsFileToolsAndScrollsMessage(t *testing.T) {
	before := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = before })
	_, tt, updates, _, project := parityReviewFixture(t, false, 1040, 700)
	a := project.app
	if err := tt.Click(tr("History")); err != nil {
		t.Fatal(err)
	}
	updates.pump(t, tt, "history files and message", func() bool {
		return a.workspaceTab == sectionHistory && !a.commitFilesLoading && len(a.commitFiles) > 0 &&
			a.commitDetailMessage.hash == a.commitFilesHash && !a.commitDetailMessage.loading
	})
	if !a.professionalWorkspace.treeOpen {
		clickProfessionalButton(t, tt, tr("Directory tree"))
	}
	frame := func() {
		redraw()
		tt.Frame()
		finishFrames(tt)
	}
	fileTools := func() ui.Rect {
		t.Helper()
		fold := historySpacingRect(t, tt, "Collapse changed files")
		top, bottom := fold.Y, fold.Y+fold.H
		for _, name := range []string{"Show files as a flat list", "Show files as tree",
			"Find a file", "More history detail actions", "Collapse changed files"} {
			r := historySpacingRect(t, tt, name)
			height := iconButtonHeight
			if name == "Show files as a flat list" || name == "Show files as tree" {
				height = 25
			}
			historySpacingNear(t, name+" height", r.H, height)
			top, bottom = min(top, r.Y), max(bottom, r.Y+r.H)
		}
		title := historySpacingRect(t, tt, "Commit files")
		if bottom-min(top, title.Y) > 2*iconButtonHeight+5 {
			t.Fatalf("file controls need more than two rows: heading=%+v top=%.1f bottom=%.1f", title, top, bottom)
		}
		list, ok := tt.AccessByRole(ui.RoleList, tr("Commit files"))
		if !ok || list.Offscreen || list.Bounds.Y < bottom || list.Bounds.H < 31 {
			t.Fatalf("no complete file row below toolbar ending at %.1f: %+v", bottom, list.Bounds)
		}
		return fold
	}
	for _, size := range [][2]float32{{720, 480}, {820, 600}, {720, 480}} {
		tt.Resize(size[0], size[1])
		frame()
		fold := fileTools()
		if size[0] == 720 {
			title := historySpacingRect(t, tt, "Commit files")
			historySpacingNear(t, "collapse beside file heading", fold.Y+fold.H/2, title.Y+title.H/2)
		} else {
			more := historySpacingRect(t, tt, "More commit actions")
			save := historySpacingRect(t, tt, "Save diff")
			expand := historySpacingRect(t, tt, "Maximize panel")
			historySpacingNear(t, "last diff row gap", expand.X-save.X-save.W, 4)
			historySpacingNear(t, "last diff row center", (save.X+expand.X+expand.W)/2, more.X+more.W/2)
		}
	}

	// The type filter remains available in the compact toolbar menu.
	if err := tt.Click(tr("More history detail actions")); err != nil {
		t.Fatal(err)
	}
	frame()
	if !tt.HasText(tr("History file type")) {
		t.Fatal("narrow toolbar lost file type submenu")
	}
	tt.Key(0, ui.KeyEscape)
	frame()

	// The last metadata row must be reachable even with a long body. Scrolling
	// the commit must not displace the file toolbar or consume the file list.
	a.commitDetailMessage.message.Description = strings.Repeat("Long commit message\n", 48)
	frame()
	fold := fileTools()
	port, ok := tt.AccessByRole(ui.RoleScroll, tr("Commit details"))
	if !ok || port.Bounds.H < 1 {
		t.Fatal("commit details have no scrollable viewport")
	}
	r := port.Bounds
	author := "Ada Lovelace <ada@example.com>"
	if pos, ok := tt.Find(author); !ok || pos.Y < r.Y+r.H {
		t.Fatalf("expected author below the long message: %+v, viewport=%+v", pos, r)
	}
	tt.Scroll(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, 4000)
	frame()
	pos, ok := tt.Find(author)
	if !ok || pos.Y < r.Y-1 || pos.Y+pos.H > r.Y+r.H+1 {
		t.Fatalf("author after the message is unreachable: %+v, viewport=%+v", pos, r)
	}
	historySpacingNear(t, "fixed file toolbar", fileTools().Y, fold.Y)
	clickProfessionalHistoryFinder(t, tt)
	frame()
	historySpacingRect(t, tt, "Find a file")
	historySpacingRect(t, tt, "Close file finder")
	historySpacingRect(t, tt, "Collapse changed files")
	if err := tt.Click(tr("Collapse changed files")); err != nil {
		t.Fatal(err)
	}
	frame()
	historySpacingRect(t, tt, "Expand changed files")
}

// The scrollable metadata should not take keyboard navigation away from
// either list, even when the file toolbar switches between one and two rows.
func TestProfessionalHistoryFileFocusAcrossResize(t *testing.T) {
	h, _ := historyHarness(t)
	a := h.app
	a.selectedCommit = 0
	h.refresh()
	h.waitFor(t, "commit files", func() bool { return len(a.commitFiles) > 0 })
	describe := func() {
		t.Helper()
		r, found := h.tester.AccessByRole(ui.RoleList, "Commit files")
		t.Logf("current=%q pending=%q last=%q filesPane=%t mounted=%t bounds=%+v rows=%d loading=%t",
			a.focusedKeyboardPane(), a.keyboardFocus, a.keyboardLastPane, a.keyboardPaneVisible("commit-files"), found, r.Bounds, len(a.commitFileRows), a.commitFilesLoading)
	}
	describe()
	h.tester.Key(0, ui.KeyEnter)
	h.refresh()
	for _, size := range [][2]float32{{1280, 800}, {720, 480}, {1040, 700}} {
		h.tester.Resize(size[0], size[1])
		h.refresh()
		describe()
		if !h.tester.Focused("Commit files") {
			t.Fatalf("at %gx%g focus left the selected commit's files", size[0], size[1])
		}
	}
}
