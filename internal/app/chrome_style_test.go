package app

import "testing"

// A swatch of another theme must not reset the surface style in use.
func TestPreviewThemeKeepsTheSurfaceStyle(t *testing.T) {
	s := defaultSettings()
	s.Theme = "Cyberpunk Dark"
	s.ButtonBorders = "on"
	themeForSettingsCached(s, true)
	want := currentChrome()
	if !want.borders {
		t.Fatalf("the chosen surface style has borders on: %+v", want)
	}
	previewTheme(appSettings{Theme: "Nord"}, true)
	if got := currentChrome(); got != want {
		t.Fatalf("a preview changed the surface style: %+v -> %+v", want, got)
	}
}

func TestFreshProfessionalStyleAndSavedRoundedOverride(t *testing.T) {
	old := currentChrome()
	t.Cleanup(func() { setChrome(old) })
	dir := t.TempDir()
	fresh := loadAppSettings(dir)
	theme := themeForSettings(fresh, true)
	style := resolveChrome(fresh)
	if fresh.Theme != "UGit Dark" || theme.Radius != 0 || !style.square || !style.bevel || !style.borders || !style.shadows {
		t.Fatalf("fresh profile lost square outlined controls: radius %v, chrome %+v", theme.Radius, style)
	}
	fresh.SquareCorners = "off"
	fresh.ButtonBorders = "off"
	fresh.Shadows = "off"
	fresh.Radius = 6
	if err := saveAppSettings(dir, fresh); err != nil {
		t.Fatal(err)
	}
	saved := loadAppSettings(dir)
	style = resolveChrome(saved)
	if style.square || style.borders || style.shadows || themeForSettings(saved, true).Radius != 6 {
		t.Fatalf("saved rounded preference changed: %+v", style)
	}
}
