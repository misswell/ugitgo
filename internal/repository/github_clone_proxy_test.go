package repository

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestGitHubCloneAuthProxyScope(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("private clones require Unix sockets")
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(t.TempDir(), "gitconfig")
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "http.proxy")
	t.Setenv("GIT_CONFIG_VALUE_0", "http://ignored.invalid")
	t.Setenv("https_proxy", "http://127.0.0.1:8080")
	t.Setenv("ALL_PROXY", "socks5://ignored.invalid")
	for _, tc := range []struct{ config, want string }{
		{"", "http://127.0.0.1:8080"},
		{"[http]\nproxy = 127.0.0.1:9000\n", "http://127.0.0.1:9000"},
		{"[http]\nproxy = http://default.invalid\n[http \"https://github.com/org/\"]\nproxy = socks5h://[::1]:1080\n", "socks5h://[::1]:1080"},
		{"[http \"https://github.com/other/\"]\nproxy = http://not-matched.invalid\n", "http://127.0.0.1:8080"},
		{"[http]\nproxy =\n", ""},
	} {
		if err := os.WriteFile(config, []byte(tc.config), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := gitHubHTTPSProxy(context.Background(), git, gitHubCloneTestURL)
		if err != nil || got != tc.want {
			t.Errorf("proxy resolution for fixture %q failed: %v", tc.config, err)
		}
	}
	for _, raw := range []string{"https://user:pass@proxy.invalid", "file:///socket", "socks5h://host/a", "http://host?x", "http://host#x", "http://host\nproxy", "http://"} {
		if got, err := checkedGitHubProxy(raw); got != "" || !errors.Is(err, ErrGitHubCloneFailed) {
			t.Error("unexpected proxy accepted")
		}
	}
}
