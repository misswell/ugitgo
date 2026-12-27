package app

import "testing"

func TestProfessionalTagAndSubmoduleDrawersKeepMainPage(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	clickProfessionalButton(t, h.tester, tr("Tags"))
	h.refresh()
	if a.professionalAuxSectionForView() != sectionTags || !h.tester.HasText("v2.0.0") {
		t.Fatal("tag drawer did not show repository tags")
	}
	h.clickAndSettle(t, tr("Search repository tags"))
	h.tester.Type("interim")
	h.refresh()
	if tags := a.visibleTags(); len(tags) != 1 || tags[0].tag.Name != "build/interim" {
		t.Fatal("drawer filter did not isolate the matching tag")
	}
	clickProfessionalButton(t, h.tester, tr("Submodules"))
	h.refresh()
	if a.professionalAuxSectionForView() != sectionSubmodules || !h.tester.HasText(tr("No submodules")) || a.workspaceTab != sectionHistory {
		t.Fatal("empty submodule drawer did not replace tags over History")
	}
	clickProfessionalButton(t, h.tester, tr("Submodules"))
	h.refresh()
	if a.professionalAuxShown() || a.workspaceTab != sectionHistory {
		t.Fatal("closing the drawer left History")
	}
}

func TestProfessionalTagDrawerActions(t *testing.T) {
	for _, action := range []struct{ menu, submit, call string }{
		{"Create tag", "", ""},
		{"Push tag", "Push selected tag", "push-tag:origin:build/interim"},
		{"Delete remote tag", "Delete remote tag", "delete-remote-tag:origin:build/interim"},
	} {
		t.Run(action.menu, func(t *testing.T) {
			h, calls := tagActionsTestApp(t)
			h.app.setWorkspaceTab(sectionHistory)
			h.refresh()
			clickProfessionalButton(t, h.tester, tr("Tags"))
			h.refresh()
			h.rightClick(t, "build/interim")
			h.chooseMenuItem(t, action.menu)
			if h.app.workspaceTab != sectionHistory {
				t.Fatal("left History")
			}
			if action.submit == "" {
				if !h.app.showTagForm || h.app.tagRef != "refs/tags/build/interim" {
					t.Fatal("wrong tag target")
				}
				return
			}
			h.clickButton(t, action.submit)
			if h.app.confirm == nil || calls.has(action.call) {
				t.Fatal("expected confirmation in drawer")
			}
			h.clickButton(t, map[string]string{"Push tag": "Continue", "Delete remote tag": "Delete remote tag"}[action.menu])
			h.waitForCall(t, calls, action.call)
		})
	}
}
