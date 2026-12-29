package app

import (
	"context"
	"errors"
	pathpkg "path"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The inspector is owned by the repository page, not the virtualized row.
// Each request is tied to one repository generation and one open panel.
type professionalSubmoduleInspector struct {
	open        *ui.Signal[bool]
	url         *ui.Signal[string]
	pathDraft   *ui.Signal[string]
	branch      *ui.Signal[string]
	root        string
	path        string
	name        string
	originalURL string
	generation  uint64
	serial      uint64
	session     repository.Session
	inspection  repository.SubmoduleInspection
	loaded      bool
	loading     bool
	problem     string
	cancel      context.CancelFunc
}

type professionalSubmoduleInspectionSession interface {
	InspectSubmodule(context.Context, string) (repository.SubmoduleInspection, error)
}

type professionalSubmoduleEditSession interface {
	EditSubmodule(context.Context, repository.SubmoduleEdit) error
}

func (a *app) closeProfessionalSubmoduleInspector() {
	state := &a.submoduleInspector
	state.serial++
	if state.cancel != nil {
		state.cancel()
		state.cancel = nil
	}
	if state.open != nil {
		state.open.Set(false)
	}
	if state.url != nil {
		state.url.Set("")
	}
	if state.pathDraft != nil {
		state.pathDraft.Set("")
	}
	if state.branch != nil {
		state.branch.Set("")
	}
	state.originalURL = ""
	state.name = ""
	state.path, state.root = "", ""
	state.session = nil
	state.inspection = repository.SubmoduleInspection{}
	state.loaded, state.loading, state.problem = false, false, ""
}

func (a *app) professionalSubmoduleInspectorCurrent(state *professionalSubmoduleInspector) (repository.Submodule, bool) {
	if state.open == nil || !state.open.Peek() || state.root != a.snapshot.Root || state.generation != a.generation ||
		!sameProfessionalWorkspaceSession(state.session, a.session) {
		return repository.Submodule{}, false
	}
	return a.currentSubmodule(state.path, state.name, state.originalURL)
}

func (a *app) openProfessionalSubmoduleInspector(sub repository.Submodule, open *ui.Signal[bool]) {
	state := &a.submoduleInspector
	if state.open == open && open.Peek() && state.path == sub.Path && state.name == sub.Name && state.originalURL == sub.URL && state.root == a.snapshot.Root && state.generation == a.generation &&
		sameProfessionalWorkspaceSession(state.session, a.session) {
		return
	}
	a.closeProfessionalSubmoduleInspector()
	state.open, state.root, state.path, state.generation, state.session = open, a.snapshot.Root, sub.Path, a.generation, a.session
	state.name, state.originalURL = sub.Name, sub.URL
	state.url, state.pathDraft, state.branch = ui.NewSignal(sub.URL), ui.NewSignal(sub.Path), ui.NewSignal("")
	state.inspection = repository.SubmoduleInspection{}
	state.loaded, state.loading, state.problem = false, false, ""
	open.Set(true)
	inspector, ok := state.session.(professionalSubmoduleInspectionSession)
	if !ok {
		return
	}
	ctx, cancel := context.WithCancel(a.repositoryWork.Context())
	state.cancel, state.loading = cancel, true
	serial, session, path := state.serial, state.session, state.path
	go func() {
		defer a.recoverBackground()
		result, err := inspector.InspectSubmodule(ctx, path)
		a.updateChanged(func() bool {
			if ctx.Err() != nil || state.serial != serial || state.open != open || !sameProfessionalWorkspaceSession(session, a.session) {
				return false
			}
			if _, valid := a.professionalSubmoduleInspectorCurrent(state); !valid {
				return false
			}
			state.loading = false
			if err != nil {
				state.problem = safeError(err)
				return true
			}
			state.inspection, state.loaded = result, true
			state.branch.Set(result.Branch)
			return true
		})
	}()
}

func (a *app) professionalSubmoduleInspectorCanEdit(state *professionalSubmoduleInspector) bool {
	_, available := state.session.(professionalSubmoduleEditSession)
	_, valid := a.professionalSubmoduleInspectorCurrent(state)
	return available && valid && !a.location.IsRemote() && a.canMutateGitWorkspace() &&
		state.loaded && !state.loading && state.inspection.Initialized && state.inspection.SyncKnown
}

func (a *app) professionalSubmoduleInspectorPopover(anchor, pane ui.Element, open *ui.Signal[bool]) {
	state := &a.submoduleInspector
	window, anchorSize, paneSize := ui.Current(), anchor.Size(), pane.Size()
	const offset float32 = 52
	ui.Watch(open.Get, func(shown, _ bool) {
		if !shown && state.open == open {
			a.closeProfessionalSubmoduleInspector()
		}
	})
	ui.OnCleanup(func() {
		if state.open == open {
			a.closeProfessionalSubmoduleInspector()
		}
	})
	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Role(ui.RoleDialog).Label(tr("Edit submodule")).Style(s.Direction(s.Vertical), s.Width(600),
			s.Dynamic(func() s.Attr {
				// Leave the anchor reachable for its context menu whenever the
				// window has room for a useful panel on the right.
				available := window.Size().Get().Width - anchor.Bounds().X - anchorSize.Get().Width - offset - professionalStatusBarHeight
				return s.Of(s.MaxWidth(max(float32(220), available)), s.Height(paneSize.Get().Height))
			}), s.MinHeight(0), s.Gap(0), s.Padding(0), s.Radius(0))
		ui.Watch(live(func() bool { _, valid := a.professionalSubmoduleInspectorCurrent(state); return valid }), func(valid, _ bool) {
			if !valid && state.open == open {
				a.closeProfessionalSubmoduleInspector()
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(36), s.NoShrink(true), s.Align(s.Center), s.Padding(0, 12), s.Gap(8),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Icon(folderIcon).Style(s.FontSize(16), s.NoShrink(true))
			ui.Text(tr("Edit submodule")).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			flatIconButton("Close submodule inspector", "Close", closeIcon, 14, 4, nil, a.closeProfessionalSubmoduleInspector)
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(24), s.Gap(10)).Children(func() {
				a.professionalSubmoduleInspectorContent(state, open)
				ui.Row().Style(s.Width(s.Fill), s.MinHeight(18), s.Align(s.Center)).Children(func() {
					professionalSubmoduleInspectorStatus(state)
				})
			})
		})
	}, ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: offset, EdgeMargin: professionalStatusBarHeight})
}

func (a *app) professionalSubmoduleInspectorContent(state *professionalSubmoduleInspector, open *ui.Signal[bool]) {
	editable := live(func() bool { return a.professionalSubmoduleInspectorCanEdit(state) })
	field := func(label string, value *ui.Signal[string], readonly func() bool, required, branch bool) {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Gap(3), s.Align(s.Center)).Children(func() {
				if required {
					ui.Text("*").Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				}
				ui.Text(tr(label)).Style(s.FontSize(12))
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(28), s.MinWidth(0)).Children(func() {
				input := textInput(value).ReadOnly(readonly)
				input.Disabled(live(func() bool { return a.actionBusy }))
				if branch {
					input.Placeholder(live(func() string {
						if state.loaded {
							return ""
						}
						return tr("Not available")
					}))
				}
				field := recordedField(input.Element).Label(tr(label)).Style(s.Width(s.Fill), s.Height(28), s.MinWidth(0))
				if branch {
					field.Style(s.Padding(0, 4, 0, 26))
					ui.Icon(branchIcon).PassThrough(true).Style(s.Position(s.Absolute), s.Left(7), s.Top(6), s.FontSize(16), s.TextColor(s.Palette.TextMuted))
				}
			})
		})
	}
	field("Repository address", state.url, func() bool { return false }, true, false)
	field("Local path", state.pathDraft, func() bool { return !editable() }, true, false)
	field("Branch", state.branch, func() bool { return !editable() }, false, true)
	ui.Show(func() bool { return !editable() }, func() {
		ui.Text(tr("Read-only path and branch")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
	ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
		valid := live(func() bool {
			_, ok := a.professionalSubmoduleInspectorCurrent(state)
			if !ok || state.open != open || !open.Get() {
				return false
			}
			address := state.url.Get()
			path, branch := state.pathDraft.Get(), state.branch.Get()
			if address == state.originalURL && path == state.path && branch == state.inspection.Branch {
				return true
			}
			if a.actionBusy || a.session == nil || !a.canMutateGitWorkspace() || strings.TrimSpace(address) == "" ||
				strings.HasPrefix(strings.TrimSpace(address), "-") || strings.ContainsAny(address, "\x00\r\n") ||
				strings.Contains(strings.ToLower(address), "[redacted]") || repository.RedactSecrets(address) != address {
				return false
			}
			if path != state.path || branch != state.inspection.Branch {
				trimmed := strings.TrimSpace(path)
				return editable() && trimmed != "" && !strings.HasPrefix(trimmed, "-") && validProfessionalWorkspaceDir(trimmed) &&
					pathpkg.Dir(state.path) == pathpkg.Dir(trimmed) && (strings.TrimSpace(branch) == "." || refNameProblem(branch) == "")
			}
			return true
		})
		button := navPrimaryButton(tr("OK")).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(28)).Disabled(func() bool { return !valid() })
		button.OnClick(handler(func() {
			current, ok := a.professionalSubmoduleInspectorCurrent(state)
			if !ok || !valid() {
				return
			}
			address := state.url.Peek()
			pathDraft, branch := state.pathDraft.Peek(), state.branch.Peek()
			if address == state.originalURL && pathDraft == state.path && branch == state.inspection.Branch {
				a.closeProfessionalSubmoduleInspector()
				return
			}
			url := strings.TrimSpace(address)
			serial, path := state.serial, current.Path
			editEnabled := editable()
			edit := repository.SubmoduleEdit{Path: path, URL: state.originalURL, Branch: state.inspection.Branch,
				NewPath: strings.TrimSpace(pathDraft), NewURL: url, NewBranch: strings.TrimSpace(branch)}
			message := tr("Updated submodule URL")
			if editEnabled {
				message = tr("Updated submodule")
			}
			a.beginRepositoryActionMessage(message, "", func(ctx context.Context, session repository.Session) error {
				if editEnabled {
					editor, ok := session.(professionalSubmoduleEditSession)
					if !ok {
						return errors.New("submodule editing is no longer available")
					}
					return editor.EditSubmodule(ctx, edit)
				}
				return session.SetSubmoduleURL(ctx, path, url)
			}, func() {
				if state.open == open && state.serial == serial {
					a.closeProfessionalSubmoduleInspector()
				}
			})
		}))
		navButton(tr("Cancel")).Style(s.Width(80), s.Height(28), s.NoShrink(true)).OnClick(handler(a.closeProfessionalSubmoduleInspector))
	})
	ui.Text(tr("Current version")).Style(s.FontWeight(s.Bold))
	ui.Column().Style(s.Width(s.Fill), s.MinHeight(100), s.Padding(10), s.Gap(4), s.Justify(s.SpaceBetween), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(0)).Children(func() {
		value := func(label string, read func(repository.SubmoduleInspection) string) {
			ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Start)).Children(func() {
				ui.Text(tr(label)).Style(s.Width(120), s.NoShrink(true), s.FontSize(12))
				ui.Text(live(func() string {
					if state.loading {
						return tr("Loading…")
					}
					if state.loaded {
						if text := read(state.inspection); text != "" {
							return text
						}
					}
					return tr("Not available")
				})).Selectable().Style(s.Grow(1), s.MinWidth(0), s.FontSize(12))
			})
		}
		value("Commit", func(info repository.SubmoduleInspection) string { return info.Hash })
		value("Commit Date", func(info repository.SubmoduleInspection) string {
			if info.Date.IsZero() {
				return ""
			}
			return info.Date.Local().Format("2006-01-02 15:04")
		})
		value("Commit Message", func(info repository.SubmoduleInspection) string { return info.Subject })
	})
	ui.Show(live(func() bool { return state.problem != "" }), func() { ui.Text(live(func() string { return state.problem })).Style(s.TextColor(s.Palette.Danger)) })
	ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
		openButton := navButton(tr("Open submodule")).Style(s.Grow(1), s.Basis(0), s.MinWidth(140), s.Height(28)).Disabled(live(func() bool {
			_, ok := a.professionalSubmoduleInspectorCurrent(state)
			return !ok || a.openTab == nil || a.submoduleLocation(state.path) == ""
		}))
		openButton.OnClick(handler(func() {
			if _, ok := a.professionalSubmoduleInspectorCurrent(state); ok && a.openTab != nil {
				if dir := a.submoduleLocation(state.path); dir != "" {
					a.openTab(dir, openGitOnly)
				}
			}
		}))
		remove := navButton(tr("Delete submodule")).Style(s.Grow(1), s.Basis(0), s.MinWidth(140), s.Height(28), s.TextColor(s.Palette.Danger)).Disabled(live(func() bool {
			_, ok := a.professionalSubmoduleInspectorCurrent(state)
			return !ok || a.actionBusy || !a.canMutateGitWorkspace() || a.session == nil
		}))
		remove.OnClick(handler(func() {
			if sub, ok := a.professionalSubmoduleInspectorCurrent(state); ok {
				a.closeProfessionalSubmoduleInspector()
				a.confirmDeleteSubmodule(sub)
			}
		}))
	})
}

func professionalSubmoduleInspectorStatus(state *professionalSubmoduleInspector) {
	ui.Show(live(func() bool {
		return state.loaded && state.inspection.Initialized && state.inspection.SyncKnown && state.inspection.InSync
	}), func() {
		ui.Icon(checkCircleIcon).Style(s.FontSize(14), s.TextColor(s.Palette.Success), s.Margin(0, 6, 0, 0))
	})
	ui.Text(live(func() string {
		status := tr("Not available")
		if state.loading {
			status = tr("Loading…")
		} else if state.loaded {
			switch {
			case !state.inspection.Initialized:
				status = tr("Not initialized")
			case state.inspection.SyncKnown && state.inspection.InSync:
				status = tr("Synchronized")
			case state.inspection.SyncKnown:
				status = tr("Out of sync")
			}
		}
		return tr("Sync status") + ": " + status
	})).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
}
