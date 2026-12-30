package app

import (
	"strings"
	"testing"
	"time"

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
		more := historySpacingRect(t, tt, "More history detail actions")
		top, bottom := more.Y, more.Y+more.H
		for _, name := range []string{"Show files as a flat list", "Show files as tree",
			"More history detail actions"} {
			r := historySpacingRect(t, tt, name)
			height := iconButtonHeight
			if name == "Show files as a flat list" || name == "Show files as tree" {
				height = 25
			}
			historySpacingNear(t, name+" height", r.H, height)
			top, bottom = min(top, r.Y), max(bottom, r.Y+r.H)
		}
		finder, ok := tt.AccessByRole(ui.RoleButton, tr("Find a file"))
		if !ok || finder.Offscreen || finder.Bounds.W <= 0 {
			t.Fatalf("missing file finder button: %+v", finder)
		}
		top, bottom = min(top, finder.Bounds.Y), max(bottom, finder.Bounds.Y+finder.Bounds.H)
		if bottom-top > iconButtonHeight+2 {
			t.Fatalf("file controls wrap into multiple rows: top=%.1f bottom=%.1f", top, bottom)
		}
		list, ok := tt.AccessByRole(ui.RoleList, tr("Commit files"))
		if !ok || list.Offscreen || list.Bounds.Y < bottom || list.Bounds.H < 31 {
			t.Fatalf("no complete file row below toolbar ending at %.1f: %+v", bottom, list.Bounds)
		}
		return more
	}
	for _, size := range [][2]float32{{720, 480}, {820, 600}, {720, 480}} {
		tt.Resize(size[0], size[1])
		frame()
		fileTools()
		historyAssertDetailLayout(t, tt, historyPaneDividerBounds(t, tt), size[0])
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
	more := fileTools()
	port, ok := tt.AccessByRole(ui.RoleScroll, tr("Commit details"))
	if !ok || port.Bounds.H < 1 {
		t.Fatal("commit details have no scrollable viewport")
	}
	r := port.Bounds
	commit, ok := a.selectedVisibleCommit()
	if !ok {
		t.Fatal("missing selected commit")
	}
	cardLabel := trf("Show details for %s", authorIdentity(commit))
	card, ok := tt.AccessByRole(ui.RoleGroup, cardLabel)
	if !ok || !card.Offscreen && card.Bounds.Y+card.Bounds.H <= r.Y+r.H {
		t.Fatalf("expected author below the long message: %+v, viewport=%+v", card, r)
	}
	tt.Scroll(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, 4000)
	frame()
	pos := historyDetailAuthorRect(t, tt, commit)
	if pos.Y < r.Y-1 || pos.Y+pos.H > r.Y+r.H+1 {
		t.Fatalf("author after the message is unreachable: %+v, viewport=%+v", pos, r)
	}
	if commit.UnixTimestamp != 0 {
		date := historySpacingRect(t, tt, time.Unix(commit.UnixTimestamp, 0).Format("2006-01-02 15:04:05"))
		if date.Y < pos.Y+pos.H-1 || date.Y+date.H > r.Y+r.H+1 {
			t.Fatalf("author date is misplaced or clipped: author=%+v date=%+v viewport=%+v", pos, date, r)
		}
	}
	historySpacingNear(t, "fixed file toolbar", fileTools().Y, more.Y)
	clickProfessionalHistoryFinder(t, tt)
	frame()
	historySpacingRect(t, tt, "Find a file")
	historySpacingRect(t, tt, "Close file finder")
	if err := tt.Click(tr("More history detail actions")); err != nil {
		t.Fatal(err)
	}
	frame()
	if !clickDrawnItem(tt, tr("Collapse changed files")) {
		t.Fatal("cannot collapse files from the detail menu")
	}
	frame()
	historySpacingRect(t, tt, "Expand changed files")
}

func TestProfessionalHistoryCompactActionsInPreview(t *testing.T) {
	a, tt, updated := newScreenshotHarness(t, false)
	tt.Resize(720, 480)
	a.professionalWorkspace.treeOpen = true
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool { return !a.historyFilter.loading && len(a.commitFiles) > 0 && !a.commitFilesLoading })
	// Avoid the identically named entry in the directory tree.
	if a.professionalWorkspace.treeOpen {
		clickProfessionalButton(t, tt, tr("Directory tree"))
		tt.Frame()
		finishFrames(tt)
	}
	// The first file can be the only fully visible row at the minimum height.
	// Use the persistent finder to bring the desired file into that row.
	field, ok := tt.AccessByRole(ui.RoleTextField, tr("Find a file"))
	if !ok || field.Offscreen {
		t.Fatal("missing file search")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	tt.Type("main.g*")
	tt.Frame()
	finishFrames(tt)
	if err := tt.Click("main.go"); err != nil {
		t.Fatal(err)
	}
	settleShot(t, tt, updated, func() bool {
		return a.historyFilter.filePreview.open && a.commitDiffState != nil && !a.commitDiffLoading
	})
	button := historySpacingRect(t, tt, "More commit actions")
	header := historySpacingRect(t, tt, "Commit header")
	if button.Y < header.Y || button.Y+button.H > header.Y+header.H {
		t.Fatalf("preview compact menu is clipped: button=%+v header=%+v", button, header)
	}
	if info, ok := tt.AccessNamed(tr("Cherry-pick this commit")); ok && !info.Offscreen {
		t.Fatalf("preview left a partially visible commit toolbar: %+v", info)
	}
	if err := tt.Click(tr("More commit actions")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, label := range []string{"Cherry-pick this commit", "Create a branch here", "Compare commit with HEAD", "Commit details layout", "Diff view"} {
		if !tt.HasText(tr(label)) {
			t.Fatalf("compact menu lost %q: %q", label, tt.Texts())
		}
	}
	before := a.diffWrap
	if !clickDrawnItem(tt, tr("Diff view")) || !clickDrawnItem(tt, tr("Toggle diff line wrapping")) {
		t.Fatal("cannot reach the line wrapping item from the compact diff menu")
	}
	tt.Frame()
	finishFrames(tt)
	if a.diffWrap == before {
		t.Fatal("compact diff menu did not toggle line wrapping")
	}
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
