package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// TestSelectionAndPaletteScreenshots is opt-in like the other screenshot
// harnesses:
//
//	MYGO_SHOTS=/path/to/shots go test ./internal/app -run TestSelectionAndPaletteScreenshots
func TestSelectionAndPaletteScreenshots(t *testing.T) {
	dir := os.Getenv("MYGO_SHOTS")
	if dir == "" {
		t.Skip("set MYGO_SHOTS to a directory to write screenshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []struct {
		name string
		dark bool
	}{{"dark", true}, {"light", false}} {
		mode := mode
		t.Run("select-changes-"+mode.name, func(t *testing.T) {
			h, _ := twoHunkChangesApp(t, unstagedTrackedFile())
			h.tester.Resize(1280, 800)
			h.tester.SetDark(mode.dark)
			h.app.hunkMode = false
			h.app.stopLineSelection()
			saveScreenshot(t, dir, "select-idle-"+mode.name, h.tester)
			h.app.hunkMode = true
			saveScreenshot(t, dir, "select-hunk-"+mode.name, h.tester)
			h.app.startLineSelection()
			clickDiffLine(t, h, editor.DiffLineRange{Side: editor.DiffNew, Start: 1, End: 1})
			clickDiffLine(t, h, editor.DiffLineRange{Side: editor.DiffNew, Start: 5, End: 5})
			saveScreenshot(t, dir, "select-lines-"+mode.name, h.tester)
		})
	}
	makeShell := func(dark bool, w, hgt int) (*shell, *ui.Tester) {
		s, tt, _, _ := newShellShot(t, dark, defaultTheme)
		s.activeApp().workspaceTab = sectionOverview
		tt.Resize(float32(w), float32(hgt))
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		redraw()
		tt.Frame()
		return s, tt
	}
	t.Run("palette-modes", func(t *testing.T) {
		s, tt := makeShell(true, 1280, 800)
		a := s.activeApp()
		a.commandLog = repository.NewCommandLog()
		s.openCommandPalette()
		saveDialogScreenshot(t, dir, "palette-empty-dark", tt, "Command Palette")
		s.palette.query = "undo"
		saveDialogScreenshot(t, dir, "palette-search-dark", tt, "Command Palette")
		s.palette.query = "@"
		saveDialogScreenshot(t, dir, "palette-branches-dark", tt, "Command Palette")
		s.palette.query = "!echo hello; sleep 1; echo done"
		a.snapshot.Root = t.TempDir()
		s.invokeCommand("commands/run-line")
		redraw()
		tt.Frame()
		time.Sleep(300 * time.Millisecond)
		saveDialogScreenshot(t, dir, "palette-shell-running-dark", tt, "Command Palette")
		a.cancelCustomCommand()
		time.Sleep(300 * time.Millisecond)
		saveDialogScreenshot(t, dir, "palette-shell-done-dark", tt, "Command Palette")
	})
}

// Direct fixture changes bypass the event handler that normally invalidates
// the UI. Never accept a screenshot of the page beneath a missing overlay.
func saveDialogScreenshot(t *testing.T, dir, name string, tt *ui.Tester, label string) {
	t.Helper()
	redraw()
	tt.Frame()
	finishFrames(tt)
	dialog, ok := tt.AccessByRole(ui.RoleDialog, tr(label))
	if !ok || dialog.Offscreen || dialog.Bounds.W <= 0 || dialog.Bounds.H <= 0 {
		t.Fatalf("%s: missing visible %q dialog", name, label)
	}
	saveScreenshot(t, dir, name, tt)
}
