package app

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalCloneLongURLAndParentGeometry(t *testing.T) {
	(&fakeHost{}).use(t)
	h := cloneTestApp(t, fakeOpener{})
	a, tt := h.app, h.tester
	a.pathUserData = ""
	a.cloneParent = t.TempDir()
	for _, label := range []string{"Clone repository", "URL (Git)"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		h.refresh()
	}
	a.cloneURL = "https://example.com/" + strings.Repeat("long-name/", 20) + "project.git"
	a.cloneDestination = filepath.Join(a.cloneParent, strings.Repeat("folder/", 20), "project")
	for _, width := range []float32{820, 960, 1040, 1280, 1440} {
		tt.Resize(width, 555)
		homeKeyboardFrames(tt)
		url := homeLayoutRect(t, tt, "Remote repository URL", ui.RoleTextField)
		account := homeLayoutRect(t, tt, "Choose account")
		dest := homeLayoutRect(t, tt, "Local repository path", ui.RoleTextField)
		choose := homeLayoutRect(t, tt, "Choose")
		homeLayoutPair(t, url, account, 0, 28)
		homeLayoutPair(t, dest, choose, 10, 28)
		if url.X != 313 || dest.X != url.X || dest.Y-url.Y != 60 || account.W != 28 || choose.W != 58 ||
			!homeLayoutAligned(account.X+account.W, choose.X+choose.W) || choose.X+choose.W > width-19.5 {
			t.Fatalf("width %.0f url=%+v account=%+v path=%+v choose=%+v", width, url, account, dest, choose)
		}
	}
}

func TestProfessionalGitHubLongRefAndToolGeometry(t *testing.T) {
	f := &checkoutFixture{fakeHost: &fakeHost{pages: [][]forge.HostedRepository{{checkoutRepo("octo/rocket"), checkoutRepo("team/notes")}}}}
	f.install(t)
	h := cloneTestApp(t, fakeOpener{})
	openCheckout(t, h)
	a, tt := h.app, h.tester
	d := a.clonePicker.github
	a.selectGitHubRepo(d, a.clonePicker.items[0])
	h.waitFor(t, "checkout refs", func() bool { return !d.reading })
	d.ref.Set(strings.Repeat("feature-", 24))
	d.destination.Set(filepath.Join(a.cloneParent, strings.Repeat("directory/", 16), "project"))
	for _, width := range []float32{820, 960, 1040, 1280, 1440} {
		tt.Resize(width, 555)
		homeKeyboardFrames(tt)
		ref := homeLayoutRect(t, tt, "Check out branch/tag")
		copyURL := homeLayoutRect(t, tt, "Copy URL")
		path := homeLayoutRect(t, tt, "Local or remote path", ui.RoleTextField)
		local := homeLayoutRect(t, tt, "Local")
		remote := homeLayoutRect(t, tt, "Remote")
		homeLayoutPair(t, ref, copyURL, 4, 28)
		homeLayoutPair(t, path, local, 8, 28)
		homeLayoutPair(t, local, remote, 8, 28)
		if ref.X != path.X || copyURL.W != 28 || !homeLayoutAligned(copyURL.X+copyURL.W, remote.X+remote.W) ||
			!homeLayoutAligned(remote.X+remote.W, ref.X+min(width-379, 683)) {
			t.Fatalf("width %.0f ref=%+v copy=%+v path=%+v remote=%+v", width, ref, copyURL, path, remote)
		}
		refresh := homeLayoutRect(t, tt, "Refresh repositories")
		expand := homeLayoutRect(t, tt, "Expand all groups")
		collapse := homeLayoutRect(t, tt, "Collapse all groups")
		if expand.Y-refresh.Y-refresh.H != 8 || collapse.Y-expand.Y-expand.H != 4 ||
			refresh.Center().X != expand.Center().X || expand.Center().X != collapse.Center().X {
			t.Fatalf("misaligned GitHub tools: %+v %+v %+v", refresh, expand, collapse)
		}
		submit := homeLayoutRect(t, tt, "Clone and open")
		advanced := homeLayoutRect(t, tt, "Advanced clone options")
		if submit.Y-advanced.Y-advanced.H != 16 || submit.X != path.X || submit.W != 120 || submit.H != 25 {
			t.Fatalf("checkout footer advanced=%+v submit=%+v", advanced, submit)
		}
	}
}

func TestProfessionalCloneProgressLongLines(t *testing.T) {
	h := cloneTestApp(t, fakeOpener{})
	a, tt := h.app, h.tester
	a.cloneURL = "https://example.com/" + strings.Repeat("directory/", 18) + "repo.git"
	a.cloneDestination = nativePath("/work/" + strings.Repeat("project-", 24))
	a.path = a.cloneDestination
	a.state, a.cloneOutputOpen = stateCloning, true
	a.cloneProgress = repository.CloneProgress{Phase: "Receiving objects", Known: true, Percent: 25}
	for _, width := range []float32{820, 1040, 1440} {
		tt.Resize(width, 555)
		homeKeyboardFrames(tt)
		url, uok := tt.Find(a.cloneURL)
		dest, dok := tt.Find(a.cloneDestination)
		if !uok || !dok || url.W != 660 || dest.W != 660 || dest.Center().X != width/2 ||
			url.X != dest.X || !homeLayoutAligned(dest.Y-url.Y-url.H, 4) || dest.H > 24 || url.H > 24 {
			t.Fatalf("width %.0f progress URL=%+v path=%+v", width, url, dest)
		}
		cancel := homeLayoutRect(t, tt, "Cancel Git task")
		output := homeLayoutRect(t, tt, "Hide Git output")
		if cancel.X-output.X-output.W < 7 || cancel.X-output.X-output.W > 9 || output.Y <= dest.Y+dest.H {
			t.Fatalf("progress controls cancel=%+v output=%+v", cancel, output)
		}
	}
}

func TestProfessionalGitHubDesktopReference(t *testing.T) {
	before := currentLanguage
	t.Cleanup(func() { currentLanguage = before })
	f := &checkoutFixture{fakeHost: &fakeHost{pages: [][]forge.HostedRepository{{checkoutRepo("team/demo")}}}}
	f.install(t)
	h := cloneTestApp(t, fakeOpener{})
	h.app.settings.Language = "zh-Hans"
	h.tester.Resize(1864, 1005)
	h.refresh()
	openCheckout(t, h)
	homeKeyboardFrames(h.tester)
	r := func(name string, roles ...ui.AccessRole) ui.Rect {
		return homeLayoutRect(t, h.tester, tr(name), roles...)
	}
	managerReferenceRect(t, r("Search repositories", ui.RoleTextField), 313, 117, 683, 28)
	managerReferenceRect(t, r("Check out branch/tag"), 313, 556, 651, 28)
	managerReferenceRect(t, r("Local or remote path", ui.RoleTextField), 313, 617, 567, 28)
	managerReferenceRect(t, r("Local"), 888, 617, 50, 28)
	managerReferenceRect(t, r("Remote"), 946, 617, 50, 28)
	managerReferenceRect(t, r("Clone and open"), 313, 713, 120, 25)
}
