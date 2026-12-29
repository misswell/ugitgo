package app

import (
	"math"
	"runtime"
	"slices"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	proTabFont     = 12
	proTabLeading  = 15
	proTabTrailing = 10
	proTabGap      = 5
	proTabClose    = 20
	proTabPinMin   = 40
	proTabIcon     = 16
)

var (
	scheduledTasksTabIcon = strokedIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M1.5 3h3v3h-3zM8 3.5h6M8 7.5h6M1 10.5l1.6 1.8L5.5 9M8 11.5h6"/></svg>`)
	tableCompareTabIcon   = strokedIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"><path d="M1.5 2h13v12h-13zM1.5 5h13M1.5 9.5h13M6 5v9M10 5v9"/></svg>`)
)

// Leave the close slot in the layout even when its button is hidden. A
// hover or selection must not move a name, another tab or the plus button.
type professionalTabLabel struct {
	title  string
	icon   *ui.SVG
	pinned bool
}

func (t *tab) professionalLabel() professionalTabLabel {
	label := professionalTabLabel{title: t.title(), pinned: t.pinned}
	switch {
	case t.isSettings():
		label.icon = settingsIcon
	case t.isUtility():
		switch t.app.utilityTab.id {
		case "scheduled-tasks":
			label.icon = scheduledTasksTabIcon
		case "table-compare":
			label.icon = tableCompareTabIcon
		}
	case t.isOverview():
		label.icon = overviewIcon
	case t.isWorkbench():
		label.icon = workbenchIcon
	case t.linkedWorktree():
		label.icon = worktreesIcon
	case t.isHome() && t.path() == "":
		if currentLanguage == "zh-Hans" {
			label.title = "新标签页"
		} else if currentLanguage == "zh-Hant" {
			label.title = "新分頁"
		}
	}
	return label
}

func (l professionalTabLabel) width(font string) float32 {
	w := ui.ShapeText(l.title, st.Of(st.Font(font), st.FontSize(proTabFont), st.SingleLine(true)), 0).Width
	leading := float32(proTabLeading)
	if l.icon != nil {
		w += proTabIcon + proTabGap
		leading = proTabTrailing
	}
	w = float32(math.Ceil(float64(w)))
	if l.pinned {
		return max(proTabPinMin, w+2*proTabTrailing)
	}
	return max(tabMinWidth, w+leading+proTabClose+proTabTrailing)
}

func professionalTabInsets(t *tab, width float32) st.Attr {
	left := float32(proTabLeading)
	if t.pinned || t.professionalLabel().icon != nil {
		left = proTabTrailing
	}
	return st.Of(st.Width(width), st.Padding(0, proTabTrailing, 0, left), st.Gap(0))
}

// A long repository keeps its natural width until it alone would exceed
// the viewport. When the row overflows, scroll it instead of shrinking
// every other title or moving the global actions off screen.
func (s *shell) professionalTabStrip(available func() float32) {
	window := ui.Current()
	type layout struct {
		widths             []float32
		viewport, trailing float32
	}
	sizes := ui.NewMemoFunc(func() layout {
		trackUI()
		room := available()
		font := window.Theme().Font
		l := layout{widths: make([]float32, len(s.tabs))}
		var total float32
		for i, t := range s.tabs {
			w := min(room, t.professionalLabel().width(font))
			l.widths[i] = w
			total += w
		}
		l.viewport = min(total, room)
		// The plus centre sits 31px after the last tab and 17px after
		// the clipping edge of a full strip.
		l.trailing = min(float32(14), room-l.viewport)
		return l
	}, func(a, b layout) bool {
		return a.viewport == b.viewport && a.trailing == b.trailing && slices.Equal(a.widths, b.widths)
	})
	scroll := lazyScroll(&s.tabScroll)
	strip := ui.ScrollView().TrackScroll(scroll).ScrollbarStyle(ui.ScrollbarStyle{TrackWidth: 3, ThumbWidth: 2, Flush: true})
	strip.Style(st.Direction(st.Horizontal), st.Overflow(st.ScrollX), st.Height(tabPillHeight), st.Align(st.Center),
		st.AlignSelf(st.End), st.Shrink(1), st.MinWidth(0), st.Dynamic(func() st.Attr {
			l := sizes.Get()
			return st.Of(st.Width(l.viewport), st.Margin(0, l.trailing, 0, 0))
		}))
	strip.OnScroll(safeEventBool(func(e ui.ScrollEvent) bool {
		if e.DX != 0 {
			return false
		}
		x := scroll.X()
		next := max(0, min(scroll.MaxX(), x+e.DY))
		if next == x {
			return false
		}
		scroll.ScrollTo(next, 0)
		return true
	}))
	strip.Children(func() {
		ui.For(func() []*tab { trackUI(); return slices.Clone(s.tabs) }, func(t *tab) *tab { return t }, func(t *tab) {
			s.tabView(t, true, func() float32 {
				trackUI()
				ws := sizes.Get().widths
				if i := s.indexOf(t); i >= 0 && i < len(ws) {
					return ws[i]
				}
				return 0
			})
		})
	})
	// Only chase the current tab when selection or its geometry changes.
	// A wheel gesture alone must never snap the strip back.
	type target struct {
		tab                *tab
		x, width, viewport float32
	}
	ui.Watch(func() target {
		trackUI()
		l := sizes.Get()
		current := target{tab: s.activeTab(), viewport: l.viewport}
		for i, w := range l.widths {
			if i == s.active {
				current.width = w
				break
			}
			current.x += w
		}
		return current
	}, func(to, _ target) {
		if to.tab != nil {
			s.tabHandle(to.tab).ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
	})
}

func (s *shell) professionalTabContent(t *tab, hovered *ui.Signal[bool], canClose func() bool, closeTab func()) {
	active := func() bool { trackUI(); return s.activeTab() == t }
	foreground := restyled(func(theme *ui.Theme) st.Attr {
		if color, ok := t.tabColor(); ok {
			return st.TextColor(accentText(color))
		}
		if active() {
			return st.TextColor(theme.Text)
		}
		return st.TextColor(theme.TextMuted)
	})
	ui.Box().PassThrough(true).Style(st.Position(st.Absolute), st.Left(0), st.Top(8), st.Width(1), st.Height(20),
		restyled(func(theme *ui.Theme) st.Attr {
			i := s.indexOf(t)
			if active() || hovered.Get() || i == s.active+1 {
				return st.Background(st.Transparent)
			}
			return st.Background(theme.Border)
		}))
	ui.DynamicOn(live(t.professionalLabel), func(label professionalTabLabel) {
		if label.icon != nil {
			ui.Icon(label.icon).Style(st.FontSize(proTabIcon), st.Margin(0, proTabGap, 0, 0), st.NoShrink(true), foreground)
		}
		// The macOS system font needs a one-point lift. Linux already
		// centres the glyphs on the row when the line box is centred.
		name := ui.Text(label.title).Style(st.FontSize(proTabFont), st.When(runtime.GOOS == "darwin", st.Margin(0, 0, 2, 0)),
			st.MinWidth(0), st.Grow(1),
			st.SingleLine(true), st.Ellipsis("…"), foreground)
		if label.pinned {
			name.Style(st.TextAlign(st.Center))
			return
		}
		ui.Box().Style(st.Width(proTabClose), st.Height(proTabClose), st.NoShrink(true), st.Align(st.Center), st.Justify(st.Center)).Children(func() {
			ui.Show(func() bool { return (active() || hovered.Get()) && canClose() }, func() {
				button := s.tabCloseButton(t, foreground)
				button.Style(st.Width(proTabClose), st.Height(proTabClose), st.Padding(0))
				onMiddleClick(canClose, closeTab, button)
			})
		})
	})
}
