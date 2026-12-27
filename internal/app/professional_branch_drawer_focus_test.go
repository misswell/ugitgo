package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalBranchDrawerFoldKeepsFolderFocus(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}, {Name: "feature/demo"}}
	a.snapshotSeq++
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	if err := h.tester.Click("feature/"); err != nil {
		t.Fatal(err)
	}
	for _, closed := range []bool{true, false} {
		if !closed {
			h.tester.Key(0, ui.KeyEnter)
		}
		h.refresh()
		folder, ok := a.branchFolderAt(a.selectedBranchRow)
		if !ok || folder.name != "feature" || folder.closed != closed || a.selectedBranch != -1 || a.selectedRemoteRef != "" {
			t.Fatalf("fold selected a branch: folder=%+v local=%d remote=%q", folder, a.selectedBranch, a.selectedRemoteRef)
		}
	}
	if a.confirm != nil || calls.has("checkout:feature/demo") {
		t.Fatal("folder activation targeted a branch")
	}
}

func TestProfessionalBranchDrawerRemoteFolderCancelsRename(t *testing.T) {
	h := menuTestApp(t)
	h.app.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}, {Name: "local-only"}}
	h.app.snapshotSeq++
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	h.rightClick(t, "local-only")
	h.chooseMenuItem(t, "Rename")
	if !h.app.showRenameForm {
		t.Fatal("missing local rename form")
	}
	if err := h.tester.Click("origin/"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if h.app.showRenameForm || h.app.selectedBranch != -1 || h.app.selectedRemoteRef != "" {
		t.Fatal("remote folder left a branch action active")
	}
}

func TestProfessionalBranchDrawerRespectsCurrentBranchFallback(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Branches = []repository.Branch{{Name: "main"}, {Name: "feature"}}
	a.snapshot.Head = ""
	a.snapshotSeq++
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	parityBranchSwitchClick(t, h.tester, ui.RoleListItem, "main")
	h.settle(t)
	if a.actionBusy || a.confirm != nil || calls.has("checkout:main") {
		t.Fatal("drawer requested checkout of the current branch")
	}
}
