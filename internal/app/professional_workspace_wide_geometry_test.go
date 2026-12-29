package app

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalWorkspaceWideNativeGeometry(t *testing.T) {
	files := map[string]string{"example.go": "package example"}
	for i := 0; i < 20; i++ {
		files[fmt.Sprintf("z%02d.txt", i)] = "content"
	}
	h, _ := professionalWorkspaceTestAppWithDefaults(t, files, false, 1864)
	// This fixture starts below the native tab strip.
	h.tester.Resize(1864, 1050-titleBarHeight)
	h.refresh()
	closeEnough := func(got, want float32) bool { return math.Abs(float64(got-want)) <= 1 }
	bar := parityBranchSwitchAccessible(t, h.tester, ui.RoleRegion, tr("Workspace path bar")).Bounds
	grid := professionalButtonBounds(t, h.tester, tr("Grid view"))
	list := professionalButtonBounds(t, h.tester, tr("List view"))
	if !closeEnough(bar.X, 70) || !closeEnough(bar.Y+titleBarHeight, 112) || !closeEnough(bar.X+bar.W, 1748) || bar.H != 30 ||
		!closeEnough(grid.X, 1756) || grid.Y != bar.Y || grid.W != 40 || grid.H != 30 ||
		!closeEnough(list.X, 1804) || list.Y != bar.Y || list.W != 40 || list.H != 30 || !closeEnough(list.X+list.W, 1844) {
		t.Fatalf("bar=%+v grid=%+v list=%+v", bar, grid, list)
	}
	name := professionalButtonBounds(t, h.tester, tr("Name"))
	first := parityBranchSwitchAccessible(t, h.tester, ui.RoleText, "example.go").Bounds
	second := parityBranchSwitchAccessible(t, h.tester, ui.RoleText, "z00.txt").Bounds
	if name.H != 30 || !closeEnough(name.Y+titleBarHeight, 142) || !closeEnough(second.Y-first.Y, 30) {
		t.Fatalf("list header=%+v first=%+v second=%+v", name, first, second)
	}
	clickProfessionalButton(t, h.tester, tr("Grid view"))
	h.refresh()
	card := professionalButtonBounds(t, h.tester, "example.go")
	next := professionalButtonBounds(t, h.tester, "z00.txt")
	// The grid exposes one accessible button per card. Its badge and
	// caption are painted children, not independent accessibility nodes.
	mark, ok := h.tester.Find("GO")
	if !ok {
		t.Fatal("grid file badge missing")
	}
	img := h.tester.Image()
	top, bottom := int(card.Y+card.H), 0
	for y := int(mark.Y+mark.H) + 8; y < int(card.Y+card.H)-3; y++ {
		background := img.At(int(card.X)+2, y)
		for x := int(card.X) + 4; x < int(card.X+card.W)-4; x++ {
			if img.At(x, y) != background {
				top, bottom = min(top, y), max(bottom, y+1)
				break
			}
		}
	}
	labelY := float32(top+bottom)/2 + titleBarHeight
	if !closeEnough(card.X+card.W/2, 120) || !closeEnough(next.X-card.X, 100) ||
		!closeEnough(mark.X+mark.W/2, 120) || !closeEnough(mark.Y+mark.H/2+titleBarHeight, 186) ||
		bottom <= top || math.Abs(float64(labelY-230)) > 3 || h.app.professionalWorkspace.gridColumns < 17 {
		t.Fatalf("card=%+v next=%+v mark=%+v caption center=%g columns=%d", card, next, mark, labelY, h.app.professionalWorkspace.gridColumns)
	}
}

func TestProfessionalWorkspaceFileSingleClickOnlySelects(t *testing.T) {
	for _, mode := range []struct {
		name string
		view professionalWorkspaceViewMode
	}{{"list", professionalWorkspaceListView}, {"grid", professionalWorkspaceGridView}} {
		t.Run(mode.name, func(t *testing.T) {
			h, _ := professionalWorkspaceTestApp(t, map[string]string{"example.go": "package example"})
			h.app.setProfessionalWorkspaceViewMode(mode.view)
			h.refresh()
			if err := h.tester.Click("example.go"); err != nil {
				t.Fatal(err)
			}
			h.tester.Advance(time.Second)
			h.refresh()
			s := &h.app.professionalWorkspace
			if !s.active || s.preview != nil || s.selected < 0 || s.ordered[s.selected].Path != "example.go" || h.app.code.active == "example.go" {
				t.Fatal("single click must only select the file")
			}
			doubleClickAt(t, h.tester, "example.go")
			h.waitFor(t, "editor after double click", func() bool {
				return !h.app.professionalWorkspaceShown() && h.app.code.active == "example.go"
			})
		})
	}
}
