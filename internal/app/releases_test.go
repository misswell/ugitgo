package app

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo"

	"github.com/FleetingEcho/lazygitGo/internal/datadir"
)

func TestReleaseConfigUsesUgitgoIdentity(t *testing.T) {
	const fork = "https://github.com/misswell/ugitgo"
	data, err := os.ReadFile("../../mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Name, Slug, Identifier, Version, Main string
		Updates                               struct{ GitHub, PublicKey, PrivateKey, URL string } `json:"updates"`
		Windows                               struct{ DisplayName, InstallDirName string }
		Linux                                 struct{ Command string }
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	if appName != "ugitgo" || legacyAppName != "lazygitGo" {
		t.Fatalf("application names = %q, %q; want ugitgo, lazygitGo", appName, legacyAppName)
	}
	if config.Name != appName || config.Windows.DisplayName != appName {
		t.Errorf("packaged names = %q, %q; want %q", config.Name, config.Windows.DisplayName, appName)
	}
	if config.Slug != "ugitgo" || config.Windows.InstallDirName != "ugitgo" || config.Linux.Command != "ugitgo" {
		t.Errorf("distribution slug, Windows installation directory and Linux command = %q, %q, %q",
			config.Slug, config.Windows.InstallDirName, config.Linux.Command)
	}
	if config.Main != "./cmd/lazygitGo" {
		t.Errorf("CLI entry = %q, want ./cmd/lazygitGo", config.Main)
	}
	if config.Identifier != "dev.misswell.ugitgo" {
		t.Errorf("bundle identifier = %q, want dev.misswell.ugitgo", config.Identifier)
	}
	if config.Version != "0.1.18" {
		t.Errorf("version = %q, want 0.1.18", config.Version)
	}
	key, err := base64.StdEncoding.DecodeString(config.Updates.PublicKey)
	if err != nil || len(key) != ed25519.PublicKeySize || config.Updates.GitHub != "misswell/ugitgo" ||
		config.Updates.PrivateKey != "" || config.Updates.URL != "" {
		t.Fatal("expected the ugitgo update feed and only its Ed25519 public key")
	}
	if projectRepositoryURL != fork ||
		latestReleaseAPI != "https://api.github.com/repos/misswell/ugitgo/releases/latest" ||
		releasesWebBase != fork+"/releases" {
		t.Fatalf("release endpoints = %q, %q, %q; want only the fork", projectRepositoryURL, latestReleaseAPI, releasesWebBase)
	}
	packageData, err := os.ReadFile("../../package.json")
	if err != nil {
		t.Fatal(err)
	}
	var packageConfig struct {
		Homepage string `json:"homepage"`
	}
	if err := json.Unmarshal(packageData, &packageConfig); err != nil {
		t.Fatal(err)
	}
	if packageConfig.Homepage != fork {
		t.Errorf("package homepage = %q, want %q", packageConfig.Homepage, fork)
	}
}

func TestForkReadmeRepositoryLinks(t *testing.T) {
	for _, name := range []string{"../../README.md", "../../README-CN.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		for _, want := range []string{
			"https://github.com/misswell/ugitgo/releases",
			"https://github.com/misswell/ugitgo/issues",
			"git clone https://github.com/misswell/ugitgo.git\ncd ugitgo",
			"https://github.com/FleetingEcho/lazygitGo",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s missing %q", name, want)
			}
		}
		if strings.Contains(text, "misswell/lazygitGo") {
			t.Errorf("%s still refers to the old fork repository", name)
		}
	}
}

func TestDefaultDataDirectoryUsesUgitgoName(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses XDG directories to isolate MyGo's default paths")
	}
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(root, "cache"))
	t.Setenv(datadir.DataDirEnvironment, "")
	t.Setenv(datadir.LegacyDataDirEnvironment, "")
	oldName := mygo.App.Name()
	t.Cleanup(func() { mygo.App.SetName(oldName) })
	mygo.App.SetName(appName)
	want := filepath.Join(root, "config", appName)
	if dir, err := mygo.App.Path(mygo.PathUserData); err != nil || dir != want {
		t.Fatalf("desktop data path = %q (%v), want %q", dir, err, want)
	}
	if dir, err := datadir.ResolveDataDir(""); err != nil || dir != want {
		t.Fatalf("CLI data path = %q (%v), want %q", dir, err, want)
	}
}

func TestAutomaticUpdatesRespectSavedPreference(t *testing.T) {
	dir := t.TempDir()
	if !firstUpdateRun(dir) || firstUpdateRun("") {
		t.Fatal("only a new update profile should default to automatic updates")
	}
	for _, state := range []string{`{"automaticDownloads":false}`, "invalid"} {
		if err := os.WriteFile(filepath.Join(dir, "updater.json"), []byte(state), 0600); err != nil {
			t.Fatal(err)
		}
		if firstUpdateRun(dir) {
			t.Fatal("existing preference must not be overwritten")
		}
	}
}

func TestReleaseWorkflowRequiresVerifiedTagAndSignedAssets(t *testing.T) {
	release, err := os.ReadFile("../../.github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}
	script := string(release)
	for _, forbidden := range []string{
		"MYGO_UPDATER_PRIVATE_KEY", "secrets.", "-upload", "gh release", "--draft=false",
	} {
		if strings.Contains(script, forbidden) {
			t.Errorf("tag workflow contains an unsafe release step %q", forbidden)
		}
	}
	for _, required := range []string{
		`tags: ["v*"]`, "uses: ./.github/workflows/verify.yml", "contents: read",
		"needs: verify", "github.repository == 'misswell/ugitgo'", "github.ref_type == 'tag'",
		"github.event_name == 'push'", "persist-credentials: false", "node scripts/release/publish.mjs",
	} {
		if !strings.Contains(script, required) {
			t.Errorf("tag workflow lacks %q", required)
		}
	}
	if strings.Count(script, "contents: write") != 1 || !strings.Contains(script, "    permissions:\n      contents: write") {
		t.Error("only the publish job may write releases")
	}

	publish, err := os.ReadFile("../../scripts/release/publish.mjs")
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		"draft: true, prerelease: false",
		"draft: false, prerelease: false, make_latest: 'true'",
		"assert.equal(published.prerelease, false)",
	} {
		if !strings.Contains(string(publish), required) {
			t.Errorf("stable release script lacks %q", required)
		}
	}

	verify, err := os.ReadFile("../../.github/workflows/verify.yml")
	if err != nil {
		t.Fatal(err)
	}
	verification := string(verify)
	for _, required := range []string{
		"go tool mygo vet .",
		"LAZYGITGO_TEST_REQUIRE_OPENSSH",
		"scripts/test-shard.sh",
		"TestJJ",
		"build/linux-amd64/ugitgo",
		"ugitgo_$(jq -r .version mygo.json)_amd64.deb",
		"dev.misswell.ugitgo",
		"platform: darwin/universal",
		"signing-input-${{ github.sha }}",
		"-verify_arch arm64 x86_64",
		"build/windows-amd64/ugitgo.exe",
	} {
		if !strings.Contains(verification, required) {
			t.Errorf("verification workflow lacks %q", required)
		}
	}
}

// The app always has a version to show, even when it runs from `go run` and
// the build carried none.
func TestCurrentAppVersionIsNeverEmpty(t *testing.T) {
	if version := currentAppVersion(); strings.TrimSpace(version) == "" {
		t.Fatal("the running build has no version to show")
	}
	if appVersionFallback == "" {
		t.Fatal("the fallback version is empty")
	}
	if appVersionFallback != "0.1.18" {
		t.Fatalf("fallback version = %q, want 0.1.18", appVersionFallback)
	}
}
