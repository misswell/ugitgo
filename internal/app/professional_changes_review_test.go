package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalChangesCleanKeepsPendingHeaders(t *testing.T) {
	h, calls, _ := parityPendingHarness(t, nil)
	h.refresh()
	for _, label := range []string{"Collapse Changes", "Default", "Working tree clean", "Collapse Pending Changes"} {
		requireRect(t, h.tester, label)
	}
	for _, label := range []string{"Stage all changes", "Unstage all changes", "Commit to main"} {
		button, ok := h.tester.AccessByRole(ui.RoleButton, label)
		if !ok || button.Offscreen || !button.Disabled {
			t.Fatalf("expected visible disabled %q with no files: %+v", label, button)
		}
	}
	for _, label := range []string{"Collapse Changes", "Expand Changes"} {
		if err := h.tester.Click(label); err != nil {
			t.Fatal(err)
		}
		h.refresh()
		requireRect(t, h.tester, "Collapse Pending Changes")
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalChangesMovingLastFileKeepsDivider(t *testing.T) {
	h, calls, _ := parityPendingHarness(t, parityPendingSnapshot().Files[:1])
	h.refresh()
	before := requireRect(t, h.tester, "Collapse Pending Changes")
	for i, label := range []string{"Stage all changes", "Unstage all changes"} {
		if err := h.tester.Click(label); err != nil {
			t.Fatal(err)
		}
		h.refresh()
		after := requireRect(t, h.tester, "Collapse Pending Changes")
		if after.Y != before.Y || h.app.professionalPendingContains("README.md") != (i == 0) {
			t.Fatalf("%s: header %+v -> %+v, pending %v", label, before, after, h.app.professionalPendingPaths())
		}
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalChangesStashToggleDescribesNextAction(t *testing.T) {
	h, _ := changesTestApp(t, unstagedTrackedFile())
	for step, tip := range []string{"Open stashed changes", "Return to diff", "Open stashed changes"} {
		h.refresh()
		button, ok := h.tester.AccessByRole(ui.RoleButton, "Stashed Changes")
		if !ok || button.Description != tip {
			t.Fatalf("expected %q on stash toggle: %+v", tip, button)
		}
		switch step {
		case 0:
			if err := h.tester.Click("Stashed Changes"); err != nil {
				t.Fatal(err)
			}
		case 1:
			h.tester.Key(ui.Ctrl, ui.KeyH)
		}
	}
}
