package app

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalHomeReferenceDesktop(t *testing.T) {
	previous := currentLanguage
	t.Cleanup(func() { currentLanguage = previous })
	var repos []recentRepository
	for i := 0; i < 11; i++ {
		repos = append(repos, recentRepository{Path: nativePath(fmt.Sprintf("/work/project-%02d", i))})
	}
	a, tt, _ := recentTester(t, repos...)
	a.settings.Language = "zh-Hans"
	tt.Resize(1864, 1050)
	homeKeyboardFrames(tt)
	clone := homeLayoutRect(t, tt, tr("Clone repository"))
	search := homeLayoutRect(t, tt, tr("Search recent folders"), ui.RoleTextField)
	if clone.X != 50 || clone.Y != 95 || clone.W != 180 || clone.H != 36 || search.X != 280 || search.Y != 95 || search.W != 500 || search.H != 36 {
		t.Fatalf("reference controls: clone=%+v search=%+v", clone, search)
	}
	var previousTab ui.Rect
	for i, label := range []string{"Recent", "Favorites", "All"} {
		tab := homeLayoutRect(t, tt, tr(label))
		if i == 0 && tab.X != search.X || i > 0 && !homeLayoutAligned(tab.X-previousTab.X-previousTab.W, 20) {
			t.Fatalf("tab %s=%+v previous=%+v", label, tab, previousTab)
		}
		previousTab = tab
	}
	if !tt.HasExactText("最近使用的") || !tt.HasExactText("收藏的") || tt.HasExactText(tr("Recent repositories")) {
		t.Fatal("home tab labels or duplicate heading do not match the reference")
	}
	first := homeLayoutRect(t, tt, trf("Open %s", repos[0].Path))
	if first.X != 280 || first.H != 31 || first.Center().Y < 185 || first.Center().Y > 189 {
		t.Fatalf("first recent row=%+v", first)
	}
	homeLayoutRect(t, tt, tr("More"))
	resource, found := tt.Find("资源链接")
	if !found || resource.X < 1734 || resource.X > 1736 {
		t.Fatalf("resource heading=%+v found=%v", resource, found)
	}
	for _, text := range []string{"资源链接", "ugitgo 帮助文档", "Git学习资源", "反馈与支持", "反馈问题", "本项目"} {
		if !tt.HasExactText(text) {
			t.Errorf("missing resource text %q", text)
		}
	}
}

func TestProfessionalHomeReferenceAt1024(t *testing.T) {
	previous := currentLanguage
	t.Cleanup(func() { currentLanguage = previous })
	s, tt, updates, home, _ := parityReviewFixture(t, false, 1024, 660)
	s.settings.Language = "zh-Hans"
	s.activeApp().settings.Language = "zh-Hans"
	s.activate(s.indexOf(home))
	updates.pump(t, tt, "home", func() bool { return s.activeTab() == home && tt.HasText(tr("Clone repository")) })
	finishFrames(tt)
	search := homeLayoutRect(t, tt, tr("Search recent folders"), ui.RoleTextField)
	if search.X != 280 || search.Y != 95 || search.H != 36 || !homeLayoutAligned(search.W, 307.5) {
		t.Fatalf("search %+v", search)
	}
	for i, label := range []string{"Clone repository", "Open repository", "New repository", "Restore", "Settings", "Scheduled tasks", "Table compare"} {
		r := homeLayoutRect(t, tt, tr(label), ui.RoleButton)
		y := []float32{95, 151, 207, 263, 319, 473, 529}[i]
		if r.X != 50 || r.Y != y || r.W != 180 || r.H != 36 {
			t.Errorf("%s: %+v, expected (50,%v) 180x36", label, r, y)
		}
	}
	resource, ok := tt.Find(tr("Resource links"))
	if !ok || !homeLayoutAligned(resource.X, 895) {
		t.Errorf("resource %+v, found=%v", resource, ok)
	}
	learn := homeLayoutRect(t, tt, tr("Learn Git"))
	feedback := homeLayoutRect(t, tt, tr("Feedback"))
	if learn.X != resource.X || feedback.X != resource.X || learn.H != 28 || feedback.H != 28 || !homeLayoutAligned(feedback.Center().Y, 238) {
		t.Errorf("resource links learn=%+v feedback=%+v", learn, feedback)
	}
	if err := tt.Click(tr("Open repository")); err != nil {
		t.Fatal(err)
	}
	settledTitleTabs(tt)
	for i, label := range []string{"Clone", "Open", "Add"} {
		r := homeLayoutRect(t, tt, tr(label))
		if r.X != 20 || r.Y != float32(108+45*i) || r.W != 100 || r.H != 39 {
			t.Errorf("sidebar %s %+v", label, r)
		}
	}
	close := homeLayoutRect(t, tt, tr("Close repository manager"))
	filter := homeLayoutRect(t, tt, tr("Search recent folders"), ui.RoleTextField)
	if close.Center().X != 998 || close.Center().Y != 70 || filter.X != 302 || filter.Y != 136 || filter.H != 32 || !tt.HasExactText("最近使用的仓库") || !tt.HasExactText("新增") {
		t.Errorf("manager header: close=%+v filter=%+v", close, filter)
	}
}
