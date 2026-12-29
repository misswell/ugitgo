package app

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"unicode/utf8"

	"github.com/FleetingEcho/flit/textencoding"
	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var errWorkspacePreviewTooLarge = errors.New("workspace preview exceeds editor limit")

// A tree preview never joins the editor's open documents, changes the active
// editor, starts a language server or takes focus from a tree search.
type workspacePreview struct {
	path              string
	state             *editor.State
	encoding, failure string
	binary, large     bool
}

func (a *app) revealProfessionalWorkspaceFile(relative string) {
	if relative == "" || !validProfessionalWorkspaceDir(relative) || a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	a.openParityWorkspace()
	s := &a.professionalWorkspace
	if !s.active {
		return
	}
	if !s.treeOpen {
		a.toggleParityDirectory()
	}
	file, _ := a.professionalSnapshotFile(relative)
	if !s.index.visible(relative) || file.Status == "??" {
		s.index.showAll = true
		a.applyWorkspaceFilter()
	}
	s.tree.search = professionalTreeSearch{}
	a.openProfessionalWorkspaceTreeEntry(professionalWorkspaceTreeRow{Entry: professionalWorkspaceEntry{Name: path.Base(relative), Path: relative}})
}

func (a *app) previewProfessionalWorkspaceFile(relative string) {
	s := &a.professionalWorkspace
	if relative == "" || !validProfessionalWorkspaceDir(relative) {
		s.preview = nil
		return
	}
	p := &workspacePreview{path: relative}
	s.preview = p
	if doc := a.code.documents[relative]; codeDocumentModified(doc) {
		p.state = newCodeEditorState(relative, []byte(doc.state.Buffer.String()))
		p.state.ReadOnly = true
		return
	}
	root, generation, session := a.snapshot.Root, a.generation, a.session
	ctx := a.repositoryWork.Context()
	client, clientErr := remoteWorkspaceClientFor(session, a.location.IsRemote())
	go func() {
		defer a.recoverBackground()
		if ctx.Err() != nil {
			return
		}
		var content []byte
		err := clientErr
		if err == nil {
			content, err = readWorkspacePreview(client, root, relative)
		}
		result := workspacePreview{path: relative}
		switch {
		case errors.Is(err, errWorkspacePreviewTooLarge) || int64(len(content)) > maxEditorTextBytes:
			result.large = true
		case err == nil:
			if utf8.Valid(content) {
				result.encoding = "UTF-8"
			}
			content, _ = textencoding.Decode(content)
			result.binary = bytes.IndexByte(content, 0) >= 0 || !utf8.Valid(content)
			result.large = !result.binary && hasHugeLine(content)
		}
		a.updateChanged(func() bool {
			if ctx.Err() != nil || s.preview != p || generation != a.generation || root != a.snapshot.Root || !sameProfessionalWorkspaceSession(session, a.session) {
				return false
			}
			if err != nil && !result.large {
				result.failure = safeError(err)
			}
			if result.failure == "" && !result.large && !result.binary {
				result.state = newCodeEditorState(relative, content)
				result.state.ReadOnly = true
			}
			s.preview = &result
			return true
		})
	}()
}

// Limit reads even when a local file grows between stat and open. Remote
// previews use the editor's checked, regular-file-only snapshot reader.
func readWorkspacePreview(client remoteWorkspaceClient, root, relative string) ([]byte, error) {
	if relative == "" || !validProfessionalWorkspaceDir(relative) {
		return nil, os.ErrInvalid
	}
	if client != nil {
		_, info, err := remoteRegularFile(client, root, relative)
		if err != nil {
			return nil, err
		}
		if info.Size() > maxEditorTextBytes {
			return nil, errWorkspacePreviewTooLarge
		}
		data, _, err := readRemoteWorkingFile(client, root, relative)
		return data, err
	}
	if err := checkCodeParentDirectories(root, relative); err != nil {
		return nil, err
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	name := filepath.FromSlash(relative)
	info, err := r.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, os.ErrInvalid
	}
	if info.Size() > maxEditorTextBytes {
		return nil, errWorkspacePreviewTooLarge
	}
	f, err := r.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, maxEditorTextBytes+1))
}

func (a *app) professionalWorkspacePreview() {
	ui.DynamicOn(live(func() *workspacePreview { return a.professionalWorkspace.preview }), func(p *workspacePreview) {
		if p == nil {
			return
		}
		ui.Row().Style(st.Width(st.Fill), st.MinWidth(0), st.Height(34), st.NoShrink(true), st.Align(st.Center), st.Gap(4), st.Padding(0, 8)).Children(func() {
			fileTypeMark(p.path, 14, func() bool { return false })
			ui.Text(path.Base(p.path)).Tooltip(p.path).Style(st.Grow(1), st.MinWidth(0), st.SingleLine(true), st.Ellipsis("…"))
			if p.encoding != "" && p.state != nil {
				ui.Text(p.encoding).Style(smallText(1), st.NoShrink(true), st.SingleLine(true), st.TextColor(st.Palette.TextMuted))
			}
			flatIconButton("Blame", "Blame", blameIcon, 14, 4, nil, func() { a.openGitFileBlameInBuiltInEditor(a.snapshot.Root, p.path) })
			flatIconButton("View File History", "View File History", historyIcon, 14, 4, nil, func() { a.openFileHistory(p.path) })
			flatIconButton("Close", "Close", closeIcon, 13, 4, nil, func() { a.setProfessionalWorkspaceViewMode(a.professionalWorkspace.viewMode) })
		})
		switch {
		case p.large:
			ui.Text(tr("This file is too large to open here."))
		case p.binary:
			binaryFileView(p.path, nil, nil)
		case p.failure != "":
			ui.Text(tr("The file could not be read.")).Style(st.TextColor(st.Palette.Danger))
			ui.Text(p.failure)
			navButton(tr("Try again")).OnClick(handler(func() { a.previewProfessionalWorkspaceFile(p.path); redraw() }))
		case p.state == nil:
			loadingPane("Loading file", "Loading file…")
		default:
			a.applyCodeEditorPreferences(p.state)
			p.state.ReadOnly = true
			p.state.Theme = a.panelTheme(p.state.Theme)
			editor.View(p.state).Label(tr("Preview")).Style(st.Grow(1), st.Width(st.Fill), st.MinWidth(0), st.MinHeight(0))
		}
	})
}
