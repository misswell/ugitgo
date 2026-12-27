package app

import "github.com/FleetingEcho/lazygitGo/internal/repository"

// Separate search terms can put a parent before a child from another term.
// Keep the merged order wherever possible, moving only the visible children
// ahead of their parents. No ancestry is inferred across omitted commits.
func historyChildrenFirst(commits []repository.Commit) []repository.Commit {
	index := make(map[string]int, len(commits))
	for i, commit := range commits {
		index[commit.Hash] = i
	}
	children := make([][]int, len(commits))
	ordered := true
	for i, commit := range commits {
		for _, parent := range commit.Parents {
			if p, ok := index[parent]; ok {
				children[p] = append(children[p], i)
				ordered = ordered && i < p
			}
		}
	}
	if ordered {
		return commits
	}
	seen := make([]bool, len(commits))
	out := make([]repository.Commit, 0, len(commits))
	var visit func(int)
	visit = func(i int) {
		if seen[i] {
			return
		}
		seen[i] = true
		for _, child := range children[i] {
			visit(child)
		}
		out = append(out, commits[i])
	}
	for i := range commits {
		visit(i)
	}
	return out
}
