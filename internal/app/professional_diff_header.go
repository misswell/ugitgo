package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Keep conflict rendering in its own pane while routing ordinary files to the
// professional diff header. The selected file may change without leaving Changes.
func (a *app) professionalDiffOrConflictDetails() {
	ui.DynamicOn(live(func() bool {
		change, ok := a.detailChange()
		return ok && change.file.HasMergeConflicts
	}), func(conflict bool) {
		if conflict {
			a.professionalFileDetailsViewWithConflicts()
			return
		}
		a.professionalFileDetailsView()
	})
}

// The shared editor header pulls its tab strip back to the edge of a
// 16 DIP card. The Changes panel has only 6 DIP above and 10 at each side.
func (a *app) professionalSpecialFileHeader(change changeRow) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(4), s.Padding(0, 0, 4, 0),
		s.When(live(a.diffTabsVisible), s.Padding(changedFileInset-6, changedFileInset-10, 4, changedFileInset-10))).Children(func() {
		a.changedFileHeader(change)
	})
}

// professionalChangedFileHeader keeps the normal Changes toolbar compact while
// retaining the existing editor and conflict-specific controls in those modes.
func (a *app) professionalChangedFileHeader(change changeRow) {
	file := change.file
	ui.DynamicOn(live(func() bool {
		_, editingDiff := a.diffEditing()
		return file.HasMergeConflicts || a.fileEditing || editingDiff
	}), func(special bool) {
		if special {
			a.professionalSpecialFileHeader(change)
			return
		}
		metadata := a.professionalDiffMetadataState(change)
		// The tab strip needs a usable filename even when both index badges
		// are present. Let metadata wrap as a unit before it crowds out the tab.
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(30), s.NoShrink(true), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Wrap(true), s.GapX(8), s.GapY(4), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Grow(1), s.Basis(148), s.MinWidth(0), s.Gap(4), s.Align(s.Center)).Children(func() {
					ui.Text(changeStatusLetter(change)).Style(s.NoShrink(true), s.FontWeight(s.Bold),
						themed(func(t *ui.Theme) s.Attr { return s.TextColor(statusColor(t, file)) }))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						a.diffTabStripWith(nil)
						ui.Show(live(func() bool { return !a.diffTabsVisible() }), func() {
							ui.Text(file.Path).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).Tooltip(file.Path)
						})
					})
				})
				ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Wrap(true), s.Gap(4), s.Align(s.Center)).Children(func() {
					professionalDiffMetadataEncoding(metadata)
					// Pending selection is independent from the real Git index.
					ui.DynamicOn(live(func() [2]bool {
						if !a.professionalPendingIndependent() {
							return [2]bool{change.staged, !change.staged}
						}
						indexFile, ok := a.professionalSnapshotFile(file.Path)
						if !ok {
							indexFile = file
						}
						return [2]bool{indexFile.Staged, indexFile.Unstaged}
					}), func(state [2]bool) {
						if state[0] {
							pillBadge(tr("Staged"))
						}
						if state[1] {
							pillBadge(tr("Unstaged"))
						}
					})
					ui.DynamicOn(live(func() [2]int {
						added, deleted := a.lineCounts(file)
						return [2]int{added, deleted}
					}), func(counts [2]int) {
						if counts[0] > 0 || counts[1] > 0 {
							fileDiffStatCounts(file.Path, counts[0], counts[1], false)
						}
					})
				})
			})
			a.expandDiffButton()
		})
		a.blameTabs(func() string { return file.Path })
		window := ui.Current()
		a.keyboardBar("options", ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(4), s.Wrap(true), s.Padding(4, 0), s.NoShrink(true)), func() {
			ui.Show(func() bool { return window.Size().Get().Width >= 1100 }, func() {
				ui.Show(liveBool(func() bool {
					current, ok := a.detailChange()
					return a.diffEditAvailable(file.Path) || a.staleDiff() != nil && ok && diffEditable(current)
				}), func() {
					iconButton("Edit in diff", "Edit the file here, with its changes marked", editIcon, nil, a.startDiffEdit)
				})
				if !file.Deleted {
					a.fileEditorButton(file)
				}
			})
			ui.Show(live(a.wholeFileAvailable), func() {
				for _, mode := range []struct {
					label string
					whole bool
				}{{"File view", true}, {"Diff view", false}} {
					mode := mode
					tip := mode.label
					if mode.whole {
						tip = wholeFileTooltip
					}
					button := professionalDiffTextButton(mode.label, tip)
					button.Style(selectedButtonLook(liveBool(func() bool { return a.diffWholeFile == mode.whole })))
					button.OnClick(handler(func() {
						if a.diffWholeFile != mode.whole {
							a.toggleWholeFile()
						}
					}))
				}
			})
			a.diffLayoutButton()
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(a.changedFileHunkNavigationControls)
			ui.Show(func() bool { return window.Size().Get().Width >= 1100 }, a.diffWrapButton)
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
				professionalDiffTextButton("Blame", "Show line blame for this file").
					Disabled(liveBool(func() bool { return file.Deleted || a.actionBusy || a.session == nil })).
					OnClick(handler(a.beginBlame))
				professionalDiffTextButton("File history", "Show the history of this file").
					Disabled(liveBool(func() bool { return a.actionBusy || a.session == nil })).
					OnClick(handler(func() { a.findFileHistories(file.Path) }))
			})
			a.professionalDiffMore(change)
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
				a.exportDiffButton()
				a.fileActionsMenu(file)
			})
		})
		a.professionalDiffMetadataSides(metadata, change)
		if file.PreviousPath != "" {
			ui.Text(trf("Renamed from %s", file.PreviousPath)).Style(s.Padding(2, 0, 4, 0), s.TextColor(s.Palette.TextMuted), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).Tooltip(file.PreviousPath)
		}
	})
}

func professionalDiffTextButton(label, tooltip string) ui.Element {
	return navButton(tr(label)).Tooltip(tr(tooltip)).Style(s.Padding(4, 6), s.NoShrink(true), cockpitRadius(0))
}

// The popover contains the existing controls, so their state and actions stay
// shared with all other diff views without introducing new application state.
func (a *app) professionalDiffMore(change changeRow) {
	file := change.file
	open := ui.NewSignal(false)
	button := navButtonBase().Label(tr("More diff options")).Tooltip(tr("More diff options"))
	button.Style(s.Padding(5), cockpitRadius(0), iconFrame(), classicBevel(true), iconButtonSize(), s.Hover(s.Background(s.Palette.SurfaceHover)))
	button.Children(func() { ui.Text("⋯").Style(s.FontSize(16)) })
	button.OnClick(handler(func() { open.Set(!open.Peek()) }))
	ui.Popover(button, open, func(panel ui.Element) {
		panel.Role(ui.RoleDialog).Label(tr("More diff options")).Style(s.Padding(8), s.Gap(6))
		if a.pageFileToolContext() && !file.Resolved && !file.JJConflict {
			run := a.pageFileToolAction(change, false)
			navButton(tr("External diff")).Disabled(liveBool(func() bool { return a.actionBusy })).OnClick(handler(func() {
				open.Set(false)
				run()
			}))
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Wrap(true)).Children(func() {
			a.diffWhitespaceButton()
			a.wholeFileButton()
			a.diffWrapButton()
			a.exportDiffButton()
			ui.Show(liveBool(func() bool {
				change, ok := a.detailChange()
				return a.diffEditAvailable(file.Path) || a.staleDiff() != nil && ok && diffEditable(change)
			}), func() {
				iconButton("Edit in diff", "Edit the file here, with its changes marked", editIcon, nil, a.startDiffEdit)
			})
			if !file.Deleted {
				a.fileEditorButton(file)
			}
		})
	})
}
