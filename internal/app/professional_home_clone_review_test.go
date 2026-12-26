package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalCloneShortcutRestoresParentAfterURLEdit(t *testing.T) {
	(&fakeHost{}).use(t)
	s, tt, updates := newShellTester(t, repository.Snapshot{})
	a := s.activeApp()
	parent := t.TempDir()
	a.pathUserData = t.TempDir()
	saveProfessionalClonePreferences(a.pathUserData, parent)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyO)
	// The helper types a URL before we dispatch the settings read.
	requireProfessionalCloneURLShortcut(t, s, tt)
	h := &harness{app: a, tester: tt, updates: updates}
	h.waitFor(t, "saved clone parent", func() bool { return a.cloneParent == parent })
	if a.cloneDestination != filepath.Join(parent, "project") || a.clonePicker.loading || a.clonePicker.open {
		t.Fatal("shortcut failed to combine the edited URL with the saved parent on the Git page")
	}
}

func TestProfessionalGitHubCLIListUsesPublicHost(t *testing.T) {
	before := newHostingRepositories
	t.Cleanup(func() { newHostingRepositories = before })
	called := false
	newHostingRepositories = func(provider string, env []string) hostingRepositories {
		called = true
		if provider != hostingProviderGitHub || len(env) != 1 || env[0] != "GH_HOST=github.com" {
			t.Fatal("CLI listing did not isolate the public host from inherited overrides")
		}
		return &fakeHost{}
	}
	a := newApp(fakeOpener{})
	source, ok := a.professionalGitHubSource("cli/github")
	if !ok {
		t.Fatal("missing CLI source")
	}
	if _, err := a.professionalGitHubRepositories(source); err != nil || !called {
		t.Fatal("CLI list failed to use the hosting client")
	}
}

func professionalGitHubRequiresAuthFixture() error {
	return &forge.AccessError{
		Hint: forge.HintSignInRejected,
		Err:  errors.New("gh: Requires authentication (HTTP 401)"),
	}
}

func TestProfessionalGitHubChineseWrapped401AfterPlatformAdd(t *testing.T) {
	previous := currentLanguage
	t.Cleanup(func() { currentLanguage = previous })
	(&fakeHost{err: professionalGitHubRequiresAuthFixture()}).use(t)
	h := cloneTestApp(t, fakeOpener{})
	h.app.settings.Language = "zh-Hans"
	h.app.pathUserData = t.TempDir()
	h.tester.Resize(1024, 660)
	h.refresh()
	click := func(label string) {
		t.Helper()
		clickProfessionalButton(t, h.tester, tr(label))
		h.refresh()
	}
	click("Clone repository")
	h.updates.waitForUpdate(t)
	h.refresh()
	click("Hosted services")
	if !h.tester.HasText("选择托管账户以浏览仓库。") {
		t.Fatal("missing localized hosting account guidance")
	}
	click("Add GitHub platform")
	h.waitFor(t, "localized gh response", func() bool {
		return !h.app.clonePicker.loading && h.app.clonePicker.err != ""
	})
	const raw = "gh: Requires authentication (HTTP 401)"
	const wrapped = "登录凭据被拒绝。请在代码托管设置中更新令牌，或重新登录。 " + raw
	const prompt = "登录github.com，访问你的代码仓库"
	if h.app.clonePicker.source != "cli/github" || h.app.clonePicker.err != wrapped || !professionalGitHubCLINeedsLogin(raw) {
		t.Fatal("did not exercise the localized GitHub CLI authentication response")
	}
	if !h.tester.HasText(prompt) || h.tester.HasText(tr("Could not load GitHub repositories")) ||
		strings.Contains(strings.Join(h.tester.Texts(), " "), "登录凭据被拒绝") || h.tester.HasText(raw) || h.tester.HasText(wrapped) {
		t.Fatal("signed-out CLI should show the login prompt without the access diagnostic")
	}
	if _, retry := h.tester.Find(tr("Try again")); retry {
		t.Fatal("signed-out CLI offered a retry action")
	}
	login := professionalButtonBounds(t, h.tester, "登录")
	if login.X+login.W != 1004 {
		t.Fatalf("login button lost the right inset: %+v", login)
	}

	// The identical response for a named profile must keep its diagnostic
	// and retry action. Switch only the displayed identity, without secrets.
	h.app.settings.HostingAccounts = []hostingAccount{{ID: "saved", Name: "Saved", Provider: hostingProviderGitHub, URL: "https://github.com"}}
	h.app.clonePicker.source = "saved"
	h.refresh()
	if h.tester.HasText(prompt) || !h.tester.HasText(wrapped) || !h.tester.HasText(tr("Could not load GitHub repositories")) {
		t.Fatal("a named account's rejection was mistaken for a signed-out CLI")
	}
	professionalButtonBounds(t, h.tester, tr("Try again"))
	if _, login := h.tester.Find("登录"); login {
		t.Fatal("named profile exposed CLI sign-in")
	}
}

func TestProfessionalGitHubSignedOutAndEmptyStates(t *testing.T) {
	signedOut := fmt.Errorf("%w: authenticate gh with 'gh auth login', then retry", repository.ErrPullRequestSetup)
	const prompt = "Sign in to github.com to access your repositories"
	const empty = "This account has no repositories"
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"signed out", signedOut},
		{"network", errors.New("gh: network unreachable")},
		{"rejected credentials", &forge.AccessError{Hint: forge.HintSignInRejected, Err: errors.New("gh: Bad credentials (HTTP 401)")}},
		{"mixed 401", &forge.AccessError{Hint: forge.HintSignInRejected, Err: errors.New("gh: Requires authentication (HTTP 401)\nConnection timed out")}},
		{"other 401", errors.New("gh: Unauthorized (HTTP 401)")},
		{"missing CLI", fmt.Errorf("%w: install gh, then authenticate it with 'gh auth login'", repository.ErrPullRequestSetup)},
		{"mixed diagnostic", fmt.Errorf("%w. Connection timed out", signedOut)},
		{"no repositories", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			(&fakeHost{err: tc.err}).use(t)
			h := cloneTestApp(t, fakeOpener{})
			h.app.pathUserData = ""
			h.app.settings.EnabledHostingPlatforms = []string{"github.com"}
			h.tester.Resize(1024, 660)
			h.refresh()
			click := func(name string) {
				t.Helper()
				if err := h.tester.Click(name); err != nil {
					t.Fatal(err)
				}
				h.refresh()
			}
			click("Clone repository")
			h.waitFor(t, "GitHub list result", func() bool {
				return h.app.clonePicker.source == "cli/github" && !h.app.clonePicker.loading
			})
			login, hasLogin := h.tester.AccessNamed("Sign in")
			_, retry := h.tester.Find("Try again")
			if tc.err == nil {
				if !h.tester.HasText(empty) || hasLogin || retry || h.tester.HasText(prompt) {
					t.Fatal("an empty account should have an empty list without an authentication prompt")
				}
				return
			}
			if h.tester.HasText(empty) {
				t.Fatal("a failed list was shown as an empty account")
			}
			if tc.err != signedOut {
				if !retry || !h.tester.HasText(tc.err.Error()) || h.tester.HasText(prompt) {
					t.Fatal("a real failure lost its diagnostic or retry action")
				}
				return
			}
			checkPrompt := func() {
				t.Helper()
				if !h.tester.HasText(prompt) || h.tester.HasText("Could not load GitHub repositories") ||
					h.tester.HasText(repository.ErrPullRequestSetup.Error()) || h.tester.HasText("gh auth login") {
					t.Fatal("signed-out page must show just the localized prompt and login action")
				}
				if _, ok := h.tester.Find("Try again"); ok {
					t.Fatal("signed-out page offered a redundant retry")
				}
			}
			checkPrompt()
			if !hasLogin || login.Offscreen || login.Bounds.X+login.Bounds.W != 1004 {
				t.Fatalf("login action not at the right inset: %+v", login)
			}
			click("Sign in")
			if !h.tester.HasText("github.com requires authentication through your browser.") {
				t.Fatal("browser confirmation is missing")
			}
			click("Cancel")
			if h.tester.HasText("Sign in with your browser") || h.app.clonePicker.loading {
				t.Fatal("cancel did not return to the idle GitHub page")
			}
			checkPrompt()
		})
	}
}

func TestProfessionalClonePickerRejectsSavedCredentialFailure(t *testing.T) {
	host := &fakeHost{err: errors.New("unexpected repository lookup")}
	host.use(t)
	h := cloneTestApp(t, fakeOpener{})
	h.app.sshSecretBackend = &fakeSSHKeychain{fail: true}
	h.app.settings.HostingAccounts = []hostingAccount{{ID: "saved", Provider: hostingProviderGitHub, URL: "https://github.com"}}
	h.app.openCloneForm()
	h.app.professionalHomeManagerOpen = true
	h.app.clonePicker.source = "saved"
	h.app.openClonePicker()
	h.waitFor(t, "account dialog failure", func() bool { return !h.app.clonePicker.loading })
	if !strings.Contains(h.app.clonePicker.err, "SSH system keychain is unavailable") || host.provider != "" {
		t.Fatal("professional account dialog fell back to a different identity")
	}
}

func TestProfessionalClonePickerUsesEditedParent(t *testing.T) {
	a := newApp(fakeOpener{})
	a.professionalHomeManagerOpen = true
	a.clonePicker.source = "cli/github"
	a.settings.HostingSource = a.clonePicker.source
	parent := t.TempDir()
	a.cloneDestination = filepath.Join(parent, "edited")
	a.cloneDestinationManual = true
	a.chooseHostedRepository(hostedFixtures()[0])
	if a.cloneDestination != filepath.Join(parent, "rocket") || a.cloneDestinationManual {
		t.Fatal("choosing another URL did not replace the edited leaf under the new parent")
	}
}
