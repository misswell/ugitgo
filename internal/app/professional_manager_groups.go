package app

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type professionalRecentSection struct {
	group   professionalRepositoryGroup
	indices []int
}

func professionalGroupOf(repo recentRepository) professionalRepositoryGroup {
	if name := strings.TrimSpace(repo.Group); name != "" {
		return professionalRepositoryGroup{kind: len(professionalRecentGroupLabels), custom: name}
	}
	return professionalRepositoryGroup{kind: professionalRecentGroup(repo)}
}

// Headers and keyboard selection must walk exactly the same order. Moving a
// header is local to the picker, never a reorder of the MRU history on disk.
func (a *app) professionalRecentSections(home *professionalHomeState) []professionalRecentSection {
	grouped := make(map[professionalRepositoryGroup][]int)
	for _, i := range a.visibleRecent {
		group := professionalGroupOf(a.recentRepositories[i])
		grouped[group] = append(grouped[group], i)
	}
	var sections []professionalRecentSection
	add := func(group professionalRepositoryGroup) {
		if indices := grouped[group]; len(indices) != 0 {
			sections = append(sections, professionalRecentSection{group, indices})
			delete(grouped, group)
		}
	}
	for _, group := range home.groupOrder {
		add(group)
	}
	for kind := range professionalRecentGroupLabels {
		add(professionalRepositoryGroup{kind: kind})
	}
	var names []string
	for group := range grouped {
		names = append(names, group.custom)
	}
	slices.Sort(names)
	for _, name := range names {
		add(professionalRepositoryGroup{kind: len(professionalRecentGroupLabels), custom: name})
	}
	return sections
}

// Search exposes matches even in closed sections. Folding a search result
// does not change the unfiltered list's disclosure state.
func (home *professionalHomeState) folded(group professionalRepositoryGroup, query string) bool {
	if strings.TrimSpace(query) == "" {
		return home.groupCollapsed[group]
	}
	return query == home.groupQuery && home.filterFolds[group]
}

func (home *professionalHomeState) setFolded(group professionalRepositoryGroup, query string, folded bool) {
	if strings.TrimSpace(query) == "" {
		home.groupCollapsed[group] = folded
		return
	}
	if home.groupQuery != query || home.filterFolds == nil {
		home.groupQuery, home.filterFolds = query, make(map[professionalRepositoryGroup]bool)
	}
	home.filterFolds[group] = folded
}

func (a *app) moveProfessionalGroup(home *professionalHomeState, from, to professionalRepositoryGroup) {
	if from == to || strings.TrimSpace(a.recentFilter) != "" || home.recentView.Peek() != professionalRecentGroups {
		return
	}
	a.syncRecent()
	var order []professionalRepositoryGroup
	for _, section := range a.professionalRecentSections(home) {
		order = append(order, section.group)
	}
	i, j := slices.Index(order, from), slices.Index(order, to)
	if i < 0 || j < 0 {
		return
	}
	order = slices.Delete(order, i, i+1)
	home.groupOrder = slices.Insert(order, j, from)
	a.syncProfessionalRecent(home)
	redraw()
}

func (a *app) professionalGroupMenu(m *ui.Menu, home *professionalHomeState, group professionalRepositoryGroup) {
	a.syncRecent()
	sections := a.professionalRecentSections(home)
	index := slices.IndexFunc(sections, func(section professionalRecentSection) bool { return section.group == group })
	for _, action := range []struct {
		label string
		delta int
	}{{"Move group up", -1}, {"Move group down", 1}} {
		target := index + action.delta
		valid := index >= 0 && target >= 0 && target < len(sections) && strings.TrimSpace(a.recentFilter) == ""
		m.Item(tr(action.label)).Disabled(!valid).OnClick(handler(func() {
			if valid {
				a.moveProfessionalGroup(home, group, sections[target].group)
			}
		}))
	}
	m.Separator()
	for _, fold := range []bool{false, true} {
		label := tr("Expand all groups")
		if fold {
			label = tr("Collapse all groups")
		}
		m.Item(label).OnClick(handler(func() {
			for _, section := range sections {
				home.setFolded(section.group, a.recentFilter, fold)
			}
			a.syncProfessionalRecent(home)
		}))
	}
}

// Always resolve the key again after a menu, dialog or drag. Neither a filter
// nor a concurrent history refresh may retarget an edit by its row number.
func (a *app) assignProfessionalGroup(home *professionalHomeState, key recentHistoryKey, name string) bool {
	i := a.recentIndex(key)
	name = strings.TrimSpace(name)
	if i < 0 || strings.ContainsAny(name, "\x00\r\n") {
		return false
	}
	if a.recentRepositories[i].Group == name {
		return true
	}
	next := slices.Clone(a.recentRepositories)
	next[i].Group = name
	if err := saveRecentRepositories(a.dataDir(), next); err != nil {
		a.notify("error", tr("Could not save repository group"), safeError(err))
		return false
	}
	a.recentRepositories = next
	a.historyRevision++
	home.setFolded(professionalGroupOf(next[i]), a.recentFilter, false)
	a.selectedRecent = i
	a.syncProfessionalRecent(home)
	redraw()
	return true
}

type professionalRowDrag struct {
	home *professionalHomeState
	key  recentHistoryKey
}

type professionalGroupDrag struct {
	home  *professionalHomeState
	group professionalRepositoryGroup
}

func (a *app) professionalGroupDrop(home *professionalHomeState, target ui.Element, group func() professionalRepositoryGroup) {
	over := ui.NewSignal(false)
	target.Style(s.When(over.Get, s.BorderWidth(1), s.BorderColor(s.Palette.Accent)))
	accept := func(d professionalRowDrag) bool {
		if d.home != home {
			return false
		}
		i := a.recentIndex(d.key)
		if i < 0 {
			return false
		}
		src, dst := a.recentRepositories[i], group()
		// Built-in sections reflect actual metadata. Only accept a return
		// to the row's own category, never pin or change its type by drag.
		return professionalGroupOf(src) != dst && (dst.custom != "" || dst.kind == professionalRecentGroup(src))
	}
	target.OnDragOver(safeEvent2(func(d professionalRowDrag, on bool) { over.Set(on && accept(d)) }))
	target.OnDrop(safeEvent2(func(d professionalRowDrag, _ ui.Point) {
		over.Set(false)
		if accept(d) {
			a.assignProfessionalGroup(home, d.key, group().custom)
		}
	}))
}

func (a *app) professionalGroupControls(home *professionalHomeState, button ui.Element, item professionalRecentItem) {
	group := item.group
	button.PopoverMenu(safeEvent(func(m *ui.Menu) { a.professionalGroupMenu(m, home, group) }))
	button.DragFrom(func() any {
		if strings.TrimSpace(a.recentFilter) != "" {
			return nil
		}
		return professionalGroupDrag{home, group}
	})
	over := ui.NewSignal(false)
	button.Style(s.When(over.Get, s.Background(s.Palette.SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.Accent)))
	button.OnDragOver(safeEvent2(func(d professionalGroupDrag, on bool) { over.Set(on && d.home == home && d.group != group) }))
	button.OnDrop(safeEvent2(func(d professionalGroupDrag, _ ui.Point) {
		over.Set(false)
		if d.home == home {
			a.moveProfessionalGroup(home, d.group, group)
		}
	}))
	a.professionalGroupDrop(home, button, func() professionalRepositoryGroup { return group })
	a.professionalListKeys(home, button, item)
}

func (a *app) professionalRowMenu(m *ui.Menu, home *professionalHomeState, key recentHistoryKey, services uiServices) {
	i := a.recentIndex(key)
	if i < 0 {
		return
	}
	repo := a.recentRepositories[i]
	a.recentRowMenu(m, repo, services)
	m.Separator()
	m.Submenu(tr("Move to group"), safeEvent(func(sub *ui.Menu) {
		current := strings.TrimSpace(repo.Group)
		names := a.professionalCustomGroups()
		for _, name := range names {
			sub.Item(name).Disabled(current == name).OnClick(handler(func() { a.assignProfessionalGroup(home, key, name) }))
		}
		if len(names) > 0 {
			sub.Separator()
		}
		sub.Item(tr("No group")).Disabled(current == "").OnClick(handler(func() { a.assignProfessionalGroup(home, key, "") }))
		sub.Item(tr("New group…")).OnClick(handler(func() {
			if a.recentIndex(key) >= 0 {
				home.groupTarget = key
				home.groupEdit.Set(true)
			}
		}))
	}))
}

func (a *app) professionalNewGroupDialog(home *professionalHomeState) {
	closeForm := func() { home.groupEdit.Set(false) }
	a.actionDialog(home.groupEdit.Get, 420, "New group…", closeForm, func(_, _ ui.Element) {
		name := ui.NewSignal("")
		key := home.groupTarget
		canSave := liveBool(func() bool {
			value := strings.TrimSpace(name.Get())
			return value != "" && !strings.ContainsAny(value, "\x00\r\n") && a.recentIndex(key) >= 0
		})
		save := handler(func() {
			if canSave() && a.assignProfessionalGroup(home, key, name.Peek()) {
				closeForm()
			}
		})
		ui.Text(tr("New group…")).Style(s.FontWeight(s.Bold))
		field := textInput(name)
		field.Label(tr("Group"))
		field.AutoFocus()
		field.OnSubmit(save)
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			dialogSecondaryButton(tr("Cancel")).OnClick(handler(closeForm))
			navPrimaryButton(tr("OK")).Disabled(func() bool { return !canSave() }).OnClick(save)
		})
	})
}
