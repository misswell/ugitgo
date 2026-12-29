package app

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

type professionalMoreReturn struct {
	view      int
	filter    string
	selection recentHistoryKey
}

// Only the active pages survive closing the manager. Credentials, paths,
// aliases and clone drafts belong to the open form and are never copied.
type professionalManagerLocation struct {
	section, open, clone int
}

func (a *app) resumeProfessionalManager(home *professionalHomeState) {
	loc := professionalManagerLocation{section: professionalManagerOpen}
	if a.managerLocation != nil {
		loc = *a.managerLocation
	}
	switch loc.section {
	case professionalManagerOpen:
		a.openProfessionalManager(home, professionalManagerOpen)
		a.selectProfessionalOpenView(home, loc.open)
	case professionalManagerClone:
		// Reopening a URL form must not query a hosted account. The normal
		// tab switch also falls back to Git if GitHub has been disabled.
		a.openProfessionalCloneURLManager(home)
		if loc.clone != professionalCloneGit {
			a.selectProfessionalCloneTab(home, loc.clone)
		}
	case professionalManagerNew:
		a.openProfessionalManager(home, professionalManagerNew)
	}
}

func (a *app) openProfessionalMore(home *professionalHomeState) {
	back := &professionalMoreReturn{view: home.recentView.Peek(), filter: a.recentFilter}
	if i := a.selectedRecent; i >= 0 && i < len(a.recentRepositories) {
		repo := a.recentRepositories[i]
		back.selection = recentKey(repo.Path, repo.EditorOnly)
	}
	home.moreReturn = back
	a.openProfessionalManager(home, professionalManagerOpen)
	if back.view == professionalRecentFavorites {
		a.selectProfessionalOpenView(home, professionalOpenFavorites)
	}
}

func (a *app) professionalSearchKeys(home *professionalHomeState, input *ui.TextInputElement) {
	input.OnKey(safeEventBool(func(e ui.KeyEvent) bool {
		if e.Mods != 0 || e.Key != ui.KeyUp && e.Key != ui.KeyDown ||
			!home.managerOpen.Peek() && a.settings.HomeRecentHidden {
			return false
		}
		if len(a.professionalRecentOrder(home)) == 0 {
			return false
		}
		delta := 1
		if e.Key == ui.KeyUp {
			delta = -1
		}
		a.moveRecentSelection(home, delta)
		redraw()
		return true
	}))
}

func (a *app) professionalListKeys(home *professionalHomeState, el ui.Element, item professionalRecentItem) {
	home.listStops[item.key] = el
	ui.OnCleanup(func() {
		if home.listStops[item.key] == el {
			delete(home.listStops, item.key)
		}
	})
	el.OnKey(safeEventBool(func(e ui.KeyEvent) bool {
		if !el.Focused() || e.Mods != 0 {
			return false
		}
		switch e.Key {
		case ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown:
		case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown:
			if home.recentView.Peek() != professionalRecentGroups || e.Key == ui.KeyRight && item.kind == professionalRecentRow {
				return false
			}
		default:
			return false
		}
		items := a.professionalRecentItems(home)
		i := slices.IndexFunc(items, func(it professionalRecentItem) bool { return it.key == item.key })
		if i < 0 {
			return false
		}
		page := max(1, int(a.homeListRect.H/professionalManagerRowHeight))
		if !home.managerOpen.Peek() {
			page = professionalHomePageRows
		}
		switch e.Key {
		case ui.KeyHome:
			i = 0
		case ui.KeyEnd:
			i = len(items) - 1
		case ui.KeyPageUp:
			i -= page
		case ui.KeyPageDown:
			i += page
		case ui.KeyUp:
			if i == 0 {
				home.managerSearch.Focus()
				return true
			}
			i--
		case ui.KeyDown:
			i++
		case ui.KeyLeft, ui.KeyRight:
			if item.kind == professionalRecentHeader {
				closed := home.folded(item.group, a.recentFilter)
				if closed || e.Key == ui.KeyLeft {
					home.setFolded(item.group, a.recentFilter, e.Key == ui.KeyLeft)
					a.syncProfessionalRecent(home)
					redraw()
					return true
				}
				i++
			} else {
				for i > 0 && items[i].kind != professionalRecentHeader {
					i--
				}
			}
		}
		next := items[min(len(items)-1, max(0, i))]
		target := home.listStops[next.key]
		if !target.Valid() {
			return false
		}
		if next.kind == professionalRecentRow {
			a.selectedRecent = a.recentIndex(next.key)
			a.homeRowStop = target
		}
		a.revealRecent = false
		target.Focus()
		target.ScrollIntoView(ui.ScrollIntoViewOptions{})
		redraw()
		return true
	}))
}
