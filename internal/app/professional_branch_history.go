package app

import (
	"context"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// The pending read belongs to the drawer, not to a virtual list row. Only the
// UI thread replaces it. A delayed response cannot navigate a different tab.
type professionalBranchHistoryRead struct {
	cancel context.CancelFunc
}

func (a *app) cancelProfessionalBranchHistory() {
	if pending := a.professionalBranchSwitch.drawerHistory; pending != nil {
		pending.cancel()
		a.professionalBranchSwitch.drawerHistory = nil
	}
}

func (a *app) professionalBranchHistoryReady(name string) bool {
	if !a.professionalBranchDrawer() || a.workspacePaneCollapsed[sectionBranches] || a.branchGroupCollapsed[0] ||
		a.branchSelectionMode || a.showRenameForm || a.actionBusy || a.session == nil ||
		a.professionalBranchSwitch.open || a.modalOpen() || !a.sectionVisible(sectionHistory) ||
		a.shellOverlayOpen != nil && a.shellOverlayOpen() || a.selectedRemoteRef != "" {
		return false
	}
	b, ok := a.branchAt(a.selectedBranchRow)
	return ok && !b.Head && !b.DetachedHead && name != "" && b.Name == name && name != a.professionalBranchSwitchHead()
}

func (a *app) previewProfessionalDrawerBranch(name string) {
	a.cancelProfessionalBranchHistory()
	reader, ok := a.session.(commitSearchSession)
	if !ok || !a.professionalBranchHistoryReady(name) {
		return
	}
	ref := professionalBranchRef(name, false)
	root, generation, seq := a.snapshot.Root, a.generation, a.snapshotSeq
	tab, search := a.workspaceTab, a.branchSearch
	historyToken, selected := a.historyFilter.token, a.selectedCommit
	detectDouble := a.professionalBranchSwitch.doubleClickSwitch
	ctx, cancel := context.WithCancel(a.snapshot.ReadContext(a.repositoryWork.Context()))
	pending := &professionalBranchHistoryRead{cancel: cancel}
	a.professionalBranchSwitch.drawerHistory = pending
	go func() {
		defer a.recoverBackground()
		defer cancel()
		if detectDouble {
			// Give the explicit second press a chance to claim this gesture.
			select {
			case <-ctx.Done():
				return
			case <-time.After(350 * time.Millisecond):
			}
		}
		// Short names in the tip cache can collide with remote-tracking refs.
		commits, err := reader.SearchCommits(ctx, repository.CommitFilter{Branch: ref, Limit: 1})
		if ctx.Err() != nil {
			return
		}
		a.update(func() {
			if a.professionalBranchSwitch.drawerHistory != pending {
				return
			}
			a.professionalBranchSwitch.drawerHistory = nil
			if generation != a.generation || root != a.snapshot.Root || seq != a.snapshotSeq ||
				tab != a.workspaceTab || search != a.branchSearch || !a.professionalBranchHistoryReady(name) ||
				tab == sectionHistory && (a.historyFilter.token != historyToken || a.selectedCommit != selected) {
				return
			}
			if err != nil {
				a.notifyError(err)
				return
			}
			if len(commits) == 0 || commits[0].Hash == "" {
				a.notify("info", name, tr("No commits found"))
				return
			}
			a.showProfessionalBranchHistory(ref, commits[0].Hash)
		})
	}()
}

// Preserve the current history scope when it already contains the tip.
// Otherwise open a pageable branch history, not a one-commit hash search.
func (a *app) showProfessionalBranchHistory(ref, hash string) {
	q := &a.historyFilter
	commits := a.snapshot.Commits
	if q.narrows() {
		commits = q.matches
	}
	if !q.loading && !q.applied.OnlyCommit {
		for _, commit := range commits {
			if commit.Hash == hash {
				a.showCommitInHistory(hash)
				return
			}
		}
	}
	a.setWorkspaceTab(sectionHistory)
	a.resetHistoryFilePreview()
	a.workspacePaneCollapsed[sectionHistory] = false
	q.reset()
	q.applied = repository.CommitFilter{Branch: ref}
	q.draft = q.applied
	q.limit = repository.SnapshotCommitLimit
	a.commitList.Choose(-1)
	a.resetCommitDetails()
	a.runCommitFilter(sectionHistory, hash)
}
