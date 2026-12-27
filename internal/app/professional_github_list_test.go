package app

import (
	"fmt"
	"slices"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/FleetingEcho/lazygitGo/internal/forge"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type professionalGitHubListFixture struct {
	*harness
	selected         string
	chosen           []forge.HostedRepository
	refreshes, loads int
}

func newProfessionalGitHubListFixture(t *testing.T, items []forge.HostedRepository) *professionalGitHubListFixture {
	t.Helper()
	previous := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = previous })
	a := newApp(fakeOpener{})
	a.clonePicker = clonePickerState{source: "cli/github", items: items}
	f := &professionalGitHubListFixture{harness: &harness{app: a}}
	f.tester = ui.NewTester(func() {
		newUI()
		a.attachUI()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start)).Children(func() {
			a.professionalGitHubList(func() string { return f.selected }, func(item forge.HostedRepository) {
				f.chosen = append(f.chosen, item)
				f.selected = item.FullName
			}, func() { f.refreshes++ }, func() { f.loads++ })
		})
	}, 740, 320)
	t.Cleanup(f.tester.Close)
	t.Cleanup(func() { requireClean(t, f.tester) })
	f.refresh()
	return f
}

func (f *professionalGitHubListFixture) click(t *testing.T, label string) {
	t.Helper()
	if err := f.tester.Click(label); err != nil {
		t.Fatalf("click %q: %v", label, err)
	}
	f.refresh()
}

func TestProfessionalGitHubListCompactGeometryAndSingleSelection(t *testing.T) {
	items := hostedFixtures()[:2]
	f := newProfessionalGitHubListFixture(t, items)
	tt := f.tester
	for _, width := range []float32{740, 484, 900} {
		tt.Resize(width, 320)
		f.refresh()
		search, ok := tt.Find("Search repositories")
		refresh := professionalButtonBounds(t, tt, "Refresh repositories")
		first := professionalButtonBounds(t, tt, "Choose octo/rocket")
		second := professionalButtonBounds(t, tt, "Choose octo/notes")
		if !ok || search.H != 28 || search.W != min(width, 740)-46 ||
			refresh.X+refresh.W/2 != search.X+search.W+23 || refresh.Y+refresh.H/2 != search.Y+14 {
			t.Fatalf("width %.0f search=%+v refresh=%+v", width, search, refresh)
		}
		if first.H != 28 || second.Y != first.Y+28 || first.X != search.X+11 || first.Y != search.Y+28+12+6 {
			t.Fatalf("compact list insets or row heights changed: search=%+v first=%+v second=%+v", search, first, second)
		}
	}
	// The accessible action still includes the full name ("Choose octo/rocket").
	if !tt.HasExactText("rocket") || !tt.HasExactText("notes") || tt.HasExactText("octo/rocket") || tt.HasText(items[0].Description) {
		t.Fatal("single owner should show compact repository names only")
	}
	if _, ok := tt.Find("Collapse octo"); ok {
		t.Fatal("a single owner does not need a disclosure row")
	}
	checked := func(label string) bool {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing repository button %q", label)
		}
		return info.Checked
	}
	f.click(t, "Choose octo/rocket")
	if !slices.Equal(f.chosen, items[:1]) || !checked("Choose octo/rocket") || f.app.cloneURL != "" || f.refreshes != 0 || f.loads != 0 {
		t.Fatal("one click should report exactly the original repository and follow external selection")
	}
	f.selected = items[1].FullName
	f.refresh()
	if checked("Choose octo/rocket") || !checked("Choose octo/notes") || len(f.chosen) != 1 {
		t.Fatal("external selection did not move independently of choose")
	}
}

func TestProfessionalGitHubListGroupsFilterAndKeyboard(t *testing.T) {
	items := []forge.HostedRepository{
		{FullName: "octo/tools", Private: true}, {FullName: "team/tools"},
		{FullName: "octo/notes", Description: "meeting minutes"},
	}
	f := newProfessionalGitHubListFixture(t, items)
	tt := f.tester
	f.click(t, "Collapse octo")
	if tt.HasText("notes") || !tt.HasText("tools") {
		t.Fatal("folding one owner hid a sibling or retained its children")
	}
	f.click(t, "Expand octo")
	f.click(t, "Collapse all groups")
	if tt.HasText("notes") || tt.HasText("tools") || len(f.chosen) != 0 {
		t.Fatal("folding groups chose a repository or left rows visible")
	}
	f.click(t, "Expand all groups")
	if !tt.HasText("notes") || !tt.HasText("tools") {
		t.Fatal("expand all did not restore repository names")
	}
	f.click(t, "Collapse octo")
	f.click(t, "Search repositories")
	tt.Type("tools")
	f.refresh()
	if !tt.HasText("octo/tools") || !tt.HasText("team/tools") || tt.HasText("notes") || slices.Contains(tt.Texts(), "octo") {
		t.Fatal("filter should flatten folded groups and disambiguate duplicate names")
	}
	tt.Key(0, ui.KeyDown)
	f.refresh()
	tt.Key(0, ui.KeyDown)
	f.refresh()
	if len(f.chosen) != 0 {
		t.Fatal("keyboard navigation selected before Enter")
	}
	tt.Key(0, ui.KeyEnter)
	f.refresh()
	if !slices.Equal(f.chosen, items[1:2]) {
		t.Fatalf("Enter selected %q, wanted team/tools once", f.selected)
	}
	f.app.clonePicker.query = "meeting minutes"
	f.refresh()
	if !tt.HasText("notes") || tt.HasText("tools") {
		t.Fatal("filter diverged from the picker's multi-word matching")
	}
	f.app.clonePicker.query = ""
	f.refresh()
	if tt.HasText("notes") {
		t.Fatal("clearing the search lost the previous fold")
	}
	f.app.clonePicker.source = "second"
	f.refresh()
	if !tt.HasText("notes") {
		t.Fatal("a different identity inherited the first account's folded groups")
	}
}

func TestProfessionalGitHubListEmptyPartialRefreshAndMore(t *testing.T) {
	f := newProfessionalGitHubListFixture(t, nil)
	p, tt := &f.app.clonePicker, f.tester
	if !tt.HasText("This account has no repositories") {
		t.Fatal("missing empty account message")
	}
	f.click(t, "Refresh repositories")
	p.loading = true
	f.refresh()
	if f.refreshes != 1 || !tt.HasText("Reading repositories…") || tt.HasText("This account has no repositories") {
		t.Fatal("initial loading did not replace the empty state")
	}
	p.items = hostedFixtures()[:1]
	p.more = true
	f.refresh()
	if !tt.HasText("rocket") || tt.HasText("Load more repositories") {
		t.Fatal("partial results should stay selectable without starting a second request")
	}
	f.click(t, "Choose octo/rocket")
	if len(f.chosen) != 1 || f.loads != 0 {
		t.Fatal("partial result selection failed")
	}
	rows := make([]forge.HostedRepository, 0, 1000)
	for n := range 1000 {
		rows = append(rows, forge.HostedRepository{FullName: fmt.Sprintf("owner/project-%04d", n)})
	}
	p.items, p.loading = rows, false
	f.refresh()
	if tt.HasText("project-0999") {
		t.Fatal("the virtual list rendered off-screen rows")
	}
	p.query = "project-1000"
	f.refresh()
	if !tt.HasText("No matching repositories") {
		t.Fatal("missing no-match state while another page is available")
	}
	f.click(t, "Load more repositories")
	if f.loads != 1 || f.refreshes != 1 {
		t.Fatal("load more dispatched the wrong callback")
	}
	p.items = append(rows, forge.HostedRepository{FullName: "owner/project-1000"})
	p.more = false
	f.refresh()
	if !tt.HasText("project-1000") || tt.HasText("Load more repositories") || tt.HasText("No matching repositories") {
		t.Fatal("next page did not respect the active filter or end of list")
	}
}

func TestProfessionalGitHubListOverlappingPagesPreserveOrder(t *testing.T) {
	p := clonePickerState{items: []forge.HostedRepository{
		{FullName: "zeta/one"}, {FullName: "alpha/two"}, {FullName: "zeta/three"},
		{FullName: "zeta/one"}, {FullName: "alpha/one"},
	}}
	grouped := professionalGitHubRows(&p, nil)
	want := []string{"zeta/", "zeta/one", "zeta/three", "alpha/", "alpha/two", "alpha/one"}
	if !slices.Equal(grouped.keys, want) {
		t.Fatalf("grouped page order = %v, want %v", grouped.keys, want)
	}
	p.query = "ONE"
	flat := professionalGitHubRows(&p, map[string]bool{"zeta": true})
	if !slices.Equal(flat.keys, []string{"zeta/one", "alpha/one"}) || len(flat.owners) != 0 {
		t.Fatalf("filtered page order = %v, owners = %v", flat.keys, flat.owners)
	}
}

func TestProfessionalGitHubListTranslations(t *testing.T) {
	for _, language := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for _, key := range []string{"Refresh repositories", "Expand all groups", "Collapse all groups", "Load more repositories"} {
			if got := i18n.Tr(key, language); got == "" || got == key {
				t.Errorf("missing %s translation for %q", language, key)
			}
		}
	}
}
