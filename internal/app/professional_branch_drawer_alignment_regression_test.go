package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestProfessionalRemoteBranchRowsFlattenAndRestore(t *testing.T) {
	a := &app{}
	entries := []remoteBranchEntry{
		{remote: repository.Remote{Name: "origin"}, branch: repository.RemoteBranch{Name: "main"}},
		{remote: repository.Remote{Name: "origin"}, branch: repository.RemoteBranch{Name: "feature/deep/topic"}},
	}
	find := func(rows []professionalRemoteBranchRow, ref string) professionalRemoteBranchRow {
		t.Helper()
		for _, row := range rows {
			if !row.folder && row.ref == ref {
				return row
			}
		}
		t.Fatalf("missing branch %q in %+v", ref, rows)
		return professionalRemoteBranchRow{}
	}
	ref := "origin/feature/deep/topic"
	tree := find(a.buildProfessionalRemoteBranchRows(entries), ref)
	if tree.flat || tree.indent() != 36 {
		t.Fatalf("tree row = %+v, indent = %v", tree, tree.indent())
	}
	for _, tc := range []struct {
		name   string
		search string
		filter branchListFilter
	}{
		{name: "search", search: "topic"},
		{name: "filter", filter: branchListFilter{Scope: "remote"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a.branchSearch, a.branchListFilterApplied = tc.search, tc.filter
			rows := a.buildProfessionalRemoteBranchRows(entries)
			if len(rows) != len(entries) {
				t.Fatalf("flat rows = %+v", rows)
			}
			for _, row := range rows {
				if row.folder || !row.flat || row.indent() != 0 {
					t.Fatalf("row is not flat: %+v", row)
				}
			}
			if flat := find(rows, ref); flat.key() == tree.key() {
				t.Fatal("flat and hierarchical rows must not reuse the same rendered key")
			}
		})
	}
	a.branchSearch, a.branchListFilterApplied = "", branchListFilter{}
	if restored := find(a.buildProfessionalRemoteBranchRows(entries), ref); restored.key() != tree.key() || restored.indent() != tree.indent() {
		t.Fatalf("tree layout not restored: %+v", restored)
	}
}
