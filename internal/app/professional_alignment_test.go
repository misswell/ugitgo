package app

import (
	"fmt"
	"image"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Check the rendered foreground separately from the hit area. A centered
// container can still have a glyph in its top-left corner. These fixtures
// use UGit Dark, whose surfaces and borders are below the foreground cutoff.
func checkCenteredForeground(t *testing.T, frame *image.RGBA, label string, r ui.Rect) {
	t.Helper()
	area := image.Rect(int(r.X)+2, int(r.Y)+2, int(r.X+r.W)-2, int(r.Y+r.H)-2)
	var ink image.Rectangle
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			c := frame.RGBAAt(x, y)
			if max(c.R, c.G, c.B) >= 110 {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	dx := float64(ink.Min.X+ink.Max.X)/2 - float64(r.X+r.W/2)
	dy := float64(ink.Min.Y+ink.Max.Y)/2 - float64(r.Y+r.H/2)
	if ink.Empty() || math.Abs(dx) > 1.5 || math.Abs(dy) > 1.5 {
		t.Errorf("%s foreground %v in %+v, center offset %.1f,%.1f", label, ink, r, dx, dy)
	}
}

func TestProfessionalControlAlignment(t *testing.T) {
	before := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = before })
	for _, size := range [][2]int{{1024, 660}, {1280, 800}, {1864, 1050}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			s, tt, updates, home, _ := parityReviewFixture(t, false, size[0], size[1])
			s.activate(s.indexOf(home))
			updates.pump(t, tt, "home tabs", func() bool {
				return s.activeTab() == home && tt.HasText(tr("Clone repository"))
			})
			finishFrames(tt)
			tab := requireRect(t, tt, tr("Home"))
			frame := tt.Image()
			check := func(label string, centerY float32) {
				t.Helper()
				info, ok := professionalControlInfo(tt, tr(label))
				if !ok || info.Offscreen {
					t.Fatalf("missing visible control %q", label)
				}
				r := info.Bounds
				if delta := (r.Y + r.H/2) - centerY; math.Abs(float64(delta)) > 0.5 {
					t.Errorf("%s is %.1fpx away from the row center", label, delta)
				}
				checkCenteredForeground(t, frame, label, r)
			}
			for _, label := range []string{"Repositories", "New tab", "Check for updates", "All tabs"} {
				check(label, tab.Y+tab.H/2)
			}
			recent, ok := professionalControlInfo(tt, tr("Recent"))
			if !ok {
				t.Fatal("missing recent tab")
			}
			for _, label := range []string{"Recent", "Favorites", "All"} {
				check(label, recent.Bounds.Y+recent.Bounds.H/2)
			}
		})
	}
}

func TestPinnedTabIconAlignment(t *testing.T) {
	s, tt, _, _ := newShellShot(t, true, defaultTheme)
	t.Cleanup(s.shutdown)
	redraw()
	tt.Frame()
	finishFrames(tt)
	pinned := s.tabs[0]
	tab, ok := tt.AccessByRole(ui.RoleTab, pinned.title())
	if !ok || !pinned.pinned {
		t.Fatal("missing pinned tab")
	}
	checkCenteredForeground(t, tt.Image(), "pin", tab.Bounds)
}

func TestProfessionalChangesSearchAlignment(t *testing.T) {
	h, _ := changesTestAppIn(t, parityPendingSnapshot().Files, 1024, 660)
	h.app.fileSearch = "main"
	h.refresh()
	finishFrames(h.tester)
	bar := requireRect(t, h.tester, "Changes toolbar")
	field, ok := h.tester.AccessByRole(ui.RoleTextField, "Search files")
	if !ok {
		t.Fatal("search field missing")
	}
	requireRectInside(t, "search field", field.UnclippedBounds, bar)
	for _, name := range []string{"Previous file search result", "Next file search result", "File filters", "Collapse file list"} {
		info, ok := h.tester.AccessNamed(name)
		if !ok || info.Offscreen {
			t.Fatalf("missing action %q", name)
		}
		requireRectInside(t, name, info.UnclippedBounds, bar)
		center := info.Bounds.Y + info.Bounds.H/2
		if math.Abs(float64(center-bar.Y-bar.H/2)) > 1 {
			t.Errorf("%s is off center: %+v inside %+v", name, info.Bounds, bar)
		}
	}
}

func TestChangesToolbarAfterDividerDrag(t *testing.T) {
	h, _ := changesTestAppIn(t, parityPendingSnapshot().Files, 1024, 660)
	h.app.professionalChangesWidthDragged = true
	for _, width := range []float32{320, 321, 280, 270, 260, 250, 240, 200, 160, 360, 380} {
		h.app.professionalChangesPaneWidth = width
		for _, query := range []string{"", "main"} {
			h.app.fileSearch = query
			h.refresh()
			finishFrames(h.tester)
			bar := requireRect(t, h.tester, "Changes toolbar")
			if math.Abs(float64(bar.W-width)) > 1 {
				t.Fatalf("toolbar width %v, want %v", bar.W, width)
			}
			commit := requireRect(t, h.tester, "Commit area")
			message, ok := h.tester.AccessByRole(ui.RoleTextField, "Commit message")
			if !ok || message.Offscreen || message.Bounds.H < 55 {
				t.Fatalf("%vpx: missing usable message editor: %+v", width, message.Bounds)
			}
			requireRectInside(t, "commit message", message.UnclippedBounds, commit)
			expand := requireRect(t, h.tester, "Write a longer commit message")
			requireRectInside(t, "expand", expand, message.Bounds)
			for _, name := range []string{"Push to the remote", "Amend commit"} {
				box, ok := h.tester.AccessByRole(ui.RoleCheckBox, name)
				if !ok || box.Offscreen || box.UnclippedBounds.Y+box.UnclippedBounds.H > message.Bounds.Y+0.5 {
					t.Errorf("%vpx: %s missing or overlaps message: %+v", width, name, box.UnclippedBounds)
				}
				requireRectInside(t, name, box.UnclippedBounds, commit)
			}
			if dir := os.Getenv("MYGO_SHOTS"); dir != "" && (width == 160 || width == 240) && query != "" {
				saveScreenshot(t, dir, fmt.Sprintf("changes-divider-%.0f", width), h.tester)
			}
			field, ok := h.tester.AccessByRole(ui.RoleTextField, "Search files")
			// In the centered mode the idle search is the magnifier. The same
			// text field expands when focused or when a query is present.
			compact := width >= 250 && query == ""
			if !ok || field.Offscreen || compact && (field.UnclippedBounds.W != 32 || field.UnclippedBounds.H != 26) || !compact && field.UnclippedBounds.W < 70 {
				t.Fatalf("missing usable search field in %vpx pane (query %q): %+v", width, query, field.UnclippedBounds)
			}
			requireRectInside(t, "search", field.UnclippedBounds, bar)
			labels := []string{"File filters"}
			if compact && width < 300 {
				labels = append(labels, "More actions")
			} else {
				labels = append(labels, "Collapse file list")
			}
			if query != "" {
				labels = append(labels, "Previous file search result", "Next file search result")
			}
			for _, label := range labels {
				info, ok := h.tester.AccessNamed(label)
				if label == "More actions" {
					// The repository header and diff pane have their own overflow buttons.
					ok = false
					for _, candidate := range h.tester.AccessAll() {
						r := candidate.UnclippedBounds
						if candidate.Name == label && !candidate.Offscreen && r.Y >= bar.Y && r.Y < bar.Y+bar.H && r.X >= bar.X && r.X < bar.X+bar.W {
							info, ok = candidate, true
							break
						}
					}
				}
				if !ok || info.Offscreen {
					t.Errorf("%vpx query=%q: %s unavailable", width, query, label)
					continue
				}
				requireRectInside(t, label, info.UnclippedBounds, bar)
			}
		}
	}
}
