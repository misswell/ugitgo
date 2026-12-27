package app

import (
	"context"
	"maps"
	"path"
	"strings"

	"github.com/egoist/mygo/ui"
)

type workspaceIndexSession interface {
	WorkspaceIndexPaths(context.Context) ([]string, error)
}

type workspaceIndex struct {
	tracked         map[string]struct{}
	loaded, showAll bool
	version, token  uint64
}

func (i *workspaceIndex) visible(relative string) bool {
	if i.showAll || i.tracked == nil {
		return true
	}
	_, ok := i.tracked[relative]
	return ok
}

func workspaceTrackedPaths(paths []string) map[string]struct{} {
	index := make(map[string]struct{}, len(paths))
	for _, name := range paths {
		if name == "" || !validProfessionalWorkspaceDir(name) {
			continue
		}
		for p := name; p != "." && p != "/" && p != ""; p = path.Dir(p) {
			if _, ok := index[p]; ok {
				break
			}
			index[p] = struct{}{}
		}
	}
	return index
}

func (a *app) loadWorkspaceIndex(force bool) {
	s := &a.professionalWorkspace
	reader, ok := a.session.(workspaceIndexSession)
	if !ok || a.state != stateReady || !s.initialized || (!force && s.index.loaded) {
		return
	}
	s.index.loaded = true
	s.index.token++
	token, root, generation, session := s.index.token, a.snapshot.Root, a.generation, a.session
	ctx := a.repositoryWork.Context()
	go func() {
		defer a.recoverBackground()
		files, err := reader.WorkspaceIndexPaths(ctx)
		if ctx.Err() != nil {
			return
		}
		var tracked map[string]struct{}
		if err == nil {
			tracked = workspaceTrackedPaths(files)
		}
		a.updateChanged(func() bool {
			if ctx.Err() != nil || s.index.token != token || a.snapshot.Root != root || generation != a.generation || !sameProfessionalWorkspaceSession(session, a.session) {
				return false
			}
			if (tracked == nil) == (s.index.tracked == nil) && maps.Equal(tracked, s.index.tracked) {
				return false
			}
			changed := s.index.tracked != nil
			s.index.tracked = tracked
			a.applyWorkspaceFilter()
			// A newly indexed path may not be in a cached directory listing.
			if changed && s.active && !s.loading {
				input := s.pathInput
				a.requestProfessionalWorkspaceDir(s.path, true)
				s.pathInput = input
			}
			if changed && s.treeOpen {
				a.refreshWorkspaceTreeRows()
			}
			return true
		})
	}()
}

func (a *app) applyWorkspaceFilter() {
	s := &a.professionalWorkspace
	s.index.version++
	a.sortProfessionalWorkspaceEntries()
	if s.viewMode == professionalWorkspaceGridView {
		s.gridRow = -1
		if s.selected >= 0 {
			s.gridRow = s.selected / max(s.gridColumns, 1)
		}
	}
	a.rebuildProfessionalWorkspaceTreeRows()
	if s.preview != nil && !s.index.visible(s.preview.path) {
		s.preview = nil
	}
}

func (a *app) workspaceFilterMenu(m *ui.Menu) {
	s := &a.professionalWorkspace
	label := "Show all files"
	if s.index.showAll {
		label = "Show tracked files only"
	}
	m.Item(tr(label)).OnClick(a.on(func() {
		s.index.showAll = !s.index.showAll
		if !s.index.showAll && s.path != "" && !s.index.visible(s.path) {
			a.navigateProfessionalWorkspace("")
		}
		a.applyWorkspaceFilter()
		if s.index.showAll {
			a.refreshProfessionalWorkspace()
			a.refreshWorkspaceTreeRows()
		}
	}))
}

func (a *app) workspaceSearchFiles() []string {
	s := &a.professionalWorkspace
	if s.index.showAll || s.index.tracked == nil {
		return a.code.files
	}
	files := make([]string, 0, len(a.code.files))
	for _, name := range a.code.files {
		if s.index.visible(name) {
			files = append(files, name)
		}
	}
	return files
}

// A rename or deletion can change both the visible folder and the preview.
// Ignore operations in an unrelated editor-only workspace.
func (a *app) workspaceFileOperation(kind codeFileOperationKind, source, destination string) {
	s := &a.professionalWorkspace
	if !s.initialized || s.root != a.snapshot.Root || !sameProfessionalWorkspaceSession(s.session, a.session) {
		return
	}
	if kind == codeFileDelete || kind == codeFileRename || kind == codeFileMove {
		remap := func(name string) string {
			if source == "" || name == "" || (name != source && !strings.HasPrefix(name, source+"/")) {
				return name
			}
			if kind == codeFileDelete {
				return ""
			}
			return destination + strings.TrimPrefix(name, source)
		}
		if s.preview != nil {
			if name := remap(s.preview.path); name != s.preview.path {
				s.preview = nil
				if name != "" {
					a.previewProfessionalWorkspaceFile(name)
				}
			}
		}
		s.path = remap(s.path)
	}
	if kind != codeFileDelete {
		s.index.showAll = true
	}
	if s.active {
		a.requestProfessionalWorkspaceDir(s.path, true)
	} else {
		s.loaded = false
	}
	if s.treeOpen {
		a.refreshProfessionalWorkspaceTree()
	}
}
