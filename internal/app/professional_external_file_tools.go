package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const fileToolPageUnavailable = "Select a complete local text diff or a three-stage conflict in Changes."

// A completed merge belongs to its source repository even when another file
// is selected. Export always names the original file and creates a new copy.
type pageFileToolActivity struct {
	root       string
	generation uint64
	*fileToolActivity
}

func (a *app) currentPageFileTools() *pageFileToolActivity {
	job := a.pageFileTools
	if job == nil || job.root != a.snapshot.Root || job.generation != a.generation {
		return nil
	}
	return job
}

func (a *app) pageFileToolStatus() {
	ui.DynamicOn(live(a.currentPageFileTools), func(job *pageFileToolActivity) {
		if job == nil {
			return
		}
		attached := func() bool { return a.currentPageFileTools() == job }
		ui.Show(func() bool {
			return job.busy.Get() || job.merged.Get() != nil || job.message.Get() != ""
		}, func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Show(job.busy.Get, func() { ui.Text(tr("Running…")) })
				a.fileToolResultControls(job.fileToolActivity, attached)
				ui.Show(func() bool {
					return !job.busy.Get() && job.message.Get() != "" && (job.merged.Get() == nil || job.message.Get() != tr("Done"))
				}, func() {
					ui.Text(job.message.Get).Selectable().Style(s.MinWidth(0), s.TextColor(s.Palette.TextMuted))
					navButton(tr("Close")).OnClick(handler(func() { job.message.Set("") }))
				})
			})
		})
	})
}

func (a *app) pageFileToolContext() bool {
	return a.professionalShellActive() && a.workspaceTab == sectionChanges && a.session != nil &&
		a.snapshot.Root != "" && !a.location.IsRemote() && !a.professionalChangesStashOpen && !a.fileEditing &&
		(a.repositoryWatchActive == nil || a.repositoryWatchActive()) &&
		(a.shellOverlayOpen == nil || !a.shellOverlayOpen())
}

func (a *app) externalDiffKeyAllowed() bool {
	_, editing := a.diffEditing()
	return a.pageFileToolContext() && !a.settings.DisableShortcuts && !a.keyIsCustomized(ui.Cmd, ui.KeyD) &&
		!a.modalOpen() && a.keyEdit.idle() &&
		!a.textFocused() && !a.terminalFocused() && !editing && !a.typingInLockedDiff()
}

// Bind the row and repository when the menu/shortcut is collected. Never
// substitute the detail pin, another row, or the other side of the same file.
func (a *app) pageFileToolAction(change changeRow, shortcut bool) func() {
	generation, root := a.generation, a.snapshot.Root
	matches := func() bool {
		current, ok := a.selectedChange()
		return ok && current.file.Path == change.file.Path && current.sideKey() == change.sideKey() &&
			current.file.HasMergeConflicts == change.file.HasMergeConflicts && !current.file.Resolved && !current.file.JJConflict &&
			a.generation == generation && a.snapshot.Root == root && a.pageFileToolContext()
	}
	return func() {
		if !matches() || a.paletteBlocked() || shortcut && (change.file.HasMergeConflicts || !a.externalDiffKeyAllowed()) {
			return
		}
		job := a.currentPageFileTools()
		if job == nil {
			job = &pageFileToolActivity{root, generation, newFileToolActivity()}
			a.pageFileTools = job
		}
		a.confirmFileTool(job.fileToolActivity, func() (fileToolSnapshot, bool) {
			if !matches() || a.paletteBlocked() {
				return fileToolSnapshot{}, false
			}
			return a.selectedFileToolSnapshot()
		}, fileToolPageUnavailable, func() bool { return a.currentPageFileTools() == job })
	}
}

func (a *app) pageFileToolMenu(menu *ui.Menu, change changeRow) {
	if !a.pageFileToolContext() || change.file.Resolved || change.file.JJConflict {
		return
	}
	label := tr("External diff")
	if change.file.HasMergeConflicts {
		label = tr("External merge")
	}
	menu.Item(label).Disabled(a.actionBusy).OnClick(handler(a.pageFileToolAction(change, false)))
}
