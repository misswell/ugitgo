package app

import (
	"slices"
	"strconv"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The picker owns the draft signals and the scroll view. Expanding More
// must not reset a draft, change the remote or start a clone.
func (a *app) professionalGitHubOptions(home *professionalHomeState, item forge.HostedRepository, ssh *ui.Signal[bool], alias, group *ui.Signal[string]) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(8)).Children(func() {
		ui.Field(tr("Repository alias (optional)"), func() {
			input := textInput(alias).Placeholder(tr("Optional display name"))
			recordedField(input.Element).Label(tr("Repository alias (optional)")).Style(s.Width(s.Fill), s.MinWidth(0))
		}).Style(s.Width(s.Fill))
		ui.Field(tr("Repository group"), func() {
			groups := a.professionalCustomGroups()
			none := tr("No group")
			// A repository group can itself be named "No group".
			for slices.Contains(groups, none) {
				none = "— " + none
			}
			choice := bindFunc(func() string {
				if name := group.Get(); name != "" {
					return name
				}
				return none
			}, func(name string) {
				if name == none {
					group.Set("")
				} else if slices.Contains(groups, name) {
					group.Set(name)
				}
			})
			recordedInput(selectField(choice, append([]string{none}, groups...))).
				Label(tr("Repository group")).Style(s.Width(s.Fill), s.MinWidth(0))
		}).Style(s.Width(s.Fill))

		a.professionalGitHubCloneMode(item, ssh)

		// The clone command only recurses on a full, non-sparse checkout.
		// Show the effective value without losing the user's preference.
		forced := func() bool { return a.cloneMode() != repository.CloneFull || strings.TrimSpace(a.cloneSparse) != "" }
		skip := bindFunc(func() bool {
			return forced() || !home.cloneSubmodules.Get()
		}, func(skip bool) {
			if !forced() {
				home.cloneSubmodules.Set(!skip)
			}
		})
		recordedInput(ui.Checkbox(skip, tr("Do not download submodules"))).Disabled(liveBool(forced))
		single := ui.Checkbox(bind(&a.cloneSingleBranch), tr("Fetch only the specified branch"))
		single.OnChange(handler(a.gitHubCloneOptionsChanged))
		recordedInput(single).Tooltip(tr("Skips other branches and their history (--single-branch)"))

		ui.Text(tr("Download exclusions")).Style(s.FontWeight(s.Bold))
		ui.Text(tr("Blobless and treeless clones defer downloads. Sparse checkout limits the folders on disk.")).
			Style(s.Width(s.Fill), smallText(1), s.TextColor(s.Palette.TextMuted))
		ui.Field(tr("Sparse checkout folders (optional)"), func() {
			input := textInput(bind(&a.cloneSparse)).Placeholder(tr("app, docs/api — empty checks out everything"))
			input.OnChange(handler(a.gitHubCloneOptionsChanged))
			recordedField(input.Element).Label(tr("Sparse checkout folders (optional)")).Style(s.Width(s.Fill), s.MinWidth(0))
		}).Style(s.Width(s.Fill)).Error(live(func() string { return a.cloneSparseError }))
		if !a.settings.DisableJJ {
			jj := ui.Checkbox(bind(&a.cloneJJ), tr("Set up jj beside Git (requires Jujutsu)"))
			jj.OnChange(handler(a.gitHubCloneOptionsChanged))
			recordedInput(jj).Tooltip(tr("Runs jj git init --colocate in the new repository"))
		}
	})
}

// The GitHub picker supplies its own URL, destination and ref on submit.
// Revalidating the URL form here would read a different draft.
func (a *app) gitHubCloneOptionsChanged() {
	a.cloneError = ""
	if a.cloneValidationShown {
		a.validateCloneDepthField()
		a.validateCloneSparseField()
	}
}

func (a *app) professionalGitHubCloneMode(item forge.HostedRepository, ssh *ui.Signal[bool]) {
	// Git's partial and shallow modes are mutually exclusive in CloneOptions.
	// A temporary shallow selection can return to the previous partial mode.
	previous := repository.CloneFull
	setMode := func(mode repository.CloneMode) {
		if mode == repository.CloneShallow && a.cloneMode() != repository.CloneShallow {
			previous = a.cloneMode()
			if strings.TrimSpace(a.cloneDepth) == "" {
				a.cloneDepth = "50"
			}
		}
		a.cloneModeChoice = tr(cloneModeLabels[mode])
		a.gitHubCloneOptionsChanged()
	}
	ui.Field(tr("Clone type"), func() {
		options := cloneModeOptions()
		options[repository.CloneFull] = tr("Default (full clone)")
		choice := bindFunc(func() string { return options[a.cloneMode()] }, func(label string) {
			if index := slices.Index(options, label); index >= 0 {
				setMode(repository.CloneMode(index))
			}
		})
		recordedInput(selectField(choice, options)).Label(tr("Clone type")).Style(s.Width(s.Fill), s.MinWidth(0))
	}).Style(s.Width(s.Fill))
	ui.Text(live(func() string { return tr(cloneModeHints[a.cloneMode()]) })).
		Style(s.Width(s.Fill), smallText(1), s.TextColor(s.Palette.TextMuted))

	recordedInput(ui.Checkbox(ssh, tr("Use SSH"))).Disabled(func() bool {
		if ssh.Get() {
			return item.HTTPS == ""
		}
		return item.SSH == ""
	})
	isShallow := func() bool { return a.cloneMode() == repository.CloneShallow }
	shallow := bindFunc(isShallow, func(on bool) {
		if on {
			setMode(repository.CloneShallow)
		} else {
			setMode(previous)
		}
	})
	ui.DynamicOn(live(func() string {
		depth := strings.TrimSpace(a.cloneDepth)
		if depth == "" && !isShallow() {
			return trf("Fetch only the latest %d commits", 50)
		}
		if n, err := strconv.Atoi(depth); err == nil && n > 1 {
			return trf("Fetch only the latest %d commits", n)
		}
		return tr("Limit commit history")
	}), func(label string) {
		recordedInput(ui.Checkbox(shallow, label))
	})
	ui.Show(liveBool(isShallow), func() {
		ui.Field(tr("Commits to fetch"), func() {
			input := textInput(bind(&a.cloneDepth)).Placeholder("1")
			input.OnChange(handler(a.gitHubCloneOptionsChanged))
			recordedField(input.Element).Label(tr("Commits to fetch")).Style(s.Width(130))
		}).Error(live(func() string { return a.cloneDepthError }))
	})
}

// Call on the UI thread after the clone succeeds, immediately before
// beginOpen. The regular opener owns the history entry and its disk write.
func (a *app) applyGitHubCloneMetadata(path, alias, group string) {
	if strings.TrimSpace(path) == "" || (strings.TrimSpace(alias) == "" && strings.TrimSpace(group) == "") {
		return
	}
	a.prepareProfessionalPendingOpen(path, alias, group, false)
}
