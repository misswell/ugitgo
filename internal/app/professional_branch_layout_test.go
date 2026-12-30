package app

import (
	"math"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalBranchManagerActionsFitWithoutScrolling(t *testing.T) {
	h, _ := branchManagerHarness(t)
	const action = "Branch actions for feature"
	for _, width := range []float32{1440, 1280, 1040, 960, 820} {
		h.tester.Resize(width, 700)
		h.refresh()
		panel := parityBranchSwitchAccessible(t, h.tester, ui.RoleDialog, "Manage branches").Bounds
		check := parityBranchSwitchAccessible(t, h.tester, ui.RoleCheckBox, "Select branch feature").Bounds
		button, ok := h.tester.Find(action)
		if !ok || !testControlFullyVisible(h.tester, action) || button.X+button.W > panel.X+panel.W-16 ||
			button.W < iconButtonWidth-1 || button.X <= check.X+check.W ||
			math.Abs(float64(button.Y+button.H/2-check.Y-check.H/2)) > 1 {
			t.Fatalf("width %v: panel=%+v check=%+v actions=%+v", width, panel, check, button)
		}
	}
	if err := h.tester.Click(action); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	h.requireMenuLabels(t, "Create branch", "Create tag", "Delete branch")
}

func TestProfessionalBranchSwitchCompactStableFilterLayout(t *testing.T) {
	h := menuTestApp(t)
	h.tester.Resize(820, 700)
	long := "release/" + strings.Repeat("一个很长的分支名-", 8)
	h.app.snapshot.Branches = append(h.app.snapshot.Branches, repository.Branch{Name: long, DisplayName: long})
	h.app.snapshotSeq++
	h.refresh()
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	dialog := func() ui.Rect {
		return parityBranchSwitchAccessible(t, h.tester, ui.RoleDialog, tr("Switch branch")).Bounds
	}
	before := dialog()
	row := parityBranchSwitchAccessible(t, h.tester, ui.RoleListItem, long).Bounds
	merge := parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, tr("Merge into current")).Bounds
	if before.W != 352 || before.H <= 360 || row.H != 30 || row.X+row.W > before.X+before.W-1 ||
		merge.Y < row.Y+row.H || merge.Y+merge.H > before.Y+before.H-10 {
		t.Fatalf("switch=%+v last=%+v merge=%+v", before, row, merge)
	}
	h.tester.Type("no-such-local-branch")
	h.refresh()
	after := dialog()
	filtered := parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, tr("Merge into current"))
	if !h.tester.HasText(tr("No branches match")) || before != after || filtered.Bounds != merge || !filtered.Disabled {
		t.Fatalf("filter changed switch geometry: before=%+v after=%+v merge=%+v filtered=%+v", before, after, merge, filtered.Bounds)
	}
}

func TestProfessionalBranchDrawerFolderAndLeafGeometry(t *testing.T) {
	h := menuTestApp(t)
	h.tester.Resize(1040, 700)
	h.app.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}, {Name: "local-parent/local-leaf"}}
	h.app.snapshot.Remotes = []repository.Remote{{Name: "origin", Branches: []repository.RemoteBranch{{Name: "remote-parent/remote-leaf", RemoteName: "origin"}}}}
	h.app.snapshotSeq++
	h.refresh()
	clickProfessionalButton(t, h.tester, tr("Branches"))
	h.settle(t)
	for _, prefix := range []string{"local-", "remote-"} {
		parent := parityBranchSwitchAccessible(t, h.tester, ui.RoleText, prefix+"parent").Bounds
		leaf := parityBranchSwitchAccessible(t, h.tester, ui.RoleText, prefix+"leaf").Bounds
		if leaf.X-parent.X != 12 || math.Abs(float64(leaf.Y+leaf.H/2-parent.Y-parent.H/2-26)) > 0.5 {
			t.Errorf("%s parent=%+v leaf=%+v, want 12px indent and 26px pitch", prefix, parent, leaf)
		}
	}
}

func TestProfessionalRepositoryDrawerToolbarGeometry(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			previous := currentLanguage
			t.Cleanup(func() { currentLanguage = previous })
			h := menuTestApp(t)
			h.app.settings.Language = lang
			h.app.setWorkspaceTab(sectionHistory)
			h.tester.Resize(820, 700)
			h.refresh()
			for _, tc := range []struct {
				page    string
				actions []string
			}{
				{"Tags", []string{"Create tag", "Fetch tags", "Refresh tags"}},
				{"Submodules", []string{"Refresh submodules", "New submodule"}},
			} {
				clickProfessionalButton(t, h.tester, tr(tc.page))
				h.refresh()
				var previous ui.Rect
				for _, name := range tc.actions {
					button := parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, tr(name)).Bounds
					if button.W < iconButtonWidth-1 || button.H < iconButtonHeight-1 ||
						previous.W > 0 && (button.X-previous.X-previous.W != 4 || button.Y != previous.Y) {
						t.Fatalf("%s %s: previous=%+v button=%+v", tc.page, name, previous, button)
					}
					previous = button
				}
			}
		})
	}
}

func TestProfessionalNarrowDrawerKeepsActionsInsidePane(t *testing.T) {
	h := menuTestApp(t)
	h.app.professional.auxWidth = paneMinSize
	h.tester.Resize(820, 700)
	h.refresh()
	for _, tc := range []struct {
		page    string
		actions []string
	}{
		{"Branches", []string{"Add remote", "Manage remotes"}},
		{"Tags", []string{"Create tag", "Fetch tags", "Refresh tags"}},
		{"Submodules", []string{"Refresh submodules", "New submodule"}},
	} {
		clickProfessionalButton(t, h.tester, tr(tc.page))
		h.refresh()
		var previous ui.Rect
		for _, name := range tc.actions {
			button := parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, tr(name)).Bounds
			if !testControlFullyVisible(h.tester, tr(name)) || button.X < 49 || button.X+button.W > 49+paneMinSize ||
				button.Y < previous.Y+previous.H {
				t.Fatalf("%s %s outside narrow drawer or overlapping: previous=%+v button=%+v", tc.page, name, previous, button)
			}
			previous = button
		}
	}
}

func TestProfessionalBranchSwitchWideTypography(t *testing.T) {
	h := menuTestApp(t)
	h.tester.Resize(1864, 1050-titleBarHeight)
	h.refresh()
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	panel := parityBranchSwitchAccessible(t, h.tester, ui.RoleDialog, "Switch branch").Bounds
	search := parityBranchSwitchAccessible(t, h.tester, ui.RoleTextField, "Search branches").Bounds
	first := parityBranchSwitchAccessible(t, h.tester, ui.RoleListItem, "main (local)").Bounds
	next := parityBranchSwitchAccessible(t, h.tester, ui.RoleListItem, "feature").Bounds
	merge := parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, "Merge into current").Bounds
	if panel.W != 666 || absF(panel.Y+titleBarHeight-104) > 1 || absF(panel.Y+panel.H+titleBarHeight-1021) > 1 ||
		search.H != 25 || absF(search.X-panel.X-11) > 1 || absF(search.Y-panel.Y-11) > 1 ||
		first.H != 30 || next.Y-first.Y != 30 || absF(first.Y-panel.Y-79) > 1 ||
		merge.H != 25 || absF(merge.Y+merge.H-panel.Y-panel.H+11) > 1 {
		t.Fatalf("panel=%+v search=%+v rows=%+v %+v merge=%+v", panel, search, first, next, merge)
	}
}
