package app

import (
	"context"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
)

const (
	projectRepositoryPath = "/misswell/ugitgo"
	projectRepositoryURL  = "https://github.com" + projectRepositoryPath
)

// updateCheckInterval is how often a running app looks for a new release on
// its own. Releases are rare, so a few hours is prompt enough, and it keeps the
// requests per person far below the rate limit a shared office address has.
const updateCheckInterval = 4 * time.Hour

// appVersionFallback is the version to show when the build carries none, as
// `go run` and the tests do. `mygo build` links the version mygo.json names,
// which is the one a release is stamped with.
const appVersionFallback = "0.1.15"

// appUpdateInfo is the updater state the title bar and Settings share. The
// updater owns the check and installation flow; the app only presents its
// latest result.
type appUpdateInfo struct {
	AvailableVersion string
	LastCheck        time.Time
	Enabled          bool
	Installed        bool
	Automatic        bool
	SetAutomatic     func(bool)
}

// currentAppVersion is the running build's version.
func currentAppVersion() string {
	if v := strings.TrimSpace(mygo.App.Version()); v != "" {
		return v
	}
	return appVersionFallback
}

// Only initialise new profiles. MyGo also writes this preference from its
// native update dialog, and an explicit opt-out must survive a relaunch.
func firstUpdateRun(dir string) bool {
	if dir == "" {
		return false
	}
	_, err := os.Lstat(filepath.Join(dir, "updater.json"))
	return os.IsNotExist(err)
}

func setupUpdater() {
	if usePackageUpdates() {
		return
	}
	// This distribution is a GitHub preview. The default latest endpoint
	// excludes previews even when their tags are plain vX.Y.Z versions.
	mygo.Updater.SetPrereleases(true)
	mygo.Use(updater.New(updater.Options{Interval: updateCheckInterval}))
	if mygo.Updater.Enabled() {
		if dir, err := mygo.App.Path(mygo.PathUserData); err == nil && firstUpdateRun(dir) {
			updater.SetAutomaticDownloads(true)
		}
	}
}

// Native installs are staged without forcing a restart. In particular a
// background check must never close tabs with unsaved work.
func watchUpdater(s *shell) {
	if usePackageUpdates() {
		if debianInstallerAvailable() {
			s.packageUpdate.install = installDebianUpdate
		}
		s.packageUpdate.restart = func() { mygo.App.Relaunch() }
		watchPackageUpdates(s, checkPackageRelease)
		return
	}
	s.checkForUpdates = updater.CheckForUpdates
	if !mygo.Updater.Enabled() {
		return
	}
	refresh := func() {
		s.setUpdateInfo(appUpdateInfo{
			AvailableVersion: updater.AvailableVersion(),
			LastCheck:        updater.LastCheck(),
			Enabled:          true,
			Installed:        s.updateInstalled,
			Automatic:        updater.AutomaticChecks() && updater.AutomaticDownloads(),
			SetAutomatic:     setAutomaticUpdates,
		})
	}
	refresh()
	offChange := updater.OnChange(safeEvent0(func() { s.update(refresh) }))
	offInstall := updater.OnInstalled(safeEvent0(func() {
		s.update(func() {
			s.updateInstalled = true
			refresh()
		})
	}))
	s.stopUpdateWatch = func() { offChange(); offInstall() }
}

func setAutomaticUpdates(on bool) {
	updater.SetAutomaticDownloads(on)
	updater.SetAutomaticChecks(on)
}

// nextUpdateCheck is the wait before the next automatic check: the interval
// plus up to a tenth more, so that apps started together do not all ask at once.
func nextUpdateCheck(interval time.Duration) time.Duration {
	return interval + time.Duration(rand.Int64N(int64(interval/10)+1))
}

// watchPackageUpdates checks the latest release at launch, then every
// updateCheckInterval for as long as the app runs, and again whenever the
// update button is pressed. Automatic checks never open the dialog or disturb
// one that is open; a found release only lights the badge.
func watchPackageUpdates(s *shell, check func(context.Context) (*packageRelease, error)) {
	run := func(manual bool) {
		p := &s.packageUpdate
		if manual {
			p.open = true
		} else if p.open {
			return
		}
		if p.checking || p.installing || p.installed {
			return
		}
		p.checking = true
		p.release = nil
		p.err = ""
		go func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					reportBackgroundPanic(recovered)
					if s.update != nil {
						func() {
							defer func() { _ = recover() }()
							s.update(func() { p.checking = false })
						}()
					}
				}
			}()
			release, err := check(context.Background())
			s.update(func() { s.finishPackageCheck(release, err) })
		}()
	}
	s.setUpdateInfo(appUpdateInfo{Enabled: true})
	s.checkForUpdates = func() { run(true) }
	run(false)
	stop := make(chan struct{})
	s.stopUpdateWatch = func() { close(stop) }
	go func() {
		defer recoverBackgroundLog()
		for {
			timer := time.NewTimer(nextUpdateCheck(updateCheckInterval))
			select {
			case <-stop:
				timer.Stop()
				return
			case <-timer.C:
				s.update(func() { run(false) })
			}
		}
	}()
}

// finishPackageCheck publishes the result to the badge and the update dialog.
func (s *shell) finishPackageCheck(release *packageRelease, err error) {
	info := appUpdateInfo{Enabled: true}
	if err == nil {
		info.LastCheck = time.Now()
		if release != nil {
			info.AvailableVersion = release.Version
		}
	} else {
		info = s.updateInfo()
	}
	s.setUpdateInfo(info)
	p := &s.packageUpdate
	p.checking = false
	p.release = release
	p.err = safeError(err)
}

func (s *shell) setUpdateInfo(info appUpdateInfo) {
	s.availableUpdate = info.AvailableVersion
	s.lastUpdateCheck = info.LastCheck
	s.updaterEnabled = info.Enabled
	s.updateInstalled = info.Installed
	s.automaticUpdates = info.Automatic
	s.setAutomaticUpdates = info.SetAutomatic
}

func (s *shell) updateInfo() appUpdateInfo {
	return appUpdateInfo{
		AvailableVersion: s.availableUpdate,
		LastCheck:        s.lastUpdateCheck,
		Enabled:          s.updaterEnabled,
		Installed:        s.updateInstalled,
		Automatic:        s.automaticUpdates,
		SetAutomatic:     s.setAutomaticUpdates,
	}
}
