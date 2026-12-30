package app

import (
	"context"
	"errors"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var historyCameraIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><path d="M1.5 4.5H5l1.3-2h3.4l1.3 2h3.5v9h-13z"/><circle cx="8" cy="8.8" r="2.7"/></svg>`))

// Snapshot mode owns its list and folds. It never replaces commitFiles, which
// is also used by the diff, patch commands and the changed-file totals.
type historySnapshotTree struct {
	files   []repository.CommitFile
	loaded  bool
	failure string
}

func (tree *historySnapshotTree) view(o *professionalHistoryDetailOptions, reader repository.CommitTreeSession, commit repository.Commit, state commitDetailViewState) {
	a := o.a
	if !tree.loaded {
		ctx, cancel := context.WithCancel(a.repositoryWork.Context())
		ui.OnCleanup(safeEvent0(cancel))
		generation := a.generation
		tree.failure = ""
		go func() {
			defer a.recoverBackground()
			paths, err := reader.CommitTreePaths(ctx, commit.Hash)
			files := make([]repository.CommitFile, len(paths))
			for i, path := range paths {
				files[i].Path = path
			}
			a.updateChanged(func() bool {
				if ctx.Err() != nil || generation != a.generation || o.closed {
					return false
				}
				if err != nil {
					tree.failure = safeError(err)
				} else {
					tree.files, tree.loaded = files, true
				}
				return true
			})
		}()
	}
	// Match changed paths once per file set. The paths and the diff status
	// may arrive in either order, in particular after a commit switch.
	type source struct {
		ready   bool
		failure string
		first   *repository.CommitFile
		count   int
	}
	ui.DynamicOn(live(func() source {
		current := source{ready: tree.loaded, failure: tree.failure}
		if *state.filesHash == commit.Hash && !*state.filesLoading && len(*state.files) > 0 {
			current.first, current.count = &(*state.files)[0], len(*state.files)
		}
		return current
	}), func(src source) {
		if src.failure != "" {
			ui.Text(src.failure).Style(s.TextColor(s.Palette.Danger), s.Width(s.Fill))
			return
		}
		if !src.ready {
			loadingPane("Loading files", "Loading files…")
			return
		}
		changes := make(map[string]repository.CommitFile, src.count)
		if src.count > 0 {
			for _, file := range *state.files {
				changes[file.Path] = file
			}
		}
		tree.list(o, commit, state, changes)
	})
}

func (tree *historySnapshotTree) list(o *professionalHistoryDetailOptions, commit repository.Commit, state commitDetailViewState, changes map[string]repository.CommitFile) {
	a := o.a
	const scope = "history-snapshot"
	var folds uint64
	type filter struct {
		query, kind string
		revision    uint64
	}
	var last filter
	var rows []fileTreeRow
	selected := -1
	items := func() []fileTreeRow {
		key := filter{strings.ToLower(a.commitFileQueryForState(state)), o.fileType, folds}
		if rows != nil && last == key {
			return rows
		}
		paths := make([]string, 0, len(tree.files))
		for _, file := range tree.files {
			if historyFileMatches(file, key.query, key.kind) {
				paths = append(paths, file.Path)
			}
		}
		last = key
		if len(paths) == 0 {
			rows = []fileTreeRow{}
			return rows
		}
		rows = []fileTreeRow{{name: repoName(a.snapshot.Root), source: -1}}
		if !a.fileTreeCollapsed[fileTreeCollapseKey(scope, "")] {
			children := buildFileTreeRowsCompact(paths, nil, true, a.fileTreeCollapsed, scope, false)
			for i := range children {
				children[i].depth++
			}
			rows = append(rows, children...)
		}
		return rows
	}
	activate := func(item fileTreeRow) {
		if item.isDirectory() {
			folds++
			a.toggleFileTreeDirectory(scope, item.path)
			return
		}
		if file, ok := changes[item.path]; ok {
			a.openHistoryFilePreview(commit, file)
		} else {
			a.showHistoryFile(commit, repository.CommitFile{Path: item.path}, true)
		}
	}
	ui.Show(live(func() bool { return len(items()) == 0 }), func() { listSearchEmpty("No files match this filter") })
	selection := &listState{Selected: &selected}
	list := appList(selection, items, func(item fileTreeRow) string { return "/" + item.path }, func(item fileTreeRow, row ui.ListRow) {
		if item.isDirectory() {
			a.tintedDirectoryRow(scope, item, row.Selected, nil, func() { selected = row.Index(); folds++ })
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(s.Fill), s.Padding(0, 6, 0, float32(8+treeIndentStep*item.depth)), s.Align(s.Center), s.Gap(7)).
			OnClick(handler(func() { selected = row.Index(); activate(item) })).Children(func() {
			file, changed := changes[item.path]
			if changed {
				historyStatusMark(file.Status, row.Selected)
			} else {
				fileTypeMark(item.path, 13, row.Selected)
			}
			ui.Text(item.name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).Tooltip(item.path)
			if changed {
				ui.Show(liveBool(func() bool { return o.showLineCounts }), func() {
					ui.DynamicOn(row.Selected, func(selected bool) { commitFileDiffStat(file, selected) })
				})
			}
		})
	})
	list.Label(tr("Commit files")).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
	list.RowHeight(max(30, float32(a.settings.FontSize)+12))
	list.OnActivate(safeEvent(func(item fileTreeRow) { handler(func() { activate(item) })() }))
}

func (a *app) historySnapshotPreview(commit repository.Commit, path string) {
	reader, ok := a.session.(repository.CommitTreeSession)
	if !ok {
		ui.Text(tr("The file could not be read."))
		return
	}
	ctx, cancel := context.WithCancel(a.repositoryWork.Context())
	ui.OnCleanup(safeEvent0(cancel))
	generation := a.generation
	var preview *workspacePreview
	go func() {
		defer a.recoverBackground()
		text, err := reader.CommitTreeText(ctx, commit.Hash, path)
		a.updateChanged(func() bool {
			if ctx.Err() != nil || generation != a.generation {
				return false
			}
			preview = &workspacePreview{path: path}
			switch {
			case errors.Is(err, repository.ErrCommitTreeTextBinary):
				preview.binary = true
			case errors.Is(err, repository.ErrCommitTreeTextTooLarge):
				preview.large = true
			case err != nil:
				preview.failure = safeError(err)
			case int64(len(text)) > maxEditorTextBytes || hasHugeLine([]byte(text)):
				preview.large = true
			default:
				preview.state = newCodeEditorState(path, []byte(text))
				preview.state.ReadOnly = true
			}
			return true
		})
	}()
	ui.DynamicOn(live(func() *workspacePreview { return preview }), func(p *workspacePreview) {
		switch {
		case p == nil:
			loadingPane("Loading file", "Loading file…")
		case p.failure != "":
			ui.Text(p.failure).Style(s.Width(s.Fill), s.TextColor(s.Palette.Danger))
		case p.binary:
			binaryFileView(path, nil, nil)
		case p.large:
			ui.Text(tr("This file is too large to open here."))
		default:
			a.applyCodeEditorPreferences(p.state)
			p.state.ReadOnly = true
			p.state.Theme = a.panelTheme(p.state.Theme)
			editor.View(p.state).Label(tr("Preview")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.MinWidth(0))
		}
	})
}
