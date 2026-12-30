package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// The three-way window works on a private draft. Only Apply hands an edit
// back to the original result buffer, through the normal recovery/save path.
func (a *app) openConflictWindow() {
	state, view := a.conflictState, a.conflictView
	if state == nil || view == nil || view.Buffer == nil || !compareUsesNativeWindow(a) || a.actionBusy || state.remoteSave.running {
		return
	}
	if state.child != nil {
		state.child.Focus()
		return
	}
	generation, buffer := a.generation, view.Buffer
	version := buffer.Version()
	baseline := stampLocalFile([]byte(state.text()))
	parent := ui.Current()
	draft := newConflictState(state.path, buffer.String(), state.markerSize)
	draft.selected = state.selected
	draft.clampSelection()
	current, incoming := draft.sidesTexts()
	stages := a.conflictStages
	if stages.Current.Present {
		current = stages.Current.Content
	}
	if stages.Incoming.Present {
		incoming = stages.Incoming.Content
	}
	base, hasBase := stages.Base.Content, stages.Base.Present
	if !hasBase && len(draft.regions) > 0 {
		hasBase = true
		for _, r := range draft.regions {
			if !r.hasBase() {
				hasBase = false
				break
			}
		}
		if hasBase {
			base = draft.baseText()
		}
	}
	width, height, minW, minH := compareWindowDimensions(a.compareParentWindowSize())
	factory := a.compare.windowFactory
	if factory == nil {
		factory = newNativeCompareWindow
	}
	opts := compareWindowSpec{Title: tr("Three-way merge") + " · " + state.path, Width: max(width, 840), Height: max(height, 480), MinWidth: max(minW, 600), MinHeight: max(minH, 360), Parent: a.window}
	settings := a.settings
	syntax := a.panelTheme(nil)
	var child compareWindow
	apply := func(text string) {
		parent.Post(func() {
			if state.child != child {
				return
			}
			if a.generation != generation || a.conflictState != state || a.conflictView != view || view.Buffer != buffer || buffer.Version() != version || a.actionBusy || state.remoteSave.running || view.ReadOnly || !a.canMutateGitWorkspace() {
				a.notify("warning", tr("Cannot apply merge result"), tr("The conflict changed or is busy. Reopen the merge window."))
				return
			}
			// A separate window can remain open while another editor saves
			// the file. Remote writes already check the original SSH stamp.
			if !a.location.IsRemote() {
				if err := checkLocalFileStamp(a.workingFilePath(state.path), baseline, true); err != nil {
					a.notify("warning", tr("Cannot apply merge result"), safeError(err))
					return
				}
			}
			buffer.Edit(editor.Edit{Start: 0, End: buffer.Len(), Text: text})
			a.conflictStageTab = 3
			a.conflictReview = false
			a.syncConflictEdits()
			a.changed()
			child.Close()
		})
	}
	var err error
	child, err = factory(opts, func() {
		win := ui.Current()
		win.SetThemes(themeForSettingsCached(settings, false), themeForSettingsCached(settings, true))
		win.Root().Lang(cjkTextLanguage(normalizeLanguage(settings.Language)))
		revision := ui.NewSignal(0)
		showBase := ui.NewSignal(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.TextColor(s.Palette.Text), s.Gap(6), s.Padding(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(5)).Children(func() {
				if hasBase {
					ui.Button(tr("Base")).Checked(showBase.Get).OnClick(handler(func() { showBase.Set(!showBase.Peek()) }))
				}
				ui.DynamicOn(revision.Get, func(_ int) {
					region, ok := draft.current()
					changed := func() { revision.Set(revision.Peek() + 1) }
					if ok {
						ui.Text(trf("%d / %d", draft.selected+1, len(draft.regions)))
						for _, step := range []int{-1, 1} {
							label := "Previous conflict"
							if step > 0 {
								label = "Next conflict"
							}
							ui.Button(tr(label)).Disabled(draft.selected+step < 0 || draft.selected+step >= len(draft.regions)).OnClick(handler(func() {
								if draft.moveSelection(step) {
									changed()
								}
							}))

						}
						for _, pick := range []struct {
							label string
							side  conflictSide
						}{{"Use current", conflictCurrent}, {"Use base", conflictBase}, {"Use incoming", conflictIncoming}, {"Use both", conflictBoth}} {
							if pick.side == conflictBase && !region.hasBase() {
								continue
							}
							ui.Button(tr(pick.label)).OnClick(handler(func() {
								if draft.resolve(pick.side) {
									changed()
								}
							}))

						}
					} else {
						ui.Text(tr("No conflict markers"))
					}
					ui.Button(tr("Undo resolution")).Disabled(len(draft.undo) == 0).OnClick(handler(func() {
						if draft.undoResolution() {
							changed()
						}
					}))

					ui.Button(tr("Apply")).Disabled(len(draft.undo) == 0).OnClick(handler(func() { apply(draft.text()) }))
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(6)).Children(func() {
				pane := func(label, text string, result bool) {
					ui.Column().Style(s.Basis(0), s.Grow(1), s.MinWidth(0), s.Gap(5)).Children(func() {
						ui.Text(tr(label)).Style(s.TextAlign(s.Center), s.Width(s.Fill))
						v := &editor.State{Buffer: editor.NewBuffer(text), ReadOnly: true, Theme: syntax, LineNumbers: editor.LineNumbersOn, Font: selectedBufferFont(settings.BufferFont, settings.BufferFontSize, settings.BufferFontWeight), LineHeight: float32(settings.BufferLineHeight)}
						v.Buffer.SetLanguage(editor.LanguageFor(draft.path))
						if result {
							v.LineBackgrounds = draft.lineBackgrounds(ui.Untrack(win.Theme))
							v.ScrollTo(draft.selectedLine())
						}
						editor.View(v).Label(tr(label)).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
					})
				}
				ui.DynamicOn(showBase.Get, func(b bool) {
					if b {
						pane("Base", base, false)
					} else {
						pane("Current", current, false)
					}
				})
				ui.DynamicOn(revision.Get, func(_ int) { pane("Result", draft.text(), true) })
				pane("Incoming", incoming, false)
			})
		})
	})
	if err != nil {
		a.notify("error", tr("Three-way merge"), safeError(err))
		return
	}
	state.child = child
	child.OnClosed(func() {
		if state.child == child {
			state.child = nil
		}
	})
	child.Focus()
}
