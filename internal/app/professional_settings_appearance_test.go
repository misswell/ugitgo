package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func professionalReviewSettingsFixture(t *testing.T) (*app, *ui.Tester) {
	t.Helper()
	previous := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = previous; seekSetting("") })
	shell, tt, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(shell.shutdown)
	page := parityOpenSettings(t, shell, tt, shell.tabs[0].app)
	page.app.pathUserData = t.TempDir()
	return page.app, tt
}

func TestProfessionalSettingsAppearancePresetsPreserveManualTheme(t *testing.T) {
	a, tt := professionalReviewSettingsFixture(t)
	a.settings.CustomThemes = []namedCustomTheme{
		{Name: "Dusk", customThemeSetting: customThemeSetting{Base: "dark", Colors: map[string]string{"accent": "#112233"}}},
	}
	a.settings.Theme = customThemeValue("Dusk")
	a.settings.Accent = "#123456"
	a.settings.SquareCorners = "on"
	redraw()
	tt.Frame()
	clickProfessionalButton(t, tt, "Appearance")
	finishFrames(tt)
	if a.settings.Theme != customThemeValue("Dusk") || !tt.HasText("Customize") {
		t.Fatal("opening Appearance changed the palette or removed the theme editor")
	}
	for _, label := range []string{"Light - white background (default)", "Light - light gray background (eye comfort)", "Dark"} {
		if button, ok := professionalControlInfo(tt, label); !ok || button.Checked {
			t.Fatalf("custom palette must leave preset %q unselected: %+v", label, button)
		}
	}
	for _, choice := range []struct{ label, theme string }{
		{"Light - white background (default)", "GitHub Light"}, {"Light - light gray background (eye comfort)", "Grok Light"}, {"Dark", "UGit Dark"},
	} {
		clickProfessionalButton(t, tt, choice.label)
		finishFrames(tt)
		stored := loadAppSettings(a.pathUserData)
		if stored.Theme != choice.theme || stored.SquareCorners != "on" || stored.Accent != "#123456" ||
			customThemeIndex(stored.CustomThemes, customThemeValue("Dusk")) < 0 {
			t.Fatalf("preset %q changed unrelated settings or was not saved", choice.label)
		}
	}
}

func TestProfessionalSettingsFontShortcutsOpenIndependentGroups(t *testing.T) {
	a, tt := professionalReviewSettingsFixture(t)
	tt.Resize(680, 800)
	finishFrames(tt)
	clickProfessionalButton(t, tt, "Appearance")
	finishFrames(tt)
	before := a.settings
	for _, choice := range []struct {
		button, field string
		tab           int
	}{
		{"Editor font", "Buffer font size", typographyTabCode},
		{"Client font", "Interface font size", typographyTabInterface},
	} {
		clickProfessionalButton(t, tt, choice.button)
		finishFrames(tt)
		if a.settingsUI.page != settingsPageTypography || a.typographyTabSignal().Peek() != choice.tab || !tt.HasText(choice.field) {
			t.Fatalf("%s did not open its typography group", choice.button)
		}
		if err := tt.Click("Diff"); err != nil {
			t.Fatal(err)
		}
		finishFrames(tt)
		if !tt.HasText("Diff font size") {
			t.Fatal("advanced diff typography is missing")
		}
		// The category and its first subpage are both named Appearance.
		a.selectSettingsTabPage(settingsPageAppearance)
		redraw()
		tt.Frame()
		finishFrames(tt)
	}
	if a.settings.Font != before.Font || a.settings.BufferFont != before.BufferFont || a.settings.DiffFont != before.DiffFont {
		t.Fatal("opening a typography group changed a font")
	}
}

func TestProfessionalSettingsAppearanceShortcutTranslations(t *testing.T) {
	for _, code := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for _, key := range []string{"Theme presets", "Light - white background (default)", "Light - light gray background (eye comfort)", "Dark", "Client font", "Editor font"} {
			if i18n.Translations[code][key] == "" {
				t.Errorf("missing %s translation for %q", code, key)
			}
		}
	}
}

func TestProfessionalSettingsPresetBackgroundsAndFontScope(t *testing.T) {
	for _, item := range []struct{ name, hex string }{{"GitHub Light", "#ffffff"}, {"Grok Light", "#eeeeee"}} {
		if themeChoices[item.name].build().Background != style.Hex(item.hex) {
			t.Fatalf("unexpected background for %s", item.name)
		}
	}
	a, tt := professionalReviewSettingsFixture(t)
	a.settings.Font = "System"
	a.settings.BufferFont = "System"
	a.settings.DiffFont = "Independent"
	before := a.settings.Theme
	clickProfessionalButton(t, tt, "Appearance")
	finishFrames(tt)
	clickProfessionalButton(t, tt, "Inter")
	finishFrames(tt)
	if a.settings.Font != "Inter" || a.settings.BufferFont != "System" || a.settings.DiffFont != "Independent" {
		t.Fatal("client shortcut changed another font")
	}
	clickProfessionalButton(t, tt, "JetBrains Mono")
	finishFrames(tt)
	saved := loadAppSettings(a.pathUserData)
	if saved.Font != "Inter" || saved.BufferFont != "JetBrains Mono" || saved.DiffFont != "Independent" || saved.Theme != before {
		t.Fatal("font presets must persist without changing theme or diff font")
	}
}
