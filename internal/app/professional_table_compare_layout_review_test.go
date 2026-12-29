package app

import (
	"context"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalTableComparePathPairsAndDisclosure(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			before := currentLanguage
			currentLanguage = lang
			t.Cleanup(func() { currentLanguage = before })
			a := newApp(fakeOpener{})
			tt := ui.NewTester(func() {
				newUI()
				if lang == "en" {
					ui.Current().SetTheme(ui.LightTheme())
				} else {
					ui.Current().SetTheme(ui.DarkTheme())
				}
				a.professionalTableComparePage()
			}, 1040, 655)
			t.Cleanup(tt.Close)
			tt.Frame()
			for _, width := range []float32{1040, 820, 960, 1280, 1440} {
				tt.Resize(width, 655)
				finishFrames(tt)
				disclosure := professionalButtonBounds(t, tt, tr("Difference settings"))
				if absF(disclosure.X-25) > 1 || absF(disclosure.H-28) > 1 {
					t.Fatalf("width %.0f disclosure=%+v", width, disclosure)
				}
				var previous ui.Rect
				for _, pair := range [][2]string{{"Source file path", "Choose source file"}, {"Target file path", "Choose target file"}} {
					input, ok := tt.AccessByRole(ui.RoleTextField, tr(pair[0]))
					pick := professionalButtonBounds(t, tt, tr(pair[1]))
					field := input.Bounds
					if !ok || input.Offscreen || field.W < 200 || absF(pick.X-field.X-field.W-4) > 1.5 || absF(field.Y+field.H/2-pick.Y-pick.H/2) > 1 || absF(pick.H-30) > 1 {
						t.Fatalf("width %.0f: %s field=%+v picker=%+v", width, pair[0], field, pick)
					}
					if previous.W > 0 && (absF(previous.W-field.W) > 1.5 || absF(previous.Y-field.Y) > 1) {
						t.Fatalf("unequal A/B fields: %+v %+v", previous, field)
					}
					previous = field
				}
				choose := professionalButtonBounds(t, tt, tr("Choose target file"))
				compare := professionalButtonBounds(t, tt, tr("Compare tables"))
				if absF(choose.X+choose.W-compare.X-compare.W) > 1.5 || absF(compare.Y-choose.Y-choose.H-8) > 1.5 {
					t.Fatalf("compare should align under B: %+v %+v", choose, compare)
				}
			}
			first := professionalButtonBounds(t, tt, tr("Choose source file"))
			clickProfessionalButton(t, tt, tr("Difference settings"))
			finishFrames(tt)
			collapsed := professionalButtonBounds(t, tt, tr("Choose source file"))
			if collapsed.Y >= first.Y-50 || absF(collapsed.X-first.X) > 1 {
				t.Fatalf("collapse shifted the path horizontally or did not reclaim space: %+v %+v", first, collapsed)
			}
			requireClean(t, tt)
		})
	}
}

func TestProfessionalTableCompareResultColumnsAndLongDetails(t *testing.T) {
	before := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = before })
	long := strings.Repeat("repository-folder/", 20)
	a := &tableCompareTable{Path: "/synthetic/" + long + "a.csv", MaxColumns: 2, Rows: [][]string{{"id", "value"}, {"1", strings.Repeat("source\n", 140)}}}
	b := &tableCompareTable{Path: "/synthetic/" + long + "b.csv", MaxColumns: 2, Rows: [][]string{{"id", "value"}, {"1", "new"}}}
	report, problem := compareTableCompareTables(context.Background(), a, b, tableCompareOptions{FirstRowHeader: true})
	if problem.Kind != tableCompareProblemNone {
		t.Fatalf("report: %+v", problem)
	}
	tt := ui.NewTester(func() { newUI(); (&tableComparePageState{}).resultView(report, true) }, 820, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	for _, w := range []float32{820, 960, 1040, 1280, 1440} {
		tt.Resize(w, 700)
		finishFrames(tt)
		source, ok := tt.AccessByRole(ui.RoleColumnHeader, "Source column · value")
		target, found := tt.AccessByRole(ui.RoleColumnHeader, "Target column · value")
		if !ok || !found || target.Offscreen || absF(source.UnclippedBounds.W-target.UnclippedBounds.W) > 1.5 || target.UnclippedBounds.X+target.UnclippedBounds.W > w-10 {
			t.Fatalf("width %.0f: second pair clipped or unbalanced: %+v %+v", w, source, target)
		}
	}
	tt.Resize(820, 700)
	finishFrames(tt)
	toggle := professionalButtonBounds(t, tt, "Switch to file view")
	details := professionalButtonBounds(t, tt, "Cell details")
	if absF(toggle.H-28) > 1 || absF(toggle.Y-details.Y) > 1 {
		t.Fatalf("toolbar: %+v %+v", toggle, details)
	}
	beforeHeader, ok := tt.AccessByRole(ui.RoleColumnHeader, "Source row")
	if !ok {
		t.Fatal("missing row header")
	}
	clickProfessionalButton(t, tt, "Cell details")
	finishFrames(tt)
	after, ok := tt.AccessByRole(ui.RoleColumnHeader, "Source row")
	if dy := after.Bounds.Y - beforeHeader.Bounds.Y; !ok || after.Offscreen || dy < 20 || dy > 120 {
		t.Fatalf("long details should scroll in their own area: dy=%.1f", dy)
	}
	clickProfessionalButton(t, tt, "Switch to file view")
	finishFrames(tt)
	left, ok := tt.Find("A · " + a.Path)
	right, found := tt.Find("B · " + b.Path)
	if !ok || !found || absF(left.Y-right.Y) > 1 || absF(left.W-right.W) > 1.5 || absF(right.X-left.X-left.W-8) > 1.5 {
		t.Fatalf("long paths unbalanced: %+v %+v", left, right)
	}
	clickProfessionalButton(t, tt, "Switch to difference view")
	finishFrames(tt)
	if !tt.HasText("B · new") {
		t.Fatal("switch lost the selected cell details")
	}
	requireClean(t, tt)
}
