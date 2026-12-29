package app

import (
	"context"
	"errors"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type branchSwitchSession interface {
	TrySwitchBranch(context.Context, string) error
	ResolveBranchSwitch(context.Context, repository.BranchSwitchBlock, repository.BranchSwitchChoice) error
}

// Stash conflicts have no MERGE_HEAD. Identify both sides while the same
// checkout is still resolving the same set of files.
type checkoutConflict struct {
	generation   uint64
	head, branch string
	files        map[string]bool
}

func (a *app) checkoutConflictMessage(file repository.File) string {
	c := a.checkoutConflict
	if c != nil && c.generation == a.generation && c.head == a.snapshot.HeadHash && c.branch == a.snapshot.Branch &&
		c.files[file.Path] && a.snapshot.OperationState == nil && !a.settings.ClassicLayout {
		return trf("Current is %s. Incoming is your local version from before the switch. A backup is in Stashed Changes.", c.branch)
	}
	return tr(conflictExplanation(file))
}

func (a *app) tryProfessionalBranchSwitch(name string) {
	if a.actionBusy || a.confirm != nil || name == "" || name == a.snapshot.Branch ||
		!a.canMutateGitWorkspace() || a.checkoutBlocked(name) {
		return
	}
	if hasConflictedFiles(a.snapshot.Files) {
		a.professionalViewConflicts()
		return
	}
	a.beginRepositoryActionMessage(trf("Checked out %s", name), "",
		func(ctx context.Context, session repository.Session) error {
			return session.(branchSwitchSession).TrySwitchBranch(ctx, name)
		}, nil)
}

// Called after the action has re-read the working tree. Only the typed
// checkout refusal can offer a destructive choice. Other Git errors keep
// their own recovery actions and command-log range.
func (a *app) handleBranchSwitchResult(err error) bool {
	if errors.Is(err, repository.ErrBranchSwitchConflicts) && hasConflictedFiles(a.snapshot.Files) {
		c := &checkoutConflict{generation: a.generation, head: a.snapshot.HeadHash, branch: a.snapshot.Branch, files: map[string]bool{}}
		for _, file := range a.snapshot.Files {
			if file.HasMergeConflicts {
				c.files[file.Path] = true
			}
		}
		a.checkoutConflict = c
		a.notify("warning", tr("Resolve conflicts first"), tr("A backup is available in Stashed Changes."))
		return true
	}
	var recovery *repository.BranchSwitchRecovery
	if errors.As(err, &recovery) && recovery.Backup != "" && a.confirm == nil && !a.settings.ClassicLayout {
		// A colliding untracked file, for example, never gets stages 2/3.
		// Offer the actual backup from this switch, never the newest stash.
		detail, _, _ := strings.Cut(safeError(recovery.Cause), "\n")
		if recovery.Untracked {
			detail = tr("Git could not restore all untracked files. Review the originals in the backup before applying them individually.")
		}
		a.askConfirm(confirmRequest{
			title: "Branch switch needs attention", message: "A backup is available in Stashed Changes.",
			detail: detail, confirmLabel: "Review backup", checkingLabel: tr("Loading…"),
			waiting: func() bool { return a.repositoryDetailsLoading },
			run: func() {
				index := selectedStashIndex(a.snapshot.Stashes, recovery.Backup)
				if index < 0 || a.snapshot.Stashes[index].Hash != recovery.Backup {
					a.notify("warning", tr("Refresh stashes"), tr("The branch switch backup is no longer listed."))
					return
				}
				a.workspaceTab = sectionChanges
				a.filePaneCollapsed = false
				if a.professionalStashDrawer() {
					a.stashFilter = ""
					a.selectedStashRow = index
				}
				a.professionalChangesStashOpen = true
				a.selectedStash = index
				a.resetStashDetails()
				a.showStashRenameForm = false
				redraw()
			},
		})
		return true
	}
	var blocked *repository.BranchSwitchBlock
	if !errors.As(err, &blocked) || blocked == nil || a.confirm != nil || a.settings.ClassicLayout ||
		blocked.Source != a.snapshot.Branch || blocked.Head != a.snapshot.HeadHash || blocked.Target == "" {
		return false
	}
	if _, ok := a.session.(branchSwitchSession); !ok {
		return false
	}
	plan := *blocked
	chosen := int(repository.BranchSwitchStash)
	a.askConfirm(confirmRequest{
		branchSwitch: true, title: "Choose an option", confirmLabel: "OK", choice: &chosen,
		choices: []confirmChoice{
			{"Keep my changes in Stashed Changes", "Save changed files in Stashed Changes. Restore them from the bottom of the Changes list."},
			{trf("Bring my changes to %s", plan.Target), "Bring the files in the Changes list to the new branch."},
			{"Discard local changes", "Discard all local changes before switching branches. This cannot be undone."},
		},
		run: func() {
			if a.actionBusy || !a.canMutateGitWorkspace() || plan.Head != a.snapshot.HeadHash ||
				a.location.IsRemote() || a.jjMode() || a.checkoutBlocked(plan.Target) {
				return
			}
			if hasConflictedFiles(a.snapshot.Files) {
				a.professionalViewConflicts()
				return
			}
			if a.fileEditing || len(a.dirtyCodePaths()) != 0 {
				a.notify("warning", tr("Unsaved changes"), tr("Save your open editors before switching branches."))
				return
			}
			choice := repository.BranchSwitchChoice(chosen)
			a.beginRepositoryActionMessage(trf("Checked out %s", plan.Target), "",
				func(ctx context.Context, session repository.Session) error {
					return session.(branchSwitchSession).ResolveBranchSwitch(ctx, plan, choice)
				}, nil)
		},
	})
	return true
}

// Match the branch chooser's 500-point dialog with one continuous list.
// Focus alone (including tabbing to Discard) never changes the selection.
func (a *app) branchSwitchPrompt(back ui.Element, request *confirmRequest) {
	selected := request.choice
	rows := make([]ui.Element, len(request.choices))
	choose := func(index int) {
		*selected = index
		rows[index].Focus()
	}
	back.OnShortcut(0, ui.KeyUp, handler(func() { choose(max(0, *selected-1)) }))
	back.OnShortcut(0, ui.KeyDown, handler(func() { choose(min(len(rows)-1, *selected+1)) }))
	window := ui.Current()
	back.Style(s.Align(s.Start), s.Dynamic(func() s.Attr {
		// Overlays are relative to the whole window, including the tab strip.
		top := max(titleBarHeight, window.TitleBar().Get().Height) + 50
		return s.Padding(min(top, max(8, window.Size().Get().Height-330)), 0, 8)
	}), s.Background(s.RGBA(0, 0, 0, 0.6)))
	panel := ui.Column().Role(ui.RoleDialog).Label(request.title).
		Style(s.Width(500), s.MaxWidth(s.Percent(94)), s.MaxHeight(s.Percent(100)), s.MinHeight(0),
			s.Background(s.Palette.Background), s.Padding(0), s.Gap(0), s.Radius(0))
	panel.OnPressOutside(handler(a.cancelConfirm))
	panel.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(39), s.NoShrink(true), s.Align(s.Center), s.Padding(0, 20),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Text(request.title).Style(s.FontSize(12), s.FontWeight(s.Bold))
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0), s.Shrink(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(0), s.Padding(20)).Children(func() {
				for i, option := range request.choices {
					on := live(func() bool { return *selected == i })
					top := float32(0)
					if i == 0 {
						top = 1
					}
					row := navButtonBase().Label(option.label).Role(ui.RoleRadio).Checked(on)
					rows[i] = row
					row.Style(s.Direction(s.Vertical), s.Width(s.Fill), s.Align(s.Start), s.Justify(s.Center),
						s.MinHeight(57), s.NoShrink(true), s.Padding(10), s.Gap(0), s.Radius(0),
						s.BorderWidth(top, 1, 1, 1), s.BorderColor(s.Palette.Border),
						restyled(func(t *ui.Theme) s.Attr {
							if on() {
								bg := t.Accent.Alpha(0.17)
								if t.Dark {
									bg = t.Text.Alpha(0.13)
								}
								return s.Of(s.Background(bg), s.Hover(s.Background(bg)))
							}
							return s.Of(s.Background(s.Transparent), s.Hover(s.Background(t.SurfaceHover)))
						})).OnClick(handler(func() { choose(i) }))
					row.Children(func() {
						ui.Text(option.label).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
							s.FontSize(12), s.FontWeight(s.Bold), s.LineHeight(1.5)).TooltipTruncated()
						style := s.Of(s.Width(s.Fill), s.FontSize(12), s.LineHeight(1.5))
						if i != int(repository.BranchSwitchDiscard) {
							ui.Text(option.detail).Style(style)
							return
						}
						warn := tr("Discard all local changes")
						start, end, found := strings.Cut(option.detail, warn)
						if !found {
							ui.Text(option.detail).Style(style, s.TextColor(s.Palette.Danger))
							return
						}
						ui.RichText(func() {
							ui.Spans([]ui.Span{{Text: start}, {Text: warn, Style: s.TextColor(s.Palette.Danger)}, {Text: end}})
						}).Style(style)
					})
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(46), s.NoShrink(true), s.Gap(5), s.Align(s.Center),
			s.Justify(s.End), s.Padding(0, 20), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			button := s.Of(s.Width(120), s.Height(25), s.MinWidth(0), s.Padding(0, 8), s.Radius(0), s.FontSize(12))
			dialogSecondaryButton(tr("Close")).Style(button).OnClick(handler(a.cancelConfirm))
			navPrimaryButton(request.confirmLabel).Style(button).OnClick(handler(a.acceptConfirm))
		})
	})
}
