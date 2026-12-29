package app

import (
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func historySpacingRect(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessNamed(tr(name))
	r := info.Bounds
	if !ok || info.Offscreen || r.W <= 0 || r.H <= 0 ||
		r.W+1 < info.UnclippedBounds.W || r.H+1 < info.UnclippedBounds.H {
		t.Fatalf("missing or clipped %q: visible=%+v full=%+v", name, r, info.UnclippedBounds)
	}
	return r
}

func historySpacingNear(t *testing.T, what string, got, want float32) {
	t.Helper()
	if math.Abs(float64(got-want)) > 1.5 {
		t.Fatalf("%s = %.2f DIP, want %.2f", what, got, want)
	}
}

func TestProfessionalHistoryDetailCentersWrappedActionGroups(t *testing.T) {
	a, tt, updated := newScreenshotHarness(t, false)
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool {
		return !a.historyFilter.loading && len(a.commitFiles) > 0 && !a.commitFilesLoading
	})
	for _, width := range []float32{1040, 820, 960, 1280, 1440, 1040} {
		tt.Resize(width, 700)
		redraw()
		tt.Frame()
		finishFrames(tt)
		divider := historyPaneDividerBounds(t, tt)
		center := (divider.X + divider.W/2 + width) / 2
		first := historySpacingRect(t, tt, "Cherry-pick this commit")
		last := first
		for _, name := range []string{"Create a branch here", "Compare commit with HEAD", "More commit actions"} {
			next := historySpacingRect(t, tt, name)
			historySpacingNear(t, name+" gap", next.X-last.X-last.W, 4)
			historySpacingNear(t, name+" center", next.Y+next.H/2, first.Y+first.H/2)
			last = next
		}
		layout := historySpacingRect(t, tt, "Commit details layout")
		end := historySpacingRect(t, tt, "Maximize panel")
		historySpacingNear(t, "diff option centers", layout.Y+layout.H/2, end.Y+end.H/2)
		// Use the measured button widths to include font fallback in the
		// wrap boundary. The two groups use 8 DIP between 12 DIP insets.
		combined := last.X + last.W - first.X + 8 + end.X + end.W - layout.X
		if combined > width-(divider.X+divider.W/2)-24 {
			historySpacingNear(t, "action row center", (first.X+last.X+last.W)/2, center)
			historySpacingNear(t, "diff row center", (layout.X+end.X+end.W)/2, center)
			historySpacingNear(t, "wrapped group gap", layout.Y-last.Y-last.H, 8)
		} else {
			historySpacingNear(t, "combined row center", (first.X+end.X+end.W)/2, center)
			historySpacingNear(t, "inline group gap", layout.X-last.X-last.W, 8)
			historySpacingNear(t, "inline group centers", layout.Y+layout.H/2, first.Y+first.H/2)
		}
		edit := historySpacingRect(t, tt, "Edit commit message")
		var short ui.Rect
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleText && node.Name == historyShortHash(a.snapshot.Commits[0]) &&
				node.Bounds.X > divider.X && node.Bounds.Y < first.Y {
				short = node.Bounds
			}
		}
		historySpacingNear(t, "short hash center", short.X+short.W/2, center)
		historySpacingNear(t, "title to short hash", short.Y-edit.Y-edit.H, 4)
		historySpacingNear(t, "short hash to actions", first.Y-short.Y-short.H, 8)
	}
}

func TestProfessionalHistoryFinderHasOwnRowAtLargeFont(t *testing.T) {
	before := currentLanguage
	t.Cleanup(func() { currentLanguage = before })
	a, tt, updated := newScreenshotHarness(t, true)
	a.settings.FontSize = 18
	a.settings.Language = "zh-Hans"
	tt.Resize(820, 700)
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool {
		return !a.historyFilter.loading && len(a.commitFiles) > 0 && !a.commitFilesLoading
	})
	if err := tt.Click(tr("Find a file")); err != nil {
		t.Fatal(err)
	}
	for _, width := range []float32{820, 1040, 1440, 960} {
		tt.Resize(width, 700)
		redraw()
		tt.Frame()
		finishFrames(tt)
		more := historySpacingRect(t, tt, "More history detail actions")
		collapse := historySpacingRect(t, tt, "Collapse changed files")
		historySpacingNear(t, "file actions gap", collapse.X-more.X-more.W, 4)
		search := historySpacingRect(t, tt, "Find a file")
		divider := historyPaneDividerBounds(t, tt)
		if search.Y < more.Y+more.H+4 || search.W < (width-divider.X)*0.8 {
			t.Fatalf("finder squeezed at %.0f: field=%+v more=%+v", width, search, more)
		}
	}
}

func TestProfessionalHistoryPreviewKeepsCopyBesideLongHash(t *testing.T) {
	a, tt, updated := newScreenshotHarness(t, true)
	tt.Resize(820, 700)
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool {
		return !a.historyFilter.loading && len(a.commitFiles) > 0 && !a.commitFilesLoading
	})
	if err := tt.Click("main.go"); err != nil {
		t.Fatal(err)
	}
	settleShot(t, tt, updated, func() bool {
		return a.historyFilter.filePreview.open && a.commitDiffState != nil && !a.commitDiffLoading
	})
	for _, width := range []float32{820, 1280, 820} {
		tt.Resize(width, 700)
		redraw()
		tt.Frame()
		finishFrames(tt)
		copyButton := historySpacingRect(t, tt, "Copy preview commit hash")
		hash, ok := tt.Find(a.historyFilter.filePreview.commit.Hash)
		if !ok || hash.W <= 0 || copyButton.X+copyButton.W > historyPaneDividerBounds(t, tt).X {
			t.Fatalf("preview hash or copy missing at %.0f: %+v %+v", width, hash, copyButton)
		}
		historySpacingNear(t, "hash to copy", copyButton.X-hash.X-hash.W, 4)
		historySpacingNear(t, "hash and copy centers", copyButton.Y+copyButton.H/2, hash.Y+hash.H/2)
	}
}

func TestFileHistoryNarrowColumnsKeepFinderAndCollapseTogether(t *testing.T) {
	a := newApp(fakeOpener{})
	a.fileHistoryPath = strings.Repeat("project/子目录/", 12) + "source.go"
	a.fileHistoryCommits = screenshotSnapshot().Commits
	a.fileHistorySelected = 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(a.fileHistoryPanel)
	}, 576, 620)
	t.Cleanup(tt.Close)
	for _, width := range []float32{576, 656, 832, 1152, 576} {
		tt.Resize(width, 620)
		tt.Frame()
		finishFrames(tt)
		path, ok := tt.Find(a.fileHistoryPath)
		if !ok || path.W <= 0 {
			t.Fatal("file history path is missing")
		}
		copyButton := historySpacingRect(t, tt, "Copy file path")
		historySpacingNear(t, "path to copy", copyButton.X-path.X-path.W, 4)
		for _, pair := range [][2]string{{"Find a commit", "Collapse file history commits"}, {"Find a file", "Collapse changed files"}} {
			find := historySpacingRect(t, tt, pair[0])
			fold := historySpacingRect(t, tt, pair[1])
			historySpacingNear(t, pair[1]+" gap", fold.X-find.X-find.W, 4)
			historySpacingNear(t, pair[1]+" center", fold.Y+fold.H/2, find.Y+find.H/2)
			if fold.W < 25 || find.W < 25 {
				t.Fatalf("compressed controls at %.0f: %+v %+v", width, find, fold)
			}
		}
	}
}

func TestProfessionalHistoryWithTreeWrapsTitleAndKeepsButtonsInside(t *testing.T) {
	before := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = before })
	_, tt, updates, _, project := parityReviewFixture(t, false, 1040, 700)
	a := project.app
	if err := tt.Click(tr("History")); err != nil {
		t.Fatal(err)
	}
	updates.pump(t, tt, "history with tree", func() bool {
		return a.workspaceTab == sectionHistory && !a.commitFilesLoading && len(a.commitFiles) > 0
	})
	if !a.professionalWorkspace.treeOpen {
		clickProfessionalButton(t, tt, tr("Directory tree"))
	}
	for _, width := range []float32{1040, 820, 960, 1440, 1040} {
		tt.Resize(width, 700)
		redraw()
		tt.Frame()
		finishFrames(tt)
		divider := historyPaneDividerBounds(t, tt)
		edit := historySpacingRect(t, tt, "Edit commit message")
		var title ui.Rect
		for _, item := range tt.AccessAll() {
			if item.Role == ui.RoleText && item.Name == a.snapshot.Commits[0].Subject && item.Bounds.X > divider.X {
				title = item.Bounds
				break
			}
		}
		if title.W <= 0 || title.X+title.W > edit.X || title.H > 48 ||
			(width == 820 && title.H <= edit.H) || (width == 1040 && title.H > edit.H) {
			t.Fatalf("title wrapping at %.0f: title=%+v edit=%+v", width, title, edit)
		}
		historySpacingNear(t, "title and edit center", title.Y+title.H/2, edit.Y+edit.H/2)
		for _, label := range []string{"Cherry-pick this commit", "Create a branch here", "Compare commit with HEAD",
			"More commit actions", "Toggle diff layout", "Save diff", "Maximize panel", "Copy commit hash",
			"History file type", "Find a file", "More history detail actions", "Collapse changed files"} {
			r := historySpacingRect(t, tt, label)
			if r.X < divider.X+10 || r.X+r.W > width-11 {
				t.Fatalf("%.0f: %q extends outside detail padding: %+v, divider=%+v", width, label, r, divider)
			}
		}
	}
}

func TestProfessionalHistoryQuickBarLongBranchLargeFont(t *testing.T) {
	a := newApp(fakeOpener{})
	a.settings.FontSize = 18
	a.snapshot.Branch = "feature/" + strings.Repeat("long-branch-", 10)
	a.historyFilter.applied.Branch = a.snapshot.Branch
	a.historyFilter.draft = a.historyFilter.applied
	a.historyFilter.draft.Query = "abc"
	tt := ui.NewTester(func() {
		ui.Current().SetThemes(themeForSettingsCached(a.settings, false), themeForSettingsCached(a.settings, true))
		a.professionalHistoryQuickBar()
	}, 490, 100)
	t.Cleanup(tt.Close)
	for _, width := range []float32{490, 260, 500, 560} {
		tt.Resize(width, 100)
		tt.Frame()
		finishFrames(tt)
		search := historySpacingRect(t, tt, "Search commits")
		if search.W < 39 {
			t.Fatalf("search lost its minimum width at %.0f: %+v", width, search)
		}
		labels := []string{"Clear search", "Filter commits"}
		if width >= 490 {
			labels = append(labels, "User", "Date", "Highlight commit", "Sort")
		}
		labels = append(labels, "More history actions")
		previous := search
		for _, label := range labels {
			button := historySpacingRect(t, tt, label)
			historySpacingNear(t, label+" gap", button.X-previous.X-previous.W, 4)
			historySpacingNear(t, label+" center", button.Y+button.H/2, historyToolbarHeight/2)
			previous = button
		}
		historySpacingNear(t, "quick bar trailing edge", previous.X+previous.W, width)
	}
}

func TestProfessionalHistorySearchHintFitsActualFont(t *testing.T) {
	before := currentLanguage
	t.Cleanup(func() { currentLanguage = before })
	for _, choice := range languageChoices {
		t.Run(choice.Code, func(t *testing.T) {
			a := newApp(fakeOpener{})
			currentLanguage = choice.Code
			a.settings.FontSize = 14
			var window *ui.Context
			tt := ui.NewTester(func() {
				window = ui.Current()
				window.SetThemes(themeForSettingsCached(a.settings, false), themeForSettingsCached(a.settings, true))
				ui.Row().Style(s.Width(s.Fill)).Children(func() { a.historyQuickSearchField() })
			}, 650, 60)
			t.Cleanup(tt.Close)
			label := tr("Search commits")
			long := label + " · " + tr("Separate terms with |")
			for _, width := range []float32{650, 275, 116, 72, 275, 650} {
				tt.Resize(width, 60)
				tt.Frame()
				finishFrames(tt)
				field, ok := tt.AccessNamed(label)
				if !ok || !strings.Contains(field.Description, tr("Separate terms with |")) {
					t.Fatalf("missing search label or help at %.0f: %+v", width, field)
				}
				hint := field.Placeholder
				if hint != "" && window.ShapeText(hint, s.FontSize(14), 0).Width > field.Bounds.W-54 {
					t.Fatalf("partial search hint %q at %.0f", hint, field.Bounds.W)
				}
				if (width == 650 && hint != long) || (width == 275 && choice.Code == "en" && hint != label) ||
					(width == 72 && hint != "") {
					t.Fatalf("unexpected hint at %.0f: %q", width, hint)
				}
			}
		})
	}
}
