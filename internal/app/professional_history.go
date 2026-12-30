package app

import (
	"strings"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// historyGraphLayoutCache memoizes the History list's lane layout separately
// from the Graph page's cache. A branch-only filter still has useful lanes;
// message, author, path and date filters can leave gaps in the graph.
type historyGraphLayoutCache struct {
	set             bool
	snapshot, token uint64
	narrows         bool
	filter          repository.CommitFilter
	length          int
	first, last     string
	source          weak.Pointer[repository.Commit]
	layout          *graphLayoutData
	lanes           int
}

// historyGraphLayoutFor returns the lanes for the History list without
// disturbing the Graph page's own layout cache.
func (a *app) historyGraphLayoutFor(commits []repository.Commit) (*graphLayoutData, int) {
	query := &a.historyFilter
	applied := query.applied
	narrows := query.narrows()
	first, last := "", ""
	var source *repository.Commit
	if len(commits) > 0 {
		source = &commits[0]
		first, last = commits[0].Hash, commits[len(commits)-1].Hash
	}
	// The old page may still be painted under the new query token. A sort
	// can replace only the middle rows. Do not retain a trimmed page.
	cached := &query.historyGraph
	if cached.set && cached.snapshot == a.snapshotSeq && cached.token == query.token &&
		cached.narrows == narrows && cached.filter == applied && cached.source.Value() == source &&
		cached.length == len(commits) && cached.first == first && cached.last == last {
		return cached.layout, cached.lanes
	}
	filtered := applied.Query != "" || applied.Author != "" || applied.Path != "" ||
		!applied.Since.IsZero() || !applied.Until.IsZero() || applied.NoMerges ||
		commitFilterHasRevisions(applied)
	layout := layoutGraph(commits, filtered)
	*cached = historyGraphLayoutCache{
		set: true, snapshot: a.snapshotSeq, token: query.token, narrows: narrows,
		filter: applied, length: len(commits), first: first, last: last,
		source: weak.Make(source), layout: layout, lanes: layout.lanes,
	}
	return layout, layout.lanes
}

// historyBranchRefNames lists the branch, remote and detached HEAD refs on a
// commit. Tags keep their own line in the detail header.
func historyBranchRefNames(commit repository.Commit, containing ...string) string {
	seen := make(map[string]bool)
	names := make([]string, 0, len(commit.Refs()))
	for _, ref := range commit.Refs() {
		if ref.Kind == repository.CommitRefTag || strings.TrimSpace(ref.Name) == "" {
			continue
		}
		name := ref.Name
		if ref.Head && ref.Kind == repository.CommitRefBranch {
			name = "HEAD · " + ref.Name
		}
		if seen[ref.Name] {
			continue
		}
		seen[ref.Name] = true
		names = append(names, name)
	}
	for _, name := range containing {
		if name != "" && !seen[name] {
			names = append(names, name)
			seen[name] = true
		}
	}
	return strings.Join(names, ", ")
}

const (
	// historyToolbarHeight is UGit's one-row History toolbar height.
	historyToolbarHeight = float32(44)
	// historyQuickFullWidth is where the toolbar has room for all direct
	// filters. Narrower panes keep branch, search and More in one row and
	// put the secondary filters into More.
	historyQuickFullWidth = float32(490)
	// historyLaneWidth keeps the History list's graph rail compact beside the
	// commit text even on a busy graph.
	historyLaneWidth = float32(112)
	// historyReferenceWindowWidth and historyReferencePaneWidth are UGit's
	// 1864-DIP History reference. The 49-DIP activity rail sits outside the
	// split, so 765 DIP of list leaves the rest to the detail pane.
	historyReferenceWindowWidth = float32(1864)
	historyReferencePaneWidth   = float32(765)
	// historyDefaultPanePercent is that reference expressed for the draggable
	// percentage split, which stays proportional when the window resizes.
	historyDefaultPanePercent = historyReferencePaneWidth * 100 /
		(historyReferenceWindowWidth - professionalRailWidth)
)

// historyPanePercent returns History's own split percentage, leaving the
// shared pixel width used by other workspace pages untouched.
func (a *app) historyPanePercent() *float32 {
	if a.historyFilter.panePercent <= 0 {
		a.historyFilter.panePercent = historyDefaultPanePercent
	}
	return &a.historyFilter.panePercent
}

// historySplitWidths returns the History split's host width and its base
// width without an auxiliary drawer. The reference layout keeps History at
// 765 DIP when the branch drawer opens, shifting it right instead of shrinking
// its percentage share.
func (a *app) historySplitWidths(windowWidth float32) (base, host float32) {
	base = windowWidth - professionalRailWidth
	host = base
	if a.professionalWorkspace.treeOpen {
		width := a.professionalWorkspace.treeWidth
		if width <= 0 {
			width = professionalWorkspaceTreeWidth
		}
		return base, base - width
	}
	if section := a.professionalAuxSectionForView(); section >= 0 && !a.workspacePaneCollapsed[section] {
		aux := a.professional.auxWidth
		if aux <= 0 {
			aux = professionalAuxWidthDefault
		}
		host = base - aux
	}
	return base, host
}

// historyViewPanePercent converts History's stored split preference into the
// percentage of the current host. When an auxiliary drawer opens or closes,
// the pixel width stays fixed and the percentage is recomputed for the new
// room.
func (a *app) historyViewPanePercent() (*float32, bool) {
	if !a.professionalShellActive() {
		return a.historyPanePercent(), false
	}
	windowWidth := ui.Untrack(ui.Current().Size().Get).Width
	baseWidth, hostWidth := a.historySplitWidths(windowWidth)
	if baseWidth <= 1 || hostWidth <= 1 {
		return &a.historyFilter.panePercent, false
	}
	query := &a.historyFilter
	if !query.paneSplitReady && query.panePercent > 0 {
		query.paneSplitManual = true
	}
	if query.paneSplitReady && (query.paneSplitPercent < query.paneSplitApplied-0.01 || query.paneSplitPercent > query.paneSplitApplied+0.01) {
		query.paneSplitManual = true
		current := query.paneSplitPercent * query.paneSplitHostWidth / 100
		if query.paneSplitWindowWidth > 0 {
			query.panePercent = current / query.paneSplitWindowWidth * 100
		}
	}
	if query.paneSplitReady && query.paneSplitHostWidth == hostWidth && query.paneSplitWindowWidth == baseWidth {
		query.paneSplitApplied = query.paneSplitPercent
		return &query.paneSplitPercent, false
	}
	if query.paneSplitManual {
		query.paneSplitPercent = query.panePercent * baseWidth / hostWidth
	} else {
		// Recompute the default for every window width; a ratio inherited from
		// 1864 points makes the list too narrow at 1024. Keep enough detail
		// space on smaller windows, including when the directory tree is open.
		list := historyReferencePaneWidth - (historyReferenceWindowWidth-windowWidth)*262/840
		detailMin := min(float32(270), max(float32(220), 220+(windowWidth-720)/2))
		list = max(40, min(hostWidth-detailMin, list))
		query.panePercent = list * 100 / baseWidth
		query.paneSplitPercent = list * 100 / hostWidth
	}
	query.paneSplitApplied = query.paneSplitPercent
	query.paneSplitHostWidth = hostWidth
	query.paneSplitWindowWidth = baseWidth
	query.paneSplitReady = true
	return &query.paneSplitPercent, true
}

// professionalHistoryQuickBar is the History page's real 44-DIP toolbar.
// Direct controls follow UGit's order: branch, search, user, date, highlight,
// sort and More. Controls that do not fit stay reachable in More instead of
// wrapping into another toolbar row.
func (a *app) professionalHistoryQuickBar() {
	host := ui.Row().Role(ui.RoleToolbar).Style(s.Width(s.Fill), s.Height(historyToolbarHeight),
		s.MinHeight(historyToolbarHeight), s.MaxHeight(historyToolbarHeight),
		s.MinWidth(0), s.NoWrap(true), s.Align(s.Center))
	size := host.Size()
	wide := func() bool { return size.Get().Width >= 700 }
	host.Style(s.Dynamic(func() s.Attr {
		if wide() {
			return s.Of(s.Padding(0, 5), s.Gap(8))
		}
		return s.Gap(4)
	}))
	host.Children(func() {
		a.historyBranchScopeButton(wide)
		a.historyQuickSearchField(wide)
		ui.Show(live(func() bool { return !wide() }), func() {
			commitFilterButton("Search and filter the commit list", a.historyQuickFilterActive,
				func() { a.openCommitFilter(sectionHistory) })
		})
		ui.Show(live(func() bool {
			width := size.Get().Width
			return width == 0 || width >= historyQuickFullWidth
		}), func() {
			a.historyQuickUserButton()
			a.historyQuickDateButton()
			a.historyHighlightButton()
			ui.Show(live(wide), func() {
				commitFilterButton("Search and filter the commit list", a.historyQuickFilterActive,
					func() { a.openCommitFilter(sectionHistory) })
				ui.Box().Style(s.Grow(1), s.MinWidth(0))
			})
			a.historySortButton()
		})
		a.historyMoreActionsButton()
	})
}

func (a *app) historyBranchScopeButton(wide ...func() bool) ui.Element {
	label := func() string {
		branch := strings.TrimSpace(a.historyFilter.applied.Branch)
		if branch == "" {
			return tr("All branches")
		}
		return branchFilterLabel(a.snapshot.Branches, branch)
	}
	tooltip := func() string {
		branch := strings.TrimSpace(a.historyFilter.applied.Branch)
		if branch == "" {
			return tr("Show commits from every branch")
		}
		if branch == a.followedRef() {
			return tr("Current branch") + ": " + label()
		}
		return tr("Choose a branch to filter the history") + ": " + label()
	}
	active := func() bool {
		branch := a.historyFilter.applied.Branch
		return branch != "" && branch != a.followedRef()
	}
	button := historyQuickButton(label, tooltip, active)
	button.Style(s.Overflow(s.Clip), s.Dynamic(func() s.Attr {
		if len(wide) > 0 && wide[0]() {
			return s.Of(s.Width(212), s.MaxWidth(212), s.Height(30), s.NoShrink(true))
		}
		if strings.TrimSpace(a.historyFilter.applied.Branch) != "" {
			return s.MaxWidth(s.Percent(20))
		}
		return s.Of(s.Width(115), s.MaxWidth(s.Percent(30)))
	}))
	button.PopoverMenuButton(safeEvent(a.historyScopeMenu))
	keepStopArrows(button)
	return button
}

func (a *app) historyScopeMenu(m *ui.Menu) {
	current := a.historyFilter.applied.Branch
	followed := a.followedRef()
	m.Item(tr("Current")).Radio(followed != "" && current == followed).Disabled(followed == "").
		OnClick(handler(func() {
			if followed != "" {
				a.setHistoryBranchScope(followed)
			}
		}))
	m.Item(tr("All branches")).Radio(current == "").OnClick(handler(func() {
		a.setHistoryBranchScope("")
	}))
	m.Separator()

	const maxBranchItems = 30
	seen := make(map[string]bool)
	if followed != "" {
		seen[followed] = true
	}
	count := 0
	for _, branch := range a.snapshot.Branches {
		name := branch.Name
		if name == "" || seen[name] || count >= maxBranchItems {
			continue
		}
		seen[name] = true
		count++
		ref := name
		m.Item(name).Radio(current == ref).OnClick(handler(func() {
			a.setHistoryBranchScope(ref)
		}))
	}
	for _, remote := range a.snapshot.Remotes {
		for _, branch := range remote.Branches {
			if branch.Name == "" || branch.Name == "HEAD" || count >= maxBranchItems {
				continue
			}
			name := remote.Name + "/" + branch.Name
			if seen[name] {
				continue
			}
			seen[name] = true
			count++
			ref := name
			m.Item(name).Radio(current == ref).OnClick(handler(func() {
				a.setHistoryBranchScope(ref)
			}))
		}
		if count >= maxBranchItems {
			break
		}
	}
	m.Separator()
	m.Item(tr("More branches…")).OnClick(handler(func() {
		a.openCommitFilter(sectionHistory)
	}))
}

func (a *app) setHistoryBranchScope(branch string) {
	a.historyFilter.draft.Branch = branch
	a.applyHistoryQuickFilter()
}

func (a *app) historyQuickSearchField(wide ...func() bool) {
	query := &a.historyFilter
	input := searchField(bind(&query.draft.Query))
	hint := tr("Search messages or commit hashes") + " · " + tr("Separate terms with |")
	fitSearchHint(input, tr("Search commits")+" · "+tr("Separate terms with |"), tr("Search commits"))
	input.Element.Tooltip(hint)
	input.OnSubmit(handler(a.applyHistoryQuickFilter))
	recordedField(input.Element).Label(tr("Search commits")).Style(s.MinWidth(40), s.Dynamic(func() s.Attr {
		if len(wide) > 0 && wide[0]() {
			return s.Of(s.Width(163), s.Height(30), s.NoShrink(true))
		}
		return s.Of(s.Grow(1), s.Basis(40))
	}))
	ui.Show(live(func() bool { return strings.TrimSpace(query.draft.Query) != "" }), func() {
		flatIconButton("Clear search", "Clear the commit search", closeIcon, 13, 3, nil, func() {
			query.draft.Query = ""
			a.applyHistoryQuickFilter()
		})
	})
}

func (a *app) historyQuickUserButton() ui.Element {
	tooltip := func() string {
		if author := strings.TrimSpace(a.historyFilter.applied.Author); author != "" {
			return tr("Filter by author") + ": " + author
		}
		return tr("Filter by author")
	}
	active := func() bool { return strings.TrimSpace(a.historyFilter.applied.Author) != "" }
	button := historyQuickButton(func() string { return tr("User") }, tooltip, active)
	button.PopoverMenuButton(safeEvent(a.historyAuthorMenu))
	keepStopArrows(button)
	return button
}

func (a *app) historyAuthorMenu(m *ui.Menu) {
	current := strings.TrimSpace(a.historyFilter.applied.Author)
	m.Item(tr("Any author")).Radio(current == "").OnClick(handler(func() {
		a.setHistoryAuthor("")
	}))
	choices := a.historyQuickAuthorChoices(current)
	if len(choices) > 0 {
		m.Separator()
		for _, choice := range choices {
			author := choice
			m.Item(author).Radio(strings.EqualFold(current, author)).OnClick(handler(func() {
				a.setHistoryAuthor(author)
			}))
		}
	}
	m.Separator()
	m.Item(tr("More authors…")).OnClick(handler(func() {
		a.openCommitFilter(sectionHistory)
	}))
}

func (a *app) historyQuickAuthorChoices(current string) []string {
	const limit = 20
	seen := make(map[string]bool)
	choices := make([]string, 0, min(limit, len(a.authors)+1))
	add := func(author string) {
		author = strings.TrimSpace(author)
		if author == "" || seen[strings.ToLower(author)] || len(choices) >= limit {
			return
		}
		seen[strings.ToLower(author)] = true
		choices = append(choices, author)
	}
	add(current)
	for _, author := range a.authors {
		add(author)
	}
	return choices
}

func (a *app) setHistoryAuthor(author string) {
	a.historyFilter.draft.Author = author
	a.applyHistoryQuickFilter()
}

// loadHistoryQuickAuthors reads the author choices once per repository
// generation for the inline menu. The filter dialog still refreshes them
// every time it opens.
func (a *app) loadHistoryQuickAuthors() {
	if a.session == nil || a.authorsLoading || a.authors != nil {
		return
	}
	if a.historyFilter.authorsGeneration == a.generation {
		return
	}
	a.historyFilter.authorsGeneration = a.generation
	a.loadCommitAuthors()
}

func (a *app) historyQuickDateButton() ui.Element {
	tooltip := func() string {
		if summary := commitFilterTimeSummary(a.historyFilter.applied); summary != "" {
			return tr("Filter by date") + ": " + summary
		}
		return tr("Filter by date")
	}
	active := func() bool {
		return !a.historyFilter.applied.Since.IsZero() || !a.historyFilter.applied.Until.IsZero()
	}
	button := historyQuickButton(func() string { return tr("Date") }, tooltip, active)
	button.PopoverMenuButton(safeEvent(a.historyDateMenu))
	keepStopArrows(button)
	return button
}

func (a *app) historyDateMenu(m *ui.Menu) {
	current := a.historyFilter.applied
	any := current.Since.IsZero() && current.Until.IsZero()
	m.Item(tr("Any date")).Radio(any).OnClick(handler(func() {
		a.setHistoryDateRange(time.Time{}, time.Time{})
	}))
	m.Separator()
	for _, preset := range []struct {
		days  int
		label string
	}{
		{7, "Last 7 days"},
		{30, "Last 30 days"},
		{90, "Last 90 days"},
		{365, "Last 1 year"},
	} {
		choice := preset
		m.Item(tr(choice.label)).OnClick(handler(func() {
			a.setHistoryDatePreset(choice.days)
		}))
	}
	m.Separator()
	m.Item(tr("Custom range…")).OnClick(handler(func() {
		a.openCommitFilter(sectionHistory)
	}))
}

func (a *app) setHistoryDatePreset(days int) {
	now := time.Now()
	a.setHistoryDateRange(now.AddDate(0, 0, -days), now)
}

func (a *app) setHistoryDateRange(since, until time.Time) {
	a.historyFilter.draft.Since = since
	a.historyFilter.draft.Until = until
	a.applyHistoryQuickFilter()
}

func (a *app) historyMoreActionsButton() ui.Element {
	button := historyQuickButton(func() string { return tr("More") },
		func() string { return tr("More history actions") },
		a.historyQuickFilterActive)
	button.Label(live(func() string { return tr("More history actions") }))
	button.PopoverMenuButton(safeEvent(a.historyMoreActionsMenu))
	keepStopArrows(button)
	return button
}

func (a *app) historyMoreActionsMenu(m *ui.Menu) {
	m.Item(tr("Show graph")).OnClick(handler(a.toggleCommitMode))
	m.Item(tr("Filter commits")).OnClick(handler(func() { a.openCommitFilter(sectionHistory) }))
	if a.historyFilter.narrows() {
		m.Item(tr("Clear all filters")).OnClick(handler(func() { a.clearCommitFilter(sectionHistory) }))
	}
	m.Separator()
	m.Submenu(tr("User"), a.historyAuthorMenu)
	m.Submenu(tr("Date"), a.historyDateMenu)
	m.Submenu(tr("Highlight commit"), a.historyHighlightMenu)
	m.Submenu(tr("Sort"), a.historySortMenu)
	m.Separator()
	if a.historyChangesAvailable() {
		m.Item(tr(historyChangesLabel)).OnClick(handler(func() { a.openHistoryChanges(nil) }))
	}
	if a.canMutateGitWorkspace() {
		m.Item(tr("Open Rebase TODO")).OnClick(handler(a.openRebaseWorkspace))
	}
	m.Item(tr("Select multiple commits")).Checked(a.commitSelecting()).Disabled(a.actionBusy).
		OnClick(handler(a.toggleCommitSelectionMode))
	m.Item(tr("Show author")).Checked(!a.historyFilter.hideAuthor).OnClick(handler(func() {
		a.historyFilter.hideAuthor = !a.historyFilter.hideAuthor
		redraw()
	}))
	m.Item(tr("Compact rows")).Checked(a.settings.HistoryRowsCompact).OnClick(handler(a.toggleHistoryRows))
	m.Item(tr("Refresh commits")).Disabled(a.actionBusy).OnClick(handler(a.beginRefresh))
	m.Separator()
	m.Item(tr("Collapse list pane")).OnClick(handler(func() {
		a.workspacePaneCollapsed[sectionHistory] = true
	}))
}

func (a *app) historyQuickFilterActive() bool {
	return a.historyFilter.narrows()
}

func (a *app) applyHistoryQuickFilter() {
	a.filterTarget = sectionHistory
	a.applyCommitFilter()
}

func historyQuickButton(label, tooltip func() string, active func() bool) ui.Element {
	on := liveBool(active)
	button := navButton("").Label(live(label)).Tooltip(live(tooltip)).Checked(on)
	button.Children(func() {
		ui.Text(live(label)).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
	})
	button.Style(s.Padding(0, 6), s.MinWidth(36), s.Height(26), s.Shrink(1), s.Align(s.Center), s.Justify(s.Center),
		restyled(func(t *ui.Theme) s.Attr {
			if on() {
				return s.Of(s.Background(t.Accent.Alpha(0.14)), s.BorderWidth(1),
					s.BorderColor(t.Accent.Alpha(0.55)), s.TextColor(t.Accent), s.Radius(t.Radius))
			}
			return s.Of(s.BorderWidth(1), s.BorderColor(t.Border.Alpha(0.75)), s.Radius(t.Radius),
				s.Hover(s.Background(t.SurfaceHover)))
		}))
	return button
}

// historyTraceHash is the commit History's graph highlights. Unlike the Graph
// page, History owns its trace in historyFilter so highlighting here never
// changes the Graph's own selection.
func (a *app) historyTraceHash() string {
	trace := &a.historyFilter.trace
	if trace.follow {
		if commit, ok := a.selectedVisibleCommit(); ok {
			return commit.Hash
		}
		return ""
	}
	return trace.hash
}

func (a *app) historyHighlightButton() ui.Element {
	button := historyQuickButton(
		func() string { return tr("Highlight commit") },
		func() string {
			if hash := a.historyTraceHash(); hash != "" {
				return tr("Stop highlighting") + " · " + hash[:min(len(hash), 8)]
			}
			return tr("Highlight commits on the graph")
		},
		func() bool { return a.historyTraceHash() != "" },
	)
	button.PopoverMenuButton(safeEvent(a.historyHighlightMenu))
	keepStopArrows(button)
	return button
}

func (a *app) historyHighlightMenu(m *ui.Menu) {
	commit, ok := a.selectedVisibleCommit()
	current := a.historyTraceHash()
	if ok {
		label := tr("Highlight selected commit")
		if current == commit.Hash {
			label = tr("Stop highlighting")
		}
		m.Item(label).OnClick(handler(func() {
			if a.historyTraceHash() == commit.Hash {
				a.historyFilter.trace = graphTraceState{}
			} else {
				a.historyFilter.trace.follow = false
				a.historyFilter.trace.hash = commit.Hash
			}
			redraw()
		}))
	}
	m.Item(tr("Follow selected commit")).Radio(a.historyFilter.trace.follow).
		OnClick(handler(func() {
			a.historyFilter.trace.follow = !a.historyFilter.trace.follow
			if a.historyFilter.trace.follow {
				a.historyFilter.trace.hash = ""
			}
			redraw()
		}))
	if current != "" && (!ok || current != commit.Hash) {
		m.Item(tr("Stop highlighting")).OnClick(handler(func() {
			a.historyFilter.trace = graphTraceState{}
			redraw()
		}))
	}
}

func (a *app) historySortButton() ui.Element {
	button := historyQuickButton(
		func() string { return tr("Sort") },
		func() string {
			if a.historyFilter.order == repository.CommitOrderTopological {
				return tr("Topological order")
			}
			if a.historyFilter.order == repository.CommitOrderDate {
				return tr("Date order")
			}
			return tr("Sort history")
		},
		func() bool { return a.historyFilter.order != 0 },
	)
	button.PopoverMenuButton(safeEvent(a.historySortMenu))
	keepStopArrows(button)
	return button
}

func (a *app) historySortMenu(m *ui.Menu) {
	m.Item(tr("Date order")).Radio(a.historyFilter.order == repository.CommitOrderDate).
		Tooltip(tr("Show newer commits first, keeping parents below their children")).
		OnClick(handler(func() { a.setHistoryOrder(repository.CommitOrderDate) }))
	m.Item(tr("Topological order")).Radio(a.historyFilter.order == repository.CommitOrderTopological).
		Tooltip(tr("Keep commits on the same branch together")).
		OnClick(handler(func() { a.setHistoryOrder(repository.CommitOrderTopological) }))
}

func (a *app) setHistoryOrder(order repository.CommitOrder) {
	query := &a.historyFilter
	if query.order == order {
		return
	}
	selectedHash := commitHashAt(a.visibleCommits(), a.selectedCommit)
	query.order = order
	a.resetHistoryFilePreview()
	query.limit = max(query.limit, repository.SnapshotCommitLimit)
	query.more = false
	a.runCommitFilterMode(sectionHistory, selectedHash, false)
}
