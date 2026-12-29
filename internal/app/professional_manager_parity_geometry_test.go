package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// a.view starts below the shell's 45px tab strip. The reference coordinates
// are measured in the full window, so translate them before comparing bounds.
func managerReferenceRect(t *testing.T, got ui.Rect, x, y, w, h float32) {
	t.Helper()
	want := ui.Rect{X: x, Y: y - 45, W: w, H: h}
	if !homeLayoutAligned(got.X, want.X) || !homeLayoutAligned(got.Y, want.Y) ||
		!homeLayoutAligned(got.W, want.W) || !homeLayoutAligned(got.H, want.H) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestProfessionalManagerReferenceGeometry(t *testing.T) {
	previous := currentLanguage
	t.Cleanup(func() { currentLanguage = previous })
	a, tt, _ := recentTester(t, recentRepository{Path: nativePath("/work/project"), Name: "project"})
	a.settings.Language = "zh-Hans"
	tt.Resize(1864, 1005)
	homeKeyboardFrames(tt)
	if err := tt.Click(tr("Open repository")); err != nil {
		t.Fatal(err)
	}
	homeKeyboardFrames(tt)
	managerReferenceRect(t, homeLayoutRect(t, tt, tr("Open")), 20, 154, 100, 39)
	managerReferenceRect(t, homeLayoutRect(t, tt, tr("Recent")), 161, 108, 100, 39)
	managerReferenceRect(t, homeLayoutRect(t, tt, tr("Search recent folders"), ui.RoleTextField), 302, 136, 860, 32)
	managerReferenceRect(t, homeLayoutRect(t, tt, trf("Open %s", nativePath("/work/project"))), 302, 188, 860, 60)
	if err := tt.Click(tr("Open…")); err != nil {
		t.Fatal(err)
	}
	homeKeyboardFrames(tt)
	alias := homeLayoutRect(t, tt, tr("Alias (optional)"), ui.RoleTextField)
	managerReferenceRect(t, alias, 302, 196, 746, 28)
	group := homeLayoutRect(t, tt, tr("Group"), ui.RoleTextField)
	if !homeLayoutAligned(group.X, 302) || !homeLayoutAligned(group.Y, 255-45) || group.H != 28 {
		t.Fatalf("group: %+v", group)
	}
	managerReferenceRect(t, homeLayoutRect(t, tt, tr("Open repository")), 302, 313, 120, 28)
	if err := tt.Click(tr("Add")); err != nil {
		t.Fatal(err)
	}
	homeKeyboardFrames(tt)
	managerReferenceRect(t, homeLayoutRect(t, tt, tr("Name"), ui.RoleTextField), 302, 136, 1160, 28)
	managerReferenceRect(t, homeLayoutRect(t, tt, tr("Description"), ui.RoleTextField), 302, 192, 1160, 100)
	newGroup := homeLayoutRect(t, tt, tr("Group"), ui.RoleTextField)
	newPath := homeLayoutRect(t, tt, tr("Local repository path"), ui.RoleTextField)
	if newGroup.X != 302 || newGroup.Y != 324-45 || newGroup.H != 28 || newPath.X != 302 || newPath.Y != 606-45 {
		t.Fatalf("new group=%+v path=%+v", newGroup, newPath)
	}
	managerReferenceRect(t, homeLayoutRect(t, tt, tr("Create repository")), 302, 678, 120, 28)
}

func TestProfessionalManagerCloneReferenceGeometry(t *testing.T) {
	(&fakeHost{}).use(t)
	h := cloneTestApp(t, fakeOpener{})
	h.tester.Resize(1864, 1005)
	for _, label := range []string{"Clone repository", "URL (Git)"} {
		if err := h.tester.Click(label); err != nil {
			t.Fatal(err)
		}
		h.refresh()
	}
	url := homeLayoutRect(t, h.tester, "Remote repository URL", ui.RoleTextField)
	account := homeLayoutRect(t, h.tester, "Choose account")
	path := homeLayoutRect(t, h.tester, "Local repository path", ui.RoleTextField)
	choose := homeLayoutRect(t, h.tester, "Choose")
	if url.X != 313 || url.Y != 126-45 || url.H != 28 || account.X+account.W-url.X != 690 ||
		path.X != 313 || path.Y != 186-45 || path.H != 28 || choose.W != 58 || choose.H != 28 {
		t.Fatalf("url=%+v account=%+v path=%+v choose=%+v", url, account, path, choose)
	}
	managerReferenceRect(t, homeLayoutRect(t, h.tester, "Clone and open"), 313, 234, 120, 25)
}
