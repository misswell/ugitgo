package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

func professionalNavigationTextInk(t *testing.T, tt *ui.Tester, button ui.Rect, theme *ui.Theme, selected bool, label string) {
	t.Helper()
	color := theme.Text
	if selected {
		color = theme.AccentText
	}
	// The icon occupies the left side; sample the central label area, away
	// from the icon and the changes-count badge.
	textArea := ui.Rect{X: button.X + 34, Y: button.Y + 5, W: button.W - 58, H: button.H - 10}
	if !areaHasColor(tt, textArea, color) {
		t.Fatalf("navigation %q has no visible label ink in %+v", label, textArea)
	}
}

func TestProfessionalWorkspaceSpacingAcrossWidths(t *testing.T) {
	before := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = before })
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{
		"docs/guide.md": "guide\n", "main.go": "package main\n",
	}, true, 1024)
	h.refresh()

	header, ok := h.tester.Find("Repository header")
	if !ok || header.H != 41 {
		t.Fatalf("compact header: %+v", header)
	}
	repo := professionalButtonBounds(t, h.tester, "Repository actions")
	if repo.W != 164 {
		t.Fatalf("compact repository column width = %v", repo.W)
	}
	previousRight := repo.X + repo.W
	theme := themeForSettings(h.app.settings, false)
	for _, label := range []string{"Workspace", "Changes", "History"} {
		button := professionalButtonBounds(t, h.tester, label)
		if button.W != 94 || button.H != 28 || button.X < previousRight {
			t.Fatalf("compact navigation %q: button=%+v", label, button)
		}
		professionalNavigationTextInk(t, h.tester, button, theme, label == "Workspace", label)
		previousRight = button.X + button.W
	}
	if !testControlFullyVisible(h.tester, "Switch branch") {
		t.Fatal("branch switch is clipped")
	}
	if !testControlFullyVisible(h.tester, "Copy repository path") {
		t.Fatal("status path is clipped")
	}
	path := professionalButtonBounds(t, h.tester, "Copy repository path")
	if path.W > 230 {
		t.Fatalf("status path takes too much room: %+v", path)
	}
	if err := h.tester.Click("Copy repository path"); err != nil {
		t.Fatal(err)
	}
	if got := h.tester.Clipboard(); got != h.app.snapshot.Root {
		t.Fatalf("copied path = %q", got)
	}
	for _, label := range []string{"More status actions", "Command log"} {
		if !testControlFullyVisible(h.tester, label) {
			t.Fatalf("status action %q is clipped", label)
		}
	}

	clickProfessionalButton(t, h.tester, "repo")
	h.refresh()
	field, ok := h.tester.AccessByRole(ui.RoleTextField, "Path")
	if !ok {
		t.Fatal("path input missing")
	}
	h.tester.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	h.tester.Type("docs")
	h.refresh()
	h.tester.Resize(600, 660)
	h.refresh()
	field, ok = h.tester.AccessByRole(ui.RoleTextField, "Path")
	if !ok || field.Value != "docs" || field.Offscreen || field.Bounds.X < 0 || field.Bounds.X+field.Bounds.W > 600 {
		t.Fatalf("narrow path input lost its draft or is clipped: %+v", field)
	}
	if !h.app.professionalWorkspace.treeOpen {
		t.Fatal("resizing closed the directory tree")
	}
	tree := professionalButtonBounds(t, h.tester, "Hide directory tree")
	editor := professionalButtonBounds(t, h.tester, "Editor")
	grid := professionalButtonBounds(t, h.tester, "Grid view")
	list := professionalButtonBounds(t, h.tester, "List view")
	if editor.Y <= tree.Y || grid.Y != editor.Y || list.Y != editor.Y || grid.X-editor.X-editor.W < 6 || list.X-grid.X-grid.W < 6 || list.X+list.W > 600 {
		t.Fatalf("narrow workspace controls crowd or overlap: tree=%+v editor=%+v grid=%+v list=%+v", tree, editor, grid, list)
	}
	clickProfessionalButton(t, h.tester, "List view")
	h.refresh()
	if h.app.professionalWorkspace.viewMode != professionalWorkspaceListView {
		t.Fatal("list button did not switch views")
	}
	clickProfessionalButton(t, h.tester, "Grid view")
	h.refresh()
	if h.app.professionalWorkspace.viewMode != professionalWorkspaceGridView {
		t.Fatal("grid button did not restore the grid")
	}
	for _, label := range []string{"More status actions", "Command log"} {
		if !testControlFullyVisible(h.tester, label) {
			t.Fatalf("narrow status action %q is clipped", label)
		}
	}
}

func TestProfessionalChineseNavigationRestoresTextAfterResize(t *testing.T) {
	before := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = before })
	_, tt, updates, _, project := parityReviewFixture(t, false, 740, 660)
	clickProfessionalButton(t, tt, tr("Workspace"))
	updates.pump(t, tt, "workspace", func() bool {
		return project.app.workspaceTab == sectionCode && project.app.professionalWorkspace.loaded
	})
	for _, label := range []string{"Workspace", "Changes navigation", "History"} {
		button := professionalButtonBounds(t, tt, tr(label))
		want := float32(40)
		if label == "Changes navigation" {
			want = 58
		}
		if button.W != want || button.H != 28 || !testControlFullyVisible(tt, tr(label)) {
			t.Fatalf("compact navigation %q: button=%+v", label, button)
		}
	}
	tt.Resize(1080, 660)
	redraw()
	tt.Frame()
	finishFrames(tt)
	theme := themeForSettings(project.app.settings, true)
	for _, label := range []string{"Workspace", "Changes navigation", "History"} {
		button := professionalButtonBounds(t, tt, tr(label))
		if button.W != 90 {
			t.Fatalf("Chinese navigation %q: button=%+v", label, button)
		}
		professionalNavigationTextInk(t, tt, button, theme, label == "Workspace", label)

		// The expanded row centers a 16px icon, a 6px gap and the full-width
		// characters. Only Changes has a gap and a single-digit badge after
		// the label. Check inside each cell, excluding both neighbours.
		chars := []rune(tr(label))
		center := button.X + button.W/2 + 11
		if label == "Changes navigation" {
			center -= 12
		}
		ink := theme.Text
		if label == "Workspace" {
			ink = theme.AccentText
		}
		cell := ui.Rect{X: center - float32(len(chars))*6.5 + 1, Y: button.Y + 5, W: 11, H: button.H - 10}
		for _, ch := range chars {
			if !areaHasColor(tt, cell, ink) {
				t.Fatalf("navigation %q has no ink for %q in %+v", label, ch, cell)
			}
			cell.X += 13
		}
	}
}

func TestProfessionalNavigationHanGlyphs(t *testing.T) {
	// Inspect the bundled face directly so installed CJK fonts cannot
	// mask missing or empty outlines when the translations change.
	face, err := sfnt.Parse(professionalNavigationHan)
	if err != nil {
		t.Fatal(err)
	}
	var buf sfnt.Buffer
	if family, err := face.Name(&buf, sfnt.NameIDFamily); err != nil || family != professionalNavigationHanFamily {
		t.Fatalf("navigation font family = %q, error = %v", family, err)
	}
	before := currentLanguage
	t.Cleanup(func() { currentLanguage = before })
	for _, lang := range []string{"zh-Hans", "zh-Hant"} {
		currentLanguage = lang
		for _, label := range []string{
			tr("Workspace"), tr(professionalChangesNavigationLabel()), tr("History"),
			professionalHomeTabText("Recent"), professionalHomeTabText("Favorites"), professionalHomeTabText("All"),
		} {
			for _, ch := range label {
				id, err := face.GlyphIndex(&buf, ch)
				if err != nil || id == 0 {
					t.Fatalf("%s navigation %q missing glyph %q: %v", lang, label, ch, err)
				}
				outline, err := face.LoadGlyph(&buf, id, fixed.I(13), nil)
				if err != nil || len(outline) == 0 {
					t.Fatalf("%s navigation %q empty glyph %q: %v", lang, label, ch, err)
				}
			}
		}
	}
}
