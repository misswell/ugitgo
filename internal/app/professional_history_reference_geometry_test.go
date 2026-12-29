package app

import (
	"testing"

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
	if err := tt.Click(tr("Find a file")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	finishFrames(tt)
	search, ok := tt.AccessByRole(ui.RoleTextField, tr("Find a file"))
	if !ok || search.Offscreen {
		t.Fatal("file search field is missing")
	}
	historySpacingNear(t, "file search height", search.Bounds.H, 27)
}
