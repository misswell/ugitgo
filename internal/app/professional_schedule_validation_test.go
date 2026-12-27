package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalScheduleValidationFollowsDraft(t *testing.T) {
	a := newApp(fakeOpener{})
	a.pathUserData = t.TempDir()
	tt := ui.NewTester(func() { newUI(); a.professionalSchedulePage() }, 1440, 480)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	clickProfessionalButton(t, tt, tr("New scheduled task"))
	finishFrames(tt)
	if err := tt.Click(tr("Task name")); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	finishFrames(tt)
	message := tr("Enter a task name.")
	if box, ok := tt.Find(message); !ok || box.Y < 56 || box.Y+box.H > 480 {
		t.Fatalf("validation message outside the form viewport: %+v", box)
	}
	tt.Scroll(ui.Point{X: 200, Y: 200}, 0, -1500)
	finishFrames(tt)
	if err := tt.Click(tr("Task name")); err != nil {
		t.Fatal(err)
	}
	tt.Type("Morning")
	tt.Frame()
	finishFrames(tt)
	if tt.HasText(message) || len(professionalScheduleManagerFor(a).tasksSnapshot()) != 0 {
		t.Fatal("editing must dismiss the stale validation error without creating a task")
	}
}

func TestProfessionalScheduleFolderPickerExpiresOnEditAndCancel(t *testing.T) {
	a := newApp(fakeOpener{})
	var state *professionalSchedulePageState
	manager := &professionalScheduleManager{}
	tt := ui.NewTester(func() {
		newUI()
		state = newProfessionalSchedulePageState(a, ui.Current(), manager)
		state.formView()
	}, 1280, 1100)
	t.Cleanup(tt.Close)
	tt.Frame()
	token := state.pickSeq.Add(1)
	if err := tt.Click(tr("Repository path")); err != nil {
		t.Fatal(err)
	}
	tt.Type("/example/repo")
	tt.Frame()
	if state.pickSeq.Load() == token || state.repository.Peek() != "/example/repo" {
		t.Fatal("a late folder choice could still overwrite the edited path")
	}
	token = state.pickSeq.Add(1)
	clickProfessionalButton(t, tt, tr("Cancel"))
	if state.pickSeq.Load() == token || state.repository.Peek() != "" || len(manager.tasks) != 0 {
		t.Fatal("cancel must discard the pending picker and leave tasks unchanged")
	}
}
