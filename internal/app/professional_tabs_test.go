package app

import (
	"image"
	"os"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func settledTitleTabs(tt *ui.Tester) {
	redraw()
	tt.Frame()
	finishFrames(tt)
}

func TestProfessionalRepositoryPickerTrafficLightAlignment(t *testing.T) {
	before := systemWindowControls
	systemWindowControls = true
	t.Cleanup(func() { systemWindowControls = before })
	s, tt, _ := newShellTester(t, repository.Snapshot{})
	home := s.activeTab()
	repo := readyShellTab(s, nativePath("/work/InteractionDemo"))
	s.activate(s.indexOf(repo))
	tt.SetDark(true)
	for _, bar := range []ui.TitleBar{{Height: 28, Left: 68}, {Height: 52, Left: 72}, {}, {Height: 28, Left: 72}} {
		tt.SetTitleBar(bar)
		settledTitleTabs(tt)
		picker := requireRect(t, tt, "Repositories")
		tab := homeLayoutRect(t, tt, repo.title(), ui.RoleTab)
		centerY := tab.Center().Y
		if bar.Left > 0 {
			centerY = float32(macOSTrafficLightInset.Y) + macOSWindowButtonHeight/2
		}
		if picker.W != 26 || picker.H != 26 || picker.X < bar.Left || picker.Center().Y != centerY {
			t.Fatalf("bar %+v: picker %+v, expected center y=%g", bar, picker, centerY)
		}
		checkCenteredForeground(t, tt.Image(), "repository picker", picker)
		for _, name := range []string{"New tab", "Check for updates", "All tabs"} {
			if r := requireRect(t, tt, name); r.Center().Y != tab.Center().Y {
				t.Errorf("%s %+v moved off the tab axis %+v", name, r, tab)
			}
		}
	}
	picker := homeLayoutRect(t, tt, "Repositories", ui.RoleButton)
	if dir := os.Getenv("MYGO_SHOTS"); dir != "" {
		saveScreenshot(t, dir, "professional-folder-traffic-lights", tt)
	}
	tt.RightClickAt(picker.Center())
	settledTitleTabs(tt)
	if s.activeTab() != repo {
		t.Fatal("right-click on folder changed the active tab")
	}
	tt.MoveTo(ui.Point{X: picker.X, Y: picker.Y + picker.H + 8})
	tt.MoveTo(picker.Center())
	tt.Advance(time.Second)
	if !tt.HasText("Open repository folder") || s.activeTab() != repo {
		t.Fatal("hover should show the repository tooltip without switching tabs")
	}
	tt.ClickAt(ui.Point{X: picker.Center().X, Y: picker.Y + 2})
	settledTitleTabs(tt)
	if s.activeTab() != home || !tt.HasText("Recent repositories") {
		t.Fatalf("top of picker %+v did not open recent repositories: tabs %s, active %s, manager %v", picker, s.tabTitles(), s.activeTab().title(), s.activeApp().professionalHomeManagerOpen)
	}
}

func TestProfessionalRepositoryPickerResumesManager(t *testing.T) {
	s, tt, _ := newShellTester(t, repository.Snapshot{})
	home := s.activeTab()
	click := func(label string) {
		t.Helper()
		clickProfessionalButton(t, tt, label)
		settledTitleTabs(tt)
	}
	click("Repositories")
	click("Open…")
	if !tt.Focused("Folder path") {
		t.Fatal("path field did not receive focus")
	}
	tt.Type("work/example")
	picker := homeLayoutRect(t, tt, "Repositories", ui.RoleButton)
	tt.ClickAt(picker.Center())
	tt.PressButton(picker.Center(), 0, 2)
	tt.ReleaseButton(picker.Center(), 0)
	settledTitleTabs(tt)
	if len(s.tabs) != 1 || s.activeTab() != home || home.app.path != "work/example" || !tt.HasText("Folder path") {
		t.Fatal("repeated folder click duplicated Home or lost the path draft")
	}
	click("Close repository manager")
	if home.app.professionalHomeManagerOpen || home.app.path != "" {
		t.Fatalf("closing the manager left open=%v path=%q state=%v", home.app.professionalHomeManagerOpen, home.app.path, home.app.state)
	}
	click("Repositories")
	if !tt.HasText("Folder path") || home.app.path != "" {
		t.Fatalf("reopen should restore the page without its old path: %+v, open=%v request=%v path=%q", s.managerLocation, home.app.professionalHomeManagerOpen, home.app.professionalManagerRequested, home.app.path)
	}
	click("Favorites")
	click("Close repository manager")
	repo := readyShellTab(s, nativePath("/work/InteractionDemo"))
	s.activate(s.indexOf(repo))
	settledTitleTabs(tt)
	click("Repositories")
	if s.activeTab() != home || len(s.tabs) != 2 || !tt.HasText("Favorite repositories") {
		t.Fatalf("folder did not reuse Favorites: %+v", s.managerLocation)
	}
	click("Close repository manager")
	click("Open repository")
	if !tt.HasText("Recent repositories") {
		t.Fatal("explicit Open repository must start on Recent")
	}
	click("Clone")
	click("URL (Git)")
	click("Close repository manager")
	click("Repositories")
	if !tt.Focused("Remote repository URL") {
		t.Fatalf("folder did not restore the URL page: %+v", s.managerLocation)
	}
}

func TestProfessionalTabGeometry(t *testing.T) {
	before := systemWindowControls
	systemWindowControls = true
	t.Cleanup(func() { systemWindowControls = before })
	s, tt, _ := newShellTester(t, repository.Snapshot{})
	tt.SetDark(true)
	tt.SetTitleBar(ui.TitleBar{Height: 28, Left: 68})
	tt.Resize(1864, 900)
	short := readyShellTab(s, nativePath("/work/abc"))
	english := readyShellTab(s, nativePath("/work/InteractionDemo"))
	han := readyShellTab(s, nativePath("/work/研发仓库"))
	long := readyShellTab(s, nativePath("/work/example-with-an-extra-long-repository-title-for-layout-checks"))
	s.activate(s.indexOf(long))
	settledTitleTabs(tt)
	tabRect := func(tab *tab) ui.Rect { return homeLayoutRect(t, tt, tab.title(), ui.RoleTab) }
	ab, en, cn, ln := tabRect(short), tabRect(english), tabRect(han), tabRect(long)
	if first := tabRect(s.tabs[0]); first.X != 103 || first.Y != 9 || first.H != 36 {
		t.Fatalf("first professional tab %+v", first)
	}
	if ab.W != 120 || cn.W != 120 || en.W <= 120 || ln.W <= 220 {
		t.Fatalf("incorrect intrinsic widths: short %+v English %+v Chinese %+v long %+v", ab, en, cn, ln)
	}
	for _, pair := range [][2]ui.Rect{{ab, en}, {en, cn}, {cn, ln}} {
		homeLayoutPair(t, pair[0], pair[1], 0, 36)
	}
	// The accessibility tree exposes a tab as a single element. Inspect its
	// nested close button through the layout tree, as the pointer does.
	closeBox, ok := tt.Find("Close tab " + long.title())
	if !ok {
		t.Fatal("active tab lacks its close button")
	}
	if closeBox.W != 20 || closeBox.H != 20 || !homeLayoutAligned(closeBox.Center().Y, ln.Center().Y) || !homeLayoutAligned(ln.X+ln.W-closeBox.Center().X, 20) {
		t.Fatalf("close control %+v in %+v", closeBox, ln)
	}
	plus := homeLayoutRect(t, tt, "New tab", ui.RoleButton)
	if !homeLayoutAligned(plus.Center().X-ln.X-ln.W, 31) || !homeLayoutAligned(plus.Center().Y, ln.Center().Y) {
		t.Fatalf("plus control %+v after %+v", plus, ln)
	}
	t.Logf("short=%v english=%v chinese=%v long=%v close=%+v plus=%+v", ab.W, en.W, cn.W, ln.W, closeBox, plus)
	checkProfessionalTabInk(t, tt.Image(), ln, true)
	checkProfessionalTabInk(t, tt.Image(), en, true)
	if dir := os.Getenv("MYGO_SHOTS"); dir != "" {
		saveScreenshot(t, dir, "professional-title-names", tt)
	}
	s.activate(s.indexOf(short))
	settledTitleTabs(tt)
	if tabRect(long) != ln || tabRect(short) != ab {
		t.Fatal("changing the active tab moved a neighbour")
	}
	checkProfessionalTabInk(t, tt.Image(), ab, false)
}

// The short-name minimum leaves extra space on the right. A natural-width
// name ends at the start of its close slot, even when that slot is empty.
func checkProfessionalTabInk(t *testing.T, frame *image.RGBA, tab ui.Rect, natural bool) {
	t.Helper()
	var ink image.Rectangle
	for y := int(tab.Y) + 2; y < int(tab.Y+tab.H)-2; y++ {
		for x := int(tab.X) + 2; x < int(tab.X+tab.W)-30; x++ {
			c := frame.RGBAAt(x, y)
			if max(c.R, c.G, c.B) >= 115 {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	left, right := float32(ink.Min.X)-tab.X, tab.X+tab.W-float32(ink.Max.X)
	top, bottom := float32(ink.Min.Y)-tab.Y, tab.Y+tab.H-float32(ink.Max.Y)
	t.Logf("tab %.0f: ink insets top=%v right=%v bottom=%v left=%v", tab.W, top, right, bottom, left)
	if ink.Empty() || left < 14 || left > 17 || top < 10 || bottom < 10 || absF(top-bottom) > 3 || right < 30 || natural && right > 33 {
		t.Fatalf("text foreground %v in %+v with insets %v %v %v %v", ink, tab, top, right, bottom, left)
	}
}

// On a live window, a moving highlight used to cover the old name until
// another frame was painted. Check the first paint with motion enabled.
func TestProfessionalTabFirstFrameKeepsNamesVisible(t *testing.T) {
	before := modalMotionEnabled
	modalMotionEnabled = true
	t.Cleanup(func() { modalMotionEnabled = before })
	s, tt, _ := newShellTester(t, repository.Snapshot{})
	tt.SetDark(true)
	short := readyShellTab(s, nativePath("/work/abc"))
	long := readyShellTab(s, nativePath("/work/InteractionDemo"))
	s.activate(s.indexOf(short))
	settledTitleTabs(tt)
	tt.Advance(time.Second)
	left := s.tabHandle(short).Bounds()
	right := s.tabHandle(long).Bounds()
	fill := func(r ui.Rect) [4]uint8 {
		c := tt.Image().RGBAAt(int(r.X)+6, int(r.Y)+5)
		return [4]uint8{c.R, c.G, c.B, c.A}
	}
	on, off := fill(left), fill(right)
	if on == off {
		t.Fatal("the selected repository needs a distinct background")
	}
	s.activate(s.indexOf(long))
	redraw()
	tt.Frame()
	if fill(left) != off || fill(right) != on {
		t.Fatalf("first frame did not move the selected background: got %v / %v, want %v / %v", fill(left), fill(right), off, on)
	}
	checkProfessionalTabInk(t, tt.Image(), left, false)
	checkProfessionalTabInk(t, tt.Image(), right, true)
}

func TestProfessionalTabPinInPlace(t *testing.T) {
	s, tt, _ := newShellTester(t, repository.Snapshot{})
	first := readyShellTab(s, nativePath("/work/first"))
	second := readyShellTab(s, nativePath("/work/InteractionDemo"))
	third := readyShellTab(s, nativePath("/work/third"))
	s.activate(s.indexOf(second))
	settledTitleTabs(tt)
	start := homeLayoutRect(t, tt, second.title(), ui.RoleTab)
	if err := tt.RightClick(second.title()); err != nil {
		t.Fatal(err)
	}
	settledTitleTabs(tt)
	if err := tt.Click("Pin tab"); err != nil {
		t.Fatal(err)
	}
	settledTitleTabs(tt)
	pin := homeLayoutRect(t, tt, second.title(), ui.RoleTab)
	if !second.pinned || s.activeTab() != second || s.indexOf(first)+1 != s.indexOf(second) || s.indexOf(third) != s.indexOf(second)+1 || pin.X != start.X || !homeLayoutAligned(start.W-pin.W, 25) || !tt.HasExactText(second.title()) {
		t.Fatalf("pin=%+v before=%+v tabs=%s", pin, start, s.tabTitles())
	}
	if _, ok := tt.Find("Close tab " + second.title()); ok {
		t.Fatal("pin retains its close button")
	}
	s.closeRight(second)
	settledTitleTabs(tt)
	if s.indexOf(third) != -1 || s.indexOf(first) < 0 {
		t.Fatalf("close right after pin: %s", s.tabTitles())
	}
	s.togglePin(second)
	settledTitleTabs(tt)
	if second.pinned || homeLayoutRect(t, tt, second.title(), ui.RoleTab) != start {
		t.Fatal("unpin lost the original geometry")
	}
}

func TestProfessionalTabOverflowFollowsSelection(t *testing.T) {
	s, tt, _ := newShellTester(t, repository.Snapshot{})
	tt.Resize(720, 520)
	first := readyShellTab(s, nativePath("/group1/same"))
	for _, name := range []string{"one", "two", "three", "four", "five", "six"} {
		readyShellTab(s, nativePath("/work/"+name))
	}
	last := readyShellTab(s, nativePath("/group2/same"))
	s.activate(s.indexOf(last))
	settledTitleTabs(tt)
	if s.tabScroll.MaxX() <= 0 || s.tabScroll.X() <= 0 {
		t.Fatalf("not scrolled to selected tab: %v of %v", s.tabScroll.X(), s.tabScroll.MaxX())
	}
	lastRect := s.tabHandle(last).Bounds()
	plus := homeLayoutRect(t, tt, "New tab", ui.RoleButton)
	if lastRect.W != 120 || lastRect.X+lastRect.W > plus.X+0.5 || lastRect.X < 0 {
		t.Fatalf("last=%+v plus=%+v", lastRect, plus)
	}
	if first.tooltip() == last.tooltip() {
		t.Fatal("duplicate names need distinct full paths")
	}
	if dir := os.Getenv("MYGO_SHOTS"); dir != "" {
		saveScreenshot(t, dir, "professional-title-overflow", tt)
	}
	s.activate(s.indexOf(first))
	settledTitleTabs(tt)
	f := s.tabHandle(first).Bounds()
	if f.X < 0 || f.W != 120 || f.X+f.W > plus.X {
		t.Fatalf("first tab not revealed %+v", f)
	}
	tt.Resize(1864, 900)
	settledTitleTabs(tt)
	if s.tabScroll.X() > 0.5 || s.tabScroll.MaxX() > 0.5 {
		t.Fatal("scroll offset remained after expanding the window")
	}
}
