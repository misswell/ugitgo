package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const gitHubCloneTestURL = "https://github.com/org/demo.git"

func TestGitHubCloneAuthTarget(t *testing.T) {
	for _, raw := range []string{gitHubCloneTestURL, "https://github.com/org/demo", "git@github.com:org/demo.git", "ssh://git@github.com/org/demo.git"} {
		ssh := !strings.HasPrefix(raw, "https://")
		if !GitHubCloneTarget("org/demo", raw, ssh) || GitHubCloneTarget("org/demo", raw, !ssh) {
			t.Errorf("transport mismatch for %q", raw)
		}
	}
	for _, raw := range []string{
		"https://github.com.evil.invalid/org/demo.git", "https://github.com:443/org/demo.git",
		"https://user@github.com/org/demo.git", "https://github.com/org%2fdemo.git",
		gitHubCloneTestURL + "?ref=main", gitHubCloneTestURL + "#branch", "https://github.com/org/other.git",
		"https://github.com/org/../demo.git", "git@github.com:org/demo.git",
	} {
		opts := CloneOptions{URL: raw}
		err := PrepareGitHubClone(context.Background(), &opts, "org/demo", func() (string, error) { t.Fatal("read credential before validation"); return "", nil })
		if !errors.Is(err, ErrGitHubCloneTarget) {
			t.Fatal("invalid private target was accepted")
		}
	}
	const request = "action=get\ntimeout=900\ncapability[]=authtype\nprotocol=https\nhost=github.com\npath=org/demo.git\nwwwauth[]=Basic realm=\"GitHub\"\n"
	if !gitHubCloneRequestMatches(strings.NewReader(request), gitHubCloneTestURL) {
		t.Fatal("valid Git credential request rejected")
	}
	for _, raw := range []string{
		strings.Replace(request, "action=get", "action=store", 1), strings.Replace(request, "github.com", "example.invalid", 1),
		strings.Replace(request, "https", "http", 1), strings.Replace(request, "org/demo", "org/other", 1),
		strings.Replace(request, "path=org/demo.git\n", "", 1), request + "host=github.com\n", request + "url=" + gitHubCloneTestURL + "\n",
		request + "username=another\n", request + strings.Repeat("x", 16<<10),
	} {
		if gitHubCloneRequestMatches(strings.NewReader(raw), gitHubCloneTestURL) {
			t.Error("unsafe credential request accepted")
		}
	}
}

func TestGitHubCloneAuthScopeAndOneUse(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	opts := CloneOptions{URL: gitHubCloneTestURL, Mode: CloneBlobless}
	read := func() (string, error) { return "fake-local-credential", nil }
	if !errors.Is(PrepareGitHubClone(ctx, &opts, "org/demo", read), ErrGitHubCloneScope) {
		t.Fatal("partial clone must not refetch with an unrelated identity")
	}
	if runtime.GOOS == "windows" {
		return
	}
	opts.Mode = CloneShallow
	if err := PrepareGitHubClone(ctx, &opts, "org/demo", read); err != nil {
		t.Fatal(err)
	}
	copyOpts := opts
	copyOpts.URL = "https://github.com/org/other.git"
	if err := CloneRepository(ctx, copyOpts, nil); !errors.Is(err, ErrGitHubCloneTarget) {
		t.Fatal("prepared credential retargeted")
	}
	cmd := exec.CommandContext(ctx, "git", "clone")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("https_proxy", "http://127.0.0.1:8080")
	t.Setenv("no_proxy", "localhost")
	t.Setenv("GIT_SSL_NO_VERIFY", "true")
	t.Setenv("GIT_TRACE_CURL", "1")
	t.Setenv("GIT_ALLOW_PROTOCOL", "ssh")
	if _, err := opts.gitHubAuth.configure(ctx, cmd, opts); !errors.Is(err, ErrGitHubCloneFailed) {
		t.Fatal("ignored protocol restrictions")
	}
	t.Setenv("GIT_ALLOW_PROTOCOL", "https")
	closeAuth, err := opts.gitHubAuth.configure(ctx, cmd, opts)
	if err != nil {
		t.Fatal(err)
	}
	closeAuth()
	env := "\n" + strings.Join(cmd.Env, "\n") + "\n"
	if !strings.Contains(env, "\nhttps_proxy=http://127.0.0.1:8080\n") || !strings.Contains(env, "\nno_proxy=localhost\n") ||
		strings.Contains(env, "GIT_SSL_NO_VERIFY=") || strings.Contains(env, "GIT_TRACE_CURL=") {
		t.Fatal("private transport lost proxy settings or inherited unsafe configuration")
	}
	if strings.Contains(fmt.Sprint(cmd.Args, cmd.Env), "fake-local-credential") {
		t.Fatal("secret in command line or environment")
	}
	if len(copyOpts.gitHubAuth.take()) != 0 {
		t.Fatal("a copy retained the credential")
	}
	cancel()
	if !errors.Is(PrepareGitHubClone(ctx, &CloneOptions{URL: gitHubCloneTestURL}, "org/demo", read), context.Canceled) {
		t.Fatal("cancelled preparation continued")
	}
}

func TestGitHubCloneAuthConfiguredCLI(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix credential helper")
	}
	dir := t.TempDir()
	gh := filepath.Join(dir, "gh")
	const script = `
#!/bin/sh
test "$*" = "auth git-credential get" || exit 1
test "$GH_HOST" = github.com && test -z "$GH_TOKEN$GITHUB_TOKEN$GH_ENTERPRISE_TOKEN" || exit 2
read -r protocol && read -r host && read -r path || exit 3
test "$protocol $host $path" = "protocol=https host=github.com path=org/demo.git" || exit 4
printf 'protocol=https\nhost=%s\nusername=test\npassword=%s%s\n' "$TEST_REPLY_HOST" "mock" "value"
`
	if err := os.WriteFile(gh, []byte(strings.TrimSpace(script)+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GH_CONFIG_DIR", dir)
	t.Setenv("HOME", dir)
	t.Setenv("PATH", t.TempDir())
	t.Setenv("GH_HOST", "example.invalid")
	t.Setenv("GH_TOKEN", "unrelated")
	t.Setenv("GITHUB_TOKEN", "unrelated")
	t.Setenv("GH_ENTERPRISE_TOKEN", "unrelated")
	defer SetHostingToolPaths(configuredHostingToolPaths())
	SetHostingToolPaths([]string{gh})
	if path, err := ResolveHostingProgram("gh"); err != nil || path != gh {
		t.Fatal("configured fake gh did not resolve")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	opts := CloneOptions{URL: gitHubCloneTestURL}
	t.Setenv("TEST_REPLY_HOST", "other.invalid")
	if err := PrepareGitHubClone(ctx, &opts, "org/demo", nil); !errors.Is(err, ErrGitHubCloneFailed) || opts.gitHubAuth != nil {
		t.Fatal("wrong host in CLI reply accepted")
	}
	t.Setenv("TEST_REPLY_HOST", "github.com")
	if err := PrepareGitHubClone(ctx, &opts, "org/demo", nil); err != nil {
		t.Fatal(err)
	}
	reply := opts.gitHubAuth.take()
	defer clear(reply)
	if string(reply) != "username=test\npassword=mockvalue\n" {
		t.Fatal("unexpected credential protocol reply")
	}
}

// The shim never runs a remote transport. Only Git's local credential protocol
// runs for real, under the isolated HOME and configuration used for the parent.
func TestGitHubCloneAuthRecursive(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix credential helper")
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	script := `#!/bin/sh
set -eu
realgit='` + strings.ReplaceAll(git, "'", "'\\''") + `'
if test "$1" = credential-cache; then exec "$realgit" "$@"; fi
if test "$1" = config; then
	test "$*" = 'config --global --includes --get-urlmatch http.proxy https://github.com/org/demo.git' || exit 18
	echo 'socks5h://localhost:1080'
	exit 0
fi
test -z "${GH_TOKEN-}${GITHUB_TOKEN-}"
test "$GIT_TERMINAL_PROMPT" = 0
if test -n "${UGITGO_CLONE_SOCKET-}"; then
	test "$https_proxy" = socks5h://localhost:1080
	test -S "$UGITGO_CLONE_SOCKET"
	test "$GIT_ALLOW_PROTOCOL" = https
	test "$GIT_CONFIG_NOSYSTEM" = 1 && test "$GIT_CONFIG_GLOBAL" = /dev/null
	test -z "${GIT_CONFIG_COUNT-}${GIT_ASKPASS-}${GIT_TRACE-}"
	case " $* " in *" --recurse-submodules "*) exit 10;; esac
	case " $* " in *" -c credential.helper= -c credential.useHttpPath=true "*) ;; *) exit 11;; esac
	case " $* " in *" -c http.followRedirects=false -c http.sslVerify=true "*) ;; *) exit 12;; esac
	for arg do
		case "$arg" in credential.helper=\!*) helper=$arg;; esac
		dest=$arg
	done
	result=$(printf 'url=https://github.com/org/demo.git\n\n' | "$realgit" -c credential.helper= -c credential.useHttpPath=true -c "$helper" credential fill)
	case "$result" in *username=x-access-token*password=?*) ;; *) exit 13;; esac
	mkdir "$dest"
	printf '%s\n' "$UGITGO_CLONE_SOCKET" > "$dest/parent"
	printf 'Receiving objects: 50%% (1/2) %s\n' "$result" >&2
	case "$dest" in */parent-failure) exit 14;; esac
	exit 0
fi
test "$#" = 10
test "$1 $2 $3 $4 $5" = "-c protocol.file.allow=never -c protocol.ext.allow=never -C"
test "$7 $8 $9 ${10}" = "submodule update --init --recursive"
test "$GIT_ALLOW_PROTOCOL" = https:ssh
test -f "$6/parent"
socket=$(cat "$6/parent")
test ! -e "$socket" && test ! -d "$(dirname "$socket")"
touch "$6/submodules"
case "$6" in */child-failure) exit 15;; esac
`
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if path, err := exec.LookPath("git"); err != nil || path != filepath.Join(dir, "git") {
		t.Fatal("local Git shim did not resolve")
	}
	t.Setenv("UGITGO_CLONE_SOCKET", "unrelated")
	t.Setenv("GIT_ALLOW_PROTOCOL", "https:file:ssh:ext")
	t.Setenv("GH_TOKEN", "unrelated")
	t.Setenv("GITHUB_TOKEN", "unrelated")
	t.Setenv("GIT_ASKPASS", "never-use-this")
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "credential.helper")
	t.Setenv("GIT_CONFIG_VALUE_0", "never-use-this")
	t.Setenv("GIT_TRACE", "1")
	for _, tc := range []struct {
		name             string
		want             error
		recursive, child bool
	}{
		{"default", nil, true, true}, {"child-failure", ErrCloneSubmodules, true, true},
		{"parent-failure", ErrGitHubCloneFailed, true, false}, {"disabled", nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			opts := CloneOptions{URL: gitHubCloneTestURL, Destination: filepath.Join(dir, tc.name), RecurseSubmodules: tc.recursive}
			if err := PrepareGitHubClone(ctx, &opts, "org/demo", func() (string, error) { return "local-test-marker", nil }); err != nil {
				t.Fatal(err)
			}
			var progress []CloneProgress
			err := CloneRepository(ctx, opts, func(p CloneProgress) { progress = append(progress, p) })
			if !errors.Is(err, tc.want) {
				t.Fatalf("clone error = %v, want %v", err, tc.want)
			}
			if len(progress) != 1 || progress[0].Detail != "Receiving objects" || progress[0].Percent != 50 || strings.Contains(fmt.Sprint(progress), "local-test-marker") {
				t.Fatal("unexpected or unsafe clone progress")
			}
			path, err := os.ReadFile(filepath.Join(opts.Destination, "parent"))
			if err != nil {
				t.Fatal("parent helper did not run")
			}
			if _, err = os.Stat(filepath.Dir(strings.TrimSpace(string(path)))); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("parent helper directory still present")
			}
			_, err = os.Stat(filepath.Join(opts.Destination, "submodules"))
			if tc.child && err != nil || !tc.child && !errors.Is(err, os.ErrNotExist) {
				t.Fatal("submodule execution did not match clone state")
			}
		})
	}
}
