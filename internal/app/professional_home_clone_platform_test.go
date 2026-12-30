package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalClonePlatformFreshHostedAndExplicitAdd(t *testing.T) {
	host := &fakeHost{err: errors.New("gh: not signed in")}
	host.use(t)
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = t.TempDir()
	// A discoverable gh executable is not permission to contact GitHub.
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	h.app.settings.HostingToolPaths = bin
	h.tester.Resize(1024, 660)
	h.refresh()
	click := func(label string) {
		t.Helper()
		clickProfessionalButton(t, h.tester, label)
		h.refresh()
	}
	click("Clone repository")
	h.updates.waitForUpdate(t) // let the empty clone preferences arrive
	h.refresh()
	if _, shown := h.tester.AccessByRole(ui.RoleButton, "github.com"); shown {
		t.Fatal("the unconfigured GitHub platform was offered as an enabled source")
	}
	if _, ok := h.tester.Find("Add GitHub platform"); !ok {
		t.Fatal("fresh installation did not start on the offline hosted platform chooser")
	}
	for _, label := range []string{"URL (Git)", "URL (SVN)", "Hosted services"} {
		professionalButtonBounds(t, h.tester, label)
	}
	click("URL (Git)")
	if _, ok := h.tester.Find("Remote repository URL"); !ok {
		t.Fatal("URL clone unavailable")
	}
	click("Hosted services")
	host.mu.Lock()
	called := host.provider != ""
	host.mu.Unlock()
	if called || h.app.clonePicker.loading || h.app.clonePicker.source != "" || h.app.clonePicker.cancel != nil {
		t.Fatal("opening Clone or Hosted services queried a host without an account choice")
	}
	click("Add GitHub platform")
	h.waitFor(t, "explicit GitHub platform", func() bool {
		return !h.app.clonePicker.loading && h.tester.HasText("Sign in to github.com to access your repositories")
	})
	hosted := professionalButtonBounds(t, h.tester, "Hosted services")
	github := professionalButtonBounds(t, h.tester, "github.com")
	git := professionalButtonBounds(t, h.tester, "URL (Git)")
	svn := professionalButtonBounds(t, h.tester, "URL (SVN)")
	if hosted.Y+hosted.H > github.Y || github.Y+github.H > git.Y || git.Y+git.H > svn.Y {
		t.Fatalf("clone sidebar order: hosted=%+v github=%+v git=%+v svn=%+v", hosted, github, git, svn)
	}
	professionalButtonBounds(t, h.tester, "Sign in")
	saved := loadAppSettings(h.app.pathUserData)
	if !slices.Equal(saved.EnabledHostingPlatforms, []string{"github.com"}) || len(saved.HostingAccounts) != 0 ||
		saved.HostingSource != "" || h.app.clonePicker.source != "cli/github" {
		t.Fatal("adding the platform should persist only the platform and offer the CLI identity")
	}
	click("Hosted services")
	if _, ok := h.tester.Find("Add GitHub platform"); ok {
		t.Fatal("an enabled platform was offered a second time")
	}
	for _, label := range []string{"Choose account", "Manage Git hosting settings"} {
		professionalButtonBounds(t, h.tester, label)
	}
}

func TestProfessionalClonePlatformLegacyAndProfiles(t *testing.T) {
	a := newApp(fakeOpener{})
	a.pathUserData = t.TempDir()
	a.settings.HostingSource = "cli/github"
	a.saveSettings()
	a.settings = loadAppSettings(a.pathUserData)
	if !a.professionalGitHubEnabled() || !slices.Equal(a.settings.EnabledHostingPlatforms, []string{"github.com"}) {
		t.Fatal("legacy GitHub CLI selection was not migrated")
	}
	a.setProfessionalGitHubEnabled(false)
	a.settings = loadAppSettings(a.pathUserData)
	if a.professionalGitHubEnabled() || a.settings.HostingSource != "cli/github" || a.settings.EnabledHostingPlatforms == nil {
		t.Fatal("explicit hide did not survive restart or removed the CLI identity")
	}
	for _, tc := range []struct {
		provider, url string
		enabled       bool
	}{
		{hostingProviderGitHub, "https://github.enterprise.example", false},
		{hostingProviderGitLab, "https://github.com", false},
		{hostingProviderGitHub, "https://github.com", true},
	} {
		a.settings.HostingAccounts = []hostingAccount{{ID: "saved", Provider: tc.provider, URL: tc.url}}
		if a.professionalGitHubEnabled() != tc.enabled {
			t.Fatalf("wrong automatic visibility for %s %s", tc.provider, tc.url)
		}
	}
	a.settings.HostingAccounts = nil
	if a.professionalGitHubEnabled() {
		t.Fatal("removing the last saved profile lost the previous visibility choice")
	}
}

func TestProfessionalClonePlatformSettingsSync(t *testing.T) {
	host := &fakeHost{}
	host.use(t)
	s, tt, updates := newShellTester(t, repository.Snapshot{})
	t.Cleanup(s.shutdown)
	home := s.activeTab()
	home.app.settings.HostingSource = "cli/gitlab"
	s.showSettingsTab(home.app, professionalSettingsPageAccount)
	updates.pump(t, tt, "platform settings", func() bool {
		_, ok := professionalControlInfo(tt, tr("Add GitHub platform"))
		return ok
	})
	page := s.activeApp()
	for _, enabled := range []bool{true, false} {
		label, next := tr("Add GitHub platform"), tr("Hide GitHub platform")
		if !enabled {
			label, next = next, label
		}
		clickProfessionalButton(t, tt, label)
		finishFrames(tt)
		professionalButtonBounds(t, tt, next)
		if tt.HasText(tr("GitHub is available in Clone. Sign in there to browse your repositories.")) != enabled {
			t.Fatal("platform guidance did not follow the visibility setting")
		}
		if page.hostingAccess.open || page.hostingAccess.editing || len(page.settings.HostingAccounts) != 0 ||
			len(page.settings.HostingBindings) != 0 || page.settings.HostingSource != "cli/gitlab" {
			t.Fatal("platform toggle changed account, binding or editor state")
		}
		if page.professionalGitHubEnabled() != enabled || home.app.professionalGitHubEnabled() != enabled ||
			slices.Contains(s.settings.EnabledHostingPlatforms, "github.com") != enabled {
			t.Fatal("platform change was not shared with the shell and the inactive home tab")
		}
		home.app.saveSettings()
		saved := loadAppSettings(s.pathUserData)
		if slices.Contains(saved.EnabledHostingPlatforms, "github.com") != enabled || saved.HostingSource != "cli/gitlab" {
			t.Fatal("inactive tab overwrote the platform setting or last account")
		}
	}
	host.mu.Lock()
	defer host.mu.Unlock()
	if host.provider != "" {
		t.Fatal("changing platform visibility in settings queried repositories")
	}
}

func TestProfessionalClonePlatformHiddenCancelsRead(t *testing.T) {
	host := &professionalBlockingHost{started: make(chan struct{}), canceled: make(chan struct{})}
	before := newHostingRepositories
	newHostingRepositories = func(string, []string) hostingRepositories { return host }
	t.Cleanup(func() { newHostingRepositories = before })
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = ""
	h.app.settings.EnabledHostingPlatforms = []string{"github.com"}
	clickProfessionalButton(t, h.tester, "Clone repository")
	h.refresh()
	select {
	case <-host.started:
	case <-time.After(2 * time.Second):
		t.Fatal("enabled GitHub page did not start reading")
	}
	h.app.clonePicker.items = hostedFixtures()[:1]
	h.app.settings.EnabledHostingPlatforms = []string{}
	h.refresh()
	select {
	case <-host.canceled:
	case <-time.After(2 * time.Second):
		t.Fatal("hiding GitHub did not cancel its read")
	}
	if _, ok := h.tester.Find("Remote repository URL"); !ok || h.app.clonePicker.loading ||
		h.app.clonePicker.source != "" || len(h.app.clonePicker.items) != 0 {
		t.Fatal("hidden platform retained stale repositories or did not return to URL")
	}
}

func TestProfessionalClonePlatformTranslations(t *testing.T) {
	for _, lang := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for _, key := range []string{"Choose a hosting account to browse repositories.", "Add GitHub platform", "Hide GitHub platform", "GitHub is available in Clone. Sign in there to browse your repositories."} {
			if translated := i18n.Tr(key, lang); translated == "" || translated == key {
				t.Errorf("missing %s translation of %q", lang, key)
			}
		}
	}
}

func TestProfessionalClonePlatformRemovedProfileDuringPreferences(t *testing.T) {
	host := &fakeHost{}
	host.use(t)
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = t.TempDir()
	h.app.sshSecretBackend = &fakeSSHKeychain{}
	h.app.settings.EnabledHostingPlatforms = []string{"github.com"}
	h.app.settings.HostingAccounts = []hostingAccount{{ID: "removed", Provider: hostingProviderGitHub, URL: "https://github.com"}}
	clickProfessionalButton(t, h.tester, "Clone repository")
	h.refresh()
	if !h.app.clonePicker.loading || h.app.clonePicker.source != "removed" {
		t.Fatal("the initial read did not retain the saved identity")
	}
	// The platform stays enabled, but the selected account disappears before
	// the UI thread receives the stored clone preferences.
	h.app.settings.HostingAccounts = nil
	h.updates.waitForUpdate(t)
	h.refresh()
	professionalButtonBounds(t, h.tester, "github.com")
	if _, ok := h.tester.Find("Remote repository URL"); !ok || h.app.clonePicker.source != "" || h.app.clonePicker.loading {
		t.Fatal("losing the saved profile silently selected another identity")
	}
	host.mu.Lock()
	defer host.mu.Unlock()
	if host.provider != "" {
		t.Fatal("removing a profile caused a request under another identity")
	}
}
