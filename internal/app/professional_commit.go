package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

const (
	professionalCommitBoxMaxHeight  float32 = 224
	professionalCommitShortHeight   float32 = 134
	professionalCommitShortAction   float32 = 32
	professionalCommitShortLast     float32 = 28
	professionalCommitOptionsHeight float32 = 34
	professionalCommitMessageHeight float32 = 100
	professionalCommitActionHeight  float32 = 25
	professionalCommitActionGap     float32 = 10
	professionalCommitLastGap       float32 = 11
	professionalCommitShortGap      float32 = 4
	professionalCommitLastHeight    float32 = 44
)

type professionalCommitAuthor struct {
	name, email string
}

func professionalCommitDraftText(summary, body string) string {
	if body == "" {
		return summary
	}
	return summary + "\n" + body
}

func professionalCommitDraftFields(text string) (summary, body string) {
	if index := strings.IndexByte(text, '\n'); index >= 0 {
		return text[:index], text[index+1:]
	}
	return text, ""
}

// professionalCommitBox is the Changes section's compact Git commit area: the
// explicit opt-in push and amend choices above one multiline message, the
// commit button with its author avatar, and the last commit with its
// conditional undo entry. It shares the existing commit checks, hooks, risk
// scan and amend confirmation, and only its own submit may hand a successful
// commit to the existing safe push flow.
func (a *app) professionalCommitBox() {
	a.professionalCommitBoxLayout(func() bool { return false })
}

func (a *app) professionalCommitBoxLayout(compact func() bool) {
	a.syncCommitTemplateDraft()
	ui.Watch(uiRevision().Get, func(_, _ int) {
		if a.syncCommitTemplateDraft() {
			a.changed()
		}
	})
	ui.OnCleanup(func() {
		if a.discardUntouchedCommitTemplate() {
			a.templateDraft.initialized = false
		}
	})
	busy := liveBool(a.professionalCommitLocked)
	lastSummary, lastBody := a.commitSummary, a.commitBody
	draft := professionalCommitDraftText(lastSummary, lastBody)
	message := bindFunc(
		func() string {
			if a.commitSummary != lastSummary || a.commitBody != lastBody {
				lastSummary, lastBody = a.commitSummary, a.commitBody
				draft = professionalCommitDraftText(lastSummary, lastBody)
			}
			return draft
		},
		func(text string) {
			if text != draft {
				a.templateDraft.pristine = false
			}
			draft = text
			lastSummary, lastBody = professionalCommitDraftFields(text)
			a.commitSummary, a.commitBody = lastSummary, lastBody
		},
	)
	// Reserve a full text line and the expand button even when the
	// translated options wrap. With ordinary fonts the short box is 134 DIP.
	optionsHeight := ui.NewSignal(float32(0))
	boxHeight := func() float32 {
		if compact() {
			return max(professionalCommitShortHeight, optionsHeight.Get()+32+professionalCommitShortGap+professionalCommitShortAction+professionalCommitShortLast)
		}
		return professionalCommitBoxMaxHeight
	}
	actionHeight := func() float32 {
		if compact() {
			return professionalCommitShortAction
		}
		return professionalCommitActionHeight
	}
	lastHeight := func() float32 {
		if compact() {
			return professionalCommitShortLast
		}
		return professionalCommitLastHeight
	}
	avatarSize := func() float32 {
		if compact() {
			return 28
		}
		return 25
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(boxHeight), s.MinWidth(0), s.NoShrink(true),
		s.Background(s.Palette.Background)).Children(func() {
		// Keep each checkbox with its label. When the pane is too narrow
		// for both, take the extra line from the editor, not the file list.
		options := ui.Row().Style(s.Width(s.Fill), s.MinHeight(professionalCommitOptionsHeight),
			s.NoShrink(true), s.MinWidth(0), s.Align(s.Center), s.Wrap(true), s.GapX(12), s.GapY(5), s.Padding(5, 10))
		optionsSize := options.Size()
		ui.Watch(func() float32 { return optionsSize.Get().Height }, func(height, _ float32) { optionsHeight.Set(height) })
		options.Style(s.AlignContent(s.Center), s.When(func() bool { return optionsSize.Get().Width < 180 }, s.Padding(5, 6)),
			s.When(compact, s.MinHeight(28), s.GapX(8), s.GapY(2), s.Padding(2, 6)))
		options.Children(func() {
			push := ui.Checkbox(bindFunc(
				func() bool { return a.professionalPush && a.professionalPushAvailable() },
				func(on bool) { a.professionalPush = on && a.professionalPushAvailable() },
			), tr("Push to the remote"))
			recordedInput(push).Style(s.MaxWidth(s.Percent(100))).Disabled(liveBool(func() bool {
				return !a.professionalPushAvailable() || a.professionalCommitLocked() || a.commitBlockedByOperation()
			})).Tooltip(live(func() string { return a.professionalPushTooltip() }))

			amend := ui.Checkbox(bindFunc(
				func() bool { return a.professionalAmend && a.professionalAmendAvailable() },
				func(on bool) {
					if on && a.professionalAmendAvailable() && a.discardUntouchedCommitTemplate() {
						a.templateDraft.initialized = false
					}
					a.professionalAmend = on && a.professionalAmendAvailable()
					if !a.professionalAmend {
						a.syncCommitTemplateDraft()
					}
				},
			), tr("Amend commit"))
			recordedInput(amend).Style(s.MaxWidth(s.Percent(100))).Disabled(liveBool(func() bool {
				return !a.professionalAmendAvailable() || a.professionalCommitLocked() || a.commitBlockedByOperation()
			})).Tooltip(tr("Amend the latest commit"))
		})
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MaxHeight(professionalCommitMessageHeight),
			s.MinHeight(0), s.MinWidth(0), s.Padding(0, 10), s.When(compact, s.Padding(0, 8))).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
				field := textArea(message)
				fieldSize := field.Element.Size()
				field.Placeholder(func() string {
					if fieldSize.Get().Width < 170 {
						return tr("Commit")
					}
					return tr("Commit message")
				})
				field.Disabled(busy)
				recordedField(field.Element).Label(tr("Commit message")).Tooltip(live(func() string {
					return trf("Commits on '%s'", a.professionalBranchLabel())
				})).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Padding(6, 36, 6, 10), s.When(compact, s.Padding(4, 32, 4, 8)))
				expand := flatIconButton("Write a longer commit message", "Open the commit form with a description", expandIcon, 14, 4,
					a.professionalCommitLocked, a.openProfessionalCommitForm)
				expand.Style(s.Position(s.Absolute), s.Top(6), s.Right(6), s.Width(26), s.Height(26), s.When(compact, s.Top(3), s.Right(3)),
					s.Align(s.Center), s.Justify(s.Center))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(actionHeight), s.Margin(professionalCommitActionGap, 0, 0, 0), s.When(compact, s.Margin(professionalCommitShortGap, 0, 0, 0)),
			s.NoShrink(true), s.MinWidth(0), s.Align(s.Center), s.Gap(5), s.Padding(0, 10), s.When(compact, s.Padding(0, 8), s.Gap(4))).Children(func() {
			ui.Box().Style(s.Width(avatarSize), s.Height(avatarSize), s.NoShrink(true)).Children(func() {
				ui.DynamicOn(live(func() professionalCommitAuthor {
					name, email := a.professionalCommitAuthor()
					return professionalCommitAuthor{name: name, email: email}
				}), func(author professionalCommitAuthor) {
					a.authorAvatarSized(repository.Commit{AuthorName: author.name, AuthorEmail: author.email}, avatarSize)
				})
			})
			commitText := func() string {
				return trf("Commit to %s", a.professionalBranchLabel())
			}
			commit := navPrimaryButton("")
			// Label names the button for assistive technology; Button("") holds
			// no text, so the child below is what paints the visible branch label.
			window, size := ui.Current(), commit.Size()
			const horizontalPadding = 14
			commit.Label(live(commitText)).Tooltip(live(func() string {
				hint := tr("Commit the staged changes")
				if a.commitBlockedByOperation() {
					hint = trf("A %s is in progress. Use Continue above: it makes the commit for you.", a.snapshot.Operation)
				} else if a.professionalPendingIndependent() {
					hint = tr("Commit pending files only")
				}
				if width := size.Get().Width - 2*horizontalPadding; width > 0 {
					label := commitText()
					if window.ShapeText(label, s.SingleLine(true), width).Truncated {
						return label + "\n" + hint
					}
				}
				return hint
			})).Disabled(liveBool(func() bool { return !a.professionalCanCommit() })).
				OnClick(handler(a.submitProfessionalCommit))
			commit.Style(s.Grow(1), s.MinWidth(0), s.Height(actionHeight), s.MinHeight(actionHeight), s.MaxHeight(actionHeight),
				s.Padding(4, horizontalPadding), s.Align(s.Center), s.Justify(s.Center))
			commit.Children(func() {
				ui.Text(live(commitText)).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"), s.TextAlign(s.Center))
			})
		})
		ui.Row().Label(tr("Last commit")).Style(s.Width(s.Fill), s.Height(lastHeight), s.Margin(professionalCommitLastGap, 0, 0, 0),
			s.NoShrink(true), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.Padding(0, 10), s.When(compact, s.Margin(0, 0, 0, 0), s.Padding(0, 8), s.Gap(4))).Children(func() {
			ui.Row().Style(s.MinWidth(0), s.Basis(0), s.Grow(1), s.Align(s.Center), s.Gap(6),
				s.When(func() bool { return !compact() }, s.Direction(s.Vertical), s.Align(s.Start), s.Justify(s.Center), s.Gap(1))).Children(func() {
				ui.Text(live(func() string {
					commit, ok := a.professionalHeadCommit()
					if !ok {
						return ""
					}
					return relTime(commit.UnixTimestamp)
				})).Style(s.NoShrink(true), s.SingleLine(true), s.TextColor(s.Palette.TextMuted), smallText(1))
				ui.Text(live(func() string {
					commit, ok := a.professionalHeadCommit()
					if !ok {
						return tr("No commits yet")
					}
					return commit.Subject
				})).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.When(func() bool { return !compact() }, s.Width(s.Fill))).Tooltip(live(func() string {
					if commit, ok := a.professionalHeadCommit(); ok {
						return commit.Subject
					}
					return tr("No commits yet")
				}))
			})
			ui.Show(live(func() bool {
				_, ok := a.professionalUndoableCommit()
				return ok
			}), func() {
				compactTextButton(navButton(tr("Undo"))).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Danger)).
					Tooltip(tr("Undo latest commit and keep changes staged")).
					Disabled(busy).
					OnClick(handler(func() {
						if commit, ok := a.professionalUndoableCommit(); ok {
							a.confirmUndoLatestCommit(commit, repository.ResetSoft)
						}
					}))
			})
		})
	})
}

// resetProfessionalCommit clears the box's own choices and invalidates a push
// continuation belonging to the repository that was open before.
func (a *app) resetProfessionalCommit() {
	a.professionalPush = false
	a.professionalAmend = false
	a.professionalCommitSeq++
	a.professionalPendingReset()
}

// professionalCurrentBranch names the attached branch the box commits on, or
// "" when HEAD is detached or the repository is not ready.
func (a *app) professionalCurrentBranch() string {
	if a.snapshot.Branch == "" {
		return ""
	}
	for _, branch := range a.snapshot.Branches {
		if branch.Head {
			if branch.DetachedHead {
				return ""
			}
			if branch.Name != "" {
				return branch.Name
			}
			return a.snapshot.Branch
		}
	}
	if a.snapshot.HeadBranch != nil {
		if a.snapshot.HeadBranch.DetachedHead {
			return ""
		}
		if a.snapshot.HeadBranch.Name != "" {
			return a.snapshot.HeadBranch.Name
		}
	}
	if a.snapshot.Head != "" {
		return ""
	}
	return a.snapshot.Branch
}

func (a *app) professionalBranchLabel() string {
	if a.snapshot.Branch != "" {
		return a.snapshot.Branch
	}
	return "HEAD"
}

// professionalPushAvailable requires an attached branch and a remote to push
// to, so an explicit check can never turn into a push with nowhere to go.
func (a *app) professionalPushAvailable() bool {
	if a.session == nil || a.jjMode() || !a.canMutateGitWorkspace() {
		return false
	}
	return a.professionalCurrentBranch() != "" && len(a.snapshot.Remotes) > 0
}

func (a *app) professionalPushTooltip() string {
	if len(a.snapshot.Remotes) == 0 {
		return tr("This repository has no remote yet. Add one in Remotes first.")
	}
	if a.professionalCurrentBranch() == "" {
		return tr("Check out a branch to push.")
	}
	return tr("Push the commit to the remote after committing")
}

func (a *app) professionalAmendAvailable() bool {
	if a.session == nil || a.jjMode() || !a.canMutateGitWorkspace() {
		return false
	}
	return a.snapshot.HeadHash != "" && !a.snapshot.Unborn && !a.commitBlockedByOperation()
}

// professionalCommitLocked covers every in-flight or modal state that must not
// start a second commit from the box.
func (a *app) professionalCommitLocked() bool {
	return a.actionBusy || a.commitChecking || a.hooksRun.checking || a.confirm != nil ||
		a.session == nil || a.jjMode()
}

func (a *app) professionalCanCommit() bool {
	if a.professionalCommitLocked() {
		return false
	}
	if a.professionalAmend && !a.professionalAmendAvailable() {
		return false
	}
	if a.professionalPendingIndependent() {
		return a.professionalPendingCanCommit()
	}
	return a.canCommit()
}

// professionalUndoableCommit is the HEAD commit the existing safe undo flow
// accepts, if one is available. It never offers an undo during an operation or
// on a detached HEAD.
func (a *app) professionalUndoableCommit() (repository.Commit, bool) {
	if a.snapshot.HeadHash == "" || a.snapshot.Unborn || a.snapshot.Operation != "" {
		return repository.Commit{}, false
	}
	commit, ok := a.professionalHeadCommit()
	if ok && a.canUndoLatestCommit(commit) {
		return commit, true
	}
	return repository.Commit{}, false
}

func (a *app) professionalHeadCommit() (repository.Commit, bool) {
	if a.snapshot.HeadHash == "" {
		return repository.Commit{}, false
	}
	for _, commits := range [][]repository.Commit{a.snapshot.Commits, a.snapshot.Reflog} {
		for _, commit := range commits {
			if commit.Hash == a.snapshot.HeadHash {
				return commit, true
			}
		}
	}
	return repository.Commit{}, false
}

func (a *app) professionalCommitAuthor() (string, string) {
	if a.userBanner.name != "" || a.userBanner.email != "" {
		return a.userBanner.name, a.userBanner.email
	}
	if commit, ok := a.professionalHeadCommit(); ok {
		return commit.AuthorName, commit.AuthorEmail
	}
	return "", ""
}

func (a *app) openProfessionalCommitForm() {
	if a.professionalCommitLocked() {
		return
	}
	a.openCommitForm(a.professionalAmend && a.professionalAmendAvailable())
}

// professionalCommitPushAllowed binds a push continuation to the repository
// generation, branch and root the user committed on.
func (a *app) professionalCommitPushAllowed(generation uint64, branch, root string) bool {
	if generation != a.generation || a.session == nil || a.jjMode() {
		return false
	}
	if a.snapshot.Root != root || a.professionalCurrentBranch() != branch {
		return false
	}
	return a.professionalPushAvailable()
}

func (a *app) submitProfessionalCommit() {
	if !a.professionalCanCommit() {
		return
	}
	generation := a.generation
	branch := a.professionalCurrentBranch()
	root := a.snapshot.Root
	seq := a.professionalCommitSeq + 1
	a.professionalCommitSeq = seq
	amend := a.professionalAmend && a.professionalAmendAvailable()
	pushAfter := a.professionalPush && a.professionalPushAvailable()
	a.commitStagedWith(false, amend, func() {
		if seq != a.professionalCommitSeq || !pushAfter || !a.professionalCommitPushAllowed(generation, branch, root) {
			return
		}
		a.confirmPush()
	})
}
