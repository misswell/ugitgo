package app

import (
	"math"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// Inspect the first interactive frame. Refreshing before the first drag
// would hide a stale grip left behind by a toolbar height change.
func TestProfessionalChangesFirstDragAfterToolbarReflow(t *testing.T) {
	h, _ := changesTestApp(t, []repository.File{
		{Path: "staged.txt", Status: "M ", Staged: true, Tracked: true},
	})
	a := h.app
	for _, width := range []float32{0, 240, 320} {
		if width != 0 {
			a.professionalChangesWidthDragged = true
			a.professionalChangesPaneWidth = width
			h.refresh()
		}
		body := requireRect(t, h.tester, "Changes sections")
		before := a.changesTopHeight
		line := body.Y + before
		found := false
		for _, item := range h.tester.AccessAll() {
			r := item.Bounds
			if item.Name != "Drag to resize" || item.Offscreen || r.W <= r.H ||
				math.Abs(float64(r.X-body.X)) > 1 || math.Abs(float64(r.W-body.W)) > 1 {
				continue
			}
			if math.Abs(float64(r.Y+r.H/2-line)) <= 1 {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("no grip centered at y=%v in %+v", line, body)
		}
		dragTo(t, h.tester, body.X+body.W/2, line, 0, -24)
		if a.changesTopAuto || math.Abs(float64(a.changesTopHeight-before+24)) > 1 {
			t.Fatalf("width %v: drag from %v to %v, auto=%v", body.W, before, a.changesTopHeight, a.changesTopAuto)
		}
	}
}

func TestProfessionalChangesFoldedMergeHeaderPitch(t *testing.T) {
	h, _ := changesTestApp(t, []repository.File{
		{Path: "conflict.txt", Status: "UU", Unstaged: true, HasMergeConflicts: true},
		{Path: "staged.txt", Status: "M ", Staged: true, Tracked: true},
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
	})
	h.app.stagedExpanded, h.app.changesExpanded = false, false
	for _, open := range []bool{true, false, true} {
		h.app.mergeExpanded = open
		h.refresh()
		staged := requireRect(t, h.tester, "Expand Staged Changes")
		changes := requireRect(t, h.tester, "Expand Changes")
		// A 32 DIP header and a 10 DIP space separate the two toggles.
		if math.Abs(float64(changes.Y-staged.Y-42)) > 1 {
			t.Errorf("merge open=%v: folded headers at %+v and %+v", open, staged, changes)
		}
	}
}
