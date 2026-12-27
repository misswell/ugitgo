package app

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalScheduleColumnsAndRowAlignment(t *testing.T) {
	previous := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = previous })
	task := professionalScheduleTask{ID: "test", Name: "Review task", Address: "example.test", Repository: "/sample/repo", Triggers: []string{"09:30"}, Kind: professionalScheduleKindUpdate, Strategy: professionalScheduleStrategySyncOnly}
	task.LastSync = time.Date(2026, 12, 28, 18, 30, 0, 0, time.Local)
	manager := &professionalScheduleManager{tasks: []professionalScheduleTask{task}}
	tt := ui.NewTester(func() {
		newUI()
		state := newProfessionalSchedulePageState(newApp(fakeOpener{}), ui.Current(), manager)
		state.taskListView()
	}, 1400, 600)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	for _, pair := range [][2]string{{"Name", task.Name}, {"Address", task.Address}, {"Local path", task.Repository}, {"Trigger times", "09:30"}, {"Last sync", "2026-12-28 18:30"}} {
		header, ok := tt.Find(tr(pair[0]))
		if !ok {
			t.Fatalf("missing header %q", pair[0])
		}
		value, ok := tt.Find(pair[1])
		if !ok {
			t.Fatalf("missing value %q", pair[1])
		}
		if math.Abs(float64(header.X-value.X)) > 1 {
			t.Errorf("column %q: header=%+v value=%+v", pair[0], header, value)
		}
		if pair[0] == "Last sync" && value.W < 120 {
			t.Errorf("last sync column clips the time: %+v", value)
		}
	}
	value, ok := tt.Find(task.Address)
	if !ok {
		t.Fatal("missing address")
	}
	button, ok := tt.AccessByRole(ui.RoleButton, trf("Start scheduled task %s", task.Name))
	if !ok {
		t.Fatal("missing start button")
	}
	if math.Abs(float64(value.Y+value.H/2-button.Bounds.Y-button.Bounds.H/2)) > 1.5 {
		t.Errorf("address and actions are not vertically centered: address=%+v button=%+v", value, button.Bounds)
	}
}
