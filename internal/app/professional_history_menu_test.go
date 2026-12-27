package app

import (
	"context"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestProfessionalHistoryRevealBranchSelectsCommit(t *testing.T) {
	h, calls := historyHarness(t)
	a := h.app
	a.session = reviewHistorySession{a.session.(fakeSession), func(context.Context, repository.Commit) ([]string, error) {
		return []string{"feature", "main"}, nil
	}}
	c := a.snapshot.Commits[1]
	if got := a.historyBranchForCommit(c, []string{"feature", "main"}); got != "main" {
		t.Fatalf("ancestor should prefer current branch, got %q", got)
	}
	c.Marks = &repository.CommitMarks{Refs: []repository.CommitRef{{Kind: repository.CommitRefBranch, Name: "feature"}}}
	a.commitList.Choose(1)
	a.branchFilter.Query = "hidden"
	a.showCommitInBranches(c)
	h.waitFor(t, "commit on branch tip", func() bool {
		return a.workspaceTab == sectionBranches && a.selectedBranchCommit == 1 && a.branchCommitReveal == ""
	})
	if a.snapshot.Branches[a.selectedBranch].Name != "feature" || a.branchFilter.Query != "" ||
		commitHashAt(a.branchCommits, a.selectedBranchCommit) != c.Hash || calls.has("checkout:feature") {
		t.Fatal("branch jump must reveal the chosen tip and commit without checkout")
	}
}

func TestProfessionalHistoryOtherBranchHidesRewrite(t *testing.T) {
	h, _ := historyHarness(t)
	q := &h.app.historyFilter
	q.defaulted = false
	q.applied = repository.CommitFilter{Branch: "feature"}
	q.draft = q.applied
	q.matches = []repository.Commit{{Hash: "f0000001", Subject: "Feature only"}}
	h.app.selectedCommit = 0
	h.rightClick(t, "Feature only")
	h.requireMenuLabels(t, "Select as start revision", "Copy commit hash")
	for _, label := range []string{"Rewrite history", "Reset", "Hard reset to this commit"} {
		if h.menuOffers(label) {
			t.Fatalf("foreign branch commit offers %q", label)
		}
	}
}
