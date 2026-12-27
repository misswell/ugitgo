package app

import (
	"context"
	"io/fs"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/FleetingEcho/lazygitGo/internal/sshworkspace"
	"github.com/FleetingEcho/lazygitGo/internal/workspace"
)

type gitHubRemoteRequest struct {
	profile                  sshworkspace.Profile
	url, destination, branch string
	depth                    int
	singleBranch             bool
	alias, group             string
}

type gitHubRemoteClient interface {
	ResolvePath(context.Context, string) (string, error)
	Lstat(string) (fs.FileInfo, error)
	RunStreaming(context.Context, sshworkspace.ExecOptions, string, ...string) (sshworkspace.ExecResult, error)
	Close() error
}

type gitHubRemoteDial func(context.Context, sshworkspace.Profile) (gitHubRemoteClient, error)

var gitHubRemoteName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)

func validGitHubRemoteURL(raw, name string) bool {
	if !gitHubRemoteName.MatchString(name) || path.Base(name) == "." || path.Base(name) == ".." {
		return false
	}
	// Match the selected owner and repository, never a host, userinfo,
	// encoded component, URL option or redirect supplied by the server.
	base := "https://github.com/" + name
	return raw == base+".git" || raw == base && !strings.HasSuffix(name, ".git")
}

func validGitHubRemotePath(dest string) bool {
	if !utf8.ValidString(dest) || dest != strings.TrimSpace(dest) || strings.IndexFunc(dest, unicode.IsControl) >= 0 ||
		strings.ContainsAny(dest, "\\`$;\"|&<>") || path.Clean(dest) != dest {
		return false
	}
	return dest != "/" && (path.IsAbs(dest) || strings.HasPrefix(dest, "~/"))
}

func validGitHubRemoteBranch(branch string) bool {
	if branch == "" {
		return true
	}
	if branch == "HEAD" || branch == "@" || strings.HasPrefix(branch, "-") || strings.HasPrefix(branch, "refs/") ||
		strings.HasSuffix(branch, ".") || strings.Contains(branch, "..") {
		return false
	}
	for _, part := range strings.Split(branch, "/") {
		if part == "" || strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") {
			return false
		}
		for _, ch := range part {
			if !unicode.IsLetter(ch) && !unicode.IsDigit(ch) && !strings.ContainsRune("._-+@", ch) {
				return false
			}
		}
	}
	return true
}

func (r gitHubRemoteRequest) cloneArgs(dest string) []string {
	// The remote process gets no login environment, agent sockets, system or
	// user Git config, credential helpers, alternate transports or templates.
	args := []string{"-i", "PATH=/usr/bin:/bin", "HOME=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL=https",
		"git", "-c", "credential.helper=", "-c", "http.followRedirects=false", "-c", "core.hooksPath=/dev/null",
		"clone", "--template=", "--no-recurse-submodules"}
	if r.depth > 0 {
		args = append(args, "--depth="+strconv.Itoa(r.depth))
	}
	if r.singleBranch {
		args = append(args, "--single-branch")
	} else if r.depth > 0 {
		args = append(args, "--no-single-branch")
	}
	if r.branch != "" {
		args = append(args, "--branch="+r.branch)
	}
	return append(args, "--", r.url, dest)
}

// run owns this connection. It has no local opener, shell script, credential
// callback or output sink. Leave partial work for the user to inspect: a
// disconnected session cannot reliably establish ownership for a later rm.
func (r gitHubRemoteRequest) run(ctx context.Context, dial gitHubRemoteDial) (string, string) {
	if ctx.Err() != nil {
		return "", remoteGitHubTrust
	}
	client, err := dial(ctx, r.profile)
	if err != nil {
		return "", remoteGitHubTrust
	}
	defer client.Close()
	// SFTP calls don't have a context. Closing this private transport releases
	// blocked metadata requests. Streaming sessions handle cancellation too.
	stop := context.AfterFunc(ctx, func() {
		defer recoverBackgroundLog()
		_ = client.Close()
	})
	defer stop()
	dest := r.destination
	if strings.HasPrefix(dest, "~/") {
		dest, err = client.ResolvePath(ctx, dest)
		if err != nil {
			return "", remoteGitHubPath
		}
	}
	if !path.IsAbs(dest) || !validGitHubRemotePath(dest) {
		return "", remoteGitHubPath
	}
	loc := workspace.Location{Kind: workspace.SSH, ProfileID: r.profile.ID, Root: dest}
	uri, ok := canonicalRemoteReference(loc.String())
	if !ok || uri != loc.String() {
		return "", remoteGitHubPath
	}

	// Reject symlinks in the existing parent chain. A non-recursive mkdir
	// reserves a fresh leaf and refuses even an existing empty directory.
	for parent := path.Dir(dest); parent != "/"; parent = path.Dir(parent) {
		if ctx.Err() != nil {
			return "", remoteGitHubPath
		}
		info, err := client.Lstat(parent)
		if err != nil || !info.IsDir() || info.Mode()&fs.ModeSymlink != 0 {
			return "", remoteGitHubPath
		}
	}
	// Once metadata reads finish, let RunStreaming signal the remote process
	// before the deferred Close tears down its transport.
	if !stop() || ctx.Err() != nil {
		return "", remoteGitHubPath
	}
	// RunStreaming passes separate arguments through sshworkspace.ShellCommand,
	// which POSIX-quotes every argument, including spaces and apostrophes.
	opts := sshworkspace.ExecOptions{Dir: "/"}
	result, err := client.RunStreaming(ctx, opts, "/bin/mkdir", "-m", "700", dest)
	if err != nil || result.ExitCode != 0 || ctx.Err() != nil {
		return "", remoteGitHubPath
	}
	result, err = client.RunStreaming(ctx, opts, "/usr/bin/env", r.cloneArgs(dest)...)
	if err != nil || result.ExitCode != 0 || ctx.Err() != nil {
		return "", remoteGitHubCheck
	}
	return uri, ""
}
