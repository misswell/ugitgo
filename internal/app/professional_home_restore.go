package app

import (
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Load saved locations off the UI thread; a closed or replaced picker ignores the result.
func (a *app) openProfessionalRestoreRepositories(home *professionalHomeState) {
	home.restoreSelected = make(map[string]bool)
	home.restoreSaved = nil
	home.restoreSequence++
	sequence := home.restoreSequence
	home.restoreOpen.Set(true)
	dir := a.dataDir()
	if dir == "" {
		return
	}
	go func() {
		defer a.recoverBackground()
		saved := loadSavedTabs(filepath.Join(dir, "open-tabs.json"))
		a.update(func() {
			if !home.restoreOpen.Peek() || home.restoreSequence != sequence {
				return
			}
			home.restoreSaved = saved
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
		home.restoreSelected = make(map[string]bool)
	}
	a.actionDialog(liveBool(home.restoreOpen.Get), 620, "Restore repositories", closeDialog, func(_, _ ui.Element) {
		a.dialogHeader(folderOpenIcon, tr("Restore repositories"), func() string {
			return tr("Select known repositories to reopen. Git history and files are not changed.")
		}, "Close restore repositories", closeDialog)
		// A late saved-session read must not reopen a group the user collapsed.
		savedExpanded, recentExpanded := ui.NewSignal(true), ui.NewSignal(true)
		ui.DynamicOn(live(func() int { return home.restoreRevision }), func(_ int) {
			var saved, recent []string
			seen := make(map[string]bool)
			for _, tab := range home.restoreSaved {
				seen[cleanRecentPath(tab.Path)] = true
				saved = append(saved, tab.Path)
			}
			for _, repo := range a.recentRepositories {
				key := cleanRecentPath(repo.Path)
				if repo.EditorOnly || seen[key] {
					continue
				}
				seen[key] = true
				recent = append(recent, repo.Path)
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(340), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					a.professionalRestoreGroup(home, savedExpanded, tr("Previously open repositories"), tr("No saved open repositories"), saved)
					a.professionalRestoreGroup(home, recentExpanded, tr("Recent repositories"), tr("No other recent repositories"), recent)
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			dialogSecondaryButton(tr("Cancel")).OnClick(handler(closeDialog))
			navPrimaryButton(tr("Restore")).Label(tr("Restore selected repositories")).Disabled(liveBool(func() bool { return a.openTab == nil || len(home.restoreSelected) == 0 })).OnClick(handler(func() {
				var paths []string
				for path, selected := range home.restoreSelected {
					if selected {
						paths = append(paths, path)
					}
				}
				closeDialog()
				for _, path := range paths {
					a.openTab(path, openGitOnly)
				}
			}))
		})
	})
}

func (a *app) professionalRestoreGroup(home *professionalHomeState, expanded *ui.Signal[bool], title, empty string, paths []string) {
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
	button.OnClick(handler(func() { expanded.Set(!expanded.Peek()) }))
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
	recordedInput(ui.Checkbox(selected, path)).Tooltip(path)
}
