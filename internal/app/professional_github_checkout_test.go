package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/egoist/mygo/ui"
)

type checkoutFixture struct {
	*fakeHost
	refs func(context.Context, string) ([]string, []string, error)
	next []forge.HostedRepository
}

func (f *checkoutFixture) GitHubRefs(ctx context.Context, name string) ([]string, []string, error) {
	if f.refs != nil {
		return f.refs(ctx, name)
	}
	return []string{"feat/professional-workflow", "main"}, []string{"v0.1.4", "v0.1.3"}, nil
}
func (f *checkoutFixture) GitHubListFrom(ctx context.Context, offset int, found func([]forge.HostedRepository)) (bool, error) {
	if offset != len(f.pages[0]) {
		return false, errors.New("incorrect cursor")
	}
	found(f.next)
	return false, nil
}
func (f *checkoutFixture) install(t *testing.T) {
	t.Helper()
	before := newHostingRepositories
	newHostingRepositories = func(string, []string) hostingRepositories { return f }
	t.Cleanup(func() { newHostingRepositories = before })
}
func checkoutRepo(name string) forge.HostedRepository {
	return forge.HostedRepository{FullName: name, HTTPS: "https://github.com/" + name + ".git", SSH: "git@github.com:" + name + ".git", DefaultBranch: "main"}
}
func openCheckout(t *testing.T, h *harness) {
	t.Helper()
	h.app.pathUserData = ""
	h.app.settings.HostingSource = "cli/github"
	h.app.cloneParent = t.TempDir()
	if err := h.tester.Click(tr("Clone repository")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	h.waitFor(t, "github.com", func() bool { return !h.app.clonePicker.loading && len(h.app.clonePicker.items) > 0 })
}
func TestProfessionalGitHubCheckoutStaysInline(t *testing.T) {
	fixture := &checkoutFixture{fakeHost: &fakeHost{pages: [][]forge.HostedRepository{{checkoutRepo("misswell/ugitgo")}}}}
	fixture.install(t)
	o := &cloneTestOpener{started: make(chan cloneAttempt, 1), release: make(chan error, 1)}
	h := cloneTestApp(t, o)
	h.tester.Resize(1024, 660)
	h.refresh()
	openCheckout(t, h)
	click := func(name string) {
		t.Helper()
		if err := h.tester.Click(name); err != nil {
			t.Fatal(err)
		}
		h.refresh()
	}
	confirm, ok := h.tester.AccessByRole(ui.RoleButton, "Clone and open")
	if !ok || !confirm.Disabled {
		t.Fatal("unselected checkout was enabled")
	}
	click("Choose misswell/ugitgo")
	d := h.app.clonePicker.github
	h.waitFor(t, "load refs", func() bool { return d != nil && !d.reading && len(d.tags) == 2 })
	if d.ref.Peek() != "main" || d.destination.Peek() != filepath.Join(h.app.cloneParent, "ugitgo") {
		t.Fatal("wrong default ref or destination")
	}
	if _, ok := h.tester.Find("Remote repository URL"); ok {
		t.Fatal("selection unexpectedly switched to URL form")
	}
	click("Check out branch/tag")
	if !h.tester.HasText("Branches") || !h.tester.HasText("Tags") {
		t.Fatal("missing ref groups")
	}
	click("v0.1.4")
	if d.ref.Peek() != "v0.1.4" {
		t.Fatal("tag selection failed")
	}
	select {
	case <-o.started:
		t.Fatal("selecting started a clone")
	default:
	}
	click("Clone and open")
	select {
	case attempt := <-o.started:
		got := attempt.options
		if got.URL != "https://github.com/misswell/ugitgo.git" || got.Branch != "v0.1.4" || got.Destination != filepath.Join(h.app.cloneParent, "ugitgo") || !got.RecurseSubmodules {
			t.Fatalf("unexpected clone options: %+v", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("clone did not start: %s", h.app.cloneError)
	}
	o.release <- errors.New("test refusal")
	h.waitFor(t, "failed clone", func() bool { return h.app.state != stateCloning && h.app.cloneOpen })
	h.refresh()
	if !h.app.currentGitHubDraft(d) || h.app.cloneError == "" || d.ref.Peek() != "v0.1.4" || h.app.cloneURL != "" {
		t.Fatal("failed clone did not restore GitHub selection and independent URL draft")
	}
	if _, shown := h.tester.AccessByRole(ui.RoleDialog, "Clone remote repository"); shown {
		t.Fatal("URL modal covered the GitHub retry")
	}
	occupied := t.TempDir()
	if err := os.WriteFile(filepath.Join(occupied, "keep"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	d.destination.Set(occupied)
	h.refresh()
	h.waitFor(t, "inline occupied directory warning", func() bool { return d.occupied == occupied })
	if b, ok := h.tester.AccessByRole(ui.RoleButton, "Clone and open"); !ok || !b.Disabled {
		t.Fatal("occupied path allowed submission")
	}
	finishFrames(h.tester)
	if !h.tester.HasText("Choose a new or empty destination folder.") || !h.app.currentGitHubDraft(d) || d.ref.Peek() != "v0.1.4" || d.destination.Peek() != occupied {
		t.Fatal("nonempty directory lost inline retry")
	}
	if _, shown := h.tester.Find("Remote repository URL"); shown {
		t.Fatal("unexpected classic modal")
	}
	select {
	case <-o.started:
		t.Fatal("started a second clone into an occupied directory")
	default:
	}
	d.destination.Set(filepath.Join(occupied, "another"))
	h.refresh()
	finishFrames(h.tester)
	if b, ok := h.tester.AccessByRole(ui.RoleButton, "Clone and open"); !ok || b.Disabled || d.occupied != "" {
		t.Fatal("editing the path did not restore submission")
	}
}

func TestProfessionalGitHubCheckoutCancellationAndPaging(t *testing.T) {
	first, second := checkoutRepo("octo/one"), checkoutRepo("octo/two")
	canceled, started := make(chan struct{}), make(chan struct{})
	f := &checkoutFixture{fakeHost: &fakeHost{pages: [][]forge.HostedRepository{{first}}, more: true}, next: []forge.HostedRepository{first, second}}
	f.refs = func(ctx context.Context, name string) ([]string, []string, error) {
		if name == first.FullName {
			close(started)
			<-ctx.Done()
			close(canceled)
			return []string{"expired"}, nil, nil
		}
		return []string{"main"}, []string{"test"}, nil
	}
	f.install(t)
	h := cloneTestApp(t, fakeOpener{})
	openCheckout(t, h)
	d := h.app.clonePicker.github
	h.app.readClonePicker(true)
	h.waitFor(t, "continued page", func() bool { return !h.app.clonePicker.loading })
	if len(h.app.clonePicker.items) != 2 || h.app.clonePicker.offset != 3 {
		t.Fatal("repeated repo or lost cursor")
	}
	h.app.selectGitHubRepo(d, first)
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("lookup did not start")
	}
	d.destination.Set(filepath.Join(h.app.cloneParent, "custom", "one"))
	h.app.selectGitHubRepo(d, second)
	select {
	case <-canceled:
	case <-time.After(2 * time.Second):
		t.Fatal("obsolete lookup not canceled")
	}
	h.waitFor(t, "second ref", func() bool { return !d.reading })
	if len(d.branches) != 1 || d.branches[0] != "main" || d.destination.Peek() != filepath.Join(h.app.cloneParent, "custom", "two") {
		t.Fatal("stale branch or lost parent")
	}
	if err := h.tester.Click("URL (Git)"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if h.app.currentGitHubDraft(d) || h.app.cloneURL != "" || h.app.cloneBranch != "" {
		t.Fatal("cross-tab draft leak")
	}
}
func TestProfessionalGitHubCheckoutScreens(t *testing.T) {
	before := currentLanguage
	t.Cleanup(func() { currentLanguage = before })
	f := &checkoutFixture{fakeHost: &fakeHost{pages: [][]forge.HostedRepository{{checkoutRepo("misswell/ugitgo")}}}}
	f.install(t)
	h := cloneTestApp(t, fakeOpener{})
	h.app.settings.Language = "zh-Hans"
	h.tester.Resize(1866, 1050)
	h.refresh()
	openCheckout(t, h)
	d := h.app.clonePicker.github
	h.app.selectGitHubRepo(d, h.app.clonePicker.items[0])
	d.destination.Set("/Users/demo/Code/ugitgo")
	h.waitFor(t, "selected", func() bool { return !d.reading })
	for _, size := range []struct {
		name string
		w, h float32
	}{{"wide", 1866, 1050}, {"compact", 1024, 660}} {
		h.tester.Resize(size.w, size.h)
		h.refresh()
		finishFrames(h.tester)
		search, sok := h.tester.Find(tr("Search repositories"))
		dest, dok := h.tester.Find(tr("Local or remote path"))
		ok, found := h.tester.Find(tr("Clone and open"))
		if !sok || !dok || !found || ok.W != 120 || ok.H != 25 || search.X != dest.X || search.X != ok.X || ok.Y+ok.H > size.h || dest.Y <= search.Y+search.H {
			t.Fatalf("layout %s: search=%+v destination=%+v submit=%+v", size.name, search, dest, ok)
		}
		hostedShot(t, "github-selected-"+size.name, h.tester)
	}
	if err := h.tester.Click(tr("Advanced clone options")); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	finishFrames(h.tester)
	hostedShot(t, "github-options", h.tester)
}
