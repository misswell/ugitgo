package app

import "github.com/egoist/mygo/ui"

// Pointer selection belongs to a single visible list. It never enables the
// explicit checkbox mode or makes destructive single-file commands plural.
type changePointerSelection struct {
	anchor   string
	pending  bool
	snapshot uint64
	paths    map[string]bool
}

func (a *app) clearChangePointerSelection() {
	a.professionalPending.pointer = changePointerSelection{}
}

func (p *changePointerSelection) forget(path string) {
	delete(p.paths, path)
	if p.anchor == path {
		p.anchor = ""
	}
	if len(p.paths) == 0 {
		p.paths = nil
	}
}

func (a *app) selectChangePointer(change changeRow, mods ui.Modifiers) {
	if a.workspaceTab != sectionChanges || !changeCheckable(change) ||
		a.changeBatchOf(change.staged).mode || !a.professionalPendingIndependent() {
		a.clearChangePointerSelection()
		return
	}
	p := &a.professionalPending.pointer
	path := change.file.Path
	single := func() {
		*p = changePointerSelection{anchor: path, pending: change.staged, snapshot: a.snapshotSeq}
	}
	if p.pending != change.staged || p.snapshot != a.snapshotSeq || p.anchor == "" ||
		mods&(ui.Cmd|ui.Ctrl|ui.Shift) == 0 {
		single()
		return
	}
	if mods&ui.Shift != 0 {
		rows := a.changesRows
		if change.staged {
			rows = a.stagedRows
		}
		start, end := changeRowIndex(rows, p.anchor, change.staged), changeRowIndex(rows, path, change.staged)
		if start < 0 || end < 0 {
			single()
			return
		}
		if p.paths == nil || mods&(ui.Cmd|ui.Ctrl) == 0 {
			p.paths = make(map[string]bool)
		}
		for _, row := range rows[min(start, end) : max(start, end)+1] {
			if changeCheckable(row) {
				p.paths[row.file.Path] = true
			}
		}
		return
	}
	if p.paths == nil {
		p.paths = map[string]bool{p.anchor: true}
	}
	if p.paths[path] {
		delete(p.paths, path)
	} else {
		p.paths[path] = true
	}
	p.anchor = path
}

// Reconcile only when the rendered rows change. Folding a folder, filtering
// or refreshing must not leave an invisible selection for a later command.
func (a *app) reconcileChangePointer(rowsChanged bool) {
	p := &a.professionalPending.pointer
	if p.anchor == "" && p.paths == nil {
		return
	}
	if p.snapshot != a.snapshotSeq || a.workspaceTab != sectionChanges || a.changeBatchOf(p.pending).mode {
		a.clearChangePointerSelection()
		return
	}
	if !rowsChanged {
		return
	}
	rows := a.changesRows
	if p.pending {
		rows = a.stagedRows
	}
	visible := make(map[string]bool)
	for _, row := range rows {
		if changeCheckable(row) && (p.paths[row.file.Path] || p.anchor == row.file.Path) {
			visible[row.file.Path] = true
		}
	}
	for path := range p.paths {
		if !visible[path] {
			p.forget(path)
		}
	}
	if !visible[p.anchor] {
		p.anchor = ""
	}
}

// Feed the native list's selection so assistive technology, row colors and
// context targets agree. The keyboard cursor still drives the diff preview.
func (a *app) bindChangePointerSelection(list *ui.ListElement[changeRow, changeRow], state *listState, pending bool) {
	chosen := ui.NewSet[changeRow]()
	list.SelectMany(chosen).MenuKeepsSelection()
	ui.Watch(uiRevision().Get, func(_, _ int) {
		rows, _, _ := a.changeSectionRows(state)
		p := &a.professionalPending.pointer
		if p.paths != nil && p.pending == pending && p.snapshot == a.snapshotSeq && !a.changeBatchOf(pending).mode {
			keys := make([]changeRow, 0, len(p.paths))
			for _, row := range rows {
				if changeCheckable(row) && p.paths[row.file.Path] {
					keys = append(keys, row)
				}
			}
			chosen.Replace(keys...)
		} else if i := *state.Selected; i >= 0 && i < len(rows) {
			chosen.Replace(rows[i])
		} else {
			chosen.Clear()
		}
	})
}
