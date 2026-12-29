package app

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTerminalSplitHeaderActionsResize(t *testing.T) {
	a := newApp(fakeOpener{})
	a.term.sessions = []terminalSessionState{{id: 1, name: strings.Repeat("long name ", 12), directory: "/work/project"}}
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() { a.terminalSessionHeader(1) })
	}, 360, 200)
	t.Cleanup(tt.Close)
	for _, width := range []float32{360, 156, 128, 62, 32, 280} {
		tt.Resize(width, 200)
		redraw()
		tt.Frame()
		finishFrames(tt)
		labels := []string{tr("Focus terminal") + " 1"}
		if width >= 138 {
			labels = append(labels, tr("Search terminal")+" 1", tr("Rename terminal")+" 1", tr("Close terminal")+" 1")
		} else if width >= 56 {
			labels = append(labels, tr("More actions")+" 1")
		}
		var right float32
		for _, label := range labels {
			r, ok := tt.Find(label)
			if !ok || r.X < right || r.X+r.W > width+0.5 || r.W < 23 || r.H < 22 || !testControlFullyVisible(tt, label) {
				t.Fatalf("width %g: %q %+v, previous right %g", width, label, r, right)
			}
			right = r.X + r.W
		}
	}
}
