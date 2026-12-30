package app

import (
	"context"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

type ignoreMenuSession struct{ fakeSession }

func (*ignoreMenuSession) PreviewIgnoreUntrack(context.Context, string, bool) (repository.IgnoreUntrackPlan, error) {
	return repository.IgnoreUntrackPlan{}, nil
}
func (*ignoreMenuSession) ApplyIgnoreUntrack(context.Context, repository.IgnoreUntrackPlan) error {
	return nil
}

func TestProfessionalIgnoreMenuDisabledStates(t *testing.T) {
	for _, tc := range []struct {
		name      string
		file      repository.File
		supported bool
		disabled  bool
	}{
		{"tracked", repository.File{Path: "notes.txt", Tracked: true}, true, false},
		{"staged", repository.File{Path: "notes.txt", Tracked: true, Staged: true}, true, true},
		{"conflict", repository.File{Path: "notes.txt", Tracked: true, HasMergeConflicts: true}, true, true},
		{"unsupported", repository.File{Path: "notes.txt", Tracked: true}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newApp(nil)
			if tc.supported {
				a.session = &ignoreMenuSession{}
			} else {
				a.session = fakeSession{}
			}
			tt := ui.NewTester(func() {
				target := ui.Row().Label("File menu")
				target.PopoverMenu(safeEvent(func(m *ui.Menu) { a.professionalIgnoreMenu(m, tc.file) }))
				target.Children(func() { ui.Text("File menu") })
			}, 500, 400)
			t.Cleanup(tt.Close)
			tt.Frame()
			if err := tt.RightClick("File menu"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			for _, label := range []string{"Ignore file and stop tracking", "Ignore .txt and stop tracking"} {
				item, ok := tt.AccessByRole(ui.RoleMenuItem, tr(label))
				if !ok || item.Disabled != tc.disabled {
					t.Fatalf("%s: found=%v disabled=%v", label, ok, item.Disabled)
				}
			}
		})
	}
}
