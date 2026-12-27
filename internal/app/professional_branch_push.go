package app

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func (a *app) professionalBranchPushAvailable() bool {
	_, ok := a.session.(repository.BranchPushSession)
	return ok && a.canMutateGitWorkspace() && len(a.snapshot.Remotes) > 0
}

func (a *app) openProfessionalBranchPush(branch string) {
	if a.actionBusy || a.confirm != nil || branch == "" || !a.professionalBranchPushAvailable() {
		return
	}
	session := a.session.(repository.BranchPushSession)
	var names []string
	for _, remote := range a.snapshot.Remotes {
		if remote.Name != "" {
			names = append(names, remote.Name)
		}
	}
	if len(names) == 0 {
		return
	}
	remote := names[0]
	parent, generation := a.repositoryWork.Context(), a.generation
	var review repository.BranchPushReview
	var request *confirmRequest
	var notice confirmNotice
	var reading int
	cancel := context.CancelFunc(func() {})
	read := func() {
		cancel()
		ctx, stop := context.WithTimeout(parent, 30*time.Second)
		cancel = stop
		reading++
		token, chosen := reading, remote
		notice, request.disabled = confirmNotice{title: tr("Loading commits"), busy: true}, true
		go func() {
			defer a.recoverBackground()
			defer stop()
			found, err := session.ReviewBranchPush(ctx, branch, chosen)
			a.update(func() {
				if a.generation != generation || a.confirm != request || token != reading {
					return
				}
				if err != nil {
					notice = confirmNotice{title: safeError(err), warn: true}
					return
				}
				if found.Branch != branch || found.Remote != chosen || found.Target != branch || found.Head == "" {
					notice = confirmNotice{title: safeError(repository.ErrPushReviewStale), warn: true}
					return
				}
				review = found
				notice = professionalBranchPushNotice(found.PushReview)
				request.disabled = found.BehindTotal > 0 || !found.NewBranch && found.Total == 0
			})
		}()
	}
	a.askConfirm(confirmRequest{
		title: "Push to…", message: trf("Push %s to the same branch on the selected remote?", branch),
		confirmLabel: "Push", disabled: true, settled: true, icon: pushIcon,
		cancelCheck: func() { cancel() },
		notice:      func() confirmNotice { return notice },
		fields: func() {
			choice := bindFunc(func() string { return remote }, func(value string) {
				if value != remote && slices.Contains(names, value) && a.confirm == request {
					remote = value
					read()
				}
			})
			recordedInput(selectField(choice, names)).Label(tr("Select a remote"))
		},
		run: func() {
			if a.actionBusy || review.Remote != remote || !a.professionalBranchPushAvailable() {
				return
			}
			frozen := review
			a.guardPushRequest(repository.PushHookRequest{Branch: branch, Remote: remote, Target: branch, Head: frozen.Head}, func() {
				if a.generation != generation || a.actionBusy || !a.professionalBranchPushAvailable() {
					return
				}
				a.beginRepositoryActionMessage(tr("Pushed the branch"), "", func(ctx context.Context, session repository.Session) error {
					return session.(repository.BranchPushSession).PushBranchTo(ctx, frozen)
				}, a.requestPushed)
			})
		},
	})
	request = a.confirm
	read()
}

func professionalBranchPushNotice(r repository.PushReview) confirmNotice {
	n := confirmNotice{title: r.Remote + "/" + r.Target + " · " + trf("Commits to review: %d", r.Total)}
	if r.NewBranch {
		n.title += " · " + tr("New branch")
	}
	// Use the regular review's warnings without replacing its live state.
	preview := app{pushReview: pushReviewState{review: r}}
	if warnings := preview.pushWarnings(); len(warnings) > 0 {
		n.warn = true
		n.title += "\n" + strings.Join(warnings, "\n")
	}
	for _, commit := range r.Commits {
		n.items = append(n.items, commit.ShortHash+"  "+commit.Subject)
	}
	return n
}
