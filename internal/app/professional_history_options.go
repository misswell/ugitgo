package app

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Owned by the mounted History detail, not shared with other repositories or pages.
type professionalHistoryDetailOptions struct {
	a                                       *app
	showBranches, showSizes, showLineCounts bool
	allFiles                                bool
	fileType                                string
	generation, token                       uint64
	pathsKey                                string
	hash                                    string
	sizes                                   map[string]int64
	totalSize                               int64
	loading, failed                         bool
	cancel                                  context.CancelFunc
	closed                                  bool
	branches                                historyContainingBranches
}

func newProfessionalHistoryDetailOptions(a *app) *professionalHistoryDetailOptions {
	return &professionalHistoryDetailOptions{a: a}
}

func (o *professionalHistoryDetailOptions) close() {
	o.closed = true
	o.branches.clear()
	o.token++
	if o.cancel != nil {
		o.cancel()
	}
}

func (o *professionalHistoryDetailOptions) update(commit repository.Commit, state commitDetailViewState) {
	if !o.showSizes || o.a.session == nil || *state.filesHash != commit.Hash || *state.filesLoading || *state.filesError != "" || *state.files == nil {
		return
	}
	paths := make([]string, 0, len(*state.files))
	for _, file := range *state.files {
		paths = append(paths, file.Path)
	}
	key := strings.Join(paths, "\x00")
	if o.hash == commit.Hash && o.generation == o.a.generation && o.pathsKey == key {
		return
	}
	o.token++
	if o.cancel != nil {
		o.cancel()
	}
	o.hash, o.generation, o.pathsKey, o.sizes, o.failed = commit.Hash, o.a.generation, key, nil, false
	reader, ok := o.a.session.(repository.CommitFileSizesSession)
	if !ok {
		o.failed = true
		redraw()
		return
	}
	ctx, cancel := context.WithCancel(o.a.repositoryWork.Context())
	o.cancel, o.loading = cancel, true
	token, generation, hash := o.token, o.generation, commit.Hash
	go func() {
		defer o.a.recoverBackground()
		sizes, err := reader.CommitFileSizes(ctx, hash, paths)
		var total int64
		for _, size := range sizes {
			total += size
		}
		o.a.update(func() {
			selected, ok := o.a.selectedVisibleCommit()
			if o.closed || token != o.token || generation != o.a.generation || !o.showSizes {
				return
			}
			if !ok || selected.Hash != hash {
				o.hash, o.loading = "", false
				return
			}
			o.loading, o.failed, o.sizes, o.totalSize = false, err != nil, sizes, total
		})
	}()
}

func (o *professionalHistoryDetailOptions) fileNote(commit repository.Commit, name string) {
	ui.DynamicOn(live(func() string {
		if !o.showSizes || o.generation != o.a.generation || o.hash != commit.Hash {
			return ""
		}
		if size, ok := o.sizes[name]; ok {
			return fmt.Sprintf("%d B", size)
		}
		if !o.loading && !o.failed {
			return tr("Size unavailable")
		}
		return ""
	}), func(label string) {
		if label != "" {
			ui.Text(label).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
	})
}

func (o *professionalHistoryDetailOptions) typeMenu(m *ui.Menu, files []repository.CommitFile) {
	m.Item(tr("All file types")).Radio(o.fileType == "").OnClick(handler(func() { o.fileType = ""; redraw() }))
	m.Item(tr("Files without extension")).Radio(o.fileType == "<none>").OnClick(handler(func() { o.fileType = "<none>"; redraw() }))
	types := make(map[string]bool)
	for _, file := range files {
		if ext := strings.ToLower(path.Ext(file.Path)); ext != "" {
			types[ext] = true
		}
	}
	var names []string
	for ext := range types {
		names = append(names, ext)
	}
	slices.Sort(names)
	for _, ext := range names {
		m.Item(ext).Radio(o.fileType == ext).OnClick(handler(func() { o.fileType = ext; redraw() }))
	}
}

func (o *professionalHistoryDetailOptions) toggleBranches() {
	o.showBranches = !o.showBranches
	if !o.showBranches {
		o.branches.clear()
	}
	redraw()
}

func (o *professionalHistoryDetailOptions) toggleSizes() {
	o.showSizes = !o.showSizes
	if !o.showSizes {
		o.token++
		if o.cancel != nil {
			o.cancel()
		}
		o.hash = ""
		o.loading = false
	}
	redraw()
}

func (o *professionalHistoryDetailOptions) fileColumn(commit repository.Commit, state commitDetailViewState) {
	a := o.a
	files := func() []repository.CommitFile { return *state.files }
	reader, supported := a.session.(repository.CommitTreeSession)
	snapshot := liveBool(func() bool { return supported && o.allFiles })
	tree := &historySnapshotTree{}
	visibleFiles := func() []repository.CommitFile {
		if snapshot() {
			return tree.files
		}
		return files()
	}
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(2)).Children(func() {
		a.keyboardBar("files", ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center)), func() {
			ui.Show(snapshot, func() {
				professionalFileModeButton("Tree", "Show files as tree", "Group files by directory", folderIcon, func() bool { return true }, func() { o.allFiles = false; a.fileTreeMode = true })
			}, a.professionalFileViewModes)
			ui.Spacer()
			if supported {
				label := func() string {
					if snapshot() {
						return tr("Show changed files")
					}
					return tr("Show every file")
				}
				button := navButtonBase().Label(label).Tooltip(label).Checked(snapshot).Style(iconButtonSize(), selectedButtonLook(snapshot))
				barMember(button)
				button.Children(func() { ui.Icon(historyCameraIcon).Style(s.FontSize(13)) })
				button.OnClick(handler(func() { o.allFiles = !o.allFiles }))
			} else {
				a.professionalHistoryFileFinderButton(state)
			}
			more := historyMoreButton("More history detail actions")
			more.PopoverMenuButton(safeEvent(func(m *ui.Menu) {
				m.Item(tr("Show added and deleted lines")).Checked(o.showLineCounts).OnClick(handler(func() { o.showLineCounts = !o.showLineCounts; redraw() }))
				m.Submenu(tr("History file type"), func(sub *ui.Menu) { o.typeMenu(sub, visibleFiles()) })
				m.Item(tr("Show branches")).Checked(o.showBranches).OnClick(handler(o.toggleBranches))
				m.Item(tr("Show file sizes")).Checked(o.showSizes).OnClick(handler(o.toggleSizes))
				if o.showSizes && o.failed {
					m.Item(tr("File sizes unavailable")).Disabled(true)
				}
				m.Item(tr("Show files as a flat list")).Radio(!o.allFiles && !a.fileTreeMode).OnClick(handler(func() { o.allFiles = false; a.fileTreeMode = false; redraw() }))
				m.Item(tr("Show files as tree")).Radio(!o.allFiles && a.fileTreeMode).OnClick(handler(func() { o.allFiles = false; a.fileTreeMode = true; redraw() }))
				m.Item(tr("Find a file")).OnClick(handler(func() { *state.fileSearchOpen = true; state.fileSearchFocus.Focus(); redraw() }))
				m.Separator()
				m.Submenu(tr("Commit actions"), func(sub *ui.Menu) {
					a.commitRowMenuWithHistory(sub, commit, currentServices(), a.commitHistoryEditable(commit))
				})
				m.Item(tr("Collapse changed files")).OnClick(handler(func() { *state.filesCollapsed = true; redraw() }))
			}))
			keepStopArrows(more)
		})
		professionalHistoryFinderRow(state.fileSearchOpen, state.fileSearchQuery, state.fileSearchFocus, func() (int, int) {
			all := visibleFiles()
			query := strings.ToLower(a.commitFileQueryForState(state))
			return historyMatchingFileCount(all, query, o.fileType), len(all)
		})
	})
	// Leave at least one complete file row below the fixed controls.
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(32)).Children(func() {
		ui.Show(snapshot, func() {
			tree.view(o, reader, commit, state)
		}, func() {
			o.changedFiles(commit, state, files)
		})
	})
}

func (o *professionalHistoryDetailOptions) changedFiles(commit repository.Commit, state commitDetailViewState, files func() []repository.CommitFile) {
	a := o.a
	ui.Show(live(func() bool {
		return len(*state.fileRows) == 0 && (a.commitFileQueryForState(state) != "" || o.fileType != "")
	}), func() {
		listSearchEmpty("No files match this filter")
	}, func() {
		guides := treeGuidesOf(func() []fileTreeRow { return *state.fileRows })
		state.fileList.Chosen = state.selectFileRow
		var cache commitFileRowsCache
		list := a.keyboardList(state.fileList, func() []commitFileRow { return cache.get(commit.Hash, files(), *state.fileRows) }, commitFileRow.key,
			func(item commitFileRow, row ui.ListRow) {
				a.commitFileListRow(item, row, func() repository.Commit { return commit }, state, guides)
			})
		// The initial diff is prefetched. A file becomes visually selected
		// only when opened or when navigating the list with the keyboard.
		list.RowHighlighted(func(item commitFileRow) bool {
			trackUI()
			if list.Element.Focused() {
				row := *state.selectedFileRow
				return row >= 0 && row < len(*state.fileRows) && (*state.fileRows)[row].path == item.tree.path
			}
			preview := a.historyFilter.filePreview
			return preview.open && preview.commit.Hash == commit.Hash && preview.file.Path == item.file.Path
		})
		list.RowStyle(s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover))))
		rowHeight := func() float32 { return max(30, float32(a.settings.FontSize)+12) }
		list.RowHeight(rowHeight())
		ui.Watch(live(rowHeight), func(height, _ float32) { list.RowHeight(height) })
		list.Style(s.Grow(1), s.MinHeight(0))
		ui.Watch(live(func() int { return *state.selectedFileRow }), func(row, _ int) {
			if row >= 0 {
				state.fileList.ScrollIntoView(row)
			}
		})
	})
}

func professionalHistoryFinderRow(open *bool, query *string, focus *ui.Element, counts func() (int, int)) {
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Gap(7)).Children(func() {
		input := searchField(bind(query)).Placeholder(tr("Search with wildcards"))
		input.OnChange(handler(func() { *open = true }))
		field := recordedField(input.Element).Label(tr("Find a file"))
		field.Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(27))
		*focus = field
		field.OnKey(safeEventBool(func(key ui.KeyEvent) bool {
			if key.Key != ui.KeyEscape || key.Mods != 0 {
				return false
			}
			*open, *query = false, ""
			redraw()
			return true
		}))
		ui.Show(live(func() bool { return strings.TrimSpace(*query) != "" }), func() {
			ui.Text(live(func() string { matches, total := counts(); return trf("%d / %d", matches, total) })).
				Style(s.TextColor(s.Palette.TextMuted), smallText(1))
		})
	})
}

// Match each side of a rename separately so globs stay anchored to a single path.
func historyFileMatches(file repository.CommitFile, query, fileType string) bool {
	if fileType != "" {
		ext := strings.ToLower(path.Ext(file.Path))
		if ext != fileType && !(fileType == "<none>" && ext == "") {
			return false
		}
	}
	return query == "" || historyWildcardMatch(query, strings.ToLower(file.Path)) ||
		file.PreviousPath != "" && historyWildcardMatch(query, strings.ToLower(file.PreviousPath))
}

func historyMatchingFileCount(files []repository.CommitFile, query, fileType string) int {
	if query == "" && fileType == "" {
		return len(files)
	}
	count := 0
	for _, file := range files {
		if historyFileMatches(file, query, fileType) {
			count++
		}
	}
	return count
}

func (a *app) syncProfessionalHistoryFileRows(state commitDetailViewState, files []repository.CommitFile, fileType string) []fileTreeRow {
	query := strings.ToLower(a.commitFileQueryForState(state))
	if fileType == "" && query == "" {
		return a.syncFileTreeRows(state.scope, files, *state.fileRows, state.selectedFileRow, state.selectedFile)
	}
	visible := make([]int, 0, len(files))
	for i, file := range files {
		if historyFileMatches(file, query, fileType) {
			visible = append(visible, i)
		}
	}
	paths := make([]string, len(visible))
	for i, index := range visible {
		paths[i] = files[index].Path
	}
	rows := a.fileTreeRows(state.scope, paths)
	for i := range rows {
		if !rows[i].isDirectory() {
			rows[i].source = visible[rows[i].source]
		}
	}
	previous := *state.selectedFile
	keepFileTreeRow(rows, a.pathsForFiles(files), func(source int) bool { return slices.Contains(visible, source) }, selectedFileTreeDirectory(*state.fileRows, *state.selectedFileRow), state.selectedFileRow, state.selectedFile)
	if *state.selectedFile != previous {
		// The row callback resolves its index against the published rows.
		// Publish first so row zero cannot select the previous list's file.
		*state.fileRows = rows
		state.selectFileRow(*state.selectedFileRow)
	}
	return rows
}
