package app

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func (a *app) professionalBranchDrawer() bool {
	return !a.settings.ClassicLayout && !a.jjMode() && a.professionalAuxSectionForView() == sectionBranches
}

func (a *app) professionalBranchDrawerHeader(refresh headerAction, extras []headerAction) {
	disabled := func() bool { return a.actionBusy || !a.canMutateGitWorkspace() || a.session == nil }
	// These four controls remain direct targets even at the minimum split
	// width. The drawer header wraps them instead of moving them to overflow.
	flatIconButton("New branch", "Create a branch from a local branch", plusIcon, 14, 4, disabled,
		func() { a.openBranchForm("") })
	refresh.button()
	filterButton("Filter branches", "Filter branches by name, remote, author, last commit and state",
		14, 13, 3, func() bool { return a.branchListFilterApplied.active() }, a.openBranchListFilter)
	settings := func(m *ui.Menu) {
		if a.canMutateGitWorkspace() {
			a.branchToolsMenu(m)
			m.Separator()
		}
		m.Item(tr("Manage branches")).Disabled(!a.professionalShortcutBranchReady()).OnClick(handler(a.openProfessionalBranchManager))
		for _, action := range extras {
			if action.show == nil || action.show() {
				item := action.menu(m)
				if action.on != nil && action.on() {
					item.Icon(headerMenuIcon(menuCheckIcon))
				}
			}
		}
		m.Separator()
		m.Item(tr("Collapse list pane")).OnClick(handler(func() { a.workspacePaneCollapsed[sectionBranches] = true }))
	}
	button := quietButton(4).Label(tr("Branch tools")).Tooltip(tr("Update, clean up and arrange branches"))
	button.Children(func() { ui.Icon(settingsIcon).Style(s.FontSize(14)) })
	button.PopoverMenuButton(safeEvent(settings))
	keepStopArrows(button)
}

// Drawer folds are separate from the optional grouping in the full branch page.
func professionalBranchFolderKey(prefix string) string { return "\x00professional-drawer/" + prefix }

func (a *app) arrangeProfessionalDrawerBranches(cache *branchGroups) {
	cache.shown, cache.folders = len(cache.locals), cache.folders[:0]
	pinned := a.pinnedBranches()
	isPinned := func(source int) bool { return slices.Contains(pinned, a.snapshot.Branches[source].Name) }
	slices.SortStableFunc(cache.locals, func(x, y int) int {
		switch px, py := isPinned(x), isPinned(y); {
		case px == py:
			return 0
		case px:
			return -1
		default:
			return 1
		}
	})
	rows := make([]int, 0, len(cache.locals))
	var appendLevel func([]int, string)
	appendLevel = func(sources []int, parent string) {
		groups := map[string][]int{}
		for _, source := range sources {
			name := a.snapshot.Branches[source].Name
			if parent == "" && isPinned(source) {
				continue
			}
			rest := strings.TrimPrefix(name, parent)
			if part, _, ok := strings.Cut(rest, "/"); ok {
				groups[parent+part] = append(groups[parent+part], source)
			}
		}
		placed := map[string]bool{}
		for _, source := range sources {
			name := a.snapshot.Branches[source].Name
			rest := strings.TrimPrefix(name, parent)
			part, _, hasChild := strings.Cut(rest, "/")
			if !hasChild || parent == "" && isPinned(source) {
				rows = append(rows, source)
				continue
			}
			prefix := parent + part
			if placed[prefix] {
				continue
			}
			placed[prefix] = true
			closed := a.branchTools.closed[professionalBranchFolderKey(prefix)]
			cache.folders = append(cache.folders, branchFolder{name: prefix, count: len(groups[prefix]), closed: closed})
			rows = append(rows, -len(cache.folders))
			if !closed {
				appendLevel(groups[prefix], prefix+"/")
			}
		}
	}
	appendLevel(cache.locals, "")
	cache.locals = append(cache.locals[:0], rows...)
}

func (a *app) toggleProfessionalBranchFolder(folder branchFolder) {
	// Only descendants move. The full-page rearrangeBranches fallback would
	// replace the focused folder with the first actionable branch.
	selected, ok := a.branchFolderAt(a.selectedBranchRow)
	if !ok || selected.name != folder.name {
		return
	}
	if a.branchTools.closed == nil {
		a.branchTools.closed = map[string]bool{}
	}
	a.branchTools.closed[professionalBranchFolderKey(folder.name)] = !selected.closed
	a.branchRowsVersion++
}

// Use the same inset for folders and leaves. A spacer would also add a
// flex gap, shifting local leaves farther right than their remote peers.
func professionalBranchRowStyle(row ui.ListRow, indent float32) s.Attr {
	size := row.Element().Size()
	return s.Of(s.Width(s.Fill), s.Height(26), s.Gap(4), s.Align(s.Center), s.Dynamic(func() s.Attr {
		left := min(indent, max(0, size.Get().Width-96))
		return s.Padding(0, 6, 0, 6+left)
	}))
}

func (a *app) professionalBranchFolderRow(folder branchFolder, row ui.ListRow) {
	element := ui.Row().Label(folder.name + "/").Style(professionalBranchRowStyle(row, float32(12*strings.Count(folder.name, "/"))))
	element.Children(func() {
		arrow := chevronDownIcon
		if folder.closed {
			arrow = chevronRightIcon
		}
		ui.Icon(arrow).Style(s.FontSize(13), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		ui.Text(folder.name[strings.LastIndex(folder.name, "/")+1:]).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontWeight(s.Bold)).Tooltip(folder.name)
		ui.Text(strconv.Itoa(folder.count)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
	})
	element.OnClick(handler(func() {
		a.branchList.chooseRow(row.Index())
		a.branchList.Focus()
		a.toggleProfessionalBranchFolder(folder)
	}))
}

func (a *app) activateProfessionalDrawerBranch(branch repository.Branch) {
	a.cancelProfessionalBranchHistory()
	// A virtual row may still receive a press while a new snapshot is arriving.
	// Resolve its complete ref again before requesting a checkout.
	current := repository.Branch{}
	for _, candidate := range a.snapshot.Branches {
		if candidate.Name == branch.Name {
			current = candidate
			break
		}
	}
	branch = current
	if branch.Name == "" || branch.Head || branch.DetachedHead || branch.Name == a.professionalBranchSwitchHead() ||
		a.actionBusy || !a.canMutateGitWorkspace() ||
		a.professionalBranchCheckedOutElsewhere(branch.Name) {
		return
	}
	a.checkoutBranch(branch.Name)
}
