package app

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func externalDiffPage(t *testing.T) *harness {
	t.Helper()
	h, _ := changesTestAppIn(t, []repository.File{
		{Path: "file.txt", Status: " M", Unstaged: true, Tracked: true},
	}, 1560, 960)
	h.waitFor(t, "selected text diff", func() bool { return !h.app.diffLoading && h.app.diffState != nil })
	h.app.diffWhole = professionalMetadataPatch
	h.app.settings.FileTools = []fileToolRule{fileToolFixture(t, false)}
	h.refresh()
	return h
}

func requireExternalToolPrompt(t *testing.T, a *app, path string, rule fileToolRule) {
	t.Helper()
	q := a.confirm
	if q == nil || q.message != path || q.confirmLabel != tr("Run") ||
		!strings.Contains(q.detail, rule.Program) || !strings.Contains(q.detail, rule.Arguments) ||
		!strings.Contains(q.detail, tr(fileToolScope)) || a.pageFileTools == nil || a.pageFileTools.busy.Peek() {
		t.Fatal("expected explicit confirmation of the selected path, program, arguments and temporary copies before launch")
	}
}

func TestProfessionalExternalDiffMenus(t *testing.T) {
	h := externalDiffPage(t)
	h.rightClick(t, "file.txt")
	h.requireMenuLabels(t, "External diff", "Show whole file")
	h.chooseMenuItem(t, "External diff")
	requireExternalToolPrompt(t, h.app, "file.txt", h.app.settings.FileTools[0])
	h.press(t, ui.KeyEscape)
	if err := h.tester.Click("More diff options"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if err := h.tester.Click("External diff"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	requireExternalToolPrompt(t, h.app, "file.txt", h.app.settings.FileTools[0])
}

func TestProfessionalExternalDiffShortcutFocusAndOverride(t *testing.T) {
	professionalMacShortcutsTest(t)
	h := externalDiffPage(t)
	if err := h.tester.Click("file.txt"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	// pageKeys reads window services. Collect and replay the original binding
	// in the same tester window that dispatches the actual keystrokes.
	inWindow := func(fn func()) {
		t.Helper()
		if h.app.keyWindow == nil {
			t.Fatal("missing test window for Changes shortcuts")
		}
		ran := false
		h.app.keyWindow.Post(func() {
			fn()
			ran = true
		})
		h.refresh()
		if !ran {
			t.Fatal("the tester did not dispatch the window callback")
		}
	}
	var run func()
	var id string
	inWindow(func() {
		h.app.pageKeys(func(mods ui.Modifiers, key ui.Key, def shortcutDefinition, action func()) {
			if run == nil && mods == ui.Cmd && key == ui.KeyD {
				run, id = action, def.id
			}
		})
	})
	if run == nil || id != "diff/external" {
		t.Fatalf("expected Command+D to open the external diff, got %q", id)
	}
	h.tester.Key(ui.Cmd, ui.KeyD)
	h.refresh()
	requireExternalToolPrompt(t, h.app, "file.txt", h.app.settings.FileTools[0])
	h.press(t, ui.KeyEscape)
	h.app.settings.KeyBindings = map[string][]string{"git/Branches/Create a branch": {cmdShortcutChord() + "+D"}}
	inWindow(run)
	if h.app.confirm != nil {
		t.Fatal("collected shortcut ignored a subsequent override")
	}
	h.tester.Key(ui.Cmd, ui.KeyD)
	h.refresh()
	if h.app.confirm != nil {
		t.Fatal("the window dispatched external diff despite a customized Command+D")
	}
	h.app.settings.KeyBindings = nil
	h.refresh()
	field, ok := h.tester.AccessByRole(ui.RoleTextField, "Search files")
	if !ok || field.Bounds.W <= 0 || field.Bounds.H <= 0 {
		t.Fatal("missing search")
	}
	h.tester.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	h.refresh()
	inWindow(run)
	if !h.app.textFocused() || h.app.confirm != nil {
		t.Fatal("a collected shortcut intercepted text focus")
	}
	h.tester.Key(ui.Cmd, ui.KeyD)
	h.refresh()
	if !h.app.sectionSearch[sectionChanges].Focused() || !h.app.textFocused() || h.app.confirm != nil {
		t.Fatal("the window dispatched external diff while the search field owned focus")
	}
}

func TestProfessionalExternalMergeMenuUsesStagesOnly(t *testing.T) {
	h, calls := changesTestApp(t, []repository.File{{Path: "clash.txt", Status: "UU", HasMergeConflicts: true, Unstaged: true, Tracked: true}})
	a := h.app
	h.waitFor(t, "conflict header", func() bool { _, found := h.tester.Find("File actions"); return found && !a.diffLoading })
	diff, merge := fileToolFixture(t, false), fileToolFixture(t, true)
	a.settings.FileTools = []fileToolRule{diff, merge}
	a.diffError = ""
	a.conflictStages = repository.ConflictStages{
		Current:  repository.ConflictStage{Present: true, Content: "ours"},
		Incoming: repository.ConflictStage{Present: true, Content: "theirs"},
	}
	h.rightClick(t, "clash.txt")
	h.chooseMenuItem(t, "External merge")
	if a.confirm != nil || a.pageFileTools == nil || a.pageFileTools.message.Peek() != tr(fileToolPageUnavailable) {
		t.Fatal("incomplete conflict must not fall back to a two-way diff")
	}
	a.conflictStages.Base = repository.ConflictStage{Present: true, Content: "base"}
	if err := h.tester.Click("File actions"); err != nil {
		t.Fatal(err)
	}
	h.requireMenuLabels(t, "External merge", "Keep HEAD", "Take Incoming", "Mark resolved (stage as is)")
	h.chooseMenuItem(t, "External merge")
	requireExternalToolPrompt(t, a, "clash.txt", merge)
	a.conflictStages.Current.Content = "changed"
	a.acceptConfirm()
	if a.pageFileTools.busy.Peek() || calls.has("stage:clash.txt") || !conflictStillUnresolved(a.snapshot.Files, "clash.txt") {
		t.Fatal("stale merge request launched or staged the file")
	}
}

func TestProfessionalExternalToolRejectsStaleTargets(t *testing.T) {
	rule := fileToolFixture(t, false)
	for name, change := range map[string]func(*app){
		"repo":       func(a *app) { a.snapshot.Root = t.TempDir() },
		"reopened":   func(a *app) { a.generation++ },
		"background": func(a *app) { a.repositoryWatchActive = func() bool { return false } },
		"file":       func(a *app) { a.changeRows[0].file.Path = "other.txt"; a.diffKey = "other.txt\x00unstaged" },
		"side":       func(a *app) { a.changeRows[0].staged = true; a.diffKey = "file.txt\x00staged" },
		"reload":     func(a *app) { a.diffGeneration++ },
		"content":    func(a *app) { a.diffWhole = strings.ReplaceAll(a.diffWhole, "+new", "+updated") },
		"partial":    func(a *app) { a.diffWhole = "" },
		"filter":     func(a *app) { a.diffOptions.IgnoreWhitespace = true },
		"rule":       func(a *app) { a.settings.FileTools[0].Digest = strings.Repeat("0", 64) },
		"overlay":    func(a *app) { a.shellOverlayOpen = func() bool { return true } },
		"dialog":     func(a *app) { a.settingsUI.open = true },
	} {
		t.Run(name, func(t *testing.T) {
			a := newApp(fakeOpener{})
			a.session, a.state, a.workspaceTab = fakeSession{}, stateReady, sectionChanges
			a.snapshot.Root, a.selectedFile = t.TempDir(), 0
			row := changeRow{file: repository.File{Path: "file.txt", Unstaged: true, Tracked: true}}
			a.changeRows = []changeRow{row}
			a.diffKey, a.diffState, a.diffWhole = "file.txt\x00unstaged", &editor.DiffState{}, professionalMetadataPatch
			a.settings.FileTools = []fileToolRule{rule}
			a.pageFileToolAction(row, false)()
			requireExternalToolPrompt(t, a, row.file.Path, rule)
			change(a)
			a.acceptConfirm()
			if a.pageFileTools.busy.Peek() || a.pageFileTools.merged.Peek() != nil {
				t.Fatal("confirmation used a stale selection or rule")
			}
		})
	}
}

func TestProfessionalExternalToolResultStaysWithSource(t *testing.T) {
	h := externalDiffPage(t)
	a := h.app
	change, ok := a.selectedChange()
	if !ok {
		t.Fatal("no selected change")
	}
	open := a.pageFileToolAction(change, false)
	a.diffWhole = ""
	a.diffWholeFile = false
	open()
	if a.confirm != nil || a.pageFileTools == nil || a.pageFileTools.message.Peek() != tr(fileToolPageUnavailable) {
		t.Fatal("partial patch reached confirmation")
	}
	a.diffWhole = professionalMetadataPatch
	a.settings.FileTools = nil
	open()
	if a.confirm != nil || a.pageFileTools.message.Peek() != tr(fileToolNoMatch) {
		t.Fatal("missing rule fell back to another tool")
	}
	a.settings.FileTools = []fileToolRule{fileToolFixture(t, false)}
	result := &fileToolResult{path: "other.txt", text: "resolved"}
	a.pageFileTools.merged.Set(result)
	a.pageFileTools.message.Set(tr("Done"))
	h.refresh()
	open()
	if a.confirm != nil || a.pageFileTools.merged.Peek() != result || !h.tester.HasText("Save merged copy") {
		t.Fatal("a new diff displaced the unsaved merge result")
	}
	a.generation++
	if a.currentPageFileTools() != nil {
		t.Fatal("another repository inherited a merge result")
	}
	open()
	if a.confirm != nil {
		t.Fatal("stale menu action followed the new repository")
	}
}

func TestProfessionalExternalToolRechecksNativeFileContents(t *testing.T) {
	rule := fileToolFixture(t, false)
	data, err := os.ReadFile(rule.Program)
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)-1] ^= 1
	if err := os.WriteFile(rule.Program, data, 0700); err != nil {
		t.Fatal(err)
	}
	snapshot := fileToolSnapshot{root: t.TempDir(), path: "file.txt", left: "left", right: "right"}
	_, err = runFileTool(context.Background(), rule, snapshot, func(*exec.Cmd) error {
		t.Fatal("replaced native tool reached the process boundary")
		return nil
	})
	if err == nil {
		t.Fatal("accepted replacement with identical path, size and header")
	}
}

func TestProfessionalExternalToolTranslations(t *testing.T) {
	for _, code := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for _, key := range []string{"External diff", "External merge", fileToolPageUnavailable} {
			if i18n.Translations[code][key] == "" {
				t.Errorf("%s missing %q", code, key)
			}
		}
	}
}
