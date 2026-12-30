package app

import (
	"math"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func requireChangesCenter(t *testing.T, label string, rect ui.Rect, y float32) {
	t.Helper()
	if math.Abs(float64(rect.Y+rect.H/2-y)) > 1 {
		t.Errorf("%s at %+v is not centered at y=%v", label, rect, y)
	}
}

func requireChangesPair(t *testing.T, tt *ui.Tester, parent ui.Rect, left, right string) {
	t.Helper()
	a, b := requireRect(t, tt, left), requireRect(t, tt, right)
	requireRectInside(t, left, a, parent)
	requireRectInside(t, right, b, parent)
	requireChangesCenter(t, right, b, a.Y+a.H/2)
	if gap := b.X - a.X - a.W; gap < 3.5 || gap > 4.5 {
		t.Errorf("%q to %q gap = %v, want 4 DIP (%+v, %+v)", left, right, gap, a, b)
	}
}

func TestProfessionalChangesCompactHeaderGeometry(t *testing.T) {
	const path = "src/目录/very-long-name-for-selected-file.go"
	h, _ := changesTestAppIn(t, []repository.File{
		{Path: path, Status: " M", Unstaged: true, Tracked: true},
		{Path: "staged.txt", Status: "M ", Staged: true, Tracked: true},
	}, 1040, 700)
	h.app.fileTreeMode = false
	h.app.professionalChangesWidthDragged = true
	h.refresh()
	parityChooseChangeRow(t, h, path, false)
	for _, width := range []float32{240, 160, 240} {
		h.app.professionalChangesPaneWidth = width
		h.refresh()
		finishFrames(h.tester)
		sections := requireRect(t, h.tester, "Changes sections")
		title := requireRect(t, h.tester, "Collapse Changes")
		act := requireRect(t, h.tester, "Stage all changes")
		row := requireRect(t, h.tester, path)
		requireRectInside(t, "stage all", act, sections)
		requireChangesPair(t, h.tester, row, "Discard "+path, "Stage "+path)
		requireChangesCenter(t, "stage file", requireRect(t, h.tester, "Stage "+path), row.Y+row.H/2)
		if width == 160 {
			requireChangesCenter(t, "compact title", title, sections.Y+14)
			requireChangesCenter(t, "compact actions", act, sections.Y+42)
		} else {
			requireChangesCenter(t, "title", title, sections.Y+15)
			requireChangesCenter(t, "actions", act, sections.Y+15)
		}
		if act.Y+act.H > row.Y-3 {
			t.Errorf("actions touch the first file at %v DIP: %+v / %+v", width, act, row)
		}
		stash := requireRect(t, h.tester, "Stashed Changes")
		commit := requireRect(t, h.tester, "Commit area")
		if stash.H != 30 || commit.H != professionalCommitBoxHeight || math.Abs(float64(commit.Y-stash.Y-stash.H)) > 1 {
			t.Errorf("stash/commit boundary %+v / %+v", stash, commit)
		}
	}
}

// Icon buttons expose a single accessible node. Check the first painted
// glyph after the icon, allowing for the font's left side bearing.
func requireChangesLabelInset(t *testing.T, tt *ui.Tester, row ui.Rect, inset int) {
	t.Helper()
	img := tt.Image()
	for x := inset - 4; x <= inset+4; x++ {
		for y := int(row.Y) + 3; y < int(row.Y+row.H)-3; y++ {
			if img.At(int(row.X)+x, y) != img.At(int(row.X)+3, y) {
				if x < inset-1 || x > inset+2 {
					t.Errorf("first painted text pixel at %d, want inset %d in %+v", x, inset, row)
				}
				return
			}
		}
	}
	t.Errorf("no label painted near inset %d in %+v", inset, row)
}

func TestProfessionalChangesGroupPitch(t *testing.T) {
	h, _, _ := parityPendingHarness(t, parityPendingSnapshot().Files)
	a := h.app
	if !a.assignProfessionalChangeGroup(a.professionalPickChanges("example.go", false), "UI review", true) {
		t.Fatal("create change group")
	}
	h.refresh()
	finishFrames(h.tester)
	head := requireRect(t, h.tester, "Collapse UI review")
	file := requireRect(t, h.tester, "example.go")
	if head.H != 25 || file.H != 25 || math.Abs(float64(file.Y-head.Y-25)) > 0.5 {
		t.Errorf("group and file should follow the 25 DIP pitch: %+v / %+v", head, file)
	}
	requireChangesLabelInset(t, h.tester, head, 27)
}

func TestProfessionalChangesStashEntrySpacing(t *testing.T) {
	h, _ := changesTestAppIn(t, unstagedTrackedFile(), 1040, 700)
	h.app.professionalChangesWidthDragged = true
	h.app.professionalChangesPaneWidth = 350
	h.refresh()
	finishFrames(h.tester)
	entry := requireRect(t, h.tester, "Stashed Changes")
	requireChangesLabelInset(t, h.tester, entry, 29)
	if entry.H != 30 {
		t.Errorf("stash entry height = %v, want 30 DIP", entry.H)
	}
}

func TestProfessionalChangesCenteredFileModesAndSearch(t *testing.T) {
	h, _ := changesTestAppIn(t, unstagedTrackedFile(), 1864, 1050)
	h.app.professionalChangesWidthDragged = true
	h.app.fileTreeMode = false
	for _, width := range []float32{350, 360, 520, 980, 1200} {
		h.app.professionalChangesPaneWidth = width
		h.refresh()
		finishFrames(h.tester)
		bar := requireRect(t, h.tester, "Changes toolbar")
		flat := requireRect(t, h.tester, "Show files as a flat list")
		tree := requireRect(t, h.tester, "Show files as tree")
		search, ok := h.tester.AccessByRole(ui.RoleTextField, "Search files")
		if !ok || search.Offscreen {
			t.Fatalf("width %v: search field unavailable", width)
		}
		field := search.UnclippedBounds
		if bar.H != 35 || flat.W != 50 || tree.W != 50 || flat.H != 25 || tree.H != 25 ||
			math.Abs(float64(tree.X-flat.X-flat.W)) > 0.5 ||
			math.Abs(float64(flat.X+50-bar.X-bar.W/2)) > 0.5 {
			t.Errorf("width %v: toolbar %+v, modes %+v / %+v", width, bar, flat, tree)
		}
		if field.X < tree.X+tree.W-0.5 {
			t.Errorf("width %v: search overlaps the modes: %+v / %+v", width, field, tree)
		}
		for _, label := range []string{"Sort changed files", "File filters", "Collapse file list"} {
			rect := requireRect(t, h.tester, label)
			requireRectInside(t, label, rect, bar)
		}
	}
	h.app.professionalChangesPaneWidth = 350
	h.refresh()
	finishFrames(h.tester)
	searchField, ok := h.tester.AccessByRole(ui.RoleTextField, "Search files")
	if !ok || searchField.Offscreen {
		t.Fatal("compact search field unavailable")
	}
	h.tester.ClickAt(searchField.Bounds.Center())
	h.refresh()
	finishFrames(h.tester)
	if !h.app.sectionSearch[sectionChanges].Focused() {
		t.Fatal("expanding the compact search must keep its focus")
	}
	expanded, ok := h.tester.AccessByRole(ui.RoleTextField, "Search files")
	if !ok || expanded.UnclippedBounds.W <= searchField.UnclippedBounds.W {
		t.Fatalf("focused search did not expand: compact=%+v focused=%+v", searchField.UnclippedBounds, expanded.UnclippedBounds)
	}
	h.tester.Type("work")
	h.refresh()
	finishFrames(h.tester)
	if h.app.fileSearch != "work" || !h.app.sectionSearch[sectionChanges].Focused() {
		t.Fatalf("search lost its query or focus: %q", h.app.fileSearch)
	}
	bar := requireRect(t, h.tester, "Changes toolbar")
	search, ok := h.tester.AccessByRole(ui.RoleTextField, "Search files")
	if !ok || search.Offscreen {
		t.Fatal("focused search field unavailable")
	}
	requireRectInside(t, "search", search.UnclippedBounds, bar)
	for _, label := range []string{"Previous file search result", "Next file search result", "File filters", "Collapse file list"} {
		requireRectInside(t, label, requireRect(t, h.tester, label), bar)
	}
	openChangesToolbarMoreActions(t, h)
	h.requireMenuLabels(t, "Show files as tree", "Sort changed files", "Sections and files")
	h.chooseMenuItem(t, "Show files as tree")
	if !h.app.fileTreeMode || h.app.fileSearch != "work" {
		t.Fatalf("menu did not switch mode while preserving search: tree=%v query=%q", h.app.fileTreeMode, h.app.fileSearch)
	}
}

func TestProfessionalChangesDirectoryTreeReferenceWidth(t *testing.T) {
	before := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = before })
	_, tt, updates, _, project := parityReviewFixture(t, false, 1040, 700)
	a := project.app
	if !a.professionalWorkspace.treeOpen {
		clickProfessionalButton(t, tt, tr("Directory tree"))
	}
	a.openProfessionalPage(sectionChanges)
	a.changed()
	updates.pump(t, tt, "changes with directory tree", func() bool {
		return a.workspaceTab == sectionChanges && !a.diffLoading && a.diffState != nil
	})
	for _, width := range []float32{1040, 1024, 720} {
		tt.Resize(width, 700)
		redraw()
		tt.Frame()
		finishFrames(tt)
		bar := requireRect(t, tt, tr("Changes toolbar"))
		details := requireRect(t, tt, tr("File details"))
		if details.X < bar.X+bar.W-1 || details.W < 259 {
			t.Fatalf("window %v: changes %+v crowds file details %+v", width, bar, details)
		}
		if width >= 1024 {
			flat := requireRect(t, tt, tr("Show files as a flat list"))
			tree := requireRect(t, tt, tr("Show files as tree"))
			if math.Abs(float64(bar.W-(width-250-524))) > 1 || details.W < 520 || flat.W != 50 || tree.W != 50 ||
				math.Abs(float64(flat.X+50-bar.X-bar.W/2)) > 0.5 || math.Abs(float64(tree.X-flat.X-flat.W)) > 0.5 {
				t.Errorf("window %v: changes %+v, modes %+v / %+v, details %+v", width, bar, flat, tree, details)
			}
			search, ok := tt.AccessByRole(ui.RoleTextField, tr("Search files"))
			if !ok || search.Offscreen {
				t.Fatalf("window %v: search unavailable", width)
			}
			requireRectInside(t, "search", search.UnclippedBounds, bar)
		} else if bar.X >= 200 && bar.W >= 350 {
			t.Errorf("window %v: narrow directory layout did not reduce changes width: %+v", width, bar)
		}
	}
}

func TestProfessionalChangesDiffToolbarGeometry(t *testing.T) {
	before := currentLanguage
	t.Cleanup(func() { currentLanguage = before })
	h, _ := changesTestAppIn(t, []repository.File{{Path: "src/长路径/long-filename-for-a-diff-header.go", Status: " M", Tracked: true, Unstaged: true}}, 1040, 700)
	for _, width := range []float32{820, 960, 1040, 1280, 1440} {
		h.tester.Resize(width, 700)
		h.tester.SetDark(width < 1040)
		h.app.settings.Language = "en"
		if width == 960 || width == 1280 {
			h.app.settings.Language = "zh-Hans"
		}
		h.app.professionalChangesWidthDragged = true
		h.app.professionalChangesPaneWidth = width - 480
		if width == 820 {
			h.app.professionalChangesPaneWidth = 460
		}
		h.refresh()
		finishFrames(h.tester)
		pane := requireRect(t, h.tester, tr("File details"))
		for _, pair := range [][2]string{{"Previous diff hunk", "Next diff hunk"}, {"Blame", "File history"}, {"Save diff", "File actions"}} {
			requireChangesPair(t, h.tester, pane, tr(pair[0]), tr(pair[1]))
		}
		expand := requireRect(t, h.tester, tr("Maximize panel"))
		layout := requireRect(t, h.tester, tr("Toggle diff layout"))
		if layout.Y < expand.Y+expand.H+3 {
			t.Errorf("diff toolbar touches header at %v: %+v / %+v", width, expand, layout)
		}
	}
}

func TestProfessionalChangesDiffSubtitleSpacing(t *testing.T) {
	a := newApp(fakeOpener{})
	change := changeRow{file: parityPendingSnapshot().Files[0], staged: true}
	a.diffKey = change.file.Path + "\x00staged"
	a.diffSplit = true
	a.diffState = &editor.DiffState{}
	result := ui.NewSignal(professionalDiffMetadata{})
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Text("header sentinel")
			a.professionalDiffMetadataSides(result, change)
			ui.Text("body sentinel")
		})
	}, 304, 120)
	t.Cleanup(tt.Close)
	tt.Frame()
	upper, lower := requireRect(t, tt, "header sentinel"), requireRect(t, tt, "body sentinel")
	y := upper.Y + upper.H
	if math.Abs(float64(lower.Y-y-24)) > 1 {
		t.Errorf("subtitle height %v, want 24", lower.Y-y)
	}
	for _, label := range []string{"Base version", "Staged changes"} {
		requireChangesCenter(t, label, requireRect(t, tt, tr(label)), y+12)
	}
}

func TestProfessionalChangesMergeBannerGeometry(t *testing.T) {
	h, _ := changesTestAppIn(t, []repository.File{{Path: "conflict.txt", Status: "UU", Unstaged: true, HasMergeConflicts: true}}, 1040, 700)
	h.app.snapshot.Operation = "merge"
	h.app.snapshot.OperationState = &repository.OperationState{Type: repository.OperationTypeMerge, Actions: []repository.OperationAction{repository.OperationActionAbort}}
	h.refresh()
	finishFrames(h.tester)
	banner := requireRect(t, h.tester, "Merge status")
	for _, label := range []string{"Abort", "View conflicts"} {
		button, ok := h.tester.AccessByRole(ui.RoleButton, label)
		if !ok || button.Offscreen {
			t.Fatalf("missing %s", label)
		}
		requireRectInside(t, label, button.UnclippedBounds, banner)
		requireChangesCenter(t, label, button.UnclippedBounds, banner.Y+15)
	}
	if err := h.tester.Click("View conflicts"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	finishFrames(h.tester)
	tabs, ok := h.tester.AccessByRole(ui.RoleGroup, "Open diffs")
	if !ok || tabs.Offscreen {
		t.Fatal("missing conflict file tabs")
	}
	requireRectInside(t, "conflict tabs", tabs.UnclippedBounds, requireRect(t, h.tester, "File details"))
}

// Match the two-row toolbar with the directory rail open in the 720x480
// shell. Exercise both sides with actual files, including while Ctrl+H is open.
func TestProfessionalChangesShortWindowKeepsBothRows(t *testing.T) {
	h, _ := changesTestAppIn(t, []repository.File{
		{Path: "work.go", Status: " M", Unstaged: true, Tracked: true},
		{Path: "index.go", Status: "M ", Staged: true, Tracked: true},
	}, 720, 480)
	a := h.app
	a.professionalChangesWidthDragged = true
	a.professionalChangesPaneWidth = 210
	a.commitSummary = "keep this draft"
	a.snapshot.Stashes = []repository.Stash{{Index: 0, Name: "saved work", Hash: "aaaa1111"}}
	for _, open := range []bool{false, true, false} {
		if open != a.professionalChangesStashOpen {
			a.toggleProfessionalChangesStash()
		}
		h.refresh()
		finishFrames(h.tester)
		body := requireRect(t, h.tester, "Changes sections")
		bar := requireRect(t, h.tester, "Changes toolbar")
		stash, ok := h.tester.AccessByRole(ui.RoleButton, "Stashed Changes")
		if !ok || stash.Offscreen || bar.H != 70 || body.Y < bar.Y+bar.H-1 || body.Y+body.H > stash.Bounds.Y+1 {
			t.Fatalf("drawer=%v toolbar=%+v lists=%+v stash=%+v", open, bar, body, stash.Bounds)
		}
		for _, name := range []string{"work.go", "index.go"} {
			row := requireRect(t, h.tester, name)
			requireRectInside(t, name, row, body)
			if row.H < a.listRowHeight()-1 {
				t.Errorf("%s clipped to %v", name, row.H)
			}
			if name == "work.go" && row.Y+row.H > body.Y+a.changesTopHeight+1 || name == "index.go" && row.Y < body.Y+a.changesTopHeight-1 {
				t.Errorf("%s crosses divider at %v: %+v", name, body.Y+a.changesTopHeight, row)
			}
		}
		commit := requireRect(t, h.tester, "Commit area")
		if commit.H < 133 || commit.H > 146 || commit.Y+commit.H > 481 {
			t.Errorf("short window commit bounds %+v", commit)
		}
		field := requireRect(t, h.tester, "Commit message")
		if field.H < 31 {
			t.Errorf("editor too short: %+v", field)
		}
		requireRectInside(t, "message", field, commit)
		requireRectInside(t, "expand message", requireRect(t, h.tester, "Write a longer commit message"), field)
		for _, label := range []string{"Push to the remote", "Amend commit"} {
			box, ok := h.tester.AccessByRole(ui.RoleCheckBox, label)
			if !ok || box.Offscreen || box.UnclippedBounds.Y+box.UnclippedBounds.H > field.Y+1 {
				t.Fatalf("%s overlaps message: %+v / %+v", label, box.UnclippedBounds, field)
			}
			requireRectInside(t, label, box.UnclippedBounds, commit)
		}
		submit := requireRect(t, h.tester, "Commit to main")
		requireRectInside(t, "submit", submit, commit)
		if math.Abs(float64(submit.Y-field.Y-field.H-4)) > 0.5 || submit.H != 32 || submit.Y+submit.H > commit.Y+commit.H-27 {
			t.Errorf("commit rows overlap: %+v / %+v / %+v", field, submit, commit)
		}
	}
	h.tester.Resize(900, 560)
	a.professionalChangesPaneWidth = 320
	h.refresh()
	finishFrames(h.tester)
	if commit := requireRect(t, h.tester, "Commit area"); commit.H != professionalCommitBoxHeight || a.commitSummary != "keep this draft" {
		t.Errorf("restoring reference height changed the draft or the editor: %+v / %q", commit, a.commitSummary)
	}
}

func TestProfessionalChangesStashDrawerMetadataSpacing(t *testing.T) {
	h, _ := reviewStashDrawer(t)
	stamp := professionalStashTime(h.app.snapshot.Stashes[0])
	parent := shortHash("12345678abcdef")
	h.waitFor(t, "stash metadata", func() bool { return h.tester.HasText(parent) && h.tester.HasText(stamp) })
	h.refresh()
	when := requireRect(t, h.tester, stamp)
	hash := requireRect(t, h.tester, parent)
	next := requireRect(t, h.tester, "older work")
	if hash.Y < when.Y+when.H+1 || hash.Y+hash.H > next.Y-1 || math.Abs(float64(hash.X-when.X)) > 1 {
		t.Errorf("narrow stash drawer should stack timestamp and parent before the next row: %+v / %+v / %+v", when, hash, next)
	}
}
