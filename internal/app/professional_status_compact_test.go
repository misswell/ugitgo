package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalCompactStatusKeepsActionsAndPreferences(t *testing.T) {
	h := menuTestApp(t)
	previous := resourceUsage.Get()
	defer resourceUsage.Set(previous)
	resourceUsage.Set(&resourceSnapshot{CPUPercent: 12.4, HaveCPU: true, RSSBytes: 480_000_000, TotalBytes: 16 << 30})
	h.tester.Resize(1024, 660)
	h.refresh()

	for _, label := range []string{"More status actions", "Command log", "Copy repository path"} {
		if !testControlFullyVisible(h.tester, tr(label)) {
			t.Fatalf("compact status control %q is clipped", label)
		}
	}
	if h.tester.HasText("CPU 12% · RAM 480.0 MB") {
		t.Fatal("compact status still reserves the resource readout")
	}
	clickProfessionalButton(t, h.tester, "More status actions")
	h.requireMenuLabels(t, "CPU and memory usage: CPU 12% · RAM 480.0 MB", "Activity & recovery", "Git hosting settings", "Keyboard shortcuts", "Documentation", "Theme", "Storage & cache")
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()

	// The user's hidden choices govern the overflow as well as the strip.
	h.app.settings.HiddenStatusActions = []string{"resource-usage", "docs", "command-log"}
	h.refresh()
	if _, ok := h.tester.AccessByRole(ui.RoleButton, tr("Command log")); ok {
		t.Fatal("hidden command log returned on the strip")
	}
	clickProfessionalButton(t, h.tester, "More status actions")
	h.requireMenuLabels(t, "Activity & recovery", "Keyboard shortcuts", "Storage & cache")
	if h.tester.HasText("Documentation") || h.tester.HasText("CPU and memory usage: CPU 12% · RAM 480.0 MB") {
		t.Fatal("hidden actions were included in the compact menu")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.tester.Resize(1280, 800)
	h.refresh()
	if h.app.statusActionVisible("resource-usage") || h.app.statusActionVisible("docs") || h.app.statusActionVisible("command-log") {
		t.Fatal("resizing changed saved visibility choices")
	}
	if _, ok := h.tester.AccessByRole(ui.RoleButton, tr("More status actions")); ok {
		t.Fatal("overflow remained at wide width")
	}
}

func TestProfessionalCompactStatusResourceMenuOpensDetails(t *testing.T) {
	h := menuTestApp(t)
	previous := resourceUsage.Get()
	defer resourceUsage.Set(previous)
	resourceUsage.Set(&resourceSnapshot{CPUPercent: 12.4, HaveCPU: true, RSSBytes: 480_000_000})
	h.app.memoryDetails.data = &memoryDetails{At: time.Now()}
	h.tester.Resize(1024, 660)
	h.refresh()
	clickProfessionalButton(t, h.tester, "More status actions")
	label := "CPU and memory usage: CPU 12% · RAM 480.0 MB"
	h.requireMenuLabels(t, label)
	if err := chooseMenuPath(h.tester, label); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if !h.app.memoryDetails.open || !h.tester.HasText(tr("Memory details")) {
		t.Fatal("resource details did not open from the compact menu")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if h.app.memoryDetails.open {
		t.Fatal("resource details did not close with Escape")
	}
}

func TestProfessionalCompactStatusStorageActionOpensSettings(t *testing.T) {
	before := currentLanguage
	t.Cleanup(func() { currentLanguage = before })
	for _, language := range []string{"en", "zh-Hans"} {
		for _, width := range []float32{720, 1024} {
			t.Run(fmt.Sprintf("%s-%g", language, width), func(t *testing.T) {
				currentLanguage = language
				h := menuTestApp(t)
				h.app.settings.Language = language
				h.tester.Resize(width, 660)
				h.refresh()
				if !testControlFullyVisible(h.tester, tr("More status actions")) {
					t.Fatal("compact status menu button is not visible")
				}
				clickProfessionalButton(t, h.tester, tr("More status actions"))
				h.refresh()
				if err := chooseMenuPath(h.tester, tr("Storage & cache")); err != nil {
					t.Fatalf("storage action is not reachable from the menu: %v", err)
				}
				h.refresh()
				if !h.app.settingsUI.open || h.app.settingsUI.page != settingsPageCache {
					t.Fatalf("storage action opened settings=%v page=%d", h.app.settingsUI.open, h.app.settingsUI.page)
				}
			})
		}
	}
}
