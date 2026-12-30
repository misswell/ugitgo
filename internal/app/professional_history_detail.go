package app

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// historyShortHash is the eight-character hash UGit shows in the History
// detail header. Short fixture hashes are kept whole rather than padded.
func historyShortHash(commit repository.Commit) string {
	if len(commit.Hash) >= 8 {
		return commit.Hash[:8]
	}
	if len(commit.ShortHash) >= 8 {
		return commit.ShortHash[:8]
	}
	if commit.ShortHash != "" {
		return commit.ShortHash
	}
	return commit.Hash
}

// historyPaneDetailViewState binds History's own detail state to the shared
// file column. Its file finder lives in historyFilter and its file click
// opens the left-hand preview instead of showing an inline diff on the right.
func (a *app) historyPaneDetailViewState() commitDetailViewState {
	state := a.historyCommitDetailViewState()
	state.filesTitle = "Commit files"
	state.fileSearchOpen = &a.historyFilter.fileSearchOpen
	state.fileSearchQuery = &a.historyFilter.fileSearchQuery
	state.fileSearchFocus = &a.historyFilter.fileSearchFocus
	state.openFile = a.openHistoryFilePreview
	return state
}

func (a *app) historyCommitDetailPane(options *professionalHistoryDetailOptions) {
	state := a.historyPaneDetailViewState()
	state.fileNote = options.fileNote
	state.historyLineCounts = &options.showLineCounts
	ui.Watch(uiRevision().Get, func(_, _ int) {
		if commit, ok := a.selectedVisibleCommit(); ok {
			options.updateBranches(commit)
			options.update(commit, state)
			if a.requestHistoryDetailReads(commit, state, options.fileType) {
				redraw()
			}
		} else {
			options.branches.clear()
		}
	})
	ui.DynamicOn(live(func() string {
		if commit, ok := a.selectedVisibleCommit(); ok {
			return commit.Hash
		}
		return ""
	}), func(hash string) {
		commit, ok := ui.Untrack(func() commitChoice {
			commit, ok := a.selectedVisibleCommit()
			return commitChoice{commit, ok}
		}).split()
		if !ok || hash == "" {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(tr("Select a commit")).Style(s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		a.historyCommitDetailBody(commit, state, options)
	})
}

func (a *app) requestHistoryDetailReads(commit repository.Commit, state commitDetailViewState, fileType string) bool {
	before := commitDetailReadState(state)
	beforeRows := slices.Clone(*state.fileRows)
	a.requestHistoryCommitMessage(commit)
	if !state.otherRepository {
		a.requestCommitSignature(commit)
	}
	if !commit.IsInternalRecoveryMetadata() {
		state.requestDetails(commit)
		// Diff options invalidate the patch without changing the preview key.
		// The finder may have selected a different row in the meantime.
		preview := a.historyFilter.filePreview
		if preview.open && !preview.snapshot && preview.commit.Hash == commit.Hash && a.commitDiffHash == "" {
			state.requestDiff(commit, preview.file)
		}
		if files := *state.files; files != nil && *state.filesHash == commit.Hash {
			*state.fileRows = a.syncProfessionalHistoryFileRows(state, files, fileType)
			normalizeFileTreeRow(*state.fileRows, state.selectedFileRow, state.selectedFile)
			if at := *state.selectedFile; !preview.open &&
				at >= 0 && at < len(files) &&
				!*state.filesLoading && *state.filesError == "" {
				state.requestDiff(commit, files[at])
			}
		}
	}
	return before != commitDetailReadState(state) || !slices.Equal(beforeRows, *state.fileRows)
}

func (a *app) historyCommitDetailBody(commit repository.Commit, state commitDetailViewState, options *professionalHistoryDetailOptions) {
	body := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Gap(10), s.Background(s.Palette.Background))
	services := currentServices()
	paneSize := body.Size()
	short := func() bool { return paneSize.Get().Height < 410 }
	body.Children(func() {
		ui.ScrollView().Label(tr("Commit details")).Style(s.Width(s.Fill), s.MinHeight(0), s.Shrink(1),
			restyled(func(*ui.Theme) s.Attr {
				if a.commitFilesCollapsed {
					return s.Attr{}
				}
				return s.MaxHeight(s.Percent(70))
			})).Children(func() {
			ui.Column().Label(tr("Commit header")).Style(s.Width(s.Fill), s.Height(44), s.NoShrink(true)).Children(func() {
				a.keyboardBar("history-actions", ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Padding(0, 10), s.Align(s.Center), s.Gap(4)), func() {
					copyHash := tabIconButton("Copy commit hash", "Copy the full commit hash", copyIcon, 13,
						func() bool { return a.actionBusy }, func() { a.notifyCopied(services, "commit hash", commit.Hash) })
					barMember(copyHash)
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Justify(s.Center)).Children(func() {
						ui.Text("commit: "+historyShortHash(commit)).Style(smallText(1), s.LineHeight(1.5), s.SingleLine(true),
							s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Ellipsis("…")).Tooltip(commit.Hash).Selectable()
					})
					button := historyMoreButton("More commit actions")
					button.PopoverMenuButton(safeEvent(func(m *ui.Menu) { a.historyCompactActionsMenu(m, commit) }))
					keepStopArrows(button)
				})
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.NoShrink(true), s.Background(s.Palette.Border))
			})
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(10, 10, 0, 10), s.Gap(5), s.When(short, s.Gap(2))).Children(func() {
				ui.Column().Label(tr("Commit message")).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(40),
					s.Padding(10), s.Gap(5), s.Background(s.Palette.Background), s.BorderWidth(1),
					s.BorderColor(s.Palette.Border), cornerRadius(0)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(4)).Children(func() {
						type titleState struct {
							subject, raw string
							plain        bool
						}
						ui.DynamicOn(live(func() titleState {
							current := commit
							if selected, ok := a.selectedVisibleCommit(); ok && selected.Hash == commit.Hash {
								current = selected
							}
							return titleState{commitSubject(current), current.Subject, a.settings.HideCommitTypeTags}
						}), func(shown titleState) {
							title := a.taggedSubject(shown.subject, nil, smallText(0), []s.Attr{
								smallText(1), s.LineHeight(1.5), s.SingleLine(false),
							}).Style(s.MinWidth(0), s.Grow(1))
							title.OnPointer(safeEvent(func(event ui.PointerEvent) {
								if event.Kind == ui.PointerPress && event.Button == 0 && event.Clicks == 2 {
									a.notifyCopied(services, "title", shown.raw)
									redraw()
								}
							}))
						})
						if a.canMutateGitWorkspace() && a.commitHistoryEditable(commit) && !a.jjMode() {
							bareIconButton("Edit commit message", "Edit this commit message", editIcon, func() { a.openCommitRewordForm(commit) }).Disabled(liveBool(func() bool {
								return a.session == nil || a.actionBusy || a.snapshot.Operation != "" || a.snapshot.Branch == "" || !a.commitHistoryEditable(commit)
							})).Style(s.Padding(2))
						}
					})
					ui.Show(liveBool(func() bool { return !a.settings.CommitInfoCollapsed }), func() {
						ui.DynamicOn(live(func() string {
							if state.message.hash != commit.Hash {
								return ""
							}
							if strings.TrimSpace(state.message.message.Description) != "" {
								return state.message.message.Description
							}
							return state.message.error
						}), func(description string) {
							if strings.TrimSpace(description) != "" {
								ui.Text(description).Selectable().Style(s.Width(s.Fill), smallText(2), s.LineHeight(1.5), s.TextColor(s.Palette.TextMuted))
							}
						})
					})
				})
				ui.Show(liveBool(func() bool { return !a.settings.CommitInfoCollapsed }), func() {
					a.historyCommitMetadata(commit, state, options)
				}, a.commitInfoToggle)
				a.customPatchBar()
			})
		})
		// Keep the mode switch, search and at least one file outside the metadata scroll view.
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(40), s.Padding(0, 10, 8, 10),
			s.When(liveBool(func() bool { return a.commitFilesCollapsed }), s.NoShrink(true)),
			s.When(liveBool(func() bool { return !a.commitFilesCollapsed }), s.MinHeight(iconButtonHeight+2+27+32+8))).Children(func() {
			ui.DynamicOn(live(func() bool { return a.commitFilesCollapsed }), func(collapsed bool) {
				if collapsed {
					ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Gap(4)).Children(func() {
						ui.Text(tr("Commit files")).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0), s.Grow(1), s.Shrink(1), s.Ellipsis("…"))
						navButton(tr("Expand changed files")).Style(s.MaxWidth(s.Percent(92)), s.MinWidth(0)).OnClick(handler(func() { a.commitFilesCollapsed = false; redraw() }))
					})
					return
				}
				options.fileColumn(commit, state)
			})
		})
	})
}

func historyMoreButton(label string) ui.Element {
	button := navButtonBase().Label(tr(label)).Tooltip(tr(label)).Style(iconButtonSize(), s.Hover(s.Background(s.Palette.SurfaceHover)))
	button.Children(func() { ui.Icon(moreIcon).Style(s.FontSize(14)) })
	barMember(button)
	return button
}

// Keep commit and diff commands in the same place at every split width.
func (a *app) historyCompactActionsMenu(m *ui.Menu, commit repository.Commit) {
	if a.canMutateGitWorkspace() {
		m.Item(tr("Cherry-pick this commit")).Disabled(a.session == nil || a.actionBusy).
			OnClick(handler(func() { a.confirmCommitActionFor(commit, false) }))
		m.Item(tr("Create a branch here")).Disabled(a.session == nil || a.actionBusy).
			OnClick(handler(func() { a.openCommitBranchForm(commit) }))
	}
	m.Item(tr("Compare commit with HEAD")).Disabled(a.session == nil || a.actionBusy).
		OnClick(handler(func() { a.compareCommit(commit, false) }))
	if a.session != nil && !a.actionBusy {
		m.Separator()
		a.commitMoreMenu(m, commit, a.commitHistoryEditable(commit))
	}
	m.Separator()
	info := "Hide commit information"
	if a.settings.CommitInfoCollapsed {
		info = "Show commit information"
	}
	m.Item(tr(info)).OnClick(handler(func() {
		a.settings.CommitInfoCollapsed = !a.settings.CommitInfoCollapsed
		a.applySettingsChange()
	}))
	if msg := &a.commitDetailMessage; msg.hash == commit.Hash && strings.TrimSpace(msg.message.Description) != "" {
		m.Item(tr("Expand description")).OnClick(handler(func() { a.openCommitDescription(commit, msg.message.Description, msg.raw) }))
	}
	m.Submenu(tr("Commit details layout"), func(sub *ui.Menu) {
		for i, label := range []string{"Switch layout (Left/Right)", "Switch layout (Top/Bottom)"} {
			sub.Item(tr(label)).Radio(a.commitDetailsLayout == i).OnClick(handler(func() {
				if a.commitDetailsLayout == i {
					return
				}
				a.commitDetailsLayout = i
				if a.workbench == nil {
					a.settings.CommitDetailsLayout = i
					a.saveSettings()
				}
			}))
		}
	})
	m.Submenu(tr("Diff view"), func(sub *ui.Menu) {
		sub.Item(tr("Toggle whitespace-only diff changes")).Checked(a.shownDiffOptions().IgnoreWhitespace).OnClick(handler(a.toggleDiffWhitespace))
		if a.wholeFileAvailable() {
			sub.Item(tr("Show whole file")).Checked(a.diffWholeFile).OnClick(handler(a.toggleWholeFile))
		}
		sub.Item(tr("Toggle diff layout")).Checked(a.diffSplit).OnClick(handler(a.toggleDiffLayout))
		if a.diffSplit {
			sub.Item(tr("Toggle diff connectors")).Checked(diffConnectors.Load()).OnClick(handler(a.toggleDiffConnectors))
		}
		sub.Item(tr("Toggle diff line wrapping")).Checked(a.diffWrap).OnClick(handler(a.toggleDiffWrap))
		sub.Item(tr("Toggle moved-line notes")).Checked(diffMovedLines.Load()).OnClick(handler(a.toggleDiffMovedLines))
		shown, ok := a.activeDiff()
		sub.Item(tr("Save diff")).Disabled(!ok || shown.patch == "").OnClick(handler(a.exportDiff))
		label := "Maximize panel"
		if a.paneMax.on || a.sidePanesShut() {
			label = "Restore panel"
		}
		sub.Item(tr(label)).OnClick(handler(a.toggleMaximizePane))
	})
}

func (a *app) historyCommitMetadata(commit repository.Commit, state commitDetailViewState, options *professionalHistoryDetailOptions) {
	if commit.AuthorName != "" || commit.AuthorEmail != "" {
		ui.Text(tr("Author")).Style(smallText(1), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.5))
	}
	ui.Row().Style(s.Width(s.Fill), s.GapX(8), s.GapY(4), s.Align(s.Center), s.Wrap(true)).Children(func() {
		hasAuthor := commit.AuthorName != "" || commit.AuthorEmail != ""
		if hasAuthor || commit.UnixTimestamp != 0 {
			ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Align(s.Center), s.Gap(8)).Children(func() {
				if hasAuthor {
					ui.Box().Style(s.NoShrink(true)).Children(func() {
						a.authorAvatarSized(commit, func() float32 { return 36 })
					})
				}
				// Stack the date under the author. Only the name opens the card.
				ui.Column().Style(s.MinWidth(0), s.Shrink(1), s.Align(s.Start)).Children(func() {
					if hasAuthor {
						who := authorIdentity(commit)
						a.authorCardTrigger(commit, false).Role(ui.RoleGroup).Style(s.Padding(0)).Children(func() {
							ui.Text(authorLabel(commit.AuthorName, commit.AuthorEmail)).Style(s.FontSize(14), s.LineHeight(20.0/14),
								s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…")).Tooltip(who)
						})
					}
					if commit.UnixTimestamp != 0 {
						ui.Text(time.Unix(commit.UnixTimestamp, 0).Format("2006-01-02 15:04:05")).
							Style(smallText(2), s.LineHeight(1.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					}
				})
			})
		}
		if !state.otherRepository {
			ui.DynamicOn(live(func() repository.CommitSignature {
				return a.commitSignatures.known[commit.Hash]
			}), func(signature repository.CommitSignature) {
				commitSignaturePill(signature)
			})
		}
	})
	if len(commit.Parents) > 0 {
		parents := make([]string, 0, len(commit.Parents))
		for _, parent := range commit.Parents {
			parents = append(parents, shortParentHash(parent))
		}
		ui.Text(tr("Parent")+": "+strings.Join(parents, ", ")).
			Style(smallText(2), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.MinWidth(0),
				s.MaxWidth(s.Percent(100)), s.Shrink(1), s.Ellipsis("…")).
			Tooltip(strings.Join(commit.Parents, ", ")).Selectable()
	}
	options.historySummary(commit, state)
}

func (a *app) historyFilePreviewPane() {
	preview := a.historyFilter.filePreview
	commit, file := preview.commit, preview.file
	state := a.historyCommitDetailViewState()
	services := currentServices()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Gap(8), s.Padding(4, 0, 0, 0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinHeight(30), s.NoShrink(true), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(fileCodeIcon).Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
			ui.Text(file.Path).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…")).Tooltip(file.Path)
			navButton(tr("Close")).Style(s.NoShrink(true)).Label(tr("Close file preview")).Tooltip(tr("Close the file diff and return to the commit list")).
				OnClick(handler(a.closeHistoryFilePreview))
		})
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(4), s.Padding(0, 8, 0, 0)).Children(func() {
			ui.Text(commit.Hash).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
				s.MinWidth(0), s.Shrink(1), s.Ellipsis("…")).Selectable().Tooltip(commit.Hash)
			flatIconButton("Copy preview commit hash", "Copy the full commit hash", copyIcon, 13, 3, nil, func() {
				a.notifyCopied(services, "commit hash", commit.Hash)
			})
		})
		if preview.snapshot {
			a.historySnapshotPreview(commit, file.Path)
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			a.keyboardBar("file-preview-actions", ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Align(s.Center),
				s.Gap(4), s.Wrap(true)), func() {
				disabled := liveBool(func() bool { return a.actionBusy || a.commitDiffState == nil || len(a.commitDiffState.Hunks()) == 0 })
				flatIconButton("Previous diff hunk", "Go to the previous diff hunk ([)", chevronUpIcon, 14, 4, disabled,
					func() { navigateDiffHunk(a.commitDiffState, -1) })
				flatIconButton("Next diff hunk", "Go to the next diff hunk (])", chevronDownIcon, 14, 4, disabled,
					func() { navigateDiffHunk(a.commitDiffState, 1) })
				a.toolbarActionButton("Blame in a tab", "Blame", "Blame in a tab", nil,
					func() { a.beginCommitBlame(commit, file.Path) })
				a.toolbarActionButton("Find file histories", "History", "Find file histories", nil,
					func() { a.openFileHistoryFrom(file.Path, commit) })
				a.toolbarActionButton("Compare commit with HEAD", "Compare", "Compare this commit with HEAD",
					compareIcon, func() { a.compareCommit(commit, false) })
				toolbarTextButton("Compare first parent with commit", "Parent",
					"Compare this commit's first parent with the commit", compareParentIcon, nil).
					Disabled(liveBool(func() bool {
						return a.session == nil || a.actionBusy || len(commit.Parents) == 0
					})).OnClick(handler(func() { a.compareCommit(commit, true) }))
			})
			a.diffViewOptionsWith(nil, false)
		})
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			a.commitDiffColumn(func() repository.Commit { return commit }, state)
		})
	})
}

func (a *app) openHistoryFilePreview(commit repository.Commit, file repository.CommitFile) {
	a.showHistoryFile(commit, file, false)
}

func (a *app) showHistoryFile(commit repository.Commit, file repository.CommitFile, snapshot bool) {
	preview := &a.historyFilter.filePreview
	if preview.open && preview.commit.Hash == commit.Hash && preview.file.Path == file.Path {
		return
	}
	if !preview.open {
		first, _ := a.commitList.Visible()
		preview.savedCommit = a.selectedCommit
		preview.savedFirst = first
		a.commitList.keepPlace()
	}
	preview.open = true
	preview.snapshot = snapshot
	preview.commit = commit
	preview.file = file
	if a.commitFilesHash == commit.Hash {
		for index, candidate := range a.commitFiles {
			if candidate.Path == file.Path {
				a.selectedCommitFile = index
				break
			}
		}
	}
	// Drop the previous diff before reading the new file. This prevents a
	// fast second click from showing the first file's diff under the new
	// title while the replacement read is in flight.
	a.clearCommitDiff()
	if !snapshot {
		a.requestCommitFileDiff(commit, file)
	}
	redraw()
}

func (a *app) closeHistoryFilePreview() {
	preview := &a.historyFilter.filePreview
	if !preview.open {
		return
	}
	savedCommit, savedFirst := preview.savedCommit, preview.savedFirst
	// A refresh can prepend commits while the list is unmounted. Keep the
	// same SHA at the same offset, or leave the new selection alone if gone.
	commits, hash := a.visibleCommits(), preview.commit.Hash
	*preview = historyFilePreview{}
	if commitHashAt(commits, savedCommit) != hash {
		index := selectedCommitIndex(commits, hash)
		if commitHashAt(commits, index) != hash {
			redraw()
			return
		}
		savedFirst += index - savedCommit
		savedCommit = index
	}
	a.selectedCommit = savedCommit
	a.commitList.Choose(savedCommit)
	a.commitList.ScrollTo(max(savedFirst, 0), s.Start)
	redraw()
}

func (a *app) resetHistoryFilePreview() {
	if a.historyFilter.filePreview.open {
		a.historyFilter.filePreview = historyFilePreview{}
		a.clearCommitDiff()
	}
	a.historyFilter.fileSearchOpen = false
	a.historyFilter.fileSearchQuery = ""
}

// commitFileQueryForState returns the finder query for a commit-file column.
// Shared pages use the shared finder; History uses its own source-owned
// finder so changing one page never clears another page's search.
func (a *app) commitFileQueryForState(state commitDetailViewState) string {
	if state.fileSearchOpen != nil && state.fileSearchQuery != nil {
		if !*state.fileSearchOpen {
			return ""
		}
		return strings.TrimSpace(*state.fileSearchQuery)
	}
	return a.commitFileFinderQuery()
}

func (a *app) historyFileFinderButton(state commitDetailViewState) {
	finderButton(state.fileSearchOpen, state.fileSearchQuery, state.fileSearchFocus,
		"Find a file", "Search changed files by path or wildcard",
		"Close file finder", "Close the file search and show every file")
}

func (a *app) professionalHistoryFileFinderButton(state commitDetailViewState) {
	on := liveBool(func() bool { return *state.fileSearchOpen })
	button := navButtonBase().Style(iconButtonSize(), s.Hover(s.Background(s.Palette.SurfaceHover))).Checked(on).
		Label(func() string {
			if on() {
				return tr("Close file finder")
			}
			return tr("Find a file")
		}).Tooltip(tr("Search changed files by path or wildcard"))
	button.Style(selectedButtonLook(on))
	button.Children(func() { ui.Icon(searchIcon).Style(s.FontSize(14)) })
	button.OnClick(handler(func() {
		*state.fileSearchOpen = !*state.fileSearchOpen
		if *state.fileSearchOpen {
			state.fileSearchFocus.Focus()
		} else {
			*state.fileSearchQuery = ""
		}
	}))
}

func (a *app) historyFileFinderRow(state commitDetailViewState, files func() []repository.CommitFile) {
	finderRow(state.fileSearchOpen, state.fileSearchQuery, state.fileSearchFocus,
		"Find a file", "Clear file search", "Show every file", func() (int, int) {
			all := files()
			return a.historyFileMatchCount(state, all), len(all)
		})
}

func (a *app) historyFileMatchCount(state commitDetailViewState, files []repository.CommitFile) int {
	return historyMatchingFileCount(files, strings.ToLower(a.commitFileQueryForState(state)), "")
}

func (a *app) syncHistoryCommitFileRows(state commitDetailViewState, files []repository.CommitFile) []fileTreeRow {
	return a.syncProfessionalHistoryFileRows(state, files, "")
}

// historyWildcardMatch matches a case-insensitive substring when no wildcard
// is present, or a glob with "*" and "?" when one is. It is used by the
// History file finder so typing "*.go" finds nested Go files without a
// separate repository read.
func historyWildcardMatch(pattern, value string) bool {
	if pattern == "" {
		return true
	}
	if !strings.ContainsAny(pattern, "*?") {
		return strings.Contains(value, pattern)
	}
	patternRunes, valueRunes := []rune(pattern), []rune(value)
	previous := make([]bool, len(valueRunes)+1)
	previous[0] = true
	for _, token := range patternRunes {
		current := make([]bool, len(valueRunes)+1)
		if token == '*' {
			current[0] = previous[0]
			for index := 1; index <= len(valueRunes); index++ {
				current[index] = previous[index] || current[index-1]
			}
		} else {
			for index := 1; index <= len(valueRunes); index++ {
				current[index] = previous[index-1] && (token == '?' || token == valueRunes[index-1])
			}
		}
		previous = current
	}
	return previous[len(valueRunes)]
}
