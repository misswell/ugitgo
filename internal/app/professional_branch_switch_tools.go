package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) professionalBranchSwitchTools() {
	state := &a.professionalBranchSwitch
	ui.Row().Style(s.Gap(2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		tool := func(label string, icon *ui.SVG) ui.Element {
			b := navButtonBase().Label(tr(label)).Tooltip(tr(label))
			b.Style(s.Width(24), s.Height(24), s.Padding(0), s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(s.Palette.SurfaceHover)))
			b.Children(func() { ui.Icon(icon).Style(s.FontSize(14)) })
			return b
		}
		sort := tool("Sort branches", sortAscendingIcon)
		sort.PopoverMenuButton(safeEvent(a.branchSortMenu))
		keepStopArrows(sort)
		tool("New branch", plusIcon).Disabled(liveBool(func() bool {
			return a.actionBusy || !a.canMutateGitWorkspace() || a.session == nil
		})).OnClick(handler(func() {
			a.closeProfessionalBranchSwitch(true)
			a.openBranchForm("")
		}))
		tool("Refresh branches", refreshIcon).Disabled(liveBool(func() bool {
			return a.actionBusy || a.session == nil
		})).OnClick(handler(func() {
			a.beginRefresh()
			a.requestBranchTips(true)
		}))
		filter := tool("Filter branches", filterIcon).Checked(liveBool(func() bool { return state.remote != "" || state.status != "" }))
		a.professionalBranchSwitchFilterPopover(filter)
		tool("Manage branches", settingsIcon).Disabled(liveBool(func() bool { return !a.professionalShortcutBranchReady() })).OnClick(handler(func() {
			a.closeProfessionalBranchSwitch(true)
			a.openProfessionalBranchManager()
		}))
	})
}

func (a *app) professionalBranchSwitchFilterPopover(anchor ui.Element) {
	open := ui.NewSignal(false)
	anchor.HasPopup(ui.PopupDialog).OnClick(handler(func() { open.Set(!open.Peek()) }))
	ui.Popover(anchor, open, func(panel ui.Element) {
		state := &a.professionalBranchSwitch
		remote := ui.NewSignal(state.remote)
		status := ui.NewSignal(state.status)
		doubleClick := ui.NewSignal(state.doubleClickSwitch)
		options := ui.NewSignal(false)
		panel.Role(ui.RoleDialog).Label(tr("Filter branches")).Style(s.Direction(s.Vertical), s.Width(300), s.MaxWidth(s.Percent(94)), s.Padding(10), s.Gap(8), s.Radius(0))
		ui.Text(tr("Remote")).Style(s.FontWeight(s.Bold))
		ui.Show(live(func() bool { return len(a.snapshot.Remotes) == 0 }), func() {
			ui.Text(tr("No Remote Found")).Style(s.TextColor(s.Palette.TextMuted))
		}, func() {
			ui.ScrollView().Style(s.MaxHeight(150), s.Width(s.Fill)).Children(func() {
				ui.RadioGroup(func() {
					ui.Radio(remote, "", tr("All remotes"))
					ui.For(live(func() []string {
						names := make([]string, 0, len(a.snapshot.Remotes))
						for _, item := range a.snapshot.Remotes {
							names = append(names, item.Name)
						}
						return names
					}), func(name string) string { return name }, func(name string) { ui.Radio(remote, name, name) })
				}).Label(tr("Remote")).Style(s.Gap(4))
			})
		})
		applyOptions := func() {
			state.status = status.Peek()
			state.doubleClickSwitch = doubleClick.Peek()
			a.settings.BranchSwitchDoubleClick = state.doubleClickSwitch
			a.ensureProfessionalBranchSwitchSelection(true)
			a.saveSettings()
		}
		navButton(tr("Switch options")).OnClick(handler(func() { options.Set(!options.Peek()) }))
		ui.Show(options.Get, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				button := navButton(tr("Filter by status"))
				button.PopoverMenuButton(safeEvent(func(m *ui.Menu) {
					for _, value := range []string{"", "unpushed", "behind", "gone", "none"} {
						label := branchStatusLabel(value)
						if value == "" {
							label = tr("Any state")
						}
						m.Item(label).Checked(status.Get() == value).OnClick(handler(func() { status.Set(value) }))
					}
				}))
				ui.Text(func() string {
					if status.Get() == "" {
						return tr("Any state")
					}
					return branchStatusLabel(status.Get())
				}).Style(s.TextColor(s.Palette.TextMuted))
				recordedInput(ui.Checkbox(doubleClick, tr("Double-click to switch branches")))
				// This independently applies local options even without a remote.
				navButton(tr("Apply switch options")).OnClick(handler(func() { applyOptions(); open.Set(false) }))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Justify(s.End)).Children(func() {
			navButton(tr("Cancel")).OnClick(handler(func() { open.Set(false) }))
			navPrimaryButton(tr("OK")).Disabled(live(func() bool {
				if len(a.snapshot.Remotes) == 0 {
					return true
				}
				selected := remote.Get()
				if selected == "" {
					return false
				}
				for _, item := range a.snapshot.Remotes {
					if item.Name == selected {
						return false
					}
				}
				return true
			})).OnClick(handler(func() {
				state.remote = remote.Peek()
				applyOptions()
				open.Set(false)
			}))
		})
	})
}
