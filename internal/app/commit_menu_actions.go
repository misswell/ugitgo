package app

import (
	"context"
	"net/url"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// copyCommitText copies text that needs a Git read (the full message, the
// patch) without blocking the frame: the read runs off the UI goroutine and
// the clipboard is written, and the toast shown, when it returns.
func (a *app) copyCommitText(services uiServices, what string, read func(context.Context, repository.Session) (string, error)) {
	session := a.session
	if session == nil {
		return
	}
	ctx := a.repositoryWork.Context()
	go func() {
		defer a.recoverBackground()
		text, err := read(ctx, session)
		a.update(func() {
			if err != nil {
				a.notifyError(err)
				return
			}
			services.WriteClipboard(text)
			a.notify("success", tr("Copied ")+tr(what), shorten(text, 120))
		})
	}()
}

func (a *app) copyCommitMessage(services uiServices, commit repository.Commit) {
	a.copyCommitText(services, "commit message", func(ctx context.Context, session repository.Session) (string, error) {
		message, err := requireHistorySession(session).CommitMessage(ctx, commit)
		if err != nil {
			return "", err
		}
		if message.Description == "" {
			return message.Summary, nil
		}
		return message.Summary + "\n\n" + message.Description, nil
	})
}

func (a *app) copyCommitPatch(services uiServices, commit repository.Commit) {
	a.copyCommitText(services, "patch", func(ctx context.Context, session repository.Session) (string, error) {
		patcher, ok := session.(overviewPatchSession)
		if !ok {
			return "", context.Canceled
		}
		return patcher.CommitPatch(ctx, commit)
	})
}

// commitWebURL is the commit's page on the hosting site: the origin remote's
// when it has a web address, else the first remote that does. GitHub's path
// differs from GitLab's, which also serves custom hosts.
func (a *app) commitWebURL(commit repository.Commit) string {
	if commit.Hash == "" {
		return ""
	}
	for pass := 0; pass < 2; pass++ {
		for _, remote := range a.snapshot.Remotes {
			if (remote.Name == "origin") != (pass == 0) {
				continue
			}
			web := a.remoteWebAddress(remote)
			if web == "" {
				continue
			}
			parsed, err := url.Parse(web)
			if err != nil {
				continue
			}
			if strings.EqualFold(parsed.Hostname(), "github.com") {
				return strings.TrimRight(web, "/") + "/commit/" + commit.Hash
			}
			return strings.TrimRight(web, "/") + "/-/commit/" + commit.Hash
		}
	}
	return ""
}

// beginWorktreeAtCommit opens the Create Worktree form on a detached checkout
// of the commit; naming a branch in the form turns it into a branch checkout.
func (a *app) beginWorktreeAtCommit(commit repository.Commit) {
	if a.actionBusy || a.session == nil {
		return
	}
	a.worktreeBase = commit.Hash
	a.worktreeOpenAfter = false
	a.worktreeTemporary = false
	a.worktreeDetach = true
	a.worktreeOrphan = false
	a.worktreeBranch = ""
	a.worktreePath = a.suggestedWorktreePath()
	a.loadWorktreeSetup()
	a.showWorktreeForm = true
}

// showCommitInOtherView jumps from History to Graph and back.
func (a *app) showCommitInOtherView(commit repository.Commit) {
	target := sectionGraph
	if a.workspaceTab == sectionGraph {
		target = sectionHistory
	}
	a.showCommitInSection(target, commit.Hash)
}

type branchesContainingSession interface {
	BranchesContaining(context.Context, repository.Commit) ([]string, error)
}

// showCommitInBranches selects, in Branches, the branch that has the commit as
// its tip, else the checked-out branch when it reaches the commit, else the
// first branch that does.
func (a *app) showCommitInBranches(commit repository.Commit) {
	finder, ok := a.session.(branchesContainingSession)
	if !ok || commit.Hash == "" || !a.sectionVisible(sectionBranches) {
		return
	}
	ctx := a.repositoryWork.Context()
	generation, snapshot, tab := a.generation, a.snapshotSeq, a.workspaceTab
	selected := commitHashAt(a.visibleCommits(), a.selectedCommit)
	a.historyFilter.branchJump++
	jump := a.historyFilter.branchJump
	go func() {
		defer a.recoverBackground()
		names, err := finder.BranchesContaining(ctx, commit)
		a.update(func() {
			if generation != a.generation || snapshot != a.snapshotSeq || jump != a.historyFilter.branchJump || tab != a.workspaceTab ||
				!a.sectionVisible(sectionBranches) || selected != commitHashAt(a.visibleCommits(), a.selectedCommit) {
				return
			}
			if err != nil {
				a.notifyError(err)
				return
			}
			chosen := a.historyBranchForCommit(commit, names)
			if chosen == "" {
				a.notify("", tr("No local branch contains this commit."), commit.ShortHash)
				return
			}
			a.branchFilter = repository.CommitFilter{}
			a.revealBranch(chosen)
			a.branchCommitsBranch = ""
			a.branchCommitsKeep, a.branchCommitReveal = commit.Hash, commit.Hash
		})
	}()
}

func (a *app) historyBranchForCommit(commit repository.Commit, names []string) string {
	local := make(map[string]bool, len(a.snapshot.Branches))
	for _, branch := range a.snapshot.Branches {
		if !branch.DetachedHead {
			local[branch.Name] = true
		}
	}
	tips := make(map[string]bool)
	for _, ref := range commit.Refs() {
		if ref.Kind == repository.CommitRefBranch {
			tips[ref.Name] = true
		}
	}
	current := a.currentBranchName()
	chosen, rank := "", 0
	for _, name := range names {
		if !local[name] {
			continue
		}
		score := 1
		if name == current {
			score++
		}
		if tips[name] {
			score += 2
		}
		if score > rank {
			chosen, rank = name, score
		}
	}
	return chosen
}
