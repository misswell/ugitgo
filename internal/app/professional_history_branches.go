package app

import (
	"context"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// Direct decorations are available immediately. Reachability also depends on
// branch tips, so a refresh of the same commit must invalidate the lookup.
type historyContainingBranches struct {
	generation, snapshot uint64
	hash                 string
	cancel               context.CancelFunc
	names                []string
	failed               bool
}

func (b *historyContainingBranches) clear() {
	if b.cancel != nil {
		b.cancel()
	}
	*b = historyContainingBranches{}
}

func (b *historyContainingBranches) matches(a *app, hash string) bool {
	return hash != "" && b.hash == hash && b.generation == a.generation && b.snapshot == a.snapshotSeq
}

func (o *professionalHistoryDetailOptions) updateBranches(commit repository.Commit) {
	a, b := o.a, &o.branches
	reader, ok := a.session.(branchesContainingSession)
	if !ok || o.closed || !o.showBranches || a.settings.CommitInfoCollapsed || commit.Hash == "" || commit.IsInternalRecoveryHelper() {
		b.clear()
		return
	}
	if b.matches(a, commit.Hash) {
		return
	}
	b.clear()
	ctx, cancel := context.WithCancel(a.repositoryWork.Context())
	*b = historyContainingBranches{generation: a.generation, snapshot: a.snapshotSeq, hash: commit.Hash, cancel: cancel}
	go func() {
		defer a.recoverBackground()
		// Avoid two Git walks per row while the user holds an arrow key.
		select {
		case <-ctx.Done():
			return
		case <-time.After(150 * time.Millisecond):
		}
		names, err := reader.BranchesContaining(ctx, commit)
		a.update(func() {
			if ctx.Err() != nil || o.closed || !o.showBranches || !b.matches(a, commit.Hash) {
				return
			}
			if selected, ok := a.selectedVisibleCommit(); !ok || selected.Hash != commit.Hash {
				b.clear()
				return
			}
			b.names, b.failed = names, err != nil
			cancel()
			b.cancel = nil
		})
	}()
}

func (o *professionalHistoryDetailOptions) branchLabel(commit repository.Commit) string {
	b := &o.branches
	if !b.matches(o.a, commit.Hash) {
		return historyBranchRefNames(commit)
	}
	if !b.failed {
		// Snapshot rows can lack decorations even at HEAD. Give the
		// checked-out branch its marker without changing the shared commit.
		if commit.Hash == o.a.snapshot.HeadHash && len(commit.Refs()) == 0 {
			if current := o.a.currentBranchName(); current != "" {
				commit.Marks = &repository.CommitMarks{Refs: []repository.CommitRef{
					{Name: current, Kind: repository.CommitRefBranch, Head: true},
				}}
			}
		}
		return historyBranchRefNames(commit, b.names...)
	}
	if refs := historyBranchRefNames(commit); refs != "" {
		return refs + " · " + tr("Branch lookup failed")
	}
	return tr("Branch lookup failed")
}
