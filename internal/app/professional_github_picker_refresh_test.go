package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/egoist/mygo/ui"
)

type refreshResult struct {
	items []forge.HostedRepository
	err   error
}

type refreshHost struct {
	*fakeHost
	results chan refreshResult
	started chan struct{}
	viewer  string
}

func (f *refreshHost) GitHubViewer(context.Context) string {
	return f.viewer
}

func (f *refreshHost) List(ctx context.Context, receive func([]forge.HostedRepository)) (bool, error) {
	f.started <- struct{}{}
	select {
	case result := <-f.results:
		receive(result.items)
		return false, result.err
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

func (f *refreshHost) waitStarted(t *testing.T) {
	t.Helper()
	select {
	case <-f.started:
	case <-time.After(3 * time.Second):
		t.Fatal("repository list request did not start")
	}
}

func TestGitHubPickerRefreshRestoresConfirmedDraft(t *testing.T) {
	old := checkoutRepo("octo/project")
	updated := old
	updated.Description, updated.Private = "updated metadata", true
	f := &refreshHost{fakeHost: &fakeHost{}, results: make(chan refreshResult, 2), started: make(chan struct{}, 2), viewer: "viewer"}
	f.results <- refreshResult{items: []forge.HostedRepository{old}}
	before := newHostingRepositories
	newHostingRepositories = func(string, []string) hostingRepositories { return f }
	t.Cleanup(func() { newHostingRepositories = before })
	o := &cloneTestOpener{started: make(chan cloneAttempt, 1), release: make(chan error, 1)}
	h := cloneTestApp(t, o)
	openCheckout(t, h)
	d := h.app.clonePicker.github
	h.app.selectGitHubRepo(d, old)
	d.ssh.Set(true)
	d.destination.Set(filepath.Join(h.app.cloneParent, "custom"))
	d.ref.Set("feature/topic")
	d.expanded.Set(true)
	d.alias.Set("alias")
	d.group.Set("group")
	h.app.clonePicker.query = "project"
	h.app.clonePicker.loading = true
	h.app.submitGitHubClone(nil, d)
	h.app.clonePicker.loading = false
	select {
	case <-o.started:
		t.Fatal("loading allowed a selected repository to start cloning")
	default:
	}
	f.waitStarted(t)
	h.app.loadClonePicker()
	f.waitStarted(t)
	current := h.app.clonePicker.github
	if current == d || !h.app.clonePicker.loading || current.item.FullName != "" {
		t.Fatal("refresh exposed the old selection before confirmation")
	}
	h.app.selectGitHubRepo(current, updated)
	h.app.submitGitHubClone(nil, current)
	select {
	case <-o.started:
		t.Fatal("refresh allowed a clone to start")
	default:
	}
	f.results <- refreshResult{items: []forge.HostedRepository{updated}}
	h.waitFor(t, "refresh", func() bool { return !h.app.clonePicker.loading })
	if current.item != updated || current.ref.Peek() != "feature/topic" || current.destination.Peek() != filepath.Join(h.app.cloneParent, "custom") ||
		!current.ssh.Peek() || !current.expanded.Peek() || current.alias.Peek() != "alias" || current.group.Peek() != "group" || h.app.clonePicker.query != "project" {
		t.Fatal("refresh lost draft state or retained stale repository metadata")
	}
	if h.app.settings.CloneOverSSH {
		t.Fatal("refresh changed the global SSH preference")
	}
	h.app.closeClonePicker()
	f.results <- refreshResult{items: []forge.HostedRepository{old}}
	h.app.loadClonePicker()
	h.waitFor(t, "new page", func() bool { return !h.app.clonePicker.loading })
	if h.app.clonePicker.github.ssh.Peek() || h.app.clonePicker.github.item.FullName != "" {
		t.Fatal("new page inherited the previous SSH selection")
	}
}

func TestGitHubPickerRefreshRejectsUnconfirmedDraft(t *testing.T) {
	old := checkoutRepo("octo/project")
	for _, tc := range []struct {
		name          string
		item          forge.HostedRepository
		err           error
		changeAccount bool
		changeViewer  bool
	}{
		{name: "missing", item: checkoutRepo("octo/other")},
		{name: "missing protocol", item: forge.HostedRepository{FullName: old.FullName, HTTPS: old.HTTPS}},
		{name: "invalid protocol target", item: forge.HostedRepository{FullName: old.FullName, SSH: "git@github.com:other/project.git"}},
		{name: "read failure", item: old, err: errors.New("read failed")},
		{name: "changed account", item: old, changeAccount: true},
		{name: "changed cli viewer", item: old, changeViewer: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &refreshHost{fakeHost: &fakeHost{}, results: make(chan refreshResult, 2), started: make(chan struct{}, 2), viewer: "viewer"}
			f.results <- refreshResult{items: []forge.HostedRepository{old}}
			before := newHostingRepositories
			newHostingRepositories = func(string, []string) hostingRepositories { return f }
			t.Cleanup(func() { newHostingRepositories = before })
			h := cloneTestApp(t, fakeOpener{})
			openCheckout(t, h)
			d := h.app.clonePicker.github
			h.app.selectGitHubRepo(d, old)
			d.ssh.Set(true)
			f.waitStarted(t)
			if tc.changeViewer {
				f.viewer = "different-viewer"
			}
			h.app.loadClonePicker()
			f.waitStarted(t)
			if tc.changeAccount {
				h.app.clonePicker.source = "different-account"
			}
			f.results <- refreshResult{items: []forge.HostedRepository{tc.item}, err: tc.err}
			h.waitFor(t, "refresh", func() bool { return !h.app.clonePicker.loading })
			current := h.app.clonePicker.github
			if tc.changeAccount {
				if current != nil {
					t.Fatal("invalid account retained a checkout draft")
				}
				return
			}
			if current == nil || current.item.FullName != "" || current.ssh.Peek() {
				t.Fatal("unconfirmed selection or SSH state was restored")
			}
		})
	}
}

func TestGitHubPickerFailedCloneRestoresSelectedRow(t *testing.T) {
	item := checkoutRepo("octo/project")
	f := &checkoutFixture{fakeHost: &fakeHost{pages: [][]forge.HostedRepository{{item}}}}
	f.install(t)
	o := &cloneTestOpener{started: make(chan cloneAttempt, 1), release: make(chan error, 1)}
	h := cloneTestApp(t, o)
	openCheckout(t, h)
	if err := h.tester.Click("Choose octo/project"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if err := h.tester.Click("Clone and open"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-o.started:
	case <-time.After(3 * time.Second):
		t.Fatal("clone did not start")
	}
	o.release <- errors.New("clone failed")
	h.waitFor(t, "failed clone", func() bool { return h.app.state != stateCloning && h.app.cloneOpen })
	h.refresh()
	finishFrames(h.tester)
	button, ok := h.tester.AccessByRole(ui.RoleButton, "Choose octo/project")
	if !ok || !button.Checked {
		t.Fatal("repository button lost its selected state after remount")
	}
	row, ok := h.tester.AccessByRole(ui.RoleListItem, "project")
	if !ok || !row.Selected {
		t.Fatalf("row after remount: present=%v selected=%v", ok, row.Selected)
	}
}
