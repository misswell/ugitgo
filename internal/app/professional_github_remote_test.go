package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/FleetingEcho/lazygitGo/internal/sshworkspace"
	"github.com/egoist/mygo/ui"
)

func gitHubRemoteTestProfile() sshworkspace.Profile {
	return sshworkspace.Profile{ID: "build", Name: "Build", Host: "build.invalid", Username: "dev", AuthMode: sshworkspace.AuthAgent}
}

func TestProfessionalGitHubRemoteCheckoutDispatch(t *testing.T) {
	f := &checkoutFixture{fakeHost: &fakeHost{pages: [][]forge.HostedRepository{{checkoutRepo("octo/rocket")}}}}
	f.install(t)
	local := &cloneTestOpener{started: make(chan cloneAttempt, 1)}
	h := cloneTestApp(t, local)
	h.tester.Resize(1280, 960)
	h.refresh()
	openCheckout(t, h)
	click := func(label string) {
		t.Helper()
		if err := h.tester.Click(tr(label)); err != nil {
			t.Fatal(err)
		}
		h.refresh()
	}
	click("Choose octo/rocket")
	a := h.app
	d := a.clonePicker.github
	h.waitFor(t, "refs", func() bool { return d != nil && !d.reading })
	a.cloneDestination = "/local/draft"
	click("Remote")
	d.destination.Set("~/projects/rocket")
	h.refresh()
	if !h.tester.HasText(tr("No SSH profiles yet")) || !h.tester.HasText(tr(remoteGitHubModules)) {
		t.Fatal("missing remote instructions")
	}
	if b, ok := h.tester.AccessByRole(ui.RoleButton, tr("Clone and open")); !ok || !b.Disabled {
		t.Fatal("missing SSH profile must disable confirmation")
	}
	page := -1
	a.openSettingsTab = func(p int) bool { page = p; return true }
	click(remoteManageSSH)
	if page != settingsPageSSHProfiles {
		t.Fatal("management did not open the SSH profile page")
	}
	p := gitHubRemoteTestProfile()
	a.settings.SSHProfiles = []sshworkspace.Profile{p}
	h.refresh()
	if d.profile.Peek() != "" {
		t.Fatal("a profile was selected without a user action")
	}
	click(remoteChooseSSH)
	click(gitHubSSHLabel(p))
	if d.profile.Peek() != p.ID || d.destination.Peek() != "~/projects/rocket" || a.cloneDestination != "/local/draft" {
		t.Fatal("selecting SSH changed a path or lost the choice")
	}
	click("Check out branch/tag")
	click("v0.1.4")
	click("Clone and open")
	if a.confirm == nil || a.confirm.confirmLabel != tr(remoteGitHubSkip) || a.cloneDestination != "/local/draft" {
		t.Fatal("default recursion must offer a one-click skip and restore the local draft")
	}
	a.cancelConfirm()
	h.refresh()
	if !d.remote.Peek() || d.profile.Peek() != p.ID || !a.cloneOpen || a.state == stateCloning {
		t.Fatal("cancelling skip confirmation left checkout")
	}
	click("Clone and open")
	d.destination.Set("~/projects/changed")
	click(remoteGitHubSkip)
	if a.confirm != nil || a.cloneError != "" || a.state == stateCloning {
		t.Fatal("a changed destination must invalidate the pending confirmation before dispatch")
	}
	d.destination.Set("~/projects/rocket")
	h.refresh()
	click("Clone and open")
	click(remoteGitHubSkip)
	if a.cloneError != tr(remoteGitHubTrust) || a.state == stateCloning || !a.cloneOpen || a.cloneDestination != "/local/draft" {
		t.Fatal("an opener without SSH must fail closed")
	}
	select {
	case <-local.started:
		t.Fatal("remote checkout used local Git")
	default:
	}
	a.settings.SSHProfiles[0].Host = "another.invalid"
	h.refresh()
	if d.profile.Peek() != "" {
		t.Fatal("changed host kept the previous selection")
	}
	click(remoteChooseSSH)
	click(gitHubSSHLabel(a.settings.SSHProfiles[0]))
	a.settings.SSHProfiles = nil
	h.refresh()
	if d.profile.Peek() != "" {
		t.Fatal("removed profile remained selected")
	}
}

func TestProfessionalGitHubRemoteGuardrails(t *testing.T) {
	for _, raw := range []string{"ssh://github.com/octo/rocket", "https://example.invalid/octo/rocket", "https://github.com@other.invalid/octo/rocket", "https://github.com/octo/rocket?x=1", "https://github.com/octo/other.git", "https://github.com/octo/rocket#main", "https://github.com/octo/%2erocket"} {
		if validGitHubRemoteURL(raw, "octo/rocket") {
			t.Errorf("accepted unselected or unsafe URL %q", raw)
		}
	}
	for _, dest := range []string{"", "/", "~", "~/", "./here", "/a/../b", "//host/path", "/a//b", "/a/b\n", "/a/$(id)", "/a;id", "C:\\repo"} {
		if validGitHubRemotePath(dest) {
			t.Errorf("accepted unsafe destination %q", dest)
		}
	}
	for _, ref := range []string{"-u", "../a", "a..b", "refs/heads/main", "broken\nref", "main;id", "$(id)", "a.lock", "x//y"} {
		if validGitHubRemoteBranch(ref) {
			t.Errorf("accepted unsafe ref %q", ref)
		}
	}
	p := gitHubRemoteTestProfile()
	a := newApp(fakeOpener{})
	reserved := p
	reserved.ID = "container.docker.one"
	for _, profiles := range [][]sshworkspace.Profile{{p, p}, {sshworkspace.ContainerProfile("docker", "one")}, {reserved}} {
		a.settings.SSHProfiles = profiles
		if len(a.gitHubSSHProfiles()) != 0 {
			t.Fatal("ambiguous or container profile exposed as an SSH target")
		}
	}
}

func TestProfessionalGitHubRemoteCloneOptions(t *testing.T) {
	a := newApp(fakeOpener{})
	p := gitHubRemoteTestProfile()
	a.settings.SSHProfiles = []sshworkspace.Profile{p}
	a.professionalHomeManagerOpen = true
	a.settings.EnabledHostingPlatforms = []string{"github.com"}
	source, _ := a.professionalGitHubSource("cli/github")
	var d *gitHubCloneDraft
	tt := ui.NewTester(func() {
		newUI()
		a.attachUI()
		d = newGitHubCloneDraft(source, false)
	}, 320, 240)
	defer tt.Close()
	tt.Frame()
	d.item = checkoutRepo("octo/rocket")
	d.remote.Set(true)
	d.profile.Set(p.ID)
	d.tags = []string{"v1.0.1"}
	a.clonePicker = clonePickerState{github: d, source: source.key, items: []forge.HostedRepository{d.item}}
	d.updatePath()
	p.DefaultRoot = "~/work"
	a.suggestGitHubRemoteFolder(d.profile, p)
	if d.destination.Peek() != "~/work/rocket" {
		t.Fatal("unmodified suggestion did not use the chosen host's remote root")
	}
	a.cloneURL, a.cloneDestination = d.item.HTTPS, d.destination.Peek()
	for _, single := range []bool{false, true} {
		for _, mode := range []repository.CloneMode{repository.CloneFull, repository.CloneShallow} {
			for _, ref := range []string{"", "topic/中文", "v1.0.1"} {
				a.cloneSingleBranch, a.cloneBranch, a.cloneDepth = single, ref, "12"
				a.cloneModeChoice = tr(cloneModeLabels[mode])
				d.ref.Set(ref)
				r, problem := a.gitHubRemoteRequest(p.ID)
				if problem != "" {
					t.Fatal(problem)
				}
				args := r.cloneArgs("/work/rocket")
				has := func(arg string) bool { return slices.Contains(args, arg) }
				shallow := mode == repository.CloneShallow
				if has("--single-branch") != single || has("--no-single-branch") != (shallow && !single) || has("--depth=12") != shallow ||
					has("--no-tags") || has("--branch="+ref) != (ref != "") || !has("--no-recurse-submodules") {
					t.Fatalf("wrong arguments for mode=%v single=%v ref=%q: %v", mode, single, ref, args)
				}
			}
		}
	}
	a.cloneModeChoice = tr(cloneModeLabels[repository.CloneBlobless])
	if _, problem := a.gitHubRemoteRequest(p.ID); problem != remoteGitHubOptions {
		t.Fatal("partial clone not rejected")
	}
	a.cloneModeChoice = tr(cloneModeLabels[repository.CloneFull])
	d.ssh.Set(true)
	if _, problem := a.gitHubRemoteRequest(p.ID); problem != remoteGitHubSource {
		t.Fatal("SSH source not rejected")
	}
	d.ssh.Set(false)
	d.item.Private = true
	a.clonePicker.items[0] = d.item
	if _, problem := a.gitHubRemoteRequest(p.ID); problem != remoteGitHubSource {
		t.Fatal("private source not rejected")
	}
}

func TestProfessionalGitHubRemoteTranslations(t *testing.T) {
	for _, lang := range i18n.Choices {
		if lang.Code == "en" {
			continue
		}
		for _, key := range []string{remoteChooseSSH, remoteManageSSH, remoteGitHubSource, remoteGitHubOptions, remoteGitHubModules, remoteGitHubSkip, remoteGitHubPath, remoteGitHubRef, remoteGitHubTrust, remoteGitHubFailed, remoteGitHubCheck, remoteGitHubChanged} {
			if got := i18n.Tr(key, lang.Code); got == key || strings.TrimSpace(got) == "" {
				t.Errorf("%s missing %q", lang.Code, key)
			}
		}
	}
}
