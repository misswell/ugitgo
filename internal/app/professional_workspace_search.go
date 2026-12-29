package app

import (
	"path"
	"strings"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Keep the result tree separate so a cancelled search never changes the
// directory browser's rows, expansion choices or scroll position.
type professionalTreeSearch struct {
	query    string
	folded   map[string]bool
	revision int
	selected int
	list     listState
}

func workspaceTreeMatches(files []string, query string, folded map[string]bool) ([]professionalWorkspaceTreeRow, int) {
	var matches []string
	needle := strings.ToLower(query)
	for _, file := range files {
		if strings.Contains(strings.ToLower(path.Base(file)), needle) && validProfessionalWorkspaceDir(file) {
			matches = append(matches, file)
			if len(matches) == professionalWorkspaceTreeRowLimit {
				break
			}
		}
	}
	nodes := buildFileTreeRowsCompact(matches, nil, true, folded, "workspace", false)
	rows := make([]professionalWorkspaceTreeRow, len(nodes))
	for i, node := range nodes {
		rows[i] = professionalWorkspaceTreeRow{
			Entry: professionalWorkspaceEntry{Name: node.name, Path: node.path, IsDir: node.isDirectory()},
			Depth: node.depth, Expanded: node.isDirectory() && !folded[fileTreeCollapseKey("workspace", node.path)],
		}
	}
	return rows, len(matches)
}

func (a *app) professionalWorkspaceTreeSearch() {
	search := &a.professionalWorkspace.tree.search
	query := bindFunc(func() string { return search.query }, func(value string) {
		search.query = value
		search.selected = 0
		search.folded = make(map[string]bool)
		if value == "" {
			a.rebuildProfessionalWorkspaceTreeRows()
		} else {
			a.ensureCodeFiles()
		}
	})
	ui.Row().Style(st.Width(st.Fill), st.Height(31), st.NoShrink(true), st.Padding(1, 5, 5, 5), st.Align(st.Center)).Children(func() {
		input := searchField(query).Placeholder(tr("Search"))
		input.Style(st.Grow(1), st.MinWidth(0), st.MinHeight(0), st.Height(25), st.Padding(3, 26, 3, 28))
		recordedField(input.Element).Label(tr("Search directory tree")).OnKey(safeEventBool(func(e ui.KeyEvent) bool {
			if e.Key == ui.KeyEscape && e.Mods == 0 && query.Peek() != "" {
				query.Set("")
				return true
			}
			return false
		}))
	})
	type searchKey struct {
		query           string
		version, filter uint64
		revision        int
		loading         bool
		err             string
	}
	ui.DynamicOn(live(func() searchKey {
		if search.query == "" {
			return searchKey{}
		}
		return searchKey{search.query, a.code.filesVersion, a.professionalWorkspace.index.version, search.revision, a.code.filesLoading, a.code.filesError}
	}), func(key searchKey) {
		switch {
		case key.query == "":
			a.professionalWorkspaceTreeBody()
		case key.loading:
			loadingPane("Loading files", "Loading files…")
		case key.err != "":
			ui.Text(tr("The file list could not be read.")).Tooltip(key.err)
			navButton(tr("Try again")).OnClick(handler(a.requestCodeFiles))
		default:
			rows, count := workspaceTreeMatches(a.workspaceSearchFiles(), key.query, search.folded)
			label := trf("Found %d matches", count)
			if count == 1 {
				label = tr("Found 1 match")
			}
			if count == professionalWorkspaceTreeRowLimit || a.code.filesTruncated {
				label = trf("Showing the first %d entries in this folder", count)
			}
			ui.Text(label).Style(st.Padding(4, 8), st.TextColor(st.Palette.TextMuted), st.SingleLine(true))
			if len(rows) == 0 {
				return
			}
			services := currentServices()
			search.selected = min(max(0, search.selected), len(rows)-1)
			search.list.Selected = &search.selected
			search.list.Chosen = func(i int) { search.selected = i }
			list := appList(&search.list, func() []professionalWorkspaceTreeRow { return rows },
				func(row professionalWorkspaceTreeRow) string { return row.Entry.Path },
				func(row professionalWorkspaceTreeRow, listed ui.ListRow) {
					a.professionalWorkspaceTreeRow(row, listed, services)
				})
			list.Label(tr("Search directory tree")).Style(st.Grow(1), st.Width(st.Fill), st.MinHeight(0), st.Gap(0))
			list.OnActivate(safeEvent(func(row professionalWorkspaceTreeRow) {
				handler(func() { a.openProfessionalWorkspaceTreeEntry(row) })()
			}))
		}
	})
}
