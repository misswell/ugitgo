package app

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/sshworkspace"
	"github.com/FleetingEcho/lazygitGo/internal/workspace"
)

type gitHubRemoteFake struct {
	calls              [][]string
	parentMode         fs.FileMode
	mkdirExit, gitExit int
	dialErr            error
	closed             bool
	cancel             context.CancelFunc
}

func (f *gitHubRemoteFake) dial(_ context.Context, p sshworkspace.Profile) (gitHubRemoteClient, error) {
	if p != gitHubRemoteTestProfile() {
		return nil, errors.New("unexpected profile")
	}
	return f, f.dialErr
}
func (f *gitHubRemoteFake) ResolvePath(_ context.Context, value string) (string, error) {
	return sshworkspace.ResolveRemotePath("/home/dev", value)
}
func (f *gitHubRemoteFake) Lstat(string) (fs.FileInfo, error) {
	return remoteTestFileInfo{mode: f.parentMode}, nil
}
func (f *gitHubRemoteFake) RunStreaming(ctx context.Context, opts sshworkspace.ExecOptions, cmd string, args ...string) (sshworkspace.ExecResult, error) {
	if opts != (sshworkspace.ExecOptions{Dir: "/"}) {
		return sshworkspace.ExecResult{}, errors.New("unexpected execution context")
	}
	f.calls = append(f.calls, append([]string{cmd}, args...))
	if cmd == "/bin/mkdir" {
		return sshworkspace.ExecResult{ExitCode: f.mkdirExit}, nil
	}
	if f.cancel != nil {
		f.cancel()
	}
	return sshworkspace.ExecResult{ExitCode: f.gitExit}, ctx.Err()
}
func (f *gitHubRemoteFake) Close() error { f.closed = true; return nil }

func gitHubRemoteTestRequest() gitHubRemoteRequest {
	return gitHubRemoteRequest{profile: gitHubRemoteTestProfile(), url: "https://github.com/octo/rocket.git", branch: "release/one", destination: "~/My Project/rocket's code"}
}

func TestProfessionalGitHubRemoteTransport(t *testing.T) {
	r := gitHubRemoteTestRequest()
	f := &gitHubRemoteFake{parentMode: fs.ModeDir}
	uri, problem := r.run(context.Background(), f.dial)
	want := "/home/dev/My Project/rocket's code"
	loc, err := workspace.Parse(uri)
	if err != nil || problem != "" || !loc.IsRemote() || loc.ProfileID != r.profile.ID || loc.Root != want || !f.closed {
		t.Fatalf("unexpected result %q %q %v", uri, problem, err)
	}
	if len(f.calls) != 2 || !slices.Equal(f.calls[0], []string{"/bin/mkdir", "-m", "700", want}) {
		t.Fatalf("expected exclusive mkdir and git, got %v", f.calls)
	}
	expected := []string{"/usr/bin/env", "-i", "PATH=/usr/bin:/bin", "HOME=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL=https",
		"git", "-c", "credential.helper=", "-c", "http.followRedirects=false", "-c", "core.hooksPath=/dev/null",
		"clone", "--template=", "--no-recurse-submodules", "--branch=release/one", "--", r.url, want}
	if !slices.Equal(f.calls[1], expected) {
		t.Fatalf("unexpected remote arguments %v", f.calls[1])
	}
}

func TestProfessionalGitHubRemoteRefusals(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fake    gitHubRemoteFake
		calls   int
		problem string
	}{
		{"untrusted", gitHubRemoteFake{dialErr: errors.New("private server diagnostic")}, 0, remoteGitHubTrust},
		{"symlink", gitHubRemoteFake{parentMode: fs.ModeSymlink}, 0, remoteGitHubPath},
		{"not a directory", gitHubRemoteFake{}, 0, remoteGitHubPath},
		{"existing destination", gitHubRemoteFake{parentMode: fs.ModeDir, mkdirExit: 1}, 1, remoteGitHubPath},
		{"git failure", gitHubRemoteFake{parentMode: fs.ModeDir, gitExit: 128}, 2, remoteGitHubCheck},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uri, problem := gitHubRemoteTestRequest().run(context.Background(), tc.fake.dial)
			if uri != "" || problem != tc.problem || len(tc.fake.calls) != tc.calls || tc.fake.dialErr == nil && !tc.fake.closed {
				t.Fatalf("unsafe result %q %q, %d calls", uri, problem, len(tc.fake.calls))
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f := &gitHubRemoteFake{parentMode: fs.ModeDir, cancel: cancel}
	uri, problem := gitHubRemoteTestRequest().run(ctx, f.dial)
	if uri != "" || problem == "" || len(f.calls) != 2 || !f.closed || ctx.Err() == nil {
		t.Fatal("cancelled Git was treated as success or triggered cleanup commands")
	}
}

func TestProfessionalGitHubRemoteQueuedCompletion(t *testing.T) {
	for _, action := range []string{"success", "cancel", "changed profile", "failed"} {
		t.Run(action, func(t *testing.T) {
			a := newApp(fakeOpener{})
			r := gitHubRemoteTestRequest()
			a.settings.SSHProfiles = []sshworkspace.Profile{r.profile}
			a.cloneOpen = true
			a.path = "/original"
			opened := ""
			a.claimOpen = func(uri string) bool { opened = uri; return true }
			updates := make(chan func() bool, 4)
			a.updateChanged = func(fn func() bool) { updates <- fn }
			f := &gitHubRemoteFake{parentMode: fs.ModeDir}
			if action == "failed" {
				f.gitExit = 128
			}
			ready := make(chan struct{})
			a.startGitHubRemoteClone(r, func(ctx context.Context, p sshworkspace.Profile) (gitHubRemoteClient, error) {
				<-ready
				return f.dial(ctx, p)
			})
			a.cloneDestination, a.cloneURL, a.cloneBranch = "/local/draft", "local-draft", "other"
			close(ready)
			if a.state != stateCloning || a.cancelClone == nil || a.cloneOpen {
				t.Fatal("remote clone did not enter cancellable progress")
			}
			var apply func() bool
			select {
			case apply = <-updates:
			case <-time.After(3 * time.Second):
				a.cancelCloneOperation()
				t.Fatal("completion was never queued")
			}
			if opened != "" || a.state != stateCloning {
				t.Fatal("worker changed UI state directly")
			}
			switch action {
			case "cancel":
				a.cancelCloneOperation()
			case "changed profile":
				a.settings.SSHProfiles[0].Host = "other.invalid"
			}
			if apply() != (action != "cancel") || a.state != stateEmpty || a.cancelClone != nil || a.cloneDestination != "/local/draft" {
				t.Fatal("stale callback or draft leak")
			}
			if action == "success" {
				loc, err := workspace.Parse(opened)
				if err != nil || !loc.IsRemote() || loc.ProfileID != r.profile.ID || loc.Root != "/home/dev/My Project/rocket's code" || a.path != opened {
					t.Fatalf("wrong open target %q", opened)
				}
			} else if opened != "" || a.path != "/original" || a.cloneOpen {
				t.Fatal("cancelled or unsuccessful clone opened a workspace or local form")
			}
			if (action == "changed profile" || action == "failed") && (a.cloneError == "" || len(a.pendingToasts) == 0) {
				t.Fatal("failure was hidden")
			}
		})
	}
}
