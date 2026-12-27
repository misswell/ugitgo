package app

import (
	"context"
	"errors"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type gitHubClonePager interface {
	GitHubListFrom(context.Context, int, func([]forge.HostedRepository)) (bool, error)
}

type gitHubRefReader interface {
	GitHubRefs(context.Context, string) ([]string, []string, error)
}

type gitHubDefaultsReader interface {
	GitHubCloneDefaults(context.Context, string, bool) (string, string)
}

// Page boundaries can move if a repository is pushed during pagination.
// Count raw entries in the cursor but give the virtual list unique keys.
func mergeGitHubPage(previous, page []forge.HostedRepository) []forge.HostedRepository {
	seen := make(map[string]bool, len(previous)+len(page))
	all := make([]forge.HostedRepository, 0, len(previous)+len(page))
	for _, batch := range [][]forge.HostedRepository{previous, page} {
		for _, item := range batch {
			key := strings.ToLower(item.FullName)
			if key != "" && !seen[key] {
				all = append(all, item)
				seen[key] = true
			}
		}
	}
	return all
}

type gitHubCloneRequest struct {
	github       bool
	alias, group string
	prepare      func(context.Context, *repository.CloneOptions) error
}

// The github.com tab has an independent draft. Merely clicking a repository
// must not replace a URL or branch typed in the Git URL tab.
type gitHubCloneDraft struct {
	source                                  hostingSource
	identity                                string
	item                                    forge.HostedRepository
	destination, ref, alias, group, profile *ui.Signal[string]
	ssh, remote, expanded                   *ui.Signal[bool]
	parent, remoteParent                    string
	branches, tags                          []string
	refsErr                                 string
	reading                                 bool
	cancel                                  context.CancelFunc
	seq, browse, pathSeq                    uint64
	pathTimer                               *time.Timer
	occupied                                string
	urlDraft, destinationDraft, refDraft    string
}

func newGitHubCloneDraft(source hostingSource, ssh bool) *gitHubCloneDraft {
	return &gitHubCloneDraft{source: source, destination: ui.NewSignal(""), ref: ui.NewSignal(""),
		alias: ui.NewSignal(""), group: ui.NewSignal(""), profile: ui.NewSignal(""),
		ssh: ui.NewSignal(ssh), remote: ui.NewSignal(false), expanded: ui.NewSignal(false)}
}

func (d *gitHubCloneDraft) stopRefs() {
	d.seq++
	d.reading = false
	if d.cancel != nil {
		d.cancel()
		d.cancel = nil
	}
}

func (a *app) currentGitHubDraft(d *gitHubCloneDraft) bool {
	if d == nil || a.clonePicker.github != d || a.clonePicker.source != d.source.key || !a.professionalHomeManagerOpen || !a.professionalGitHubEnabled() {
		return false
	}
	current, ok := a.professionalGitHubSource(d.source.key)
	return ok && reflect.DeepEqual(current.account, d.source.account)
}

func (d *gitHubCloneDraft) url() string {
	if d.ssh.Peek() {
		return d.item.SSH
	}
	return d.item.HTTPS
}

// Restore only after a complete successful refresh confirms the selection.
// The current source and repository metadata always come from the new read.
func (a *app) restoreGitHubDraft(previous *gitHubCloneDraft) bool {
	d := a.clonePicker.github
	if previous == nil || !a.currentGitHubDraft(d) || d.item.FullName != "" ||
		previous.source.key != d.source.key || !reflect.DeepEqual(previous.source.account, d.source.account) || previous.item.FullName == "" ||
		previous.identity == "" || !strings.EqualFold(previous.identity, d.identity) {
		return false
	}
	for _, item := range a.clonePicker.items {
		if !strings.EqualFold(item.FullName, previous.item.FullName) {
			continue
		}
		target := item.HTTPS
		if previous.ssh.Peek() {
			target = item.SSH
		}
		if !repository.GitHubCloneTarget(item.FullName, target, previous.ssh.Peek()) {
			return false
		}
		d.item = item
		d.destination.Set(previous.destination.Peek())
		d.ref.Set(previous.ref.Peek())
		d.alias.Set(previous.alias.Peek())
		d.group.Set(previous.group.Peek())
		d.profile.Set(previous.profile.Peek())
		d.ssh.Set(previous.ssh.Peek())
		d.remote.Set(previous.remote.Peek())
		d.expanded.Set(previous.expanded.Peek())
		d.parent, d.remoteParent = previous.parent, previous.remoteParent
		return true
	}
	return false
}

func (d *gitHubCloneDraft) rememberParent() {
	val := strings.TrimSpace(d.destination.Peek())
	if val == "" {
		return
	}
	if d.remote.Peek() {
		if d.item.FullName != "" {
			if val == path.Base(d.item.FullName) {
				d.remoteParent = ""
				return
			}
			val = path.Dir(val)
		}
		d.remoteParent = val
	} else {
		if d.item.FullName != "" {
			val = filepath.Dir(val)
		}
		d.parent = val
	}
}

func (d *gitHubCloneDraft) updatePath() {
	name := ""
	if d.item.FullName != "" {
		name = path.Base(d.item.FullName)
	}
	if d.remote.Peek() {
		d.destination.Set(path.Join(d.remoteParent, name))
	} else {
		d.destination.Set(filepath.Join(d.parent, name))
	}
}

func (a *app) selectGitHubRepo(d *gitHubCloneDraft, item forge.HostedRepository) {
	if !a.currentGitHubDraft(d) || a.clonePicker.loading || !slices.Contains(a.clonePicker.items, item) || item.FullName == "" || d.item.FullName == item.FullName {
		return
	}
	d.rememberParent()
	d.browse++
	d.item = item
	d.ref.Set(item.DefaultBranch)
	d.alias.Set("")
	d.updatePath()
	a.resetCloneValidation()
	a.cloneError = ""
	a.fetchGitHubRefs(d)
	redraw()
}

func (a *app) fetchGitHubRefs(d *gitHubCloneDraft) {
	d.stopRefs()
	d.branches, d.tags, d.refsErr = nil, nil, ""
	if !a.currentGitHubDraft(d) || d.item.FullName == "" {
		return
	}
	name, source, seq := d.item.FullName, d.source, d.seq
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	d.cancel, d.reading = cancel, true
	go func() {
		defer a.recoverBackground()
		defer cancel()
		var branches, tags []string
		host, err := a.professionalGitHubRepositories(source)
		if reader, ok := host.(gitHubRefReader); ok && err == nil {
			branches, tags, err = reader.GitHubRefs(ctx, name)
		}
		a.updateChanged(func() bool {
			if !a.currentGitHubDraft(d) || seq != d.seq || name != d.item.FullName {
				return false
			}
			d.reading, d.cancel = false, nil
			d.branches, d.tags = branches, tags
			if err != nil {
				d.refsErr = safeError(err)
			}
			return true
		})
	}()
}

func (a *app) browseGitHubDestination(d *gitHubCloneDraft) {
	if !a.currentGitHubDraft(d) || !a.cloneOpen {
		return
	}
	d.rememberParent()
	d.browse++
	ticket, original, window, parent := d.browse, d.destination.Peek(), a.window, d.parent
	opts := mygo.OpenDialogOptions{Parent: window, Title: tr("Choose clone parent folder"), DefaultPath: parent, ButtonLabel: tr("Choose folder"), Directory: true, CreateDirectories: true}
	go func() {
		defer a.recoverBackground()
		folders, err := chooseCloneParent(opts)
		a.updateChanged(func() bool {
			if !a.currentGitHubDraft(d) || d.browse != ticket || !a.cloneOpen || original != d.destination.Peek() {
				return false
			}
			if err != nil {
				a.cloneError = cloneErrorMessage(err)
				return true
			}
			if len(folders) == 0 {
				return false
			}
			d.parent = folders[0]
			d.remote.Set(false)
			d.updatePath()
			a.cloneError = ""
			return true
		})
	}()
}

func (a *app) submitGitHubClone(home *professionalHomeState, d *gitHubCloneDraft) {
	if !a.currentGitHubDraft(d) || a.clonePicker.loading || !a.cloneOpen || a.state == stateCloning || d.item.FullName == "" ||
		!slices.Contains(a.clonePicker.matching(), d.item) || strings.TrimSpace(d.destination.Peek()) == "" {
		return
	}
	if d.occupied != "" && !d.remote.Peek() && d.occupied == strings.TrimSpace(d.destination.Peek()) {
		return
	}
	if d.url() == "" {
		a.cloneError = tr("Remote repository URL is required.")
		return
	}
	// Only the synchronous validation and option snapshot see these fields.
	// The URL form remains intact on cancel, error and tab switches.
	url, dest, ref := a.cloneURL, a.cloneDestination, a.cloneBranch
	d.urlDraft, d.destinationDraft, d.refDraft = url, dest, ref
	defer func() {
		if a.state != stateCloning {
			a.cloneURL, a.cloneDestination, a.cloneBranch = url, dest, ref
		}
	}()
	a.cloneURL, a.cloneDestination, a.cloneBranch = d.url(), d.destination.Peek(), strings.TrimSpace(d.ref.Peek())
	if d.remote.Peek() {
		if d.profile.Peek() == "" {
			return
		}
		a.beginGitHubRemoteClone(d.profile.Peek(), home.cloneSubmodules.Peek())
		return
	}
	source, item, ssh, viewer := d.source, d.item, d.ssh.Peek(), d.identity
	auth, err := a.gitHubCloneAuth(source, item, ssh)
	if err != nil {
		a.cloneError = safeError(err)
		return
	}
	prepare := func(ctx context.Context, opts *repository.CloneOptions) error {
		// Check before resolving the account. Git still checks atomically
		// when it creates the checkout, including any concurrent changes.
		if githubDestinationOccupied(opts.Destination) {
			return errors.New(githubOccupiedMessage)
		}
		lookup, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		var login, parent string
		if host, err := a.professionalGitHubRepositories(source); err == nil {
			if reader, ok := host.(gitHubDefaultsReader); ok {
				login, parent = reader.GitHubCloneDefaults(lookup, item.FullName, item.Fork)
			}
		}
		if auth != nil && viewer != "" && !strings.EqualFold(login, viewer) {
			return repository.ErrGitHubCloneFailed
		}
		opts.SetGitHubDefaults(item.FullName, login, parent, ssh)
		if auth != nil {
			return auth(ctx, opts)
		}
		return ctx.Err()
	}
	a.beginCloneRequest(true, home.cloneSubmodules.Peek(), gitHubCloneRequest{
		github: true, prepare: prepare, alias: strings.TrimSpace(d.alias.Peek()), group: d.group.Peek(),
	})
	if a.state == stateCloning {
		a.rememberHostingSource(d.source.key)
	}
}

// The progress page temporarily unmounts the manager. On cancellation or
// failure, restore a retry only for the same account in the original window.
func (a *app) resumeGitHubCheckout(home *professionalHomeState, d *gitHubCloneDraft) {
	a.cloneURL, a.cloneDestination, a.cloneBranch = d.urlDraft, d.destinationDraft, d.refDraft
	a.professionalHomeManagerOpen, a.cloneOpen = true, true
	a.clonePicker.github = d
	if !a.currentGitHubDraft(d) {
		a.closeClonePicker()
		// This runs while Home is being mounted. Do not change a tab
		// signal during construction or undo a newer account selection.
		serial := a.clonePicker.serial
		ui.AfterFrame(safeEvent0(func() {
			if a.clonePicker.serial == serial && a.professionalHomeManagerOpen && home.managerOpen.Peek() &&
				home.managerSection.Peek() == professionalManagerClone && home.cloneTab.Peek() == professionalCloneGitHub {
				a.selectProfessionalCloneTab(home, professionalCloneGit)
			}
		}))
		return
	}
	if len(d.branches)+len(d.tags) == 0 && d.refsErr == "" {
		a.fetchGitHubRefs(d)
	}
}

const githubOccupiedMessage = "Choose a new or empty destination folder."

func githubDestinationOccupied(dest string) bool {
	info, err := os.Stat(dest)
	if err != nil {
		return false
	}
	if !info.IsDir() {
		return true
	}
	dir, err := os.Open(dest)
	if err != nil {
		return false
	}
	defer dir.Close()
	names, _ := dir.Readdirnames(1)
	return len(names) > 0
}

func (d *gitHubCloneDraft) stopPathCheck() {
	d.pathSeq++
	if d.pathTimer != nil {
		d.pathTimer.Stop()
		d.pathTimer = nil
	}
}

// Never inspect a remote path on this computer. Ignore delayed replies
// after editing the field, switching profiles, or leaving this page.
func (a *app) watchGitHubDestination(d *gitHubCloneDraft) {
	current := live(func() string {
		if d.remote.Get() || d.item.FullName == "" {
			return ""
		}
		return strings.TrimSpace(d.destination.Get())
	})
	check := func(dest string) {
		d.stopPathCheck()
		if d.occupied != "" {
			d.occupied = ""
			redraw()
		}
		if dest == "" {
			return
		}
		seq := d.pathSeq
		d.pathTimer = safeAfterFunc(100*time.Millisecond, func() {
			defer a.recoverBackground()
			if !githubDestinationOccupied(dest) {
				return
			}
			a.updateChanged(func() bool {
				if seq != d.pathSeq || !a.currentGitHubDraft(d) || !a.cloneOpen || d.remote.Peek() || strings.TrimSpace(d.destination.Peek()) != dest {
					return false
				}
				d.occupied = dest
				return true
			})
		})
	}
	ui.Watch(current, func(now, _ string) { check(now) })
	if d.item.FullName != "" && !d.remote.Peek() {
		check(strings.TrimSpace(d.destination.Peek()))
	}
	ui.OnCleanup(d.stopPathCheck)
}
