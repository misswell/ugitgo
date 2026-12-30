package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	professionalChangesToolbarHeight float32 = 35
	professionalDefaultGroupHeight   float32 = 32
	professionalCommitBoxHeight      float32 = 224
	professionalCommitBoxMinHeight   float32 = 224
	professionalStashEntryHeight     float32 = 30
	professionalStashMetadataWidth   float32 = 252
	professionalDiffWidthDefault     float32 = 487
)

var (
	professionalSelectedRowBackground = s.Hex("#3c3c3c")
	professionalSelectedRowTextColor  = s.Hex("#cccccc")
)

var professionalChangeSelection = changeSectionSelection{
	active:     (*app).professionalChangesUGitDarkSelection,
	background: professionalSelectedRowBackground,
	text:       professionalSelectedRowTextColor,
}

func (a *app) professionalChangesView() {
	window := ui.Current()
	a.professionalChangeGroupDialog()
	ui.Watch(uiRevision().Get, func(_, _ int) {
		a.syncChangesPane()
		a.requestReviewedFiles()
		a.seedMergeMessage()
	})
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(s.Palette.Background)).Children(func() {
		a.professionalChangesToolbar()
		ui.Show(live(func() bool { return !a.canMutateGitWorkspace() && len(a.snapshot.Warnings) > 0 }), func() {
			warning := live(func() string { return strings.Join(a.snapshot.Warnings, "\n") })
			ui.Text(warning).Style(s.TextColor(s.Palette.Warning), s.MaxHeight(68)).Tooltip(warning)
		})
		a.professionalChangesFilterBadges()
		ui.Show(live(func() bool { return a.review.mode }), a.reviewFilterRow)
		ui.Show(live(func() bool {
			return a.snapshot.OperationState != nil && (!a.mergeInProgress() || !hasConflictedFiles(a.snapshot.Files) ||
				normalizeConflictActionStyle(a.settings.ConflictActionStyle) == conflictActionStyleGuided)
		}), a.operationContextView)
		// Measure the room below the toolbar and filters. The toolbar alone
		// takes two rows in a narrow lane. Keep the same editor mounted while
		// resizing so a draft, selection and template ownership survive.
		area := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0))
		room := area.Size()
		compact := live(func() bool {
			height := room.Get().Height
			return height > 0 && height < professionalCommitBoxHeight+professionalStashEntryHeight+2*a.professionalSectionMinimum(room.Get().Width)+changeDividerHeight
		})
		area.Children(func() {
			viewport := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0))
			size := viewport.Size()
			minimum := live(func() float32 {
				if len(a.mergeRows) > 0 && a.mergeInProgress() {
					// Three lists and a status row that can wrap.
					return 3*a.professionalSectionMinimum(0) + 64 + 2*changeDividerHeight
				}
				return 2*a.professionalSectionMinimum(size.Get().Width) + changeDividerHeight
			})
			// Lay the split out in the current viewport. Feeding its last
			// measured height back into the child puts the grip a frame behind
			// when the toolbar reflows. Scroll only if the rows cannot fit.
			short := func() bool {
				height := size.Get().Height
				return height > 0 && height < minimum()
			}
			viewport.Style(s.When(short, s.Overflow(s.Scroll))).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.NoShrink(true), s.MinHeight(minimum)).
					Children(func() { a.professionalChangesBody(window) })
			})
			a.professionalStashEntry()
			ui.Show(live(a.canMutateGitWorkspace), func() {
				ui.Show(live(func() bool { return a.identity.warning.kind != identityFine }), func() {
					ui.Column().Style(s.Width(s.Fill), s.MinHeight(0), s.MaxHeight(96), s.Overflow(s.Scroll)).Children(a.identityWarningView)
				})
				ui.Column().Label(tr("Commit area")).Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
					a.professionalCommitBoxLayout(compact)
				})
			})
		})
	})
}

func (a *app) professionalChangesToolbar() {
	busy := live(func() bool { return a.actionBusy || a.session == nil })
	toolbar := ui.Row().Label(tr("Changes toolbar")).Style(s.Width(s.Fill), s.Height(professionalChangesToolbarHeight),
		s.MinWidth(0), s.NoShrink(true), s.Align(s.Center), s.Gap(4), s.Padding(0, 8),
		s.Background(s.Palette.Background))
	size := toolbar.Size()
	wide := func() bool { return size.Get().Width >= 980 }
	searchFocused := ui.NewSignal(false)
	centered := live(func() bool {
		return size.Get().Width >= 250 && !searchFocused.Get() && strings.TrimSpace(a.fileSearch) == ""
	})
	// Keep the search field mounted while dragging the divider. On narrow
	// panes the trailing actions move below it, leaving room for both arrows.
	stacked := func() bool {
		width := size.Get().Width
		return width > 0 && width < 270 && !centered()
	}
	compact := live(func() bool {
		width := size.Get().Width
		return width < 360 || width < 380 && strings.TrimSpace(a.fileSearch) != ""
	})
	toolbar.Style(s.When(compact, s.Padding(0, 4)),
		s.When(stacked, s.Height(2*professionalChangesToolbarHeight), s.Padding(0, 4, professionalChangesToolbarHeight, 4)),
		s.When(centered, s.Padding(0), s.Gap(0)))
	// The compact search expands between two sets of buttons. Traverse
	// the buttons together before focusing the field and reflowing the bar.
	recordKeyGroup(toolbar, true).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true), s.When(wide, s.Width(s.Percent(47))),
			s.Dynamic(func() s.Attr {
				if centered() {
					return s.Of(s.Width((size.Get().Width-100)/2), s.Padding(0, 5))
				}
				return s.Of()
			})).Children(func() {
			// With both search arrows visible at 160 DIP, give the decorative
			// icon's width to the query, keeping the native input mounted.
			ui.Show(live(func() bool { return !centered() && (size.Get().Width >= 180 || strings.TrimSpace(a.fileSearch) == "") }), func() {
				ui.Icon(changesIcon).Style(s.FontSize(14), s.TextColor(s.Palette.Accent), s.NoShrink(true))
			})
			// Search navigation takes the title's space when the localized
			// label would push the final collapse control outside the pane.
			ui.Show(live(func() bool {
				width := size.Get().Width
				return !centered() && (width >= 380 || width >= 320 && strings.TrimSpace(a.fileSearch) == "")
			}), func() {
				ui.Text(tr("Changes")).Style(s.FontSize(14), s.FontWeight(s.Bold), s.SingleLine(true), s.NoShrink(true))
			})
			ui.Show(live(func() bool {
				return !centered() && len(a.snapshot.Files) > 0 && (size.Get().Width >= 400 || size.Get().Width >= 180 && strings.TrimSpace(a.fileSearch) == "")
			}), func() {
				count := func() int { return len(a.snapshot.Files) }
				pillBadge(live(func() string {
					if shown := a.shownChangeFiles(); a.changesNarrowed() && shown != count() {
						return fmt.Sprintf("%d / %d", shown, count())
					}
					return fmt.Sprint(count())
				})).Tooltip(live(func() string {
					if shown := a.shownChangeFiles(); a.changesNarrowed() && shown != count() {
						return trf("%d of %d changed files match the search or filters", shown, count())
					}
					return trf("%d changed files", count())
				}))
			})
			ui.Show(live(func() bool { return a.fileMutation.phase != fileMutationIdle }), func() {
				ui.Row().Style(s.MinWidth(0), s.When(func() bool { return size.Get().Width < 640 }, s.MaxWidth(16), s.Overflow(s.Clip))).Children(a.fileMutationIndicator)
			})
			// Sorting is only applied to professional Git rows. Do not expose a
			// control that silently has no effect in a jj repository.
			ui.Show(live(func() bool { return (centered() || size.Get().Width >= 520) && !a.jjMode() }), a.professionalChangeSortButton)
			ui.Show(centered, a.changesFilterPopover)
		})
		ui.Show(centered, a.professionalFileViewModes)
		field := searchField(bind(&a.fileSearch))
		fitSearchHint(field, tr("Search files"))
		a.sectionSearch[sectionChanges] = recordedField(field.Element).Label(tr("Search files")).
			Style(s.Width(190), s.MinWidth(80), s.Shrink(1), s.When(stacked, s.MinWidth(72), s.Grow(1)),
				s.Dynamic(func() s.Attr {
					if centered() {
						// Keep the native text input and its focus, but show just
						// the centered magnifier until it is activated.
						const searchWidth = 32
						pad := min(float32(16), max(float32(0), (size.Get().Width-100)/2-searchWidth-2*iconButtonWidth-iconButtonGap-8))
						return s.Of(s.Width(searchWidth), s.Height(26), s.MinHeight(0), s.Padding(3, 0, 3, 28), s.Margin(0, 4, 0, pad),
							s.MinWidth(0), s.NoShrink(true), s.Background(s.Transparent), s.BorderWidth(0), s.Hover(s.Background(s.Palette.SurfaceHover)))
					}
					return s.Of()
				}))
		a.sectionSearch[sectionChanges].OnFocus(safeEvent(func(focused bool) { searchFocused.Set(focused) }))
		a.searchNavigationButtons(live(func() bool { return strings.TrimSpace(a.fileSearch) != "" }))
		// Six commands plus More and Collapse. At reference width the
		// search and filter stay next to this group instead of a wide spacer.
		const wideActions = 8*iconButtonWidth + 6*iconButtonGap + 8
		ui.Row().Style(s.Grow(1), s.Basis(0), s.Align(s.Center), s.Gap(8),
			s.MinWidth(3*iconButtonWidth+iconButtonGap+8),
			s.When(wide, s.Grow(0), s.Basis(wideActions), s.NoShrink(true)),
			s.When(compact, s.Gap(4), s.MinWidth(3*iconButtonWidth+iconButtonGap+4)),
			s.When(stacked, s.Position(s.Absolute), s.Left(4), s.Right(4), s.Bottom(0), s.Height(professionalChangesToolbarHeight)),
			s.When(centered, s.Grow(1), s.Basis(0), s.MinWidth(iconButtonWidth), s.Gap(0), s.Padding(0, 5, 0, 0)),
		).Children(func() {
			ui.Show(live(func() bool { return !centered() }), a.changesFilterPopover)
			ui.DynamicOn(func() bool { return centered() && size.Get().Width < 300 }, func(fold bool) {
				a.changesHeaderActions(busy, func() bool { return !centered() }, fold)
			})
		})
	})
}

// The changes and commit panes switch the same preference. Use the same
// pair of adjoining controls so neither the hit area nor the icon moves.
func (a *app) professionalFileViewModes() {
	ui.Row().Style(s.Width(100), s.Height(25), s.NoShrink(true), s.Align(s.Center), s.Gap(0)).Children(func() {
		professionalFileModeButton("List", "Show files as a flat list", "Show every full file path", diffUnifiedIcon,
			func() bool { return !a.fileTreeMode }, func() { a.fileTreeMode = false })
		professionalFileModeButton("Tree", "Show files as tree", "Group files by directory", folderIcon,
			func() bool { return a.fileTreeMode }, func() { a.fileTreeMode = true })
	})
}

func professionalFileModeButton(text, label, tooltip string, icon *ui.SVG, active func() bool, run func()) {
	on := liveBool(active)
	button := navButtonBase().Label(tr(label)).Tooltip(tr(tooltip)).Checked(on).
		Style(s.Width(50), s.Height(25), s.NoShrink(true), s.Padding(0), s.Align(s.Center), s.Justify(s.Center), s.Gap(3), cockpitRadius(0), selectedButtonLook(on))
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(12), s.NoShrink(true))
		ui.Text(tr(text)).Style(s.FontSize(12), s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"))
	})
	button.OnClick(handler(run))
}

func (a *app) professionalChangesFilterBadges() {
	filterBadgeRow(a.changesFilterParts, func() {
		clearFilterButton("Clear every filter and show all files", a.clearChangesFileFilters)
	})
}

// professionalChangesWorkspace keeps the Changes page flat like UGit while
// retaining the collapsible rail and the remembered list width. Until the user
// drags it, the right diff holds the UGit reference width and the list takes
// the rest of the window.
func (a *app) professionalChangesWorkspace() {
	if a.settings.ClassicLayout {
		a.collapsibleContentPaneSplit(&a.changesPaneWidth, &a.filePaneCollapsed,
			"Expand file list", a.filesView, a.fileDetailsView)
		return
	}
	host := ui.Box().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(s.Palette.Background))
	size := host.Size()
	if !a.professionalChangesWidthReady {
		a.professionalChangesWidthReady = true
		if a.changesPaneWidth > 0 && a.changesPaneWidth != defaultSidePaneWidth {
			a.professionalChangesWidthDragged = true
			a.professionalChangesPaneWidth = a.changesPaneWidth
		}
	}
	autoWidth := func(available float32) float32 {
		// With the directory tree open, give a 1024-point window a
		// 250-point list and a 524-point diff. Ease back to the wide
		// layout without jumping as the tree or window is resized.
		return max(float32(160), min(float32(250), available-260), available-professionalDiffWidthDefault-min(float32(37), max(float32(0), (900-available)*0.35)))
	}
	host.Children(func() {
		var applied float32
		ui.Watch(live(func() float32 { return size.Get().Width }), func(available, _ float32) {
			if a.professionalChangesWidthDragged || available <= 0 {
				return
			}
			next := autoWidth(available)
			applied = next
			if a.professionalChangesPaneWidth != next {
				a.professionalChangesPaneWidth = next
				redraw()
			}
		})
		ui.Watch(live(func() float32 { return a.professionalChangesPaneWidth }), func(value, _ float32) {
			if value <= 0 || a.professionalChangesWidthDragged {
				return
			}
			if applied > 0 {
				if diff := value - applied; diff > 0.5 || diff < -0.5 {
					a.professionalChangesWidthDragged = true
					redraw()
				}
			}
		})
		if available := ui.Untrack(size.Get).Width; available > 0 && !a.professionalChangesWidthDragged {
			a.professionalChangesPaneWidth = autoWidth(available)
		}
		collapsiblePaneSplitLane(&a.professionalChangesPaneWidth, &a.filePaneCollapsed,
			"Expand file list", a.filesView, a.professionalRightPane)
	})
}

func (a *app) professionalRightPane() {
	ui.DynamicOn(live(func() bool { return a.professionalChangesStashOpen }), func(open bool) {
		if open {
			a.professionalStashOverlay()
			return
		}
		ui.DynamicOn(live(func() int {
			p := &a.professionalPending.pointer
			if len(p.paths) > 1 && p.snapshot == a.snapshotSeq && !a.fileEditing && a.professionalPendingIndependent() {
				return len(p.paths)
			}
			return 0
		}), func(count int) {
			if count == 0 {
				a.professionalDiffOrConflictDetails()
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(trf("%d files selected", count)).Style(s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}

// toggleProfessionalChangesStash replaces only the right-hand detail pane
// with saved work. The changes list and the commit area stay mounted.
func (a *app) toggleProfessionalChangesStash() {
	if a.workspaceTab != sectionChanges || a.jjMode() {
		return
	}
	a.professionalChangesStashOpen = !a.professionalChangesStashOpen
	if a.professionalChangesStashOpen {
		a.syncStashRow()
	}
	redraw()
}

func (a *app) professionalStashOverlay() {
	// The keyboard list resolves rows through visibleStashes. Borrow the quick
	// filter only while mounted and restore the standalone page on teardown.
	savedFilter, generation := a.stashFilter, a.generation
	savedMode, savedChecked := a.stashSelectionMode, a.stashChecked
	a.stashSelectionMode, a.stashChecked = false, nil
	a.stashFilter = ""
	a.syncStashRow()
	ui.OnCleanup(func() {
		if generation == a.generation {
			a.stashFilter = savedFilter
			a.stashSelectionMode, a.stashChecked = savedMode, savedChecked
			a.syncStashRow()
		}
	})
	if a.professionalChangesStashListPct <= 0 {
		a.professionalChangesStashListPct = 50
	}
	ui.Column().Role(ui.RoleRegion).Label(tr("Stashed Changes")).
		Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(32), s.NoShrink(true), s.Align(s.Center), s.Gap(8), s.Padding(0, 8)).Children(func() {
			ui.Icon(stashIcon).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			ui.Text(tr("Stashed Changes")).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"))
			ui.Show(live(func() bool { return len(a.snapshot.Stashes) > 0 }), func() {
				pillBadge(live(func() string { return fmt.Sprint(len(a.snapshot.Stashes)) }))
			})
			ui.Spacer()
			flatIconButton("Return to diff", "Show the selected file diff (Ctrl+H)", closeIcon, 14, 4, nil,
				a.toggleProfessionalChangesStash)
		})
		paneSplitPercent(&a.professionalChangesStashListPct,
			a.professionalStashListPane, a.professionalStashDetailPane).Style(s.Grow(1), s.MinHeight(0))
	})
}

func (a *app) professionalStashListPane() {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(4, 8), s.Gap(4)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(28), s.NoShrink(true), s.Align(s.Center), s.Gap(4)).Children(func() {
			ui.Text(tr("Stashes")).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.Ellipsis("…"))
			a.stashSelectionModeButton()
			listRefreshButton(a.repositoryRefresh("Refresh stashes", "Read the stashes again (F5)"))
		})
		ui.Show(live(func() bool { return len(a.snapshot.Stashes) == 0 }), func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(tr("No stashes")).Style(s.TextColor(s.Palette.TextMuted))
			})
		}, func() {
			var field ui.Element
			listSearchField(&field, &a.stashFilter, "Search saved work", "Filter by name or message (*)",
				func() (int, int) { return len(a.visibleStashes()), len(a.snapshot.Stashes) }, func() {
					a.selectStashRow(0)
					if a.selectedStashRow >= 0 {
						a.stashList.ScrollIntoView(0)
					}
				})
			ui.Watch(uiRevision().Get, func(_, _ int) {
				row, source := a.selectedStashRow, a.selectedStash
				a.syncStashRow()
				if row != a.selectedStashRow || source != a.selectedStash {
					redraw()
				}
			})
			ui.Show(live(func() bool { return len(a.visibleStashes()) == 0 }), func() {
				listSearchEmpty("No stashes match this search")
			}, func() {
				a.stashList.Chosen = a.selectStashRow
				list := a.keyboardList(&a.stashList, func() []repository.Stash {
					rows := a.visibleStashes()
					stashes := make([]repository.Stash, 0, len(rows))
					for _, source := range rows {
						stashes = append(stashes, a.snapshot.Stashes[source])
					}
					return stashes
				}, func(stash repository.Stash) repository.Stash { return stash }, a.stashListRow)
				// The parent hash and local time wrap below the subject in a
				// narrow drawer. Keep a fixed row pitch across hover and selection.
				list.RowHeight(54)
				size := list.Element.Size()
				ui.Watch(func() bool { return size.Get().Width < professionalStashMetadataWidth }, func(narrow, _ bool) {
					if narrow {
						list.RowHeight(72)
					} else {
						list.RowHeight(54)
					}
				})
				list.Style(s.Grow(1), s.MinHeight(0))
			})
		})
	})
}

func (a *app) professionalStashDetailPane() {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(4, 8), s.Gap(4)).Children(func() {
		a.stashDetailContent("No stash selected")
	})
}

func (a *app) professionalChangesBody(window *ui.Context) {
	type layout struct {
		empty, filtered, mergePresent, merging bool
		pendingIndependent                     bool
		mergeOpen, stagedOpen, workOpen        bool
		undo                                   string
		mergeCount, stagedCount, workCount     int
	}
	ui.DynamicOn(live(func() layout {
		sections := a.changeSectionsOf(a.changeRows)
		undo := ""
		if record, ok := a.latestUndoableRecord(); ok && len(a.snapshot.Files) == 0 {
			undo = fmt.Sprintf("%s\x00%d", record.Summary, record.FinishedAt)
		}
		return layout{
			empty:              len(a.snapshot.Files) == 0,
			filtered:           sections.mergeCount+sections.stagedCount+sections.changesCount == 0,
			mergePresent:       sections.mergeBase >= 0,
			merging:            a.mergeInProgress(),
			pendingIndependent: a.professionalPendingIndependent(),
			mergeOpen:          a.mergeExpanded,
			stagedOpen:         a.stagedExpanded,
			workOpen:           a.changesExpanded,
			undo:               undo,
			mergeCount:         sections.mergeCount,
			stagedCount:        sections.stagedCount,
			workCount:          sections.changesCount,
		}
	}), func(state layout) {
		switch {
		case state.empty:
			// Keep the keyboard pane and the timed undo hint even when both
			// sections are folded. Other workflows keep their own empty state.
			empty := a.changesEmptyPane(ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center)))
			empty.Children(func() {
				if state.pendingIndependent {
					a.professionalChangeSectionsBody(a.changeSectionsOf(a.changeRows), window)
				}
				if !state.pendingIndependent || !state.workOpen {
					ui.Text(tr("Working tree clean")).Style(s.TextColor(s.Palette.TextMuted))
				}
				if record, ok := a.latestUndoableRecord(); ok && record.FinishedAt != 0 {
					remaining := undoHintWindow - time.Since(time.Unix(record.FinishedAt, 0))
					if remaining > 0 {
						shown := ui.NewSignal(true)
						ui.OnCleanup(safeEvent0(window.After(remaining+100*time.Millisecond, safeEvent0(func() { shown.Set(false) }))))
						ui.Show(shown, func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Padding(8, 0, 0, 0)).Children(func() {
								pillBadge(tr("Ctrl+Z")).Style(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))
								ui.Text(trf("Undo %s", record.Summary)).Style(s.SingleLine(true),
									s.TextColor(s.Palette.TextMuted), smallText(1)).Tooltip(record.Summary)
							})
						})
					}
				}
			})
		case state.filtered:
			a.emptyChangesFilterResult()
		default:
			a.professionalChangeSectionsBody(a.changeSectionsOf(a.changeRows), window)
		}
	})
}

func (a *app) professionalChangeSectionsBody(sections changeSections, window *ui.Context) {
	if sections.mergeBase >= 0 || !a.canMutateGitWorkspace() {
		if sections.mergeBase >= 0 && a.mergeInProgress() && a.canMutateGitWorkspace() && !a.settings.ClassicLayout {
			a.professionalConflictSections(sections)
			return
		}
		a.changeSectionsBody(sections)
		return
	}
	host := ui.Column().Label(tr("Changes sections")).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(8))
	host.Children(func() {
		pendingTitle := a.professionalPendingSectionTitle()
		work := func() {
			if len(a.snapshot.Files) == 0 {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
					a.changeHeaderRow("Changes", nil, func() int { return 0 }, true, changeSectionChanges)
					ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text(tr("Working tree clean")).Style(s.TextColor(s.Palette.TextMuted))
					})
				})
				return
			}
			a.changeSectionView("Changes", nil, &a.fileList, true, changeSectionChanges, true, &professionalChangeSelection)
		}
		switch {
		case !a.changesExpanded && !a.stagedExpanded:
			a.changeSectionView("Changes", nil, &a.fileList, false, changeSectionChanges, false, &professionalChangeSelection)
			a.changeSectionView(pendingTitle, nil, &a.stagedList, false, changeSectionStaged, false, &professionalChangeSelection)
		case !a.changesExpanded:
			a.changeSectionView("Changes", nil, &a.fileList, false, changeSectionChanges, false, &professionalChangeSelection)
			a.changeSectionView(pendingTitle, nil, &a.stagedList, true, changeSectionStaged, true, &professionalChangeSelection)
		case !a.stagedExpanded:
			work()
			a.changeSectionView(pendingTitle, nil, &a.stagedList, false, changeSectionStaged, false, &professionalChangeSelection)
		default:
			a.professionalChangesSplit(window, work)
		}
	})
}

func (a *app) professionalChangesUGitDarkSelection(window *ui.Context) bool {
	theme := window.Theme()
	return theme != nil && theme.Dark &&
		a.settings.Theme == "UGit Dark" &&
		!a.settings.ClassicLayout &&
		a.workspaceTab == sectionChanges &&
		!a.jjMode()
}

// professionalPendingSectionTitle names the lower section by the mode in
// force: an independent pending selection is not the Git index.
func (a *app) professionalPendingSectionTitle() string {
	if a.professionalPendingIndependent() {
		return "Pending Changes"
	}
	return "Staged Changes"
}

// The section count already includes search and review filters, even when
// folders are folded. Git's staged flags say nothing about this selection.
func (a *app) professionalPendingMoveButton(fromPending bool, count func() int) {
	grouped := func() bool { return !fromPending && a.professionalHasChangeGroups() }
	ui.DynamicOn(live(func() bool { return a.changesNarrowed() || grouped() }), func(filtered bool) {
		label, tip, icon, move := "Stage all changes", "Add all files to pending commit", arrowDownIcon, a.stageAllShown
		if filtered {
			label, tip = "Stage matching changes", "Add matching files to pending commit"
		}
		if fromPending {
			label, tip, icon, move = "Unstage all changes", "Remove all files from pending commit", arrowUpIcon, a.unstageAllShown
			if filtered {
				label, tip = "Unstage matching changes", "Remove matching files from pending commit"
			}
		}
		a.flatActionButton(label, tip, icon, 14, 4, live(func() bool {
			return a.actionBusy || !a.professionalPendingIndependent() || count() == 0 || (grouped() && firstChangeFile(a.changesRows) < 0)
		}), move)
	})
}

const (
	professionalSectionTitleHeight  float32 = 30
	professionalStackedHeaderHeight float32 = 56
)

func professionalChangeHeaderStacked(width float32) bool { return width > 0 && width < 200 }

func (a *app) professionalSectionMinimum(width float32) float32 {
	title := professionalSectionTitleHeight
	if professionalChangeHeaderStacked(width) {
		title = professionalStackedHeaderHeight
	}
	return title + changeSectionGap + a.changeListRowHeight() + 2
}

func (a *app) professionalChangesSplit(window *ui.Context, work func()) {
	host := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	size := host.Size()
	host.Children(func() {
		var applied float32
		ui.Watch(live(func() float32 { return a.changesTopHeight }), func(value, _ float32) {
			if applied != 0 && value != applied {
				a.changesTopAuto = false
			}
		})
		type fit struct {
			height, width, row float32
			changes            int
			staged             int
		}
		ui.Watch(live(func() fit {
			return fit{size.Get().Height, size.Get().Width, a.changeListRowHeight(), len(a.changesRows), len(a.stagedRows)}
		}), func(now, _ fit) {
			theme := ui.Untrack(window.Theme)
			row := now.row
			topMin := changeHeaderHeight
			if now.changes > 0 {
				topMin = changeSectionHeight(theme, 1, 1, true, row)
			}
			next := a.changesTopHeight
			if a.changesTopAuto {
				next = now.height / 2
				if now.changes > 0 || a.professionalPendingIndependent() {
					// UGit's Default group occupies a row above the top list.
					// Splitting the content equally gives that placeholder half
					// its height back to the upper pane.
					next += professionalDefaultGroupHeight / 2
				}
			}
			if limit, known := changeTopLimit(theme, now.height, now.staged, row); known {
				minimum := a.professionalSectionMinimum(now.width)
				if now.height < 2*minimum+professionalDefaultGroupHeight+changeDividerHeight {
					// The usual Default-group offset would take space from
					// the only visible file in the lower list.
					topMin = min(minimum, (now.height-changeDividerHeight)/2)
					limit = now.height - topMin - changeDividerHeight
					if a.changesTopAuto {
						next = (now.height - changeDividerHeight) / 2
					}
				} else if professionalChangeHeaderStacked(now.width) {
					topMin = minimum
					limit = now.height - minimum - changeDividerHeight
				}
				limit = max(limit, topMin)
				next = min(max(next, topMin), limit)
			}
			applied = next
			if a.changesTopHeight != next {
				a.changesTopHeight = next
				redraw()
			}
		})
		paneSplitVerticalInCardLined(&a.changesTopHeight, work,
			func() {
				a.changeSectionView(a.professionalPendingSectionTitle(), nil, &a.stagedList, true, changeSectionStaged, true, &professionalChangeSelection)
			}).Style(s.Grow(1), s.MinHeight(0))
	})
}

func (a *app) professionalStashEntry() {
	entry := navButtonBase()
	size := entry.Size()
	entry.Label(tr("Stashed Changes")).Tooltip(live(func() string {
		if a.professionalChangesStashOpen {
			return tr("Return to diff")
		}
		return tr("Open stashed changes")
	})).
		Style(s.Width(s.Fill), s.Height(professionalStashEntryHeight), smallText(1), s.LineHeight(1.5), s.NoShrink(true), s.Align(s.Center), s.Gap(5),
			s.Padding(0, 10), s.When(func() bool { return size.Get().Width < 240 }, s.Padding(0, 6), s.Gap(4)), s.Justify(s.Start), s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover))).
		OnClick(handler(a.toggleProfessionalChangesStash)).Children(func() {
		ui.Icon(stashIcon).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		ui.Text(tr("Stashed Changes")).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.Ellipsis("…")).Tooltip(tr("Stashed Changes"))
		ui.Show(live(func() bool { return len(a.snapshot.Stashes) > 0 }), func() {
			pillBadge(live(func() string { return fmt.Sprint(len(a.snapshot.Stashes)) }))
		})
		ui.Text("Ctrl+H").Style(smallText(1), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
	})
}

func (a *app) professionalChangeDoubleClick(change changeRow) func(ui.InputEvent) {
	return func(event ui.InputEvent) {
		if event.Kind != ui.InputPointerDown || event.Button != 0 || event.Clicks != 2 || event.Mods&(ui.Shift|ui.Cmd|ui.Ctrl) != 0 {
			return
		}
		a.professionalToggleChange(change)
	}
}

func (a *app) professionalToggleChange(change changeRow) {
	if a.jjMode() || a.actionBusy || a.session == nil || !a.canMutateGitWorkspace() {
		return
	}
	file, ok := a.professionalSnapshotFile(change.file.Path)
	if !ok {
		file = change.file
	}
	if a.changeBatchOf(change.staged).mode {
		return
	}
	if _, selected := a.selectedLineCount(); selected {
		a.notify("", tr("Keep the line selection"),
			tr("Use the diff actions to stage or unstage the selected lines."))
		return
	}
	if a.professionalPendingIndependent() && a.professionalPendingContains(file.Path) {
		if err := a.professionalPendingTogglePath(file, false); err != nil {
			a.notify("warning", tr("Cannot change pending selection"), err.Error())
		}
		return
	}
	if file.HasMergeConflicts || file.JJConflict || file.Resolved {
		a.notify("", tr("Resolve this conflict first"),
			tr("Use the conflict actions to choose a side or mark it resolved."))
		return
	}
	if a.professionalPendingIndependent() {
		if file.Staged && file.Unstaged {
			a.askConfirm(confirmRequest{
				title:        "Partly staged file",
				message:      file.Path,
				detail:       tr("This file has staged and unstaged changes. Independent pending commits whole files, so use Git index mode for this file or stage/unstage selected lines in the diff."),
				confirmLabel: "Use Git index mode",
				run:          a.professionalPendingEnterIndexMode,
			})
			return
		}
		if err := a.professionalPendingTogglePath(file, true); err != nil {
			a.notify("warning", tr("Cannot change pending selection"), err.Error())
		}
		return
	}
	stage := !change.staged
	if file.Staged && file.Unstaged {
		detail := tr("This file has both staged and unstaged changes. Continuing will stage the remaining unstaged changes as well, so the whole file becomes staged.")
		if !stage {
			detail = tr("This file has both staged and unstaged changes. Continuing will unstage the staged part and keep all changes in the working tree.")
		}
		a.confirmAttention(tr("Change a partly staged file"), file.Path, detail, func() {
			a.beginStageFile(change.file, stage)
		})
		return
	}
	a.beginStageFile(change.file, stage)
}
