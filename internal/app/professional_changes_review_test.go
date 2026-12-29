package app

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalChangesEmptyHeaderReferenceSpacing(t *testing.T) {
	h, _, _ := parityPendingHarness(t, nil)
	h.app.professionalChangesWidthDragged = true
	h.app.professionalChangesPaneWidth = 350
	h.refresh()
	finishFrames(h.tester)
	sections := requireRect(t, h.tester, "Changes sections")
	for _, group := range [][3]string{{"Changes section header", "Collapse Changes", "Stage all changes"}, {"Pending Changes section header", "Collapse Pending Changes", "Unstage all changes"}} {
		header := requireRect(t, h.tester, group[0])
		title := requireRect(t, h.tester, group[1])
		action := requireRect(t, h.tester, group[2])
		if header.H != 30 || title.H != 26 || action.H != 26 ||
			math.Abs(float64(title.Y+title.H/2-header.Y-header.H/2)) > 0.5 ||
			math.Abs(float64(action.Y+action.H/2-header.Y-header.H/2)) > 0.5 ||
			math.Abs(float64(sections.X+sections.W-action.X-action.W-10)) > 1 {
			t.Errorf("%s: header %+v, title %+v, action %+v, sections %+v", group[0], header, title, action, sections)
		}
		requireRectInside(t, group[1], title, header)
		requireRectInside(t, group[2], action, header)
	}
}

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

func TestProfessionalChangesSortButtonMatchesRepositoryMode(t *testing.T) {
	h, _ := changesTestAppIn(t, unstagedTrackedFile(), 1864, 1050)
	h.refresh()
	if _, ok := h.tester.Find("Sort changed files"); !ok {
		t.Fatal("Git changes should offer the working sort button")
	}
	gitSession := h.app.session
	h.app.session = jjFakeSession{Session: gitSession}
	h.refresh()
	if _, ok := h.tester.Find("Sort changed files"); ok {
		t.Fatal("jj changes must not offer sorting that its rows ignore")
	}
	h.app.session = gitSession
	h.refresh()
	if _, ok := h.tester.Find("Sort changed files"); !ok {
		t.Fatal("switching back to Git should restore the sort button")
	}
}
