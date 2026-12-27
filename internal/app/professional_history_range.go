package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

type historyRangeStart struct {
	generation uint64
	hash       string
}

func (a *app) historyRangeHash() string {
	start := a.historyFilter.rangeStart
	if start.generation != a.generation {
		return ""
	}
	return start.hash
}

func (a *app) historyRangeMenu(m *ui.Menu, commit repository.Commit) {
	generation := a.generation
	available := func() bool {
		return generation == a.generation && a.workspaceTab == sectionHistory &&
			a.session != nil && commit.Hash != "" && !a.commitSelecting() && !a.fileHistoryOpen
	}
	start := a.historyRangeHash()
	m.Item(tr("Select as start revision")).Checked(start != "" && start == commit.Hash).
		Disabled(!available()).OnClick(handler(func() {
		if available() {
			a.historyFilter.rangeStart = historyRangeStart{generation, commit.Hash}
			redraw()
		}
	}))
	end := m.Item(tr("Select as end revision and compare")).Disabled(!available() || start == "" || start == commit.Hash)
	if start != "" {
		end.Tooltip(start + " → " + commit.Hash)
	}
	end.OnClick(handler(func() {
		if available() && start == a.historyRangeHash() {
			a.compareHistoryRange(commit.Hash)
		}
	}))
	canExport := func() bool {
		_, ok := a.session.(repository.HistoryChangeInfoSession)
		return ok && available() && !a.actionBusy && !a.jjMode() && repository.IsHistoryExportHash(commit.Hash)
	}
	m.Item(tr("Export change information…")).Tooltip(tr("Text files") + " (.txt)").
		Disabled(!canExport()).OnClick(handler(func() {
		if canExport() {
			a.exportHistoryChangeInfo(commit.Hash)
		}
	}))
}

// Compare immutable endpoints, even if a previous branch comparison was
// showing changes since the merge base or checking for conflicts.
func (a *app) compareHistoryRange(to string) {
	from := a.historyRangeHash()
	if a.state != stateReady || a.session == nil || from == "" || to == "" || from == to {
		return
	}
	a.closeCompare()
	a.compare.from, a.compare.to = from, to
	a.compare.mode, a.compare.tab = compareModeExact, compareTabFiles
	a.openCompare()
	a.beginCompare()
}
