package app

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/FleetingEcho/lazygitGo/internal/safego"
	"github.com/egoist/mygo/ui"
)

// The independent list remaps Staged for presentation. Use real file flags
// for file actions and never let a stale pending command fall through to Git.
func (a *app) professionalChangeRowMenu(menu *ui.Menu, index int, services uiServices) {
	if index < 0 || index >= len(a.changeRows) {
		return
	}
	change := a.changeRows[index]
	switch {
	case change.groupHeader:
		menu.Item(change.groupAction()).OnClick(handler(func() { a.toggleProfessionalChangeGroup(change) }))
		return
	case change.isDirectory():
		a.changeDirectoryMenu(menu, change.treeScope(), change.directory, services)
		return
	case !change.isFile():
		return
	}
	if a.settings.ClassicLayout || a.jjMode() {
		a.fileRowMenu(menu, index, services)
		return
	}
	file, ok := a.professionalSnapshotFile(change.file.Path)
	if !ok {
		return
	}
	if !a.professionalPendingAvailable() {
		a.fileRowMenu(menu, index, services, true)
		menu.Separator()
		a.professionalTrackingMenu(menu, file, false)
		a.professionalChangeLocationMenu(menu, services, file, false)
		return
	}
	independent := a.professionalPendingIndependent()
	a.professionalChangeDiscardMenuItem(menu, file)
	if independent {
		pick := a.professionalPickChanges(file.Path, change.staged)
		label := "Add to pending commit"
		if change.staged {
			label = "Remove from pending commit"
		}
		title := tr(label)
		if len(pick.paths) > 1 && !a.changeBatchOf(change.staged).mode {
			title = trf("Add %d selected files to pending commit", len(pick.paths))
			if change.staged {
				title = trf("Remove %d selected files from pending commit", len(pick.paths))
			}
		}
		menu.Item(title).Disabled(len(pick.paths) == 0 || file.Resolved).OnClick(handler(func() {
			if !pick.current(a) {
				return
			}
			if pick.batch {
				a.dropProfessionalPending(pick, !pick.pending)
				return
			}
			if !pick.pending && a.unsavedFile(file.Path) {
				a.notify("warning", tr("Unsaved changes"), file.Path)
				return
			}
			a.professionalPendingToggleFile(file, !pick.pending)
		}))
		if !change.staged {
			a.professionalChangeGroupMenu(menu, pick)
		}
	} else {
		// Explicit index mode must name the real operation. Keep the existing
		// partial-staging confirmation and reject commands from an old menu.
		label := "Stage"
		if change.staged {
			label = "Unstage"
		}
		generation, snapshot, mode := a.generation, a.snapshotSeq, a.professionalPending.modeRevision
		menu.Item(tr(label)).Shortcut(a.menuKey("Changes", 0, ui.KeySpace)).
			Disabled(a.actionBusy || a.changeBatchOf(change.staged).mode || file.Resolved).
			OnClick(handler(func() {
				if generation == a.generation && snapshot == a.snapshotSeq && mode == a.professionalPending.modeRevision &&
					a.workspaceTab == sectionChanges && a.professionalPendingIndexMode() {
					a.professionalToggleChange(change)
				}
			}))
	}
	menu.Separator()
	a.professionalTrackingMenu(menu, file, false)
	a.pageFileToolMenu(menu, change)
	a.wholeFileMenuItem(menu)
	a.workingTreeFileMenu(menu, file, false, false, nil)
	if _, able := a.session.(changesPatchSession); able {
		menu.Item(tr("Download as patch")).Disabled(a.actionBusy).OnClick(handler(func() {
			if !independent {
				a.downloadFileChanges(file, change.staged)
				return
			}
			a.downloadChanges(filepath.Base(file.Path), repository.BothSides, file)
		}))
	}
	review := "Mark reviewed"
	reviewed := a.review.files[file.Path]
	if reviewed {
		review = "Mark unreviewed"
	}
	menu.Item(tr(review)).Shortcut(a.menuKey("Changes", 0, ui.KeyR)).Disabled(a.actionBusy).
		OnClick(handler(func() { a.setFileReviewed(change.file, !reviewed) }))
	menu.Item(tr("Send file to worktree")).Disabled(a.actionBusy || len(courierDestinations(a.snapshot)) == 0).
		OnClick(handler(func() { a.beginWorkingTreeCourier(file, nil, trf("File · %s", file.Path)) }))
	menu.Item(tr("Find file histories")).Disabled(a.actionBusy).OnClick(handler(func() { a.findFileHistories(file.Path) }))
	menu.Separator()
	a.professionalChangeLocationMenu(menu, services, file, true)
}

func (a *app) professionalTrackingMenu(menu *ui.Menu, file repository.File, workspace bool) {
	if a.jjMode() || !a.canMutateGitWorkspace() {
		return
	}
	a.professionalLFSMenu(menu, file, workspace)
	a.professionalIgnoreMenu(menu, file)
	menu.Separator()
}

// The command always discards the entire file, including its staged side.
func (a *app) professionalChangeDiscardMenuItem(menu *ui.Menu, file repository.File) {
	if !a.canMutateGitWorkspace() {
		return
	}
	generation, snapshot := a.generation, a.snapshotSeq
	menu.Item(tr("Discard changes")).Shortcut(a.menuKey("Changes", 0, ui.KeyD)).
		Disabled(a.actionBusy || a.session == nil || file.HasMergeConflicts || file.JJConflict || file.Resolved || a.unsavedFile(file.Path)).
		OnClick(handler(func() {
			if generation == a.generation && snapshot == a.snapshotSeq && a.workspaceTab == sectionChanges && !a.unsavedFile(file.Path) {
				a.confirmDiscardFile(file)
			}
		}))
	menu.Separator()
}

func (a *app) professionalChangeLocationMenu(menu *ui.Menu, services uiServices, file repository.File, editors bool) {
	root, generation, snapshot := a.snapshot.Root, a.generation, a.snapshotSeq
	ctx := a.repositoryWork.Context()
	current := func() bool {
		return ctx.Err() == nil && a.generation == generation && a.snapshotSeq == snapshot &&
			a.snapshot.Root == root && a.workspaceTab == sectionChanges
	}
	menu.Submenu(tr("Copy file path"), func(sub *ui.Menu) {
		sub.Item(tr("Repository-relative path")).OnClick(handler(func() {
			if current() {
				a.notifyCopied(services, "relative path", file.Path)
			}
		}))
		sub.Item(tr("Absolute path")).Disabled(root == "").OnClick(handler(func() {
			if current() {
				a.notifyCopied(services, "absolute path", a.repositoryPath(file.Path))
			}
		}))
	})
	unavailable := file.Deleted || file.Path == "" || !validProfessionalWorkspaceDir(file.Path)
	menu.Item(tr("Show in repository tree")).Disabled(unavailable).OnClick(handler(func() {
		if current() && !unavailable {
			a.revealProfessionalWorkspaceFile(file.Path)
		}
	}))
	local := !unavailable && !a.location.IsRemote() && filepath.IsAbs(root)
	withLocalFile := func(open func(string)) {
		if !local || !current() {
			return
		}
		safego.Go(func() {
			if ctx.Err() != nil {
				return
			}
			name, err := professionalChangeLocalFile(root, file.Path)
			services.Post(func() {
				if !current() || a.location.IsRemote() {
					return
				}
				if err != nil {
					a.notify("error", tr("Could not open the file"), safeError(err))
					return
				}
				open(name)
			})
		})
	}
	menu.Item(tr(fileManagerName())).Disabled(!local).OnClick(handler(func() {
		withLocalFile(func(name string) {
			if runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
				name = filepath.Dir(name)
			}
			safego.Go(func() {
				if ctx.Err() != nil {
					return
				}
				if err := revealInFileManager(name); err != nil {
					services.Post(func() {
						if current() {
							a.notify("error", tr("Cannot show this folder"), safeError(err))
						}
					})
				}
			})
		})
	}))
	if editors {
		menu.Item(tr("Open in built-in editor")).Disabled(unavailable).OnClick(handler(func() {
			if current() {
				a.openGitFileInBuiltInEditor(root, file.Path)
			}
		}))
		menu.Submenu(tr("Open in external editor"), func(sub *ui.Menu) {
			a.externalEditorItems(sub, func(command string) {
				withLocalFile(func(name string) { a.launchEditorCommand(command, name, 0) })
			})
		}).Disabled(!local)
	}
	menu.Item(tr("Open with default application")).Disabled(!local).OnClick(handler(func() {
		withLocalFile(func(name string) {
			services.context.OpenURLThen(languageServerFileURI(name), safeEvent(func(err error) {
				if err != nil && current() {
					a.notify("error", tr("Could not open the file"), safeError(err))
				}
			}))
		})
	}))
}

// Only local, regular worktree files may be passed to a desktop application.
func professionalChangeLocalFile(root, relative string) (string, error) {
	if !filepath.IsAbs(root) || !filepath.IsLocal(relative) || !validProfessionalWorkspaceDir(relative) {
		return "", os.ErrInvalid
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	name := ""
	target := filepath.FromSlash(relative)
	for part := range strings.SplitSeq(relative, "/") {
		name = filepath.Join(name, part)
		info, err := dir.Lstat(name)
		if err != nil {
			return "", err
		}
		if name == target && !info.Mode().IsRegular() || name != target && !info.IsDir() {
			return "", os.ErrInvalid
		}
	}
	return filepath.Join(root, name), nil
}
