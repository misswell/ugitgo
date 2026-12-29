package app

import (
	"context"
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

func TestProfessionalTableCompareCancelKeepsInputs(t *testing.T) {
	a := newApp(fakeOpener{})
	var state *tableComparePageState
	tt := ui.NewTester(func() {
		newUI()
		state = newTableComparePageState(a)
		a.tableCompareHeader(state, ui.NewSignal(false))
	}, 640, 480)
	t.Cleanup(tt.Close)
	tt.Frame()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	state.sourcePath.Set("/example/a.csv")
	state.targetPath.Set("/example/b.tsv")
	state.compareCancel = cancel
	sequence := state.compareSequence.Add(1)
	state.loading.Set(true)
	tt.Frame()
	finishFrames(tt)
	clickProfessionalButton(t, tt, tr("Cancel comparison"))
	finishFrames(tt)
	if ctx.Err() != context.Canceled || state.loading.Peek() || state.compareSequence.Load() == sequence {
		t.Fatal("cancel did not stop work and reject late comparison results")
	}
	if state.sourcePath.Peek() != "/example/a.csv" || state.targetPath.Peek() != "/example/b.tsv" {
		t.Fatal("cancel changed the user's selected files")
	}
	if _, ok := professionalControlInfo(tt, tr("Cancel comparison")); ok {
		t.Fatal("the cancel action should disappear after cancellation")
	}
	if button, ok := professionalControlInfo(tt, tr("Compare tables")); !ok || button.Disabled {
		t.Fatal("compare is unavailable after cancellation")
	}
}

func TestProfessionalTableCompareManualPathSupersedesPicker(t *testing.T) {
	a := newApp(fakeOpener{})
	var state *tableComparePageState
	tt := ui.NewTester(func() {
		newUI()
		state = newTableComparePageState(a)
		a.tableCompareHeader(state, ui.NewSignal(false))
	}, 1024, 480)
	t.Cleanup(tt.Close)
	tt.Frame()
	source, target := state.sourcePickSeq.Add(1), state.targetPickSeq.Add(1)
	if err := tt.Click(tr("Source file path")); err != nil {
		t.Fatal(err)
	}
	tt.Type("manual.csv")
	tt.Frame()
	if state.sourcePickSeq.Load() == source || state.targetPickSeq.Load() != target {
		t.Fatal("editing the source must invalidate only the source picker")
	}
	source = state.sourcePickSeq.Load()
	if err := tt.Click(tr("Target file path")); err != nil {
		t.Fatal(err)
	}
	tt.Type("other.xlsx")
	tt.Frame()
	if state.sourcePickSeq.Load() != source || state.targetPickSeq.Load() == target {
		t.Fatal("editing the target must invalidate only the target picker")
	}
}
