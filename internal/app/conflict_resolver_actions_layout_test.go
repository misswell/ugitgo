package app

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestConflictResolverLineActionsFitAndResolve(t *testing.T) {
	const content = "<<<<<<< HEAD\ncurrent\n||||||| base\nbase\n=======\nincoming\n>>>>>>> feature\n"
	beforeLanguage := currentLanguage
	t.Cleanup(func() { currentLanguage = beforeLanguage })
	for _, size := range []struct {
		width int
		split float32
		menu  bool
		text  bool
	}{{240, 0, true, false}, {500, 0, false, false}, {900, 80, false, false}, {1400, 0, false, true}} {
		for _, language := range []string{"en", "zh-Hans"} {
			for _, pick := range []struct{ label, result string }{
				{"Keep HEAD", "current\n"}, {"Keep Base", "base\n"},
				{"Take Incoming", "incoming\n"}, {"Both", "current\nincoming\n"},
			} {
				t.Run(fmt.Sprintf("%d-%g/%s/%s", size.width, size.split, language, pick.label), func(t *testing.T) {
					currentLanguage = language
					a := newApp(fakeOpener{})
					a.settings.ConflictResolverOff = false
					a.conflictState = newConflictState("conflict.txt", content, 0)
					buffer := editor.NewBuffer(content)
					a.conflictView = &editor.State{Buffer: buffer}
					regions := conflictResolverRegions(buffer, a.conflictState.markerSize)
					diff := &editor.DiffState{Old: editor.NewBuffer("current\n"), New: buffer, Layout: editor.DiffSplit, SplitPercent: size.split, ExpandUnchanged: true}
					a.conflictResolver = diff
					diff.LineActions = []editor.DiffLineAction{{Side: editor.DiffNew, Line: regions[0].start, Key: 0}}
					diff.RenderLineActions = func(bar ui.Element, _ editor.DiffLineAction) {
						a.conflictResolverActions(bar, 0, regions)
					}
					tt := ui.NewTester(func() { editor.DiffView(diff).Style(s.Width(s.Fill), s.Height(s.Fill)) }, float32(size.width), 320)
					t.Cleanup(tt.Close)
					for range 5 {
						tt.Frame()
					}
					labels := []string{"Keep HEAD", "Keep Base", "Take Incoming", "Both"}
					if size.menu {
						trigger := trf("Conflict %d of %d", 1, 1)
						button, ok := professionalControlInfo(tt, trigger)
						if !ok || button.Offscreen || button.Bounds.W <= 0 || button.Bounds.X < float32(size.width)/2 || button.Bounds.X+button.Bounds.W > float32(size.width) {
							t.Fatalf("line action is clipped at width %d: %+v", size.width, button)
						}
						if err := tt.Click(trigger); err != nil {
							t.Fatal(err)
						}
						for range 3 {
							tt.Frame()
						}
						if tt.SystemMenu() == nil {
							for _, label := range labels {
								item, found := tt.AccessByRole(ui.RoleMenuItem, tr(label))
								if !found || item.Offscreen || item.Bounds.W <= 0 || item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > float32(size.width)+1 {
									t.Fatalf("menu item %q is clipped: %+v", label, item)
								}
							}
						}
						if err := chooseMenuPath(tt, tr(pick.label)); err != nil {
							t.Fatal(err)
						}
					} else {
						for _, label := range labels {
							button, ok := tt.AccessByRole(ui.RoleButton, tr(label))
							if !ok || button.Offscreen || button.Bounds.W <= 0 || button.Bounds.X < float32(size.width)/2 || button.Bounds.X+button.Bounds.W > float32(size.width) {
								t.Fatalf("direct action %q is clipped at width %d: %+v", label, size.width, button)
							}
							if size.text && !tt.HasText(tr(label)) {
								t.Fatalf("wide layout lost the text for %q", label)
							}
						}
						if err := tt.Click(tr(pick.label)); err != nil {
							t.Fatal(err)
						}
					}
					tt.Frame()
					if got := buffer.String(); got != pick.result {
						t.Fatalf("%s produced %q, want %q", pick.label, got, pick.result)
					}
				})
			}
		}
	}
}

func TestConflictActionsFollowMarkerEdits(t *testing.T) {
	const simple = "<<<<<<< HEAD\ncurrent\n=======\nincoming\n>>>>>>> feature\n"
	const withBase = "<<<<<<< HEAD\ncurrent\n||||||| base\nbase\n=======\nincoming\n>>>>>>> feature\n"
	a := newApp(fakeOpener{})
	a.settings.ConflictResolverOff = false
	a.conflictState = newConflictState("conflict.txt", simple, 0)
	buffer := editor.NewBuffer(simple)
	a.conflictView = &editor.State{Buffer: buffer}
	tt := ui.NewTester(func() {
		newUI()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(a.conflictResolverPane)
	}, 1400, 600)
	t.Cleanup(tt.Close)
	for _, step := range []struct {
		text  string
		base  bool
		count int
	}{{simple, false, 1}, {withBase + simple, true, 2}, {simple, false, 1}} {
		buffer.Set(step.text)
		for range 6 {
			tt.Frame()
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, tr("Keep HEAD")); !ok {
			t.Fatal("missing conflict controls")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, tr("Keep Base")); ok != step.base {
			t.Errorf("Keep Base available=%v, want %v", ok, step.base)
		}
		if _, ok := tt.AccessNamed(trf("Conflict %d of %d", 1, step.count)); !ok {
			t.Errorf("first conflict counter did not update to 1/%d", step.count)
		}
	}
}
