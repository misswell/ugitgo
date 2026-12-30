package app

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	professionalWorkspaceTreeWidth      float32 = 200
	professionalWorkspaceTopInset       float32 = 10
	professionalWorkspacePathBarHeight  float32 = 30
	professionalWorkspaceTableHeader    float32 = 30
	professionalWorkspaceListRowHeight  float32 = 30
	professionalWorkspaceTreeRowHeight  float32 = 24
	professionalWorkspaceDirLimit               = 10000
	professionalWorkspaceTreeRowLimit           = 10000
	professionalWorkspaceGridCardWidth  float32 = 96
	professionalWorkspaceGridCardHeight float32 = 110
	professionalWorkspaceGridRowHeight          = professionalWorkspaceGridCardHeight + 12
	professionalWorkspaceGridGap        float32 = 4
	professionalWorkspaceGridMaxColumns         = 64
	professionalWorkspaceTreeIndentStep float32 = 16
)

type professionalWorkspaceSort int

const (
	professionalWorkspaceSortName professionalWorkspaceSort = iota
	professionalWorkspaceSortSize
	professionalWorkspaceSortStatus
)

type professionalWorkspaceViewMode int

const (
	professionalWorkspaceListView professionalWorkspaceViewMode = iota
	professionalWorkspaceGridView
)

type professionalWorkspaceStatus int

const (
	professionalWorkspaceStatusNone professionalWorkspaceStatus = iota
	professionalWorkspaceStatusModified
	professionalWorkspaceStatusAdded
	professionalWorkspaceStatusUntracked
	professionalWorkspaceStatusDeleted
	professionalWorkspaceStatusConflict
)

func (status professionalWorkspaceStatus) label() string {
	switch status {
	case professionalWorkspaceStatusModified:
		return "Modified"
	case professionalWorkspaceStatusAdded:
		return "Added"
	case professionalWorkspaceStatusUntracked:
		return "Untracked"
	case professionalWorkspaceStatusDeleted:
		return "Deleted"
	case professionalWorkspaceStatusConflict:
		return "Conflict"
	}
	return ""
}

type professionalWorkspaceEntry struct {
	Name    string
	Path    string
	IsDir   bool
	Size    int64
	ModTime time.Time
	Status  professionalWorkspaceStatus
	// Lock is left empty when the repository does not expose lock ownership.
	Lock string
}

type professionalWorkspaceTreeRow struct {
	Entry    professionalWorkspaceEntry
	Depth    int
	Expanded bool
	Loading  bool
	Root     bool
}

type professionalWorkspaceTreeMenuRequest struct {
	row professionalWorkspaceTreeRow
	at  ui.Point
}

type professionalWorkspaceTreeState struct {
	menuRequest *professionalWorkspaceTreeMenuRequest
	search      professionalTreeSearch
	reveal      string
	expanded    map[string]bool
	children    map[string][]professionalWorkspaceEntry
	loading     map[string]bool
	errors      map[string]string
	tokens      map[string]uint64
	rows        []professionalWorkspaceTreeRow
	list        listState
	selected    int
}

type professionalWorkspaceState struct {
	active      bool
	pending     bool
	initialized bool
	root        string
	generation  uint64
	session     repository.Session

	path           string
	pathInput      string
	pathEditing    bool
	tableWidth     float32
	treeFocused    bool
	listFocused    bool
	historyKeyPath string
	historyKeyTime time.Time
	preview        *workspacePreview
	entries        []professionalWorkspaceEntry
	ordered        []professionalWorkspaceEntry
	loading        bool
	loaded         bool
	err            string
	truncated      bool
	token          uint64

	sort           professionalWorkspaceSort
	descending     bool
	viewMode       professionalWorkspaceViewMode
	selected       int
	gridRow        int
	gridColumns    int
	focusSelection bool
	list           listState
	orderDirty     bool

	index          workspaceIndex
	statusSnapshot uint64
	statusCount    int
	statusFiles    map[string]repository.File
	statusDirs     map[string]professionalWorkspaceStatus

	treeOpen           bool
	treeDefaultApplied bool
	treeWidth          float32 // measured width used by the History split
	treePreferredWidth float32 // user's drag, independent of temporary constraints
	tree               professionalWorkspaceTreeState
	treeRevision       int
}

type professionalWorkspaceDirResult struct {
	Entries   []professionalWorkspaceEntry
	Truncated bool
}

type professionalWorkspaceDirReader func(context.Context, remoteWorkspaceClient, string, string, int) (professionalWorkspaceDirResult, error)

// professionalWorkspaceReadDir is replaceable in tests so a stale result can
// be held while the repository, session or current directory changes.
var professionalWorkspaceReadDir professionalWorkspaceDirReader = readProfessionalWorkspaceDir

func (s *professionalWorkspaceState) resetForRepository(root string, generation uint64, session repository.Session) {
	pending := s.pending
	*s = professionalWorkspaceState{
		pending:        false,
		initialized:    true,
		root:           root,
		generation:     generation,
		session:        session,
		sort:           professionalWorkspaceSortName,
		viewMode:       professionalWorkspaceGridView,
		selected:       -1,
		gridRow:        -1,
		orderDirty:     true,
		statusSnapshot: ^uint64(0),
		active:         pending,
	}
	s.list.Selected = &s.selected
	s.list.KeepPlace = true
	s.tree.list.Selected = &s.tree.selected
	s.tree.list.KeepPlace = true
	s.tree.expanded = map[string]bool{"": true}
	s.tree.children = map[string][]professionalWorkspaceEntry{}
	s.tree.loading = map[string]bool{}
	s.tree.errors = map[string]string{}
	s.tree.tokens = map[string]uint64{}
}

func sameProfessionalWorkspaceSession(left, right repository.Session) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	lv, rv := reflect.ValueOf(left), reflect.ValueOf(right)
	if lv.Type() != rv.Type() {
		return false
	}
	if lv.Kind() == reflect.Pointer {
		return lv.Pointer() == rv.Pointer()
	}
	// A session may be a value carrying slices or maps. DeepEqual avoids the
	// panic that comparing such a dynamic interface value directly would cause.
	return reflect.DeepEqual(left, right)
}

func (a *app) syncProfessionalWorkspaceIdentity() bool {
	s := &a.professionalWorkspace
	if s.initialized && s.root == a.snapshot.Root && s.generation == a.generation {
		if s.session == nil || a.session == nil {
			if s.session == nil && a.session == nil {
				return false
			}
		} else {
			lv, rv := reflect.ValueOf(s.session), reflect.ValueOf(a.session)
			if lv.Type() == rv.Type() {
				if lv.Kind() != reflect.Pointer || lv.Pointer() == rv.Pointer() {
					return false
				}
			}
		}
	}
	s.resetForRepository(a.snapshot.Root, a.generation, a.session)
	return true
}

// professionalWorkspaceShown reports whether the workspace section should
// render the directory browser rather than the retained code editor.
func (a *app) professionalWorkspaceShown() bool {
	if !a.professionalShellActive() {
		return false
	}
	a.syncProfessionalWorkspaceIdentity()
	return a.professionalWorkspace.active
}

// prepareProfessionalWorkspaceStart records the default Workspace landing
// while repositoryStartSection still has the opening choice, resumed session
// and pending file reads in view. The repository identity sync consumes the
// one-shot pending start on the page's first render; later moves to the editor
// therefore stay on the editor.
func (a *app) prepareProfessionalWorkspaceStart() {
	if a == nil || a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	s := &a.professionalWorkspace
	if s.initialized && s.root == a.snapshot.Root && s.generation == a.generation {
		return
	}
	if a.professionalWorkspaceStartupAllowsBrowser() {
		s.pending = true
	}
}

// openParityWorkspace enters the workspace file browser. Plain folders and jj
// workspaces keep the established editor behavior.
func (a *app) openParityWorkspace() {
	if a.state == stateLoading && a.openingPreview != nil {
		if a.professionalWorkspaceStartupAllowsBrowser() {
			a.professionalWorkspace.pending = true
			a.openNavSection(sectionCode)
		}
		return
	}
	if a.state != stateReady || a.snapshot.Root == "" || a.editorOnlyWorkspace() || a.jjMode() ||
		!a.sectionVisible(sectionCode) {
		a.professionalWorkspace.active = false
		return
	}
	a.syncProfessionalWorkspaceIdentity()
	s := &a.professionalWorkspace
	s.active = true
	a.loadWorkspaceIndex(false)
	a.setWorkspaceTab(sectionCode)
	if s.treeOpen {
		a.ensureProfessionalWorkspaceTreeDir("")
		a.expandProfessionalWorkspaceTreePath(s.path)
		a.rebuildProfessionalWorkspaceTreeRows()
	}
	if !s.loaded && !s.loading {
		a.requestProfessionalWorkspaceDir(s.path, false)
	}
	redraw()
}

// The measured compact workspace opens with its tree. Other entry pages and
// wider or very narrow windows keep their content space until the user asks.
func (a *app) applyProfessionalWorkspaceTreeDefault() {
	s := &a.professionalWorkspace
	if s.treeDefaultApplied {
		return
	}
	s.treeDefaultApplied = true
	width := ui.Untrack(ui.Current().Size().Get).Width
	s.treeOpen = width >= professionalHeaderTinyMaxWidth && width < professionalHeaderWideMinWidth
	if s.treeOpen {
		a.professional.auxPanel = professionalAuxNone
	}
}

// professionalWorkspaceStartupAllowsBrowser keeps explicit start-page,
// open-file and restored-editor launches on the editor.
func (a *app) professionalWorkspaceStartupAllowsBrowser() bool {
	if a.editorOnlyWorkspace() || a.jjMode() {
		return false
	}
	if a.startFileOnce != "" || a.filesToOpenOnReady != nil || a.startSectionOnce != 0 {
		return false
	}
	if a.settings.StartSection != "" || a.settings.OpenRepositoriesOnOverview && a.sectionVisible(sectionOverview) {
		return false
	}
	if a.resume.active || a.code.active != "" || len(a.code.allTabs()) > 0 {
		return false
	}
	if preview := a.openingPreview; preview != nil && (preview.plain || preview.choice != 0 || preview.restore != "") {
		return false
	}
	return true
}

// toggleParityDirectory opens or closes the directory-tree drawer.
func (a *app) toggleParityDirectory() {
	if a.state != stateReady || a.snapshot.Root == "" || a.editorOnlyWorkspace() || a.jjMode() ||
		!a.sectionVisible(sectionCode) {
		return
	}
	a.syncProfessionalWorkspaceIdentity()
	s := &a.professionalWorkspace
	s.treeDefaultApplied = true
	a.loadWorkspaceIndex(false)
	s.treeOpen = !s.treeOpen
	if s.treeOpen {
		a.professional.auxPanel = professionalAuxNone
		if s.tree.expanded == nil {
			s.tree.expanded = map[string]bool{}
		}
		s.tree.expanded[""] = true
		if s.tree.errors != nil {
			delete(s.tree.errors, "")
		}
		a.ensureProfessionalWorkspaceTreeDir("")
		a.expandProfessionalWorkspaceTreePath(s.path)
		a.rebuildProfessionalWorkspaceTreeRows()
	}
	redraw()
}

func (a *app) requestProfessionalWorkspaceDir(relative string, keepSelection bool) {
	a.requestProfessionalWorkspaceDirSelected(relative, keepSelection, "")
}

func (a *app) requestProfessionalWorkspaceDirSelected(relative string, keepSelection bool, requestedPath string) {
	if a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	if !validProfessionalWorkspaceDir(relative) {
		a.notify("error", tr("Invalid folder path"), tr("Enter a folder inside this repository."))
		return
	}
	s := &a.professionalWorkspace
	if a.syncProfessionalWorkspaceIdentity() {
		relative = s.path
	}
	selectedPath := requestedPath
	s.focusSelection = requestedPath != ""
	if keepSelection && s.selected >= 0 && s.selected < len(s.ordered) {
		selectedPath = s.ordered[s.selected].Path
	}
	s.path = relative
	s.pathInput = relative
	s.token++
	token := s.token
	s.loading = true
	s.loaded = false
	s.err = ""
	s.truncated = false
	s.entries = nil
	s.ordered = nil
	s.selected = -1
	s.gridRow = -1
	s.orderDirty = false
	s.list.Choose(-1)

	root, generation, session := a.snapshot.Root, a.generation, a.session
	ctx := a.repositoryWork.Context()
	remote := a.location.IsRemote()
	var client remoteWorkspaceClient
	var clientErr error
	if remote {
		client, clientErr = a.remoteWorkspaceClient()
	}
	reader := professionalWorkspaceReadDir
	go func() {
		defer a.recoverBackground()
		var result professionalWorkspaceDirResult
		var err error
		if clientErr != nil {
			err = clientErr
		} else {
			result, err = reader(ctx, client, root, relative, professionalWorkspaceDirLimit)
		}
		a.updateChanged(func() bool {
			if token != s.token || generation != a.generation || root != a.snapshot.Root ||
				relative != s.path || !sameProfessionalWorkspaceSession(a.session, session) || ctx.Err() != nil {
				return false
			}
			s.loading = false
			s.loaded = true
			if err != nil {
				s.err = safeError(err)
				s.entries, s.ordered = nil, nil
				s.selected, s.gridRow = -1, -1
				s.list.Choose(-1)
				return a.workspaceTab == sectionCode && s.active
			}
			s.entries = result.Entries
			s.truncated = result.Truncated
			a.sortProfessionalWorkspaceEntries()
			if selectedPath != "" {
				for i, entry := range s.ordered {
					if entry.Path == selectedPath {
						s.selected = i
						break
					}
				}
			}
			if s.viewMode == professionalWorkspaceListView && s.selected < 0 && len(s.ordered) > 0 {
				s.selected = 0
			}
			if s.viewMode == professionalWorkspaceGridView {
				s.gridRow = -1
				if s.selected >= 0 {
					s.gridRow = s.selected / max(s.gridColumns, 1)
				}
				s.list.Selected = &s.gridRow
				s.list.Choose(s.gridRow)
			} else {
				s.list.Selected = &s.selected
				s.list.Choose(s.selected)
			}
			if requestedPath != "" {
				s.list.ScrollIntoView(*s.list.Selected)
			}
			return a.workspaceTab == sectionCode && s.active
		})
	}()
}

func (a *app) ensureProfessionalWorkspaceTreeDir(relative string) {
	if !validProfessionalWorkspaceDir(relative) {
		return
	}
	s := &a.professionalWorkspace
	if s.tree.children == nil {
		s.tree.children = map[string][]professionalWorkspaceEntry{}
	}
	if _, ok := s.tree.children[relative]; ok {
		return
	}
	if s.tree.loading[relative] || s.tree.errors[relative] != "" {
		return
	}
	a.requestProfessionalWorkspaceTreeDir(relative)
}

func (a *app) requestProfessionalWorkspaceTreeDir(relative string) {
	a.requestProfessionalWorkspaceTreeDirs([]string{relative})
}

// Refresh only the expanded levels, in one worker. Keep a token per
// directory so a later navigation can supersede part of a refresh.
func (a *app) requestProfessionalWorkspaceTreeDirs(paths []string) {
	if a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	s := &a.professionalWorkspace
	if s.tree.loading == nil {
		s.tree.loading = map[string]bool{}
	}
	if s.tree.tokens == nil {
		s.tree.tokens = map[string]uint64{}
	}
	if s.tree.errors == nil {
		s.tree.errors = map[string]string{}
	}
	type read struct {
		path   string
		token  uint64
		result professionalWorkspaceDirResult
		err    error
	}
	reads := make([]read, 0, len(paths))
	for _, relative := range paths {
		if !validProfessionalWorkspaceDir(relative) {
			continue
		}
		s.tree.tokens[relative]++
		reads = append(reads, read{path: relative, token: s.tree.tokens[relative]})
		s.tree.loading[relative] = true
		delete(s.tree.errors, relative)
	}
	if len(reads) == 0 {
		return
	}

	root, generation, session := a.snapshot.Root, a.generation, a.session
	ctx := a.repositoryWork.Context()
	remote := a.location.IsRemote()
	var client remoteWorkspaceClient
	var clientErr error
	if remote {
		client, clientErr = a.remoteWorkspaceClient()
	}
	reader := professionalWorkspaceReadDir
	go func() {
		defer a.recoverBackground()
		for i := range reads {
			if ctx.Err() != nil {
				return
			}
			r := &reads[i]
			r.err = clientErr
			if clientErr == nil {
				r.result, r.err = reader(ctx, client, root, r.path, professionalWorkspaceDirLimit)
			}
		}
		a.updateChanged(func() bool {
			if generation != a.generation || root != a.snapshot.Root ||
				!sameProfessionalWorkspaceSession(a.session, session) || ctx.Err() != nil {
				return false
			}
			if s.tree.children == nil {
				s.tree.children = map[string][]professionalWorkspaceEntry{}
			}
			changed := false
			for _, r := range reads {
				if s.tree.tokens[r.path] != r.token {
					continue
				}
				changed = true
				s.tree.loading[r.path] = false
				if r.err != nil {
					s.tree.errors[r.path] = safeError(r.err)
					continue
				}
				s.tree.children[r.path] = r.result.Entries
				delete(s.tree.errors, r.path)
			}
			if !changed {
				return false
			}
			a.rebuildProfessionalWorkspaceTreeRows()
			return s.treeOpen
		})
	}()
}

func (a *app) expandProfessionalWorkspaceTreePath(relative string) {
	s := &a.professionalWorkspace
	if s.tree.expanded == nil {
		s.tree.expanded = map[string]bool{}
	}
	s.tree.expanded[""] = true
	a.ensureProfessionalWorkspaceTreeDir("")
	if relative == "" {
		return
	}
	prefix := ""
	for _, part := range strings.Split(relative, "/") {
		if part == "" {
			continue
		}
		prefix = joinCodePath(prefix, part)
		s.tree.expanded[prefix] = true
		a.ensureProfessionalWorkspaceTreeDir(prefix)
	}
}

func (a *app) rebuildProfessionalWorkspaceTreeRows() {
	s := &a.professionalWorkspace
	rows := make([]professionalWorkspaceTreeRow, 0, 64)
	rows = append(rows, professionalWorkspaceTreeRow{
		Entry: professionalWorkspaceEntry{IsDir: true},
		Root:  true, Expanded: true,
	})
	var walk func(parent string, depth int)
	walk = func(parent string, depth int) {
		if depth > 64 || len(rows) >= professionalWorkspaceTreeRowLimit {
			return
		}
		children := append([]professionalWorkspaceEntry(nil), s.tree.children[parent]...)
		sort.SliceStable(children, func(i, j int) bool {
			if children[i].IsDir != children[j].IsDir {
				return children[i].IsDir
			}
			return strings.ToLower(children[i].Name) < strings.ToLower(children[j].Name)
		})
		for _, entry := range children {
			if !s.index.visible(entry.Path) {
				continue
			}
			if len(rows) >= professionalWorkspaceTreeRowLimit {
				continue
			}
			expanded := s.tree.expanded[entry.Path]
			rows = append(rows, professionalWorkspaceTreeRow{
				Entry: entry, Depth: depth, Expanded: expanded, Loading: s.tree.loading[entry.Path],
			})
			if entry.IsDir && expanded {
				walk(entry.Path, depth+1)
			}
		}
	}
	walk("", 1)
	if s.tree.selected >= len(s.tree.rows) {
		s.tree.selected = 0
	} else if s.tree.selected > 0 {
		selected := s.tree.rows[s.tree.selected].Entry.Path
		s.tree.selected = 0
		for i, row := range rows {
			if row.Entry.Path == selected {
				s.tree.selected = i
				break
			}
		}
	}
	s.tree.rows = rows
	if s.tree.reveal != "" {
		for i, row := range rows {
			if row.Entry.Path == s.tree.reveal {
				s.tree.selected = i
				if s.tree.search.query == "" {
					s.tree.reveal = ""
					s.tree.list.ScrollIntoView(i)
				}
				break
			}
		}
	}
	s.treeRevision++
}

func (a *app) toggleProfessionalWorkspaceTreeDir(relative string) {
	search := &a.professionalWorkspace.tree.search
	if search.query != "" {
		key := fileTreeCollapseKey("workspace", relative)
		search.folded[key] = !search.folded[key]
		search.revision++
		redraw()
		return
	}
	if relative == "" {
		return
	}
	s := &a.professionalWorkspace
	if s.tree.expanded == nil {
		s.tree.expanded = map[string]bool{}
	}
	if s.tree.expanded[relative] {
		s.tree.expanded[relative] = false
	} else {
		s.tree.expanded[relative] = true
		a.ensureProfessionalWorkspaceTreeDir(relative)
	}
	a.rebuildProfessionalWorkspaceTreeRows()
	redraw()
}

func (a *app) openProfessionalWorkspaceTreeEntry(row professionalWorkspaceTreeRow) {
	a.openParityWorkspace()
	tree := &a.professionalWorkspace.tree
	tree.reveal = ""
	if !row.Root && (tree.search.query != "" || !row.Entry.IsDir) {
		tree.reveal = row.Entry.Path
		parent := path.Dir(tree.reveal)
		if parent != "." {
			a.expandProfessionalWorkspaceTreePath(parent)
		}
		a.rebuildProfessionalWorkspaceTreeRows()
	}
	if row.Root {
		a.navigateProfessionalWorkspace("")
		return
	}
	if !row.Entry.IsDir {
		if !validProfessionalWorkspaceDir(row.Entry.Path) || row.Entry.Path == "" {
			return
		}
		a.previewProfessionalWorkspaceFile(row.Entry.Path)
		parent := path.Dir(row.Entry.Path)
		if parent == "." {
			parent = ""
		}
		s := &a.professionalWorkspace
		if s.path == parent && s.loaded {
			for i, entry := range s.ordered {
				if entry.Path == row.Entry.Path {
					s.selected = i
					s.focusSelection = true
					chosen := i
					if s.viewMode == professionalWorkspaceGridView {
						chosen = i / max(s.gridColumns, 1)
						s.gridRow = chosen
						s.list.Selected = &s.gridRow
					} else {
						s.list.Selected = &s.selected
					}
					s.list.Choose(chosen)
					s.list.ScrollIntoView(chosen)
					redraw()
					return
				}
			}
		}
		a.requestProfessionalWorkspaceDirSelected(parent, false, row.Entry.Path)
		redraw()
		return
	}
	s := &a.professionalWorkspace
	if s.tree.expanded == nil {
		s.tree.expanded = map[string]bool{}
	}
	s.tree.expanded[row.Entry.Path] = true
	a.ensureProfessionalWorkspaceTreeDir(row.Entry.Path)
	a.rebuildProfessionalWorkspaceTreeRows()
	a.navigateProfessionalWorkspace(row.Entry.Path)
}

func (a *app) clearProfessionalWorkspaceTreeError(relative string) {
	if a.professionalWorkspace.tree.errors != nil {
		delete(a.professionalWorkspace.tree.errors, relative)
	}
}

func (a *app) refreshProfessionalWorkspaceTree() {
	a.loadWorkspaceIndex(true)
	a.refreshWorkspaceTreeRows()
}
func (a *app) refreshWorkspaceTreeRows() {
	s := &a.professionalWorkspace
	if !s.treeOpen || s.tree.loading[""] {
		return
	}
	if s.tree.search.query != "" {
		a.requestCodeFiles()
	}
	paths := []string{""}
	for _, row := range s.tree.rows {
		if !row.Root && row.Entry.IsDir && row.Expanded {
			paths = append(paths, row.Entry.Path)
		}
	}
	a.requestProfessionalWorkspaceTreeDirs(paths)
	a.rebuildProfessionalWorkspaceTreeRows()
	redraw()
}

// The path field must respect the same exclusions as every directory listing,
// including metadata inside nested repositories.
func validProfessionalWorkspaceDir(relative string) bool {
	if relative == "" {
		return true
	}
	if !validCodeManagedPath(relative) {
		return false
	}
	for part := range strings.SplitSeq(relative, "/") {
		if strings.EqualFold(part, ".git") || strings.EqualFold(part, ".jj") {
			return false
		}
	}
	return true
}

func normalizeProfessionalWorkspacePath(value string) (string, bool) {
	value = strings.ReplaceAll(value, "\\", "/")
	value = strings.Trim(value, "/")
	if value == "" || value == "." {
		return "", true
	}
	if !validProfessionalWorkspaceDir(value) {
		return "", false
	}
	return value, true
}

func (a *app) navigateProfessionalWorkspace(relative string) {
	if a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	normalized, ok := normalizeProfessionalWorkspacePath(relative)
	if !ok {
		a.notify("error", tr("Invalid folder path"), tr("Enter a folder inside this repository."))
		return
	}
	a.syncProfessionalWorkspaceIdentity()
	s := &a.professionalWorkspace
	s.preview = nil
	a.requestProfessionalWorkspaceDir(normalized, false)
	if s.treeOpen {
		a.expandProfessionalWorkspaceTreePath(normalized)
		a.rebuildProfessionalWorkspaceTreeRows()
	}
	redraw()
}

func (a *app) submitProfessionalWorkspacePath() {
	s := &a.professionalWorkspace
	if _, ok := normalizeProfessionalWorkspacePath(s.pathInput); ok {
		s.pathEditing = false
	}
	a.navigateProfessionalWorkspace(s.pathInput)
}

func (a *app) refreshProfessionalWorkspace() {
	if a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	a.syncProfessionalWorkspaceIdentity()
	s := &a.professionalWorkspace
	a.loadWorkspaceIndex(true)
	if s.preview != nil {
		a.previewProfessionalWorkspaceFile(s.preview.path)
	}
	a.requestProfessionalWorkspaceDir(s.path, true)
	if s.treeOpen {
		a.clearProfessionalWorkspaceTreeError(s.path)
		a.requestProfessionalWorkspaceTreeDir(s.path)
	}
	redraw()
}

func (a *app) openProfessionalWorkspaceEditor() {
	if a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	if p := a.professionalWorkspace.preview; p != nil {
		a.openProfessionalWorkspaceFile(professionalWorkspaceEntry{Path: p.path})
		return
	}
	a.professionalWorkspace.active = false
	a.setWorkspaceTab(sectionCode)
	a.ensureCodeFiles()
	redraw()
}

func (a *app) openProfessionalWorkspaceEntry(entry professionalWorkspaceEntry) {
	if entry.IsDir {
		a.navigateProfessionalWorkspace(entry.Path)
		return
	}
	a.openProfessionalWorkspaceFile(entry)
}

func (a *app) openProfessionalWorkspaceFile(entry professionalWorkspaceEntry) {
	if entry.IsDir || entry.Path == "" {
		return
	}
	a.professionalWorkspace.active = false
	a.openGitFileInBuiltInEditor(a.snapshot.Root, entry.Path)
}

func (a *app) openProfessionalWorkspaceSelected() {
	s := &a.professionalWorkspace
	if s.selected < 0 || s.selected >= len(s.ordered) {
		return
	}
	a.openProfessionalWorkspaceEntry(s.ordered[s.selected])
}

func (a *app) selectProfessionalWorkspaceEntry(index, columns int) {
	s := &a.professionalWorkspace
	if index < 0 || index >= len(s.ordered) {
		return
	}
	s.selected = index
	s.list.Focus()
	if columns > 0 {
		s.gridRow = index / columns
		s.list.Choose(s.gridRow)
	} else {
		s.list.Choose(index)
	}
	redraw()
}

func (a *app) setProfessionalWorkspaceSort(field professionalWorkspaceSort) {
	s := &a.professionalWorkspace
	if s.sort == field {
		s.descending = !s.descending
	} else {
		s.sort = field
		s.descending = false
	}
	a.sortProfessionalWorkspaceEntries()
	redraw()
}

func (a *app) setProfessionalWorkspaceViewMode(mode professionalWorkspaceViewMode) {
	s := &a.professionalWorkspace
	if s.viewMode == mode && s.preview == nil {
		return
	}
	s.preview = nil
	s.viewMode = mode
	s.focusSelection = s.selected >= 0
	s.list.Key = nil
	if mode == professionalWorkspaceGridView && s.selected < 0 {
		s.gridRow = -1
	}
	redraw()
}

func (a *app) syncProfessionalWorkspaceForView() {
	a.syncProfessionalWorkspaceIdentity()
	a.syncProfessionalWorkspaceStatusCache()
	if a.professionalWorkspace.orderDirty {
		a.sortProfessionalWorkspaceEntries()
	}
}

func (a *app) syncProfessionalWorkspaceStatusCache() {
	s := &a.professionalWorkspace
	if s.statusSnapshot == a.snapshotSeq && s.statusCount == len(a.snapshot.Files) {
		return
	}
	s.statusSnapshot = a.snapshotSeq
	s.statusCount = len(a.snapshot.Files)
	files := make(map[string]repository.File, len(a.snapshot.Files))
	dirs := make(map[string]professionalWorkspaceStatus)
	for _, file := range a.snapshot.Files {
		if file.Path == "" {
			continue
		}
		files[file.Path] = file
		status := professionalWorkspaceStatusForFile(file)
		if status == professionalWorkspaceStatusNone {
			continue
		}
		dir := path.Dir(file.Path)
		for dir != "." && dir != "/" && dir != "" {
			if status > dirs[dir] {
				dirs[dir] = status
			}
			dir = path.Dir(dir)
		}
	}
	s.statusFiles = files
	s.statusDirs = dirs
	s.orderDirty = true
}

func professionalWorkspaceStatusForFile(file repository.File) professionalWorkspaceStatus {
	switch {
	case file.HasMergeConflicts || file.JJConflict:
		return professionalWorkspaceStatusConflict
	case file.Status == "??" || (!file.Tracked && file.Added):
		return professionalWorkspaceStatusUntracked
	case file.Added || strings.Contains(file.Status, "A"):
		return professionalWorkspaceStatusAdded
	case file.Deleted || strings.Contains(file.Status, "D"):
		return professionalWorkspaceStatusDeleted
	case file.Staged || file.Unstaged || strings.TrimSpace(file.Status) != "":
		return professionalWorkspaceStatusModified
	}
	return professionalWorkspaceStatusNone
}

func professionalWorkspaceStatusColor(theme *ui.Theme, status professionalWorkspaceStatus) st.Color {
	switch status {
	case professionalWorkspaceStatusConflict, professionalWorkspaceStatusDeleted:
		return theme.Danger
	case professionalWorkspaceStatusAdded:
		return theme.Success
	case professionalWorkspaceStatusModified, professionalWorkspaceStatusUntracked:
		return theme.Warning
	}
	return theme.TextMuted
}

func (a *app) professionalWorkspaceStatusFor(entry professionalWorkspaceEntry) professionalWorkspaceStatus {
	s := &a.professionalWorkspace
	if entry.IsDir {
		return s.statusDirs[entry.Path]
	}
	if file, ok := s.statusFiles[entry.Path]; ok {
		return professionalWorkspaceStatusForFile(file)
	}
	return professionalWorkspaceStatusNone
}

func (a *app) sortProfessionalWorkspaceEntries() {
	s := &a.professionalWorkspace
	a.syncProfessionalWorkspaceStatusCache()
	selectedPath := ""
	if s.selected >= 0 && s.selected < len(s.ordered) {
		selectedPath = s.ordered[s.selected].Path
	}
	ordered := make([]professionalWorkspaceEntry, 0, len(s.entries))
	for _, entry := range s.entries {
		if !s.index.visible(entry.Path) {
			continue
		}
		entry.Status = a.professionalWorkspaceStatusFor(entry)
		ordered = append(ordered, entry)
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		left, right := ordered[i], ordered[j]
		if left.IsDir != right.IsDir {
			return left.IsDir
		}
		cmp := 0
		switch s.sort {
		case professionalWorkspaceSortSize:
			if left.Size < right.Size {
				cmp = -1
			} else if left.Size > right.Size {
				cmp = 1
			} else {
				cmp = strings.Compare(strings.ToLower(left.Name), strings.ToLower(right.Name))
			}
		case professionalWorkspaceSortStatus:
			if left.Status < right.Status {
				cmp = -1
			} else if left.Status > right.Status {
				cmp = 1
			} else {
				cmp = strings.Compare(strings.ToLower(left.Name), strings.ToLower(right.Name))
			}
		default:
			cmp = strings.Compare(strings.ToLower(left.Name), strings.ToLower(right.Name))
		}
		if s.descending {
			cmp = -cmp
		}
		return cmp < 0
	})
	s.ordered = ordered
	s.orderDirty = false
	s.selected = -1
	if selectedPath != "" {
		for i, entry := range ordered {
			if entry.Path == selectedPath {
				s.selected = i
				break
			}
		}
	}
	if s.viewMode == professionalWorkspaceListView && s.selected < 0 && len(ordered) > 0 {
		s.selected = 0
	}
}

func (a *app) professionalWorkspaceRootName() string {
	root := a.snapshot.Root
	if root == "" {
		return ""
	}
	if a.location.IsRemote() {
		name := path.Base(strings.TrimSuffix(root, "/"))
		if name == "." || name == "/" || name == "" {
			return root
		}
		return name
	}
	name := filepath.Base(filepath.Clean(root))
	if name == "." || name == string(filepath.Separator) || name == "" {
		return root
	}
	return name
}

func professionalWorkspaceSize(entry professionalWorkspaceEntry) string {
	if entry.IsDir || entry.Size < 0 {
		return ""
	}
	size := float64(entry.Size)
	switch {
	case entry.Size < 1024:
		return fmt.Sprintf("%d B", entry.Size)
	case entry.Size < 1024*1024:
		return fmt.Sprintf("%.1f KB", size/1024)
	case entry.Size < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", size/(1024*1024))
	default:
		return fmt.Sprintf("%.1f GB", size/(1024*1024*1024))
	}
}

func professionalWorkspaceNameColumnStyle() st.Attr {
	return st.Of(st.Grow(1), st.Basis(0), st.MinWidth(96))
}

func professionalWorkspaceSizeColumnStyle() st.Attr {
	return st.Of(st.Width(100), st.MinWidth(64), st.Shrink(1))
}

func professionalWorkspaceLockColumnStyle() st.Attr {
	return st.Of(st.Width(120), st.MinWidth(64), st.Shrink(1))
}

func professionalWorkspaceStatusColumnStyle() st.Attr {
	return st.Of(st.Width(120), st.MinWidth(84), st.Shrink(1))
}

func (a *app) professionalWorkspaceEntryMenu(m *ui.Menu, entry professionalWorkspaceEntry, services uiServices) {
	if entry.Path == "" {
		return
	}
	item := fileTreeRow{path: entry.Path, name: entry.Name}
	directory := entry.Path
	if entry.IsDir {
		item.source = -1
		m.Item(tr("Open folder")).OnClick(a.on(func() { a.navigateProfessionalWorkspace(entry.Path) }))
	} else {
		directory = path.Dir(entry.Path)
		if directory == "." {
			directory = ""
		}
		a.professionalWorkspacePendingItem(m, entry.Path)
		a.professionalWorkspaceDiscardItem(m, entry.Path)
		file, found := a.professionalSnapshotFile(entry.Path)
		if !found {
			// The change snapshot omits clean files. The repository verifies
			// index membership again before changing any tracking rule.
			file = repository.File{Path: entry.Path, Tracked: true}
		}
		a.professionalTrackingMenu(m, file, true)
		m.Item(tr("View File History")).Trailing("hh").OnClick(a.on(func() { a.openFileHistory(entry.Path) }))
		m.Item(tr("Blame")).OnClick(a.on(func() { a.openGitFileBlameInBuiltInEditor(a.snapshot.Root, entry.Path) }))
		m.Separator()
	}
	a.professionalWorkspaceCreateItems(m, directory, !entry.IsDir)
	if entry.IsDir {
		a.workspaceSubmoduleAction(m, entry.Path)
	}
	m.Item(tr("Rename")).Disabled(a.code.fileOperationBusy).OnClick(a.on(func() { a.openCodeFileForm(codeFileFormRename, directory, entry.Path) }))
	m.Item(tr("Delete")).Disabled(a.code.fileOperationBusy).OnClick(a.on(func() { a.confirmCodeDelete(item) }))
	m.Separator()
	m.Item(tr("Show in file manager")).Disabled(a.location.IsRemote()).OnClick(a.on(func() { a.openCodeItemInExplorer(item) }))
	if !entry.IsDir {
		m.Item(tr("Open in built-in editor")).OnClick(a.on(func() { a.openProfessionalWorkspaceFile(entry) }))
		a.openInExternalEditorMenu(m, entry.Path, 0)
	}
	m.Separator()
	a.codeCopyPathItems(m, entry.Path, services)
	m.Separator()
	m.Item(tr("Refresh")).OnClick(a.on(a.refreshProfessionalWorkspace))
}

func (a *app) professionalWorkspaceView() {
	a.syncProfessionalWorkspaceForView()
	a.loadWorkspaceIndex(false)
	a.ensureProfessionalWorkspaceLoaded()
	// The workspace stays mounted across Git refreshes. Update existing rows
	// without starting another directory read or disturbing the path field.
	ui.Watch(live(func() uint64 { return a.snapshotSeq }), func(_, _ uint64) {
		s := &a.professionalWorkspace
		if !s.active || !s.loaded || s.statusSnapshot == a.snapshotSeq {
			return
		}
		a.syncProfessionalWorkspaceStatusCache()
		a.loadWorkspaceIndex(true)
		for _, entry := range s.ordered {
			if entry.Status != a.professionalWorkspaceStatusFor(entry) {
				a.sortProfessionalWorkspaceEntries()
				if s.viewMode == professionalWorkspaceGridView && s.selected >= 0 {
					s.gridRow = s.selected / max(s.gridColumns, 1)
				}
				redraw()
				return
			}
		}
		s.orderDirty = false
	})
	ui.Column().Style(st.Grow(1), st.Width(st.Fill), st.Height(st.Fill), st.MinWidth(0), st.MinHeight(0),
		st.Padding(professionalWorkspaceTopInset, 20, 10, 20)).Children(a.professionalWorkspaceMain)
}

func (a *app) ensureProfessionalWorkspaceLoaded() {
	s := &a.professionalWorkspace
	if a.state != stateReady || !s.active || s.loaded || s.loading {
		return
	}
	a.requestProfessionalWorkspaceDir(s.path, false)
}

func (a *app) professionalWorkspaceMain() {
	host := ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.MinWidth(0), st.MinHeight(0))
	size := host.Size()
	ui.Watch(func() float32 { return size.Get().Width }, func(width, _ float32) {
		if width > 0 && a.professionalWorkspace.tableWidth != width {
			a.professionalWorkspace.tableWidth = width
			redraw()
		}
	})
	host.Children(func() {
		a.professionalWorkspacePathBar()
		ui.Show(liveBool(func() bool { return a.professionalWorkspace.preview != nil }), a.professionalWorkspacePreview, func() {
			ui.Show(live(func() bool { return a.professionalWorkspace.viewMode == professionalWorkspaceListView }), func() {
				a.professionalWorkspaceTableHeader()
				ui.Show(liveBool(a.professionalWorkspaceCompactColumns), func() {
					ui.Box().Style(st.Width(st.Fill), st.Height(20), st.NoShrink(true))
				})
			})
			ui.Show(liveBool(func() bool { return a.professionalWorkspace.truncated }), func() {
				ui.Text(trf("Showing the first %d entries in this folder", professionalWorkspaceDirLimit)).
					Style(smallText(1), st.TextColor(st.Palette.Warning), st.Padding(2, 8))
			})
			a.professionalWorkspaceBody()
		})
	})
}

func (a *app) professionalWorkspacePathBar() {
	host := ui.Column().Style(st.Width(st.Fill), st.MinWidth(0), st.NoShrink(true))
	size := host.Size()
	host.Children(func() {
		ui.DynamicOn(func() bool { width := size.Get().Width; return width > 0 && width < 600 }, func(compact bool) {
			row := func(width st.Attr, children func()) {
				ui.Row().Role(ui.RoleRegion).Label(tr("Workspace path bar")).Style(width, st.MinWidth(0), st.Height(professionalWorkspacePathBarHeight), st.MinHeight(professionalWorkspacePathBarHeight),
					st.Align(st.Center), st.Gap(8), st.Padding(0, 8), st.Background(st.Palette.Surface),
					st.BorderWidth(1), st.BorderColor(st.Palette.Border), cornerRadius(4)).Children(children)
			}
			if compact {
				ui.Column().Style(st.Width(st.Fill), st.MinWidth(0), st.Gap(4)).Children(func() {
					row(st.Width(st.Fill), a.professionalWorkspacePathFields)
					ui.Row().Style(st.Width(st.Fill), st.Height(professionalWorkspacePathBarHeight), st.Align(st.Center), st.Gap(8)).Children(func() {
						ui.Spacer()
						a.professionalWorkspacePathActions()
						a.professionalWorkspaceViewActions()
					})
				})
				return
			}
			ui.Row().Style(st.Width(st.Fill), st.MinWidth(0), st.Align(st.Center), st.Gap(8)).Children(func() {
				row(st.Of(st.Grow(1), st.Basis(0)), func() { a.professionalWorkspacePathFields(); a.professionalWorkspacePathActions() })
				a.professionalWorkspaceViewActions()
			})
		})
	})
}

func (a *app) professionalWorkspacePathFields() {
	s := &a.professionalWorkspace
	ui.DynamicOn(liveBool(func() bool { return s.treeOpen }), func(open bool) {
		label := "Show directory tree"
		if open {
			label = "Hide directory tree"
		}
		// The path label doubles as the tree toggle so that the first
		// breadcrumb starts in the same column with or without a tree.
		button := navButtonBase().Label(tr(label)).Tooltip(tr(label)).Checked(open)
		button.Style(st.MinWidth(42), st.Height(30), st.NoShrink(true), st.Padding(0, 8),
			st.Align(st.Center), st.Justify(st.Center), st.Hover(st.Background(st.Palette.SurfaceHover)))
		button.OnClick(handler(a.toggleParityDirectory))
		button.Children(func() {
			ui.Text(tr("Path")).Style(smallText(1), st.LineHeight(1.5), st.SingleLine(true), st.TextColor(st.Palette.TextMuted))
			ui.Box().Style(st.Position(st.Absolute), st.Right(0), st.Width(1), st.Height(18), st.Background(st.Palette.Border))
		})
	})
	ui.Show(liveBool(func() bool { return s.pathEditing }), func() {
		field := textInput(bind(&s.pathInput))
		field.Placeholder(tr("Enter a folder path"))
		field.OnSubmit(handler(a.submitProfessionalWorkspacePath))
		field.OnTextKey(safeEventBool(func(event ui.TextKey) bool {
			if event.Key == ui.KeyEscape && event.Mods == 0 {
				handler(func() { s.pathEditing = false; s.pathInput = s.path })()
				return true
			}
			return false
		}))
		recordedField(field.Element).Label(tr("Path")).AutoFocus().Style(st.Grow(1), st.MinWidth(70), st.Height(28))
	}, func() {
		a.professionalWorkspaceBreadcrumbs()
		flatIconButton("Edit path", "Edit path", editIcon, 13, 3, nil, func() {
			s.pathInput = s.path
			s.pathEditing = true
		}).Style(st.Width(24), st.Height(24), st.NoShrink(true))
	})
}

func (a *app) professionalWorkspacePathActions() {
	s := &a.professionalWorkspace
	flatIconButton("Refresh", "Refresh", refreshIcon, 14, 4,
		func() bool { return s.loading }, a.refreshProfessionalWorkspace).
		Style(st.Width(40), st.Height(30), st.NoShrink(true))
	editor := navButtonBase().Label(tr("Editor")).Tooltip(tr("Open in editor"))
	editor.Style(st.Height(30), st.Padding(0, 8), st.NoShrink(true), st.Align(st.Center), st.Justify(st.Center),
		st.Gap(4), st.Hover(st.Background(st.Palette.SurfaceHover)))
	editor.OnClick(handler(a.openProfessionalWorkspaceEditor))
	editor.Children(func() {
		ui.Icon(fileCodeIcon).Style(st.FontSize(13), st.TextColor(st.Palette.Text))
		ui.Text(tr("Editor")).Style(st.SingleLine(true))
	})
}

func (a *app) professionalWorkspaceViewActions() {
	s := &a.professionalWorkspace
	ui.Row().Style(st.Align(st.Center), st.Gap(8), st.NoShrink(true)).Children(func() {
		flatToggleIconButton("Grid view", "Grid view", heatGridIcon, 14, 4,
			func() bool { return s.preview == nil && s.viewMode == professionalWorkspaceGridView },
			func() { a.setProfessionalWorkspaceViewMode(professionalWorkspaceGridView) }).
			Style(st.Width(40), st.Height(30), st.NoShrink(true))
		flatToggleIconButton("List view", "List view", contributorListIcon, 14, 4,
			func() bool { return s.preview == nil && s.viewMode == professionalWorkspaceListView },
			func() { a.setProfessionalWorkspaceViewMode(professionalWorkspaceListView) }).
			Style(st.Width(40), st.Height(30), st.NoShrink(true))
	})
}

func (a *app) professionalWorkspaceBreadcrumbs() {
	s := &a.professionalWorkspace
	root := a.professionalWorkspaceRootName()
	if root == "" {
		root = tr("Workspace")
	}
	type crumb struct{ name, path string }
	type layout struct {
		path string
		room int
	}
	// Leave room for both end points, the collapsed parents and the chevron.
	host := ui.Row().Style(st.Grow(1), st.Basis(0), st.MinWidth(112), st.Padding(0, 0, 0, 2), st.Align(st.Center), st.Gap(2), st.Overflow(st.Clip))
	size := host.Size()
	host.Children(func() {
		ui.DynamicOn(live(func() layout { return layout{s.path, max(2, int(size.Get().Width/100))} }), func(current layout) {
			crumbs := []crumb{{root, ""}}
			prefix := ""
			for _, part := range strings.Split(current.path, "/") {
				if part == "" {
					continue
				}
				prefix = joinCodePath(prefix, part)
				crumbs = append(crumbs, crumb{part, prefix})
			}
			for i, item := range crumbs {
				if i > 0 && i <= len(crumbs)-current.room {
					if i == 1 {
						headerMoreButton(func(menu *ui.Menu) {
							for _, parent := range crumbs[1 : len(crumbs)-current.room+1] {
								menu.Item(parent.path).OnClick(a.on(func() { a.navigateProfessionalWorkspace(parent.path) }))
							}
						})
					}
					continue
				}
				if i > 0 {
					ui.Icon(chevronRightIcon).Style(st.FontSize(10), st.TextColor(st.Palette.TextMuted), st.NoShrink(true))
				}
				tip := item.path
				if i == 0 {
					tip = root
				}
				button := navButtonBase().Label(item.name).Tooltip(tip)
				button.Style(st.Height(24), st.MinWidth(32), st.Shrink(1), st.Padding(0, 4), smallText(1), st.LineHeight(1.5), st.Align(st.Center), st.Justify(st.Center), st.Hover(st.Background(st.Palette.SurfaceHover)))
				button.OnClick(handler(func() {
					if item.path == s.path && s.preview == nil {
						s.pathInput = s.path
						s.pathEditing = true
					} else {
						a.navigateProfessionalWorkspace(item.path)
					}
				}))
				button.Children(func() { ui.Text(item.name).Style(st.MinWidth(0), st.SingleLine(true), st.Ellipsis("…")) })
			}
		})
	})
}

// At 1024px and below even an open tree leaves the name and size useful.
func (a *app) professionalWorkspaceCompactColumns() bool {
	width := a.professionalWorkspace.tableWidth
	return width > 0 && width < 950
}

func (a *app) professionalWorkspaceShowLockColumn() bool {
	s := &a.professionalWorkspace
	if !a.professionalWorkspaceCompactColumns() {
		return true
	}
	for _, entry := range s.ordered {
		if entry.Lock != "" {
			return true
		}
	}
	return false
}

func (a *app) professionalWorkspaceShowStatusColumn() bool {
	s := &a.professionalWorkspace
	if !a.professionalWorkspaceCompactColumns() {
		return true
	}
	for _, entry := range s.ordered {
		if entry.Status != professionalWorkspaceStatusNone {
			return true
		}
	}
	return false
}

func (a *app) professionalWorkspaceTableHeader() {
	ui.Row().Style(st.Width(st.Fill), st.Height(professionalWorkspaceTableHeader), st.MinHeight(professionalWorkspaceTableHeader),
		st.Align(st.Stretch), st.BorderWidth(0, 0, 1, 0), st.BorderColor(st.Palette.Border)).Children(func() {
		a.professionalWorkspaceHeaderCell("Name", professionalWorkspaceNameColumnStyle(), professionalWorkspaceSortName, true)
		a.professionalWorkspaceHeaderCell("Size", professionalWorkspaceSizeColumnStyle(), professionalWorkspaceSortSize, true)
		ui.Show(liveBool(a.professionalWorkspaceShowLockColumn), func() {
			a.professionalWorkspaceHeaderCell("Locked by", professionalWorkspaceLockColumnStyle(), professionalWorkspaceSortName, false)
		})
		ui.Show(liveBool(a.professionalWorkspaceShowStatusColumn), func() {
			ui.Show(liveBool(a.professionalWorkspaceCompactColumns), func() {
				button := navButtonBase().Label(tr("Status")).Tooltip(tr("Status"))
				button.Style(st.Width(32), st.Height(professionalWorkspaceTableHeader), st.NoShrink(true), st.Align(st.Center), st.Justify(st.Center), st.Hover(st.Background(st.Palette.SurfaceHover)))
				button.OnClick(handler(func() { a.setProfessionalWorkspaceSort(professionalWorkspaceSortStatus) }))
				button.Children(func() {
					ui.Icon(live(func() *ui.SVG {
						if a.professionalWorkspace.sort == professionalWorkspaceSortStatus && a.professionalWorkspace.descending {
							return sortDescendingIcon
						}
						return sortAscendingIcon
					})).Style(st.FontSize(11), restyled(func(t *ui.Theme) st.Attr {
						if a.professionalWorkspace.sort == professionalWorkspaceSortStatus {
							return st.TextColor(t.Accent)
						}
						return st.TextColor(t.TextMuted)
					}))
				})
			}, func() {
				a.professionalWorkspaceHeaderCell("Status", professionalWorkspaceStatusColumnStyle(), professionalWorkspaceSortStatus, true)
			})
		})
	})
}

func (a *app) professionalWorkspaceHeaderCell(label string, width st.Attr, field professionalWorkspaceSort, sortable bool) {
	if !sortable {
		ui.Row().Style(width, st.Height(professionalWorkspaceTableHeader), st.Padding(0, 12), st.Align(st.Center)).Children(func() {
			ui.Text(tr(label)).Style(st.SingleLine(true), st.Ellipsis("…"), st.Grow(1), st.MinWidth(0), smallText(1), st.TextColor(st.Palette.TextMuted))
		})
		return
	}
	cell := navButtonBase().Label(tr(label)).Tooltip(tr(label))
	cell.Style(width, st.Height(professionalWorkspaceTableHeader), st.Padding(0, 12), st.Align(st.Center),
		st.NoShrink(false), st.Hover(st.Background(st.Palette.SurfaceHover)))
	cell.OnClick(handler(func() { a.setProfessionalWorkspaceSort(field) }))
	cell.Children(func() {
		ui.Row().Style(st.Width(st.Fill), st.Align(st.Center), st.Gap(4), st.MinWidth(0)).Children(func() {
			ui.Text(tr(label)).Style(st.SingleLine(true), st.Ellipsis("…"), st.Grow(1), st.MinWidth(0), smallText(1), st.TextColor(st.Palette.TextMuted))
			ui.Show(liveBool(func() bool { return a.professionalWorkspace.sort == field }), func() {
				ui.Icon(live(func() *ui.SVG {
					if a.professionalWorkspace.descending {
						return sortDescendingIcon
					}
					return sortAscendingIcon
				})).Style(st.FontSize(11), st.TextColor(st.Palette.Accent), st.NoShrink(true))
			})
		})
	})
}

func (a *app) professionalWorkspaceBody() {
	s := &a.professionalWorkspace
	type bodyState struct {
		loading bool
		err     string
		empty   bool
		grid    bool
	}
	ui.DynamicOn(live(func() bodyState {
		return bodyState{
			loading: s.loading && len(s.ordered) == 0,
			err:     s.err,
			empty:   !s.loading && s.err == "" && len(s.ordered) == 0,
			grid:    s.viewMode == professionalWorkspaceGridView,
		}
	}), func(state bodyState) {
		switch {
		case state.loading:
			loadingPane("Loading files", "Loading files…")
		case state.err != "":
			ui.Column().Style(st.Grow(1), st.Align(st.Center), st.Justify(st.Center), st.Gap(8), st.Padding(8)).Children(func() {
				ui.Text(tr("The file list could not be read.")).Style(st.FontWeight(st.Bold), st.TextAlign(st.Center))
				ui.Text(state.err).Style(st.TextColor(st.Palette.Danger), st.TextAlign(st.Center))
				navButton(tr("Try again")).OnClick(handler(a.refreshProfessionalWorkspace))
			})
		case state.empty:
			listSearchEmpty("This folder is empty")
		case state.grid:
			a.professionalWorkspaceGrid()
		default:
			a.professionalWorkspaceList()
		}
	})
}

// File rows can leave focus on their container. Match both keystrokes
// against the selected path, even when the list itself has lost focus.
func (a *app) workspaceHistoryKey() {
	s := &a.professionalWorkspace
	if a.textFocused() || !s.active || a.workspaceTab != sectionCode || s.pathEditing || a.editorOnlyWorkspace() {
		s.historyKeyPath = ""
		return
	}
	path := ""
	switch {
	case s.preview != nil:
		path = s.preview.path
	case s.treeFocused && s.tree.selected >= 0 && s.tree.selected < len(s.tree.rows):
		if file := s.tree.rows[s.tree.selected].Entry; !file.IsDir {
			path = file.Path
		}
	case s.selected >= 0 && s.selected < len(s.ordered):
		if file := s.ordered[s.selected]; !file.IsDir {
			path = file.Path
		}
	}
	if path == "" || path != s.historyKeyPath || time.Since(s.historyKeyTime) > time.Second {
		s.historyKeyPath, s.historyKeyTime = path, time.Now()
		return
	}
	s.historyKeyPath = ""
	a.openFileHistory(path)
}

func (a *app) professionalWorkspaceList() {
	s := &a.professionalWorkspace
	services := currentServices()
	s.list.Selected = &s.selected
	s.list.RowHighlighted = nil
	s.list.Key = nil
	s.list.KeepPlace = true
	s.list.Chosen = func(index int) { s.selected = index }
	s.list.Label = func(index int) string {
		if index < 0 || index >= len(s.ordered) {
			return ""
		}
		return s.ordered[index].Path
	}
	list := appList(&s.list,
		func() []professionalWorkspaceEntry { return s.ordered },
		professionalWorkspaceEntry.key,
		func(item professionalWorkspaceEntry, row ui.ListRow) {
			a.professionalWorkspaceListRow(item, row, services)
		})
	list.RowHeight(professionalWorkspaceListRowHeight)
	list.Label(tr("Workspace files")).Style(st.Grow(1), st.Width(st.Fill), st.MinHeight(0), st.Gap(0))
	list.OnFocus(safeEvent(func(focused bool) { s.listFocused = focused; s.historyKeyPath = ""; redraw() }))
	if s.focusSelection && s.selected >= 0 {
		s.list.ScrollIntoView(s.selected)
		s.focusSelection = false
	}
	list.OnActivate(safeEvent(func(entry professionalWorkspaceEntry) {
		handler(func() { a.openProfessionalWorkspaceEntry(entry) })()
	}))
}

// Match the slot used by fileTypeMark so switching between file and folder
// rows never moves the name column. The selected row already has an accent fill.
func professionalWorkspaceFolderMark(selected func() bool, open bool) {
	icon := folderIcon
	if open {
		icon = folderOpenIcon
	}
	ui.Box().Style(st.Width(18), st.Height(14), st.Align(st.Center), st.Justify(st.Center), st.NoShrink(true)).Children(func() {
		ui.Icon(icon).Style(st.FontSize(14), st.Dynamic(func() st.Attr {
			if selected() {
				return st.TextColor(st.Palette.AccentText)
			}
			return st.TextColor(st.Palette.Accent)
		}))
	})
}

func (a *app) professionalWorkspaceListRow(item professionalWorkspaceEntry, row ui.ListRow, services uiServices) {
	active := func() bool { trackUI(); return row.Selected() && a.professionalWorkspace.listFocused }
	row.Element().Style(st.Height(professionalWorkspaceListRowHeight), st.MinHeight(professionalWorkspaceListRowHeight), st.Width(st.Fill), st.BorderWidth(0, 0, 1, 0), st.BorderColor(st.Palette.Border),
		restyled(func(t *ui.Theme) st.Attr {
			if row.Selected() && !a.professionalWorkspace.listFocused {
				return st.Of(st.Background(t.SurfaceHover), st.TextColor(t.Text), st.Hover(st.Background(t.SurfaceHover)))
			}
			return st.Of()
		}))
	row.Element().OnClick(handler(func() { a.selectProfessionalWorkspaceEntry(row.Index(), 0) }))
	row.Element().ObserveInput(safeEvent(func(event ui.InputEvent) {
		if event.Kind == ui.InputPointerDown && event.Button == 1 {
			handler(func() { a.selectProfessionalWorkspaceEntry(row.Index(), 0) })()
		}
		if event.Kind == ui.InputPointerDown && event.Button == 0 && event.Clicks == 2 {
			handler(func() { a.openProfessionalWorkspaceEntry(item) })()
		}
	}))
	row.Element().PopoverMenu(safeEvent(func(m *ui.Menu) {
		handler(func() { a.selectProfessionalWorkspaceEntry(row.Index(), 0) })()
		a.professionalWorkspaceEntryMenu(m, item, services)
	}))
	// Keep the same four tracks and cell insets as the header at every width.
	ui.Row().Style(st.Width(st.Fill), st.Height(professionalWorkspaceListRowHeight), smallText(1), st.LineHeight(1.5), st.Align(st.Center)).Children(func() {
		ui.Row().Style(professionalWorkspaceNameColumnStyle(), st.Align(st.Center), st.Padding(0, 12), st.Gap(3)).Children(func() {
			if item.IsDir {
				professionalWorkspaceFolderMark(active, false)
			} else {
				fileTypeMark(item.Path, 14, active)
			}
			ui.Text(item.Name).Style(st.Grow(1), st.MinWidth(0), st.SingleLine(true), st.Ellipsis("…")).Tooltip(item.Path)
		})
		ui.Text(professionalWorkspaceSize(item)).Style(professionalWorkspaceSizeColumnStyle(), st.Padding(0, 12),
			st.SingleLine(true), st.Dynamic(func() st.Attr {
				trackUI()
				if active() {
					return st.TextColor(st.Palette.AccentText)
				}
				return st.TextColor(st.Palette.TextMuted)
			}))
		ui.Show(liveBool(a.professionalWorkspaceShowLockColumn), func() {
			ui.Text(item.Lock).Tooltip(item.Lock).Style(professionalWorkspaceLockColumnStyle(), st.Padding(0, 12), st.SingleLine(true), st.Ellipsis("…"), st.Dynamic(func() st.Attr {
				trackUI()
				if active() {
					return st.TextColor(st.Palette.AccentText)
				}
				return st.TextColor(st.Palette.TextMuted)
			}))
		})
		ui.Show(liveBool(a.professionalWorkspaceShowStatusColumn), func() {
			status := tr(item.Status.label())
			ui.Show(liveBool(a.professionalWorkspaceCompactColumns), func() {
				ui.Box().Style(st.Width(32), st.Height(professionalWorkspaceListRowHeight), st.NoShrink(true), st.Align(st.Center), st.Justify(st.Center)).Children(func() {
					if item.Status != professionalWorkspaceStatusNone {
						ui.Box().Label(status).Tooltip(status).Style(st.Width(8), st.Height(8), cornerRadius(4),
							restyled(func(t *ui.Theme) st.Attr {
								if active() {
									return st.Background(t.AccentText)
								}
								return st.Background(professionalWorkspaceStatusColor(t, item.Status))
							}))
					}
				})
			}, func() {
				ui.Text(status).Tooltip(status).Style(professionalWorkspaceStatusColumnStyle(), st.Padding(0, 12), st.SingleLine(true), st.Ellipsis("…"),
					restyled(func(t *ui.Theme) st.Attr {
						if active() {
							return st.TextColor(t.AccentText)
						}
						return st.TextColor(professionalWorkspaceStatusColor(t, item.Status))
					}))
			})
		})
	})
}

type professionalWorkspaceGridRow struct {
	Start   int
	Entries []professionalWorkspaceEntry
}

// Rows paint their status at creation. A change to any card in a grid row
// must invalidate it, even when the first path has not moved.
type professionalWorkspaceEntryKey struct {
	Path   string
	Status professionalWorkspaceStatus
}

func (entry professionalWorkspaceEntry) key() professionalWorkspaceEntryKey {
	return professionalWorkspaceEntryKey{entry.Path, entry.Status}
}

type professionalWorkspaceGridKey struct {
	Start int
	Cards [professionalWorkspaceGridMaxColumns]professionalWorkspaceEntryKey
}

func professionalWorkspaceGridRows(entries []professionalWorkspaceEntry, columns int) []professionalWorkspaceGridRow {
	if columns < 1 {
		columns = 1
	}
	rows := make([]professionalWorkspaceGridRow, 0, (len(entries)+columns-1)/columns)
	for start := 0; start < len(entries); start += columns {
		end := min(start+columns, len(entries))
		rows = append(rows, professionalWorkspaceGridRow{Start: start, Entries: entries[start:end]})
	}
	return rows
}

func (a *app) professionalWorkspaceGrid() {
	s := &a.professionalWorkspace
	services := currentServices()
	host := ui.Column().Style(st.Grow(1), st.Width(st.Fill), st.MinHeight(0), st.MinWidth(0))
	size := host.Size()
	host.Children(func() {
		ui.DynamicOn(live(func() int {
			width := size.Get().Width
			if width <= 0 {
				width = 900
			}
			columns := int(width / (professionalWorkspaceGridCardWidth + professionalWorkspaceGridGap))
			return max(1, min(columns, professionalWorkspaceGridMaxColumns))
		}), func(columns int) {
			if s.gridColumns != columns && s.selected >= 0 {
				s.focusSelection = true
			}
			s.gridColumns = columns
			if s.selected >= 0 {
				s.gridRow = s.selected / columns
			}
			s.list.Selected = &s.gridRow
			s.list.Label = nil
			s.list.RowHighlighted = func(int) bool { return false }
			s.list.Key = nil
			s.list.KeepPlace = true
			s.list.Chosen = func(row int) {
				if row < 0 {
					return
				}
				index := row * columns
				if index >= 0 && index < len(s.ordered) {
					s.selected = index
				}
			}
			list := appList(&s.list,
				func() []professionalWorkspaceGridRow { return professionalWorkspaceGridRows(s.ordered, columns) },
				func(row professionalWorkspaceGridRow) professionalWorkspaceGridKey {
					key := professionalWorkspaceGridKey{Start: row.Start}
					for i, entry := range row.Entries {
						key.Cards[i] = entry.key()
					}
					return key
				},
				func(row professionalWorkspaceGridRow, listed ui.ListRow) {
					a.professionalWorkspaceGridRow(row, listed, columns, services)
				})
			// ScrollIntoView uses the estimated top of an unmounted row. A
			// text-line estimate can put a distant grid row inside the viewport.
			list.RowHeight(professionalWorkspaceGridRowHeight)
			list.Label(tr("Workspace files")).Style(st.Grow(1), st.Width(st.Fill), st.MinHeight(0), st.Gap(0))
			list.SelectionColor(st.Transparent)
			if s.focusSelection && s.selected >= 0 {
				list.ScrollTo(s.gridRow, st.Center)
				s.focusSelection = false
			}
			// Shrinking the viewport need not change the column count, so
			// the grid above is not necessarily rebuilt on a resize.
			ui.Watch(func() float32 { return size.Get().Height }, func(height, previous float32) {
				if height > 0 && height < previous && s.selected >= 0 && s.selected < len(s.ordered) {
					list.ScrollTo(s.selected/columns, 0)
				}
			})
			list.OnFocus(safeEvent(func(focused bool) { s.listFocused = focused; s.historyKeyPath = ""; redraw() }))
			list.OnActivate(safeEvent(func(row professionalWorkspaceGridRow) {
				handler(func() {
					if s.selected >= 0 && s.selected < len(s.ordered) {
						a.openProfessionalWorkspaceEntry(s.ordered[s.selected])
						return
					}
					if len(row.Entries) > 0 {
						a.openProfessionalWorkspaceEntry(row.Entries[0])
					}
				})()
			}))
		})
	})
}

func (a *app) professionalWorkspaceGridRow(row professionalWorkspaceGridRow, listed ui.ListRow, columns int, services uiServices) {
	listed.Element().Style(st.Height(professionalWorkspaceGridRowHeight), st.MinHeight(professionalWorkspaceGridRowHeight), st.Width(st.Fill))
	ui.Row().Style(st.Width(st.Fill), st.Align(st.Start), st.Padding(0, professionalWorkspaceGridGap/2), st.Gap(professionalWorkspaceGridGap)).Children(func() {
		for i, entry := range row.Entries {
			a.professionalWorkspaceGridCard(entry, row.Start+i, columns, services)
		}
	})
}

func (a *app) professionalWorkspaceGridCard(entry professionalWorkspaceEntry, index, columns int, services uiServices) {
	s := &a.professionalWorkspace
	selected := func() bool { return s.selected == index }
	card := ui.ButtonBase().Label(entry.Name).Tooltip(entry.Path)
	card.Style(st.Width(professionalWorkspaceGridCardWidth), st.Height(professionalWorkspaceGridCardHeight), st.NoShrink(true),
		st.Padding(0), st.Align(st.Center), st.Justify(st.Center), st.BorderWidth(1),
		st.BorderColor(st.Transparent), cornerRadius(4), st.Background(st.Transparent),
		st.Hover(st.Background(st.Palette.SurfaceHover)), st.Dynamic(func() st.Attr {
			trackUI()
			if selected() {
				return st.Of(st.Background(st.Palette.Accent.Alpha(0.16)), st.BorderColor(st.Palette.Accent))
			}
			return st.Attr{}
		}))
	card.OnClick(handler(func() { a.selectProfessionalWorkspaceEntry(index, columns) }))
	card.ObserveInput(safeEvent(func(event ui.InputEvent) {
		if event.Kind == ui.InputPointerDown && event.Button == 1 {
			handler(func() { a.selectProfessionalWorkspaceEntry(index, columns) })()
		}
		if event.Kind == ui.InputPointerDown && event.Button == 0 && event.Clicks == 2 {
			handler(func() { a.openProfessionalWorkspaceEntry(entry) })()
		}
	}))
	card.PopoverMenu(safeEvent(func(m *ui.Menu) {
		handler(func() { a.selectProfessionalWorkspaceEntry(index, columns) })()
		a.professionalWorkspaceEntryMenu(m, entry, services)
	}))
	card.Children(func() {
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.MinWidth(0), st.Align(st.Center), st.Padding(27, 4, 0, 4), st.Gap(18)).Children(func() {
			if entry.IsDir {
				ui.Icon(folderIcon).Style(st.FontSize(32), st.TextColor(st.Palette.Accent))
			} else {
				fileTypeMark(entry.Path, 32, selected)
			}
			ui.Text(entry.Name).Style(smallText(1), st.LineHeight(1.5), st.Width(st.Fill), st.MinWidth(0), st.SingleLine(true), st.Ellipsis("…"), st.TextAlign(st.Center)).Tooltip(entry.Name)
		})
		if entry.Status != professionalWorkspaceStatusNone {
			// The 32px file mark uses a centered 36px chip. Leave 4px to
			// the 8px status marker inside the card's 1px border.
			const markerRight = professionalWorkspaceGridCardWidth/2 - 1 - 18 - 4 - 8
			ui.Box().Label(tr(entry.Status.label())).Tooltip(tr(entry.Status.label())).PassThrough(true).
				Style(st.Position(st.Absolute), st.Top(28), st.Right(markerRight), st.Width(8), st.Height(8), cornerRadius(4),
					themed(func(t *ui.Theme) st.Attr { return st.Background(professionalWorkspaceStatusColor(t, entry.Status)) }))
		}
	})
}

func (a *app) professionalWorkspaceTreePane() {
	s := &a.professionalWorkspace
	pane := ui.Column().Role(ui.RoleRegion).Label(tr("Directory tree")).Style(st.Width(st.Fill), st.MinWidth(0), st.Height(st.Fill), st.MinHeight(0),
		st.Background(st.Palette.Surface), st.BorderWidth(0, 1, 0, 0), st.BorderColor(st.Palette.Border))
	size := pane.Size()
	ui.Watch(func() float32 { return size.Get().Width }, func(width, _ float32) {
		if width > 0 && width != s.treeWidth {
			s.treeWidth = width
			redraw()
		}
	})
	// The tree has a 30px heading, followed by the search field. Its
	// first row starts 61px below the repository toolbar.
	const headerHeight = 30
	pane.Children(func() {
		// The panel survives tree-row rebuilds and owns the menu opened after
		// navigation. Keeping it outside the virtualized list prevents its
		// target from disappearing when directory reads publish new rows.
		menuOpen := ui.NewSignal(false)
		menuAt := ui.NewSignal(ui.Point{})
		var menuRow professionalWorkspaceTreeRow
		positioned := false
		ui.Box().Style(st.Position(st.Absolute), st.Width(1), st.Height(1), st.Dynamic(func() st.Attr {
			point := menuAt.Get()
			return st.Of(st.Left(point.X), st.Top(point.Y))
		})).PassThrough(true).PopoverMenuButton(safeEvent(func(m *ui.Menu) {
			a.professionalWorkspaceTreeMenu(m, menuRow, currentServices())
		}), ui.PopoverMenuButtonOptions{Open: menuOpen}).TabStop(false)
		ui.AfterFrame(safeEvent0(func() {
			if !s.treeOpen || a.workspaceTab != sectionCode || !s.active {
				positioned = false
				return
			}
			if request := s.tree.menuRequest; request != nil {
				s.tree.menuRequest = nil
				menuRow = request.row
				bounds := pane.Bounds()
				menuAt.Set(ui.Point{X: max(0, request.at.X-bounds.X), Y: max(0, request.at.Y-bounds.Y)})
				positioned = true
				// The anchor must be laid out at its new position before the
				// menu reads its bounds, even when the point did not change.
				redraw()
				return
			}
			if positioned {
				positioned = false
				menuOpen.Set(true)
			}
		}))
		ui.Row().Style(st.Width(st.Fill), st.Height(headerHeight), st.NoShrink(true), st.Align(st.Center),
			st.Padding(0, 5, 0, 9), st.Gap(4)).Children(func() {
			ui.Text(tr("Directory tree")).Tooltip(tr("Directory tree")).Style(st.FontSize(12), st.Grow(1), st.MinWidth(0), st.SingleLine(true), st.Ellipsis("…"), st.FontWeight(st.Bold))
			if _, ok := a.session.(workspaceIndexSession); ok {
				headerMoreButton(a.workspaceFilterMenu)
			}
			flatIconButton("Refresh", "Refresh", refreshIcon, 13, 3,
				func() bool { return s.tree.loading[""] }, a.refreshProfessionalWorkspaceTree).
				Style(st.Width(24), st.Height(24), st.NoShrink(true))
		})
		a.professionalWorkspaceTreeSearch()
	})
}

func (a *app) professionalWorkspaceTreeBody() {
	s := &a.professionalWorkspace
	type treeState struct {
		loading bool
		err     string
		rev     int
	}
	ui.DynamicOn(live(func() treeState {
		return treeState{
			loading: s.tree.loading[""] && len(s.tree.children[""]) == 0,
			err:     s.tree.errors[""],
			rev:     s.treeRevision,
		}
	}), func(state treeState) {
		switch {
		case state.loading:
			loadingPane("Loading files", "Loading files…")
		case state.err != "":
			ui.Column().Style(st.Grow(1), st.Align(st.Center), st.Justify(st.Center), st.Gap(8), st.Padding(8)).Children(func() {
				ui.Text(tr("The file list could not be read.")).Style(st.TextAlign(st.Center))
				ui.Text(state.err).Style(st.TextColor(st.Palette.Danger), st.TextAlign(st.Center))
				navButton(tr("Try again")).OnClick(handler(a.refreshProfessionalWorkspaceTree))
			})
		default:
			services := currentServices()
			s.tree.list.Selected = &s.tree.selected
			s.tree.list.Key = nil
			s.tree.list.KeepPlace = true
			s.tree.list.Chosen = func(index int) { s.tree.selected = index }
			list := appList(&s.tree.list,
				func() []professionalWorkspaceTreeRow { return s.tree.rows },
				func(row professionalWorkspaceTreeRow) string {
					if row.Root {
						return "\x00root"
					}
					return row.Entry.Path
				},
				func(row professionalWorkspaceTreeRow, listed ui.ListRow) {
					a.professionalWorkspaceTreeRow(row, listed, services)
				})
			list.Label(tr("Directory tree")).Style(st.Grow(1), st.Width(st.Fill), st.MinHeight(0), st.Gap(0))
			list.OnFocus(safeEvent(func(focused bool) { s.treeFocused = focused; s.historyKeyPath = ""; redraw() }))
			list.OnActivate(safeEvent(func(row professionalWorkspaceTreeRow) {
				handler(func() { a.openProfessionalWorkspaceTreeEntry(row) })()
			}))
		}
	})
}

func professionalWorkspaceTreeIndent(depth int, width float32) float32 {
	// Reserve space for the expander, icon, gaps, and a useful portion of the name.
	return min(float32(max(depth, 0))*professionalWorkspaceTreeIndentStep, max(width-96, 0))
}

func (a *app) professionalWorkspaceTreeRow(row professionalWorkspaceTreeRow, listed ui.ListRow, services uiServices) {
	listed.Element().Style(st.Height(professionalWorkspaceTreeRowHeight), st.MinHeight(professionalWorkspaceTreeRowHeight), st.Width(st.Fill),
		restyled(func(t *ui.Theme) st.Attr {
			if listed.Selected() && !a.professionalWorkspace.treeFocused {
				return st.Of(st.Background(t.SurfaceHover), st.TextColor(t.Text), st.Hover(st.Background(t.SurfaceHover)))
			}
			return st.Of()
		}))
	rowSize := listed.Element().Size()
	listed.Element().OnClick(handler(func() {
		a.professionalWorkspace.tree.list.Focus()
		a.openProfessionalWorkspaceTreeEntry(row)
	}))
	// Run navigation once for the actual right press, not while the menu is
	// built: popover contents can be rebuilt repeatedly as the UI updates.
	listed.Element().ObserveInput(safeEvent(func(event ui.InputEvent) {
		if event.Kind != ui.InputPointerDown || event.Button != 1 {
			return
		}
		tree := &a.professionalWorkspace.tree
		index := listed.Index()
		if index < 0 || index >= len(tree.rows) || tree.rows[index].Root != row.Root || tree.rows[index].Entry.Path != row.Entry.Path {
			return
		}
		handler(func() {
			bounds := listed.Element().Bounds()
			at := ui.Point{X: bounds.X + event.X, Y: bounds.Y + event.Y}
			tree.list.Choose(index)
			a.openProfessionalWorkspaceTreeEntry(row)
			if a.workspaceTab == sectionCode && a.professionalWorkspace.active {
				a.professionalWorkspace.tree.menuRequest = &professionalWorkspaceTreeMenuRequest{row: row, at: at}
				redraw()
			}
		})()
	}))
	listed.Element().PopoverMenu(safeEvent(func(m *ui.Menu) {
		a.professionalWorkspaceTreeMenu(m, row, services)
	}))
	label := row.Entry.Name
	if row.Root {
		label = a.professionalWorkspaceRootName()
		if label == "" {
			label = tr("Workspace")
		}
	}
	ui.Row().Style(st.Width(st.Fill), st.Height(professionalWorkspaceTreeRowHeight), st.Align(st.Center),
		st.Dynamic(func() st.Attr {
			return st.Padding(0, 6, 0, 2+professionalWorkspaceTreeIndent(row.Depth, rowSize.Get().Width))
		}), st.Gap(4)).Children(func() {
		if !row.Root && row.Entry.IsDir {
			icon := chevronRightIcon
			if row.Expanded {
				icon = chevronDownIcon
			}
			chevron := flatIconButton("Open or close", "Open or close", icon, 11, 2, nil,
				func() { a.toggleProfessionalWorkspaceTreeDir(row.Entry.Path) })
			chevron.Style(st.Width(20), st.Height(20), st.NoShrink(true))
		} else {
			ui.Box().Style(st.Width(20), st.NoShrink(true))
		}
		if row.Root || row.Entry.IsDir {
			ui.Box().Style(st.Width(18), st.Height(14), st.Align(st.Center), st.Justify(st.Center), st.NoShrink(true)).Children(func() {
				icon := folderIcon
				if row.Root {
					icon = folderOpenIcon
				}
				ui.Icon(icon).Style(st.FontSize(14), restyled(func(t *ui.Theme) st.Attr {
					if listed.Selected() && a.professionalWorkspace.treeFocused {
						return st.TextColor(t.AccentText)
					}
					return st.TextColor(t.TextMuted)
				}))
			})
		} else {
			visual := fileVisualFor(row.Entry.Path)
			icon := visual.icon
			if icon == nil {
				icon = fileCodeIcon
			}
			ui.Box().Style(st.Width(18), st.Height(14), st.Align(st.Center), st.Justify(st.Center), st.NoShrink(true)).Children(func() {
				ui.Icon(icon).Style(st.FontSize(14), restyled(func(t *ui.Theme) st.Attr {
					if listed.Selected() && a.professionalWorkspace.treeFocused {
						return st.TextColor(t.AccentText)
					}
					return st.TextColor(visual.color)
				}))
			})
		}
		ui.Text(label).Style(st.FontSize(12), st.Grow(1), st.MinWidth(0), st.SingleLine(true), st.Ellipsis("…")).Tooltip(row.Entry.Path)
		if row.Loading {
			ui.Spinner().Style(st.Width(12), st.Height(12), st.NoShrink(true))
		}
	})
}

// Menu construction can run repeatedly; it must not navigate or read files.
func (a *app) professionalWorkspaceTreeMenu(m *ui.Menu, row professionalWorkspaceTreeRow, services uiServices) {
	if row.Root {
		a.workspaceFilterMenu(m)
		a.professionalWorkspaceCreateItems(m, "", false)
		a.workspaceSubmoduleAction(m, "")
		m.Item(tr("Refresh")).OnClick(a.on(a.refreshProfessionalWorkspaceTree))
		return
	}
	a.professionalWorkspaceEntryMenu(m, row.Entry, services)
}

func readProfessionalWorkspaceDir(ctx context.Context, client remoteWorkspaceClient, root, relative string, limit int) (professionalWorkspaceDirResult, error) {
	if ctx != nil && ctx.Err() != nil {
		return professionalWorkspaceDirResult{}, ctx.Err()
	}
	if root == "" {
		return professionalWorkspaceDirResult{}, fmt.Errorf("workspace root is empty")
	}
	if !validProfessionalWorkspaceDir(relative) {
		return professionalWorkspaceDirResult{}, fmt.Errorf("invalid workspace path %q", relative)
	}
	if limit <= 0 {
		limit = professionalWorkspaceDirLimit
	}
	if client != nil {
		return readRemoteProfessionalWorkspaceDir(ctx, client, root, relative, limit)
	}
	return readLocalProfessionalWorkspaceDir(ctx, root, relative, limit)
}

func readLocalProfessionalWorkspaceDir(ctx context.Context, root, relative string, limit int) (professionalWorkspaceDirResult, error) {
	rootInfo, err := os.Stat(root)
	if err != nil {
		return professionalWorkspaceDirResult{}, err
	}
	if !rootInfo.IsDir() {
		return professionalWorkspaceDirResult{}, fmt.Errorf("%s is not a directory", root)
	}
	filename := root
	if relative != "" {
		current := root
		for _, part := range strings.Split(relative, "/") {
			current = filepath.Join(current, filepath.FromSlash(part))
			info, statErr := os.Lstat(current)
			if statErr != nil {
				return professionalWorkspaceDirResult{}, statErr
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return professionalWorkspaceDirResult{}, fmt.Errorf("refusing symbolic link %q", relative)
			}
			if !info.IsDir() {
				return professionalWorkspaceDirResult{}, fmt.Errorf("%q is not a directory", relative)
			}
		}
		filename = current
	}
	entries, more, err := readDirUpTo(filename, limit)
	if err != nil {
		return professionalWorkspaceDirResult{}, err
	}
	result := professionalWorkspaceDirResult{Truncated: more, Entries: make([]professionalWorkspaceEntry, 0, len(entries))}
	for _, entry := range entries {
		if ctx != nil && ctx.Err() != nil {
			return professionalWorkspaceDirResult{}, ctx.Err()
		}
		name := entry.Name()
		if name == "" || strings.EqualFold(name, ".git") || strings.EqualFold(name, ".jj") {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil || info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			continue
		}
		result.Entries = append(result.Entries, professionalWorkspaceEntry{
			Name: name, Path: joinCodePath(relative, name), IsDir: info.IsDir(),
			Size: info.Size(), ModTime: info.ModTime(),
		})
	}
	return result, nil
}

func readRemoteProfessionalWorkspaceDir(ctx context.Context, client remoteWorkspaceClient, root, relative string, limit int) (professionalWorkspaceDirResult, error) {
	if !path.IsAbs(root) || strings.ContainsRune(root, '\x00') {
		return professionalWorkspaceDirResult{}, fmt.Errorf("invalid remote workspace root")
	}
	directory := root
	if relative != "" {
		var err error
		directory, err = remoteWorkspacePath(root, relative)
		if err != nil {
			return professionalWorkspaceDirResult{}, err
		}
		prefix := ""
		for _, part := range strings.Split(relative, "/") {
			if part == "" {
				continue
			}
			prefix = joinCodePath(prefix, part)
			filename, pathErr := remoteWorkspacePath(root, prefix)
			if pathErr != nil {
				return professionalWorkspaceDirResult{}, pathErr
			}
			info, statErr := remoteLstat(client, filename)
			if statErr != nil {
				return professionalWorkspaceDirResult{}, statErr
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return professionalWorkspaceDirResult{}, fmt.Errorf("refusing symbolic link %q", prefix)
			}
			if !info.IsDir() {
				return professionalWorkspaceDirResult{}, fmt.Errorf("%q is not a directory", prefix)
			}
		}
	} else {
		info, err := remoteLstat(client, root)
		if err != nil {
			return professionalWorkspaceDirResult{}, err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return professionalWorkspaceDirResult{}, fmt.Errorf("invalid remote workspace root")
		}
	}
	entries, err := client.ReadDir(directory)
	if err != nil {
		return professionalWorkspaceDirResult{}, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	truncated := false
	if len(entries) > limit {
		entries = entries[:limit]
		truncated = true
	}
	result := professionalWorkspaceDirResult{Truncated: truncated, Entries: make([]professionalWorkspaceEntry, 0, len(entries))}
	for _, info := range entries {
		if ctx != nil && ctx.Err() != nil {
			return professionalWorkspaceDirResult{}, ctx.Err()
		}
		name := info.Name()
		if name == "" || strings.EqualFold(name, ".git") || strings.EqualFold(name, ".jj") {
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			continue
		}
		result.Entries = append(result.Entries, professionalWorkspaceEntry{
			Name: name, Path: joinCodePath(relative, name), IsDir: info.IsDir(),
			Size: info.Size(), ModTime: info.ModTime(),
		})
	}
	return result, nil
}

func (a *app) professionalWorkspaceCreateItems(m *ui.Menu, dir string, disabled bool) {
	busy := disabled || a.code.fileOperationBusy
	m.Item(tr("New Folder")).Disabled(busy).OnClick(a.on(func() { a.openCodeFileForm(codeFileFormNewFolder, dir, "") }))
	m.Item(tr("New File")).Disabled(busy).OnClick(a.on(func() { a.openCodeFileForm(codeFileFormNewFile, dir, "") }))
}

func (a *app) professionalWorkspacePendingItem(m *ui.Menu, relative string) {
	file, ok := a.professionalSnapshotFile(relative)
	if !ok || !a.canMutateGitWorkspace() {
		return
	}
	independent := a.professionalPendingIndependent()
	pending := a.professionalPendingContains(relative)
	label := "Add to pending commit"
	if pending {
		label = "Remove from pending commit"
	}
	if !independent {
		pending = file.Staged && !file.Unstaged
		label = "Stage"
		if pending {
			label = "Unstage"
		}
	}
	root, seq, generation, mode := a.snapshot.Root, a.snapshotSeq, a.generation, a.professionalPending.modeRevision
	currentTarget := func() bool {
		return a.snapshot.Root == root && a.snapshotSeq == seq && a.generation == generation && mode == a.professionalPending.modeRevision && a.professionalPendingIndependent() == independent
	}
	m.Item(tr(label)).Disabled(a.actionBusy || a.session == nil || file.HasMergeConflicts || file.JJConflict || file.Resolved).OnClick(a.on(func() {
		if !currentTarget() {
			return
		}
		current, found := a.professionalSnapshotFile(relative)
		if !found {
			return
		}
		if independent {
			if pending != a.professionalPendingContains(relative) {
				return
			}
			if !pending && a.unsavedFile(relative) {
				a.notify("warning", tr("Unsaved changes"), relative)
				return
			}
			a.professionalPendingToggleFile(current, !pending)
		} else {
			a.professionalToggleChange(changeRow{file: current, staged: pending})
		}
	}))
	if !file.Tracked && !file.Staged {
		for _, local := range []bool{false, true} {
			label := "Add to .gitignore"
			if local {
				label = "Add to .git/info/exclude"
			}
			m.Item(tr(label)).Disabled(a.actionBusy).OnClick(a.on(func() {
				if currentTarget() {
					a.ignoreFile(file, local)
				}
			}))
		}
	}
	m.Separator()
}
