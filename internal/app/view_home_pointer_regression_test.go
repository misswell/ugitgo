package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

// A real double click has a first press on this same row. The test helper
// doubleClickAt sends only the second press, and MyGo resets its click count
// when the preceding press belonged to another element.
func clickHomeRepositoryTwice(t *testing.T, a *app, tt *ui.Tester, path string) {
	t.Helper()
	row, ok := tt.Find("Open " + path)
	if !ok {
		t.Fatal("repository row missing")
	}
	point := row.Center()
	tt.PressButton(point, 0, 1)
	tt.ReleaseButton(point, 0)
	if a.state != stateEmpty {
		t.Fatalf("first click unexpectedly opened repository: state=%v", a.state)
	}
	tt.PressButton(point, 0, 2)
	tt.ReleaseButton(point, 0)
	if a.state != stateLoading && a.state != stateReady {
		t.Fatalf("primary double click did not start opening %q: state=%v error=%q", path, a.state, a.errMessage)
	}
}

func TestHomeDoubleClickRequiresPrimaryButton(t *testing.T) {
	newUI()
	opened := 0
	preview := onDoubleClick(func() { opened++ })
	for _, event := range []ui.PointerEvent{
		{Kind: ui.PointerPress, Button: 1, Clicks: 2},
		{Kind: ui.PointerPress, Button: 2, Clicks: 2},
		{Kind: ui.PointerRelease, Button: 0, Clicks: 2},
		{Kind: ui.PointerPress, Button: 0, Clicks: 1},
		{Kind: ui.PointerPress, Button: 0, Clicks: 3},
	} {
		preview(event)
	}
	if opened != 0 {
		t.Fatalf("non-primary or non-double events opened %d previews", opened)
	}
	preview(ui.PointerEvent{Kind: ui.PointerPress, Button: 0, Clicks: 2})
	if opened != 1 {
		t.Fatalf("primary double click opened %d previews, want 1", opened)
	}
}

func TestHomeRepositoryIgnoresNonPrimaryDoubleClick(t *testing.T) {
	before := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = before })
	for _, classic := range []bool{true, false} {
		name := "professional"
		if classic {
			name = "classic"
		}
		t.Run(name, func(t *testing.T) {
			path := t.TempDir()
			opener := &recordedOpener{snapshot: repository.Snapshot{Root: path, Branch: "main"}}
			a := newApp(opener)
			a.settings.ClassicLayout = classic
			a.state = stateEmpty
			a.recentRepositories = []recentRepository{{Path: path, LastOpened: timeNow()}}
			updates := newUpdates()
			a.update = updates.update
			tt := ui.NewTester(a.view, 1280, 1200)
			t.Cleanup(tt.Close)
			tt.Frame()
			finishFrames(tt)
			row, ok := tt.Find("Open " + path)
			if !ok {
				t.Fatal("repository row missing")
			}
			point := ui.Point{X: row.X + 30, Y: row.Y + row.H/2}
			for _, button := range []int{1, 2} {
				tt.PressButton(point, button, 2)
				tt.ReleaseButton(point, button)
				tt.Key(0, ui.KeyEscape)
				if a.state != stateEmpty {
					t.Fatalf("button %d started opening repository: state=%v", button, a.state)
				}
			}
			clickHomeRepositoryTwice(t, a, tt, path)
			waitForProfessionalPickerOpen(t, a, tt, updates)
			if len(opener.opened) != 1 || opener.opened[0] != path {
				t.Fatalf("primary double click opened %v, want %q", opener.opened, path)
			}
		})
	}
}

func TestHomeLayoutSwitchClearsHiddenMultipleSelection(t *testing.T) {
	before := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = before })
	path := t.TempDir()
	opener := &recordedOpener{snapshot: repository.Snapshot{Root: path, Branch: "main"}}
	a := newApp(opener)
	a.settings.ClassicLayout = true
	a.state = stateEmpty
	a.recentRepositories = []recentRepository{{Path: path, LastOpened: timeNow()}}
	updates := newUpdates()
	a.update = updates.update
	tt := ui.NewTester(a.view, 1280, 1200)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	if err := tt.Click("Select multiple folders"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Open " + path); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if !a.recentMulti || !a.recentPicked[recentKey(path, false)] {
		t.Fatal("classic home did not retain the selected repository")
	}
	if err := tt.Click("Professional home"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	if a.settings.ClassicLayout || a.recentMulti || len(a.recentPicked) != 0 {
		t.Fatalf("professional home inherited hidden selection: classic=%v multi=%v picked=%v", a.settings.ClassicLayout, a.recentMulti, a.recentPicked)
	}
	clickHomeRepositoryTwice(t, a, tt, path)
	waitForProfessionalPickerOpen(t, a, tt, updates)
	if len(opener.opened) != 1 || opener.opened[0] != path {
		t.Fatalf("professional home opened %v, want %q", opener.opened, path)
	}
}

func TestProfessionalHomeEntryClearsStaleMultipleSelection(t *testing.T) {
	path := t.TempDir()
	a := newApp(fakeOpener{})
	a.settings.ClassicLayout = false
	a.state = stateEmpty
	a.recentRepositories = []recentRepository{{Path: path, LastOpened: timeNow()}}
	a.recentMulti = true
	a.recentPicked = map[recentHistoryKey]bool{recentKey(path, false): true}
	tt := ui.NewTester(a.view, 1280, 800)
	t.Cleanup(tt.Close)
	tt.Frame()
	if a.recentMulti || len(a.recentPicked) != 0 {
		t.Fatalf("professional home retained stale selection: multi=%v picked=%v", a.recentMulti, a.recentPicked)
	}
}
