package app

import (
	"slices"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

type gitHubOptionsFixture struct {
	tt           *ui.Tester
	home         *professionalHomeState
	ssh, more    *ui.Signal[bool]
	alias, group *ui.Signal[string]
}

func newGitHubOptionsFixture(t *testing.T, a *app, item forge.HostedRepository) *gitHubOptionsFixture {
	t.Helper()
	before := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = before })
	a.pathUserData = t.TempDir()
	f := &gitHubOptionsFixture{}
	f.tt = ui.NewTester(func() {
		newUI()
		a.attachUI()
		f.home = newProfessionalHomeState()
		f.ssh, f.more = ui.NewSignal(false), ui.NewSignal(true)
		f.alias, f.group = ui.NewSignal(""), ui.NewSignal("")
		ui.Show(f.more, func() { a.professionalGitHubOptions(f.home, item, f.ssh, f.alias, f.group) })
	}, 410, 900)
	t.Cleanup(f.tt.Close)
	t.Cleanup(func() { requireClean(t, f.tt) })
	f.frame()
	return f
}

func (f *gitHubOptionsFixture) frame() {
	redraw()
	f.tt.Frame()
	finishFrames(f.tt)
}

func (f *gitHubOptionsFixture) click(t *testing.T, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if menu, ok := f.tt.AccessByRole(ui.RolePopUpButton, label); ok {
			f.tt.ClickAt(ui.Point{X: menu.Bounds.X + menu.Bounds.W/2, Y: menu.Bounds.Y + menu.Bounds.H/2})
		} else if err := f.tt.Click(label); err != nil {
			t.Fatal(err)
		}
		f.frame()
	}
}

func (f *gitHubOptionsFixture) check(t *testing.T, label string, checked, disabled bool) {
	t.Helper()
	box, ok := f.tt.AccessByRole(ui.RoleCheckBox, label)
	if !ok || box.Offscreen || box.Checked != checked || box.Disabled != disabled {
		t.Fatalf("%s: found=%v offscreen=%v checked=%v disabled=%v", label, ok, box.Offscreen, box.Checked, box.Disabled)
	}
}

func TestProfessionalGitHubOptionsDraftAndModes(t *testing.T) {
	a := newApp(fakeOpener{})
	a.settings.DisableJJ = false
	a.recentRepositories = []recentRepository{{Group: "Clients"}, {Group: "Clients"}, {Group: "Personal"}}
	f := newGitHubOptionsFixture(t, a, forge.HostedRepository{HTTPS: "https://example.invalid/o/r.git", SSH: "git@example.invalid:o/r.git"})
	const recent = "Fetch only the latest 50 commits"
	const skip = "Do not download submodules"
	f.check(t, recent, false, false)
	f.check(t, skip, false, false)
	if a.cloneMode() != repository.CloneFull || a.cloneDepth != "" || f.tt.HasText("Commits to fetch") {
		t.Fatal("expanding More changed the initial full clone")
	}
	f.click(t, "Repository alias (optional)")
	f.tt.Type("Client UI")
	f.frame()
	f.click(t, "Repository group", "Clients")
	if f.group.Peek() != "Clients" || f.alias.Peek() != "Client UI" {
		t.Fatal("repository metadata was not written to the picker draft")
	}
	f.click(t, "Repository group", "No group")
	if f.group.Peek() != "" {
		t.Fatal("No group stored a translated label")
	}
	f.click(t, "Use SSH", skip, "Fetch only the specified branch", "Set up jj beside Git (requires Jujutsu)")
	if !f.ssh.Peek() || f.home.cloneSubmodules.Peek() || !a.cloneSingleBranch || !a.cloneJJ {
		t.Fatal("clone checkboxes did not update their respective options")
	}
	f.click(t, skip, recent)
	if a.cloneMode() != repository.CloneShallow || a.cloneDepth != "50" || !f.home.cloneSubmodules.Peek() {
		t.Fatal("expected a depth of 50 without overwriting the recursive clone preference")
	}
	f.check(t, skip, true, true)
	f.click(t, "Commits to fetch")
	f.tt.Key(ui.Cmd, ui.KeyA)
	f.tt.Type("27")
	f.frame()
	if depth, ok := a.validateCloneDepthField(); !ok || depth != 27 {
		t.Fatalf("edited depth = %d, valid=%v", depth, ok)
	}
	f.click(t, "Fetch only the latest 27 commits")
	f.check(t, skip, false, false)
	for _, mode := range []repository.CloneMode{repository.CloneBlobless, repository.CloneTreeless} {
		f.click(t, "Clone type", cloneModeLabels[mode])
		if a.cloneMode() != mode {
			t.Fatalf("clone mode = %v, want %v", a.cloneMode(), mode)
		}
		f.check(t, skip, true, true)
		f.click(t, "Fetch only the latest 27 commits", "Fetch only the latest 27 commits")
		if a.cloneMode() != mode || a.cloneDepth != "27" {
			t.Fatal("temporary shallow mode discarded the previous mode or depth")
		}
	}
	f.click(t, "Clone type", "Default (full clone)", "Sparse checkout folders (optional)")
	f.tt.Type("app, docs/api")
	f.frame()
	if paths, ok := a.validateCloneSparseField(); !ok || !slices.Equal(paths, []string{"app", "docs/api"}) {
		t.Fatalf("sparse folders = %v, valid=%v", paths, ok)
	}
	f.check(t, skip, true, true)
	f.more.Set(false)
	f.frame()
	f.more.Set(true)
	f.frame()
	if f.alias.Peek() != "Client UI" || !f.ssh.Peek() || !a.cloneJJ || !a.cloneSingleBranch || a.cloneDepth != "27" || a.cloneSparse != "app, docs/api" {
		t.Fatal("collapsing More lost the draft")
	}
}

func TestProfessionalGitHubOptionsRespectExistingSettings(t *testing.T) {
	a := newApp(fakeOpener{})
	a.settings.DisableJJ, a.cloneJJ = true, true
	a.cloneDepth, a.cloneSparse = "80", "src"
	a.cloneModeChoice = cloneModeLabels[repository.CloneShallow]
	a.cloneValidationShown, a.cloneURLError = true, "URL draft"
	f := newGitHubOptionsFixture(t, a, forge.HostedRepository{HTTPS: "https://example.invalid/o/r.git"})
	f.check(t, "Use SSH", false, true)
	f.check(t, "Fetch only the latest 80 commits", true, false)
	if f.tt.HasText("Set up jj beside Git (requires Jujutsu)") || !a.cloneJJ || a.cloneSparse != "src" {
		t.Fatal("rendering changed existing options or exposed disabled jj")
	}
	f.click(t, "Clone type", "Default (full clone)", "Clone type", cloneModeLabels[repository.CloneShallow])
	if a.cloneMode() != repository.CloneShallow || a.cloneDepth != "80" || a.cloneURLError != "URL draft" {
		t.Fatal("the selector reset depth or revalidated the unrelated URL draft")
	}
	f.click(t, "Commits to fetch")
	f.tt.Key(ui.Cmd, ui.KeyA)
	f.tt.Type("0")
	f.frame()
	if a.cloneDepthError == "" || !f.tt.HasText(a.cloneDepthError) {
		t.Fatal("invalid depth was not reported in the GitHub form")
	}
	f.click(t, "Limit commit history")
	if a.cloneDepthError != "" || a.cloneMode() != repository.CloneFull {
		t.Fatal("leaving shallow mode retained the depth error")
	}
	f.click(t, "Sparse checkout folders (optional)")
	f.tt.Key(ui.Cmd, ui.KeyA)
	f.tt.Type("../outside")
	f.frame()
	if a.cloneSparseError == "" || !f.tt.HasText(a.cloneSparseError) {
		t.Fatal("invalid sparse checkout path was not reported")
	}
}

func TestProfessionalGitHubCloneMetadataFollowsSuccessfulOpen(t *testing.T) {
	a := newApp(fakeOpener{})
	a.pathUserData = t.TempDir()
	root := cleanRepoPath(t.TempDir())
	a.recentRepositories = []recentRepository{{Path: root, Pinned: true, Group: "Old"}}
	a.applyGitHubCloneMetadata(root, "  Demo  ", "  Clients  ")
	if a.recentRepositories[0].Name != "" || len(loadRecentRepositories(a.pathUserData)) != 0 {
		t.Fatal("metadata was persisted before the opener recorded the repository")
	}
	a.generation++
	a.rememberOpened(root)
	a.applyGitHubCloneMetadata(root, "", "")
	a.generation++
	a.rememberOpened(root)
	got := loadRecentRepositories(a.pathUserData)
	if len(got) != 1 || !got[0].Pinned || got[0].Name != "Demo" || got[0].Group != "Clients" || a.recentNameFor(root) != "Demo" {
		t.Fatalf("metadata did not survive reopening: %+v", got)
	}
	a.applyGitHubCloneMetadata(root, "Canceled", "Other")
	a.generation += 2
	a.rememberOpened(root)
	if got := a.recentRepositories[0]; got.Name != "Demo" || got.Group != "Clients" {
		t.Fatal("a superseded open leaked metadata into a later open")
	}
}

// The picker keeps a stable two-column order as its width changes.
func TestProfessionalGitHubOptionsGrid(t *testing.T) {
	a := newApp(fakeOpener{})
	f := newGitHubOptionsFixture(t, a, forge.HostedRepository{HTTPS: "https://example.invalid/o/r.git", SSH: "git@example.invalid:o/r.git"})
	for _, width := range []float32{410, 320} {
		f.tt.Resize(width, 900)
		f.frame()
		labels := []string{"Use SSH", "Fetch only the latest 50 commits", "Do not download submodules", "Fetch only the specified branch"}
		var bounds [4]ui.Rect
		for i, label := range labels {
			node, ok := f.tt.AccessByRole(ui.RoleCheckBox, label)
			if !ok || node.Offscreen || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
				t.Fatalf("width %.0f: %s missing or offscreen", width, label)
			}
			bounds[i] = node.Bounds
			if node.Bounds.X < 0 || node.Bounds.X+node.Bounds.W > width+1 {
				t.Fatalf("width %.0f: %s outside viewport: %+v", width, label, node.Bounds)
			}
		}
		ssh, shallow, skip, single := bounds[0], bounds[1], bounds[2], bounds[3]
		if ssh.Y != shallow.Y || shallow.X <= ssh.X || ssh.X+ssh.W > shallow.X+1 ||
			skip.X != shallow.X || single.X != ssh.X || skip.Y <= shallow.Y || single.Y <= skip.Y {
			t.Fatalf("width %.0f: unexpected grid positions: %+v", width, bounds)
		}
		if d := ssh.W - shallow.W; d < -1 || d > 1 {
			t.Fatalf("width %.0f: columns are not equal: %+v", width, bounds)
		}
		if d := skip.Y - shallow.Y; d < 29 || d > 36 {
			t.Fatalf("width %.0f: row spacing = %.1f", width, d)
		}
	}
}

func TestProfessionalGitHubOptionsSSHChangeClearsCloneError(t *testing.T) {
	a := newApp(fakeOpener{})
	f := newGitHubOptionsFixture(t, a, forge.HostedRepository{HTTPS: "https://example.invalid/o/r.git", SSH: "git@example.invalid:o/r.git"})
	a.cloneError = "HTTPS private repository failed"
	f.frame()
	f.click(t, "Use SSH")
	if !f.ssh.Peek() || a.cloneError != "" {
		t.Fatalf("SSH = %v, clone error = %q", f.ssh.Peek(), a.cloneError)
	}
}
