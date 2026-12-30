package app

import (
	"context"
	"slices"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func professionalBranchRef(name string, remote bool) string {
	if remote {
		return "refs/remotes/" + name
	}
	return "refs/heads/" + name
}

func (a *app) openProfessionalBranchTag(name string, remote bool) {
	if a.actionBusy || !a.canMutateGitWorkspace() || name == "" || a.session == nil {
		return
	}
	a.openTagForm()
	a.tagRef = professionalBranchRef(name, remote)
}

// A menu can outlive the snapshot that supplied its row. Never use its old
// list index after a fold, a search, or a refresh.
func (a *app) professionalBranchMenuAction(branch repository.Branch) func(*ui.Menu, string, bool, func()) *ui.MenuItem {
	generation, seq, root := a.generation, a.snapshotSeq, a.snapshot.Root
	return func(menu *ui.Menu, label string, blocked bool, run func()) *ui.MenuItem {
		return menu.Item(tr(label)).Disabled(blocked || a.actionBusy).OnClick(handler(func() {
			if blocked || a.actionBusy || a.session == nil || (!a.professionalBranchDrawer() && !a.professionalBranchSwitch.open) || !a.canMutateGitWorkspace() ||
				a.generation != generation || a.snapshotSeq != seq || a.snapshot.Root != root {
				return
			}
			if a.professionalBranchSwitch.open {
				for _, candidate := range a.snapshot.Branches {
					if candidate.Name == branch.Name && !candidate.DetachedHead {
						a.closeProfessionalBranchSwitch(true)
						run()
						return
					}
				}
				return
			}
			for row, source := range a.branchLists().locals {
				if source >= 0 && a.snapshot.Branches[source].Name == branch.Name {
					a.selectBranchRow(row)
					run()
					return
				}
			}
		}))
	}
}

func (a *app) professionalBranchPublishItems(m *ui.Menu, branch repository.Branch) {
	action := a.professionalBranchMenuAction(branch)
	action(m, "Push to…", !a.professionalBranchPushAvailable(), func() { a.openProfessionalBranchPush(branch.Name) })
	action(m, "Create tag", false, func() { a.openProfessionalBranchTag(branch.Name, false) })
}

func (a *app) professionalLocalBranchMenu(m *ui.Menu, b repository.Branch, services uiServices) {
	action := a.professionalBranchMenuAction(b)
	name, ref := b.Name, professionalBranchRef(b.Name, false)
	worktree, exists := a.branchWorktree(name)
	occupied := b.Head || name == a.professionalBranchSwitchHead() || exists && !worktree.Missing
	_, worktrees := a.session.(repository.WorktreeSession)
	_, forgeReady := a.session.(forgeCommandSession)
	untracked := b.UpstreamRemote == "" || b.UpstreamGone
	var targets []remoteBranchEntry
	for _, remote := range a.snapshot.Remotes {
		for _, branch := range remote.Branches {
			if branch.Name != "" && branch.Name != "HEAD" {
				targets = append(targets, remoteBranchEntry{remote: remote, branch: branch})
			}
		}
	}
	action(m, "Checkout", occupied, func() { a.activateProfessionalDrawerBranch(b) }).Shortcut(a.menuKey("Branches", 0, ui.KeySpace))
	action(m, "Fast-forward", untracked || occupied, func() { a.beginFastForwardBranch(b) })
	action(m, "Push to…", !a.professionalBranchPushAvailable(), func() { a.openProfessionalBranchPush(name) })
	action(m, "Track remote branch", len(targets) == 0, func() { a.professionalBranchTracking(b, targets) })
	action(m, "Create branch", false, func() { a.openBranchForm(ref) })
	action(m, "Create tag", false, func() { a.openProfessionalBranchTag(name, false) })
	action(m, "Merge request", !forgeReady || !a.requestCreateInApp() || a.changeRequests.creating, func() { a.professionalBranchRequest(b) })
	action(m, "Merge into current", a.snapshot.Branch == "", func() { a.confirmMergeBranch(b) }).Shortcut(a.menuKey("Branches", ui.Shift, ui.KeyM))
	action(m, "Rebase current onto this", a.snapshot.Branch == "", func() { a.confirmRebaseOntoBranch(b) })
	action(m, "Compare with current branch", false, func() { a.compareBranchWithCurrent(ref) })
	label := "Open in new worktree"
	if occupied {
		label = "Open worktree"
	}
	action(m, label, !worktrees, func() { a.openBranchWorktree(name, "") })
	action(m, "Remove branch worktree", !worktrees || !occupied || worktree.Main || worktree.Current || worktree.Locked || worktree.OperationLive, func() { a.confirmDeleteWorktree(worktree) })
	action(m, "Rename", occupied, func() { a.renameBranch = name; a.showRenameForm = true })
	action(m, "Delete branch", occupied, func() { a.confirmDeleteBranch(b) }).Shortcut(a.menuKey("Branches", 0, ui.KeyD))
	action(m, "Open in graph", false, func() { a.openBranchInGraph(ref) })
	action(m, "Copy branch name", false, func() { a.notifyCopied(services, "branch name", name) })
	m.Separator()
	m.Submenu(tr("More actions"), func(sub *ui.Menu) {
		pin := "Pin to top"
		if a.branchPinned(name) {
			pin = "Unpin"
		}
		action(sub, pin, false, func() { a.togglePinnedBranch(name) })
		action(sub, "Check merge conflicts against", false, func() { a.openBranchMergeCheck(name) })
		if _, ok := a.branchToolsSession(); ok {
			action(sub, "Edit note…", false, func() { a.openBranchNote(name) })
		}
		action(sub, "Force checkout", occupied, func() { a.confirmForceCheckoutBranch(b) })
		if b.UpstreamRemote != "" {
			action(sub, "Pull latest", occupied, func() { a.beginPullBranch(b) })
			action(sub, "Unset upstream", false, func() { a.beginUnsetUpstream(b) }).Shortcut(a.menuKey("Branches", 0, ui.KeyU))
		}
		if !exists {
			action(sub, "Open in new worktree (with config)", !worktrees, func() { a.configureBranchWorktree(name, "") })
		}
		action(sub, "Create new branch from here", false, func() { a.openCreateBranchHereForm(name) })
		action(sub, "Backup", false, func() { a.openBackupBranchForm(name) })
		action(sub, "Select for batch actions", false, func() { a.toggleBranchForBatch(name) })
		action(sub, "Force delete branch", occupied, func() { a.confirmForceDeleteBranch(b) })
		if remote, ok := a.remoteCounterpart(b); ok {
			action(sub, "Delete remote branch", false, func() { a.confirmDeleteRemoteBranch(remote.remote, remote.branch) })
			action(sub, "Delete local and remote branch", occupied, func() { a.confirmDeleteLocalAndRemote(b, remote, false) })
			action(sub, "Force delete local and remote branch", occupied, func() { a.confirmDeleteLocalAndRemote(b, remote, true) })
		}
	})
}

func (a *app) professionalBranchTracking(b repository.Branch, targets []remoteBranchEntry) {
	names := make([]string, len(targets))
	selected := ""
	for i, entry := range targets {
		names[i] = entry.ref()
		if entry.remote.Name == b.UpstreamRemote && entry.branch.Name == b.UpstreamBranch || selected == "" && entry.branch.Name == b.Name {
			selected = names[i]
		}
	}
	if len(names) == 1 {
		selected = names[0]
	}
	seq := a.snapshotSeq
	var request *confirmRequest
	a.askConfirm(confirmRequest{
		title: "Set upstream", message: b.Name, detail: "This changes branch tracking configuration and affects future pulls and pushes.",
		disabled: selected == "", settled: true,
		fields: func() {
			choice := bindFunc(func() string { return selected }, func(value string) {
				selected = value
				request.disabled = !slices.Contains(names, value)
			})
			recordedInput(selectField(choice, names)).Label(tr("Track remote branch"))
		},
		run: func() {
			i := slices.Index(names, selected)
			if i < 0 || a.actionBusy || seq != a.snapshotSeq || !a.canMutateGitWorkspace() {
				return
			}
			entry := targets[i]
			remote, branch := entry.remote.Name, entry.branch.Name
			a.beginRepositoryActionMessage(trf("%s now tracks %s/%s", b.Name, remote, branch), "", func(ctx context.Context, session repository.Session) error {
				return requireBranchRemoteSession(session).SetUpstream(ctx, remote, branch, b.Name)
			}, nil)
		},
	})
	request = a.confirm
}

// The ordinary new-request action reads HEAD. Construct the same editable
// draft from the selected branch's published upstream instead.
func (a *app) professionalBranchRequest(b repository.Branch) {
	runner, ok := a.session.(forgeCommandSession)
	if !ok || !a.requestCreateInApp() || a.changeRequests.creating || a.confirm != nil {
		return
	}
	if a.hostingNotApplied() {
		a.notifyHostingNotApplied()
		return
	}
	switch {
	case b.UpstreamGone || b.UpstreamRemote == "" || b.UpstreamBranch == "":
		a.notify("info", a.newRequestTitle(), tr("Push this branch first; it is not on the server yet."))
		return
	case b.Ahead != "0":
		a.notify("info", a.newRequestTitle(), tr("Push this branch first; the server does not have all of its commits."))
		return
	case b.UpstreamRemote != a.requestRemoteName():
		a.notify("info", a.newRequestTitle(), tr("This branch is pushed to another remote. Open the request on the web instead."))
		return
	}
	draft := newRequestDraft{source: b.UpstreamBranch, title: b.Subject}
	for _, remote := range a.snapshot.Remotes {
		if remote.Name == b.UpstreamRemote {
			for _, target := range remote.Branches {
				if target.Name != "HEAD" && isRemoteDefault(remote, target) {
					draft.target = target.Name
					break
				}
			}
		}
	}
	a.askNewRequest(forge.NewCLIClient(runner), &draft)
}
