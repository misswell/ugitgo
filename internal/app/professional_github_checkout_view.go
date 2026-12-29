package app

import (
	"slices"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) gitHubCheckoutPage(home *professionalHomeState, d *gitHubCloneDraft) {
	picker := &a.clonePicker
	a.watchGitHubDestination(d)
	occupied := liveBool(func() bool {
		return !d.remote.Get() && d.occupied != "" && d.occupied == strings.TrimSpace(d.destination.Get())
	})
	size := ui.Current().Size()
	submit := func() { a.submitGitHubClone(home, d) }
	// The reference caps the list at 683 wide plus a 46 point tool strip.
	// On short windows shrink the list first, keeping the form reachable.
	ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(729), s.MinWidth(0), s.NoShrink(true), s.Padding(9, 0, 16, 0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(func() s.Length {
				return s.Px(max(160, min(407, size.Get().Height-390)))
			}), s.NoShrink(true)).Children(func() {
				a.professionalGitHubList(live(func() string { return d.item.FullName }),
					func(item forge.HostedRepository) { a.selectGitHubRepo(d, item) },
					a.loadClonePicker, func() { a.readClonePicker(true) })
			})
			ui.Show(live(func() bool { return picker.err != "" && len(picker.items) > 0 }), func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(live(func() string { return picker.err })).Style(s.Grow(1), s.MinWidth(0), s.TextColor(s.Palette.Danger))
					navButton(tr("Try again")).OnClick(handler(a.loadClonePicker))
				})
			})
			ui.Column().Style(s.Width(s.Fill), s.Padding(10, 46, 0, 0), s.MinWidth(0), s.NoShrink(true)).Children(func() {
				a.gitHubCheckoutRef(d)
				ui.Box().Style(s.Height(11))
				ui.Text(tr("Local or remote path")).Style(s.Height(22), s.FontSize(12))
				ui.Row().Style(s.Width(s.Fill), s.Height(28), s.Gap(8), s.Align(s.Center)).Children(func() {
					field := textInput(d.destination).Placeholder(tr("Repository path"))
					field.Disabled(func() bool { return d.remote.Get() && d.profile.Get() == "" })
					recordedField(field.Element).Label(tr("Local or remote path")).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(28))
					field.OnChange(handler(func() { a.cloneError = ""; a.cloneDestinationError = "" }))
					field.OnSubmit(handler(submit))
					navButton(tr("Local")).Checked(func() bool { return !d.remote.Get() }).
						Style(s.MinWidth(50), s.Padding(0, 8), s.Height(28), s.NoShrink(true)).OnClick(handler(func() { a.browseGitHubDestination(d) }))
					navButton(tr("Remote")).Checked(d.remote.Get).
						Style(s.MinWidth(50), s.Padding(0, 8), s.Height(28), s.NoShrink(true)).OnClick(handler(func() {
						if !d.remote.Peek() {
							d.rememberParent()
							d.remote.Set(true)
							d.browse++
							d.updatePath()
							a.cloneError = ""
						}
					}))
				})
				ui.Show(occupied, func() {
					ui.Text(tr(githubOccupiedMessage)).Style(s.Width(s.Fill), s.Padding(4, 0, 0, 0), s.TextColor(s.Palette.Danger))
				})
				ui.Show(d.remote.Get, func() { a.gitHubRemoteTarget(d.remote, d.profile) })
				ui.Box().Style(s.Height(10))
				more := navButtonBase().Label(tr("Advanced clone options")).Checked(d.expanded.Get).
					Style(s.Height(28), s.Padding(0), s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(0), s.Background(s.Palette.Background)).
					OnClick(handler(func() { d.expanded.Set(!d.expanded.Peek()) }))
				more.Children(func() {
					ui.Text(func() string {
						if d.expanded.Get() {
							return tr("Collapse…")
						}
						return tr("More…")
					}).
						Style(s.TextColor(s.Palette.Accent), s.FontSize(12))
				})
				ui.Show(d.expanded.Get, func() {
					ui.DynamicOn(live(func() forge.HostedRepository { return d.item }), func(item forge.HostedRepository) {
						a.professionalGitHubOptions(home, item, d.ssh, d.alias, d.group)
					})
				})
				ui.Box().Style(s.Height(16), s.When(func() bool { return size.Get().Height >= 820 }, s.Height(30)))
				navPrimaryButton(tr("OK")).Label(tr("Clone and open")).Style(s.Width(120), s.Height(25)).
					Disabled(liveBool(func() bool {
						return picker.loading || occupied() || d.item.FullName == "" || strings.TrimSpace(d.destination.Get()) == "" ||
							d.remote.Get() && d.profile.Get() == "" || !slices.Contains(picker.matching(), d.item) ||
							!a.currentGitHubDraft(d) || a.state == stateCloning
					})).OnClick(handler(submit))
				problem := live(func() string {
					return strings.TrimSpace(strings.Join([]string{a.cloneError, a.cloneURLError, a.cloneBranchError, a.cloneDestinationError}, " "))
				})
				ui.Show(func() bool { return problem() != "" }, func() {
					ui.Text(problem).Selectable().Style(s.Width(s.Fill), s.TextColor(s.Palette.Danger))
				})
			})
		})
	})
}

type githubRefChoice struct{ group, name string }

func (d *gitHubCloneDraft) refs(query string) []githubRefChoice {
	var rows []githubRefChoice
	query = strings.ToLower(strings.TrimSpace(query))
	for _, kind := range []struct {
		title string
		names []string
	}{{tr("Branches"), d.branches}, {tr("Tags"), d.tags}} {
		shown := false
		for _, name := range kind.names {
			if name == "" || !strings.Contains(strings.ToLower(name), query) {
				continue
			}
			if !shown {
				rows = append(rows, githubRefChoice{group: kind.title})
				shown = true
			}
			rows = append(rows, githubRefChoice{kind.title, name})
		}
	}
	return rows
}

func (a *app) gitHubCheckoutRef(d *gitHubCloneDraft) {
	ui.Text(tr("Check out branch/tag")).Style(s.FontSize(12), s.Height(22))
	disabled := liveBool(func() bool { return d.item.FullName == "" })
	ui.Row().Style(s.Width(s.Fill), s.Height(28), s.Align(s.Center), s.Gap(4)).Children(func() {
		open := ui.NewSignal(false)
		trigger := navButtonBase().Label(tr("Check out branch/tag")).Tooltip(d.ref.Get).Disabled(disabled).
			Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(28), s.Align(s.Center), s.Padding(0, 8), s.Gap(8),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), cornerRadius(3))
		trigger.Children(func() {
			ui.Icon(branchIcon).Style(s.FontSize(14), s.NoShrink(true))
			ui.Text(d.ref.Get).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
			ui.Icon(chevronDownIcon).Style(s.FontSize(12), s.NoShrink(true))
		})
		trigger.HasPopup(ui.PopupDialog).OnClick(handler(func() { open.Set(!open.Peek()) }))
		ui.Popover(trigger, open, func(panel ui.Element) {
			panel.Role(ui.RoleDialog).Label(tr("Check out branch/tag")).Style(s.Direction(s.Vertical), s.Width(420),
				s.MaxWidth(s.Percent(90)), s.Height(280), s.MaxHeight(s.Percent(75)), s.Padding(8), s.Gap(6))
			query := ui.NewSignal("")
			input := searchField(query).Placeholder(tr("Search branches and tags"))
			recordedField(input.Element).Label(tr("Search branches and tags")).AutoFocus().Style(s.Width(s.Fill), s.Height(28))
			choose := func(name string) {
				d.ref.Set(name)
				open.Set(false)
				a.cloneBranchError = ""
				a.cloneError = ""
				redraw()
			}
			rows := ui.NewMemoFunc(live(func() []githubRefChoice { return d.refs(query.Get()) }), slices.Equal[[]githubRefChoice])
			input.OnSubmit(handler(func() {
				value := strings.TrimSpace(query.Peek())
				for _, r := range rows.Peek() {
					if r.name != "" && r.name == value {
						choose(value)
						return
					}
				}
				if len(rows.Peek()) == 2 {
					choose(rows.Peek()[1].name)
				}
			}))
			ui.Show(live(func() bool { return d.reading }), func() { ui.Spinner().Label(tr("Loading…")) })
			ui.Show(live(func() bool { return d.refsErr != "" }), func() {
				ui.Text(live(func() string { return d.refsErr })).Style(s.Width(s.Fill), s.TextColor(s.Palette.Danger))
				navButton(tr("Retry")).OnClick(handler(func() { a.fetchGitHubRefs(d); redraw() }))
			})
			list := ui.List(rows.Get, func(r githubRefChoice) string { return r.group + "\x00" + r.name }, func(r githubRefChoice, _ ui.ListRow) {
				if r.name == "" {
					ui.Text(r.group).Style(s.FontWeight(s.Bold), s.Padding(4, 8))
					return
				}
				b := navButtonBase().Label(r.name).Tooltip(r.name).Checked(func() bool { return d.ref.Get() == r.name }).
					Style(s.Width(s.Fill), s.Height(28), s.Padding(0, 16), s.Align(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
				b.Children(func() { ui.Text(r.name).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")) })
				b.OnClick(handler(func() { choose(r.name) }))
			}).RowHeight(28)
			list.Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
			ui.Watch(query.Get, func(_, _ string) { list.ScrollTo(0, s.Start) })
			ui.Show(live(func() bool { return !d.reading && len(rows.Get()) == 0 && d.refsErr == "" }), func() {
				ui.Text(tr("No matching branches or tags")).Style(s.TextColor(s.Palette.TextMuted))
			})
			navButton(tr("Default branch")).OnClick(handler(func() { choose(d.item.DefaultBranch) }))
		})
		iconButton("Copy URL", tr("Copy URL"), copyIcon, disabled, func() { a.copyToClipboard("URL", d.url()) }).Style(s.Width(28), s.Height(28), s.NoShrink(true))
	})
}
