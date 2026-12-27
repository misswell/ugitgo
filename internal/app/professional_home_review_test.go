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
	if !tt.Focused("Search recent folders") {
		t.Fatal("More did not focus the manager search")
	}
	if err := tt.Click("Close repository manager"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	if !tt.Focused("More") || !tt.HasExactText("Favorite repositories") || a.recentFilter != "repo-" {
		t.Fatal("closing the manager lost the source view, query or More focus")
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
	if _, shown := tt.Find(recent); shown {
		t.Fatal("Default must start collapsed")
	}
	click("Default")
	click(recent)
	click("Default")
	// Only now deliver the pending saved-session read on the UI thread.
	updates.pump(t, tt, "saved repositories", func() bool {
		_, visible := tt.AccessByRole(ui.RoleButton, "Previously open repositories")
		return visible
	})
	if _, visible := tt.Find(recent); visible || !tt.HasExactText("1 selected") {
		t.Fatal("late load expanded the recent group or lost its selection count")
	}
	click("Default")
	if _, visible := tt.Find(saved); visible || !tt.Checked(recent) || len(opened) != 0 {
		t.Fatal("late snapshot replaced the chosen source or lost the pending selection")
	}
	click("Restore selected repositories")
	if len(opened) != 1 || opened[0] != recent {
		t.Fatalf("unexpected restored locations: %v", opened)
	}
}

func TestProfessionalHomeUnpinLastFavoriteReturnsToFilter(t *testing.T) {
	path := nativePath("/demo/favorite")
	a, tt, _ := recentTester(t, recentRepository{Path: path, Pinned: true}, recentRepository{Path: nativePath("/demo/other")})
	a.pathUserData = t.TempDir()
	for _, label := range []string{"Favorites", "Unpin from top " + path} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		homeKeyboardFrames(tt)
	}
	if !tt.Focused("Search recent folders") || !tt.HasText("No favorite repositories yet") || a.state != stateEmpty {
		t.Fatal("unpinning the last favorite should leave the empty filter usable")
	}
	tt.Key(0, ui.KeyEnter)
	homeKeyboardFrames(tt)
	if a.state != stateEmpty {
		t.Fatal("empty Favorites opened a hidden repository")
	}
}
