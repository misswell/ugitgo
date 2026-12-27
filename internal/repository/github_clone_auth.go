package repository

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

var (
	ErrGitHubCloneTarget = errors.New("The clone URL does not match the selected github.com repository.")
	ErrGitHubCloneScope  = errors.New("Private GitHub HTTPS cloning requires a local full or shallow clone with Unix socket support. Use SSH instead.")
	ErrGitHubCloneFailed = errors.New("Private GitHub clone failed. Check your connection, proxy and repository access, or use SSH.")
	gitHubCloneName      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)
)

// Match the literal Git URL, without accepting escaped separators, userinfo,
// port aliases, query parameters or a different repository on the same host.
func GitHubCloneTarget(fullName, raw string, ssh bool) bool {
	_, repo, _ := strings.Cut(fullName, "/")
	if !gitHubCloneName.MatchString(fullName) || repo == "." || repo == ".." || ValidateCloneURL(raw) != nil {
		return false
	}
	prefixes := []string{"https://github.com/"}
	if ssh {
		prefixes = []string{"git@github.com:", "ssh://git@github.com/"}
	}
	for _, prefix := range prefixes {
		if raw == prefix+fullName+".git" || raw == prefix+fullName {
			return true
		}
	}
	return false
}

// SetGitHubDefaults accepts names only. Construct the URL from a fixed host,
// never from a redirect or an arbitrary URL in repository metadata.
func (o *CloneOptions) SetGitHubDefaults(fullName, login, parent string, ssh bool) {
	o.gitHubLogin, o.gitHubUpstream = "", ""
	if !GitHubCloneTarget(fullName, o.URL, ssh) {
		return
	}
	if !strings.Contains(login, "/") && gitHubCloneName.MatchString(login+"/repo") {
		o.gitHubLogin = login
	}
	prefix := "https://github.com/"
	if ssh {
		prefix = "git@github.com:"
	}
	upstream := prefix + parent + ".git"
	if !strings.EqualFold(parent, fullName) && GitHubCloneTarget(parent, upstream, ssh) {
		o.gitHubUpstream = upstream
	}
}

type gitHubCloneAuth struct {
	target string
	take   func() []byte
}

func (a *gitHubCloneAuth) check(o CloneOptions) error {
	if o.URL != a.target {
		return ErrGitHubCloneTarget
	}
	if o.Mode != CloneFull && o.Mode != CloneShallow ||
		isWSLDir(o.Destination) || runtime.GOOS == "windows" {
		return ErrGitHubCloneScope
	}
	return nil
}

// PrepareGitHubClone runs on the clone worker. A nil saved-token reader means
// the explicitly selected CLI identity. Never retry with a different identity.
func PrepareGitHubClone(ctx context.Context, o *CloneOptions, fullName string, saved func() (string, error)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if o == nil || o.gitHubAuth != nil || !GitHubCloneTarget(fullName, o.URL, false) {
		return ErrGitHubCloneTarget
	}
	auth := &gitHubCloneAuth{target: o.URL}
	if err := auth.check(*o); err != nil {
		return err
	}
	var reply []byte
	if saved == nil {
		path, err := ResolveHostingProgram("gh")
		if err != nil {
			return ErrGitHubCloneFailed
		}
		reply, err = gitHubCloneCLI(ctx, path, o.URL)
		if err != nil {
			return err
		}
	} else {
		token, err := saved()
		if err != nil {
			return err
		}
		if token == "" || strings.ContainsAny(token, "\x00\r\n\t ") {
			return ErrGitHubCloneFailed
		}
		reply = append([]byte("username=x-access-token\npassword="), token...)
		reply = append(reply, '\n')
	}
	if err := ctx.Err(); err != nil {
		clear(reply)
		return err
	}
	var once sync.Once
	auth.take = func() (out []byte) {
		once.Do(func() { out, reply = reply, nil })
		return out
	}
	context.AfterFunc(ctx, func() { clear(auth.take()) })
	o.gitHubAuth = auth
	return nil
}

func gitHubCloneCLI(ctx context.Context, program, target string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, program, "auth", "git-credential", "get")
	configureBackgroundCommand(cmd)
	configureCloneCommand(cmd)
	cmd.WaitDelay = 2 * time.Second
	cmd.Dir = os.TempDir()
	cmd.Stderr = io.Discard
	cmd.Env = hostingCommandEnvironment(os.Environ(), []string{"GH_HOST=github.com", "GH_PROMPT_DISABLED=1",
		"GH_DEBUG=", "GH_NO_UPDATE_NOTIFIER=1", "GIT_TERMINAL_PROMPT=0"})
	cmd.Stdin = strings.NewReader("protocol=https\nhost=github.com\npath=" + strings.TrimPrefix(target, "https://github.com/") + "\n\n")
	out, err := cmd.Output()
	if ctx.Err() != nil {
		clear(out)
		return nil, ctx.Err()
	}
	// Accept only the username/password form requested above. Never relay
	// untrusted helper fields (for example a URL) or its diagnostics to Git.
	// gh echoes the requested protocol and host. Some helpers return only
	// the two credential lines. Reject any mismatched or additional fields.
	reply := bytes.TrimPrefix(out, []byte("protocol=https\nhost=github.com\n"))
	lines := bytes.Split(bytes.TrimRight(reply, "\n"), []byte{'\n'})
	if err != nil || len(lines) != 2 || !bytes.HasPrefix(lines[0], []byte("username=")) || len(lines[0]) <= len("username=") ||
		!bytes.HasPrefix(lines[1], []byte("password=")) || len(lines[1]) <= len("password=") || bytes.ContainsAny(out, "\r\x00") {
		clear(out)
		return nil, ErrGitHubCloneFailed
	}
	return reply, nil
}

// Use Git's credential-cache client as a local pipe only. No cache daemon is
// started, and "store" and "erase" are never sent to a credential manager.
const gitHubCloneHelper = `!f() { if test "$1" = get; then git credential-cache --socket="$UGITGO_CLONE_SOCKET" get; else while IFS= read -r line; do :; done; fi; }; f`

func (a *gitHubCloneAuth) configure(ctx context.Context, cmd *exec.Cmd, o CloneOptions) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := a.check(o); err != nil {
		return nil, err
	}
	if allowed, ok := os.LookupEnv("GIT_ALLOW_PROTOCOL"); ok && !slices.Contains(strings.Split(allowed, ":"), "https") {
		return nil, ErrGitHubCloneFailed
	}
	proxy, err := gitHubHTTPSProxy(ctx, cmd.Path, a.target)
	if err != nil {
		return nil, err
	}
	reply := a.take()
	if len(reply) == 0 {
		return nil, ErrGitHubCloneFailed
	}
	dir, err := os.MkdirTemp("", "ugitgo-")
	if err != nil {
		clear(reply)
		return nil, ErrGitHubCloneFailed
	}
	socket := filepath.Join(dir, "auth")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		clear(reply)
		_ = os.Remove(dir)
		return nil, ErrGitHubCloneFailed
	}
	// No ambient credential helpers, URL rewrites, .netrc, trace destinations
	// or shell tokens. The private directory contains only the socket.
	cmd.Dir = dir
	cmd.Env = gitHubCloneEnvironment(dir, socket)
	if proxy != "" {
		cmd.Env = append(cmd.Env, "https_proxy="+proxy)
	}
	cmd.Args = slices.Insert(cmd.Args, 1, "-c", "credential.helper=", "-c", "credential.useHttpPath=true",
		"-c", "credential.helper="+gitHubCloneHelper, "-c", "http.followRedirects=false",
		"-c", "http.sslVerify=true", "-c", "core.hooksPath="+os.DevNull)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer clear(reply)
		conn, err := listener.Accept()
		_ = listener.Close()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
		defer stop()
		if gitHubCloneRequestMatches(conn, a.target) && ctx.Err() == nil {
			_, _ = conn.Write(reply)
		}
	}()
	return func() {
		_ = listener.Close()
		<-done
		_ = os.Remove(dir)
	}, nil
}

// Start a new process only after the parent helper has shut down. Submodules
// use their own transports, never this clone's selected GitHub identity.
func updateGitHubCloneSubmodules(ctx context.Context, dir string) error {
	cmd := exec.CommandContext(ctx, "git", "-c", "protocol.file.allow=never", "-c", "protocol.ext.allow=never",
		"-C", dir, "submodule", "update", "--init", "--recursive")
	env := hostingCommandEnvironment(os.Environ(), []string{"GIT_TERMINAL_PROMPT=0", "LC_ALL=C"})
	cmd.Env = cloneSubmoduleEnvironment(slices.DeleteFunc(env, func(entry string) bool {
		return strings.HasPrefix(entry, "UGITGO_CLONE_SOCKET=")
	}))
	configureBackgroundCommand(cmd)
	configureCloneCommand(cmd)
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return errors.Join(ErrCloneSubmodules, ctx.Err())
		}
		return ErrCloneSubmodules
	}
	return nil
}

func gitHubCloneEnvironment(dir, socket string) []string {
	var env []string
	for _, line := range os.Environ() {
		key, _, _ := strings.Cut(line, "=")
		switch key {
		case "PATH", "TMPDIR", "LANG", "SSL_CERT_FILE", "SSL_CERT_DIR", "GIT_SSL_CAINFO", "GIT_SSL_CAPATH", "NO_PROXY", "no_proxy":
			env = append(env, line)
		}
	}
	return append(env, "HOME="+dir, "GIT_CEILING_DIRECTORIES="+filepath.Dir(dir),
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_ALLOW_PROTOCOL=https",
		"GIT_TERMINAL_PROMPT=0", "LC_ALL=C", "UGITGO_CLONE_SOCKET="+socket)
}

func gitHubCloneRequestMatches(r io.Reader, target string) bool {
	const limit = 16 << 10
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || len(data) > limit || bytes.ContainsAny(data, "\r\x00") {
		return false
	}
	want := map[string]string{"action": "get", "protocol": "https", "host": "github.com",
		"path": strings.TrimPrefix(target, "https://github.com/")}
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return false
		}
		switch key {
		case "timeout", "capability[]", "wwwauth[]":
			continue
		}
		if expected, found := want[key]; !found || value != expected {
			return false
		}
		delete(want, key)
	}
	return len(want) == 0
}

func gitHubCloneProgress(report func(CloneProgress)) func(CloneProgress) {
	return func(p CloneProgress) {
		if report != nil && p.Phase != "" {
			p.Detail = p.Phase
			report(p)
		}
	}
}
