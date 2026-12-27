package app

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestGitHubCloneAuthSelection(t *testing.T) {
	a, chain := hostingProfileTestApp(
		hostingAccount{ID: "personal", Name: "Personal", Provider: hostingProviderGitHub, URL: "https://github.com"},
		hostingAccount{ID: "work", Name: "Work", Provider: hostingProviderGitHub, URL: "https://github.com"},
	)
	work, ok := a.professionalGitHubSource("work")
	if !ok {
		t.Fatal("missing saved GitHub source")
	}
	item := forge.HostedRepository{FullName: "org/demo", HTTPS: "https://github.com/org/demo.git", SSH: "git@github.com:org/demo.git"}
	if prepare, err := a.gitHubCloneAuth(work, item, false); err != nil || prepare != nil {
		t.Fatal("public clone requested authentication")
	}
	item.Private = true
	if prepare, err := a.gitHubCloneAuth(work, item, true); err != nil || prepare != nil {
		t.Fatal("SSH must use the user's keys")
	}
	cli, _ := a.professionalGitHubSource("cli/github")
	if prepare, err := a.gitHubCloneAuth(cli, item, false); err != nil || prepare == nil {
		t.Fatal("explicit CLI selection lost when saved profiles exist")
	}
	other := item
	other.HTTPS = "https://github.com/other/demo.git"
	if prepare, err := a.gitHubCloneAuth(work, other, false); err == nil || prepare != nil {
		t.Fatal("accepted a different repository")
	}
	stale := work
	stale.key = "personal"
	if prepare, err := a.gitHubCloneAuth(stale, item, false); err == nil || prepare != nil {
		t.Fatal("accepted a changed profile ID")
	}
	chain.fail = true
	prepare, err := a.gitHubCloneAuth(work, item, false)
	if err != nil || prepare == nil {
		t.Fatal("selection must not read the keychain")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	opts := repository.CloneOptions{URL: item.HTTPS, Destination: t.TempDir(), RecurseSubmodules: true}
	wrong := opts
	wrong.URL = other.HTTPS
	if !errors.Is(prepare(ctx, &wrong), repository.ErrGitHubCloneTarget) {
		t.Fatal("worker accepted a substituted target")
	}
	if runtime.GOOS == "windows" {
		if !errors.Is(prepare(ctx, &opts), repository.ErrGitHubCloneScope) {
			t.Fatal("unsupported transport did not fail closed")
		}
		return
	}
	if err := prepare(ctx, &opts); err == nil || err.Error() != "Could not read saved GitHub credentials" {
		t.Fatal("keychain error lost or leaked")
	}
	chain.fail = false
	a.settings.HostingSource = "personal"
	personal, _ := a.professionalGitHubSource("personal")
	for _, ref := range []string{string(hostingSecretRef(personal.account)), string(legacyHostingSecretRef(work.account))} {
		if err := chain.Set(ref, []byte("other-profile")); err != nil {
			t.Fatal(err)
		}
	}
	if prepare(ctx, &opts) == nil {
		t.Fatal("fell back to another profile or legacy credentials")
	}
	const marker = "fake-work-credential"
	ref := string(hostingSecretRef(work.account))
	if err := chain.Set(ref, []byte(marker)); err != nil {
		t.Fatal(err)
	}
	if err := prepare(ctx, &opts); err != nil {
		t.Fatal("selected keychain profile was not read by worker")
	}
	if opts.URL != item.HTTPS || strings.Contains(fmt.Sprintf("%+v %#v", opts, opts), marker) {
		t.Fatal("credential leaked to clone options")
	}
	mu, session := a.sshSessionSecretState()
	mu.Lock()
	*session = map[string]string{ref: ""}
	mu.Unlock()
	fresh := repository.CloneOptions{URL: item.HTTPS}
	if prepare(ctx, &fresh) == nil {
		t.Fatal("session tombstone did not suppress keychain")
	}
}

func TestGitHubCloneAuthTranslations(t *testing.T) {
	for _, lang := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for _, err := range []error{repository.ErrGitHubCloneTarget, repository.ErrGitHubCloneFailed, repository.ErrGitHubCloneScope, repository.ErrCloneSubmodules} {
			if s := i18n.Translations[lang][err.Error()]; s == "" || s == err.Error() {
				t.Errorf("missing %s translation for %v", lang, err)
			}
		}
	}
}
