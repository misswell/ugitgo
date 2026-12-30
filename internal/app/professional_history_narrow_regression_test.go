package app

import (
	"math"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalHistoryInitialSplitAt1024(t *testing.T) {
	a, tt, updated := newScreenshotHarness(t, false)
	tt.Resize(1864, 900)
	a.professionalWorkspace.treeOpen = true
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool { return !a.historyFilter.loading && len(a.visibleCommits()) > 0 })
	treeWidth := a.professionalWorkspace.treeWidth
	if treeWidth <= 0 {
		treeWidth = professionalWorkspaceTreeWidth
	}
	resize := func(width, height float32) {
		tt.Resize(width, height)
		redraw()
		tt.Frame()
		finishFrames(tt)
	}
	listWidth := func() float32 {
		divider := historyPaneDividerBounds(t, tt)
		return divider.X + divider.W/2 - professionalRailWidth - treeWidth
	}
	for _, width := range []float32{1040, 720, 820, 1024} {
		resize(width, 660)
	}
	width := listWidth()
	if math.Abs(float64(width-503)) > 3 {
		t.Fatalf("initial history list width = %.1f, want 503", width)
	}
	divider := historyPaneDividerBounds(t, tt)
	dragTo(t, tt, divider.X+divider.W/2, 200, -45, 0)
	tt.Frame()
	finishFrames(tt)
	manual := listWidth()
	if manual > width-30 {
		t.Fatalf("divider did not follow the user: %.1f -> %.1f", width, manual)
	}
	resize(1280, 800)
	resize(1024, 660)
	if got := listWidth(); math.Abs(float64(got-manual)) > 3 {
		t.Fatalf("resize lost the manually chosen split: %.1f -> %.1f", manual, got)
	}
}

func TestProfessionalHistoryRowMetadataAndFocusAt503(t *testing.T) {
	a := newApp(fakeOpener{})
	a.workspaceTab = sectionHistory
	a.selectedCommit = 0
	commit := repository.Commit{
		Hash: "1234567890abcdef", ShortHash: "1234567", Subject: "History row subject",
		AuthorName: "Ada", UnixTimestamp: timeNow() - 86400,
		Marks: &repository.CommitMarks{Refs: []repository.CommitRef{{Name: "main", Kind: repository.CommitRefBranch, Head: true}}},
	}
	a.snapshot.Commits = []repository.Commit{commit}
	other := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.TextInput(other).Label("Other field")
			a.commitListElement(func(c repository.Commit, row ui.ListRow) { a.historyRow(c, row, false) })
		})
	}, 503, 200)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	for _, name := range []string{"HEAD · main", "Ada", relTime(commit.UnixTimestamp), historyShortHash(commit)} {
		historySpacingRect(t, tt, name)
	}
	row, ok := tt.AccessByRole(ui.RoleListItem, commit.Subject)
	if !ok || row.Offscreen {
		t.Fatal("history row is not visible")
	}
	point := ui.Point{X: row.Bounds.X + 3, Y: row.Bounds.Y + row.Bounds.H/2}
	tt.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: point.Y})
	tt.Frame()
	finishFrames(tt)
	active := tt.Image().RGBAAt(int(point.X), int(point.Y))
	if err := tt.Click("Other field"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	finishFrames(tt)
	inactive := tt.Image().RGBAAt(int(point.X), int(point.Y))
	if active == inactive || a.selectedCommit != 0 {
		t.Fatalf("focus should change the chosen row's color without changing selection: focused=%v unfocused=%v", active, inactive)
	}
	tt.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: point.Y})
	tt.Frame()
	finishFrames(tt)
	if restored := tt.Image().RGBAAt(int(point.X), int(point.Y)); restored != active {
		t.Fatalf("refocusing did not restore the active selection: got=%v want=%v", restored, active)
	}
	a.historyFilter.hideAuthor = true
	redraw()
	tt.Frame()
	finishFrames(tt)
	if author, ok := tt.AccessNamed("Ada"); ok && !author.Offscreen {
		t.Fatalf("Show author preference was ignored: %+v", author)
	}
}

func TestProfessionalHistoryNarrowScopeAndFilters(t *testing.T) {
	previous := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = previous })
	a := newApp(fakeOpener{})
	a.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}}
	tt := ui.NewTester(a.professionalHistoryQuickBar, 503, 44)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	scope := historySpacingRect(t, tt, "All branches")
	if scope.W < 80 {
		t.Fatalf("scope button is too narrow to show its label: %+v", scope)
	}
	for _, name := range []string{"User", "Date", "Highlight commit", "Filter commits", "More history actions"} {
		historySpacingRect(t, tt, name)
	}
}

func historyDetailAuthorRect(t *testing.T, tt *ui.Tester, commit repository.Commit) ui.Rect {
	t.Helper()
	label := trf("Show details for %s", authorIdentity(commit))
	trigger, ok := tt.AccessByRole(ui.RoleGroup, label)
	if !ok || trigger.Offscreen || trigger.Bounds.W <= 0 {
		t.Fatalf("missing accessible author card %q: %+v", label, trigger)
	}
	visible := authorLabel(commit.AuthorName, commit.AuthorEmail)
	for _, item := range tt.AccessAll() {
		if item.Role == ui.RoleText && item.Name == visible && !item.Offscreen && item.Bounds.W > 0 &&
			item.Bounds.X >= trigger.Bounds.X-1 && item.Bounds.X+item.Bounds.W <= trigger.Bounds.X+trigger.Bounds.W+1 &&
			item.Bounds.Y >= trigger.Bounds.Y-1 && item.Bounds.Y+item.Bounds.H <= trigger.Bounds.Y+trigger.Bounds.H+1 {
			return item.Bounds
		}
	}
	t.Fatalf("author card %q does not show %q", label, visible)
	return ui.Rect{}
}

func TestProfessionalHistoryMetadataPrecedesFileControls(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "history files", func() bool { return len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading })
	h.refresh()
	commit, ok := h.app.selectedVisibleCommit()
	if !ok || commit.AuthorName == "" {
		t.Fatal("missing selected commit author")
	}
	author := historyDetailAuthorRect(t, h.tester, commit)
	message := historySpacingRect(t, h.tester, "Commit message")
	if author.Y < message.Y+message.H-1 {
		t.Fatalf("author should follow the message: author=%+v message=%+v", author, message)
	}
	if len(commit.Parents) == 0 {
		t.Fatal("missing fixture parent")
	}
	parents := make([]string, 0, len(commit.Parents))
	for _, parent := range commit.Parents {
		parents = append(parents, shortParentHash(parent))
	}
	parent := historySpacingRect(t, h.tester, "Parent: "+strings.Join(parents, ", "))
	modes := historySpacingRect(t, h.tester, "Show files as a flat list")
	if parent.Y < author.Y+author.H-1 || parent.Y+parent.H > modes.Y+1 {
		t.Fatalf("parents should follow the author and precede file controls: author=%+v parent=%+v modes=%+v", author, parent, modes)
	}
	for _, label := range []string{"Show branches", "Show file sizes"} {
		button := historySpacingRect(t, h.tester, label)
		if button.Y+button.H > modes.Y+1 {
			t.Fatalf("%s should precede the file control row: %+v %+v", label, button, modes)
		}
	}
}

func TestProfessionalHistorySnapshotTipsFollowRefresh(t *testing.T) {
	a := newApp(fakeOpener{})
	a.snapshot.Branch, a.snapshot.HeadHash = "main", "h1"
	a.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}, {Name: "feature/demo"}}
	a.snapshotSeq, a.branchTipsSeq = 1, 1
	a.branchTips = map[string]repository.BranchTip{"feature/demo": {Hash: "h2"}}
	if m := a.historyTipMarks("h1"); m == nil || len(m.Refs) != 1 || !m.Refs[0].Head {
		t.Fatal("missing HEAD decoration")
	}
	if m := a.historyTipMarks("h2"); m == nil || len(m.Refs) != 1 || m.Refs[0].Name != "feature/demo" {
		t.Fatal("missing branch decoration")
	}
	a.snapshotSeq++
	if a.historyTipMarks("h2") != nil {
		t.Fatal("stale branch label after snapshot refresh")
	}
	a.branchTipsSeq = a.snapshotSeq
	a.branchTips["feature/demo"] = repository.BranchTip{Hash: "h3"}
	a.branchRowsVersion++
	if a.historyTipMarks("h3") == nil {
		t.Fatal("tips were not updated after load")
	}
}
