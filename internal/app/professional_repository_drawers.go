package app

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Match the branch drawer's inset and let actions wrap at the drag limit.
func (a *app) repositoryDrawerHeader(section int, title string, count func() int, actions []headerAction) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(4), s.Wrap(true), s.NoShrink(true)).Children(func() {
		ui.Text(live(func() string {
			if count == nil {
				return tr(title)
			}
			return fmt.Sprintf("%s (%d)", tr(title), count())
		})).Style(s.Grow(1), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.SingleLine(true), s.Ellipsis("…"), s.FontSize(12), s.FontWeight(s.Bold)).Tooltip(tr(title))
		if section == sectionTags {
			actions[1].button()
			actions[2].button()
			actions[0].button()
		} else {
			actions[0].button()
			flatIconButton("New submodule", "Add submodule", plusIcon, 14, 3, func() bool { return a.actionBusy }, func() { a.submoduleQuickAdd = true; a.showSubmoduleForm = true })
		}
		headerMoreButton(func(m *ui.Menu) {
			if section == sectionSubmodules {
				m.Item(tr("Search submodules")).OnClick(handler(func() {
					a.submoduleDrawerSearch = !a.submoduleDrawerSearch
					if !a.submoduleDrawerSearch {
						a.submoduleFilter = ""
						a.syncSubmoduleRow()
					}
				}))
			}
			for _, action := range actions[1:] {
				if action.menu != nil && (action.show == nil || action.show()) {
					item := action.menu(m)
					if action.on != nil && action.on() {
						item.Icon(headerMenuIcon(menuCheckIcon))
					}
				}
			}
			m.Separator()
			m.Item(tr("Details")).OnClick(handler(func() { a.setWorkspaceTab(section) }))
			m.Item(tr("Collapse list pane")).OnClick(handler(func() { a.professional.auxPanel = professionalAuxNone }))
		})
	})
}

func (a *app) repositoryListColumn(drawer bool) ui.Element {
	pane := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
	if drawer {
		size := pane.Size()
		return pane.Style(s.Gap(8), s.Background(s.Palette.Surface), s.Dynamic(func() s.Attr {
			if size.Get().Width < iconButtonWidth+18 {
				return s.Padding(8, 2)
			}
			return s.Padding(8)
		}))
	}
	return islandCard(pane.Style(s.Gap(8), s.Padding(12)))
}

func (a *app) submoduleDrawer() bool { return a.professionalAuxSectionForView() == sectionSubmodules }

type submoduleBranchSession interface {
	AddSubmoduleBranch(context.Context, string, string, string, string) error
}

func (a *app) submoduleLocation(relative string) string {
	if a.location.IsRemote() || a.snapshot.Root == "" || relative == "" || !validProfessionalWorkspaceDir(relative) {
		return ""
	}
	if checkCodeParentDirectories(a.snapshot.Root, relative+"/.git") != nil {
		return ""
	}
	dir := filepath.Join(a.snapshot.Root, filepath.FromSlash(relative))
	if _, err := lstatCodeFileOrDirectory(filepath.Join(dir, ".git")); err != nil {
		return ""
	}
	return dir
}

func (a *app) submoduleNavigation(m *ui.Menu, sub repository.Submodule, at int) {
	root := a.snapshot.Root
	dir := a.submoduleLocation(sub.Path)
	m.Item(tr("Open submodule")).Disabled(dir == "" || a.openTab == nil).OnClick(handler(func() {
		if root == a.snapshot.Root && a.openTab != nil && dir != "" && dir == a.submoduleLocation(sub.Path) {
			a.openTab(dir, openGitOnly)
		}
	}))
	web := deriveRemoteWebURL(sub.URL)
	services := currentServices()
	m.Item(tr("Open in browser")).Disabled(web == "").OnClick(handler(func() {
		if web != "" {
			a.openWebPage(services, web)
		}
	}))
	m.Item(tr("Details")).OnClick(handler(func() {
		if current, ok := sourceRow(a.visibleSubmodules(), a.snapshot.Submodules, at); ok && current.Path == sub.Path {
			a.selectSubmoduleRow(at)
			a.setWorkspaceTab(sectionSubmodules)
		}
	}))
	m.Separator()
}

func (a *app) professionalSubmoduleRow(sub repository.Submodule, row ui.ListRow, pane ui.Element) {
	choose := func() { a.selectSubmoduleRow(row.Index()) }
	menu := func(m *ui.Menu) { choose(); a.submoduleRowMenu(m, row.Index()); redraw() }
	anchor := row.Element().Style(s.Height(32), s.MinHeight(32), s.Radius(0))
	anchor.PopoverMenu(safeEvent(menu))
	anchor.ObserveInput(a.rightClickChooses(handler(choose)))
	open := ui.NewSignal(false)
	a.professionalSubmoduleInspectorPopover(anchor, pane, open)
	ui.Row().Style(s.Width(s.Fill), s.Height(32), s.Align(s.Center), s.Gap(4), s.Padding(0, 6)).Children(func() {
		button := navButtonBase().Label(sub.Path).Tooltip(tr("Local path")+" "+sub.Path+"\n"+tr("Repository address")+" "+repository.RedactSecrets(sub.URL)).
			Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(32), s.Padding(0), s.Gap(4), s.Align(s.Center), s.Justify(s.Start), s.Radius(0))
		button.OnClick(handler(func() { choose(); a.openProfessionalSubmoduleInspector(sub, open) }))
		button.Children(func() {
			ui.Icon(submodulesIcon).Style(s.FontSize(14), themed(func(t *ui.Theme) s.Attr { return s.TextColor(secondaryRowColor(t, row)) }))
			ui.Text(sub.Path).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		})
		headerMoreButton(menu)
	})
}

func (a *app) submoduleFormValues() (name, dir, url, branch string, ok bool) {
	dir = strings.TrimSpace(a.submodulePath)
	url = strings.TrimSpace(a.submoduleURL)
	name = strings.TrimSpace(a.submoduleName)
	if a.submoduleDrawer() {
		if a.submoduleQuickAdd || name == "" {
			name = dir
		}
		if _, available := a.session.(submoduleBranchSession); available {
			branch = strings.TrimSpace(a.submoduleBranch)
		}
	}
	ok = dir != "" && name != "" && url != "" && validProfessionalWorkspaceDir(dir) && refNameProblem(branch) == "" && !strings.HasPrefix(dir, "-")
	return
}

func (a *app) workspaceSubmoduleAction(m *ui.Menu, dir string) {
	if !a.sectionVisible(sectionSubmodules) {
		return
	}
	root := a.snapshot.Root
	m.Item(tr("Add submodule")).Disabled(a.actionBusy || !a.canMutateGitWorkspace()).OnClick(a.on(func() {
		if a.snapshot.Root != root || !a.canMutateGitWorkspace() {
			return
		}
		if !a.submoduleDrawer() {
			a.toggleProfessionalAux(professionalAuxSubmodules)
		}
		if dir != "" && a.submodulePath == "" {
			a.submodulePath = dir + "/"
		}
		a.submoduleQuickAdd = true
		a.showSubmoduleForm = true
	}))
}
