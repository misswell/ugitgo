package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestCompareWindowRefAndActionGeometryAcrossResize(t *testing.T) {
	host, _, child := comparisonControlsFixture(t, []repository.CommitFile{})
	from := "feature/" + strings.Repeat("long-ref-", 16)
	host.fromSig.Set(from)
	child.Frame()
	for _, lang := range []string{"en", "zh-Hans"} {
		if lang == "zh-Hans" {
			host.settings.Language = lang
			host.settings.FontSize = 18
			host.setThemeSettings()
			host.publishHeader()
			child.SetDark(true)
		}
		for _, width := range []float32{1040, 820, 560, 960, 1280, 1440, 820} {
			child.Resize(width, 700)
			child.Frame()
			finishFrames(child)
			if child.HasText(host.text("No matches")) {
				t.Fatalf("%s %.0f: closed ref popup leaked its empty state into the header", lang, width)
			}
			rect := func(label string) ui.Rect {
				t.Helper()
				// Exact mode can name the caption and the editable field alike.
				role := ui.RoleButton
				if label == "From ref" || label == "To ref" {
					role = ui.RoleComboBox
				}
				item, ok := child.AccessByRole(role, host.text(label))
				r := item.Bounds
				if !ok || item.Offscreen || r.W <= 0 || r.W+1 < item.UnclippedBounds.W ||
					r.X < 11 || r.X+r.W > width-11 {
					t.Fatalf("%s %.0f: clipped %q: %+v", lang, width, label, item)
				}
				historySpacingNear(t, label+" height", r.H, compareControlHeight)
				return r
			}
			start, swap, end := rect("From ref"), rect("Swap refs"), rect("To ref")
			t.Logf("%s %.0f: source=%+v swap=%+v target=%+v", lang, width, start, swap, end)
			historySpacingNear(t, "ref widths", start.W, end.W)
			historySpacingNear(t, "swap width", swap.W, compareControlHeight)
			historySpacingNear(t, "source gap", swap.X-start.X-start.W, 8)
			historySpacingNear(t, "target gap", end.X-swap.X-swap.W, 8)
			historySpacingNear(t, "source alignment", start.Y, swap.Y)
			historySpacingNear(t, "target alignment", end.Y, swap.Y)
			if start.W < 195 || start.W > 301 {
				t.Fatalf("ref width at %.0f: %+v", width, start)
			}
			compare, refresh, cancel := rect("Compare"), rect("Refresh comparison"), rect("Cancel comparison")
			historySpacingNear(t, "refresh gap", refresh.X-compare.X-compare.W, 4)
			historySpacingNear(t, "cancel gap", cancel.X-refresh.X-refresh.W, 4)
			historySpacingNear(t, "refresh alignment", refresh.Y, compare.Y)
			historySpacingNear(t, "cancel alignment", cancel.Y, compare.Y)
			if width == 560 {
				historySpacingNear(t, "wrapped actions", compare.Y-end.Y-end.H, 8)
			} else {
				historySpacingNear(t, "inline actions", compare.Y, end.Y)
				historySpacingNear(t, "ref to actions", compare.X-end.X-end.W, 8)
			}
			if host.fromSig.Peek() != from || host.toSig.Peek() != "topic/test" {
				t.Fatal("resizing replaced the draft references")
			}
		}
	}
}
