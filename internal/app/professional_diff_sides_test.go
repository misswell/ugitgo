package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestProfessionalDiffSidesWithoutVerifiedMetadata(t *testing.T) {
	a := newApp(fakeOpener{})
	change := changeRow{file: parityPendingSnapshot().Files[0], staged: true}
	a.diffKey = change.file.Path + "\x00staged"
	a.diffSplit = true
	a.diffState = &editor.DiffState{}
	metadata := ui.NewSignal(professionalDiffMetadata{})
	tt := ui.NewTester(func() {
		a.professionalDiffMetadataSides(metadata, change)
	}, 480, 60)
	t.Cleanup(tt.Close)
	tt.Frame()
	left := requireRect(t, tt, tr("Base version"))
	right := requireRect(t, tt, tr("Staged changes"))
	if left.Y != right.Y || left.X+left.W > right.X+1 || right.X < 239 || right.X > 241 {
		t.Fatalf("side names are not over their respective columns: %+v %+v", left, right)
	}
	metadata.Set(professionalDiffMetadata{old: professionalDiffSideMetadata{encoding: "UTF-8", ending: "LF"}})
	tt.Frame()
	if !tt.HasText(tr("Base version")+" LF") || !tt.HasText(tr("Staged changes")) {
		t.Fatalf("one verified side changed the other: %q", tt.Texts())
	}
	a.diffSplit = false
	redraw()
	tt.Frame()
	if tt.HasText(tr("Base version")+" LF") || tt.HasText(tr("Staged changes")) {
		t.Fatal("unified view retained split headings")
	}
	a.diffSplit, a.diffKey = true, "another.txt\x00staged"
	redraw()
	tt.Frame()
	if tt.HasText(tr("Staged changes")) {
		t.Fatal("old headings were reused for a different file")
	}
}
