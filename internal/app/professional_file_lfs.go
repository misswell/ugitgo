package app

import (
	"context"
	"errors"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

var errProfessionalLFSCapability = errors.New("LFS file operations are unavailable")

// professionalLFSMenu is shared by file menus. All commands revalidate the
// repository and selected file after confirmation; the caller supplies the
// actual snapshot file, not a presentation-only staged row.
func (a *app) professionalLFSMenu(menu *ui.Menu, file repository.File, workspace bool) {
	_, tool := gitLFSPathStatus(a.settings.GitLFSPath)
	root, generation, sequence := a.snapshot.Root, a.generation, a.snapshotSeq
	blocked, remote := a.professionalLFSAvailability(file, tool)
	current := func() bool {
		return !blocked && !a.actionBusy && a.session != nil && a.canMutateGitWorkspace() &&
			!a.location.IsRemote() && a.snapshot.Root == root && a.generation == generation &&
			a.snapshotSeq == sequence && !a.unsavedFile(file.Path)
	}
	items := func(sub *ui.Menu, locksOnly bool) {
		for _, choice := range []struct {
			label, detail, success string
			lock, undo             bool
		}{
			{"Lock file", "Lock this file on the configured LFS server. The configured LFS URL may override the selected remote.", "Locked file", true, false},
			{"Unlock file", "Unlock this file on the configured LFS server without force. Git LFS refuses an unlock if the file is dirty or locked by someone else.", "Unlocked file", true, true},
			{"Track file with Git LFS", "Add a literal rule for this file to .gitattributes. The file and index are not converted. Git LFS filters must already be installed before staging.", "Added LFS tracking rule", false, false},
			{"Stop tracking file with Git LFS", "Remove only this file's exact LFS rule from .gitattributes. Other rules may still track it; existing objects and the index are not changed.", "Removed LFS tracking rule", false, true},
		} {
			if locksOnly != (workspace && choice.lock) {
				continue
			}
			choice := choice
			label := choice.label
			if locksOnly {
				label = "Checkout"
				if choice.undo {
					label = "Cancel checkout"
				}
			}
			disabled := blocked || choice.lock && remote == ""
			item := sub.Item(tr(label)).Disabled(disabled)
			if locksOnly {
				item.Trailing("Git LFS").Tooltip(tr(choice.detail))
			}
			item.OnClick(handler(func() {
				if disabled || !current() || a.confirm != nil {
					return
				}
				a.askConfirm(confirmRequest{title: choice.label, message: file.Path, detail: choice.detail,
					confirmLabel: choice.label, run: func() {
						if !current() {
							return
						}
						a.beginRepositoryActionMessage(tr(choice.success), file.Path, func(ctx context.Context, session repository.Session) error {
							capability, ok := session.(repository.ProfessionalFileLFSSession)
							if !ok {
								return errProfessionalLFSCapability
							}
							if choice.lock {
								return capability.ProfessionalLFSLock(ctx, file.Path, remote, choice.undo)
							}
							return capability.ProfessionalLFSTrack(ctx, file.Path, !choice.undo)
						}, nil)
					}})
			}))
		}
	}
	if workspace {
		items(menu, true)
	}
	menu.Submenu(tr("Git LFS"), func(sub *ui.Menu) { items(sub, false) })
}

// Remote LFS locks require exactly one unambiguous configured remote.
func (a *app) professionalLFSAvailability(file repository.File, tool bool) (bool, string) {
	_, supported := a.session.(repository.ProfessionalFileLFSSession)
	blocked := !supported || !tool || a.session == nil || a.actionBusy || !a.canMutateGitWorkspace() ||
		a.location.IsRemote() || a.snapshot.Root == "" || file.Path == "" || file.Deleted || file.HasMergeConflicts ||
		file.JJConflict || file.Resolved || a.unsavedFile(file.Path)
	remote := ""
	if len(a.snapshot.Remotes) == 1 {
		remote = a.snapshot.Remotes[0].Name
	}
	return blocked, remote
}
