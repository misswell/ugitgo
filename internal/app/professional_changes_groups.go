package app

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Group membership is local to this repository tab. Pending paths retain
// membership so removing a file from Pending returns it to its former group.
type professionalChangeGroups struct {
	names        []string
	byPath       map[string]string
	closed       map[string]bool
	searchClosed map[string]bool
	search       string
	open         bool
	draft        string
	target       professionalChangePick
}

const defaultChangeGroup = "\x00"

func (groups *professionalChangeGroups) key(path string) string {
	if name := groups.byPath[path]; name != "" {
		return name
	}
	return defaultChangeGroup
}

// A new search exposes matching files without losing the unfiltered folds.
func (groups *professionalChangeGroups) folds(query string) map[string]bool {
	if strings.TrimSpace(query) == "" {
		return groups.closed
	}
	if query != groups.search {
		return nil
	}
	return groups.searchClosed
}

func (r changeRow) groupLabel() string {
	if r.group == defaultChangeGroup {
		return tr("Default")
	}
	return r.group
}

func (a *app) professionalHasChangeGroups() bool {
	return (!a.fileTreeMode || len(a.professionalPending.groups.names) > 0) && a.professionalPendingIndependent()
}

func (groups *professionalChangeGroups) validName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || strings.IndexFunc(name, unicode.IsControl) >= 0 ||
		strings.EqualFold(name, "Default") || strings.EqualFold(name, tr("Default")) {
		return false
	}
	return !slices.ContainsFunc(groups.names, func(other string) bool {
		return strings.EqualFold(name, other)
	})
}

func (a *app) assignProfessionalChangeGroup(pick professionalChangePick, name string, create bool) bool {
	groups := &a.professionalPending.groups
	if pick.pending || !pick.current(a) {
		return false
	}
	name = strings.TrimSpace(name)
	if create {
		if !groups.validName(name) {
			return false
		}
		groups.names = append(groups.names, name)
	} else if name != "" && !slices.Contains(groups.names, name) {
		return false
	}
	if groups.byPath == nil {
		groups.byPath = make(map[string]string)
	}
	for _, file := range pick.paths {
		if name == "" {
			delete(groups.byPath, file)
		} else {
			groups.byPath[file] = name
		}
	}
	// Keep the moved rows in view without changing search, review, pending
	// membership, the Git snapshot or the other section's checked files.
	delete(groups.folds(a.fileSearch), groups.key(pick.anchor))
	a.professionalPending.modeRevision++
	a.changeRowsMemo = changeRowsMemo{}
	a.syncChangesPane()
	if i := changeRowIndex(a.changeRows, pick.anchor, false); i >= 0 {
		a.selectedFile, a.changeReveal = i, &a.fileList
	}
	return true
}

func (a *app) professionalChangeGroupMenu(menu *ui.Menu, pick professionalChangePick) {
	groups := &a.professionalPending.groups
	menu.Submenu(tr("Move to"), func(sub *ui.Menu) {
		move := func(label, name string) {
			sub.Item(label).OnClick(handler(func() { a.assignProfessionalChangeGroup(pick, name, false) }))
		}
		move(tr("Default"), "")
		for _, name := range groups.names {
			move(name, name)
		}
		sub.Separator()
		sub.Item(tr("Create group")).OnClick(handler(func() {
			if pick.current(a) {
				groups.target, groups.draft, groups.open = pick, "", true
			}
		}))
	}).Disabled(len(pick.paths) == 0)
}

func (a *app) professionalChangeGroupDialog() {
	groups := &a.professionalPending.groups
	ui.OnCleanup(func() {
		groups.open, groups.target, groups.draft = false, professionalChangePick{}, ""
	})
	a.repositoryFormModal(&groups.open, 420, "Create group", "Selected files will move to the new group.", folderIcon, func() {
		pick := groups.target
		ui.OnCleanup(func() {
			if !groups.open {
				groups.target, groups.draft = professionalChangePick{}, ""
			}
		})
		save := func() {
			if a.assignProfessionalChangeGroup(pick, groups.draft, true) {
				groups.open = false
			}
		}
		ui.Text(branchNameList(pick.paths)).Style(s.MaxHeight(76), s.TextColor(s.Palette.TextMuted), s.Overflow(s.Clip))
		input := textInput(bind(&groups.draft)).Placeholder(tr("Group name")).OnSubmit(handler(save))
		recordedField(input.Element).Label(tr("Group name")).AutoFocus()
		ui.Show(live(func() bool { return !pick.current(a) }), func() {
			ui.Text(tr("The selection changed. Select the files again.")).Style(s.TextColor(s.Palette.Warning))
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Spacer()
			dialogSecondaryButton(tr("Cancel")).OnClick(handler(func() { groups.open = false }))
			navPrimaryButton(tr("OK")).Disabled(live(func() bool {
				return !groups.validName(groups.draft) || !pick.current(a)
			})).OnClick(handler(save))
		})
	})
}

// Partition only the work section, after matching files and before tree
// building and sibling sorting. The section count includes folded members.
func (groups *professionalChangeGroups) groupRows(rows []changeRow, query string, filtered bool) []changeRow {
	start := slices.IndexFunc(rows, func(r changeRow) bool { return r.isHeader() && !r.merge && !r.staged })
	if start < 0 {
		return rows
	}
	buckets := make(map[string][]changeRow, len(groups.names)+1)
	for _, row := range rows[start+1:] {
		row.group = groups.key(row.file.Path)
		buckets[row.group] = append(buckets[row.group], row)
	}
	result := rows[:start+1]
	closed := groups.folds(query)
	appendGroup := func(key string) {
		members := buckets[key]
		if filtered && len(members) == 0 {
			return
		}
		result = append(result, changeRow{groupHeader: true, group: key, count: len(members), folded: closed[key]})
		if !closed[key] {
			result = append(result, members...)
		}
	}
	// Keep the original header in place when its last file moves to
	// Pending. Only filtered views omit groups with no matching files.
	appendGroup(defaultChangeGroup)
	for _, key := range groups.names {
		appendGroup(key)
	}
	return result
}

func (a *app) toggleProfessionalChangeGroup(row changeRow) {
	if !row.groupHeader || !a.professionalHasChangeGroups() {
		return
	}
	index := slices.Index(a.changeRows, row)
	if index < 0 {
		return
	}
	groups := &a.professionalPending.groups
	folds := &groups.closed
	if strings.TrimSpace(a.fileSearch) != "" {
		if groups.search != a.fileSearch {
			groups.search, groups.searchClosed = a.fileSearch, nil
		}
		folds = &groups.searchClosed
	}
	if *folds == nil {
		*folds = make(map[string]bool)
	}
	if row.folded {
		delete(*folds, row.group)
	} else {
		(*folds)[row.group] = true
	}
	a.selectedFile = index
	a.professionalPending.modeRevision++
	a.changeRowsMemo = changeRowsMemo{}
	a.syncChangesPane()
}

func (r changeRow) groupAction() string {
	if r.folded {
		return trf("Expand %s", r.groupLabel())
	}
	return trf("Collapse %s", r.groupLabel())
}

func (a *app) professionalChangeGroupRow(row ui.ListRow, change changeRow, state *listState) {
	label, action := change.groupLabel(), change.groupAction()
	row.Element().Style(s.Radius(0))
	button := navButtonBase().Label(action).Tooltip(action).Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center),
		s.Radius(0), smallText(1), s.LineHeight(1.5), s.Justify(s.Start), s.Gap(5), s.Padding(0, 10), s.Dynamic(func() s.Attr { trackUI(); return s.Height(a.changeListRowHeight()) }))
	button.OnClick(handler(func() {
		rows, _, _ := a.changeSectionRows(state)
		if i := row.Index(); i < 0 || i >= len(rows) || rows[i] != change {
			return
		}
		a.toggleProfessionalChangeGroup(change)
		state.Focus()
	}))
	button.Children(func() {
		treeDisclosure(change.folded, s.Palette.TextMuted)
		ui.Text(label).Style(s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		ui.Text(fmt.Sprint(change.count)).Style(smallText(1), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
	})
}
