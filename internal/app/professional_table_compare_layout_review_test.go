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
			previous := currentLanguage
			currentLanguage = lang
			t.Cleanup(func() { currentLanguage = previous })
			a := newApp(fakeOpener{})
			tt := ui.NewTester(func() { newUI(); a.professionalTableComparePage() }, 1040, 655)
			t.Cleanup(tt.Close)
			tt.Frame()
			for _, width := range []float32{720, 820, 1040, 1440, 1600, 1864} {
				tt.Resize(width, 655)
				finishFrames(tt)
				title, found := tt.Find(tr("Table compare"))
				settings := professionalButtonBounds(t, tt, tr("Difference settings"))
				source, sourceOK := tt.AccessByRole(ui.RoleTextField, tr("Source file path"))
				target, targetOK := tt.AccessByRole(ui.RoleTextField, tr("Target file path"))
				swap := professionalButtonBounds(t, tt, tr("Source file")+" ↔ "+tr("Target file"))
				refresh := professionalButtonBounds(t, tt, tr("Compare tables"))
				sourcePick := professionalButtonBounds(t, tt, tr("Choose source file"))
				targetPick := professionalButtonBounds(t, tt, tr("Choose target file"))
				if !found || !sourceOK || !targetOK || source.Offscreen || target.Offscreen || absF(title.X-20) > 1 ||
					absF(settings.H-25) > 1 || absF(swap.W-38) > 1 || absF(swap.H-25) > 1 || absF(refresh.W-34) > 1 || absF(refresh.H-25) > 1 {
					t.Fatalf("width %.0f: title=%+v settings=%+v source=%+v target=%+v swap=%+v refresh=%+v", width, title, settings, source, target, swap, refresh)
				}
				if source.Bounds.H != 25 || target.Bounds.H != 25 || source.Bounds.W < 60 || target.Bounds.W < 60 || source.Bounds.W > 301 || target.Bounds.W > 301 ||
					absF(source.Bounds.W-target.Bounds.W) > 1.5 || absF(source.Bounds.Y-target.Bounds.Y) > 1 ||
					absF(sourcePick.X-source.Bounds.X-source.Bounds.W-4) > 1.5 || absF(targetPick.X-target.Bounds.X-target.Bounds.W-4) > 1.5 || refresh.X+refresh.W > width-19 {
					t.Fatalf("width %.0f: clipped or unbalanced toolbar: %+v %+v %+v %+v %+v", width, source.Bounds, target.Bounds, sourcePick, targetPick, refresh)
				}
				if width >= 1600 && absF(title.Y+title.H/2-source.Bounds.Y-source.Bounds.H/2) > 2 {
					t.Fatalf("wide toolbar should fit on one row: %+v %+v", title, source.Bounds)
				}
				if width <= 1440 && source.Bounds.Y < title.Y+title.H {
					t.Fatalf("narrow toolbar overlaps title: %+v %+v", title, source.Bounds)
				}
				empty, ok := tt.Find(tr("Choose a source file and a target file."))
				if !ok || absF(empty.X+empty.W/2-width/2) > 2 || empty.Y < source.Bounds.Y+source.Bounds.H {
					t.Fatalf("width %.0f: empty state %+v", width, empty)
				}
			}
			clickProfessionalButton(t, tt, tr("Difference settings"))
			finishFrames(tt)
			if _, ok := tt.AccessByRole(ui.RoleTextField, tr("Key columns (optional)")); !ok {
				t.Fatal("difference options did not open")
			}
			clickProfessionalButton(t, tt, tr("Difference settings"))
			finishFrames(tt)
			if _, ok := tt.AccessByRole(ui.RoleTextField, tr("Key columns (optional)")); ok {
				t.Fatal("difference options did not close")
			}
			requireClean(t, tt)
		})
	}
}

func TestProfessionalTableCompareToolbarSwapsPaths(t *testing.T) {
	before := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = before })
	tt := parityTablePageTester(t, newApp(fakeOpener{}))
	for _, field := range []struct{ label, value string }{{"Source file path", "/tmp/a.csv"}, {"Target file path", "/tmp/b.csv"}} {
		if err := tt.Click(field.label); err != nil {
			t.Fatal(err)
		}
		tt.Type(field.value)
		tt.Frame()
	}
	clickProfessionalButton(t, tt, "Source file ↔ Target file")
	finishFrames(tt)
	for _, field := range []struct{ label, value string }{{"Source file path", "/tmp/b.csv"}, {"Target file path", "/tmp/a.csv"}} {
		info, ok := tt.AccessByRole(ui.RoleTextField, field.label)
		if !ok || info.Value != field.value {
			t.Fatalf("%s after swap: %+v", field.label, info)
		}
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
