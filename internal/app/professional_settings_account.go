package app

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// These are platform choices, not signed-in accounts.
var professionalSettingsPlatforms = [...]struct{ domain, provider string }{
	{"github.com", hostingProviderGitHub},
	{"gitlab.com", hostingProviderGitLab},
	{"bitbucket.org", hostingProviderBitbucket},
}

func professionalSettingsAccountDomains(accounts []hostingAccount) []string {
	domains := make([]string, 0, len(professionalSettingsPlatforms)+len(accounts))
	for _, platform := range professionalSettingsPlatforms {
		domains = append(domains, platform.domain)
	}
	for _, account := range accounts {
		host := strings.ToLower(hostingHostname(account.URL))
		if host != "" && !slices.Contains(domains, host) {
			domains = append(domains, host)
		}
	}
	return domains
}

func professionalSettingsPlatformURL(provider string) string {
	for _, platform := range professionalSettingsPlatforms {
		if platform.provider == provider {
			return "https://" + platform.domain
		}
	}
	return ""
}

func (a *app) professionalSettingsAccountSelection() *ui.Signal[string] {
	selected := ui.NewSignal("github.com")
	ui.Watch(live(func() string {
		state := &a.hostingAccess
		if state.open && state.editing && state.repoKey == "" && state.profileID == "" {
			return state.provider
		}
		return ""
	}), func(provider, previous string) {
		if previous == "" {
			return
		}
		if provider == "" {
			// Save returns to the list with the new profile selected. Cancel
			// leaves the profile ID empty and keeps the previous platform.
			if i := a.hostingAccountIndexByID(a.hostingAccess.profileID); i >= 0 {
				selected.Set(strings.ToLower(hostingHostname(a.settings.HostingAccounts[i].URL)))
			}
			return
		}
		// Follow provider changes only for untouched public defaults. A typed
		// enterprise address belongs to the user.
		if a.hostingAccess.url == professionalSettingsPlatformURL(previous) {
			a.hostingAccess.url = professionalSettingsPlatformURL(provider)
			a.changed()
		}
	})
	ui.Watch(live(func() bool {
		domain := selected.Get()
		for _, platform := range professionalSettingsPlatforms {
			if domain == platform.domain {
				return true
			}
		}
		return slices.ContainsFunc(a.settings.HostingAccounts, func(account hostingAccount) bool {
			return strings.EqualFold(hostingHostname(account.URL), domain)
		})
	}), func(available, _ bool) {
		if !available {
			selected.Set("github.com")
		}
	})
	return selected
}

func (a *app) professionalSettingsAccountKey() string {
	var key strings.Builder
	for _, account := range a.settings.HostingAccounts {
		fmt.Fprintf(&key, "%q%q%q%q%q%q", account.ID, account.Name, account.Provider, account.URL, account.Username, account.Project)
	}
	binding, ok := a.hostingBindingForRepository(a.remoteWebRepositoryKey())
	fmt.Fprintf(&key, "%q%t%q", a.remoteWebRepositoryKey(), ok, binding.ProfileID)
	return key.String()
}

func (a *app) professionalSettingsAccountRail(selected *ui.Signal[string], narrow, compact bool) {
	width, padding := settingsTabRailWidth, float32(20)
	if narrow {
		width, padding = professionalSettingsNarrowRailWidth, professionalSettingsNarrowRailPad
	}
	if compact {
		width, padding = 120, 8
	}
	ui.ScrollView().Style(s.Width(width), s.Height(s.Fill), s.MinHeight(0), s.NoShrink(true)).Children(func() {
		ui.Column().Key("professional-settings-account-rail").Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, padding, 0, padding), s.Gap(settingsTabOptionGap)).Children(func() {
			ui.DynamicOn(live(a.professionalSettingsAccountKey), func(string) {
				for _, domain := range professionalSettingsAccountDomains(a.settings.HostingAccounts) {
					domain := domain
					button := navButtonBase().Label(domain).Tooltip(domain).Checked(liveBool(func() bool { return selected.Get() == domain }))
					button.Style(s.Width(s.Fill), s.Height(settingsAccountOptionHeight), s.NoShrink(true), s.Padding(0, 12), s.Align(s.Center), s.Justify(s.Start),
						s.When(func() bool { return selected.Get() == domain }, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
						s.Hover(s.Background(s.Palette.SurfaceHover)), cornerRadius(5))
					button.OnClick(handler(func() {
						a.selectSettingsTabCategory(settingsTabCategoryAccount)
						selected.Set(domain)
					}))
					button.Children(func() { ui.Text(domain).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0)) })
				}
			})
			add := navButtonBase().Label(tr("Add a Git host")).Tooltip(tr("Add a Git host"))
			add.Style(s.Width(s.Fill), s.Height(32), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
				cornerRadius(5), s.Hover(s.Background(s.Palette.SurfaceHover)))
			add.OnClick(handler(func() { a.professionalSettingsAccountAdd(selected.Peek()) }))
			add.Children(func() { ui.Icon(plusIcon).Style(s.FontSize(14)) })
		})
	})
}

// Account edits are global. Opening the repository manager here would first
// infer a binding from the remote, then replace it on Save.
func (a *app) professionalSettingsAccountAdd(domain string) {
	state := hostingAccessUIState{open: true, seq: a.hostingAccess.seq + 1}
	for _, platform := range professionalSettingsPlatforms {
		if domain == platform.domain {
			state.provider, state.url = platform.provider, "https://"+domain
			break
		}
	}
	if state.provider == "" {
		for _, account := range a.settings.HostingAccounts {
			if strings.EqualFold(hostingHostname(account.URL), domain) {
				state.provider, state.url = account.Provider, account.URL
				break
			}
		}
	}
	a.hostingAccess = state
	a.beginHostingProfile()
}

func (a *app) professionalSettingsAccountDetails(selected *ui.Signal[string]) {
	ui.DynamicOn(func() string { trackUI(); return selected.Get() + "\x00" + a.professionalSettingsAccountKey() }, func(string) {
		domain := selected.Peek()
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
				revealSetting(ui.Text(tr("Git hosting settings")).Style(s.FontWeight(s.Bold), s.MinWidth(0)), "Git hosting settings")
				iconButton("Git hosting settings", "Git hosting settings", settingsIcon, nil, a.openHostingAccess)
			})
			ui.Column().Style(s.Width(s.Fill), s.MaxWidth(500), s.MinWidth(0), s.Align(s.Start), s.Gap(10)).Children(func() {
				recordedInput(selectField(selected, professionalSettingsAccountDomains(a.settings.HostingAccounts))).
					Label(tr("Hosting provider")).Tooltip(tr("Hosting provider")).
					Style(s.Width(s.Fill), s.MinWidth(0), s.Height(28))
				add := navButtonBase().Label(tr("Add Git host")).Tooltip(tr("Add Git host"))
				add.Style(s.Width(50), s.Height(28), s.Align(s.Center), s.Justify(s.Center)).OnClick(handler(func() { a.professionalSettingsAccountAdd(selected.Peek()) }))
				add.Children(func() { ui.Icon(plusIcon).Style(s.FontSize(16)) })
			})
			var matching int
			for _, account := range a.settings.HostingAccounts {
				if strings.EqualFold(hostingHostname(account.URL), domain) {
					matching++
				}
			}
			if matching == 0 {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(500), s.Gap(10), s.Align(s.Start)).Children(func() {
					message := "No configurations for this host"
					if len(a.settings.HostingAccounts) == 0 {
						message = "No Git hosts yet"
					}
					ui.Text(live(func() string {
						if domain == "github.com" && a.professionalGitHubEnabled() {
							return tr("GitHub is available in Clone. Sign in there to browse your repositories.")
						}
						return tr(message)
					})).Style(s.TextColor(s.Palette.TextMuted))
					if domain == "github.com" {
						ui.DynamicOn(live(a.professionalGitHubEnabled), func(enabled bool) {
							if enabled {
								navButton(tr("Hide GitHub platform")).Style(s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Height(28)).OnClick(handler(func() { a.setProfessionalGitHubEnabled(false) }))
							} else {
								navButton(tr("Add GitHub platform")).Style(s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Height(28)).OnClick(handler(func() { a.setProfessionalGitHubEnabled(true) }))
							}
						})
					}
				})
				return
			}
			ui.Text(tr("Saved configurations")).Style(s.FontWeight(s.Bold))
			for _, account := range a.settings.HostingAccounts {
				if !strings.EqualFold(hostingHostname(account.URL), domain) {
					continue
				}
				account := account
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4), s.Padding(12), settingsCard(0.55, 3)).Children(func() {
					ui.Text(account.Name).Tooltip(account.Name).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Ellipsis("…"))
					ui.Text(hostingProviderName(account.Provider)+" · "+account.URL).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
					ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Wrap(true), s.Align(s.Center)).Children(func() {
						if a.session != nil && a.remoteWebRepositoryKey() != "" {
							binding, ok := a.hostingBindingForRepository(a.remoteWebRepositoryKey())
							if ok && binding.ProfileID == account.ID {
								ui.Text(tr("Used by this repository")).Style(s.TextColor(s.Palette.Success))
							}
							useLabel := trf("Use configuration %s", account.Name)
							navButton(useLabel).Tooltip(useLabel).Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Shrink(1)).OnClick(handler(func() {
								a.openHostingAccess()
								current, hasCurrent := a.hostingBindingForRepository(a.remoteWebRepositoryKey())
								if !hasCurrent || current.ProfileID != account.ID {
									a.toggleHostingBinding(account.ID)
								}
							}))
						}
						ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
							iconButton(trf("Edit configuration %s", account.Name), "", editIcon, nil, func() {
								a.hostingAccess = hostingAccessUIState{open: true, seq: a.hostingAccess.seq + 1}
								a.selectHostingProfile(account.ID)
							})
							iconButton(trf("Delete configuration %s", account.Name), "", trashIcon, nil, func() { a.confirmDeleteHostingProfile(account.ID) })
						})
					})
				})
			}
		})
	})
}
