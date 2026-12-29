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
