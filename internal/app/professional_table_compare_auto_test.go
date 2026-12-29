package app

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalTableCompareRejectsNetworkAndLinks(t *testing.T) {
	for _, raw := range []string{"", "relative.csv", "https://host/a.csv", "smb://host/dir/a.csv", "file://host/a.csv", "//host/share/a.csv", `\\host\share\a.csv`, `\\?\UNC\host\a.csv`, "host:/a.csv", "/a\nb.csv"} {
		if _, ok := tableCompareLocalPath(raw); ok {
			t.Errorf("accepted non-local %q", raw)
		}
	}
	root := string(filepath.Separator)
	remote := filepath.Join(root, "mnt", "share")
	mounts := []tableCompareMount{{root, true}, {remote, false}}
	if tableCompareOnLocalMount(filepath.Join(remote, "x.csv"), mounts) || !tableCompareOnLocalMount(filepath.Join(root, "mnt", "share2", "x.csv"), mounts) {
		t.Fatal("mount matching must respect component boundaries")
	}
	if runtime.GOOS == "windows" {
		return
	}
	dir := t.TempDir()
	path := parityTableWriteFile(t, dir, "a.csv", "id\n1\n")
	link := filepath.Join(dir, "alias.csv")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	a, _ := tableCompareLocalPath(path)
	b, _ := tableCompareLocalPath(link)
	if kind := tableCompareCheckInputs(a, b); kind != tableCompareNotLocal {
		t.Fatalf("link passed preflight: %v", kind)
	}
}

func TestProfessionalTableCompareAutoDebounceCancelAndViews(t *testing.T) {
	dir := t.TempDir()
	a := parityTableWriteFile(t, dir, "a.csv", "id,value\n1,old\n2,first\n")
	b := parityTableWriteFile(t, dir, "b.csv", "id,value\n1,new\n2,second\n")
	var calls atomic.Int32
	original := tableCompareLoad
	tableCompareLoad = func(ctx context.Context, path string) (*tableCompareTable, tableCompareProblem) {
		calls.Add(1)
		return original(ctx, path)
	}
	t.Cleanup(func() { tableCompareLoad = original })
	tt := parityTablePageTester(t, newApp(fakeOpener{}))
	enter := func(field, value string) {
		t.Helper()
		if err := tt.Click(tr(field)); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(0, ui.KeyBackspace)
		tt.Type(value)
		tt.Frame()
	}
	enter("Source file path", a)
	tt.Advance(2 * tableCompareDebounce)
	enter("Target file path", "//host/share/a.csv")
	tt.Advance(2 * tableCompareDebounce)
	if calls.Load() != 0 || tt.HasText(tr("Comparing tables…")) {
		t.Fatal("single or network path caused a read")
	}
	enter("Target file path", b)
	tt.Advance(tableCompareDebounce / 4)
	clickProfessionalButton(t, tt, tr("Cancel comparison"))
	clickProfessionalButton(t, tt, tr("Difference settings"))
	if err := tt.Click(tr("Ignore case")); err != nil {
		t.Fatal(err)
	}
	clickProfessionalButton(t, tt, tr("Difference settings"))
	finishFrames(tt)
	if _, ok := tt.AccessByRole(ui.RoleTextField, tr("Key columns (optional)")); ok {
		t.Fatal("collapsed difference settings still contain the key field")
	}
	clickProfessionalButton(t, tt, tr("Difference settings"))
	finishFrames(tt)
	if field, ok := tt.AccessByRole(ui.RoleCheckBox, tr("Ignore case")); !ok || !field.Checked {
		t.Fatal("reopening difference settings lost the selected option")
	}
	tt.Advance(2 * tableCompareDebounce)
	if calls.Load() != 0 || tt.HasText(tr("Comparison result")) {
		t.Fatal("canceled timer restarted")
	}
	enter("Target file path", a)
	tt.Advance(tableCompareDebounce / 4)
	enter("Target file path", b)
	tt.Advance(tableCompareDebounce / 4)
	if calls.Load() != 0 {
		t.Fatal("read while input was unstable")
	}
	tt.Advance(tableCompareDebounce)
	parityTableWait(t, tt, "auto comparison", func() bool { return tt.HasText(tr("Comparison result")) })
	clickProfessionalButton(t, tt, tr("Cell details"))
	clickProfessionalButton(t, tt, tr("Next cell"))
	finishFrames(tt)
	if !tt.HasText("A · first") || !tt.HasText("B · second") {
		t.Fatal("next cell failed to update details")
	}
	clickProfessionalButton(t, tt, tr("Previous cell"))
	finishFrames(tt)
	if !tt.HasText("A · old") {
		t.Fatal("previous cell failed")
	}
	clickProfessionalButton(t, tt, tr("Switch to file view"))
	finishFrames(tt)
	if !tt.HasText("id") || !tt.HasText("value") {
		t.Fatal("file view did not restore raw headers")
	}
	clickProfessionalButton(t, tt, tr("Switch to difference view"))
	tt.Advance(2 * tableCompareDebounce)
	if !tt.HasText("A · old") || calls.Load() != 2 {
		t.Fatalf("view switch lost selection or reloaded files: %d", calls.Load())
	}
	enter("Target file path", a)
	clickProfessionalButton(t, tt, tr("Compare tables"))
	parityTableWait(t, tt, "manual comparison", func() bool { return tt.HasText(tr("The tables match.")) })
	tt.Advance(2 * tableCompareDebounce)
	if calls.Load() != 4 {
		t.Fatalf("manual compare left a timer pending: %d reads", calls.Load())
	}
}

func TestProfessionalTableCompareStepHeaderAndOneSided(t *testing.T) {
	report := &tableCompareReport{MaxColumns: 2, Columns: []tableCompareColumn{{}, {HeaderDiffers: true}}, Options: tableCompareOptions{TrimSpace: true}}
	rows := []tableCompareRow{{Status: tableCompareSame}, {Index: 2, Status: tableCompareOnlyTarget, Target: []string{" ", "new"}}}
	none := tableComparePosition{-1, -1, -1}
	header := tableCompareStep(report, rows, none, 1)
	target := tableCompareStep(report, rows, header, 1)
	if header.row != -1 || header.column != 1 || target.row != 1 || target.column != 1 || tableCompareStep(report, rows, target, -1) != header || tableCompareStep(report, rows, target, 1) != none {
		t.Fatal("navigation did not follow actual header and cell differences")
	}
}
