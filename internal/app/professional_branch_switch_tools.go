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
		filter := tool("Filter branches", filterIcon).Checked(liveBool(func() bool { return state.status != "" }))
		filter.PopoverMenuButton(safeEvent(func(m *ui.Menu) {
			for _, status := range []string{"", "unpushed", "behind", "gone", "none"} {
				label := branchStatusLabel(status)
				if status == "" {
					label = tr("Any state")
				}
				m.Item(label).Checked(state.status == status).OnClick(handler(func() {
					state.status = status
					a.ensureProfessionalBranchSwitchSelection(true)
					redraw()
				}))
			}
		}))
		keepStopArrows(filter)
		tool("Branch tools", settingsIcon).Checked(liveBool(func() bool { return state.showOptions })).OnClick(handler(func() {
			state.showOptions = !state.showOptions
			redraw()
		}))
	})
}
