package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalHomeMoreKeepsFilteredFavorites(t *testing.T) {
	var repos []recentRepository
	for i := 0; i < 12; i++ {
		repos = append(repos, recentRepository{Path: nativePath(fmt.Sprintf("/work/repo-%02d", i)), Pinned: i < 11})
	}
	a, tt, _ := recentTester(t, repos...)
	tt.Resize(1024, 660)
	tt.Frame()
	finishFrames(tt)
	if err := tt.Click("Favorites"); err != nil {
		t.Fatal(err)
	}
	filter := func(query string) {
		t.Helper()
		a.recentFilter = query
		redraw()
		tt.Frame()
		finishFrames(tt)
	}
	filter("repo-0")
	if _, ok := tt.AccessByRole(ui.RoleButton, "More"); ok || !tt.HasExactText("10 folders") {
		t.Fatal("exactly ten results should fit without More")
	}
	filter("repo-")
	if a.homeListRect.H != 10*31 {
		t.Fatalf("home list height = %v, want ten 31px rows", a.homeListRect.H)
	}
	if button, ok := tt.AccessByRole(ui.RoleButton, "More"); !ok || button.Offscreen || !tt.HasExactText("11 folders") {
		t.Fatal("eleven favorites need a visible More button")
	}
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	if !a.professionalHomeManagerOpen || a.state != stateEmpty || a.recentFilter != "repo-" ||
		!tt.HasExactText("Favorite repositories") || !tt.HasExactText("11 folders") {
		t.Fatal("More should open the filtered favorites manager without opening a repository")
	}
}

func TestProfessionalRestoreGroupsKeepSelectionAcrossLateLoad(t *testing.T) {
	recent, saved := t.TempDir(), t.TempDir()
	a, tt, updates := recentTester(t, recentRepository{Path: recent})
	a.settings.HomeRecentHidden = true
	a.pathUserData = t.TempDir()
	data, err := json.Marshal([]savedTab{{Path: saved}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(a.pathUserData, "open-tabs.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	var opened []string
	a.openTab = func(path string, _ openPolicy) { opened = append(opened, path) }
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		redraw()
		tt.Frame()
		finishFrames(tt)
	}
	click("Restore")
	click(recent)
	click("Recent repositories")
	// Only now deliver the pending saved-session read on the UI thread.
	updates.pump(t, tt, "saved repositories", func() bool {
		_, visible := tt.Find(saved)
		return visible
	})
	if _, visible := tt.Find(recent); visible || !tt.HasExactText("1 selected") {
		t.Fatal("late load expanded the recent group or lost its selection count")
	}
	click("Previously open repositories")
	click("Recent repositories")
	if _, visible := tt.Find(saved); visible || !tt.Checked(recent) || len(opened) != 0 {
		t.Fatal("groups did not fold independently or toggling changed the pending selection")
	}
	click("Restore selected repositories")
	if len(opened) != 1 || opened[0] != recent {
		t.Fatalf("unexpected restored locations: %v", opened)
	}
}
