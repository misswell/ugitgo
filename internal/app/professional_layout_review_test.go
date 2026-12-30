package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestProfessionalLayoutReview renders the real tabbed shell after resizing
// the same window. Keep the visible and full bounds next to each screenshot:
// a control clipped by its pane can look centered in its unclipped bounds.
// Set UGITGO_LAYOUT_SHOTS to a private, empty directory to run this review.
func TestProfessionalLayoutReview(t *testing.T) {
	dir := os.Getenv("UGITGO_LAYOUT_SHOTS")
	if dir == "" {
		t.Skip("set UGITGO_LAYOUT_SHOTS for the visual layout review")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	before := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = before })
	shoot := func(t *testing.T, tt *ui.Tester, name string) {
		t.Helper()
		for _, size := range [][2]int{{1040, 700}, {720, 480}, {820, 600}, {1024, 660}, {1280, 800}, {1440, 900}, {1864, 1050}} {
			tt.Resize(float32(size[0]), float32(size[1]))
			redraw()
			tt.Frame()
			finishFrames(tt)
			stem := fmt.Sprintf("%s-%d", name, size[0])
			saveScreenshot(t, dir, stem, tt)
		}
	}
	t.Run("repository", func(t *testing.T) {
		_, tt, u, _, project := parityReviewFixture(t, false, 1040, 700)
		a := project.app
		a.openParityWorkspace()
		a.changed()
		u.pump(t, tt, "workspace", func() bool { return a.professionalWorkspace.loaded })
		shoot(t, tt, "workspace")
		a.setProfessionalWorkspaceViewMode(professionalWorkspaceListView)
		shoot(t, tt, "list")
		for _, drawer := range []string{"branches", "tags", "submodules"} {
			if err := tt.Click(tr(professionalNavigationTools[drawer].label)); err != nil {
				t.Fatal(err)
			}
			shoot(t, tt, drawer)
		}
		if err := tt.Click(tr("Directory tree")); err != nil {
			t.Fatal(err)
		}
		a.openProfessionalPage(sectionChanges)
		a.changed()
		u.pump(t, tt, "changes", func() bool { return !a.diffLoading && a.diffState != nil })
		shoot(t, tt, "changes")
		a.toggleProfessionalChangesStash()
		shoot(t, tt, "stash")
		a.toggleProfessionalChangesStash()
		a.openProfessionalPage(sectionHistory)
		a.changed()
		u.pump(t, tt, "history", func() bool { return !a.commitFilesLoading && len(a.commitFiles) > 0 })
		shoot(t, tt, "history")
		if err := tt.Click(tr("Switch branch")); err != nil {
			t.Fatal(err)
		}
		shoot(t, tt, "switch")
		tt.Key(0, ui.KeyEscape)
		redraw()
		tt.Frame()
		finishFrames(tt)
		if a.professionalBranchSwitch.open {
			t.Fatal("branch switch did not close")
		}
		// The directory rail and the commit list can both contain main.go.
		// Close the tree so the click always opens the committed file.
		if a.professionalWorkspace.treeOpen {
			clickProfessionalButton(t, tt, tr("Directory tree"))
			redraw()
			tt.Frame()
			finishFrames(tt)
		}
		if err := tt.Click("main.go"); err != nil {
			t.Fatal(err)
		}
		u.pump(t, tt, "preview", func() bool { return a.historyFilter.filePreview.open && a.commitDiffState != nil })
		shoot(t, tt, "preview")
	})
	t.Run("settings", func(t *testing.T) {
		s, tt, u, _, _ := parityReviewFixture(t, false, 1040, 700)
		if err := tt.Click(tr("Settings")); err != nil {
			t.Fatal(err)
		}
		s.applyPending()
		u.pump(t, tt, "settings", func() bool { return s.settingsTab() != nil && s.activeTab() == s.settingsTab() })
		a := s.settingsTab().app
		for category, name := range []string{"account", "git", "ssh", "appearance", "tools", "templates", "keyboard", "advanced"} {
			a.selectSettingsTabCategory(category)
			shoot(t, tt, "settings-"+name)
		}
		for _, page := range settingsTabAdvancedPages {
			a.selectSettingsTabPage(page.page)
			shoot(t, tt, fmt.Sprintf("advanced-%02d", page.page))
		}
	})
	for _, item := range []struct{ name, label string }{
		{"home", ""}, {"open", "Open repository"}, {"new", "New repository"}, {"clone", "Clone repository"},
		{"schedule", "Scheduled tasks"}, {"table", "Table compare"},
	} {
		t.Run(item.name, func(t *testing.T) {
			s, tt, u, home, _ := parityReviewFixture(t, false, 1040, 700)
			s.activate(s.indexOf(home))
			u.pump(t, tt, "home", func() bool { return s.activeTab() == home && tt.HasText(tr("Clone repository")) })
			if item.label != "" {
				if err := tt.Click(tr(item.label)); err != nil {
					t.Fatal(err)
				}
				s.applyPending()
				u.pump(t, tt, item.name, func() bool { return home.app.professionalHomeManagerOpen || s.activeTab().isUtility() })
			}
			shoot(t, tt, item.name)
			if item.name == "clone" {
				clickProfessionalButton(t, tt, tr("URL (Git)"))
				shoot(t, tt, "clone-url")
			}
			if item.name == "schedule" {
				if err := tt.Click(tr("New scheduled task")); err != nil {
					t.Fatal(err)
				}
				shoot(t, tt, "schedule-new")
			}
		})
	}
}

func saveLayoutControls(t *testing.T, dir, stem string, tt *ui.Tester) {
	t.Helper()
	type control struct {
		Name          string
		ID, Parent    uint64
		Visible, Full ui.Rect
	}
	var controls []control
	for _, item := range tt.AccessAll() {
		switch item.Role {
		case ui.RoleButton, ui.RoleMenuButton, ui.RolePopUpButton, ui.RoleTextField, ui.RoleCheckBox, ui.RoleRadio, ui.RoleTab:
			controls = append(controls, control{item.Name, item.ID, item.ParentID, item.Bounds, item.UnclippedBounds})
		}
	}
	data, err := json.Marshal(controls)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, stem+".json"), data, 0600); err != nil {
		t.Fatal(err)
	}
}
