package app

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func professionalGroupTester(t *testing.T) (*app, *ui.Tester, []recentRepository) {
	t.Helper()
	repos := []recentRepository{
		{Path: nativePath("/demo/one"), Group: "Alpha", Pinned: true},
		{Path: nativePath("/demo/two"), Group: "Beta"},
		{Path: nativePath("/demo/three")},
	}
	a, tt, _ := recentTester(t, slices.Clone(repos)...)
	a.pathUserData = t.TempDir()
	for _, label := range []string{"Open repository", "Groups"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		homeKeyboardFrames(tt)
	}
	return a, tt, repos
}

func TestProfessionalManagerGroupDragAndAssignment(t *testing.T) {
	a, tt, repos := professionalGroupTester(t)
	point := func(label string) ui.Point {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		return ui.Point{X: r.X + 36, Y: r.Y + r.H/2}
	}
	drag := func(from, to string) {
		t.Helper()
		start, end := point(from), point(to)
		tt.Press(start, 0)
		tt.MoveTo(ui.Point{X: start.X + 10, Y: start.Y})
		tt.MoveTo(end)
		tt.Release(end)
		homeKeyboardFrames(tt)
	}
	drag("Beta", "Alpha")
	if point("Beta").Y >= point("Alpha").Y || !slices.Equal(a.recentRepositories, repos) {
		t.Fatal("header reorder changed history or did not move")
	}
	drag("Open "+repos[0].Path, "Beta")
	repos[0].Group = "Beta"
	if !slices.Equal(a.recentRepositories, repos) || !slices.Equal(loadRecentRepositories(a.pathUserData), repos) || a.state != stateEmpty {
		t.Fatal("drop must change only the selected record's group and persist it")
	}
	drag("Open "+repos[0].Path, "Open "+repos[2].Path)
	if !slices.Equal(a.recentRepositories, repos) {
		t.Fatal("drop into an incompatible built-in category changed a pinned repository")
	}
}

func TestProfessionalManagerGroupFilterAndKeyboard(t *testing.T) {
	a, tt, repos := professionalGroupTester(t)
	key := func(k ui.Key) { tt.Key(0, k); homeKeyboardFrames(tt) }
	if err := tt.Focus("Alpha"); err != nil {
		t.Fatal(err)
	}
	key(ui.KeyLeft)
	if tt.HasText(repos[0].Path) {
		t.Fatal("left did not collapse group")
	}
	if err := tt.Click("Search recent folders"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ALPHA")
	homeKeyboardFrames(tt)
	if !tt.HasText(repos[0].Path) || tt.HasText(repos[1].Path) || a.selectedRecent != 0 {
		t.Fatal("search did not expose the matching folded group")
	}
	key(ui.KeyEscape)
	if a.recentFilter != "" || !a.professionalHomeManagerOpen || tt.HasText(repos[0].Path) {
		t.Fatal("clearing search did not restore the prior folds")
	}
	if err := tt.Focus("Alpha"); err != nil {
		t.Fatal(err)
	}
	key(ui.KeyRight)
	key(ui.KeyRight)
	if !tt.Focused("Open " + repos[0].Path) {
		t.Fatal("right did not enter the expanded group")
	}
	key(ui.KeyDown)
	if !tt.Focused("Beta") {
		t.Fatal("down skipped the next group header")
	}
	tt.Key(ui.Shift, ui.KeyF10)
	homeKeyboardFrames(tt)
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Move group up"); !ok {
		t.Fatal("group menu missing")
	}
	key(ui.KeyEscape)
	key(ui.KeyEnd)
	if !tt.Focused("Open "+repos[1].Path) || a.selectedRecent != 1 {
		t.Fatal("End did not select last visible repository")
	}
	if err := tt.RightClick("Open " + repos[1].Path); err != nil {
		t.Fatal(err)
	}
	homeKeyboardFrames(tt)
	for _, label := range []string{"Move to group", "Remove from list", "Open"} {
		if !tt.HasText(label) {
			t.Fatalf("row context menu missing %s", label)
		}
	}
}

func TestProfessionalGroupKeyRejectsStaleTarget(t *testing.T) {
	a, _, repos := professionalGroupTester(t)
	home := newProfessionalHomeState()
	if a.assignProfessionalGroup(home, recentKey(filepath.Join(t.TempDir(), "gone"), false), "Other") ||
		a.assignProfessionalGroup(home, recentKey(repos[0].Path, false), "bad\nname") ||
		!slices.Equal(a.recentRepositories, repos) {
		t.Fatal("stale or invalid group move changed history")
	}
}
