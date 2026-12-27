package repository

import (
	"context"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Read only Git's proxy for the validated HTTPS target. The clone itself
// must never inherit includes, URL rewrites, credential helpers or hooks.
func gitHubHTTPSProxy(ctx context.Context, git, target string) (string, error) {
	lookup, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(lookup, git, "config", "--global", "--includes", "--get-urlmatch", "http.proxy", target)
	configureBackgroundCommand(cmd)
	cmd.Dir = os.TempDir()
	cmd.Env = []string{"GIT_CONFIG_NOSYSTEM=1"}
	for _, key := range []string{"PATH", "HOME", "XDG_CONFIG_HOME", "GIT_CONFIG_GLOBAL"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err == nil {
		// An explicitly empty proxy overrides the environment.
		return checkedGitHubProxy(strings.TrimSuffix(string(out), "\n"))
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		return "", ErrGitHubCloneFailed
	}
	for _, key := range []string{"https_proxy", "HTTPS_PROXY", "all_proxy", "ALL_PROXY"} {
		if value := os.Getenv(key); value != "" {
			return checkedGitHubProxy(value)
		}
	}
	return "", nil
}

// Never forward proxy credentials, query strings or local socket paths
// into the isolated transport environment.
func checkedGitHubProxy(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Path != "" && u.Path != "/") ||
		strings.ContainsAny(raw, "?#%\\ \t\r\n") {
		return "", ErrGitHubCloneFailed
	}
	switch u.Scheme {
	case "http", "https", "socks4", "socks4a", "socks5", "socks5h":
		return u.String(), nil
	}
	return "", ErrGitHubCloneFailed
}
