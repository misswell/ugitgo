package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Professional Settings pages that do not exist as classic overlay pages.
// Their values stay above the classic page range so category checks for that
// range continue to describe only the original pages.
const (
	professionalSettingsPageAccount = 100 + iota
	professionalSettingsPageCommitTemplates
	professionalSettingsPageKeyboard
	professionalSettingsPageFileTools
)

const (
	professionalSettingsCompactWidth     float32 = 900
	professionalSettingsNarrowRailWidth  float32 = 154
	professionalSettingsNarrowRailPad    float32 = 10
	professionalSettingsNarrowGap        float32 = 12
	professionalSettingsSearchInputWidth float32 = 400
)

func professionalSettingsCategoryTitle(category int) string {
	if category == settingsTabCategoryAccount {
		label := tr("Account (settings)")
		if label == "Account (settings)" {
			return "Account"
		}
		return label
	}
	return tr(settingsTabCategoryLabels[category])
}

func (a *app) professionalSettingsRailView(narrow bool) {
	railWidth := settingsTabRailWidth
	padding := float32(20)
	optionWidth := settingsTabOptionWidth
	if narrow {
		railWidth = professionalSettingsNarrowRailWidth
		padding = professionalSettingsNarrowRailPad
		optionWidth = railWidth - padding*2
	}
	ui.ScrollView().Style(s.Width(railWidth), s.Height(s.Fill), s.MinHeight(0), s.NoShrink(true)).Children(func() {
		ui.Column().Key("settings-tab-rail").Style(s.Width(s.Fill), s.NoShrink(true),
			s.Padding(0, padding, 0, padding), s.Gap(settingsTabOptionGap), s.Align(s.Start)).Children(func() {
			for category := 0; category < settingsTabCategoryCount; category++ {
				a.professionalSettingsCategoryButton(category, optionWidth)
			}
		})
	})
}

func (a *app) professionalSettingsCategoryButton(category int, width float32) {
	label := settingsTabCategoryLabels[category]
	selected := func() bool {
		trackUI()
		return a.settingsTab != nil && a.settingsTab.category == category
	}
	button := navButtonBase().Key("settings-tab-category-" + label).
		Label(professionalSettingsCategoryTitle(category)).Tooltip(professionalSettingsCategoryTitle(category)).Checked(liveBool(selected))
	inset := float32(10)
	if width < settingsTabOptionWidth {
		inset = 8
	}
	button.Style(s.Width(width), s.Height(settingsTabOptionHeight), s.NoShrink(true),
		s.When(live(func() bool { return a.settingsTab.category == settingsTabCategoryAccount }), s.Height(settingsAccountOptionHeight)),
		s.Padding(0, inset), s.Align(s.Center), s.Justify(s.Start), s.Gap(10),
		restyled(func(t *ui.Theme) s.Attr {
			if selected() {
				return s.Of(s.Radius(chromeRadius(t.Radius+2)), s.Background(onColor(t)), s.BorderColor(s.Transparent),
					s.TextColor(t.AccentText), s.Hover(s.Background(onHover(t))))
			}
			return s.Of(s.Radius(chromeRadius(t.Radius+2)), s.Background(s.Transparent), s.BorderColor(s.Transparent),
				s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)))
		}))
	button.OnClick(handler(func() { a.selectSettingsTabCategory(category) }))
	button.Children(func() {
		icons := [...]*ui.SVG{identityIcon, gitIcon, remotesIcon, themeIcon, settingsIcon, commitIcon, keyboardIcon, settingsIcon}
		ui.Icon(icons[category]).Style(s.FontSize(16), s.NoShrink(true))
		title := professionalSettingsCategoryTitle(category)
		short := ""
		switch category {
		case settingsTabCategoryKeyboard:
			short = tr("Shortcuts")
		case settingsTabCategoryCommitTemplates:
			short = tr("Templates")
		}
		window := ui.Current()
		ui.Text(func() string {
			if short != "" && window.ShapeText(title, s.FontSize(12), 0).Width > width-2*inset-26 {
				return short
			}
			return title
		}).Style(s.Grow(1), s.MinWidth(0), s.FontSize(12), s.SingleLine(true), s.Ellipsis("…"))
	})
}

func (a *app) professionalSettingsContentView(narrow func() bool, selectedHost *ui.Signal[string]) {
	account := live(func() bool { return a.settingsTab.category == settingsTabCategoryAccount })
	window := ui.Current()
	ui.Row().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		ui.Show(account, func() {
			ui.DynamicOn(func() [2]bool {
				return [2]bool{narrow(), window.Size().Get().Width < 700}
			}, func(size [2]bool) { a.professionalSettingsAccountRail(selectedHost, size[0], size[1]) })
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.MaxWidth(settingsTabContentMaxWidth), s.MinWidth(0), s.MinHeight(0),
			s.When(account, s.Padding(0, 20, 0, 22))).Children(func() {
			// Even with both account rails, an 820 DIP window has room for
			// a flexible search and the three fixed actions on one line.
			ui.DynamicOn(func() bool { return window.Size().Get().Width < 800 }, a.professionalSettingsHeader)
			ui.Divider()
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(8, 0, 16, 0), s.Gap(8),
					s.When(account, s.Padding(12, 0, 16, 0))).Children(func() {
					ui.DynamicOn(live(func() bool { return strings.TrimSpace(a.settingsUI.searchQuery) != "" }), func(searching bool) {
						if searching {
							a.settingsTabSearchResults()
							return
						}
						ui.DynamicOn(live(func() int { return a.settingsTab.category }), func(category int) {
							a.settingsTabCategoryPage(category, selectedHost)
						})
					})
				})
			})
		})
	})
}

func (a *app) professionalSettingsHeader(narrow bool) {
	if narrow {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			a.professionalSettingsSearchInput(true)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Spacer()
				a.professionalSettingsHeaderActions()
			})
		})
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4)).Children(func() {
		a.professionalSettingsSearchInput(false)
		ui.Spacer()
		a.professionalSettingsHeaderActions()
	})
}

func (a *app) professionalSettingsHeaderActions() {
	iconButton("Reset to defaults", "Restore every setting", revertIcon,
		a.languageServerLifecycleBusy, a.confirmResetSettingsToDefaults).
		Style(s.Width(settingsControlHeight), s.Height(settingsControlHeight), s.NoShrink(true))
	navPrimaryButton(tr("Done")).Style(s.Height(settingsControlHeight), s.Padding(0, 12), s.NoShrink(true)).OnClick(handler(a.closeSettings))
	iconButton("Close settings", "Escape", closeIcon, nil, a.closeSettings).
		Style(s.Width(settingsControlHeight), s.Height(settingsControlHeight), s.NoShrink(true))
}

func (a *app) professionalSettingsSearchInput(narrow bool) {
	row := ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(4))
	if narrow {
		row.Style(s.Width(s.Fill))
	} else {
		row.Style(s.Width(professionalSettingsSearchInputWidth), s.Shrink(1))
	}
	row.Children(func() {
		field := searchField(bind(&a.settingsUI.searchQuery))
		hint := tr("Find an option by name or description")
		fitSearchHint(field, hint, tr("Search settings"))
		field.Element.Tooltip(hint)
		a.settingsUI.searchInput = recordedField(field.Element).Label(tr("Search settings")).
			Style(s.Grow(1), s.MinWidth(0), s.Height(settingsControlHeight))
		chip := compactTextButton(navButton(tr("Modified"))).Label(tr("Modified settings")).
			Tooltip(tr("List the settings that differ from the defaults")).
			OnClick(handler(func() { a.settingsUI.modifiedOpen = true }))
		chip.Style(s.NoShrink(true), s.Height(settingsControlHeight),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))
	})
}

// professionalSettingsSubpagePage keeps the second-level navigation used by
// the existing multi-page groups for professional-only pages as well.
func (a *app) professionalSettingsSubpagePage(items []settingsTabSubpage, body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.DynamicOn(live(func() int { return a.settingsUI.page }), func(page int) {
			a.professionalSettingsSubpageTabs(items)
			ui.Divider()
			body()
		})
	})
}

// Keep the same spacing on the first line and on wrapped subpage lines.
func (a *app) professionalSettingsSubpageTabs(items []settingsTabSubpage) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4), s.Wrap(true)).Children(func() {
		for _, item := range items {
			page := item.page
			button := settingsOptionButton(tr(item.label), func() bool {
				trackUI()
				return a.settingsUI.page == page || page == settingsPageEditor && a.settingsUI.page == settingsPageCodeEditor
			})
			button.Style(s.Height(30), s.Padding(0, 10), s.Radius(0), s.NoShrink(true))
			if page == professionalSettingsPageKeyboard {
				revealSetting(button, "Keyboard shortcuts")
			}
			button.OnClick(handler(func() { a.selectSettingsTabPage(page) }))
		}
	})
}
