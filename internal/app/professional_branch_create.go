package app

import (
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Filtering never changes the base until a result is explicitly chosen.
func (a *app) professionalBranchBaseFilter(query *string) {
	field := searchField(bind(query)).Placeholder(tr("Filter branches"))
	recordedField(field.Element).Label(tr("Search branches")).Style(s.Width(s.Fill))
	ui.Show(liveBool(func() bool { return strings.TrimSpace(*query) != "" }), func() {
		matches := live(func() []string {
			var names []string
			needle := strings.TrimSpace(*query)
			for _, branch := range a.snapshot.Branches {
				if !branch.DetachedHead && branch.Name != "" && containsFold(branch.Name, needle) {
					names = append(names, branch.Name)
				}
			}
			return names
		})
		ui.Show(func() bool { return len(matches()) == 0 }, func() {
			mutedNote(tr("No branches match"))
		}, func() {
			list := ui.List(matches, func(name string) string { return name }, func(name string, row ui.ListRow) {
				row.Element().Label(name).OnClick(handler(func() {
					a.newBranchBase, *query = name, ""
				}))
				ui.Text(name).Style(s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.Padding(4, 8)).Tooltip(name)
			})
			list.Style(s.Height(96), s.Width(s.Fill))
		})
	})
}

// Only qualify a known local branch. The commit menu passes an object ID
// through the same form, and fully qualified refs already name their source.
func (a *app) professionalBranchWorktreeBase(base string) string {
	if base == "" || base == "HEAD" || strings.HasPrefix(base, "refs/") {
		return base
	}
	if (len(base) == 40 || len(base) == 64) && strings.Trim(base, "0123456789abcdefABCDEF") == "" {
		return base
	}
	if a.snapshot.Head == "" && base == a.snapshot.Branch {
		return "refs/heads/" + base
	}
	for _, branch := range a.snapshot.Branches {
		if !branch.DetachedHead && branch.Name == base {
			return "refs/heads/" + base
		}
	}
	return base
}

// Reuse the worktree form so the destination and setup remain reviewable.
// A local base must not inherit remote tracking from the remote-branch flow.
func (a *app) prepareProfessionalBranchWorktree() {
	if _, ok := a.session.(repository.WorktreeSession); !ok || a.actionBusy || !a.professionalShellActive() {
		return
	}
	base := a.professionalBranchWorktreeBase(a.newBranchBase)
	a.configureBranchWorktree(strings.TrimSpace(a.newBranchName), base)
	a.worktreeTrack = false
	a.showBranchForm = false
}
