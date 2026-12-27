package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalTableCompareMissingPathsScrollIntoView(t *testing.T) {
	a := newApp(fakeOpener{})
	tt := ui.NewTester(func() { newUI(); a.professionalTableComparePage() }, 600, 400)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	tt.Scroll(ui.Point{X: 200, Y: 200}, 0, 1500)
	finishFrames(tt)
	clickProfessionalButton(t, tt, tr("Compare tables"))
	finishFrames(tt)
	message, ok := tt.Find(tr("Choose a source file and a target file."))
	if !ok || message.Y < 56 || message.Y+message.H > 400 {
		t.Fatalf("missing path warning outside the comparison viewport: %+v", message)
	}
}
