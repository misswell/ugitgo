package app

import (
	"path"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A drag and a group dialog both outlive the row that started them. Freeze
// the visible selection by path, never by a list position or a batch map.
type professionalChangePick struct {
	owner                      *app
	generation, snapshot, mode uint64
	root, branch, head, anchor string
	pending, batch             bool
	paths                      []string
}

func (a *app) professionalPickChanges(anchor string, pending bool) professionalChangePick {
	if a.workspaceTab != sectionChanges || a.professionalCommitLocked() || a.showCommitForm ||
		!a.professionalPendingIndependent() || !a.professionalPendingBaselineCurrent() {
		return professionalChangePick{}
	}
	batch := a.changeBatchOf(pending)
	if batch.mode && !batch.paths[anchor] {
		return professionalChangePick{}
	}
	paths, multiple := batch.paths, batch.mode
	if p := &a.professionalPending.pointer; !batch.mode && p.snapshot == a.snapshotSeq &&
		p.pending == pending && p.paths[anchor] && len(p.paths) > 1 {
		paths, multiple = p.paths, true
	}
	pick := professionalChangePick{
		owner: a, generation: a.generation, snapshot: a.snapshotSeq, mode: a.professionalPending.modeRevision,
		root: a.snapshot.Root, branch: a.snapshot.Branch, head: a.snapshot.HeadHash,
		anchor: anchor, pending: pending, batch: multiple,
	}
	// Use rendered rows so search, review filters and folded directories
	// cannot silently add hidden files to a gesture.
	found := false
	rows := a.changesRows
	if pending {
		rows = a.stagedRows
	}
	for _, row := range rows {
		name := row.file.Path
		if !changeCheckable(row) || row.staged != pending || name == "" {
			continue
		}
		if name == anchor {
			found = true
		} else if !multiple || !paths[name] {
			continue
		}
		if a.professionalPending.paths[name] != pending {
			return professionalChangePick{}
		}
		pick.paths = append(pick.paths, name)
	}
	if !found {
		return professionalChangePick{}
	}
	return pick
}

func (pick professionalChangePick) current(a *app) bool {
	if pick.owner != a || pick.generation != a.generation || pick.snapshot != a.snapshotSeq ||
		pick.mode != a.professionalPending.modeRevision || pick.root != a.snapshot.Root ||
		pick.branch != a.snapshot.Branch || pick.head != a.snapshot.HeadHash || len(pick.paths) == 0 {
		return false
	}
	now := a.professionalPickChanges(pick.anchor, pick.pending)
	return now.batch == pick.batch && slices.Equal(now.paths, pick.paths)
}

func (a *app) professionalPendingDragSource(element ui.Element, change changeRow) {
	element.DragFrom(func() any {
		if _, selected := a.selectedLineCount(); selected || a.fileEditing {
			return nil
		}
		pick := a.professionalPickChanges(change.file.Path, change.staged)
		if len(pick.paths) == 0 {
			return nil
		}
		return pick
	}).DragStartDistance(6).DragLook(s.Background(s.Palette.Surface), s.Radius(0))
}

func (a *app) professionalPendingDropTarget(column ui.Element, pending bool) {
	over := ui.NewSignal(false)
	column.Style(s.When(over.Get, s.Background(s.Palette.Accent.Alpha(0.12))))
	column.OnDragOver(safeEvent2(func(pick professionalChangePick, inside bool) {
		over.Set(inside && pick.pending != pending && pick.current(a))
	}))
	column.OnDrop(safeEvent2(func(pick professionalChangePick, _ ui.Point) {
		over.Set(false)
		a.dropProfessionalPending(pick, pending)
	}))
}

// Never dispatch through a staging command: switching to index mode while
// dragging must cancel the drop, not turn it into a Git operation.
func (a *app) dropProfessionalPending(pick professionalChangePick, pending bool) {
	if pick.pending == pending || !pick.current(a) || a.fileEditing {
		return
	}
	if _, selected := a.selectedLineCount(); selected {
		return
	}
	for _, name := range pick.paths {
		if pending && a.unsavedFile(name) {
			a.notify("warning", tr("Unsaved changes"), name)
			return
		}
	}
	if err := a.professionalPendingMovePaths(pick.paths, pending); err != nil {
		a.notify("warning", tr("Cannot change pending selection"), err.Error())
		return
	}
	// Retain unrelated checks, including those temporarily hidden by filters.
	for _, name := range pick.paths {
		delete(a.changeBatchOf(!pending).paths, name)
		delete(a.changeBatchOf(pending).paths, name)
	}
	list, scope := &a.fileList, fileTreeChangesScope
	if pending {
		list, scope = &a.stagedList, fileTreeStagedScope
		a.stagedExpanded = true
	} else {
		a.changesExpanded = true
		if groups := &a.professionalPending.groups; len(groups.names) > 0 {
			scope = (changeRow{group: groups.key(pick.anchor)}).treeScope()
		}
	}
	for dir := path.Dir(pick.anchor); dir != "." && dir != "/"; dir = path.Dir(dir) {
		delete(a.fileTreeCollapsed, fileTreeCollapseKey(scope, dir))
	}
	a.syncChangesPane()
	for i, row := range a.changeRows {
		if row.isFile() && row.staged == pending && row.file.Path == pick.anchor {
			a.selectedFile, a.changeReveal = i, list
			a.syncChangesPane()
			break
		}
	}
	redraw()
}
