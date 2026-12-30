package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestProfessionalThreeWayWindowDraftAndApply(t *testing.T) {
	const content = "a\n<<<<<<< HEAD\nmine\n||||||| base\noriginal\n=======\ntheirs\n>>>>>>> topic\nb\n"
	origRead, origWrite := readWorkingFile, writeWorkingFile
	t.Cleanup(func() { readWorkingFile, writeWorkingFile = origRead, origWrite })
	disk := content
	readWorkingFile = func(string) ([]byte, error) { return []byte(disk), nil }
	writeWorkingFile = func(string, []byte) error { return nil }
	h, _ := changesTestApp(t, []repository.File{{Path: "demo.txt", Status: "UU", HasMergeConflicts: true, Unstaged: true}})
	factory := &parityCompareWindowFactory{}
	h.app.compare.windowFactory = factory.open
	h.waitFor(t, "conflict ready", func() bool { return h.app.conflictState != nil && !h.app.diffLoading })
	h.refresh()
	clickProfessionalButton(t, h.tester, "Three-way merge")
	w := factory.last(t)
	tt := parityCompareWindowTester(t, w)
	for _, label := range []string{"Base", "Current", "Incoming", "Result", "Use both", "Use base"} {
		requireRect(t, tt, label)
	}
	clickProfessionalButton(t, tt, "Use current")
	w.Close()
	h.refresh()
	if h.app.conflictState.child != nil || h.app.conflictView.Buffer.String() != content {
		t.Fatal("closing the child retained or applied a private draft")
	}
	clickProfessionalButton(t, h.tester, "Three-way merge")
	w = factory.last(t)
	tt = parityCompareWindowTester(t, w)
	clickProfessionalButton(t, tt, "Use both")
	clickProfessionalButton(t, tt, "Undo resolution")
	clickProfessionalButton(t, tt, "Use incoming")
	if got := h.app.conflictView.Buffer.String(); got != content {
		t.Fatalf("draft changed worktree before apply %q", got)
	}
	disk = "external changes\n"
	clickProfessionalButton(t, tt, "Apply")
	h.refresh()
	if w.closed || h.app.conflictView.Buffer.String() != content {
		t.Fatal("merge overwrote a newer file")
	}
	disk = content
	clickProfessionalButton(t, tt, "Apply")
	h.refresh()
	if got := h.app.conflictView.Buffer.String(); got != "a\ntheirs\nb\n" {
		t.Fatalf("wrong merge result %q", got)
	}
}
