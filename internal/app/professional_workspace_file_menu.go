package app

import (
	"context"
	"path"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/FleetingEcho/lazygitGo/internal/safego"
	"github.com/egoist/mygo/ui"
)

// Discard is available only for a changed file in the current Git snapshot.
// A menu can outlive that snapshot, so do not act on a replacement repository.
func (a *app) professionalWorkspaceDiscardItem(menu *ui.Menu, path string) {
	file, found := a.professionalSnapshotFile(path)
	if !found || !a.canMutateGitWorkspace() {
		return
	}
	root, generation, snapshot := a.snapshot.Root, a.generation, a.snapshotSeq
	disabled := a.actionBusy || a.session == nil || file.HasMergeConflicts || file.JJConflict || file.Resolved || a.unsavedFile(path)
	menu.Item(tr("Discard changes")).Disabled(disabled).OnClick(a.on(func() {
		if !disabled && a.snapshot.Root == root && a.generation == generation && a.snapshotSeq == snapshot && !a.unsavedFile(path) {
			a.confirmDiscardFile(file)
		}
	}))
	menu.Separator()
}

// professionalIgnoreMenu is shared by workspace and changes menus. Its
// caller owns the placement and separators in each menu.
func (a *app) professionalIgnoreMenu(menu *ui.Menu, file repository.File) {
	capability, supported := a.session.(repository.IgnoreUntrackSession)
	blocked := !supported || !a.canMutateGitWorkspace() || a.actionBusy || !file.Tracked || file.Staged || file.HasMergeConflicts || file.JJConflict || file.Resolved || a.unsavedFile(file.Path)
	root, generation, snapshot := a.snapshot.Root, a.generation, a.snapshotSeq
	current := func() bool {
		return a.snapshot.Root == root && a.generation == generation && a.snapshotSeq == snapshot && !a.actionBusy
	}
	services := currentServices()
	begin := func(extension bool) {
		if blocked || !current() || a.confirm != nil {
			return
		}
		ctx := a.repositoryWork.Context()
		safego.Go(func() {
			plan, err := capability.PreviewIgnoreUntrack(ctx, file.Path, extension)
			services.Post(func() {
				if ctx.Err() != nil || !current() || a.confirm != nil {
					return
				}
				if err != nil {
					a.notify("error", tr("Cannot ignore and stop tracking"), safeError(err))
					return
				}
				for _, name := range plan.Tracked {
					if a.unsavedFile(name) {
						a.notify("warning", tr("Unsaved changes"), name)
						return
					}
				}
				detail := tr("The following tracked files will be removed from the index. Their local contents will be kept:") + "\n" + strings.Join(plan.Tracked, "\n")
				if len(plan.Untracked) > 0 {
					detail += "\n\n" + tr("The following untracked files will also be hidden by the ignore rule:") + "\n" + strings.Join(plan.Untracked, "\n")
				}
				detail += "\n\n" + trf("Ignore rule: %s", plan.Rule)
				a.askConfirm(confirmRequest{title: "Ignore and stop tracking", message: tr("Review the affected files before continuing."), detail: detail, confirmLabel: "Ignore and stop tracking", destructive: true,
					run: func() {
						if !current() {
							return
						}
						for _, name := range plan.Tracked {
							if a.unsavedFile(name) {
								a.notify("warning", tr("Unsaved changes"), name)
								return
							}
						}
						a.beginRepositoryActionMessage(tr("Ignored and stopped tracking"), file.Path, func(ctx context.Context, session repository.Session) error {
							capability, ok := session.(repository.IgnoreUntrackSession)
							if !ok {
								return context.Canceled
							}
							return capability.ApplyIgnoreUntrack(ctx, plan)
						}, nil)
					}})
			})
		})
	}
	menu.Item(tr("Ignore file and stop tracking")).Disabled(blocked).OnClick(a.on(func() { begin(false) }))
	ext := path.Ext(file.Path)
	validExt := len(ext) > 1 && strings.Trim(ext[1:], "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-") == ""
	menu.Item(trf("Ignore %s and stop tracking", ext)).Disabled(blocked || !validExt).OnClick(a.on(func() { begin(true) }))
}
