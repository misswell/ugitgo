package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// These shortcuts choose existing palettes. An unrelated palette, including a
// custom one, leaves all three unchecked until the user explicitly picks one.
func (a *app) professionalAppearanceShortcuts() {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.MinWidth(0), s.Width(s.Fill), s.Gap(4), s.Wrap(true)).Children(func() {
			revealSetting(ui.Text(tr("Theme presets")).Style(s.FontWeight(s.Bold)), "Theme presets")
			for _, preset := range []struct{ label, theme string }{
				{"Light - white background (default)", "GitHub Light"},
				{"Light - light gray background (eye comfort)", "Grok Light"},
				{"Dark", "UGit Dark"},
			} {
				selected := live(func() bool { return a.settings.Theme == preset.theme })
				button := settingsOptionButton(tr(preset.label), selected)
				button.Checked(selected).Label(tr(preset.label)).Style(s.Height(28), s.Padding(0, 8), s.Radius(0), s.NoShrink(true))
				button.Tooltip(preset.theme)
				button.OnClick(handler(func() {
					if a.settings.Theme != preset.theme {
						a.settings.Theme = preset.theme
						a.saveSettings()
					}
				}))
			}
		})
		ui.Row().Style(s.Align(s.Center), s.MinWidth(0), s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
			for _, font := range []struct {
				label, target, family string
				value                 *string
				tab                   int
			}{
				{"Client font", "Interface font", professionalInterfaceFont, &a.settings.Font, typographyTabInterface},
				{"Editor font", "Buffer font", professionalEditorFont, &a.settings.BufferFont, typographyTabCode},
			} {
				ui.Row().Style(s.Gap(8), s.Align(s.Center), s.FontSize(12)).Children(func() {
					navButton(tr(font.label)).Style(s.Height(25), s.Padding(0, 8), s.Radius(0), s.NoShrink(true)).OnClick(handler(func() {
						a.selectSettingsTabPage(settingsPageTypography)
						a.typographyTabSignal().Set(font.tab)
						seekSetting(font.target)
					}))
					selected := live(func() bool { return *font.value == font.family })
					settingsOptionButton(font.family, selected).Checked(selected).Label(font.family).Style(s.Height(25), s.Padding(0, 8), s.Radius(0), s.NoShrink(true)).OnClick(handler(func() {
						if *font.value != font.family {
							*font.value = font.family
							a.saveSettings()
						}
					}))
				})
			}
		})
	})
}
