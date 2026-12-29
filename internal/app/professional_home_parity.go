package app

import (
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/egoist/mygo"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	professionalHomeLeftWidth       float32 = 180
	professionalHomeCenterWidth     float32 = 500
	professionalHomeActionHeight    float32 = 36
	professionalHomeActionGap       float32 = 20
	professionalHomeRowHeight       float32 = 31
	professionalHomePageRows                = 10
	professionalHomeListHeight      float32 = professionalHomePageRows * professionalHomeRowHeight
	professionalManagerHeaderHeight float32 = 50
	professionalManagerSidebarWidth float32 = 140
	professionalManagerButtonWidth  float32 = 100
	professionalManagerButtonHeight float32 = 39
	professionalManagerMainMaxWidth float32 = 860
	professionalManagerRowHeight    float32 = 60
)

func (a *app) professionalPickerPage(home *professionalHomeState, topInset float32) {
	if resume := home.resumeGitHub; resume != nil {
		home.resumeGitHub = nil
		a.resumeGitHubCheckout(home, resume)
	}
	ui.Watch(live(func() bool { return a.professionalManagerRequested }), func(requested, _ bool) {
		if !requested {
			return
		}
		a.professionalManagerRequested = false
		if !home.managerOpen.Peek() && (a.state == stateEmpty || a.state == stateError) {
			a.resumeProfessionalManager(home)
		}
	})
	ui.Watch(live(func() bool { return a.professionalCloneURLRequested }), func(requested, _ bool) {
		if !requested {
			return
		}
		a.professionalCloneURLRequested = false
		if a.state == stateEmpty || a.state == stateError {
			a.openProfessionalCloneURLManager(home)
		}
	})
	ui.OnCleanup(safeEvent0(func() {
		home.openBrowseSeq++
		home.clonePrefsSeq++
		if home.cloneTab.Peek() == professionalCloneGitHub {
			if a.state == stateCloning && home.managerOpen.Peek() && home.managerSection.Peek() == professionalManagerClone {
				home.resumeGitHub = a.clonePicker.github
			}
			a.clonePicker.stop()
		}
		if a.professionalHomeManagerOpen {
			a.professionalHomeManagerOpen = false
		}
		if a.cloneOpen && a.state != stateCloning {
			a.closeCloneForm()
		}
	}))
	a.syncRecent()
	a.syncProfessionalRecent(home)
	addWindowKeys(pageKeysRank, func(_ shortcutDefinition, run func()) { run() }, func(bind keyBinder) {
		if a.state == stateCloning || a.state == stateLoading || home.restoreOpen.Peek() || home.groupEdit.Peek() ||
			a.shellOverlayOpen != nil && a.shellOverlayOpen() {
			return
		}
		manager := home.managerOpen.Peek()
		bind(ui.Cmd, ui.KeyK, shortcut("home/search", "Cmd+K", tr("Focus repository search")), func() {
			if manager {
				if home.managerSearch.Valid() {
					home.managerSearch.Focus()
				}
				return
			}
			if home.homeSearch.Valid() {
				home.homeSearch.Focus()
			}
		})
		if manager {
			bind(0, ui.KeyEscape, shortcut("home/manager-close", "Esc", tr("Close repository manager")), func() {
				a.closeProfessionalManager(home)
			})
			if home.managerSection.Peek() == professionalManagerOpen &&
				home.openView.Peek() != professionalOpenPath {
				bind(0, ui.KeyUp, shortcutDefinition{}, func() { a.moveRecentSelection(home, -1) })
				bind(0, ui.KeyDown, shortcutDefinition{}, func() { a.moveRecentSelection(home, 1) })
			}
			return
		}
		if !a.hasRecentHistory() || len(a.professionalRecentOrder(home)) == 0 {
			return
		}
		bind(0, ui.KeyUp, shortcutDefinition{}, func() { a.moveRecentSelection(home, -1) })
		bind(0, ui.KeyDown, shortcutDefinition{}, func() { a.moveRecentSelection(home, 1) })
	})

	root := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
	a.observeClicks(root).Children(func() {
		a.homeBackgroundView()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.DynamicOn(live(home.managerOpen.Get), func(manager bool) {
					if manager {
						a.professionalRepositoryManagerView(home)
						return
					}
					a.professionalHomeView(home, topInset)
				})
			})
			a.professionalStatusBar()
		})
		a.professionalRestoreRepositoriesDialog(home)
		a.professionalNewGroupDialog(home)
		ui.AfterFrame(safeEvent0(func() {
			if home.managerOpen.Peek() {
				return
			}
			if home.focusMore {
				home.focusMore = false
				if home.moreButton.Valid() {
					home.moreButton.Focus()
				} else {
					home.homeSearch.Focus()
				}
			}
			if home.focusRestore && !home.restoreOpen.Peek() {
				home.focusRestore = false
				home.restoreButton.Focus()
			}
		}))
	})
}

func (a *app) professionalHomeView(home *professionalHomeState, topInset float32) {
	window := ui.Current()
	ui.DynamicOn(live(func() int {
		width := window.Size().Get().Width
		if width >= 740 {
			return 3
		}
		if width >= 540 {
			return 2
		}
		return 1
	}), func(columns int) {
		top := func() float32 {
			// The shell includes a divider in the toast inset, while the
			// title bar already paints that divider inside its own height.
			inset := max(95-max(topInset-1, 0), float32(0))
			if window.Size().Get().Height <= 560 {
				return min(inset, 20)
			}
			return inset
		}
		if columns == 3 {
			// Preserve the reference insets at desktop size. Reclaim whitespace
			// before letting the links or the recent row's actions get clipped.
			inset := func() float32 { return min(50, max(20, (window.Size().Get().Width-740)/8+20)) }
			available := func() float32 { return window.Size().Get().Width - 4*inset() - professionalHomeLeftWidth }
			// The resource headings keep their right inset while the
			// repository list grows. Keep narrow and translated lists usable.
			endColumn := func() bool {
				width := window.Size().Get().Width
				return width >= 1100 || width >= 980 && (currentLanguage == "zh-Hans" || currentLanguage == "zh-Hant")
			}
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start),
				s.Dynamic(func() s.Attr {
					right := inset()
					if endColumn() {
						right = 0
					}
					bottom := min(float32(71), max(float32(24), window.Size().Get().Height-575))
					return s.Of(s.Padding(top(), right, bottom, inset()), s.Gap(inset()))
				})).Children(func() {
				a.professionalHomeActions(home, false)
				centerWidth := func() float32 { return min(professionalHomeCenterWidth, available()-132) }
				a.professionalHomeCenter(home, true, centerWidth)
				ui.DynamicOn(live(endColumn), func(large bool) {
					if large {
						ui.Box().Style(s.Grow(1))
						a.professionalHomeRight(home, true, func() float32 { return 129 })
					} else {
						a.professionalHomeRight(home, true, func() float32 { return min(220, available()-centerWidth()) })
					}
				})
			})
			return
		}
		if columns == 2 {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr { return s.Padding(top(), 24, 16, 24) }), s.Gap(24), s.Align(s.Start)).Children(func() {
					a.professionalHomeActions(home, true)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(16)).Children(func() {
						width := func() float32 {
							return min(professionalHomeCenterWidth, max(float32(0), window.Size().Get().Width-252))
						}
						a.professionalHomeCenter(home, false, width)
						a.professionalHomeRight(home, false, width)
					})
				})
			})
			return
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(28, 24, 28, 24), s.Gap(28)).Children(func() {
				a.professionalHomeActions(home, true)
				width := func() float32 { return min(professionalHomeCenterWidth, max(float32(0), window.Size().Get().Width-48)) }
				a.professionalHomeCenter(home, false, width)
				a.professionalHomeRight(home, false, width)
			})
		})
	})
}

func (a *app) professionalHomeActions(home *professionalHomeState, compact bool) {
	size := ui.Current().Size()
	column := recordGroup(ui.Column().Key("professional-home-actions")).Style(
		s.Width(professionalHomeLeftWidth), s.NoShrink(true), s.Gap(professionalHomeActionGap),
		s.When(func() bool { return size.Get().Height <= 560 }, s.Gap(12)))
	if !compact {
		column.Style(s.Height(s.Fill))
	}
	column.Children(func() {
		home.cloneButton = a.professionalHomeAction("Clone repository", "Clone repository", "Clone a remote repository",
			downloadIcon, true, func() {
				a.ensureProfessionalCloneParent()
				a.openCloneForm()
				a.openProfessionalManager(home, professionalManagerClone)
			})
		a.professionalHomeAction("Open repository", "Open repository", "Open a local folder or repository",
			folderOpenIcon, true, func() { a.openProfessionalManager(home, professionalManagerOpen) })
		a.professionalHomeAction("New repository", "New repository", "Create a new local Git repository",
			initRepoIcon, true, func() { a.openProfessionalManager(home, professionalManagerNew) })
		home.restoreButton = a.professionalHomeAction("Restore", "Restore", "Reopen saved or recent repositories",
			softResetIcon, true, func() { a.openProfessionalRestoreRepositories(home) })
		a.professionalHomeAction("Settings", "Settings", "Open settings (Ctrl+,)",
			settingsIcon, true, a.openSettings)
		if !compact {
			ui.Box().Style(s.Grow(1), s.MinHeight(0))
		}
		a.professionalHomeAction("Scheduled tasks", "Scheduled tasks",
			"Configure scheduled Git syncs and safe updates in a separate tab.", refreshIcon, true, func() {
				if a.openUtilityTab == nil {
					return
				}
				a.openUtilityTab("scheduled-tasks", tr("Scheduled tasks"), func(page *app) {
					page.professionalSchedulePage()
				})
			})
		if a.openUtilityTab != nil {
			a.professionalHomeAction("Table compare", "Table compare",
				"Compare CSV, TSV, and XLSX tables in a separate tab.", sectionIcons[sectionCompare], true, func() {
					a.openUtilityTab("table-compare", tr("Table compare"), func(page *app) {
						page.professionalTableComparePage()
					})
				})
		} else {
			a.professionalHomeAction("Table compare", "Table compare",
				"Table compare is unavailable in this window.", sectionIcons[sectionCompare], false, nil)
		}
	})
}

func (a *app) professionalHomeAction(label, accessible, tooltip string, icon *ui.SVG, enabled bool, run func()) ui.Element {
	button := navButtonBase().Key("professional-home-"+label).Label(tr(accessible)).Tooltip(tr(tooltip)).
		Style(s.Width(professionalHomeLeftWidth), s.Height(professionalHomeActionHeight), s.NoShrink(true),
			s.Padding(0, 19), s.Gap(4), s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(1),
			cornerRadius(6),
			restyled(func(t *ui.Theme) s.Attr {
				if !enabled {
					return s.Of(s.Background(t.Surface), s.BorderColor(t.Border), s.TextColor(t.TextMuted.Alpha(0.65)))
				}
				// Distinguish repository actions from the lighter resource links.
				return s.Of(s.Background(t.Surface.Mix(t.Accent, 0.09)), s.BorderColor(t.Border.Mix(t.Accent, 0.14)), s.TextColor(t.Text),
					s.Hover(s.Background(t.Surface.Mix(t.Accent, 0.17)), s.BorderColor(t.Accent)))
			})).Disabled(!enabled)
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(16), s.NoShrink(true), restyled(func(t *ui.Theme) s.Attr {
			if !enabled {
				return s.TextColor(t.TextMuted.Alpha(0.55))
			}
			return s.TextColor(t.Accent)
		}))
		ui.Text(tr(label)).Style(s.FontSize(14), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
	})
	if enabled && run != nil {
		button.OnClick(handler(run))
	}
	return button
}

func (a *app) professionalHomeCenter(home *professionalHomeState, wide bool, width func() float32) {
	services := currentServices()
	size := ui.Current().Size()
	emptyHeight := professionalHomeListHeight
	if !wide {
		emptyHeight = 132
	}
	column := recordGroup(ui.Column().Key("professional-home-center")).Style(
		s.Dynamic(func() s.Attr { return s.Width(width()) }), s.NoShrink(true), s.Gap(4))
	if wide {
		column.Style(s.Height(s.Fill))
	}
	column.Children(func() {
		input := searchField(bind(&a.recentFilter))
		input.Label(tr("Search recent folders"))
		fitSearchHint(input, tr("Search repositories (⌘K)"), tr("Search repositories"))
		input.AutoFocus()
		a.onKeyShortcut(input.Element, ui.Cmd|ui.Shift, ui.KeyO,
			shortcut(professionalCloneShortcutID, cmdShortcutChord()+"+Shift+O", tr("Clone repository")),
			func() bool { return a.professionalCloneShortcutAvailable(true) },
			func() { a.requestProfessionalCloneURL(true) })
		input.OnSubmit(handler(func() {
			if a.settings.HomeRecentHidden {
				return
			}
			a.syncRecent()
			a.syncProfessionalRecent(home)
			if a.selectedRecent >= 0 && a.selectedRecent < len(a.recentRepositories) {
				a.openRecent(a.recentRepositories[a.selectedRecent].Path)
			}
		}))
		home.homeSearch = recordedInput(input.Element).Label(tr("Search recent folders")).
			Style(s.Width(s.Fill), s.Height(36), s.NoShrink(true), s.Padding(0, 26, 0, 28), s.Background(s.Palette.Surface),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), cornerRadius(6), classicBevel(false))
		if wide && (currentLanguage == "zh-Hans" || currentLanguage == "zh-Hant") {
			home.homeSearch.Style(s.Dynamic(func() s.Attr {
				w := size.Get().Width
				// The search field occupies half the space to the right
				// column. Rows below it keep room for repository actions.
				return s.Width(min(width(), max(float32(248), (w-409)/2)))
			}))
		}

		a.professionalSearchKeys(home, input)
		ui.Box().Style(s.Height(0), s.NoShrink(true))

		ui.Row().Key("professional-home-tabs").Style(s.Width(s.Fill), s.Height(28), s.Align(s.Center), s.Gap(20)).Children(func() {
			a.professionalHomeTab(home, "Recent", "Show recent repositories", professionalRecentRecent)
			a.professionalHomeTab(home, "Favorites", "Show pinned repositories", professionalRecentFavorites)
			a.professionalHomeTab(home, "All", "Show all repositories", professionalRecentAll)
		})

		ui.DynamicOn(live(func() int {
			switch {
			case a.state == stateError:
				return 1
			case a.offerInitPath != "":
				return 2
			}
			return 0
		}), func(kind int) {
			switch kind {
			case 1:
				a.pickerErrorView()
			case 2:
				a.initPromptView()
			}
		})

		ui.Show(live(func() bool { return a.settings.HomeRecentHidden }), func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(emptyHeight), s.Align(s.Center),
				s.Justify(s.Center), s.Gap(8), s.Padding(16)).Children(func() {
				ui.Icon(eyeIcon).Style(s.FontSize(20), s.TextColor(s.Palette.TextMuted))
				ui.Text(tr("Recent repositories are hidden.")).Style(s.FontSize(13), s.FontWeight(s.Bold))
				navButton(tr("Show recent repositories")).OnClick(handler(func() {
					a.settings.HomeRecentHidden = false
					a.saveSettings()
					redraw()
				}))
			})
		}, func() {

			count := ui.NewMemo(live(func() int { return len(a.professionalRecentOrder(home)) }))
			ui.Show(live(func() bool {
				a.syncRecent()
				a.syncProfessionalRecent(home)
				return len(a.professionalRecentOrder(home)) == 0
			}), func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(emptyHeight), s.Align(s.Center),
					s.Justify(s.Center), s.Gap(6), s.Padding(16)).Children(func() {
					ui.Icon(searchIcon).Style(s.FontSize(20), s.TextColor(s.Palette.TextMuted))
					ui.Text(live(func() string {
						if len(filterRecentMode(a.recentRepositories, "", nil)) == 0 {
							return tr("Ready when you are.")
						}
						if home.recentView.Get() == professionalRecentFavorites && !a.professionalRecentHasFavorites() {
							return tr("No favorite repositories yet")
						}
						return tr("No folders match your search")
					})).Style(s.FontSize(14), s.FontWeight(s.Bold))
					ui.Text(live(func() string {
						if len(filterRecentMode(a.recentRepositories, "", nil)) == 0 {
							return tr("Open a local folder or clone a repository to get started.")
						}
						if home.recentView.Get() == professionalRecentFavorites && !a.professionalRecentHasFavorites() {
							return tr("Pin a repository from its More actions menu to keep it here.")
						}
						return tr("Try a different name or path.")
					})).Style(smallText(1), s.TextColor(s.Palette.TextMuted))
				})
			}, func() {
				// Keep the count directly under the last result. Ten visible
				// rows is a ceiling, even when the resource links sit beside it.
				list := ui.ScrollView().Label(tr("Repositories")).KeepScrollbars(true).
					Style(s.Width(s.Fill), s.NoShrink(true), s.Height(func() s.Length {
						rows := min(professionalHomePageRows, count.Get())
						if h := size.Get().Height; wide && h < 600 {
							// Leave space for search, tabs, heading, More and shell chrome.
							rows = min(rows, max(1, int((h-270)/professionalHomeRowHeight)))
						}
						return s.Px(float32(rows) * professionalHomeRowHeight)
					}))
				ui.AfterFrame(safeEvent0(func() { a.homeListRect = list.Bounds() }))
				list.Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
						ui.For(live(func() []professionalRecentItem {
							a.syncRecent()
							a.syncProfessionalRecent(home)
							return a.professionalRecentItems(home)
						}), func(item professionalRecentItem) recentHistoryKey {
							if item.kind == professionalRecentHeader {
								return recentHistoryKey{path: item.header}
							}
							return item.key
						}, func(item professionalRecentItem) {
							if item.kind == professionalRecentHeader {
								return
							}
							a.professionalCompactRecentRow(home, item.key, list, services)
						})
					})
				})
			})

			// Keep the entire list scrollable and reachable by arrow keys.
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(func() string {
					if count.Get() == 1 {
						return trf("%d folder", 1)
					}
					return trf("%d folders", count.Get())
				}).Style(smallText(1), s.TextColor(s.Palette.TextMuted))
				ui.Show(func() bool { return count.Get() > professionalHomePageRows }, func() {
					home.moreButton = navButton(tr("More") + "...").Label(tr("More")).Tooltip(tr("Repository manager")).OnClick(handler(func() {
						a.openProfessionalMore(home)
					}))
				})
			})
		})

		if wide {
			ui.Box().Style(s.Grow(1), s.MinHeight(0))
		}
	})
}

func professionalHomeTabText(label string) string {
	if currentLanguage == "zh-Hans" {
		switch label {
		case "Recent":
			return "最近使用的"
		case "Favorites":
			return "收藏的"
		}
	}
	return tr(label)
}

func (a *app) professionalHomeTab(home *professionalHomeState, label, tooltip string, view int) {
	active := func() bool { return home.recentView.Peek() == view }
	button := navButtonBase().Key("professional-home-tab-"+label).Label(tr(label)).Tooltip(tr(tooltip)).Checked(liveBool(active)).
		Style(s.MinWidth(0), s.NoShrink(true),
			s.Height(28), s.Padding(0), s.Align(s.Center), s.Justify(s.Center),
			s.BorderWidth(0), s.Background(s.Transparent),
			restyled(func(t *ui.Theme) s.Attr {
				if active() {
					return s.TextColor(t.Accent)
				}
				return s.Of(s.TextColor(t.TextMuted), s.Hover(s.TextColor(t.Text)))
			}))
	button.Children(func() {
		professionalNavigationText(professionalHomeTabText(label)).Style(s.FontSize(12), s.SingleLine(true))
		// Keep the selection indicator out of the label's centering calculation.
		ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
			s.Height(2), restyled(func(t *ui.Theme) s.Attr {
				if active() {
					return s.Background(t.Accent)
				}
				return s.Background(s.Transparent)
			}))
	})
	button.OnClick(handler(func() {
		home.recentView.Set(view)
		a.syncProfessionalRecent(home)
		redraw()
	}))
}

func (a *app) professionalCompactRecentRow(home *professionalHomeState, key recentHistoryKey, list ui.Element, services uiServices) {
	window := ui.Current()
	repositoryFor := func() recentRepository {
		if i := a.recentIndex(key); i >= 0 {
			return a.recentRepositories[i]
		}
		return recentRepository{Path: key.path, EditorOnly: key.editorOnly}
	}
	selected := func() bool {
		a.syncProfessionalRecent(home)
		return a.selectedRecent >= 0 && a.selectedRecent == a.recentIndex(key)
	}
	row := ui.Row().Focusable().Role(ui.RoleButton).Label(trf("Open %s", key.path)).FocusRing(true).
		AccessSelected(live(selected))
	row.Style(s.Width(s.Fill), s.Height(professionalHomeRowHeight), s.NoShrink(true), s.Align(s.Stretch),
		s.Overflow(s.Clip), cornerRadius(4), s.BorderWidth(0),
		restyled(func(t *ui.Theme) s.Attr {
			if selected() {
				return s.Of(s.Background(t.Accent.Alpha(0.16)), s.Hover(s.Background(t.Accent.Alpha(0.22))))
			}
			return s.Of(s.Background(s.Transparent), s.Hover(s.Background(t.SurfaceHover)))
		}))
	recordedInput(row)
	stopArea(row, list)
	skipStop(row, func() bool { return !selected() })
	var first ui.Element
	own := func() bool { return selected() && row.Focused() }
	a.onKeyShortcut(row, 0, ui.KeyUp, shortcut("home/recent-up", "Up", tr("Choose the repository above")), own,
		func() { a.moveRecentSelectionFrom(home, -1, true) })
	a.onKeyShortcut(row, 0, ui.KeyDown, shortcut("home/recent-down", "Down", tr("Choose the repository below")), own,
		func() { a.moveRecentSelection(home, 1) })
	a.onKeyShortcut(row, 0, ui.KeyRight, shortcut("home/recent-actions", "Right", tr("Move to the repository's actions")), own,
		func() { a.focusStop(first) })
	a.onKeyShortcut(row, 0, ui.KeyLeft, shortcut("home/recent-left", "Left", tr("Move to the left side of the page")), own,
		func() {
			if home.homeSearch.Valid() {
				home.homeSearch.Focus()
				return
			}
			a.moveFromStop(row, -1, 0)
		})
	a.onKeyShortcut(row, 0, ui.KeyEnter, shortcut("home/recent-open", "Enter", tr("Open")), own, func() {
		if !a.recentMulti {
			a.openRecent(key.path)
		}
	})
	ui.Watch(live(selected), func(chosen, _ bool) {
		if chosen {
			a.homeRowStop = row
		}
	})
	ui.Watch(uiRevision().Get, func(_, _ int) {
		if !a.revealRecent || !selected() {
			return
		}
		a.revealRecent = false
		row.ScrollIntoView(ui.ScrollIntoViewOptions{})
		if !window.FocusTakesText() {
			row.Focus()
		}
	})
	selectRow := func() {
		if i := a.recentIndex(key); i >= 0 {
			a.selectedRecent = i
			a.homeRowStop = row
			a.revealRecent = false
		}
	}
	row.OnClick(handler(func() {
		selectRow()
		row.Focus()
	}))
	row.OnPointer(safeEvent(onDoubleClick(func() {
		if a.recentMulti {
			return
		}
		selectRow()
		a.openRecent(key.path)
	})))
	a.professionalListKeys(home, row, professionalRecentItem{kind: professionalRecentRow, key: key})
	row.Drag(professionalRowDrag{home, key})
	a.professionalGroupDrop(home, row, func() professionalRepositoryGroup { return professionalGroupOf(repositoryFor()) })
	row.PopoverMenu(safeEvent(func(m *ui.Menu) { a.professionalRowMenu(m, home, key, services) }))
	row.Children(func() {
		ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(2), s.Height(s.Fill), restyled(func(t *ui.Theme) s.Attr {
			if selected() {
				return s.Background(t.Accent)
			}
			return s.Background(s.Transparent)
		}))
		ui.DynamicOn(live(repositoryFor), func(repo recentRepository) {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Padding(0, 0, 0, 8), s.Gap(6)).Children(func() {
				ui.Text(repo.displayName()).Tooltip(repo.Description).Style(s.FontSize(14),
					s.TextColor(s.Palette.Accent), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(20), s.MaxWidth(156))
				if repo.Pinned {
					ui.Icon(pinIcon).Style(s.FontSize(11), s.NoShrink(true), s.TextColor(s.Palette.Accent)).
						Label(tr("Pinned")).Tooltip(tr("Pinned to the top"))
				}
				ui.Text(repo.Path).Tooltip(repo.Path).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(36), s.Grow(1))
				if group := strings.TrimSpace(repo.Group); group != "" {
					ui.Text(group).Style(s.MaxWidth(76), s.MinWidth(0), s.FontSize(11), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(s.Palette.TextMuted)).Tooltip(group)
				}
				if identity := professionalRecentIdentityLabel(repo); identity != "" {
					ui.Text(identity).Tooltip(identity).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted),
						s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.MaxWidth(88))
				}
				first = a.professionalCompactRecentActions(home, repo, row, selected, services)
			})
		})
	})
}

func professionalRecentIdentityLabel(repo recentRepository) string {
	_, remote := canonicalRemoteReference(repo.Path)
	if remote {
		return tr("Remote")
	}
	identity := strings.TrimSpace(repo.Branch)
	if identity == "(no branch)" {
		identity = ""
	}
	if repo.Worktree {
		if identity == "" {
			identity = strings.TrimSpace(repo.WorktreeName)
		}
		if identity == "" {
			return tr("Worktree")
		}
		return tr("Worktree") + " · " + identity
	}
	return identity
}

func (a *app) professionalCompactRecentActions(home *professionalHomeState, repo recentRepository, row ui.Element, selected func() bool, services uiServices) ui.Element {
	window := ui.Current()
	var first ui.Element
	action := func(label, tooltip string, icon *ui.SVG, grey ...func() bool) ui.Element {
		button := navButtonBase().Label(label).Tooltip(tooltip).
			Style(s.Width(26), s.Height(26), s.NoShrink(true), s.Padding(0), s.Align(s.Center), s.Justify(s.Center),
				cornerRadius(4), homeButtonHover(s.Palette.SurfacePressed))
		button.Children(func() {
			ui.Icon(icon).Style(s.FontSize(14), restyled(func(t *ui.Theme) s.Attr {
				if len(grey) > 0 && grey[0]() {
					return s.TextColor(t.TextMuted.Alpha(0.35))
				}
				return s.TextColor(t.Text)
			}))
		})
		skipStop(button, func() bool { return !selected() })
		stopVertical(button, func(dir float32) {
			a.revealRecent = true
			a.moveRecentSelectionFrom(home, int(dir), true)
		})
		if !first.Valid() {
			first = button
			stopBack(button, row)
		}
		return button
	}
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Padding(0, 4, 0, 0)).Children(func() {
		pinLabel := "Pin to top"
		if repo.Pinned {
			pinLabel = "Unpin from top"
		}
		action(tr(pinLabel)+" "+repo.Path, tr(pinLabel), pinIcon).OnClick(handler(func() {
			a.setRecentPinned(repo.Path, repo.EditorOnly, !repo.Pinned)
			a.syncProfessionalRecent(home)
			if repo.Pinned && home.recentView.Peek() == professionalRecentFavorites {
				if home.managerOpen.Peek() {
					home.managerSearch.Focus()
				} else {
					home.homeSearch.Focus()
				}
			}
			redraw()
		}))
		if repo.EditorOnly {
			none := tr("This folder is not a Git repository, so it has no worktrees")
			button := navButtonBase().Label(tr("Open worktree")+" "+repo.Path).Tooltip(none).Disabled(true).
				Style(s.Width(26), s.Height(26), s.NoShrink(true), s.Padding(0), s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Transparent), s.BorderWidth(0))
			button.Children(func() {
				ui.Icon(worktreesIcon).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted.Alpha(0.35)))
			})
		} else {
			gone := func() bool { return a.recentFolderGone(repo.Path) }
			none := func() bool { return gone() || a.recentNoWorktrees[cleanRecentPath(repo.Path)] }
			worktrees := action(tr("Open worktree")+" "+repo.Path, "", worktreesIcon, none).
				Tooltip(live(func() string {
					if gone() {
						return tr("Repository folder no longer exists")
					}
					if none() {
						return tr("No linked worktrees")
					}
					return tr("Choose a main or linked worktree to open")
				})).
				Disabled(liveBool(func() bool {
					state := &a.homeWorktrees
					return gone() || none() && !(state.dropdown && state.menuOpen && state.source == repo.Path)
				}))
			a.recentWorktreeMenu(window, worktrees, repo.Path)
		}
		gone := func() bool { return a.recentFolderGone(repo.Path) }
		action(trf("Open %s in editor", repo.Path), "", fileCodeIcon, gone).
			Tooltip(live(func() string {
				if gone() {
					return tr("Repository folder no longer exists")
				}
				return tr("Open in built-in editor")
			})).Disabled(liveBool(gone)).
			OnClick(handler(func() { a.openRecentInEditor(repo.Path) }))
		more := action(tr("More actions")+" "+repo.Path, tr("More actions"), moreIcon)
		more.PopoverMenuButton(safeEvent(func(m *ui.Menu) { a.professionalRowMenu(m, home, recentKey(repo.Path, repo.EditorOnly), services) }),
			ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}})
		keepStopArrows(more)
	})
	return first
}

func (a *app) professionalHomeRight(home *professionalHomeState, wide bool, width func() float32) {
	column := recordGroup(ui.Column().Key("professional-home-links")).Style(
		s.Dynamic(func() s.Attr { return s.Width(width()) }), s.NoShrink(true), s.Gap(4))
	if wide {
		column.Style(s.Height(s.Fill), s.Gap(0))
	}
	column.Children(func() {
		if wide {
			ui.Text(tr("Resource links")).Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
			a.professionalHomeLink("ugitgo help", "ugitgo help", externalLinkIcon, func() {
				page := "/README.md"
				if currentLanguage == "zh-Hans" || currentLanguage == "zh-Hant" {
					page = "/README-CN.md"
				}
				currentServices().OpenURL(projectRepositoryURL + "/blob/v" + strings.TrimPrefix(currentAppVersion(), "v") + page)
			})
		}
		a.professionalHomeLink("Learn Git", "Learn Git", gitIcon, func() {
			currentServices().OpenURL("https://git-scm.com/book/zh/v2")
		})
		if wide {
			ui.Text(tr("Feedback & support")).Style(s.Margin(30, 0, 7, 0), s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Ellipsis("…"))
		}
		a.professionalHomeLink("Feedback", "Report an issue or request a feature", inboxIcon, func() {
			currentServices().OpenURL(projectRepositoryURL + "/issues")
		})
		a.professionalHomeLink("Resources", "Open the ugitgo project page", externalLinkIcon, func() {
			currentServices().OpenURL(projectRepositoryURL)
		})
		more := a.professionalHomeLinkButton(tr("More tools"), tr("More tools and home options"), moreIcon)
		more.PopoverMenuButton(safeEvent(func(m *ui.Menu) { a.professionalHomeMoreMenu(m, home) }),
			ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}})
		keepStopArrows(more)
		if wide {
			ui.Box().Style(s.Grow(1), s.MinHeight(0))
		}
		hint := ui.Text("ugitgo <path>").Style(s.FontSize(11), s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
		a.terminalLaunchTooltip(hint)
	})
}

func (a *app) professionalHomeMoreMenu(m *ui.Menu, home *professionalHomeState) {
	m.Item(tr("Workbench")).Tooltip(tr("Find worktrees and branches across your repositories")).
		Disabled(a.openWorkbenchTab == nil).OnClick(handler(func() {
		if a.openWorkbenchTab != nil {
			a.openWorkbenchTab()
		}
	}))
	m.Item(tr("Safety journal")).OnClick(handler(a.openActivityRecovery))
	m.Item(tr("SSH or Docker")).Tooltip(tr("Connect to a remote workspace")).OnClick(handler(a.openRemotePicker))
	m.Item(tr("Git hosting settings")).Tooltip(tr("Create, edit and load named Git hosting settings")).
		OnClick(handler(a.openHostingAccess))
	m.Item(tr("What's new")).Tooltip(tr("Recent features worth a try")).OnClick(handler(a.openWhatsNew))
	m.Item(tr("Pull request inbox")).Tooltip(tr("Open requests from all your repositories")).
		OnClick(handler(a.openRequestInbox))
	m.Item(tr("Keyboard shortcuts")).Tooltip(tr("Open keyboard shortcuts (F1)")).OnClick(handler(a.openKeybindings))
	m.Submenu(tr("Theme"), a.themeMenuItems)
	m.Separator()
	recentLabel := "Hide recent repositories"
	if a.settings.HomeRecentHidden {
		recentLabel = "Show recent repositories"
	}
	m.Item(tr(recentLabel)).Tooltip(tr("Show or hide the recent repository list")).OnClick(handler(func() {
		a.settings.HomeRecentHidden = !a.settings.HomeRecentHidden
		a.saveSettings()
		redraw()
	}))
	m.Item(tr("Repository manager")).Tooltip(tr("Manage recent repositories, clone or create a repository")).
		OnClick(handler(func() { a.openProfessionalManager(home, professionalManagerOpen) }))
	m.Item(tr("Classic home")).Tooltip(tr("Switch to the classic home page")).OnClick(handler(func() {
		a.settings.ClassicLayout = true
		a.changed()
		home.classicHome.Set(true)
		redraw()
	}))
	m.Separator()
	m.Item(tr("ugitgo <path>")).Tooltip(tr("Open a repository or folder from the terminal")).Disabled(true)
}

func (a *app) professionalHomeLink(label, tooltip string, icon *ui.SVG, run func()) ui.Element {
	button := a.professionalHomeLinkButton(tr(label), tr(tooltip), icon)
	button.OnClick(handler(run))
	return button
}

func (a *app) professionalHomeLinkButton(label, tooltip string, icon *ui.SVG) ui.Element {
	button := navButtonBase().Key("professional-home-link-"+label).Label(label).Tooltip(tooltip).
		Style(s.Width(s.Fill), s.Height(28), s.Padding(0, 8), s.Gap(8), s.Align(s.Center), s.Justify(s.Start),
			s.BorderWidth(0), s.Background(s.Transparent), cornerRadius(5),
			homeButtonHover(s.Palette.SurfaceHover))
	button.Children(func() {
		if currentLanguage == "zh-Hans" || currentLanguage == "zh-Hant" {
			button.Style(s.Padding(0))
			if label == tr("ugitgo help") {
				button.Style(s.Margin(3, 0, 0, 0))
			}
		} else {
			ui.Icon(icon).Style(s.FontSize(13), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		}
		display := label
		if currentLanguage == "zh-Hans" {
			switch label {
			case tr("Learn Git"):
				display = "Git学习资源"
			case tr("Feedback"):
				display = "反馈问题"
			case tr("Resources"):
				display = "本项目"
			}
		}
		ui.Text(display).Style(s.FontSize(12), s.TextColor(s.Palette.Accent), s.SingleLine(true), s.Ellipsis("…"))
	})
	return button
}

func (a *app) professionalHomeDynamicLink(home *professionalHomeState, key string, label func() string, tooltip string, icon *ui.SVG, run func()) {
	_ = home
	button := navButtonBase().Key("professional-home-link-"+key).Tooltip(tr(tooltip)).
		Style(s.Width(s.Fill), s.Height(28), s.Padding(0, 8), s.Gap(8), s.Align(s.Center), s.Justify(s.Start),
			s.BorderWidth(0), s.Background(s.Transparent), cornerRadius(5),
			homeButtonHover(s.Palette.SurfaceHover))
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(13), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		ui.Text(live(label)).Style(s.FontSize(12), s.TextColor(s.Palette.Accent), s.SingleLine(true), s.Ellipsis("…"))
	})
	button.OnClick(handler(run))
}

func (a *app) openProfessionalManager(home *professionalHomeState, section int) {
	home.openBrowseSeq++
	if section != professionalManagerClone && a.cloneOpen {
		a.closeCloneForm()
	}
	a.professionalHomeManagerOpen = true
	home.managerOpen.Set(true)
	home.managerSection.Set(section)
	switch section {
	case professionalManagerClone:
		a.ensureProfessionalCloneState()
		a.startProfessionalCloneManager(home)
	case professionalManagerOpen:
		home.openView.Set(professionalOpenRecent)
		home.recentView.Set(professionalRecentRecent)
	case professionalManagerNew:
		home.newTab.Set(professionalNewRepository)
		home.newOpen.Set(true)
	}
	redraw()
}

// openProfessionalCloneURLManager enters the actual Git URL page without
// starting the hosted-account picker. An existing clone draft stays intact.
func (a *app) openProfessionalCloneURLManager(home *professionalHomeState) {
	home.openBrowseSeq++
	home.clonePrefsSeq++
	if home.cloneTab.Peek() == professionalCloneGitHub {
		a.clonePicker.stop()
	}
	if a.clonePicker.open {
		a.closeClonePicker()
	}
	newDraft := !a.cloneOpen
	if newDraft {
		a.ensureProfessionalCloneParent()
		a.openCloneForm()
		home.cloneSubmodules.Set(true)
	}
	a.professionalHomeManagerOpen = true
	home.managerSection.Set(professionalManagerClone)
	home.cloneTab.Set(professionalCloneGit)
	home.managerOpen.Set(true)
	if newDraft {
		a.updateProfessionalCloneDestination()
		a.loadProfessionalCloneShortcutPreferences(home)
	}
	if home.cloneURLInput.Valid() {
		home.cloneURLInput.Focus()
	}
	redraw()
}

func (a *app) loadProfessionalCloneShortcutPreferences(home *professionalHomeState) {
	if a.pathUserData == "" {
		return
	}
	sequence, generation, parent, directory := home.clonePrefsSeq, a.cloneGeneration, a.cloneParent, a.pathUserData
	go func() {
		defer a.recoverBackground()
		prefs := loadProfessionalClonePreferences(directory)
		a.update(func() {
			if home.clonePrefsSeq != sequence || a.cloneGeneration != generation || !a.cloneOpen ||
				!home.managerOpen.Peek() || home.managerSection.Peek() != professionalManagerClone ||
				home.cloneTab.Peek() != professionalCloneGit || a.cloneParent != parent || a.cloneDestinationManual {
				return
			}
			if prefs.Parent != "" {
				a.cloneParent = prefs.Parent
				a.updateProfessionalCloneDestination()
				redraw()
			}
		})
	}()
}

func (a *app) ensureProfessionalCloneState() {
	a.ensureProfessionalCloneParent()
	if a.cloneModeChoice == "" {
		a.cloneModeChoice = tr(cloneModeLabels[repository.CloneFull])
	}
	a.cloneOpen = true
}

func (a *app) closeProfessionalManager(home *professionalHomeState) {
	home.openBrowseSeq++
	home.clonePrefsSeq++
	if home.cloneTab.Peek() == professionalCloneGitHub {
		a.clonePicker.stop()
	}
	if a.clonePicker.open {
		a.closeClonePicker()
	}
	if a.cloneOpen {
		a.closeCloneForm()
	}
	a.professionalHomeManagerOpen = false
	home.managerOpen.Set(false)
	if a.state == stateEmpty && home.openView.Peek() == professionalOpenPath {
		a.path = ""
	}
	home.openAlias.Set("")
	home.openType.Set(0)
	home.openGroup.Set("")
	home.openGroupClear.Set(false)
	home.openView.Set(professionalOpenRecent)
	home.recentView.Set(professionalRecentRecent)
	if back := home.moreReturn; back != nil {
		home.moreReturn = nil
		home.focusMore = true
		home.recentView.Set(back.view)
		a.recentFilter = back.filter
		a.selectedRecent = a.recentIndex(back.selection)
		a.syncProfessionalRecent(home)
	}
	if home.newOpen.Peek() {
		home.newName.Set("")
		home.newDescription.Set("")
		home.newGroup.Set("")
		home.newEngine.Set("")
		home.newLFS.Set("")
		home.newLicense.Set("")
		home.newHolder.Set("")
		home.newPath.Set("")
		home.newPicked = ""
		home.newReadme.Set(false)
		home.newInit.Set(false)
		home.newIgnore.Set("")
		home.newError.Set("")
	}
	home.newOpen.Set(false)
	home.openError.Set("")
	redraw()
}

func (a *app) professionalRepositoryManagerView(home *professionalHomeState) {
	// The progress page unmounts the manager. When a cancelled URL clone
	// returns here, reclaim the draft before rendering its fields so the
	// standalone clone dialog cannot open over the restored manager.
	a.professionalHomeManagerOpen = true
	if dest := a.managerLocation; dest != nil {
		ui.Watch(live(func() professionalManagerLocation {
			return professionalManagerLocation{section: home.managerSection.Get(), open: home.openView.Get(), clone: home.cloneTab.Get()}
		}), func(loc, _ professionalManagerLocation) {
			if home.managerOpen.Peek() {
				*dest = loc
			}
		})
	}
	ui.Column().Key("professional-repository-manager").Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		// Native Tab wraps from the status group to Close in tree order.
		// Give layoutKeys the full header and body as rows so its column-first
		// ordering also places Close before the sidebar, not in the right column.
		recordGroup(ui.Row()).Style(s.Width(s.Fill), s.Height(professionalManagerHeaderHeight), s.NoShrink(true),
			s.Padding(0, 13, 0, 20), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text(tr("Repository manager")).Style(s.FontSize(14), s.FontWeight(s.Bold),
				s.TextColor(s.Palette.Accent),
				s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			iconButton("Close repository manager", tr("Close repository manager"), closeIcon, nil, func() {
				a.closeProfessionalManager(home)
			}).Style(s.BorderWidth(0), s.Background(s.Transparent))
		})
		ui.Divider()
		recordGroup(ui.Row()).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(0, 20, 0, 0),
			s.Align(s.Start)).Children(func() {
			a.professionalManagerSidebar(home)
			ui.Column().Style(s.Grow(1), s.Basis(0),
				s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Padding(12, 0, 0, 20)).Children(func() {
				a.professionalManagerContent(home)
			})
		})
	})
}

func (a *app) professionalManagerSidebar(home *professionalHomeState) {
	window := ui.Current()
	rowGap := func() float32 {
		if window.Size().Get().Width >= professionalHeaderWideMinWidth {
			return 7
		}
		return 6
	}
	ui.Row().Key("professional-manager-sidebar").Style(
		s.Width(func() float32 {
			if home.managerSection.Get() == professionalManagerClone {
				return 293
			}
			return 282
		}), s.Height(s.Fill), s.NoShrink(true),
		s.Align(s.Start)).Children(func() {
		// Keep each column in its own keyboard group. Otherwise buttons at
		// the same height (Open and Open…) share a single Tab stop.
		recordGroup(ui.Column()).Style(s.Width(141), s.Height(s.Fill), s.Gap(rowGap), s.Padding(12, 20, 0, 20),
			s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border), s.Align(s.Start)).Children(func() {
			a.professionalManagerSidebarButton("Clone", "Clone repository", downloadIcon,
				func() bool { return home.managerSection.Peek() == professionalManagerClone }, true,
				func() { a.selectProfessionalManagerSection(home, professionalManagerClone) })
			a.professionalManagerSidebarButton("Open", "Open repository", folderOpenIcon,
				func() bool { return home.managerSection.Peek() == professionalManagerOpen }, true,
				func() { a.selectProfessionalManagerSection(home, professionalManagerOpen) })
			a.professionalManagerSidebarButton("Add", "Create a local Git repository", initRepoIcon,
				func() bool { return home.managerSection.Peek() == professionalManagerNew }, true,
				func() { a.selectProfessionalManagerSection(home, professionalManagerNew) })
		})
		ui.DynamicOn(live(home.managerSection.Get), func(section int) {
			recordGroup(ui.Column()).Style(s.Width(func() float32 {
				if home.managerSection.Get() == professionalManagerClone {
					return 152
				}
				return 141
			}), s.Height(s.Fill), s.Gap(rowGap), s.Padding(12, 20, 0, 20),
				s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border), s.Align(s.Start)).Children(func() {
				switch section {
				case professionalManagerClone:
					a.professionalManagerSidebarButton("Hosted services", "Clone from a Git hosting account",
						githubIcon, func() bool { return home.cloneTab.Peek() == professionalCloneHosted }, true,
						func() { a.selectProfessionalCloneTab(home, professionalCloneHosted) }, true)
					ui.Show(live(a.professionalGitHubEnabled), func() {
						a.professionalManagerSidebarButton("github.com", "Clone from GitHub",
							githubIcon, func() bool { return home.cloneTab.Peek() == professionalCloneGitHub }, true,
							func() { a.selectProfessionalCloneTab(home, professionalCloneGitHub) }, true)
					})
					a.professionalManagerSidebarButton("URL (Git)", "Clone a Git URL",
						gitIcon, func() bool { return home.cloneTab.Peek() == professionalCloneGit }, true,
						func() { a.selectProfessionalCloneTab(home, professionalCloneGit) }, true)
					a.professionalManagerSidebarButton("URL (SVN)", "SVN cloning is not available",
						remotesIcon, func() bool { return home.cloneTab.Peek() == professionalCloneSVN }, true,
						func() { a.selectProfessionalCloneTab(home, professionalCloneSVN) }, true)
				case professionalManagerOpen:
					a.professionalManagerSidebarButton("Recent", "Show recent repositories", historyIcon,
						func() bool { return home.openView.Peek() == professionalOpenRecent }, true,
						func() { a.selectProfessionalOpenView(home, professionalOpenRecent) })
					a.professionalManagerSidebarButton("Open…", "Open a folder or remote address", folderOpenIcon,
						func() bool { return home.openView.Peek() == professionalOpenPath }, true,
						func() { a.selectProfessionalOpenView(home, professionalOpenPath) })
					a.professionalManagerSidebarButton("Favorites", "Show pinned repositories", pinIcon,
						func() bool { return home.openView.Peek() == professionalOpenFavorites }, true,
						func() { a.selectProfessionalOpenView(home, professionalOpenFavorites) })
					a.professionalManagerSidebarButton("Groups", "Group repositories by type", worktreesIcon,
						func() bool { return home.openView.Peek() == professionalOpenGroups }, true,
						func() { a.selectProfessionalOpenView(home, professionalOpenGroups) })
				case professionalManagerNew:
					a.professionalManagerSidebarButton("Repository", "Create a local Git repository", initRepoIcon,
						func() bool { return home.newTab.Peek() == professionalNewRepository }, true,
						func() { a.selectProfessionalNewTab(home, professionalNewRepository) })
					a.professionalManagerSidebarButton("TMR", "TMR templates are not available in ugitgo yet",
						workspaceOverviewIcon, func() bool { return home.newTab.Peek() == professionalNewTMR }, false,
						nil)
				}
			})
		})
	})
}

func (a *app) professionalManagerSidebarButton(label, tooltip string, _ *ui.SVG, active func() bool, enabled bool, run func(), clone ...bool) ui.Element {
	width, height := float32(100), float32(39)
	if len(clone) > 0 && clone[0] {
		width, height = 111, 37
	}
	button := navButtonBase().Key("professional-manager-"+label).Label(tr(label)).Tooltip(tr(tooltip)).
		Checked(liveBool(active)).Disabled(!enabled).
		Style(s.Width(width), s.Height(height), s.NoShrink(true),
			s.Padding(0, 11), s.Gap(0), s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(0),
			cornerRadius(0),
			restyled(func(t *ui.Theme) s.Attr {
				if !enabled {
					return s.Of(s.Background(t.Surface.Alpha(0.35)), s.TextColor(t.TextMuted.Alpha(0.55)))
				}
				if active() {
					return s.Of(s.Background(t.Accent), s.TextColor(t.AccentText),
						s.Hover(s.Background(t.Accent.Alpha(0.88))))
				}
				return s.Of(s.Background(t.Surface.Mix(t.Text, 0.06)), s.TextColor(t.Text),
					s.Hover(s.Background(t.SurfaceHover)))
			}))
	button.Children(func() {
		caption := tr(label)
		if label == "Hosted services" {
			caption = tr("Hosting")
		} else if label == "Add" && currentLanguage == "zh-Hans" {
			caption = "新增"
		}
		ui.Text(caption).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.SingleLine(true),
			s.Ellipsis("…"), s.MinWidth(0))
	})
	if enabled && run != nil {
		button.OnClick(handler(run))
	}
	return button
}

func (a *app) selectProfessionalManagerSection(home *professionalHomeState, section int) {
	if home.managerSection.Peek() == section {
		return
	}
	home.openBrowseSeq++
	home.clonePrefsSeq++
	if home.managerSection.Peek() == professionalManagerClone && home.cloneTab.Peek() == professionalCloneGitHub {
		a.clonePicker.stop()
	}
	if section != professionalManagerClone && a.cloneOpen {
		a.closeCloneForm()
	}
	home.managerSection.Set(section)
	switch section {
	case professionalManagerClone:
		a.ensureProfessionalCloneState()
		a.startProfessionalCloneManager(home)
	case professionalManagerOpen:
		if home.openView.Peek() == professionalOpenPath {
			home.openView.Set(professionalOpenRecent)
			home.recentView.Set(professionalRecentRecent)
		}
	case professionalManagerNew:
		home.newOpen.Set(true)
	}
	a.syncProfessionalRecent(home)
	redraw()
}

func (a *app) selectProfessionalCloneTab(home *professionalHomeState, tab int) {
	if tab == professionalCloneGitHub && !a.professionalGitHubEnabled() {
		tab = professionalCloneGit
	}
	home.clonePrefsSeq++
	if home.cloneTab.Peek() == professionalCloneGitHub && tab != professionalCloneGitHub {
		a.clonePicker.stop()
	}
	if tab != professionalCloneSVN {
		a.ensureProfessionalCloneState()
	}
	home.cloneTab.Set(tab)
	if tab == professionalCloneGitHub {
		a.enterProfessionalGitHubClone(home)
	}
	redraw()
}

func (a *app) selectProfessionalOpenView(home *professionalHomeState, view int) {
	if home.openView.Peek() != view {
		home.openBrowseSeq++
	}
	home.openView.Set(view)
	home.openError.Set("")
	switch view {
	case professionalOpenRecent:
		home.recentView.Set(professionalRecentRecent)
	case professionalOpenFavorites:
		home.recentView.Set(professionalRecentFavorites)
	case professionalOpenGroups:
		home.recentView.Set(professionalRecentGroups)
	}
	a.syncProfessionalRecent(home)
	redraw()
}

func (a *app) selectProfessionalNewTab(home *professionalHomeState, tab int) {
	home.newTab.Set(tab)
	home.newOpen.Set(true)
	home.newError.Set("")
	redraw()
}

func (a *app) professionalManagerContent(home *professionalHomeState) {
	ui.DynamicOn(live(home.managerSection.Get), func(section int) {
		switch section {
		case professionalManagerClone:
			a.professionalManagerCloneView(home)
		case professionalManagerOpen:
			a.professionalManagerOpenView(home)
		case professionalManagerNew:
			a.professionalManagerNewView(home)
		}
	})
}

func (a *app) professionalManagerCloneView(home *professionalHomeState) {
	// Account settings can change in another tab. Never leave the old
	// repositories visible or select a different identity on removal.
	ui.Watch(live(func() bool {
		if home.cloneTab.Get() != professionalCloneGitHub {
			return false
		}
		if !a.professionalGitHubEnabled() {
			return true
		}
		if key := a.clonePicker.source; key != "" && key != "cli/github" {
			_, ok := a.professionalGitHubSource(key)
			return !ok
		}
		return false
	}), func(unavailable, _ bool) {
		if unavailable {
			a.closeClonePicker()
			a.clonePicker.source = ""
			a.selectProfessionalCloneTab(home, professionalCloneGit)
		}
	})
	ui.DynamicOn(live(home.cloneTab.Get), func(tab int) {
		switch tab {
		case professionalCloneGitHub:
			a.professionalGitHubCloneView(home)
		case professionalCloneHosted:
			a.professionalCloneHostedView(home)
		case professionalCloneSVN:
			a.professionalCloneSVNView(home)
		default:
			a.professionalCloneGitView(home)
		}
	})
}

func (a *app) professionalCloneGitView(home *professionalHomeState) {
	a.ensureProfessionalCloneState()
	edited, blocked, occupied := a.professionalURLPathGuard()
	submit := handler(func() {
		if !blocked() {
			a.beginCloneRequest(true, home.cloneSubmodules.Peek(), gitHubCloneRequest{prepare: professionalCheckCloneTarget})
		}
	})
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(690), s.MinWidth(0), s.Padding(0, 0, 16, 0)).Children(func() {
			ui.Text(tr("Repository URL")).Style(s.Height(18), s.FontSize(12))
			ui.Row().Style(s.Width(s.Fill), s.Height(28), s.Align(s.Center)).Children(func() {
				input := textInput(bind(&a.cloneURL)).Placeholder(tr("https://github.com/…"))
				input.OnChange(handler(func() { a.updateProfessionalCloneDestination(); edited(); a.cloneFieldChanged() }))
				input.OnSubmit(safeEvent0(submit))
				input.AutoFocus()
				recordedField(input.Element).Label(tr("Remote repository URL")).Tooltip(tr("https://example.com/owner/repository.git or git@example.com:owner/repository.git")).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(28))
				home.cloneURLInput = input.Element
				iconButton("Choose account", tr("Choose account"), chevronDownIcon, nil, func() {
					if source := home.hostedSource.Peek(); source != "" {
						a.clonePicker.source = source
					}
					a.openClonePicker()
				}).Style(s.Width(28), s.Height(28), s.NoShrink(true))
			})
			ui.Box().Style(s.Height(14))
			ui.Text(tr("Local path")).Style(s.Height(18), s.FontSize(12))
			ui.Row().Style(s.Width(s.Fill), s.Height(28), s.Align(s.Center), s.Gap(10)).Children(func() {
				input := textInput(bind(&a.cloneDestination)).Placeholder(tr("Parent folder / repository name"))
				input.OnChange(handler(func() { a.cloneDestinationManual = true; edited(); a.cloneFieldChanged() }))
				input.OnSubmit(safeEvent0(submit))
				recordedField(input.Element).Label(tr("Local repository path")).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(28))
				navButton(tr("Choose")).Style(s.Width(58), s.Padding(0, 8), s.Height(28), s.NoShrink(true)).OnClick(handler(a.browseProfessionalCloneParent))
			})
			ui.Box().Style(s.Height(20))
			navPrimaryButton(tr("OK")).Label(tr("Clone and open")).Style(s.Width(120), s.Height(25)).
				Disabled(blocked).OnClick(safeEvent0(submit))
			ui.Show(occupied, func() {
				ui.Text(tr(githubOccupiedMessage)).Style(s.Width(s.Fill), s.TextColor(s.Palette.Danger))
			})
			ui.Box().Style(s.Height(8))
			advanced := navButtonBase().Key("professional-clone-advanced").Label(tr("Advanced clone options")).
				Tooltip(tr("Branch, shallow clone, sparse checkout and jj options")).
				Checked(liveBool(func() bool { return home.cloneAdvanced.Get() })).
				Style(s.Height(30), s.Padding(0, 10), s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(0), cornerRadius(5), homeButtonHover(s.Palette.SurfaceHover))
			advanced.Children(func() { ui.Text(tr("Advanced clone options")).Style(s.FontSize(12)) })
			advanced.OnClick(handler(func() { home.cloneAdvanced.Set(!home.cloneAdvanced.Peek()); redraw() }))
			ui.Show(live(func() bool { return home.cloneAdvanced.Get() }), func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					ui.Field(tr("Branch (optional)"), func() {
						input := textInput(bind(&a.cloneBranch)).Placeholder(tr("Default branch"))
						input.OnChange(handler(a.cloneFieldChanged))
						input.OnSubmit(safeEvent0(submit))
						recordedField(input.Element).Label(tr("Branch (optional)")).Style(s.Width(s.Fill))
					}).Error(live(func() string { return a.cloneBranchError }))
					a.cloneSpeedOptions()
					recordedInput(ui.Checkbox(home.cloneSubmodules, tr("Clone submodules"))).Disabled(liveBool(func() bool {
						return a.cloneMode() != repository.CloneFull || strings.TrimSpace(a.cloneSparse) != ""
					}))
				})
			})
			ui.Show(live(func() bool { return a.cloneURLError != "" || a.cloneDestinationError != "" || a.cloneError != "" }), func() {
				ui.Text(live(func() string {
					return strings.Join([]string{a.cloneURLError, a.cloneDestinationError, a.cloneError}, " ")
				})).Style(smallText(1), s.TextColor(s.Palette.Danger)).Selectable()
			})
		})
	})
}

func (a *app) professionalCloneHostedView(home *professionalHomeState) {
	a.ensureProfessionalCloneState()
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(680), s.Gap(12)).Children(func() {
			ui.Text(tr("Hosted services")).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
			ui.Text(tr("Choose a hosting account to browse repositories.")).
				Style(smallText(1), s.TextColor(s.Palette.TextMuted))
			ui.Show(live(func() bool { return !a.professionalGitHubEnabled() }), func() {
				navButton(tr("Add GitHub platform")).OnClick(handler(func() {
					a.setProfessionalGitHubEnabled(true)
					a.selectProfessionalCloneTab(home, professionalCloneGitHub)
				}))
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				ui.For(live(func() []hostingSource { return a.hostingSources() }),
					func(source hostingSource) string { return source.key },
					func(source hostingSource) {
						active := func() bool { return home.hostedSource.Peek() == source.key }
						row := navButtonBase().Label(source.label()).
							Tooltip(tr("Use this Git hosting account")).
							Checked(liveBool(active)).
							Style(s.Width(s.Fill), s.Height(34), s.Padding(0, 10), s.Gap(8),
								s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(1),
								s.BorderColor(s.Palette.Border), cornerRadius(5), classicBevel(false),
								restyled(func(t *ui.Theme) s.Attr {
									if active() {
										return s.Of(s.Background(t.Accent.Alpha(0.14)),
											s.BorderColor(t.Accent.Alpha(0.55)), s.TextColor(t.Accent))
									}
									return s.Of(s.Background(t.Surface), s.Hover(s.Background(t.SurfaceHover)))
								}))
						row.Children(func() {
							ui.Icon(hostingProviderIcon(hostingProviderName(source.account.Provider))).
								Style(s.FontSize(15), s.NoShrink(true))
							ui.Text(source.label()).Style(s.FontSize(12), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).Tooltip(source.label())
						})
						row.OnClick(handler(func() {
							home.hostedSource.Set(source.key)
							a.rememberHostingSource(source.key)
							redraw()
						}))
					})
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				navPrimaryButton(tr("Choose account")).
					Tooltip(tr("Read repositories from the chosen account")).
					OnClick(handler(func() {
						a.ensureProfessionalCloneState()
						if source := home.hostedSource.Peek(); source != "" {
							a.clonePicker.source = source
						}
						a.openClonePicker()
					}))
				navButton(tr("Manage Git hosting settings")).
					Tooltip(tr("Create, edit and load named Git hosting settings")).
					OnClick(handler(a.openHostingAccess))
			})
			ui.Show(live(func() bool { return strings.TrimSpace(a.cloneURL) != "" }), func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Background(s.Palette.Surface),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) })).Children(func() {
					ui.Text(tr("Selected repository")).Style(s.FontWeight(s.Bold))
					ui.Text(live(func() string { return repository.RedactSecrets(a.cloneURL) })).
						Style(smallText(1), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).Selectable().Tooltip(live(func() string {
						return repository.RedactSecrets(a.cloneURL)
					}))
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						navButton(tr("Use URL (Git)")).OnClick(handler(func() {
							a.updateProfessionalCloneDestination()
							a.selectProfessionalCloneTab(home, professionalCloneGit)
						}))
						navPrimaryButton(tr("Clone and open")).OnClick(handler(func() { a.beginCloneWithProfessionalOptions(true, home.cloneSubmodules.Peek()) }))
					})
				})
			})
			ui.Text(tr("GitHub CLI manages its own credentials. If the system credential store is unavailable, it may save a token in plain text.")).
				Style(smallText(1), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func (a *app) professionalCloneSVNView(home *professionalHomeState) {
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(680), s.Gap(12)).Children(func() {
		ui.Text(tr("URL (SVN)")).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
		ui.Text(tr("SVN cloning is not available in ugitgo yet. Use URL (Git) for Git repositories.")).
			Style(s.TextColor(s.Palette.TextMuted))
		ui.Field(tr("SVN repository URL"), func() {
			input := textInput(ui.NewSignal("")).Placeholder(tr("Not available in this version"))
			input.Disabled(true)
			recordedField(input.Element).Label(tr("SVN repository URL")).Style(s.Width(s.Fill))
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			navButton(tr("Open URL (Git)")).OnClick(handler(func() {
				home.cloneTab.Set(professionalCloneGit)
				redraw()
			}))
			navPrimaryButton(tr("Clone and open")).Disabled(true).
				Tooltip(tr("SVN is not supported by the clone backend."))
		})
	})
}

func (a *app) professionalManagerOpenView(home *professionalHomeState) {
	ui.DynamicOn(live(home.openView.Get), func(view int) {
		switch view {
		case professionalOpenPath:
			a.professionalManagerOpenPathView(home)
		case professionalOpenFavorites:
			a.professionalManagerRecentList(home, "Favorite repositories", professionalOpenFavorites)
		case professionalOpenGroups:
			a.professionalManagerRecentList(home, "Repository groups", professionalOpenGroups)
		default:
			a.professionalManagerRecentList(home, "Recent repositories", professionalOpenRecent)
		}
	})
}

func (a *app) professionalManagerRecentList(home *professionalHomeState, title string, view int) {
	services := currentServices()
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(860), s.Height(s.Fill), s.MinHeight(0), s.Gap(8), s.Padding(0, 0, 12, 0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			heading := tr(title)
			if title == "Recent repositories" && currentLanguage == "zh-Hans" {
				heading = "最近使用的仓库"
			}
			ui.Text(heading).Style(s.Height(20), s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text),
				s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
			filter := searchField(bind(&a.recentFilter))
			filter.Label(tr("Search recent folders"))
			hint := tr("Filter by name, path or group")
			fitSearchHint(filter, hint, tr("Search repositories"))
			filter.Element.Tooltip(hint)
			if home.moreReturn != nil {
				filter.AutoFocus()
			}
			filter.OnChange(handler(func() {
				home.groupQuery = ""
				home.filterFolds = nil
			}))
			filter.OnSubmit(handler(func() {
				a.syncRecent()
				a.syncProfessionalRecent(home)
				if a.selectedRecent >= 0 && a.selectedRecent < len(a.recentRepositories) {
					a.openRecent(a.recentRepositories[a.selectedRecent].Path)
				}
			}))
			a.professionalSearchKeys(home, filter)
			home.managerSearch = recordedInput(filter.Element).Label(tr("Search recent folders")).
				Style(s.Width(s.Fill), s.Height(32), s.Padding(0, 26, 0, 28), s.Background(s.Palette.Surface),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border), cornerRadius(0), classicBevel(false))
		})
		ui.Show(live(func() bool {
			a.syncRecent()
			a.syncProfessionalRecent(home)
			if view == professionalOpenGroups {
				return len(a.visibleRecent) == 0
			}
			return len(a.professionalRecentOrder(home)) == 0
		}), func() {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center),
				s.Gap(6), s.Padding(24)).Children(func() {
				ui.Icon(searchIcon).Style(s.FontSize(20), s.TextColor(s.Palette.TextMuted))
				ui.Text(live(func() string {
					if len(filterRecentMode(a.recentRepositories, "", nil)) == 0 {
						return tr("No repositories yet")
					}
					if view == professionalOpenFavorites && !a.professionalRecentHasFavorites() {
						return tr("No favorite repositories yet")
					}
					return tr("No folders match your search")
				})).Style(s.FontSize(14), s.FontWeight(s.Bold))
				ui.Text(live(func() string {
					if len(filterRecentMode(a.recentRepositories, "", nil)) == 0 {
						return tr("Open a folder or clone a repository to add one.")
					}
					if view == professionalOpenFavorites && !a.professionalRecentHasFavorites() {
						return tr("Pin a repository from its More actions menu to keep it here.")
					}
					return tr("Try a different name or path.")
				})).Style(smallText(1), s.TextColor(s.Palette.TextMuted))
			})
		}, func() {
			list := ui.ScrollView().Label(tr("Repositories")).KeepScrollbars(true).
				Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
			ui.AfterFrame(safeEvent0(func() { a.homeListRect = list.Bounds() }))
			list.Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(12, 0, 0, 0)).Children(func() {
					ui.For(live(func() []professionalRecentItem {
						a.syncRecent()
						a.syncProfessionalRecent(home)
						return a.professionalRecentItems(home)
					}), func(item professionalRecentItem) recentHistoryKey {
						return item.key
					}, func(item professionalRecentItem) {
						if item.kind == professionalRecentHeader {
							a.professionalManagerGroupHeader(home, item)
							return
						}
						a.professionalManagerRecentRow(home, item.key, list, services)
					})
				})
			})
		})
		ui.Text(live(func() string {
			a.syncRecent()
			a.syncProfessionalRecent(home)
			count := len(a.professionalRecentOrder(home))
			label := "%d folders"
			if count == 1 {
				label = "%d folder"
			}
			return trf(label, count)
		})).Style(smallText(1), s.TextColor(s.Palette.TextMuted))
	})
}

func (a *app) professionalManagerGroupHeader(home *professionalHomeState, item professionalRecentItem) {
	collapsed := func() bool { return home.folded(item.group, a.recentFilter) }
	toggle := func() {
		home.setFolded(item.group, a.recentFilter, !collapsed())
		a.syncProfessionalRecent(home)
	}
	label := item.header
	if item.group.custom == "" {
		label = tr(label)
	}
	button := navButtonBase().Key("professional-group-"+item.group.custom+"-"+item.header).Label(label).
		Checked(liveBool(func() bool { return !collapsed() })).Style(s.Width(s.Fill), s.Height(30), s.Padding(0, 8), s.Gap(8),
		s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(0), classicBevel(false),
		homeButtonHover(s.Palette.SurfaceHover))
	a.professionalGroupControls(home, button, item)
	button.Children(func() {
		ui.DynamicOn(live(collapsed), func(closed bool) {
			if closed {
				ui.Icon(chevronRightIcon).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				return
			}
			ui.Icon(chevronDownIcon).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		pillBadge(strconv.Itoa(item.count))
	})
	button.OnClick(handler(toggle))
}

func (a *app) professionalManagerRecentRow(home *professionalHomeState, key recentHistoryKey, list ui.Element, services uiServices) {
	window := ui.Current()
	repositoryFor := func() recentRepository {
		if i := a.recentIndex(key); i >= 0 {
			return a.recentRepositories[i]
		}
		return recentRepository{Path: key.path, EditorOnly: key.editorOnly}
	}
	selected := func() bool {
		a.syncProfessionalRecent(home)
		return a.selectedRecent >= 0 && a.selectedRecent == a.recentIndex(key)
	}
	row := ui.Row().Focusable().Role(ui.RoleButton).Label(trf("Open %s", key.path)).FocusRing(true).
		AccessSelected(live(selected))
	row.Style(s.Width(s.Fill), s.Height(professionalManagerRowHeight), s.NoShrink(true), s.Align(s.Stretch),
		s.Overflow(s.Clip), s.BorderWidth(0), classicBevel(false),
		restyled(func(t *ui.Theme) s.Attr {
			if selected() {
				return s.Of(s.Background(t.Accent.Alpha(0.16)), s.Hover(s.Background(t.Accent.Alpha(0.22))))
			}
			return s.Of(s.Background(s.Transparent), s.Hover(s.Background(t.SurfaceHover)))
		}))
	recordedInput(row)
	stopArea(row, list)
	skipStop(row, func() bool { return !selected() })
	var first ui.Element
	own := func() bool { return selected() && row.Focused() }
	a.onKeyShortcut(row, 0, ui.KeyUp, shortcut("home/recent-up", "Up", tr("Choose the repository above")), own,
		func() { a.moveRecentSelectionFrom(home, -1, true) })
	a.onKeyShortcut(row, 0, ui.KeyDown, shortcut("home/recent-down", "Down", tr("Choose the repository below")), own,
		func() { a.moveRecentSelection(home, 1) })
	a.onKeyShortcut(row, 0, ui.KeyRight, shortcut("home/recent-actions", "Right", tr("Move to the repository's actions")), own,
		func() { a.focusStop(first) })
	a.onKeyShortcut(row, 0, ui.KeyLeft, shortcut("home/recent-left", "Left", tr("Move to the left side of the page")), own,
		func() {
			if home.managerSearch.Valid() {
				home.managerSearch.Focus()
				return
			}
			a.moveFromStop(row, -1, 0)
		})
	a.onKeyShortcut(row, 0, ui.KeyEnter, shortcut("home/recent-open", "Enter", tr("Open")), own, func() {
		if !a.recentMulti {
			a.openRecent(key.path)
		}
	})
	ui.Watch(live(selected), func(chosen, _ bool) {
		if chosen {
			a.homeRowStop = row
		}
	})
	ui.Watch(uiRevision().Get, func(_, _ int) {
		if !a.revealRecent || !selected() {
			return
		}
		a.revealRecent = false
		row.ScrollIntoView(ui.ScrollIntoViewOptions{})
		if !window.FocusTakesText() {
			row.Focus()
		}
	})
	selectRow := func() {
		if i := a.recentIndex(key); i >= 0 {
			a.selectedRecent = i
			a.homeRowStop = row
			a.revealRecent = false
		}
	}
	row.OnClick(handler(func() {
		selectRow()
		row.Focus()
	}))
	row.OnPointer(safeEvent(onDoubleClick(func() {
		if a.recentMulti {
			return
		}
		selectRow()
		a.openRecent(key.path)
	})))
	a.professionalListKeys(home, row, professionalRecentItem{kind: professionalRecentRow, key: key})
	row.Drag(professionalRowDrag{home, key})
	a.professionalGroupDrop(home, row, func() professionalRepositoryGroup { return professionalGroupOf(repositoryFor()) })
	row.PopoverMenu(safeEvent(func(m *ui.Menu) { a.professionalRowMenu(m, home, key, services) }))
	row.Children(func() {
		ui.Box().Style(s.Width(2), s.Height(s.Fill), restyled(func(t *ui.Theme) s.Attr {
			if selected() {
				return s.Background(t.Accent)
			}
			return s.Background(s.Transparent)
		}))
		ui.DynamicOn(live(repositoryFor), func(repo recentRepository) {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Padding(0, 10, 0, 20),
				s.Gap(15)).Children(func() {
				ui.Box().Style(s.Width(30), s.Height(30), s.NoShrink(true), cornerRadius(6),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Palette.Accent.Alpha(0.12))).Children(func() {
					ui.Icon(folderIcon).Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
				})
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
						ui.Text(repo.displayName()).Tooltip(repo.Description).Style(s.FontSize(14), s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Accent), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
						if repo.Pinned {
							ui.Icon(pinIcon).Style(s.FontSize(11), s.NoShrink(true),
								s.TextColor(s.Palette.Accent)).Label(tr("Pinned")).Tooltip(tr("Pinned to the top"))
						}
					})
					ui.Text(repo.Path).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted),
						s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0)).Tooltip(repo.Path)
					// Keep the fixed 60px row to three lines even for grouped worktrees.
					group, identity := strings.TrimSpace(repo.Group), professionalRecentIdentityLabel(repo)
					if home.recentView.Peek() == professionalRecentGroups {
						group = ""
					}
					if group != "" || identity != "" {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
							detail := func(text string) {
								if text != "" {
									ui.Text(text).Tooltip(text).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted),
										s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
								}
							}
							detail(group)
							detail(identity)
							if repo.Worktree && strings.TrimSpace(repo.RepositoryPath) != "" {
								detail(tr("Main worktree") + " · " + repoName(repo.RepositoryPath))
							}
						})
					}
				})
				first = a.professionalCompactRecentActions(home, repo, row, selected, services)
			})
		})
	})
}

func (a *app) professionalManagerOpenPathView(home *professionalHomeState) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(746), s.Gap(0), s.Padding(0, 0, 16, 0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				ui.Text(tr("Folder path")).Style(s.Height(18))
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					input := textInput(bind(&a.path))
					input.Label(tr("Folder path"))
					input.Placeholder(live(func() string {
						if home.openType.Get() == 1 {
							return tr("ssh:// or docker:// remote address")
						}
						if runtime.GOOS == "windows" {
							return tr("Folder, ssh://, docker:// or wsl://, then Enter")
						}
						return tr("Folder, ssh:// or docker://, then Enter")
					}))
					input.AutoFocus()
					input.OnSubmit(handler(func() { a.submitProfessionalOpen(home) }))
					field := recordedField(input.Element).Label(tr("Folder path")).Style(s.Basis(0), s.Grow(1), s.MinWidth(0), s.Height(28))
					home.openPathInput, a.pickerPathFocus = field, field
					navButton(tr("Browse folder")).Style(s.MinWidth(100), s.Height(28), s.NoShrink(true)).Tooltip(tr("Choose a folder for this repository")).OnClick(handler(func() { a.browseProfessionalOpen(home) }))
					tabs := ui.Tabs(home.openType, tr("Local"), tr("Remote"))
					recordedInput(tabs.Element).Label(tr("Repository location type")).Style(s.Width(110), s.Height(28), s.NoShrink(true))
				})
			})
			ui.Box().Style(s.Height(4), s.NoShrink(true))
			ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				ui.Text(tr("Alias (optional)")).Style(s.Height(18))
				input := textInput(home.openAlias).Placeholder(tr("Optional display name"))
				input.OnSubmit(handler(func() { a.submitProfessionalOpen(home) }))
				recordedField(input.Element).Label(tr("Alias (optional)")).Style(s.Width(s.Fill), s.Height(28), s.MinWidth(0))
			})
			ui.Box().Style(s.Height(3), s.NoShrink(true))
			ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				ui.Text(tr("Group")).Style(s.Height(18))
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					input := textInput(home.openGroup).Placeholder(tr("Optional group"))
					input.OnSubmit(handler(func() { a.submitProfessionalOpen(home) }))
					recordedField(input.Element).Label(tr("Group")).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(28))
					button := navButton(tr("Choose group")).Style(s.MinWidth(100), s.Height(28), s.NoShrink(true))
					button.PopoverMenuButton(safeEvent(func(m *ui.Menu) {
						for _, name := range a.professionalCustomGroups() {
							m.Item(name).OnClick(handler(func() { home.openGroup.Set(name); home.openGroupClear.Set(false) }))
						}
						m.Item(tr("No group")).OnClick(handler(func() { home.openGroup.Set(""); home.openGroupClear.Set(true) }))
					}))
					keepStopArrows(button)
				})
			})
			ui.Box().Style(s.Height(30), s.NoShrink(true))
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				navPrimaryButton(tr("Open repository")).Style(s.Width(120), s.Height(28)).Tooltip(tr("Open the local or remote repository")).Disabled(liveBool(func() bool { return strings.TrimSpace(a.path) == "" })).OnClick(handler(func() { a.submitProfessionalOpen(home) }))
				navButton(tr("Cancel")).Style(s.Height(28), s.MinWidth(80)).OnClick(handler(func() { a.closeProfessionalManager(home) }))
			})
			ui.Show(live(func() bool { return home.openType.Get() == 1 }), func() {
				ui.Text(tr("Alias and group are applied when opening a local repository.")).Style(smallText(1), s.TextColor(s.Palette.TextMuted))
			})
			ui.Show(live(func() bool { return home.openError.Get() != "" }), func() {
				ui.Text(live(home.openError.Get)).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			})
		})
	})
}

func (a *app) submitProfessionalOpen(home *professionalHomeState) {
	path := strings.TrimSpace(a.path)
	if path == "" {
		home.openError.Set(tr("Enter a folder or remote address."))
		redraw()
		return
	}
	_, remote := canonicalRemoteReference(path)
	if home.openType.Peek() == 1 && !remote {
		home.openError.Set(tr("Enter an SSH or Docker address."))
		redraw()
		return
	}
	if home.openType.Peek() == 0 && remote {
		home.openError.Set(tr("Select Remote for an SSH or Docker address."))
		redraw()
		return
	}
	home.openError.Set("")
	if remote {
		a.clearProfessionalPendingOpen()
	} else {
		a.prepareProfessionalPendingOpen(path, home.openAlias.Peek(), home.openGroup.Peek(), home.openGroupClear.Peek() && strings.TrimSpace(home.openGroup.Peek()) == "")
	}
	a.closeProfessionalManager(home)
	a.path = path
	claim := a.claimOpen
	if claim != nil {
		a.claimOpen = func(path string) bool {
			claimed := claim(path)
			if claimed {
				a.applyProfessionalPendingOpen(path, true)
			}
			return claimed
		}
		defer func() { a.claimOpen = claim }()
	}
	a.openFromPicker()
}

const (
	professionalLFSFreshOnly     = "Git LFS requires a new folder that does not exist yet."
	professionalLFSMissing       = "Git LFS is unavailable. Install git-lfs or select None to continue without LFS."
	professionalLFSInstallFailed = "Local Git LFS setup failed. Check this repository before adding files."
)

func professionalProfileField(label string, value *ui.Signal[string], options []string, set func(string)) {
	ui.Field(tr(label), func() {
		display := func(v string) string {
			if v == "" {
				return tr("None")
			}
			return v
		}
		button := navButtonBase().Label(tr(label)).Disabled(!professionalCreationSafeSupported).
			Style(classicBevel(false), s.Width(s.Fill), s.MinWidth(0), s.Height(30), s.Padding(0, 8), s.Gap(4), s.Align(s.Center), s.Justify(s.Start))
		button.Children(func() {
			ui.Text(func() string { return display(value.Get()) }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
			ui.Icon(chevronDownIcon).Style(s.FontSize(12), s.NoShrink(true))
		})
		button.Menu(safeEvent(func(m *ui.Menu) {
			for _, v := range append([]string{""}, options...) {
				m.Item(display(v)).Radio(value.Peek() == v).OnClick(handler(func() { set(v) }))
			}
		}))
	}).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(4))
}

func professionalEngineChoices(home *professionalHomeState) {
	size := ui.Current().Size()
	ui.Field(tr("Game engine"), func() {
		engine := bindFunc(home.newEngine.Get, home.chooseEngine)
		ui.RadioGroup(func() {
			for _, opt := range []struct{ key, label string }{
				{"UnrealEngine", "UnrealEngine"}, {"Unity", "Unity"}, {"Other", tr("Other")}, {"", tr("None")},
			} {
				ui.Radio(engine, opt.key, opt.label).Disabled(!professionalCreationSafeSupported)
			}
		}).Label(tr("Game engine")).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12))
	}).Style(s.Gap(4), s.When(func() bool {
		return size.Get().Height <= 620 && size.Get().Width >= 800
	}, s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12)))
}

func professionalLFSNotice() {
	ui.Text(tr(professionalLFSFreshOnly)).Style(s.Width(s.Fill), smallText(1), s.TextColor(s.Palette.TextMuted))
	missing := ui.NewSignal(false)
	ui.Show(missing.Get, func() {
		ui.Text(tr(professionalLFSMissing)).Style(s.Width(s.Fill), smallText(1), s.TextColor(s.Palette.Danger))
	})
	services := currentServices()
	closed := false
	ui.OnCleanup(func() { closed = true })
	// Selection only looks up the tool. Run the version check at submit.
	go func() {
		_, err := exec.LookPath("git-lfs")
		services.Post(func() {
			if !closed {
				missing.Set(err != nil)
			}
		})
	}()
}

func (a *app) professionalManagerNewView(home *professionalHomeState) {
	ui.DynamicOn(live(home.newTab.Get), func(tab int) {
		if tab == professionalNewTMR {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
				s.Gap(10), s.Padding(24)).Children(func() {
				ui.Text(tr("TMR")).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
				ui.Text(tr("TMR templates are not available in ugitgo yet.")).
					Style(s.TextColor(s.Palette.TextMuted))
				navButton(tr("Repository")).OnClick(handler(func() {
					a.selectProfessionalNewTab(home, professionalNewRepository)
				}))
			})
			return
		}
		// Scroll only the fields and preview. Keep all three actions reachable
		// when a license, LFS warning or a long path adds another line.
		size := ui.Current().Size()
		short := func() bool { return size.Get().Height <= 620 }
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(1160), s.Height(s.Fill), s.MaxHeight(614), s.MinHeight(0)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(8), s.Padding(8, 0, 12, 0),
					s.When(func() bool { return size.Get().Height < 660 }, s.Gap(8))).Children(func() {

					if !professionalCreationSafeSupported {
						ui.Text(tr("Safe initial file creation is unavailable on this platform; ordinary repository creation remains available.")).Style(smallText(1), s.TextColor(s.Palette.Danger))
					}
					ui.Show(func() bool { return !home.newInit.Get() }, func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
							ui.Text(tr("Name")).Style(s.Height(16))
							input := textInput(home.newName)
							input.AutoFocus()
							recordedField(input.Element).Label(tr("Name")).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(28), s.When(short, s.Height(30)))
						})
					})
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text(tr("Description")).Style(s.Height(16))
						field := textArea(home.newDescription)
						// MyGo's default 80px minimum otherwise overrides the two-line field.
						recordedInput(field.Element).Label(tr("Description")).Tooltip(tr("Saved with this recent repository on this device.")).
							Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(100), s.Height(100),
								s.When(func() bool { return size.Get().Height <= 700 }, s.MinHeight(56), s.Height(56)),
								s.When(short, s.MinHeight(48), s.Height(48), s.Padding(4, 10)))
					})
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Text(tr("Group")).Style(s.Height(16))
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							input := textInput(home.newGroup).Placeholder(tr("Optional group"))
							recordedField(input.Element).Label(tr("Group")).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(28), s.When(func() bool { return size.Get().Height <= 700 }, s.Height(30)))
							button := navButton(tr("Choose group")).Style(s.MinWidth(128), s.Height(28), s.When(func() bool { return size.Get().Height <= 700 }, s.Height(30)), s.NoShrink(true))
							button.PopoverMenuButton(safeEvent(func(m *ui.Menu) {
								for _, name := range a.professionalCustomGroups() {
									m.Item(name).OnClick(handler(func() { home.newGroup.Set(name) }))
								}
								m.Item(tr("No group")).OnClick(handler(func() { home.newGroup.Set("") }))
							}))
							keepStopArrows(button)
						})
					})
					ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.NoShrink(true), s.When(func() bool { return size.Get().Height > 700 }, s.Height(218))).Children(func() {
						professionalEngineChoices(home)
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.End)).Children(func() {
							professionalProfileField("Git LFS", home.newLFS, []string{"Common", "Unity", "UnrealEngine"}, func(value string) {
								home.newLFS.Set(value)
								home.newError.Set("")
							})
							professionalProfileField("Git Ignore", home.newIgnore, []string{"Go", "Node", "Python", "macOS", "Unity", "UnrealEngine"}, func(value string) {
								home.newIgnore.Set(value)
							})
							professionalProfileField("License", home.newLicense, []string{"MIT"}, func(value string) {
								home.newLicense.Set(value)
								home.newError.Set("")
							})
						})
						ui.Show(func() bool { return home.newLFS.Get() != "" }, professionalLFSNotice)
						ui.Show(func() bool { return home.newLicense.Get() != "" }, func() {
							ui.Field(tr("Copyright holder"), func() {
								input := textInput(home.newHolder)
								recordedField(input.Element).Label(tr("Copyright holder")).Style(s.Width(s.Fill), s.Height(30), s.MinWidth(0))
							}).Style(s.Gap(4))
						})
					})
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text(tr("Local repository path")).Style(s.Height(16))
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							input := textInput(bindFunc(home.newPath.Get, func(value string) {
								home.newPath.Set(value)
								home.newError.Set("")
							}))
							input.Placeholder(tr("~/Projects/new-repository"))
							input.OnSubmit(handler(func() { a.startProfessionalNewRepository(home) }))
							recordedField(input.Element).Label(tr("Local repository path")).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(30))
							navButton(tr("Browse folder")).Style(s.MinWidth(128), s.Height(30), s.NoShrink(true)).OnClick(handler(func() { a.browseProfessionalNew(home) }))
						})
					})
					ui.Show(func() bool { return home.newError.Get() != "" }, func() { ui.Text(live(home.newError.Get)).Style(s.TextColor(s.Palette.Danger)) })
					ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Wrap(true), s.Align(s.Center)).Children(func() {
						recordedInput(ui.Checkbox(home.newReadme, tr("Initialize README"))).Disabled(func() bool { return !professionalCreationSafeSupported || home.newInit.Get() })
						recordedInput(ui.Checkbox(bindFunc(home.newInit.Get, home.chooseInPlace), tr("Initialize in selected path")).
							Tooltip(tr("Use this folder directly instead of adding the repository name.")))
						ui.Show(func() bool {
							return home.newPath.Get() != "" && !home.newInit.Get() && strings.TrimSpace(home.newName.Get()) != ""
						}, func() {
							target := func() string {
								path, ok := professionalCreationTarget(home.newPath.Get(), home.newName.Get(), false, home.newPicked)
								if !ok {
									return tr("Enter a single folder name or initialize in the selected path.")
								}
								return path
							}
							ui.Text(target).Tooltip(target).Style(s.Grow(1), s.Basis(0), s.MinWidth(110), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
						})
					})
					ui.Show(func() bool { return home.newLFS.Get() != "" || home.newIgnore.Get() != "" }, func() {
						ui.Text(tr("Read-only preview")).Style(s.FontWeight(s.Bold))
						ui.Text(func() string {
							var preview []string
							if rules, ok := professionalLFSRules(home.newLFS.Get()); ok {
								preview = append(preview, ".gitattributes\n"+rules)
							}
							if rules := professionalIgnoreTemplates[home.newIgnore.Get()]; rules != "" {
								preview = append(preview, ".gitignore\n"+rules)
							}
							return strings.Join(preview, "\n")
						}).Style(s.Width(s.Fill), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					})
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(12, 0, 16, 0), s.When(short, s.Padding(8, 0, 12, 0)),
				s.Align(s.Center), s.Justify(s.Start), s.Gap(8), s.Wrap(true)).Children(func() {
				navPrimaryButton(tr("Create repository")).Style(s.Width(120), s.Height(28), s.When(short, s.Height(30))).
					Tooltip(tr("Create and open the local repository")).
					OnClick(handler(func() { a.startProfessionalNewRepository(home) }))
				navButton(tr("Cancel")).Style(s.Height(28), s.MinWidth(80), s.When(short, s.Height(30))).OnClick(handler(func() { a.closeProfessionalManager(home) }))
				navButton(tr("Open as plain folder")).Style(s.Height(28), s.When(short, s.Height(30))).Disabled(func() bool {
					return home.newReadme.Get() || home.newIgnore.Get() != "" || home.newLFS.Get() != "" || home.newLicense.Get() != ""
				}).OnClick(handler(func() { a.createProfessionalFolder(home, false) }))
			})
		})
	})
}

// browseProfessionalOpen fills the form; confirming it remains the only open action.
func (a *app) browseProfessionalOpen(home *professionalHomeState) {
	generation := a.generation
	home.openBrowseSeq++
	sequence, originalPath, originalType := home.openBrowseSeq, a.path, home.openType.Peek()
	defaultPath := originalPath
	if _, remote := canonicalRemoteReference(defaultPath); remote {
		defaultPath = ""
	}
	options := mygo.OpenDialogOptions{Parent: a.window, Title: tr("Open Git Repository"), DefaultPath: defaultPath, ButtonLabel: tr("Open"), Directory: true}
	go func() {
		defer a.recoverBackground()
		paths, err := chooseRepositoryFolder(options)
		a.update(func() {
			if generation != a.generation || sequence != home.openBrowseSeq || a.path != originalPath || home.openType.Peek() != originalType ||
				!home.managerOpen.Peek() || home.managerSection.Peek() != professionalManagerOpen || home.openView.Peek() != professionalOpenPath {
				return
			}
			if err != nil {
				home.openError.Set(safeError(err))
				return
			}
			if len(paths) > 0 {
				a.path = paths[0]
			}
		})
	}()
}
