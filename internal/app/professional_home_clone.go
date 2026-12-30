package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type professionalClonePreferences struct {
	Parent string `json:"parent"`
	GitHub bool   `json:"github,omitempty"`
}

func loadProfessionalClonePreferences(dir string) professionalClonePreferences {
	if dir == "" {
		return professionalClonePreferences{}
	}
	path := filepath.Join(dir, "professional-clone.json")
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4096 {
		return professionalClonePreferences{}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return professionalClonePreferences{}
	}
	var prefs professionalClonePreferences
	if json.Unmarshal(data, &prefs) != nil || !filepath.IsAbs(prefs.Parent) {
		return professionalClonePreferences{}
	}
	return prefs
}

func saveProfessionalClonePreferences(dir, parent string) {
	saveClonePreferences(dir, parent, false)
}

func saveClonePreferences(dir, parent string, github bool) {
	if dir == "" || !filepath.IsAbs(parent) {
		return
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return
	}
	data, err := json.Marshal(professionalClonePreferences{Parent: parent, GitHub: github})
	if err != nil {
		return
	}
	file, err := os.CreateTemp(dir, ".professional-clone-*")
	if err != nil {
		return
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err = file.Write(data); err != nil {
		file.Close()
		return
	}
	if err = file.Close(); err != nil {
		return
	}
	_ = os.Rename(name, filepath.Join(dir, "professional-clone.json"))
}

func (a *app) ensureProfessionalCloneParent() {
	if a.cloneParent != "" {
		return
	}
	if home, err := os.UserHomeDir(); err == nil {
		a.cloneParent = filepath.Join(home, "Documents", "ugitgo")
	}
}

func isPublicGitHubAccount(account hostingAccount) bool {
	return account.Provider == hostingProviderGitHub && hostingHostname(account.URL) == "github.com"
}

// hostingSources also offers synthetic CLI identities. Only saved public
// profiles, explicit choices and the old remembered CLI identity opt in.
func (a *app) professionalGitHubEnabled() bool {
	platforms := a.settings.EnabledHostingPlatforms
	return slices.Contains(platforms, "github.com") ||
		(platforms == nil && a.settings.HostingSource == "cli/github") ||
		slices.ContainsFunc(a.settings.HostingAccounts, isPublicGitHubAccount)
}

func (a *app) setProfessionalGitHubEnabled(enabled bool) {
	// Settings snapshots may still be shared with another tab.
	platforms := make([]string, 0, len(a.settings.EnabledHostingPlatforms)+1)
	for _, domain := range a.settings.EnabledHostingPlatforms {
		if domain != "github.com" {
			platforms = append(platforms, domain)
		}
	}
	if enabled {
		platforms = append(platforms, "github.com")
	}
	a.settings.EnabledHostingPlatforms = platforms
	a.saveSettings()
	redraw()
}

func (a *app) startProfessionalCloneManager(home *professionalHomeState) {
	home.clonePrefsSeq++
	sequence, generation := home.clonePrefsSeq, a.cloneGeneration
	a.ensureProfessionalCloneParent()
	parent := a.cloneParent
	home.cloneSubmodules.Set(true)
	a.closeClonePicker()
	a.clonePicker.source = ""
	enabled := a.professionalGitHubEnabled()
	switch {
	case enabled:
		home.cloneTab.Set(professionalCloneGitHub)
	case a.cloneURL != "" || a.cloneDestinationManual:
		home.cloneTab.Set(professionalCloneGit)
	default:
		// The first page offers hosts without querying any of them.
		home.cloneTab.Set(professionalCloneHosted)
	}
	a.updateProfessionalCloneDestination()
	if a.pathUserData == "" {
		if enabled {
			a.enterProfessionalGitHubClone(home)
		}
		return
	}
	a.clonePicker.loading = enabled
	// Pin the intended source across the asynchronous preference read. A
	// deleted profile must never turn into a request under another identity.
	if enabled {
		a.clonePicker.source = a.professionalPublicGitHubSource()
	}
	dir := a.pathUserData
	go func() {
		defer a.recoverBackground()
		prefs := loadProfessionalClonePreferences(dir)
		a.update(func() {
			if generation != a.cloneGeneration || !home.managerOpen.Peek() || home.managerSection.Peek() != professionalManagerClone {
				return
			}
			if prefs.Parent != "" && a.cloneParent == parent && !a.cloneDestinationManual {
				a.cloneParent = prefs.Parent
				a.updateProfessionalCloneDestination()
			}
			if !enabled && sequence == home.clonePrefsSeq && prefs.Parent != "" {
				home.cloneTab.Set(professionalCloneGit)
			}
			if !enabled || sequence != home.clonePrefsSeq {
				redraw()
				return
			}
			if (prefs.Parent != "" && !prefs.GitHub) || !a.professionalGitHubEnabled() || a.clonePicker.source != a.professionalPublicGitHubSource() {
				a.clonePicker.stop()
				a.clonePicker.source = ""
				home.cloneTab.Set(professionalCloneGit)
			} else {
				a.enterProfessionalGitHubClone(home)
			}
			redraw()
		})
	}()
}

// Derive a new leaf from the URL while preserving the parent of a path the
// user edited. Clearing the URL leaves just that parent in the form.
func (a *app) updateProfessionalCloneDestination() {
	if a.cloneDestinationManual {
		if value := strings.TrimSpace(a.cloneDestination); value != "" {
			a.cloneParent = filepath.Dir(filepath.Clean(value))
		}
		a.cloneDestinationManual = false
	}
	if strings.TrimSpace(a.cloneURL) == "" {
		a.cloneDestination = a.cloneParent
		return
	}
	name, err := repository.CloneRepositoryName(a.cloneURL)
	if err == nil {
		a.cloneDestination = filepath.Join(a.cloneParent, name)
	}
}

func (a *app) browseProfessionalCloneParent() {
	if !a.cloneOpen || a.state == stateCloning {
		return
	}
	a.cloneGeneration++
	generation, repoGeneration := a.cloneGeneration, a.generation
	original := a.cloneDestination
	parent := a.cloneParent
	if a.cloneDestinationManual && original != "" {
		parent = filepath.Dir(original)
	}
	window := a.window
	go func() {
		defer a.recoverBackground()
		paths, err := chooseCloneParent(mygo.OpenDialogOptions{Parent: window, Title: tr("Choose clone parent folder"), DefaultPath: parent, ButtonLabel: tr("Choose folder"), Directory: true, CreateDirectories: true})
		a.updateChanged(func() bool {
			if generation != a.cloneGeneration || repoGeneration != a.generation || !a.cloneOpen || a.state == stateCloning || a.cloneDestination != original {
				return false
			}
			if err != nil {
				a.cloneError = cloneErrorMessage(err)
				return true
			}
			if len(paths) == 0 {
				return false
			}
			a.cloneParent, a.cloneDestinationManual = paths[0], false
			a.updateProfessionalCloneDestination()
			a.cloneFieldChanged()
			return true
		})
	}()
}

func (a *app) professionalPublicGitHubSource() string {
	if remembered, ok := a.professionalGitHubSource(a.settings.HostingSource); ok {
		return remembered.key
	}
	for _, source := range a.hostingSources() {
		if isPublicGitHubAccount(source.account) {
			return source.key
		}
	}
	return "cli/github"
}

// The CLI identity remains independently selectable even when a saved
// github.com profile makes hostingSources omit its usual CLI entry.
func (a *app) professionalGitHubSource(key string) (hostingSource, bool) {
	if key == "cli/github" {
		return hostingSource{key: key, account: hostingAccount{Provider: hostingProviderGitHub, URL: "https://github.com"}}, true
	}
	for _, source := range a.hostingSources() {
		if source.key == key && isPublicGitHubAccount(source.account) {
			return source, true
		}
	}
	return hostingSource{}, false
}

func (a *app) professionalGitHubRepositories(source hostingSource) (hostingRepositories, error) {
	if source.key == "cli/github" {
		// A nonempty environment also tells HostingAccountRunner to discard
		// inherited host and token overrides. Use the same identity as login.
		return newHostingRepositories(hostingProviderGitHub, []string{"GH_HOST=github.com"}), nil
	}
	token, found, err := a.hostingToken(source.account)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", tr("Could not read saved GitHub credentials"), err)
	}
	if !found || strings.TrimSpace(token) == "" {
		return nil, errors.New(tr("No saved credentials for this GitHub account. Edit the account or choose another identity."))
	}
	return newHostingRepositories(hostingProviderGitHub, hostingEnvironment(source.account, token, "")), nil
}

func (a *app) selectProfessionalGitHubSource(key string) {
	if _, ok := a.professionalGitHubSource(key); !ok {
		return
	}
	a.clonePicker.source = key
	a.clonePicker.query = ""
	a.loadClonePicker()
}

func professionalGitHubCLINeedsLogin(message string) bool {
	// safeError prefixes a forge.AccessError with its localized hint. Match
	// only this complete gh response, never a generic 401 or a partial error.
	const required = "gh: Requires authentication (HTTP 401)"
	message = strings.TrimSpace(message)
	if message == required || message == tr(forge.HintSignInRejected)+" "+required {
		return true
	}

	// ErrPullRequestSetup also wraps a missing executable. Only the explicit
	// signed-out responses from HostingAccountRunner and gh replace diagnostics.
	const instruction = "authenticate gh with 'gh auth login', then retry"
	switch strings.ToLower(message) {
	case repository.ErrPullRequestSetup.Error() + ": " + instruction,
		"authentication setup required: " + instruction, instruction,
		"not logged in to github.com", "gh: not logged in to github.com",
		"gh: not signed in", "you are not logged into any github hosts":
		return true
	}
	return false
}

func (a *app) enterProfessionalGitHubClone(home *professionalHomeState) {
	if !a.professionalGitHubEnabled() || !home.managerOpen.Peek() || home.managerSection.Peek() != professionalManagerClone || home.cloneTab.Peek() != professionalCloneGitHub {
		return
	}
	source := a.professionalPublicGitHubSource()
	if source == "" {
		return
	}
	a.closeClonePicker()
	a.clonePicker.source = source
	a.clonePicker.query = ""
	a.loadClonePicker()
}

func (a *app) professionalGitHubCloneView(home *professionalHomeState) {
	picker := &a.clonePicker
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(10)).Children(func() {
		ui.Show(live(func() bool {
			for _, source := range a.hostingSources() {
				if source.key != "cli/github" && isPublicGitHubAccount(source.account) {
					return true
				}
			}
			return false
		}), func() {
			ui.Text(live(func() string {
				if picker.source == "cli/github" {
					return tr("Using GitHub CLI identity")
				}
				if source, ok := a.professionalGitHubSource(picker.source); ok {
					return trf("GitHub account: %s", source.label())
				}
				return ""
			})).Style(smallText(1), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
				ui.For(live(func() []hostingSource {
					var profiles []hostingSource
					for _, source := range a.hostingSources() {
						if source.key != "cli/github" && isPublicGitHubAccount(source.account) {
							profiles = append(profiles, source)
						}
					}
					return profiles
				}), func(source hostingSource) string { return source.key }, func(source hostingSource) {
					navButton(source.label()).Label(trf("Use GitHub account %s", source.label())).
						OnClick(handler(func() { a.selectProfessionalGitHubSource(source.key) }))
				})
				navButton(tr("GitHub CLI identity")).OnClick(handler(func() { a.selectProfessionalGitHubSource("cli/github") }))
				navButton(tr("Manage Git hosting settings")).OnClick(handler(a.openHostingAccess))
			})
		})
		ui.Show(live(func() bool { return picker.loading && len(picker.items) == 0 }), func() {
			ui.Spinner().Label(tr("Reading repositories…"))
		})
		ui.Show(live(func() bool { return !picker.loading && picker.err != "" && len(picker.items) == 0 }), func() {
			signedOut := func() bool {
				return picker.source == "cli/github" && professionalGitHubCLINeedsLogin(picker.err)
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text(live(func() string {
					if signedOut() {
						return tr("Sign in to github.com to access your repositories")
					}
					return tr("Could not load GitHub repositories")
				})).Style(s.Grow(1), s.MinWidth(0))
				ui.Show(live(func() bool { return picker.source == "cli/github" }), a.professionalGitHubLoginButton)
			})
			ui.Show(live(func() bool { return !signedOut() }), func() {
				ui.Text(live(func() string { return picker.err })).Style(smallText(1), s.TextColor(s.Palette.TextMuted)).Selectable()
				navButton(tr("Try again")).OnClick(handler(a.loadClonePicker))
			})
		})
		ui.Show(live(func() bool {
			return picker.github != nil && (len(picker.items) > 0 || (!picker.loading && picker.err == ""))
		}), func() {
			ui.DynamicOn(live(func() *gitHubCloneDraft { return picker.github }), func(d *gitHubCloneDraft) {
				if d != nil {
					a.gitHubCheckoutPage(home, d)
				}
			})
		})
	})
}

// A path check never starts a clone. Only the explicit submit action can do
// so, and the worker checks the normalized path again before invoking Git.
func professionalCheckCloneTarget(ctx context.Context, options *repository.CloneOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if githubDestinationOccupied(options.Destination) {
		return errors.New(githubOccupiedMessage)
	}
	return ctx.Err()
}

func (a *app) professionalURLPathGuard() (edited func(), blocked func() bool, occupied func() bool) {
	var seq uint64
	var timer *time.Timer
	var checked, busy string
	var editing bool
	stop := func() {
		seq++
		if timer != nil {
			timer.Stop()
			timer = nil
		}
	}
	current := func() string {
		if !a.cloneOpen || strings.TrimSpace(a.cloneURL) == "" {
			return ""
		}
		return strings.TrimSpace(a.cloneDestination)
	}
	check := func(path string) {
		stop()
		checked, busy = "", ""
		if path == "" || repository.ValidateCloneDestination(path) != nil {
			return
		}
		ticket := seq
		timer = safeAfterFunc(100*time.Millisecond, func() {
			defer a.recoverBackground()
			full, err := filepath.Abs(path)
			taken := err == nil && githubDestinationOccupied(full)
			a.updateChanged(func() bool {
				if ticket != seq || current() != path {
					return false
				}
				checked = path
				if taken {
					busy = path
				}
				return true
			})
		})
	}
	ui.Watch(live(current), func(path, _ string) { check(path) })
	check(current())
	ui.OnCleanup(stop)
	occupied = liveBool(func() bool { return busy != "" && busy == current() })
	blocked = liveBool(func() bool {
		path := current()
		return path == "" || occupied() || editing && path != checked && repository.ValidateCloneDestination(path) == nil
	})
	return func() { editing = true }, blocked, occupied
}
