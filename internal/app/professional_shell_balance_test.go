package app

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestProfessionalHeaderBranchUsesSpareWidth(t *testing.T) {
	before := currentLanguage
	t.Cleanup(func() { currentLanguage = before })
	currentLanguage = "zh-Hans"
	_, tt, _, _, project := parityReviewFixture(t, false, 1867, 620)
	a := project.app
	a.snapshot.Remotes = []repository.Remote{{Name: "origin"}}
	a.snapshot.Branch = "feat/professional-workflow"
	a.changed()
	var natural float32
	for _, width := range []int{1867, 1440, 1280, 1080, 1024, 820, 720, 1867} {
		tt.Resize(float32(width), 620)
		redraw()
		tt.Frame()
		finishFrames(tt)
		branch := professionalButtonBounds(t, tt, tr("Switch branch"))
		fetch := professionalButtonBounds(t, tt, tr("Fetch"))
		t.Logf("width %d, branch %+v, fetch %+v", width, branch, fetch)
		if natural == 0 {
			natural = branch.W
			if natural < 180 || natural > 300 {
				t.Fatalf("unexpected long branch width %g", natural)
			}
		}
		if width >= 1280 || width == 1024 || width == 820 {
			if branch.W < min(natural, 244)-1 || !homeLayoutAligned(fetch.X-branch.X-branch.W, 8) {
				t.Errorf("width %d: branch %+v, natural width %g, fetch %+v", width, branch, natural, fetch)
			}
		}
		if branch.X+branch.W > fetch.X || !testControlFullyVisible(tt, tr("More actions")) {
			t.Errorf("width %d: branch or sync actions overlap", width)
		}
		if dir := os.Getenv("UGITGO_HEADER_SHOTS"); dir != "" {
			saveScreenshot(t, dir, fmt.Sprintf("branch-%d", width), tt)
		}
	}
	a.snapshot.Branch = "main"
	a.changed()
	redraw()
	tt.Frame()
	finishFrames(tt)
	if got := professionalButtonBounds(t, tt, tr("Switch branch")); got.W != 96 {
		t.Fatalf("short branch did not return to reference width: %+v", got)
	}
}

// Drag across both sides of each toolbar breakpoint. A long connection or
// branch name must never push the buttons offscreen or shift their centers.
func TestProfessionalShellToolbarBalance(t *testing.T) {
	before := currentLanguage
	t.Cleanup(func() { currentLanguage = before })
	for _, language := range []string{"en", "zh-Hans"} {
		t.Run(language, func(t *testing.T) {
			currentLanguage = language
			_, tt, _, _, project := parityReviewFixture(t, false, 1040, 700)
			a := project.app
			// The parity fixture starts in Chinese, including for the English case.
			a.settings.Language = language
			a.snapshot.Branch = "feature/" + strings.Repeat("workspace-", 12)
			for _, withRemote := range []bool{false, true} {
				a.snapshot.Remotes = nil
				if withRemote {
					a.snapshot.Remotes = []repository.Remote{{Name: strings.Repeat("remote-", 20)}}
				}
				a.changed()
				for _, width := range []float32{720, 759, 760, 820, 959, 960, 1040, 1079, 1080, 1160, 1280, 1864, 720} {
					tt.Resize(width, 480)
					redraw()
					tt.Frame()
					finishFrames(tt)
					labels := []string{"Repository actions", "Workspace", professionalChangesNavigationLabel(), "History", "Switch branch"}
					if withRemote {
						labels = append(labels, "Fetch", "Pull", "Push")
					} else {
						labels = append(labels, "Check for updates", "Update", "Publish repository")
					}
					labels = append(labels, "More actions")
					repo := professionalButtonBounds(t, tt, tr(labels[0]))
					center := repo.Y + repo.H/2
					right := float32(0)
					for i, label := range labels {
						title := tr(label)
						// The title bar has a separate app update button.
						found := false
						for _, c := range tt.AccessAll() {
							r := c.UnclippedBounds
							if c.Name != title || r.Y > center || r.Y+r.H < center {
								continue
							}
							if r.X < right+2 || r.X+r.W > width-2 || r.W < 22 || r.H < 24 || c.Bounds.W+1 < r.W || c.Bounds.H+1 < r.H ||
								r.Y+r.H/2 < center-1 || r.Y+r.H/2 > center+1 {
								t.Fatalf("width %g, %q misplaced %+v, previous right %g, center %g", width, title, r, right, center)
							}
							if i >= 1 && i <= 3 {
								if language == "zh-Hans" && width >= 700 && width < 1080 {
									want := float32(40)
									if i == 2 {
										want = 58
									}
									if r.W != want || r.H != 28 {
										t.Fatalf("width %g, compact %s target %+v, want %gx28", width, title, r, want)
									}
								} else if r.W < 86 || !tt.HasExactText(title) {
									t.Fatalf("width %g, page name missing for %q (%+v)", width, title, r)
								}
							}
							found = true
							right = r.X + r.W
							break
						}
						if !found {
							t.Fatalf("width %g, toolbar button %q missing", width, title)
						}
					}
					statusActions := []string{"Settings", "Copy repository path", "Command log"}
					if width <= 1024 {
						statusActions = append(statusActions, "More status actions")
					} else {
						statusActions = append(statusActions, "Storage & cache")
					}
					for _, label := range statusActions {
						if !testControlFullyVisible(tt, tr(label)) {
							t.Fatalf("width %g, %q clipped", width, label)
						}
					}
					path := professionalButtonBounds(t, tt, tr("Copy repository path"))
					log := professionalButtonBounds(t, tt, tr("Command log"))
					if path.H > 20 || path.X+path.W >= log.X || path.Y+path.H > 479 {
						t.Fatalf("width %g, status path %+v, log %+v", width, path, log)
					}
				}
			}
		})
	}
}

// Measured at 1864×1050 with the directory drawer closed. Repository sync
// and the application updater deliberately have different hit targets.
func TestProfessionalDesktopHeaderReference(t *testing.T) {
	before := currentLanguage
	t.Cleanup(func() { currentLanguage = before })
	currentLanguage = "zh-Hans"
	_, tt, _, _, project := parityReviewFixture(t, false, 1864, 1050)
	project.app.snapshot.Remotes = nil
	project.app.changed()
	redraw()
	tt.Frame()
	finishFrames(tt)
	for _, want := range []struct {
		label      string
		x, y, w, h float32
	}{
		{"Workspace", 308, 50, 90, 46},
		{professionalChangesNavigationLabel(), 402, 50, 98, 46},
		{"History", 504, 50, 90, 46},
		{"Switch branch", 615, 50, 96, 46},
		{"Check for updates", 719, 50, 100, 46},
		{"Update", 827, 50, 70, 46},
		{"Pull options", 897, 50, 40, 46},
		{"Publish repository", 945, 50, 100, 46},
		{"Directory tree", 5, 117, 38, 38},
		{"Branches", 5, 165, 38, 38},
	} {
		found := false
		for _, c := range tt.AccessAll() {
			r := c.UnclippedBounds
			if c.Name != tr(want.label) || r.Y < titleBarHeight || r.Y > want.y+10 || r.H < want.h-4 {
				continue
			}
			if r.X < want.x-1 || r.X > want.x+1 || r.Y < want.y-1 || r.Y > want.y+1 || r.W != want.w || r.H != want.h {
				t.Errorf("%s: got %+v, expected x=%g y=%g %gx%g", want.label, r, want.x, want.y, want.w, want.h)
			}
			found = true
			break
		}
		if !found {
			t.Errorf("missing %s at y=%g", want.label, want.y)
		}
	}
}

func TestProfessionalCompactChineseReference(t *testing.T) {
	previous := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = previous })
	_, tt, _, _, project := parityReviewFixture(t, false, 1024, 660)
	project.app.snapshot.Remotes = nil
	project.app.changed()
	redraw()
	tt.Frame()
	finishFrames(tt)
	for _, want := range []struct {
		label string
		x, w  float32
	}{
		{"Repository actions", 4, 300}, {"Workspace", 308, 40}, {professionalChangesNavigationLabel(), 352, 58}, {"History", 414, 40},
		{"Switch branch", 479, 96}, {"Check for updates", 583, 40}, {"Update", 631, 40}, {"Pull options", 671, 40}, {"Publish repository", 719, 40},
	} {
		found := false
		for _, c := range tt.AccessAll() {
			r := c.UnclippedBounds
			if c.Name != tr(want.label) || r.Y < 45 || r.Y > 60 || c.Offscreen {
				continue
			}
			if !homeLayoutAligned(r.X, want.x) || !homeLayoutAligned(r.Y, 51) || r.W != want.w || r.H != 28 {
				t.Errorf("%s=%+v want (%v,51) %vx28", want.label, r, want.x, want.w)
			}
			found = true
			break
		}
		if !found {
			t.Errorf("missing %s", want.label)
		}
	}
}
