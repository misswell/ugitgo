package app

import (
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalHistoryReferenceToolbarGeometry(t *testing.T) {
	before := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = before })
	a := newApp(fakeOpener{})
	a.snapshot.Branch = "main"
	a.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}}
	a.historyFilter.applied.Branch = "main"
	a.historyFilter.draft = a.historyFilter.applied
	tt := ui.NewTester(a.professionalHistoryQuickBar, 765, 44)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	branch := historySpacingRect(t, tt, branchFilterLabel(a.snapshot.Branches, "main"))
	search := historySpacingRect(t, tt, "Search commits")
	historySpacingNear(t, "branch left", branch.X, 5)
	historySpacingNear(t, "branch top", branch.Y, 7)
	historySpacingNear(t, "branch width", branch.W, 212)
	historySpacingNear(t, "branch height", branch.H, 30)
	historySpacingNear(t, "search left", search.X, 225)
	historySpacingNear(t, "search width", search.W, 163)
	historySpacingNear(t, "search height", search.H, 30)
	last := search
	for _, name := range []string{"User", "Date", "Highlight commit", "Sort", "More history actions"} {
		next := historySpacingRect(t, tt, name)
		if next.X < last.X+last.W-1 {
			t.Fatalf("%s overlaps previous control: %+v %+v", name, last, next)
		}
		last = next
	}
}

func TestProfessionalHistoryReferenceFileControls(t *testing.T) {
	a, tt, updated := newScreenshotHarness(t, false)
	tt.Resize(1864, 1005) // The fixture excludes the 45 DIP title bar.
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool {
		return !a.historyFilter.loading && len(a.commitFiles) > 0 && !a.commitFilesLoading
	})
	list := historySpacingRect(t, tt, "Show files as a flat list")
	tree := historySpacingRect(t, tt, "Show files as tree")
	historySpacingNear(t, "list mode width", list.W, 50)
	historySpacingNear(t, "tree mode width", tree.W, 50)
	historySpacingNear(t, "list mode height", list.H, 25)
	historySpacingNear(t, "tree mode height", tree.H, 25)
	historySpacingNear(t, "file mode gap", tree.X-list.X-list.W, 0)
	search, ok := tt.AccessByRole(ui.RoleTextField, tr("Find a file"))
	if !ok || search.Offscreen {
		t.Fatal("file search field is missing")
	}
	historySpacingNear(t, "file search height", search.Bounds.H, 27)
	historySpacingNear(t, "file controls left edge", list.X, search.Bounds.X)
	historySpacingNear(t, "file search gap", search.Bounds.Y-list.Y-list.H, 2)
	fileList, ok := tt.AccessByRole(ui.RoleList, tr("Commit files"))
	if !ok || fileList.Offscreen || fileList.Bounds.H < 30 {
		t.Fatalf("file list is clipped: %+v", fileList)
	}
	for _, item := range tt.AccessAll() {
		if item.Role == ui.RoleListItem && item.Bounds.X >= fileList.Bounds.X && item.Bounds.Y >= fileList.Bounds.Y && item.Bounds.Y+item.Bounds.H <= fileList.Bounds.Y+fileList.Bounds.H {
			historySpacingNear(t, "file row height", item.Bounds.H, 30)
			return
		}
	}
	t.Fatal("no fully visible file row")
}

func TestProfessionalHistoryFinderStaysVisibleAndClearsOnEscape(t *testing.T) {
	a, tt, updated := newScreenshotHarness(t, false)
	tt.Resize(1024, 615)
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool {
		return !a.historyFilter.loading && len(a.commitFiles) > 0 && !a.commitFilesLoading
	})
	field, ok := tt.AccessByRole(ui.RoleTextField, tr("Find a file"))
	if !ok || field.Offscreen || field.Bounds.W < 40 {
		t.Fatalf("persistent finder missing or squeezed: %+v", field)
	}
	list := historySpacingRect(t, tt, "Show files as a flat list")
	tree := historySpacingRect(t, tt, "Show files as tree")
	historySpacingNear(t, "narrow list width", list.W, 50)
	historySpacingNear(t, "narrow tree width", tree.W, 50)
	historySpacingNear(t, "narrow mode gap", tree.X-list.X-list.W, 0)
	tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	tt.Type("*.go")
	tt.Frame()
	finishFrames(tt)
	if !a.historyFilter.fileSearchOpen || a.historyFilter.fileSearchQuery != "*.go" {
		t.Fatalf("typing did not activate the finder: %+v", a.historyFilter.fileSearchQuery)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	finishFrames(tt)
	if a.historyFilter.fileSearchOpen || a.historyFilter.fileSearchQuery != "" {
		t.Fatal("escape did not clear the finder")
	}
	field, ok = tt.AccessByRole(ui.RoleTextField, tr("Find a file"))
	if !ok || field.Offscreen {
		t.Fatal("finder disappeared after escape")
	}
	clickProfessionalHistoryFinder(t, tt)
	tt.Frame()
	finishFrames(tt)
	tt.Type("*.go")
	tt.Frame()
	finishFrames(tt)
	if a.historyFilter.fileSearchQuery != "*.go" {
		t.Fatal("finder button did not focus search")
	}
	closeButton, ok := tt.AccessByRole(ui.RoleButton, tr("Close file finder"))
	if !ok || closeButton.Offscreen {
		t.Fatal("missing close finder button")
	}
	tt.ClickAt(ui.Point{X: closeButton.Bounds.X + closeButton.Bounds.W/2, Y: closeButton.Bounds.Y + closeButton.Bounds.H/2})
	tt.Frame()
	finishFrames(tt)
	if a.historyFilter.fileSearchOpen || a.historyFilter.fileSearchQuery != "" {
		t.Fatal("close button did not clear the search")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, tr("Find a file")); !ok {
		t.Fatal("close button removed the search field")
	}
}

// Search has a persistent text field and a separate toolbar button with the
// same accessible name. Select the button by role to avoid ambiguous clicks.
func clickProfessionalHistoryFinder(t *testing.T, tt *ui.Tester) {
	t.Helper()
	button, ok := tt.AccessByRole(ui.RoleButton, tr("Find a file"))
	if !ok || button.Offscreen {
		t.Fatal("missing file finder button")
	}
	tt.ClickAt(ui.Point{X: button.Bounds.X + button.Bounds.W/2, Y: button.Bounds.Y + button.Bounds.H/2})
}

func TestProfessionalHistoryMessageBoxContainsCompleteMessage(t *testing.T) {
	a, tt, updated := newScreenshotHarness(t, false)
	tt.Resize(1440, 855)
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool {
		return !a.historyFilter.loading && len(a.commitFiles) > 0 && !a.commitFilesLoading && a.commitDetailMessage.hash == a.commitFilesHash && !a.commitDetailMessage.loading
	})
	a.commitDetailMessage.message.Description = "History message body for geometry"
	redraw()
	tt.Frame()
	finishFrames(tt)
	port, ok := tt.AccessByRole(ui.RoleScroll, tr("Commit details"))
	if !ok {
		t.Fatal("missing commit details viewport")
	}
	header := historySpacingRect(t, tt, "Commit header")
	box := historySpacingRect(t, tt, "Commit message")
	historySpacingNear(t, "header top", header.Y, port.Bounds.Y)
	historySpacingNear(t, "header height", header.H, 44)
	historySpacingNear(t, "message top gap", box.Y-header.Y-header.H, 10)
	historySpacingNear(t, "message left inset", box.X-header.X, 10)
	historySpacingNear(t, "message right inset", header.X+header.W-box.X-box.W, 10)
	if box.H < 40 {
		t.Fatalf("message box too short: %+v", box)
	}
	for _, label := range []string{a.snapshot.Commits[0].Subject, "History message body for geometry"} {
		found := false
		for _, item := range tt.AccessAll() {
			if item.Role == ui.RoleText && item.Name == label && item.Bounds.X >= box.X+9 && item.Bounds.Y >= box.Y+9 &&
				item.Bounds.X+item.Bounds.W <= box.X+box.W-9 && item.Bounds.Y+item.Bounds.H <= box.Y+box.H-9 {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("message text %q is outside the box %+v", label, box)
		}
	}
}

func TestProfessionalHistoryAuthorDateGeometry(t *testing.T) {
	a, tt, updated := newScreenshotHarness(t, false)
	tt.Resize(1440, 855)
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool { return !a.historyFilter.loading && len(a.commitFiles) > 0 && !a.commitFilesLoading })
	commit, ok := a.selectedVisibleCommit()
	if !ok || commit.UnixTimestamp == 0 {
		t.Fatal("missing history fixture timestamp")
	}
	who := historySpacingRect(t, tt, "Show details for "+authorIdentity(commit))
	date := historySpacingRect(t, tt, time.Unix(commit.UnixTimestamp, 0).Format("2006-01-02 15:04:05"))
	historySpacingNear(t, "date left edge", date.X, who.X)
	historySpacingNear(t, "date below author", date.Y, who.Y+who.H)
}
