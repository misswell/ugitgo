package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalCloneURLDerivesDestinationAndPreservesEditedParent(t *testing.T) {
	(&fakeHost{}).use(t)
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = ""
	h.app.cloneParent = t.TempDir()
	h.tester.Click("Clone repository")
	h.refresh()
	if err := h.tester.Click("URL (Git)"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if err := h.tester.Click("Remote repository URL"); err != nil {
		t.Fatal(err)
	}
	h.tester.Type("https://github.com/example/first.git")
	h.refresh()
	if got, want := h.app.cloneDestination, filepath.Join(h.app.cloneParent, "first"); got != want {
		t.Fatalf("destination %q, want %q", got, want)
	}
	parent := t.TempDir()
	h.app.cloneDestination = filepath.Join(parent, "custom")
	h.app.cloneDestinationManual = true
	h.app.cloneURL = "git@github.com:example/second.git"
	h.app.updateProfessionalCloneDestination()
	if got, want := h.app.cloneDestination, filepath.Join(parent, "second"); got != want {
		t.Fatalf("SSH destination %q, want %q", got, want)
	}
	h.app.cloneURL = ""
	h.app.updateProfessionalCloneDestination()
	h.refresh()
	if h.app.cloneDestination != parent {
		t.Fatalf("cleared destination %q, want %q", h.app.cloneDestination, parent)
	}
	if err := h.tester.Click("Clone and open"); err == nil && h.app.state == stateCloning {
		t.Fatal("empty URL started a clone")
	}
}

func TestProfessionalGitHubListsAndChoosesHostedRepository(t *testing.T) {
	host := &fakeHost{pages: [][]forge.HostedRepository{hostedFixtures()[:2]}}
	host.use(t)
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = ""
	h.app.cloneParent = t.TempDir()
	h.app.settings.HostingSource = "cli/github"
	h.tester.Click("Clone repository")
	h.refresh()
	h.waitFor(t, "GitHub repositories", func() bool { return !h.app.clonePicker.loading && len(h.app.clonePicker.items) == 2 })
	if h.app.clonePicker.source != "cli/github" {
		t.Fatalf("source %q", h.app.clonePicker.source)
	}
	if err := h.tester.Click("Search repositories"); err != nil {
		t.Fatal(err)
	}
	h.tester.Type("rocket")
	h.refresh()
	if h.tester.HasText("octo/notes") {
		t.Fatal("search did not filter the list")
	}
	if err := h.tester.Click("Choose octo/rocket"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	d := h.app.clonePicker.github
	if d == nil || d.url() != "https://github.com/octo/rocket.git" || d.destination.Peek() != filepath.Join(h.app.cloneParent, "rocket") {
		t.Fatal("the github.com form did not retain its selection and derived destination")
	}
	h.waitFor(t, "ref lookup", func() bool { return !d.reading })
	if _, ok := h.tester.Find("Remote repository URL"); ok {
		t.Fatal("selection left the github.com form")
	}
	for _, label := range []string{"Search repositories", "Check out branch/tag", "Local or remote path", "Clone and open"} {
		if _, ok := h.tester.Find(label); !ok {
			t.Errorf("missing inline field %q", label)
		}
	}
}

func TestProfessionalClonePreferencesRestoreURLAndParent(t *testing.T) {
	(&fakeHost{}).use(t)
	data, parent := t.TempDir(), t.TempDir()
	saveProfessionalClonePreferences(data, parent)
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = data
	h.app.settings.EnabledHostingPlatforms = []string{"github.com"}
	h.tester.Click("Clone repository")
	h.refresh()
	h.waitFor(t, "last clone parent", func() bool { return h.app.cloneParent == parent })
	if _, ok := h.tester.Find("Remote repository URL"); !ok {
		t.Fatal("last successful URL form was not restored")
	}
	if h.app.cloneDestination != parent {
		t.Fatalf("destination %q, want parent %q", h.app.cloneDestination, parent)
	}
}

func TestProfessionalCloneRejectsNonemptyDestination(t *testing.T) {
	parent := t.TempDir()
	destination := filepath.Join(parent, "occupied")
	if err := os.Mkdir(destination, 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(destination, "keep")
	if err := os.WriteFile(marker, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	err := repository.CloneRepository(context.Background(), repository.CloneOptions{URL: "https://github.com/example/occupied.git", Destination: destination}, nil)
	if err == nil {
		t.Fatal("Git accepted a nonempty destination")
	}
	if data, err := os.ReadFile(marker); err != nil || string(data) != "keep" {
		t.Fatalf("existing content changed: %q, %v", data, err)
	}
}

type professionalBlockingHost struct {
	fakeHost
	started  chan struct{}
	canceled chan struct{}
}

func (h *professionalBlockingHost) List(ctx context.Context, _ func([]forge.HostedRepository)) (bool, error) {
	close(h.started)
	<-ctx.Done()
	close(h.canceled)
	return false, ctx.Err()
}

func TestProfessionalGitHubCancelsListWhenLeavingPage(t *testing.T) {
	host := &professionalBlockingHost{started: make(chan struct{}), canceled: make(chan struct{})}
	before := newHostingRepositories
	newHostingRepositories = func(string, []string) hostingRepositories { return host }
	t.Cleanup(func() { newHostingRepositories = before })
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = ""
	h.app.settings.EnabledHostingPlatforms = []string{"github.com"}
	h.tester.Click("Clone repository")
	h.refresh()
	select {
	case <-host.started:
	case <-time.After(2 * time.Second):
		t.Fatal("GitHub list did not start")
	}
	if err := h.tester.Click("URL (Git)"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	select {
	case <-host.canceled:
	case <-time.After(2 * time.Second):
		t.Fatal("leaving GitHub did not cancel list")
	}
}

func TestProfessionalCloneURLPastedOccupiedTargetAndRetry(t *testing.T) {
	t.Run("Escape", func(t *testing.T) { checkProfessionalCloneURLRetry(t, false) })
	t.Run("CancelButton", func(t *testing.T) { checkProfessionalCloneURLRetry(t, true) })
}

func checkProfessionalCloneURLRetry(t *testing.T, stopButton bool) {
	(&fakeHost{}).use(t)
	opener := &cloneTestOpener{started: make(chan cloneAttempt, 2), release: make(chan error)}
	h := cloneTestApp(t, opener)
	h.app.pathUserData, h.app.cloneParent = "", t.TempDir()
	occupied, empty := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(occupied, "keep"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	tt := h.tester
	for _, label := range []string{"Clone repository", "URL (Git)", "Remote repository URL"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		h.refresh()
	}
	tt.Type("https://example.com/team/demo.git")
	h.refresh()
	if err := tt.Click("Local repository path"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.SetClipboard(occupied)
	tt.Key(ui.Cmd, ui.KeyV)
	h.refresh()
	h.waitFor(t, "occupied URL target", func() bool { return tt.HasText(githubOccupiedMessage) })
	if button, ok := tt.AccessByRole(ui.RoleButton, "Clone and open"); !ok || !button.Disabled {
		t.Fatal("occupied destination did not disable clone")
	}
	tt.Key(0, ui.KeyEnter)
	h.refresh()
	if h.app.state == stateCloning || !h.app.cloneOpen {
		t.Fatal("Enter bypassed the occupied target guard")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type(empty)
	h.refresh()
	h.waitFor(t, "manual empty folder", func() bool {
		button, ok := tt.AccessByRole(ui.RoleButton, "Clone and open")
		return ok && !button.Disabled && !tt.HasText(githubOccupiedMessage) && h.app.cloneDestination == empty
	})
	if err := tt.Click("Clone and open"); err != nil {
		t.Fatal(err)
	}
	select {
	case attempt := <-opener.started:
		if attempt.options.Destination != empty {
			t.Fatalf("wrong retry target %q", attempt.options.Destination)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("empty folder did not start clone")
	}
	h.waitFor(t, "URL clone progress", func() bool { return h.app.cloneProgress.Known })
	generation := h.app.cloneGeneration
	cancel := h.app.cancelClone
	if cancel == nil {
		t.Fatal("no cancellation handle for the running clone")
	}
	cancelled := false
	h.app.cancelClone = func() {
		cancelled = true
		cancel()
	}
	if stopButton {
		if err := tt.Click("Cancel Git task"); err != nil {
			t.Fatal(err)
		}
		h.refresh()
		if !tt.HasText("Terminated") || !tt.HasText("Clone demo") || !h.app.cloneOutputOpen ||
			h.app.state != stateEmpty || h.app.cancelClone != nil || h.app.cloneOpen {
			t.Fatal("cancel should leave the completed log without a running task or a second form")
		}
		for _, label := range []string{"Close log", "Show log", "Back"} {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			h.refresh()
			if label != "Back" && (!tt.HasText("Terminated") || h.app.cloneOutputOpen != (label == "Show log")) {
				t.Fatalf("%s did not toggle just the log", label)
			}
		}
	} else {
		tt.Key(0, ui.KeyEscape)
	}
	h.refresh()
	if !cancelled || h.app.state != stateEmpty || h.app.cancelClone != nil || h.app.cloneGeneration != generation+1 || len(opener.started) != 0 {
		t.Fatalf("expected exactly one cancelled task: cancelled=%v state=%v generation=%d->%d extra starts=%d",
			cancelled, h.app.state, generation, h.app.cloneGeneration, len(opener.started))
	}
	// The retry belongs in the manager, without a second clone modal.
	if !h.app.cloneOpen || !h.app.professionalHomeManagerOpen || h.app.cloneDestination != empty || h.app.cloneURL != "https://example.com/team/demo.git" {
		t.Fatalf("cancel did not restore URL draft: open=%v manager=%v sameTarget=%v sameURL=%v",
			h.app.cloneOpen, h.app.professionalHomeManagerOpen, h.app.cloneDestination == empty, h.app.cloneURL == "https://example.com/team/demo.git")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Clone remote repository"); ok {
		t.Fatal("standalone clone dialog covered the manager after cancellation")
	}
}

func TestProfessionalCloneURLRechecksDestinationBeforeGit(t *testing.T) {
	options := repository.CloneOptions{Destination: t.TempDir()}
	if err := professionalCheckCloneTarget(context.Background(), &options); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(options.Destination, "keep"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := professionalCheckCloneTarget(context.Background(), &options); err == nil || err.Error() != githubOccupiedMessage {
		t.Fatalf("destination change not caught: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := professionalCheckCloneTarget(ctx, &options); err != context.Canceled {
		t.Fatal("canceled preflight continued")
	}
}
