package app

import (
	"os"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Load saved locations off the UI thread; a closed or replaced picker ignores the result.
func (a *app) openProfessionalRestoreRepositories(home *professionalHomeState) {
	home.restoreSelected = make(map[string]bool)
	home.restoreSaved = nil
	home.restoreTime = ""
	home.restoreSequence++
	sequence := home.restoreSequence
	home.restoreOpen.Set(true)
	dir := a.dataDir()
	if dir == "" {
		return
	}
	go func() {
		defer a.recoverBackground()
		file := filepath.Join(dir, "open-tabs.json")
		saved := loadSavedTabs(file)
		var stamp string
		if info, err := os.Stat(file); err == nil && len(saved) > 0 {
			stamp = info.ModTime().Local().Format("2006-01-02 15:04:05")
		}
		a.update(func() {
			if !home.restoreOpen.Peek() || home.restoreSequence != sequence {
				return
			}
			home.restoreSaved = saved
			home.restoreTime = stamp
			home.restoreRevision++
		})
	}()
}

// The picker reopens known locations only; it does not invoke repository
// recovery, change refs, or restore a worktree snapshot.
func (a *app) professionalRestoreRepositoriesDialog(home *professionalHomeState) {
	closeDialog := func() {
		home.restoreSequence++
		home.restoreOpen.Set(false)
		home.focusRestore = true
		home.restoreSelected = make(map[string]bool)
	}
	a.actionDialog(liveBool(home.restoreOpen.Get), 620, "Restore repositories", closeDialog, func(_, _ ui.Element) {
		a.dialogHeader(folderOpenIcon, tr("Restore repositories"), func() string {
			return tr("Select known repositories to reopen. Git history and files are not changed.")
		}, "Close restore repositories", closeDialog)
		// Only the current saved session has a timestamp. Keep the recent list
		// available as a separate source, never label it as an earlier snapshot.
		expanded := ui.NewSignal(false)
		recent := ui.NewSignal(false)
		usingRecent := liveBool(func() bool { return recent.Get() || len(home.restoreSaved) == 0 })
		switchSource := func(useRecent bool) {
			if useRecent != usingRecent() {
				home.restoreSelected = make(map[string]bool)
				expanded.Set(false)
			}
			recent.Set(useRecent)
		}
		var paths []string
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.MinHeight(160), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Width(208), s.NoShrink(true), s.Gap(8)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MinHeight(30), s.Justify(s.Center)).Children(func() {
					ui.Text(tr("Previously open repositories")).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.MaxLines(2), s.Ellipsis("…"))
				})
				ui.Show(live(func() bool { return len(home.restoreSaved) > 0 }), func() {
					snapshot := navButtonBase().Label(tr("Previously open repositories")).Checked(func() bool { return !usingRecent() }).
						Style(s.Width(s.Fill), s.Height(30), s.Padding(0, 8), s.Align(s.Center), s.Justify(s.Center)).
						OnClick(handler(func() { switchSource(false) }))
					snapshot.Children(func() {
						ui.Text(live(func() string {
							if home.restoreTime != "" {
								return home.restoreTime
							}
							return tr("Previously open repositories")
						})).Style(s.SingleLine(true), s.Ellipsis("…"))
					})
				}, func() { ui.Text(tr("No saved open repositories")).Style(s.TextColor(s.Palette.TextMuted)) })
				navButton(tr("Recent repositories")).Checked(usingRecent).Style(s.Width(s.Fill), s.Height(30)).
					OnClick(handler(func() { switchSource(true) }))
			})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				type restoreSource struct {
					recent   bool
					revision int
				}
				ui.DynamicOn(live(func() restoreSource {
					if usingRecent() {
						return restoreSource{recent: true}
					}
					return restoreSource{revision: home.restoreRevision}
				}), func(source restoreSource) {
					paths = nil
					seen := make(map[string]bool)
					add := func(path string) {
						key := cleanRecentPath(path)
						if path != "" && !seen[key] {
							seen[key] = true
							paths = append(paths, path)
						}
					}
					if source.recent {
						for _, repo := range a.recentRepositories {
							if !repo.EditorOnly {
								add(repo.Path)
							}
						}
					} else {
						for _, tab := range home.restoreSaved {
							add(tab.Path)
						}
					}
					ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(320), s.MinHeight(0), s.MinWidth(0)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.Padding(0, 8, 0, 0)).Children(func() {
							a.professionalRestoreGroup(home, expanded, tr("Default"), tr("No other recent repositories"), paths, func() {
								// Once the user expands Recent, a late session read cannot switch sources.
								if source.recent {
									recent.Set(true)
								}
							})
						})
					})
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(8)).Children(func() {
			dialogSecondaryButton(tr("Cancel")).Style(s.Height(30), s.MinWidth(80)).OnClick(handler(closeDialog))
			navPrimaryButton(tr("OK")).Label(tr("Restore selected repositories")).Style(s.Height(30), s.MinWidth(80)).Disabled(liveBool(func() bool { return a.openTab == nil || len(home.restoreSelected) == 0 })).OnClick(handler(func() {
				var selected []string
				for _, path := range paths {
					if home.restoreSelected[path] {
						selected = append(selected, path)
					}
				}
				closeDialog()
				for _, path := range selected {
					a.openTab(path, openGitOnly)
				}
			}))
		})
	})
}

func (a *app) professionalRestoreGroup(home *professionalHomeState, expanded *ui.Signal[bool], title, empty string, paths []string, choose func()) {
	button := navButtonBase().Label(title).Checked(expanded.Get).
		Style(s.Width(s.Fill), s.Height(30), s.Padding(0, 8), s.Gap(8), s.Align(s.Center),
			s.Justify(s.Start), s.BorderWidth(0), classicBevel(false), homeButtonHover(s.Palette.SurfaceHover))
	button.Children(func() {
		ui.DynamicOn(expanded.Get, func(open bool) {
			icon := chevronRightIcon
			if open {
				icon = chevronDownIcon
			}
			ui.Icon(icon).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.Text(title).Style(s.FontWeight(s.Bold))
		// Keep pending selections visible even when the checkboxes are folded.
		ui.Text(live(func() string {
			n := 0
			for _, path := range paths {
				if home.restoreSelected[path] {
					n++
				}
			}
			if n == 0 {
				return ""
			}
			return trf("%d selected", n)
		})).Style(s.TextColor(s.Palette.TextMuted))
	})
	button.OnClick(handler(func() { choose(); expanded.Set(!expanded.Peek()) }))
	button.OnKey(safeEventBool(func(e ui.KeyEvent) bool {
		if e.Mods != 0 || e.Key != ui.KeyLeft && e.Key != ui.KeyRight {
			return false
		}
		choose()
		expanded.Set(e.Key == ui.KeyRight)
		return true
	}))
	ui.Show(expanded.Get, func() {
		if len(paths) == 0 {
			ui.Text(empty).Style(s.TextColor(s.Palette.TextMuted))
		}
		for _, path := range paths {
			a.professionalRestoreChoice(home, path)
		}
	})
}

func (a *app) professionalRestoreChoice(home *professionalHomeState, path string) {
	selected := bindFunc(func() bool { return home.restoreSelected[path] }, func(on bool) {
		if on {
			home.restoreSelected[path] = true
		} else {
			delete(home.restoreSelected, path)
		}
		redraw()
	})
	// Keep the original, full accessible name and the entire row clickable.
	recordedInput(ui.Checkbox(selected, "")).Label(path).Tooltip(path).
		Style(s.Width(s.Fill), s.MinWidth(0), s.Height(28), s.Padding(0, 8), s.Align(s.Center)).
		Children(func() {
			ui.Text(path).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		})
}
