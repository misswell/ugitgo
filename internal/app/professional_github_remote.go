package app

import (
	"context"
	"path"
	"slices"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/FleetingEcho/lazygitGo/internal/sshworkspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	remoteChooseSSH     = "Choose an SSH connection"
	remoteManageSSH     = "Manage SSH"
	remoteGitHubSource  = "Choose a public GitHub repository and HTTPS. Local credentials cannot be forwarded."
	remoteGitHubOptions = "Use a full or shallow clone without sparse checkout or jj."
	remoteGitHubModules = "Remote clones skip submodules to avoid contacting other repositories."
	remoteGitHubSkip    = "Clone without submodules"
	remoteGitHubPath    = "Enter a new remote folder starting with / or ~/ under an existing directory."
	remoteGitHubRef     = "Choose a valid branch or tag, or leave it blank for the default branch."
	remoteGitHubTrust   = "Check the SSH connection and trust its host key in SSH workspaces first."
	remoteGitHubFailed  = "Remote clone failed"
	remoteGitHubCheck   = "Check Git on the remote host and inspect the destination before retrying."
	remoteGitHubChanged = "SSH settings changed. Open the remote repository manually."
)

func (a *app) gitHubSSHProfiles() []sshworkspace.Profile {
	count := make(map[string]int)
	for _, p := range a.settings.SSHProfiles {
		count[p.ID]++
	}
	var result []sshworkspace.Profile
	for _, p := range a.settings.SSHProfiles {
		_, container := sshworkspace.ContainerProfileFromID(p.ID)
		if count[p.ID] == 1 && !container && p.Engine == "" && p.Container == "" && p.Context == "" && p.Validate() == nil {
			result = append(result, p)
		}
	}
	return result
}

func (a *app) gitHubSSHProfile(id string) sshworkspace.Profile {
	for _, p := range a.gitHubSSHProfiles() {
		if p.ID == id {
			return p
		}
	}
	return sshworkspace.Profile{}
}

func gitHubSSHLabel(p sshworkspace.Profile) string {
	if p.ID == "" {
		return tr(remoteChooseSSH)
	}
	label := sshProfileSummary(p)
	if p.Name != "" {
		label = p.Name + " · " + label
	}
	return label + " [" + p.ID + "]"
}

// The page initially suggests just the repository name. Expand that suggestion
// when the user picks a host, preserving any path already typed in the draft.
func (a *app) suggestGitHubRemoteFolder(profile *ui.Signal[string], p sshworkspace.Profile) {
	d := a.clonePicker.github
	if d == nil || d.profile != profile || !d.remote.Peek() || d.remoteParent != "" {
		return
	}
	suggestion := ""
	if d.item.FullName != "" {
		suggestion = path.Base(d.item.FullName)
	}
	if d.destination.Peek() != suggestion {
		return
	}
	d.remoteParent = p.DefaultRoot
	if d.remoteParent == "" {
		d.remoteParent = "~"
	}
	d.updatePath()
}

func (a *app) gitHubRemoteTarget(remote *ui.Signal[bool], profile *ui.Signal[string]) {
	ui.Watch(live(func() sshworkspace.Profile {
		return a.gitHubSSHProfile(profile.Get())
	}), func(now, before sshworkspace.Profile) {
		// The first argument is the new value. Ignore a queued change if a
		// subsequent click has already selected a different profile.
		id := profile.Peek()
		if remote.Peek() && id != "" && id == before.ID && (now.ID == "" || now.ID == id && now != before) {
			profile.Set("")
		}
	})
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(10), s.Align(s.Center), s.Padding(6, 0, 0, 0)).Children(func() {
		ui.Show(live(func() bool { return len(a.gitHubSSHProfiles()) == 0 }), func() {
			ui.Text(tr("No SSH profiles yet")).Style(s.Grow(1), s.TextColor(s.Palette.TextMuted))
		}, func() {
			labels := live(func() []string {
				names := []string{tr(remoteChooseSSH)}
				for _, p := range a.gitHubSSHProfiles() {
					names = append(names, gitHubSSHLabel(p))
				}
				return names
			})
			choice := bindFunc(func() string {
				return gitHubSSHLabel(a.gitHubSSHProfile(profile.Get()))
			}, func(label string) {
				if !remote.Peek() {
					return
				}
				id := ""
				for _, p := range a.gitHubSSHProfiles() {
					if gitHubSSHLabel(p) == label {
						id = p.ID
						a.suggestGitHubRemoteFolder(profile, p)
						break
					}
				}
				profile.Set(id)
				a.cloneError = ""
			})
			recordedInput(selectField(choice, labels)).Label(tr(remoteChooseSSH)).Style(s.Grow(1), s.MinWidth(0), s.Height(28))
		})
		navButton(tr(remoteManageSSH)).Style(s.NoShrink(true), s.Height(28)).OnClick(handler(func() {
			profile.Set("")
			a.openSettingsSection(settingsPageSSHProfiles)
		}))
	})
	ui.Text(tr(remoteGitHubModules)).Style(s.Width(s.Fill), smallText(1), s.TextColor(s.Palette.TextMuted))
}

// Snapshot the one-shot checkout fields before the caller restores the local
// draft. Later UI confirmations can invalidate, but never retarget, this job.
func (a *app) gitHubRemoteRequest(id string) (gitHubRemoteRequest, string) {
	r := gitHubRemoteRequest{profile: a.gitHubSSHProfile(id), url: a.cloneURL, destination: a.cloneDestination, branch: a.cloneBranch, singleBranch: a.cloneSingleBranch}
	if r.profile.ID == "" {
		return r, remoteChooseSSH
	}
	d := a.clonePicker.github
	if d == nil || !d.remote.Peek() || d.profile.Peek() != id || !a.currentGitHubDraft(d) ||
		!slices.Contains(a.clonePicker.matching(), d.item) || d.ssh.Peek() || d.item.Private ||
		d.item.HTTPS != r.url || !validGitHubRemoteURL(r.url, d.item.FullName) {
		return r, remoteGitHubSource
	}
	if !validGitHubRemotePath(r.destination) || d.destination.Peek() != r.destination {
		return r, remoteGitHubPath
	}
	if !validGitHubRemoteBranch(r.branch) || strings.TrimSpace(d.ref.Peek()) != r.branch {
		return r, remoteGitHubRef
	}
	mode := a.cloneMode()
	if (mode != repository.CloneFull && mode != repository.CloneShallow) || strings.TrimSpace(a.cloneSparse) != "" || a.cloneJJ && !a.settings.DisableJJ {
		return r, remoteGitHubOptions
	}
	depth, ok := a.validateCloneDepthField()
	if !ok {
		return r, "Enter a positive number of commits."
	}
	r.depth, r.alias, r.group = depth, strings.TrimSpace(d.alias.Peek()), d.group.Peek()
	return r, ""
}

func (a *app) beginGitHubRemoteClone(profile string, recurse bool) {
	if !a.cloneOpen || a.state != stateEmpty && a.state != stateError {
		return
	}
	r, problem := a.gitHubRemoteRequest(profile)
	if problem != "" {
		a.cloneError = tr(problem)
		return
	}
	a.cloneError = ""
	// Shallow mode already checks and disables "Do not download submodules".
	// For full clones let the user skip them once without editing local settings.
	if recurse && r.depth == 0 {
		d, generation := a.clonePicker.github, a.cloneGeneration
		item := d.item
		a.askConfirm(confirmRequest{
			title: remoteGitHubSkip, message: remoteGitHubModules, confirmLabel: remoteGitHubSkip,
			detail: r.url + " · " + sshProfileSummary(r.profile) + " · " + r.destination,
			run: func() {
				if generation != a.cloneGeneration || !a.cloneOpen || a.state != stateEmpty && a.state != stateError || !a.currentGitHubDraft(d) ||
					d.item != item || !slices.Contains(a.clonePicker.matching(), item) || d.ssh.Peek() ||
					!d.remote.Peek() || d.profile.Peek() != profile || d.destination.Peek() != r.destination ||
					strings.TrimSpace(d.ref.Peek()) != r.branch || a.gitHubSSHProfile(profile) != r.profile {
					return
				}
				a.dispatchGitHubRemoteClone(r)
				if a.state == stateCloning {
					// The skip dialog outlives submitGitHubClone's temporary
					// fields. Show the confirmed target in cloneProgressView.
					// resumeGitHub restores the URL form when Home remounts.
					a.cloneURL, a.cloneDestination, a.cloneBranch = r.url, r.destination, r.branch
				}
			},
		})
		return
	}
	a.dispatchGitHubRemoteClone(r)
}

func (a *app) dispatchGitHubRemoteClone(r gitHubRemoteRequest) {
	opener, ok := a.opener.(appSSHRepositoryOpener)
	known, err := a.sshKnownHostsPath()
	if !ok || opener.base == nil || opener.app != a || err != nil {
		a.cloneError = tr(remoteGitHubTrust)
		return
	}
	// A nil confirmation callback rejects unknown keys. Use an independent
	// SSH transport so cancellation never interrupts another workspace.
	connector, err := sshworkspace.NewConnector(a.sshSecrets(), known, nil)
	if err != nil {
		a.cloneError = tr(remoteGitHubTrust)
		return
	}
	a.startGitHubRemoteClone(r, func(ctx context.Context, p sshworkspace.Profile) (gitHubRemoteClient, error) {
		return connector.Connect(ctx, p)
	})
}

func (a *app) startGitHubRemoteClone(r gitHubRemoteRequest, dial gitHubRemoteDial) {
	a.cloneGeneration++
	generation, repoGeneration := a.cloneGeneration, a.generation
	ctx, cancel := context.WithCancel(context.Background())
	a.cancelClone = cancel
	a.cloneOpen, a.cloneError = false, ""
	a.cloneProgress = repository.CloneProgress{Phase: "SSH · " + sshProfileSummary(r.profile) + " · " + r.destination}
	a.cloneOutput, a.cloneElapsed = nil, elapsedText(0)
	a.state = stateCloning
	go a.countCloneTime(ctx, generation)
	go func() {
		defer a.recoverBackground()
		defer cancel()
		uri, problem := r.run(ctx, dial)
		if ctx.Err() != nil {
			return
		}
		a.updateChanged(func() bool {
			if generation != a.cloneGeneration || repoGeneration != a.generation || a.state != stateCloning {
				return false
			}
			a.cancelClone = nil
			a.state = stateEmpty
			if problem != "" {
				a.cloneError = tr(problem)
				a.notifyTranslated("error", remoteGitHubFailed, problem)
				return true
			}
			if r.profile != a.gitHubSSHProfile(r.profile.ID) {
				a.cloneError = tr(remoteGitHubChanged)
				a.notifyTranslated("warning", "SSH profiles", remoteGitHubChanged)
				return true
			}
			a.path = uri
			a.applyGitHubCloneMetadata(uri, r.alias, r.group)
			a.beginOpen()
			return true
		})
	}()
}
