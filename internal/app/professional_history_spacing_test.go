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

// The header and file controls have their own rows. Inspect the actual button
// rectangles so a clipped control or a wrapped toolbar cannot pass.
func historyAssertDetailLayout(t *testing.T, tt *ui.Tester, divider ui.Rect, width float32) {
	t.Helper()
	header := historySpacingRect(t, tt, "Commit header")
	copy := historySpacingRect(t, tt, "Copy commit hash")
	more := historySpacingRect(t, tt, "More commit actions")
	if copy.X < header.X || more.X+more.W > header.X+header.W+1 ||
		copy.Y < header.Y || more.Y+more.H > header.Y+header.H+1 || copy.X+copy.W > more.X+0.5 {
		t.Fatalf("header actions overlap or leave the header: header=%+v copy=%+v more=%+v", header, copy, more)
	}
	for _, name := range []string{"Cherry-pick this commit", "Create a branch here", "Compare commit with HEAD", "Toggle diff layout", "Save diff"} {
		if item, ok := tt.AccessNamed(tr(name)); ok && !item.Offscreen && item.Bounds.W > 0 && item.Bounds.H > 0 {
			t.Fatalf("%q should be in the header menu, not a toolbar: %+v", name, item)
		}
	}
	var previous ui.Rect
	for i, name := range []string{"Show files as a flat list", "Show files as tree", "Find a file", "More history detail actions"} {
		var r ui.Rect
		if name == "Find a file" {
			item, ok := tt.AccessByRole(ui.RoleButton, tr(name))
			if !ok || item.Offscreen || item.Bounds.W <= 0 || item.Bounds.H <= 0 || item.Bounds.W+1 < item.UnclippedBounds.W {
				t.Fatalf("missing or clipped finder button: %+v", item)
			}
			r = item.Bounds
		} else {
			r = historySpacingRect(t, tt, name)
		}
		if r.X < divider.X-1 || r.X+r.W > width+1 {
			t.Fatalf("%s outside detail pane: %+v", name, r)
		}
		if i > 0 {
			historySpacingNear(t, name+" row center", r.Y+r.H/2, previous.Y+previous.H/2)
			if r.X < previous.X+previous.W-0.5 {
				t.Fatalf("%s overlaps preceding file control: %+v %+v", name, previous, r)
			}
		}
		previous = r
	}
	files, ok := tt.AccessByRole(ui.RoleList, tr("Commit files"))
	if !ok || files.Offscreen || files.Bounds.W <= 0 || files.Bounds.H < 30 || files.Bounds.Y < previous.Y+previous.H-1 {
		t.Fatalf("commit file list is missing or overlaps the controls: %+v", files)
	}
	if title, ok := tt.AccessByRole(ui.RoleText, tr("Commit files")); ok && !title.Offscreen && title.Bounds.W > 0 {
		t.Fatalf("obsolete visible file heading remains: %+v", title)
	}
}

func TestProfessionalHistoryDetailControlsAcrossWidths(t *testing.T) {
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
		historyAssertDetailLayout(t, tt, divider, width)
		header := historySpacingRect(t, tt, "Commit header")
		historySpacingNear(t, "commit header height", header.H, 44)
		historySpacingNear(t, "commit header center", header.X+header.W/2, center)

	}
}

func TestProfessionalHistoryDetailSingleFileToolbarAt1024(t *testing.T) {
	_, tt, updates, _, project := parityReviewFixture(t, false, 1024, 660)
	a := project.app
	if err := tt.Click(tr("History")); err != nil {
		t.Fatal(err)
	}
	updates.pump(t, tt, "history files", func() bool {
		return a.workspaceTab == sectionHistory && !a.commitFilesLoading && len(a.commitFiles) > 0
	})
	if !a.professionalWorkspace.treeOpen {
		clickProfessionalButton(t, tt, tr("Directory tree"))
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	divider := historyPaneDividerBounds(t, tt)
	detailWidth := float32(1024) - (divider.X + divider.W/2)
	if math.Abs(float64(detailWidth-271)) > 4 {
		t.Fatalf("detail width = %.1f, want approximately 271", detailWidth)
	}
	historyAssertDetailLayout(t, tt, divider, 1024)
	branches := historySpacingRect(t, tt, "Show branches")
	sizes := historySpacingRect(t, tt, "Show file sizes")
	modes := historySpacingRect(t, tt, "Show files as a flat list")
	if branches.Y+branches.H > modes.Y+1 || sizes.Y+sizes.H > modes.Y+1 {
		t.Fatalf("metadata buttons overlap the file toolbar: branches=%+v sizes=%+v modes=%+v", branches, sizes, modes)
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
	clickProfessionalHistoryFinder(t, tt)
	for _, width := range []float32{820, 1040, 1440, 960} {
		tt.Resize(width, 700)
		redraw()
		tt.Frame()
		finishFrames(tt)
		more := historySpacingRect(t, tt, "More history detail actions")
		search := historySpacingRect(t, tt, "Find a file")
		divider := historyPaneDividerBounds(t, tt)
		if search.Y < more.Y+more.H+2-1.5 || search.W < (width-divider.X)*0.8 {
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
		message := historySpacingRect(t, tt, "Commit message")
		if title.W <= 0 || title.X < message.X+9 || title.X+title.W > edit.X+1 ||
			title.Y < message.Y+9 || title.Y+title.H > message.Y+message.H || edit.X+edit.W > message.X+message.W {
			t.Fatalf("subject or edit control outside message box at %.0f: title=%+v edit=%+v box=%+v", width, title, edit, message)
		}
		for _, label := range []string{"More commit actions", "Copy commit hash", "Find a file", "More history detail actions"} {
			r := historySpacingRect(t, tt, label)
			if r.X < divider.X+10 || r.X+r.W > width-10 {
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
