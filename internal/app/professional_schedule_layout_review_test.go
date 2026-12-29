package app

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalScheduleReferenceListAndForm(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			before := currentLanguage
			currentLanguage = lang
			t.Cleanup(func() { currentLanguage = before })
			a := newApp(fakeOpener{})
			a.pathUserData = t.TempDir()
			tt := ui.NewTester(func() { newUI(); a.professionalSchedulePage() }, 1024, 615)
			t.Cleanup(tt.Close)
			tt.Frame()
			finishFrames(tt)
			create := professionalButtonBounds(t, tt, tr("New scheduled task"))
			header, ok := tt.Find(tr("Name"))
			empty, emptyOK := tt.Find(tr("No scheduled tasks yet."))
			if !ok || !emptyOK || absF(create.X-20) > 1 || absF(create.Y-20) > 1 || create.H != 28 ||
				absF(header.X-28) > 1 || absF(header.Y+header.H/2-137) > 1 ||
				absF(empty.X+empty.W/2-512) > 1 || absF(empty.Y+empty.H/2-203) > 1 {
				t.Fatalf("reference list: create=%+v header=%+v empty=%+v", create, header, empty)
			}
			if !tt.HasText(tr("App runtime scheduling only")) || !tt.HasText(tr("Starting a task gives it permission to write to the selected local repository for this app session.")) {
				t.Fatal("runtime and repository permission information must remain visible")
			}
			clickProfessionalButton(t, tt, tr("New scheduled task"))
			finishFrames(tt)
			close := professionalButtonBounds(t, tt, tr("Close"))
			if absF(close.Y+close.H/2-25) > 1 || absF(close.Center().X-998) > 1 {
				t.Fatalf("form close control is not in the 50 DIP header: %+v", close)
			}
			name, ok := tt.AccessByRole(ui.RoleTextField, tr("Task name"))
			if !ok || name.Offscreen || absF(name.UnclippedBounds.X-40) > 1 {
				t.Fatalf("form name field is not inset 40 DIP: %+v", name)
			}
			clickProfessionalButton(t, tt, tr("Close"))
			finishFrames(tt)
			if _, ok := tt.AccessByRole(ui.RoleTextField, tr("Task name")); ok {
				t.Fatal("closing the form did not return to the list")
			}
		})
	}
}

func TestProfessionalScheduleActionsVisibleWithoutHorizontalScroll(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			before := currentLanguage
			currentLanguage = lang
			t.Cleanup(func() { currentLanguage = before })
			task := professionalScheduleTask{ID: "1", Name: "Review", Kind: professionalScheduleKindUpdate, Strategy: professionalScheduleStrategySyncOnly,
				Address: "https://example.test/" + strings.Repeat("group/", 30), Repository: "/" + strings.Repeat("long-folder/", 40), Triggers: []string{"08:00", "15:30"},
				LastSync: time.Date(2026, 12, 27, 15, 30, 0, 0, time.Local)}
			manager := &professionalScheduleManager{tasks: []professionalScheduleTask{task}}
			tt := ui.NewTester(func() {
				newUI()
				if lang == "en" {
					ui.Current().SetTheme(ui.LightTheme())
				} else {
					ui.Current().SetTheme(ui.DarkTheme())
				}
				state := newProfessionalSchedulePageState(newApp(fakeOpener{}), ui.Current(), manager)
				state.scrollContent(state.taskListView)
			}, 1040, 700)
			t.Cleanup(tt.Close)
			for _, w := range []float32{1040, 820, 960, 1280, 1440} {
				tt.Resize(w, 700)
				finishFrames(tt)
				name, ok := tt.Find(tr("Name"))
				if !ok || absF(name.X-28) > 1.5 || absF(name.H-20) > 1 {
					t.Fatalf("width %.0f: Name inset/line height %+v", w, name)
				}
				for _, pair := range [][2]string{{"Name", task.Name}, {"Address", task.Address}, {"Local path", task.Repository}, {"Last sync", "2026-12-27 15:30"}} {
					header, found := tt.Find(tr(pair[0]))
					value, exists := tt.Find(pair[1])
					if !found || !exists || absF(header.X-value.X) > 1 || absF(header.Y-name.Y) > 1 {
						t.Fatalf("width %.0f: %s header=%+v value=%+v", w, pair[0], header, value)
					}
				}
				heading, ok := tt.Find(tr("Actions"))
				start := professionalButtonBounds(t, tt, trf("Start scheduled task %s", task.Name))
				remove := professionalButtonBounds(t, tt, trf("Delete scheduled task %s", task.Name))
				if !ok || absF(start.X-heading.X) > 1 || absF(start.Y-remove.Y) > 1 || remove.X+remove.W > w-20 {
					t.Fatalf("width %.0f: actions require scrolling: header=%+v start=%+v delete=%+v", w, heading, start, remove)
				}
			}
			requireClean(t, tt)
		})
	}
}

func TestProfessionalScheduleFormPinnedFooter(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			before := currentLanguage
			currentLanguage = lang
			t.Cleanup(func() { currentLanguage = before })
			a := newApp(fakeOpener{})
			a.pathUserData = t.TempDir()
			tt := ui.NewTester(func() { newUI(); a.professionalSchedulePage() }, 1040, 655)
			t.Cleanup(tt.Close)
			tt.Frame()
			finishFrames(tt)
			clickProfessionalButton(t, tt, tr("New scheduled task"))
			finishFrames(tt)
			for _, viewport := range [][2]float32{{1040, 655}, {820, 480}, {960, 700}, {1440, 900}} {
				w, h := viewport[0], viewport[1]
				tt.Resize(w, h)
				finishFrames(tt)
				for _, dy := range []float32{-2000, 2000} {
					tt.Scroll(ui.Point{X: 200, Y: 200}, 0, dy)
					tt.Frame()
					finishFrames(tt)
					save := professionalButtonBounds(t, tt, tr("Save"))
					cancel := professionalButtonBounds(t, tt, tr("Cancel"))
					if absF(save.X-40) > 1 || absF(h-save.Y-save.H-8) > 1 || absF(save.H-33) > 1 || absF(cancel.Y-save.Y) > 1 || absF(cancel.X-save.X-save.W-10) > 1 {
						t.Fatalf("%.0fx%.0f after scrolling %.0f: save=%+v cancel=%+v", w, h, dy, save, cancel)
					}
					if dy < 0 {
						repo, ok := tt.AccessByRole(ui.RoleTextField, tr("Repository path"))
						choose := professionalButtonBounds(t, tt, tr("Choose local Git repository folder"))
						if !ok || repo.Offscreen || absF(choose.X-repo.Bounds.X-repo.Bounds.W-4) > 1.5 || absF(choose.Y+choose.H/2-repo.Bounds.Y-repo.Bounds.H/2) > 1.5 {
							t.Fatalf("repository field and chooser misaligned: %+v %+v", repo, choose)
						}
					}
				}
			}
			clickProfessionalButton(t, tt, tr("Cancel"))
			finishFrames(tt)
			if !tt.HasText(tr("Task list")) || len(professionalScheduleManagerFor(a).tasksSnapshot()) != 0 {
				t.Fatal("cancel did not return to unchanged list")
			}
		})
	}
}
