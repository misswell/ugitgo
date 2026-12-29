package app

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"

	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func (a *app) beginAddSubmodule() {
	name, path, url, branch, ok := a.submoduleFormValues()
	if !ok || a.actionBusy {
		return
	}
	a.beginRepositoryActionMessage(trf("Added submodule %s", name), "",
		func(ctx context.Context, session repository.Session) error {
			if branch != "" {
				if target, available := session.(submoduleBranchSession); available {
					return target.AddSubmoduleBranch(ctx, name, path, url, branch)
				}
				return errors.New("this repository cannot select a submodule branch")
			}
			return session.AddSubmodule(ctx, name, path, url)
		}, func() {
			a.selectedSubmodule = selectedSubmoduleIndex(a.snapshot.Submodules, path)
			a.syncSubmoduleRow()
			if a.professionalShellActive() && a.workspaceTab != sectionSubmodules {
				a.setWorkspaceTab(sectionSubmodules)
			}
			a.submoduleName = ""
			a.submodulePath = ""
			a.submoduleURL = ""
			a.submoduleBranch = ""
			a.submoduleQuickAdd = false
			a.showSubmoduleForm = false
		})
}

func (a *app) confirmDeleteSelectedSubmodule() {
	if a.selectedSubmodule < 0 || a.selectedSubmodule >= len(a.snapshot.Submodules) {
		return
	}
	a.confirmDeleteSubmodule(a.snapshot.Submodules[a.selectedSubmodule])
}

func (a *app) confirmDeleteSubmodule(submodule repository.Submodule) {
	if a.actionBusy || a.session == nil || submodule.Path == "" {
		return
	}
	a.askConfirm(confirmRequest{
		title:        "Delete Submodule",
		message:      trf("Delete submodule %s?", submodule.Path),
		detail:       "The checkout and Git metadata will be removed, and the superproject changes will be staged.",
		confirmLabel: "Delete",
		destructive:  true,
		run: func() {
			if _, ok := a.currentSubmodule(submodule.Path, submodule.Name, submodule.URL); !ok {
				return
			}
			a.beginRepositoryActionMessage(trf("Deleted submodule %s", submodule.Path), "",
				func(ctx context.Context, session repository.Session) error {
					return session.DeleteSubmodule(ctx, submodule.Path)
				}, nil)
		},
	})
}

func (a *app) currentSubmodule(path, name, url string) (repository.Submodule, bool) {
	for _, sub := range a.snapshot.Submodules {
		if sub.Path == path && sub.Name == name && sub.URL == url {
			return sub, true
		}
	}
	return repository.Submodule{}, false
}

func (a *app) visibleSubmodules() []int {
	rows := filteredSourceRows(len(a.snapshot.Submodules), a.submoduleFilter, func(source int) string {
		submodule := a.snapshot.Submodules[source]
		return strings.Join([]string{submodule.Name, submodule.Path, submodule.URL}, "\x00")
	})
	if !a.submoduleFilterState.applied.active() {
		return rows
	}
	return slicesKeep(rows, func(source int) bool {
		return submodulePasses(a.snapshot.Submodules[source], a.submoduleFilterState.applied)
	})
}

func (a *app) selectSubmoduleRow(row int) {
	selectFilteredRow(a.visibleSubmodules(), row, &a.selectedSubmoduleRow, &a.selectedSubmodule)
}

func (a *app) syncSubmoduleRow() {
	syncFilteredRow(a.visibleSubmodules(), &a.selectedSubmoduleRow, &a.selectedSubmodule)
}

// submoduleRowMenu is the right-click menu for a submodule row.
func (a *app) submoduleRowMenu(m *ui.Menu, at int) {
	submodule, ok := sourceRow(a.visibleSubmodules(), a.snapshot.Submodules, at)
	if !ok {
		return
	}
	root, generation := a.snapshot.Root, a.generation
	// A menu may outlive the rows from which it was opened. Resolve the path
	// again before each action instead of applying an old row index.
	target := func() (repository.Submodule, int, bool) {
		if a.actionBusy || a.session == nil || a.snapshot.Root != root || a.generation != generation {
			return repository.Submodule{}, -1, false
		}
		for i, current := range a.snapshot.Submodules {
			if current.Path == submodule.Path {
				return current, i, true
			}
		}
		return repository.Submodule{}, -1, false
	}
	selectTarget := func() (repository.Submodule, bool) {
		current, source, ok := target()
		if !ok {
			return repository.Submodule{}, false
		}
		a.selectedSubmodule, a.selectedSubmoduleRow = source, -1
		for row, visible := range a.visibleSubmodules() {
			if visible == source {
				a.selectedSubmoduleRow = row
				break
			}
		}
		return current, true
	}
	if a.submoduleDrawer() {
		a.submoduleNavigation(m, submodule, at)
	}
	m.Item(tr("Initialize / update")).Shortcut(a.menuKey("Submodules", 0, ui.KeyU)).Disabled(a.actionBusy).OnClick(handler(func() {
		if _, ok := selectTarget(); ok {
			a.updateSelectedSubmodule()
		}
	}))
	m.Item(tr("Update recursively")).Disabled(a.actionBusy).OnClick(handler(func() {
		if current, _, ok := target(); ok {
			a.updateSubmodules([]string{current.Path}, true, false)
		}
	}))
	m.Item(tr("Update to remote tracking branch")).Disabled(a.actionBusy).OnClick(handler(func() {
		if current, _, ok := target(); ok {
			a.updateSubmodules([]string{current.Path}, false, true)
		}
	}))
	m.Item(tr("Sync URL from .gitmodules")).Disabled(a.actionBusy).OnClick(handler(func() {
		if current, _, ok := target(); ok {
			a.syncSubmodules([]string{current.Path})
		}
	}))
	m.Item(tr("Edit URL")).Disabled(a.actionBusy).OnClick(handler(func() {
		if current, ok := selectTarget(); ok {
			a.submoduleEditPath, a.submoduleEditURL = current.Path, current.URL
			a.showSubmoduleEdit = true
		}
	}))
	m.Item(tr("Deinitialize")).Disabled(a.actionBusy).OnClick(handler(func() {
		if current, _, ok := target(); ok {
			a.confirmDeinitSubmodules(current.Path, current.Name)
		}
	}))
	m.Separator()
	m.Item(tr("Update all recursively")).Disabled(a.actionBusy).OnClick(handler(func() {
		if _, _, ok := target(); ok {
			a.updateSubmodules(nil, true, false)
		}
	}))
	m.Item(tr("Sync all submodule URLs")).Disabled(a.actionBusy).OnClick(handler(func() {
		if _, _, ok := target(); ok {
			a.syncSubmodules(nil)
		}
	}))
	m.Item(tr("Deinitialize all submodules")).Disabled(a.actionBusy).OnClick(handler(func() {
		if _, _, ok := target(); ok {
			a.confirmDeinitSubmodules("", "")
		}
	}))
	m.Separator()
	m.Item(tr("Delete submodule")).Shortcut(a.menuKey("Submodules", 0, ui.KeyD)).Disabled(a.actionBusy).OnClick(handler(func() {
		if current, ok := selectTarget(); ok {
			a.confirmDeleteSubmodule(current)
		}
	}))
}

func (a *app) submoduleFormModal() {
	a.repositoryFormModal(&a.showSubmoduleForm, 600, "Add Submodule",
		"Vendor another repository inside this one.", submodulesIcon, func() {
			addDisabled := func() bool {
				_, _, _, _, ok := a.submoduleFormValues()
				return a.actionBusy || !ok
			}
			field := func(value *string, label, placeholder string) ui.Element {
				input := textInput(bind(value)).Placeholder(tr(placeholder))
				input.OnSubmit(handler(func() {
					if !addDisabled() {
						a.beginAddSubmodule()
					}
				}))
				return recordedField(input.Element).Label(tr(label))
			}
			if a.submoduleDrawer() {
				field(&a.submoduleURL, "Repository URL", "git@example.com:team/library.git").AutoFocus()
				field(&a.submodulePath, "Checkout path", "vendor/library")
				if _, ok := a.session.(submoduleBranchSession); ok {
					field(&a.submoduleBranch, "Branch (optional)", "Default branch")
				}
				if !a.submoduleQuickAdd {
					field(&a.submoduleName, "Submodule name", "Checkout path")
				}
			} else {
				ui.Row().Style(s.Gap(8)).Children(func() {
					field(&a.submoduleName, "Submodule name", "library").Style(s.Grow(1)).AutoFocus()
					field(&a.submodulePath, "Checkout path", "vendor/library").Style(s.Grow(1))
				})
				field(&a.submoduleURL, "Repository URL", "git@example.com:team/library.git")
			}
			ui.Row().Style(s.Justify(s.End), s.Gap(4)).Children(func() {
				dialogSecondaryButton(tr("Cancel")).Disabled(liveBool(func() bool { return a.actionBusy })).
					OnClick(handler(func() {
						a.submoduleQuickAdd = false
						a.showSubmoduleForm = false
					}))
				navPrimaryButton(tr("Add")).Label(tr("Add submodule")).Disabled(liveBool(addDisabled)).OnClick(handler(a.beginAddSubmodule))
			})
		})
}

func (a *app) submodulesView() {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		a.collapsibleContentPaneSplit(&a.filePaneWidth, &a.workspacePaneCollapsed[sectionSubmodules],
			"Expand list pane", a.submoduleListPane, a.submoduleDetailPane)
	})
}

func (a *app) submoduleListPane() {
	drawer := a.professionalAuxSectionForView() == sectionSubmodules
	var pane ui.Element
	if drawer {
		pane = ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(s.Palette.Surface))
	} else {
		pane = a.repositoryListColumn(false)
	}
	pane.Children(func() {
		actions := []headerAction{
			refreshAction(a.repositoryRefresh("Refresh submodules", "Read the submodules again (F5)"), 2),
			buttonAction("Add submodule", "Vendor another repository", plusIcon, 14, 3, 1,
				func() bool { return a.actionBusy }, func() { a.submoduleQuickAdd = false; a.showSubmoduleForm = true }),
			a.listFilterAction(&a.submoduleFilterState, a.submoduleFilterSpec()),
		}
		if drawer {
			ui.Column().Style(s.Width(s.Fill), s.MinHeight(30), s.Padding(0, 6), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
				a.repositoryDrawerHeader(sectionSubmodules, "Submodules", func() int { return len(a.snapshot.Submodules) }, actions)
			})
		} else {
			paneHeader(submodulesIcon, "Configured submodules", actions, func() { paneCollapseButton(&a.workspacePaneCollapsed[sectionSubmodules], "Collapse list pane") })
		}
		a.listFilterChip(&a.submoduleFilterState, a.submoduleFilterSpec())
		if drawer {
			ui.Show(liveBool(func() bool { return a.submoduleDrawerSearch || a.submoduleFilter != "" }), a.submoduleSearch)
		}
		ui.Show(live(func() bool { return len(a.snapshot.Submodules) == 0 }), func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Icon(submodulesIcon).Style(s.FontSize(22), s.TextColor(s.Palette.TextMuted))
				ui.Text(tr("No submodules")).Style(s.TextColor(s.Palette.TextMuted))
			})
		}, func() { a.submoduleListRows(pane) })
	})
}

func (a *app) submoduleListRows(pane ui.Element) {
	if !a.submoduleDrawer() {
		a.submoduleSearch()
	}
	ui.Watch(uiRevision().Get, func(_, _ int) {
		// The list follows the chosen item as its rows move, and takes the
		// first one when a search or a filter hides it.
		row, source := a.selectedSubmoduleRow, a.selectedSubmodule
		syncFilteredRow(a.visibleSubmodules(), &a.selectedSubmoduleRow, &a.selectedSubmodule)
		if a.selectedSubmoduleRow != row || a.selectedSubmodule != source {
			redraw()
		}
	})
	ui.Show(live(func() bool { return len(a.visibleSubmodules()) == 0 }), func() {
		listSearchEmpty("No submodules match this search")
	}, func() {
		a.submoduleList.Chosen = a.selectSubmoduleRow
		list := a.keyboardList(&a.submoduleList, func() []repository.Submodule {
			rows := a.visibleSubmodules()
			items := make([]repository.Submodule, 0, len(rows))
			for row := range rows {
				if submodule, ok := sourceRow(rows, a.snapshot.Submodules, row); ok {
					items = append(items, submodule)
				}
			}
			return items
		}, func(submodule repository.Submodule) repository.Submodule { return submodule }, func(sub repository.Submodule, row ui.ListRow) {
			if a.submoduleDrawer() {
				a.professionalSubmoduleRow(sub, row, pane)
				return
			}
			a.submoduleListRow(sub, row)
		})
		list.Style(s.Grow(1), s.MinHeight(0))
		if a.submoduleDrawer() {
			list.RowHeight(32)
		}
	})
}

// submoduleListRow reads like a commit row: a mark at the left, the name, and
// what tells it apart under it.
func (a *app) submoduleListRow(submodule repository.Submodule, row ui.ListRow) {
	element := ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center),
		themed(func(t *ui.Theme) s.Attr { return s.Padding(8, 8+scrollbarGutter(t), 8, 8) }))
	element.Children(func() {
		ui.DynamicOn(row.Selected, func(selected bool) {
			tint, mark := s.Palette.Accent.Alpha(0.14), s.Palette.Accent
			if selected {
				tint, mark = s.Palette.AccentText.Alpha(0.2), s.Palette.AccentText
			}
			ui.Box().Style(s.Width(28), s.Height(28), cornerRadius(7), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
				s.Background(tint)).Children(func() {
				ui.Icon(submodulesIcon).Style(s.FontSize(15), s.TextColor(mark))
			})
		})
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(submodule.Name).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0)).Tooltip(submodule.Name)
			if subtitle := submoduleSubtitle(submodule); subtitle != "" {
				ui.Text(subtitle).Style(themed(func(t *ui.Theme) s.Attr { return s.TextColor(secondaryRowColor(t, row)) }),
					s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0)).Tooltip(subtitle)
			}
		})
	})
	element.ObserveInput(a.rightClickChooses(handler(func() {
		if a.selectedSubmoduleRow != row.Index() {
			a.selectSubmoduleRow(row.Index())
		}
	})))
	row.Element().PopoverMenu(safeEvent(func(m *ui.Menu) {
		a.submoduleRowMenu(m, row.Index())
		redraw()
	}))
}

func (a *app) submoduleDetailPane() {
	islandCard(ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Gap(12), s.Padding(16))).Children(func() {
		type chosen struct {
			ok        bool
			submodule repository.Submodule
		}
		ui.DynamicOn(live(func() chosen {
			if a.selectedSubmodule < 0 || a.selectedSubmodule >= len(a.snapshot.Submodules) {
				return chosen{}
			}
			return chosen{true, a.snapshot.Submodules[a.selectedSubmodule]}
		}), func(now chosen) {
			if !now.ok {
				a.emptyRegion("empty-submodule", tr("Select a submodule"), ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center))).
					Children(func() {
						ui.Text(tr("Select a submodule")).Style(s.TextColor(s.Palette.TextMuted))
					})
				return
			}
			a.submoduleDetail(now.submodule)
		})
	})
}

// submoduleSubtitle is the line under a submodule's name: its path when that
// is not the name already, else where it is cloned from.
func submoduleSubtitle(submodule repository.Submodule) string {
	if submodule.Path != "" && submodule.Path != submodule.Name {
		return submodule.Path
	}
	return submodule.URL
}

// submoduleDetail is the right-hand card: what the submodule is, the actions on
// it, and the ones that reach every submodule.
func (a *app) submoduleDetail(submodule repository.Submodule) {
	services := currentServices()
	busy := func() bool { return a.actionBusy }
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Box().Style(s.Width(34), s.Height(34), cornerRadius(9), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.Palette.Accent.Alpha(0.14))).Children(func() {
			ui.Icon(submodulesIcon).Style(s.FontSize(18), s.TextColor(s.Palette.Accent))
		})
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			title := ui.Text(submodule.Name).Style(s.FontSize(18), s.FontWeight(s.Bold), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0)).
				Tooltip(submodule.Name)
			// The title is text worth taking: a double click copies it.
			title.OnPointer(safeEvent(onDoubleClick(func() { a.notifyCopied(services, "title", submodule.Name) })))
			ui.Text(tr("Submodule")).Style(s.TextColor(s.Palette.TextMuted), smallText(1))
		})
	})
	ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center), s.Wrap(true)).Children(func() {
		iconTextButtonState("Initialize / update", "Check out the commit the superproject records", pullIcon,
			true, busy, a.updateSelectedSubmodule)
		iconTextButtonState("Update to remote", "Move to the tip of the submodule's remote tracking branch", cloudSyncIcon,
			false, busy, func() { a.updateSubmodules([]string{submodule.Path}, false, true) })
		toolbarSeparator()
		iconButton("Update recursively", "Update this submodule and the submodules inside it", refreshIcon, busy, func() {
			a.updateSubmodules([]string{submodule.Path}, true, false)
		})
		iconButton("Sync URL", "Copy this submodule's URL from .gitmodules into the repository's config", updateIcon, busy, func() {
			a.syncSubmodules([]string{submodule.Path})
		})
		iconButton("Show in file manager", "Show the checkout in the file manager", folderOpenIcon,
			func() bool { return a.actionBusy || a.location.IsRemote() }, func() {
				revealSavedFile(filepath.Join(a.snapshot.Root, filepath.FromSlash(submodule.Path)))
			})
		toolbarSeparator()
		iconButton("Delete", "Remove this submodule and stage the change", trashIcon, busy, a.confirmDeleteSelectedSubmodule)
	})
	a.submoduleCard(func() {
		a.submoduleField("Path", submodule.Path, "submodule path")
		a.submoduleField("Repository URL", submodule.URL, "submodule URL")
	})
	a.submoduleCard(func() {
		ui.Text(tr("Every submodule")).Style(s.FontWeight(s.Bold), smallText(1))
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			iconTextButtonState("Update all recursively", "Update every submodule and the ones inside them", refreshIcon,
				false, busy, func() { a.updateSubmodules(nil, true, false) })
			iconTextButtonState("Sync all URLs", "Copy every submodule's URL from .gitmodules into the config", updateIcon,
				false, busy, func() { a.syncSubmodules(nil) })
		})
	})
	ui.Spacer().Style(s.Grow(1))
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Icon(infoIcon).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
		ui.Text(tr("Submodule changes are committed in the superproject.")).
			Style(s.TextColor(s.Palette.TextMuted), smallText(1), s.Grow(1))
	})
}

// submoduleCard groups related facts or actions on a quiet raised surface.
func (a *app) submoduleCard(content func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), themed(func(t *ui.Theme) s.Attr { return s.Radius(chromeRadius(t.Radius + 2)) })).
		Children(content)
}

// submoduleField is one labelled value with a button that copies it.
func (a *app) submoduleField(label, value, copyName string) {
	services := currentServices()
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Text(tr(label)).Style(s.TextColor(s.Palette.TextMuted), smallText(1))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4)).Children(func() {
			ui.Text(value).Style(s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0)).Selectable().Tooltip(value)
			control := compactIconButton(navButton("")).Label(tr("Copy " + copyName)).
				Tooltip(tr("Copy " + copyName)).Disabled(value == "")
			control.Style(s.NoShrink(true)).Children(func() { ui.Icon(copyIcon).Style(s.FontSize(14), s.TextColor(s.Palette.Text)) })
			control.OnClick(handler(func() { a.notifyCopied(services, copyName, value) }))
		})
	})
}

func (a *app) updateSubmodules(paths []string, recursive, remote bool) {
	if a.actionBusy || a.session == nil {
		return
	}
	message := tr("Updated submodules")
	if remote {
		message = tr("Updated submodules to their remote tracking branches")
	}
	a.beginRepositoryActionMessage(message, "",
		func(ctx context.Context, session repository.Session) error {
			return session.UpdateSubmodules(ctx, paths, recursive, remote)
		}, nil)
}

func (a *app) syncSubmodules(paths []string) {
	if a.actionBusy || a.session == nil {
		return
	}
	a.beginRepositoryActionMessage(tr("Synchronized submodule URLs"), "",
		func(ctx context.Context, session repository.Session) error {
			return session.SyncSubmodules(ctx, paths)
		}, nil)
}

// confirmDeinitSubmodules empties one submodule's checkout (path "") or every
// one's. Work inside a checkout that was never pushed is lost, so it asks.
func (a *app) confirmDeinitSubmodules(path, name string) {
	if a.actionBusy || a.session == nil {
		return
	}
	message, done := tr("Deinitialize all submodules?"), tr("Deinitialized all submodules")
	var paths []string
	if path != "" {
		message, done = trf("Deinitialize submodule %s?", name), trf("Deinitialized submodule %s", name)
		paths = []string{path}
	}
	a.askConfirm(confirmRequest{
		title:        "Deinitialize",
		message:      message,
		detail:       "The checkout is emptied and changes in it that were never committed are lost. The submodule stays configured and can be initialized again.",
		confirmLabel: "Deinitialize",
		destructive:  true,
		run: func() {
			a.beginRepositoryActionMessage(done, "",
				func(ctx context.Context, session repository.Session) error {
					return session.DeinitSubmodules(ctx, paths)
				}, nil)
		},
	})
}

func (a *app) submoduleEditModal() {
	a.repositoryFormModal(&a.showSubmoduleEdit, 560, "Edit Submodule URL",
		"Point this submodule at another address.", submodulesIcon, func() {
			save := func() {
				url, path := strings.TrimSpace(a.submoduleEditURL), a.submoduleEditPath
				a.beginRepositoryActionMessage(tr("Updated submodule URL"), "",
					func(ctx context.Context, session repository.Session) error {
						return session.SetSubmoduleURL(ctx, path, url)
					}, func() { a.showSubmoduleEdit = false })
			}
			input := textInput(bind(&a.submoduleEditURL)).Placeholder(tr("git@example.com:team/library.git"))
			input.OnSubmit(handler(func() {
				if !a.actionBusy && strings.TrimSpace(a.submoduleEditURL) != "" {
					save()
				}
			}))
			recordedField(input.Element).Label(tr("Repository URL")).AutoFocus()
			ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				dialogSecondaryButton(tr("Cancel")).Disabled(liveBool(func() bool { return a.actionBusy })).
					OnClick(handler(func() { a.showSubmoduleEdit = false }))
				navPrimaryButton(tr("Save")).Label(tr("Save URL")).Disabled(liveBool(func() bool {
					return a.actionBusy || strings.TrimSpace(a.submoduleEditURL) == ""
				})).OnClick(handler(save))
			})
		})
}

func (a *app) submoduleSearch() {
	listSearchField(&a.sectionSearch[sectionSubmodules], &a.submoduleFilter,
		"Search submodules", "Filter by name, path, or URL",
		func() (int, int) { return len(a.visibleSubmodules()), len(a.snapshot.Submodules) },
		func() { a.selectSubmoduleRow(0) })
}
