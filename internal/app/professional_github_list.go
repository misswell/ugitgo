package app

import (
	"maps"
	"slices"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const professionalGitHubRowHeight = 28

type professionalGitHubListRow struct {
	item              forge.HostedRepository
	title             string
	nested, collapsed bool
}

type professionalGitHubListData struct {
	keys, owners []string
	rows         map[string]professionalGitHubListRow
}

// Keep the API order within each owner and order owners by their first result.
// A group key ends in a slash, which a GitHub repository name never does.
func professionalGitHubRows(picker *clonePickerState, folded map[string]bool) *professionalGitHubListData {
	items := picker.matching()
	data := &professionalGitHubListData{rows: make(map[string]professionalGitHubListRow, len(items))}
	groups := make(map[string][]string)
	names := make(map[string]int)
	for _, item := range items {
		if _, duplicate := data.rows[item.FullName]; duplicate || item.FullName == "" {
			continue
		}
		owner, name, ok := strings.Cut(item.FullName, "/")
		if !ok {
			owner, name = "", item.FullName
		}
		if _, seen := groups[owner]; !seen {
			data.owners = append(data.owners, owner)
		}
		groups[owner] = append(groups[owner], item.FullName)
		names[strings.ToLower(name)]++
		data.rows[item.FullName] = professionalGitHubListRow{item: item, title: name}
		data.keys = append(data.keys, item.FullName)
	}
	if len(data.owners) < 2 || strings.TrimSpace(picker.query) != "" {
		data.owners = nil
		for key, row := range data.rows {
			if names[strings.ToLower(row.title)] > 1 {
				row.title = key
				data.rows[key] = row
			}
		}
		return data
	}
	data.keys = data.keys[:0]
	for _, owner := range data.owners {
		key := owner + "/"
		data.keys = append(data.keys, key)
		data.rows[key] = professionalGitHubListRow{title: owner, collapsed: folded[owner]}
		if folded[owner] {
			for _, name := range groups[owner] {
				delete(data.rows, name)
			}
			continue
		}
		for _, name := range groups[owner] {
			row := data.rows[name]
			row.nested = true
			data.rows[name] = row
			data.keys = append(data.keys, name)
		}
	}
	return data
}

func (a *app) professionalGitHubList(selected func() string, choose func(forge.HostedRepository), refresh, loadMore func()) {
	picker := &a.clonePicker
	// A new identity gets its own disclosure state and keyboard cursor.
	ui.DynamicOn(live(func() string { return picker.source }), func(source string) {
		query := bind(&picker.query)
		cursor := ui.NewSignal("")
		folded := ui.NewSignalFunc(map[string]bool{}, func(a, b map[string]bool) bool { return maps.Equal(a, b) })
		items := ui.NewMemoFunc(live(func() []forge.HostedRepository { return picker.items }), slices.Equal[[]forge.HostedRepository])
		data := ui.NewMemo(func() *professionalGitHubListData {
			filter := clonePickerState{items: items.Get(), query: query.Get()}
			return professionalGitHubRows(&filter, folded.Get())
		})
		activate := func(key string) {
			row, ok := data.Peek().rows[key]
			if !ok || source != picker.source {
				return
			}
			cursor.Set(key)
			if row.item.FullName != "" {
				if choose != nil {
					choose(row.item)
				}
				return
			}
			next := maps.Clone(folded.Peek())
			if row.collapsed {
				delete(next, row.title)
			} else {
				next[row.title] = true
			}
			folded.Set(next)
		}
		ui.Row().Style(s.Width(s.Fill), s.MaxWidth(740), s.MinWidth(0), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
			recordGroup(ui.Column()).Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.MinHeight(0), s.Gap(12)).Children(func() {
				field := searchField(query).Placeholder(tr("Search"))
				recordedInput(field.Element).Label(tr("Search repositories")).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(28), s.NoShrink(true))
				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Padding(5, 10),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border), cornerRadius(4)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0)).Children(func() {
						professionalGitHubResults(picker, field, data, query, cursor, selected, activate)
					})
					if loadMore != nil {
						ui.Show(live(func() bool { return picker.more && !picker.loading }), func() {
							navButton(tr("Load more repositories")).Style(s.Height(28), s.NoShrink(true)).OnClick(handler(loadMore))
						})
					}
				})
			})
			recordGroup(ui.Column()).Style(s.Width(46), s.Height(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Start), s.Gap(8)).Children(func() {
				ui.DynamicOn(live(func() bool { return picker.loading }), func(loading bool) {
					if loading {
						ui.Box().Style(s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Spinner().Label(tr("Reading repositories…"))
						})
						return
					}
					professionalGitHubTool(tr("Refresh repositories"), refreshIcon, refresh)
				})
				ui.Show(func() bool { return len(data.Get().owners) > 0 }, func() {
					ui.Column().Style(s.Gap(4)).Children(func() {
						professionalGitHubTool(tr("Expand all groups"), chevronDownIcon, func() {
							folded.Set(map[string]bool{})
						})
						professionalGitHubTool(tr("Collapse all groups"), chevronUpIcon, func() {
							next := make(map[string]bool)
							for _, owner := range data.Peek().owners {
								next[owner] = true
							}
							cursor.Set("")
							folded.Set(next)
						})
					})
				})
			})
		})
	})
}

func professionalGitHubResults(picker *clonePickerState, field *ui.TextInputElement, data *ui.Memo[*professionalGitHubListData],
	query, cursor *ui.Signal[string], selected func() string, activate func(string)) {
	list := ui.List(func() []string { return data.Get().keys }, func(key string) string { return key }, func(key string, _ ui.ListRow) {
		// A partial page can add a second owner or a duplicate name.
		// Keep the stable key and update only the affected visible rows.
		ui.DynamicOn(func() professionalGitHubListRow { return data.Get().rows[key] }, func(row professionalGitHubListRow) {
			if row.title != "" {
				row.button(key, selected, cursor, func() { activate(key) })
			}
		})
	})
	list.RowHeight(professionalGitHubRowHeight)
	list.RowLabel(func(key string) string { return data.Get().rows[key].title })
	list.RowStyle(s.Padding(0))
	list.Label(tr("Repositories")).Style(s.Width(s.Fill), s.MinWidth(0), s.Grow(1), s.MinHeight(0), s.Padding(0), s.Gap(0))
	list.Select(cursor)
	list.RowHighlighted(func(string) bool { return false })
	list.OnActivate(safeEvent(func(key string) { handler(func() { activate(key) })() }))
	ui.Watch(query.Get, func(_, _ string) {
		cursor.Set("")
		list.ScrollTo(0, s.Start)
	})
	// Watch also runs on mount. Restore the selected row after the query
	// watcher clears the keyboard cursor on a retry or a fresh list.
	if selected != nil {
		ui.Watch(live(selected), func(name, _ string) { cursor.Set(name) })
	}
	field.OnKey(safeEventBool(func(event ui.KeyEvent) bool {
		if event.Mods != 0 || event.Key != ui.KeyUp && event.Key != ui.KeyDown {
			return false
		}
		keys := data.Peek().keys
		if len(keys) == 0 {
			return false
		}
		index := slices.Index(keys, cursor.Peek())
		if event.Key == ui.KeyDown {
			index = min(index+1, len(keys)-1)
		} else if index < 0 {
			index = len(keys) - 1
		} else {
			index = max(0, index-1)
		}
		cursor.Set(keys[index])
		list.ScrollTo(index, 0)
		return true
	}))
	field.OnSubmit(handler(func() {
		keys := data.Peek().keys
		if key := cursor.Peek(); slices.Contains(keys, key) {
			activate(key)
		} else if len(keys) == 1 {
			activate(keys[0])
		}
	}))
	ui.Show(func() bool { return len(data.Get().keys) == 0 }, func() {
		ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
			s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(live(func() string {
				if picker.loading {
					return tr("Reading repositories…")
				}
				if len(picker.items) == 0 {
					return tr("This account has no repositories")
				}
				return tr("No matching repositories")
			})).Style(s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
		})
	})
}

func professionalGitHubTool(label string, icon *ui.SVG, run func()) {
	navButtonBase().Label(label).Tooltip(label).Disabled(run == nil).OnClick(handler(run)).
		Style(s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center), s.Padding(0),
			cornerRadius(4), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
		ui.Icon(icon).Style(s.FontSize(16))
	})
}

func (row professionalGitHubListRow) button(key string, selected func() string, cursor *ui.Signal[string], run func()) {
	label, icon, padding := trf("Choose %s", key), gitIcon, float32(5)
	if row.item.FullName == "" {
		label, icon = trf("Collapse %s", row.title), chevronDownIcon
		if row.collapsed {
			label, icon = trf("Expand %s", row.title), chevronRightIcon
		}
	} else {
		if row.item.Private {
			icon = lockIcon
		}
		if row.nested {
			padding += 18
		}
	}
	chosen := func() bool { return row.item.FullName != "" && selected != nil && selected() == key }
	button := navButtonBase().Label(label).Tooltip(label).OnClick(handler(run))
	if row.item.FullName != "" {
		button.Checked(liveBool(chosen))
	} else {
		button.Expanded(!row.collapsed)
	}
	button.Style(s.Width(s.Fill), s.MinWidth(0), s.Height(professionalGitHubRowHeight),
		s.Padding(0, 5, 0, padding), s.Align(s.Center), s.Justify(s.Start), s.Gap(6), cornerRadius(3),
		restyled(func(t *ui.Theme) s.Attr {
			if chosen() {
				fill := s.Background(s.Hex("#383838"))
				return s.Of(fill, s.TextColor(s.Hex("#f4f4f4")), s.Hover(fill))
			}
			if cursor.Get() == key {
				return s.Background(t.SurfaceHover)
			}
			return s.Of(s.Background(s.Transparent), s.Hover(s.Background(t.SurfaceHover)))
		})).Children(func() {
		ui.Icon(icon).Style(s.FontSize(14), s.NoShrink(true))
		ui.Text(row.title).Style(s.FontSize(13), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
	})
}
