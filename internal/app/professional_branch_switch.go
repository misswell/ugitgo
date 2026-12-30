package app

import (
	"strings"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type professionalBranchSwitchState struct {
	open                    bool
	query                   string
	status                  string
	remote                  string
	panelWidth, panelHeight float32
	selected                string
	search                  ui.Element
	scroll                  *ui.ScrollState
	restore                 focusRestoreTarget
	doubleClickSwitch       bool
	drawerHistory           *professionalBranchHistoryRead
}

type professionalBranchSwitchItem struct {
	Branch       repository.Branch
	TipUnix      int64
	Current      bool
	Elsewhere    bool
	WorktreePath string
}

func (a *app) professionalBranchSwitchHead() string {
	for _, branch := range a.snapshot.Branches {
		if branch.Head && !branch.DetachedHead && branch.Name != "" {
			return branch.Name
		}
	}
	if a.snapshot.Head == "" && a.snapshot.Branch != "" && a.snapshot.Branch != "(no branch)" {
		return a.snapshot.Branch
	}
	return ""
}

func (a *app) professionalBranchSwitchItems() []professionalBranchSwitchItem {
	query := strings.ToLower(strings.TrimSpace(a.professionalBranchSwitch.query))
	head := a.professionalBranchSwitchHead()
	filter := branchListFilter{Status: a.professionalBranchSwitch.status}
	items := make([]professionalBranchSwitchItem, 0, len(a.snapshot.Branches))
	for _, branch := range a.snapshot.Branches {
		if branch.Name == "" || branch.DetachedHead {
			continue
		}
		if (query != "" && !professionalBranchSwitchMatches(branch, query)) || (filter.active() && !filter.matchesLocal(branch, a.branchTips)) ||
			(a.professionalBranchSwitch.remote != "" && branch.UpstreamRemote != a.professionalBranchSwitch.remote) {
			continue
		}
		item := professionalBranchSwitchItem{
			Branch:    branch,
			Current:   branch.Name == head,
			Elsewhere: a.professionalBranchCheckedOutElsewhere(branch.Name),
		}
		if tip, ok := a.branchTips[branch.Name]; ok && a.branchTipsSeq == a.snapshotSeq {
			item.TipUnix = tip.Unix
		}
		// A filtered history need not start at HEAD. Only use a commit
		// already in memory when its identity is known.
		if item.TipUnix <= 0 && branch.Name == head && a.snapshot.HeadHash != "" {
			for _, commit := range a.snapshot.Commits {
				if commit.Hash == a.snapshot.HeadHash {
					item.TipUnix = commit.UnixTimestamp
					break
				}
			}
		}
		if item.Elsewhere {
			if worktree, ok := a.branchWorktree(branch.Name); ok {
				item.WorktreePath = worktree.Path
			}
		}
		items = append(items, item)
	}
	switch a.branchSortKey() {
	case branchSortName:
		sortByKey(items, func(item professionalBranchSwitchItem) string { return strings.ToLower(item.Branch.Name) })
	case branchSortRecent:
		sortByNumberDescending(items, func(item professionalBranchSwitchItem) int64 { return item.TipUnix })
	}
	return items
}

func professionalBranchSwitchMatches(branch repository.Branch, query string) bool {
	label := strings.Join([]string{
		branch.Name,
		branch.DisplayName,
		branch.Subject,
		branch.UpstreamRemote,
		branch.UpstreamBranch,
	}, "\x00")
	return strings.Contains(strings.ToLower(label), query)
}

func (a *app) ensureProfessionalBranchSwitchSelection(preferHead bool) bool {
	state := &a.professionalBranchSwitch
	items := a.professionalBranchSwitchItems()
	if len(items) == 0 {
		changed := state.selected != ""
		state.selected = ""
		return changed
	}
	for _, item := range items {
		if item.Branch.Name == state.selected {
			return false
		}
	}
	selected := items[0].Branch.Name
	if preferHead {
		if head := a.professionalBranchSwitchHead(); head != "" {
			for _, item := range items {
				if item.Branch.Name == head {
					selected = head
					break
				}
			}
		}
	}
	changed := state.selected != selected
	state.selected = selected
	return changed
}

func (a *app) openProfessionalBranchSwitch() {
	if a == nil {
		return
	}
	if a.professionalBranchSwitch.open {
		if a.professionalBranchSwitch.search.Valid() {
			a.professionalBranchSwitch.search.Focus()
		}
		return
	}
	if a.state != stateReady || a.modalOpen() ||
		(a.shellOverlayOpen != nil && a.shellOverlayOpen()) {
		return
	}
	a.cancelProfessionalBranchHistory()
	preference := a.settings.BranchSwitchDoubleClick
	width, height := a.professionalBranchSwitch.panelWidth, a.professionalBranchSwitch.panelHeight
	if width <= 0 {
		width = a.settings.BranchSwitchWidth
	}
	if height <= 0 {
		height = a.settings.BranchSwitchHeight
	}
	pane := ""
	if a.keyWindow != nil {
		pane = a.focusedKeyboardPane()
	} else {
		pane = a.keyboardLastPane
	}
	a.professionalBranchSwitch = professionalBranchSwitchState{
		open:              true,
		restore:           focusRestoreTarget{app: a, pane: pane},
		doubleClickSwitch: preference,
		panelWidth:        width, panelHeight: height,
	}
	a.ensureProfessionalBranchSwitchSelection(true)
	a.requestBranchTips(false)
	redraw()
}

func (a *app) closeProfessionalBranchSwitch(restore bool) {
	if a == nil || !a.professionalBranchSwitch.open {
		return
	}
	state := &a.professionalBranchSwitch
	target := state.restore
	state.open = false
	state.query = ""
	state.selected = ""
	state.search = ui.Element{}
	state.scroll = nil
	state.restore = focusRestoreTarget{}
	if restore && target.app == a && target.pane != "" && !a.modalOpen() {
		a.keyboardFocus = target.pane
	}
	redraw()
}

func (a *app) setProfessionalBranchSwitchQuery(query string) {
	state := &a.professionalBranchSwitch
	state.query = query
	state.selected = ""
	a.ensureProfessionalBranchSwitchSelection(true)
}

func (a *app) moveProfessionalBranchSwitch(delta int) {
	a.ensureProfessionalBranchSwitchSelection(false)
	items := a.professionalBranchSwitchItems()
	if len(items) == 0 {
		return
	}
	at := 0
	for i, item := range items {
		if item.Branch.Name == a.professionalBranchSwitch.selected {
			at = i
			break
		}
	}
	at = (at + delta + len(items)) % len(items)
	a.professionalBranchSwitch.selected = items[at].Branch.Name
	redraw()
}

func (a *app) selectProfessionalBranchSwitch(name string) {
	for _, item := range a.professionalBranchSwitchItems() {
		if item.Branch.Name == name {
			if a.professionalBranchSwitch.selected != name {
				a.professionalBranchSwitch.selected = name
				redraw()
			}
			return
		}
	}
}

func (a *app) activateSelectedProfessionalBranchSwitch() {
	a.activateProfessionalBranchSwitch(a.professionalBranchSwitch.selected)
}

func (a *app) activateProfessionalBranchSwitch(name string) {
	if name == "" || a.actionBusy || !a.canMutateGitWorkspace() {
		return
	}
	var branch repository.Branch
	found := false
	for _, item := range a.professionalBranchSwitchItems() {
		if item.Branch.Name == name {
			branch, found = item.Branch, true
			break
		}
	}
	if !found || branch.Head || branch.Name == a.professionalBranchSwitchHead() || branch.DetachedHead ||
		a.professionalBranchCheckedOutElsewhere(branch.Name) {
		return
	}
	a.closeProfessionalBranchSwitch(true)
	a.checkoutBranch(branch.Name)
}

func (a *app) confirmProfessionalBranchSwitchMerge(branch repository.Branch) {
	if a.confirm != nil {
		return
	}
	if branch.Head || branch.DetachedHead || a.actionBusy || !a.canMutateGitWorkspace() {
		return
	}
	a.confirmMergeBranch(branch)
	if a.confirm == nil {
		return
	}
	run := a.confirm.run
	a.confirm.run = func() {
		if run != nil {
			run()
		}
		a.closeProfessionalBranchSwitch(true)
	}
}

// A branch checked out in another worktree can still be a merge source.
func (a *app) professionalBranchSwitchMergeSource() (repository.Branch, bool) {
	head := a.professionalBranchSwitchHead()
	if head == "" || a.actionBusy || !a.canMutateGitWorkspace() {
		return repository.Branch{}, false
	}
	for _, item := range a.professionalBranchSwitchItems() {
		branch := item.Branch
		if branch.Name == a.professionalBranchSwitch.selected && branch.Name != head && !branch.Head && !branch.DetachedHead {
			return branch, true
		}
	}
	return repository.Branch{}, false
}

func (a *app) professionalBranchSwitchModal() {
	// The professional header owns the anchored layer.
}

func (a *app) professionalBranchSwitchAnchor(anchor ui.Element) {
	ui.Show(live(func() bool { return a.professionalBranchSwitch.open }), func() {
		ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: branchSwitchOffset}, a.professionalBranchSwitchDialog)
	})
}

const (
	branchSwitchRowHeight = 30
	branchSwitchOffset    = 8
)

// Compact windows leave additional space above the status bar. A manually
// resized panel is still limited to the available height.
func (a *app) professionalBranchPanelSize() s.Attr {
	trackUI()
	size := ui.Current().Size().Get()
	// Both buttons are centered in the toolbar above its 1 DIP bottom rule.
	header, button, width := professionalHeaderHeight, professionalNavButtonHeight, float32(666)
	compact := size.Width < professionalHeaderWideMinWidth
	if compact {
		header, button, width = 41, 28, 352
	}
	top := (header-1+button)/2 + branchSwitchOffset
	if a.openUtilityTab != nil {
		top += titleBarHeight
	}
	height := size.Height - top - professionalStatusBarHeight - 5
	if compact {
		// One DIP belongs to the compact header rule; include it in the
		// requested 17 DIP of additional bottom clearance.
		height -= 16
	}
	state := &a.professionalBranchSwitch
	if state.panelWidth > 0 {
		width = min(state.panelWidth, size.Width*0.94)
	}
	if state.panelHeight > 0 {
		height = min(height, state.panelHeight)
	}
	return s.Of(s.Width(width), s.Height(max(180, height)))
}

func (a *app) professionalBranchSwitchDialog(panel ui.Element) {
	window := ui.Current()
	panel.OverlayShortcut(0, ui.KeyUp, handler(func() { a.moveProfessionalBranchSwitch(-1) }))
	panel.OverlayShortcut(0, ui.KeyDown, handler(func() { a.moveProfessionalBranchSwitch(1) }))
	panel.OverlayShortcut(0, ui.KeyEnter, handler(a.activateSelectedProfessionalBranchSwitch))
	panel.OverlayShortcut(0, ui.KeyEscape, handler(func() { a.closeProfessionalBranchSwitch(true) }))
	type tipState struct {
		snapshot uint64
		loading  bool
	}
	ui.Watch(live(func() tipState {
		return tipState{a.snapshotSeq, a.branchTipsLoading}
	}), func(now, previous tipState) {
		if !a.professionalBranchSwitch.open {
			return
		}
		// A refresh can land while the previous snapshot's read is in
		// flight. Retry once it finishes, without looping on a failed read.
		if !now.loading && (now.snapshot != previous.snapshot || previous.loading && a.branchTipsError == "") {
			a.requestBranchTips(false)
		}
		if a.ensureProfessionalBranchSwitchSelection(true) {
			redraw()
		}
	})
	panel.Role(ui.RoleDialog).Label(tr("Switch branch")).
		Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Dynamic(a.professionalBranchPanelSize),
			s.MaxWidth(s.Percent(94)), s.Background(s.Palette.Background), s.Radius(0),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	panel.OnPressOutside(handler(func() {
		// Context menus opened at a point are separate layers. A press on
		// their item must not tear down the switcher before its action runs.
		if a.confirm == nil && !window.PopoverMenuOpen() {
			a.closeProfessionalBranchSwitch(true)
		}
	}))
	panel.Children(func() {
		muted := s.TextColor(s.Palette.TextMuted)
		ui.Row().Style(s.Padding(10, 10, 13, 10), s.Align(s.Center), s.Gap(13), s.NoShrink(true)).Children(func() {
			a.professionalBranchSwitchSearch()
			a.professionalBranchSwitchTools()
		})
		ui.Row().Style(s.Height(30), s.Padding(0, 10), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.Text(tr("Local branches")).Style(muted, s.FontWeight(s.Bold), smallText(1), s.LineHeight(1.5))
		})
		items := func() []professionalBranchSwitchItem {
			trackUI()
			return a.professionalBranchSwitchItems()
		}
		empty := func() bool { return len(items()) == 0 }
		ui.Show(live(empty), func() {
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center),
				s.Gap(8), s.Padding(24)).Children(func() {
				ui.Icon(searchIcon).Style(s.FontSize(25), s.TextColor(s.Palette.TextMuted))
				ui.Text(tr("No branches match")).Style(s.FontWeight(s.Bold))
			})
		}, func() {
			ui.ScrollView().TrackScroll(lazyScroll(&a.professionalBranchSwitch.scroll)).
				Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Role(ui.RoleListBox).Label(tr("Local branches")).
					Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
					// Tip reads can finish after the popover opens. Rebuild the
					// affected row when its timestamp or checkout state changes.
					type rowKey struct {
						name, worktree string
						tip            int64
						current, away  bool
					}
					ui.For(items, func(item professionalBranchSwitchItem) rowKey {
						return rowKey{item.Branch.Name, item.WorktreePath, item.TipUnix,
							item.Current, item.Elsewhere}
					}, a.professionalBranchSwitchRow)
				})
			})
		})
		ui.Divider()
		ui.Row().Style(s.Padding(10), s.NoShrink(true)).Children(func() {
			a.professionalBranchSwitchMergeButton()
		})
		a.professionalBranchSwitchResize(panel)
	})
}

func (a *app) professionalBranchSwitchSearch() {
	input := textInput(bindFunc(
		func() string { return a.professionalBranchSwitch.query },
		a.setProfessionalBranchSwitchQuery,
	)).Placeholder(tr("Filter branches")).Search()
	input.OnSubmit(handler(a.activateSelectedProfessionalBranchSwitch))
	field := recordedField(input.Element).Style(s.Height(25), s.MinHeight(0), s.MaxHeight(25), s.MinWidth(0), s.Grow(1), s.Basis(0), smallText(1), s.Padding(0, 24, 0, 8)).Label(tr("Search branches")).
		AutoFocus().Ref(&a.professionalBranchSwitch.search)
	field.OnKey(safeEventBool(func(event ui.KeyEvent) bool {
		if event.Mods != 0 {
			return false
		}
		switch event.Key {
		case ui.KeyEscape:
			a.closeProfessionalBranchSwitch(true)
		case ui.KeyUp:
			a.moveProfessionalBranchSwitch(-1)
		case ui.KeyDown:
			a.moveProfessionalBranchSwitch(1)
		default:
			return false
		}
		return true
	}))
}

func (a *app) professionalBranchSwitchMergeButton() {
	merge := navButtonBase().Label(tr("Merge into current"))
	merge.Style(s.Width(s.Fill), s.Height(25), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Align(s.Center), s.Justify(s.Center), s.Padding(0, 8),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
	merge.Disabled(liveBool(func() bool { _, ok := a.professionalBranchSwitchMergeSource(); return !ok }))
	merge.Tooltip(live(func() string {
		if branch, ok := a.professionalBranchSwitchMergeSource(); ok {
			return trf("Merge %s into %s?", branchDisplay(branch), a.professionalBranchSwitchHead())
		}
		return tr("Select a branch")
	}))
	merge.OnClick(handler(func() {
		if branch, ok := a.professionalBranchSwitchMergeSource(); ok {
			a.confirmProfessionalBranchSwitchMerge(branch)
		}
	}))
	merge.Children(func() {
		ui.Text(live(func() string {
			head := a.professionalBranchSwitchHead()
			if _, ok := a.professionalBranchSwitchMergeSource(); !ok {
				if head != "" {
					return trf("Select a branch to merge into %s", head)
				}
				return tr("Select a branch")
			}
			return trf("Merge selected branch into %s", head)
		})).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextAlign(s.Center), smallText(1))
	})
}

func (a *app) professionalBranchSwitchRow(item professionalBranchSwitchItem) {
	branch := item.Branch
	display := branchDisplay(branch)
	current := item.Current
	selected := liveBool(func() bool { return a.professionalBranchSwitch.selected == branch.Name })
	unavailable := current || item.Elsewhere
	tip := trf("Switch to %s", display)
	if current {
		tip = tr("Current branch")
	} else if item.Elsewhere {
		tip = trf("%s is checked out in another worktree", display)
		if item.WorktreePath != "" {
			tip += "\n" + trf("Open it there to change it: %s", item.WorktreePath)
		}
	}
	services := currentServices()
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6), s.NoShrink(true))
	row.PopoverMenu(safeEvent(func(m *ui.Menu) { a.professionalLocalBranchMenu(m, branch, services) }))
	row.Children(func() {
		main := navButtonBase().Role(ui.RoleOption).Label(display).Tooltip(tip).
			AccessSelected(selected).Checked(liveBool(func() bool { return current }))
		main.Style(s.Direction(s.Horizontal), s.Grow(1), s.MinWidth(0), s.Height(branchSwitchRowHeight),
			s.Align(s.Center), s.Gap(5), s.Padding(0, 40, 0, 10), s.Radius(0),
			s.When(current, s.Disabled(s.Opacity(1))),
			s.Dynamic(func() s.Attr {
				if selected() {
					return s.Background(s.Palette.SurfaceHover)
				}
				return s.Hover(s.Background(s.Palette.SurfaceHover))
			}))
		if unavailable {
			main.Disabled(true)
		} else {
			main.Disabled(liveBool(func() bool { return a.actionBusy || !a.canMutateGitWorkspace() }))
			main.OnClick(handler(func() {
				a.selectProfessionalBranchSwitch(branch.Name)
				if !a.professionalBranchSwitch.doubleClickSwitch {
					a.activateProfessionalBranchSwitch(branch.Name)
				}
			}))
			main.OnPointer(safeEvent(onDoubleClick(func() {
				if a.professionalBranchSwitch.doubleClickSwitch {
					a.selectProfessionalBranchSwitch(branch.Name)
					a.activateProfessionalBranchSwitch(branch.Name)
				}
			})))
		}
		ui.Watch(selected, func(chosen, _ bool) {
			if chosen {
				main.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		})
		main.Children(func() {
			ui.Box().Style(s.Width(15), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				if current {
					ui.Icon(menuCheckIcon).Label(tr("Current branch")).
						Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
					return
				}
				ui.Icon(branchIcon).Style(s.FontSize(14), s.Dynamic(func() s.Attr {
					if selected() {
						return s.TextColor(s.Palette.Accent)
					}
					return s.TextColor(s.Palette.TextMuted)
				}))
			})
			ui.Text(display).Style(s.Grow(1), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), smallText(1), s.LineHeight(1.5), s.When(current, s.FontWeight(s.Bold)),
				s.Dynamic(func() s.Attr {
					if item.Elsewhere {
						return s.TextColor(s.Palette.TextMuted)
					}
					return s.TextColor(s.Palette.Text)
				}))
			if item.Elsewhere {
				ui.Text(tr("Worktree")).Style(smallText(1), s.TextColor(s.Palette.Warning), s.NoShrink(true))
			}
			if item.TipUnix > 0 {
				ui.Text(relativeTime(time.Unix(item.TipUnix, 0))).
					Style(smallText(2), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			}
		})
	})
}

// The anchored panel remembers a user-adjusted size for the lifetime of the app.
func (a *app) professionalBranchSwitchResize(panel ui.Element) {
	handle := ui.Box().Label(tr("Drag to resize")).Tooltip(tr("Drag to resize"))
	handle.Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0), s.Width(18), s.Height(18), s.ZIndex(3), s.Cursor(s.CursorResizeNWSE), s.Align(s.End), s.Justify(s.End))
	handle.Children(func() { ui.Text("◢").PassThrough(true).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted)) })
	var x, y, width, height float32
	dragging := false
	moved := false
	handle.OnPointer(safeEvent(func(event ui.PointerEvent) {
		switch event.Kind {
		case ui.PointerPress:
			if event.Button != 0 {
				return
			}
			bounds := panel.Bounds()
			x, y, width, height, dragging, moved = event.Window.X, event.Window.Y, bounds.W, bounds.H, true, false
		case ui.PointerMove:
			if dragging && (event.Window.X != x || event.Window.Y != y) {
				moved = true
				a.professionalBranchSwitch.panelWidth = max(280, width+2*(event.Window.X-x))
				a.professionalBranchSwitch.panelHeight = max(180, height+event.Window.Y-y)
				redraw()
			}
		case ui.PointerRelease:
			if dragging && moved {
				a.settings.BranchSwitchWidth = a.professionalBranchSwitch.panelWidth
				a.settings.BranchSwitchHeight = a.professionalBranchSwitch.panelHeight
				a.saveSettings()
			}
			dragging = false
		case ui.PointerCancel:
			dragging = false
		}
	}))
}
