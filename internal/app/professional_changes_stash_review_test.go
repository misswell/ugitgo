package app

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

type reviewStashSession struct{ fakeSession }

func (s reviewStashSession) ReadCommit(_ context.Context, hash string) (repository.Commit, error) {
	return repository.Commit{Hash: hash, Parents: []string{"12345678abcdef", "bbbbbbbbbbbb"}}, nil
}
func (s reviewStashSession) LocateStash(_ context.Context, hash string) (int, error) {
	if hash == "bbbb2222" {
		return 1, nil
	}
	return 0, nil
}
func (s reviewStashSession) StashDiffPatch(_ context.Context, index int) (string, error) {
	return "patch", nil
}

func reviewStashDrawer(t *testing.T) (*harness, *callRecorder) {
	t.Helper()
	h, calls := changesTestApp(t, []repository.File{{Path: "work.txt", Status: " M", Tracked: true, Unstaged: true}})
	a := h.app
	a.session = reviewStashSession{a.session.(fakeSession)}
	a.snapshot.Stashes = []repository.Stash{
		{Index: 0, Name: "WIP on main", Hash: "aaaa1111", AuthorName: "Ada", UnixTimestamp: 1700000000},
		{Index: 1, Name: "older work", Hash: "bbbb2222", AuthorName: "Zoe", Recency: "last week"},
	}
	a.stashFilter = "main"
	h.refresh()
	h.tester.Key(ui.Ctrl, ui.KeyH)
	h.waitFor(t, "stash drawer", func() bool { return a.professionalChangesStashOpen && h.tester.HasText("older work") })
	return h, calls
}

func TestProfessionalStashDrawerSearchAndEmpty(t *testing.T) {
	h, _ := reviewStashDrawer(t)
	a := h.app
	h.waitFor(t, "parent hash and time", func() bool {
		return h.tester.HasText("12345678") && h.tester.HasText(professionalStashTime(a.snapshot.Stashes[0]))
	})
	if err := h.tester.Click("Search saved work"); err != nil {
		t.Fatal(err)
	}
	h.tester.Type("OLD*work")
	h.refresh()
	if !slices.Equal(a.visibleStashes(), []int{1}) || a.selectedStash != 1 || a.selectedStashRow != 0 || !h.tester.HasText("1 / 2") || !h.tester.HasText("last week") {
		t.Fatalf("filtered selection %v %d %d", a.visibleStashes(), a.selectedStash, a.selectedStashRow)
	}
	h.tester.Type("zzz")
	h.refresh()
	if a.selectedStash != -1 || a.selectedStashRow != -1 || !h.tester.HasText("No stashes match this search") || !h.tester.HasText("0 / 2") {
		t.Fatal("stale selection on empty result")
	}
	a.toggleProfessionalChangesStash()
	h.refresh()
	if a.stashFilter != "main" {
		t.Fatal("drawer changed standalone search")
	}
}

func TestProfessionalStashDrawerDiffTabsFollowTheSavedFile(t *testing.T) {
	h, _ := reviewStashDrawer(t)
	a := h.app
	// A pinned working-tree diff must survive opening and closing saved work.
	a.diffTabs = diffTabsState{scope: "changes", tabs: []diffTab{{label: "work.txt", kept: true}}}
	workingSelection := a.selectedFile
	waitForFile := func(name string) {
		t.Helper()
		h.waitFor(t, "stash diff "+name, func() bool {
			return a.stashDiffPath == name && !a.stashDiffLoading && a.stashDiffState != nil &&
				h.tester.HasText(name) && a.stashDrawerTabs.index(name) >= 0
		})
		if _, ok := h.tester.Find("Diff tab " + name); !ok {
			t.Fatalf("tab for %s is missing", name)
		}
		if _, ok := h.tester.Find("Diff tab work.txt"); ok {
			t.Fatal("the working-tree tab is above the saved file")
		}
		shown, ok := a.activeDiff()
		if !ok || shown.path != name || shown.state != a.stashDiffState || shown.patch != a.stashDiffPatch {
			t.Fatalf("wrong preview or export for %s: %+v", name, shown)
		}
		files := a.fullscreenDiffFiles()
		if len(files) != 2 || !files[a.selectedStashFile].current || files[a.selectedStashFile].label != name {
			t.Fatalf("fullscreen file list does not follow %s", name)
		}
	}
	waitForFile("one.txt")
	doubleClickTab(t, h.tester, "one.txt")
	h.clickAndSettle(t, "two.txt")
	waitForFile("two.txt")
	h.clickAndSettle(t, "Diff tab one.txt")
	waitForFile("one.txt")
	a.toggleProfessionalChangesStash()
	h.refresh()
	h.settle(t)
	if got := shownTabs(a); !slices.Equal(got, []string{"work.txt kept"}) || a.selectedFile != workingSelection {
		t.Fatalf("working-tree selection changed while reviewing saved files: %v", got)
	}
}

func TestProfessionalStashDrawerMenuGuards(t *testing.T) {
	h, calls := reviewStashDrawer(t)
	a := h.app
	for _, op := range []string{"Restore stash", "Delete stash", "Restore and delete", "Delete all stashes"} {
		h.rightClick(t, "older work")
		h.requireMenuLabels(t, "Restore stash", "Delete stash", "Restore and delete", "Delete all stashes", "Batch download", "Rename")
		h.chooseMenuItem(t, op)
		if a.confirm == nil {
			t.Fatalf("%s skipped confirmation", op)
		}
		a.cancelConfirm()
		h.refresh()
	}
	a.stashFilter = "older"
	if a.professionalCanDeleteAllStashes() {
		t.Fatal("filtered delete all")
	}
	a.stashFilter = ""
	a.stashSelectionMode = true
	if a.professionalCanDeleteAllStashes() || calls.hasPrefix("stash-drop:") || calls.hasPrefix("stash-apply:") {
		t.Fatal("partial selection or cancelled action mutated stashes")
	}
}

func TestProfessionalStashBatchArchive(t *testing.T) {
	target := filepath.Join(t.TempDir(), "out.zip")
	entries := []repository.Stash{{Index: 1, Name: "../../no", Hash: "bbbb2222"}}
	if err := writeProfessionalStashes(context.Background(), reviewStashSession{}, entries, target); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(target)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 1 || z.File[0].Name != "stash-1.patch" {
		t.Fatal("wrong archive scope or unsafe path")
	}
	if err := writeProfessionalStashes(context.Background(), reviewStashSession{}, entries, target); err == nil {
		t.Fatal("overwrote file")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := writeProfessionalStashes(ctx, reviewStashSession{}, entries, target+".new"); err == nil {
		t.Fatal("ignored cancellation")
	}
	if _, err := os.Stat(target + ".new"); !os.IsNotExist(err) {
		t.Fatal("partial archive left behind")
	}
}
