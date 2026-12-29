package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestUpdateSettingsShowsStatus(t *testing.T) {
	version := mygo.App.Version()
	t.Cleanup(func() { mygo.App.SetVersion(version) })
	mygo.App.SetVersion("1.38.0")
	h := menuTestApp(t)
	checked, automatic := 0, true
	h.app.checkForUpdates = func() { checked++ }
	h.app.updateInfo = func() appUpdateInfo {
		return appUpdateInfo{Enabled: true, LastCheck: time.Unix(timeNow(), 0), Automatic: automatic, SetAutomatic: func(on bool) { automatic = on }}
	}
	h.tester.Key(ui.Ctrl, ui.KeyComma)
	h.refresh()
	if err := h.tester.Click("Updates settings"); err != nil {
		t.Fatalf("open Updates settings: %v", err)
	}
	h.refresh()

	if !h.tester.HasText("1.38.0") {
		t.Fatal("installed version is missing")
	}
	if err := h.tester.Click("Check for updates"); err != nil || checked != 1 {
		t.Fatalf("check inside app: %v (calls %d)", err, checked)
	}
	for _, want := range []bool{false, true} {
		if err := h.tester.Click("Install updates automatically"); err != nil || automatic != want {
			t.Fatalf("toggle: %v (automatic=%t want %t)", err, automatic, want)
		}
		h.refresh()
	}
	if urls := h.tester.OpenedURLs(); len(urls) != 0 {
		t.Fatalf("unexpected browser navigation: %v", urls)
	}
	if !h.tester.HasText("Up to date · checked just now") {
		t.Fatalf("the settings do not show the successful check: %v", h.texts())
	}
}

func TestUpdateSettingsAdvertisesAvailableVersion(t *testing.T) {
	h := menuTestApp(t)
	installed := false
	h.app.updateInfo = func() appUpdateInfo {
		return appUpdateInfo{Enabled: true, Installed: installed, AvailableVersion: "1.1.0"}
	}
	h.tester.Key(ui.Ctrl, ui.KeyComma)
	h.refresh()
	if err := h.tester.Click("Updates settings"); err != nil {
		t.Fatalf("open Updates settings: %v", err)
	}
	h.refresh()

	if !h.tester.HasText("Version 1.1.0 is available") {
		t.Fatalf("the settings do not advertise the update: %v", h.texts())
	}
	installed = true
	h.refresh()
	if !h.tester.HasText("Version 1.1.0 is installed. Restart to use it.") {
		t.Fatalf("expected pending restart: %v", h.texts())
	}
}
