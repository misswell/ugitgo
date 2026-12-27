package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestProfessionalSettingsNavigationAndSearchInteraction(t *testing.T) {
	language := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = language; seekSetting("") })
	shell, tester, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(shell.shutdown)
	page := parityOpenSettings(t, shell, tester, shell.tabs[0].app)
	if page.app.settingsTab.category != settingsTabCategoryAccount || !tester.HasText("Git hosting settings") {
		t.Fatal("settings should start with the real hosting configuration")
	}
	if err := tester.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Text & fonts"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if page.app.settingsUI.page != settingsPageTypography {
		t.Fatal("secondary navigation did not open typography")
	}
	if err := tester.Click("Search settings"); err != nil {
		t.Fatal(err)
	}
	tester.Type("prune")
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Prune stale remote-tracking branches on fetch — Behavior"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if page.app.settingsUI.page != settingsPageBehavior || page.app.settingsTab.category != settingsTabCategoryGit || page.app.settingsUI.searchQuery != "" {
		t.Fatal("search did not navigate to the matching Git setting")
	}
	if err := tester.Click("Commit templates"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if !tester.HasText("Personal template") || !tester.HasText("Open a Git repository to edit its template.") || !tester.HasText("Open a Git repository to begin") {
		t.Fatal("template editor or repository scope is missing")
	}
	editor, hasEditor := tester.Find("Personal template")
	format, hasFormat := tester.Find("Commit message format")
	if !hasEditor || !hasFormat || editor.Y >= format.Y {
		t.Fatalf("template editor must precede the separate format check: editor=%+v format=%+v", editor, format)
	}
	tester.Key(0, ui.KeyEscape)
	shell.applyPending()
	redraw()
	tester.Frame()
	finishFrames(tester)
	if shell.settingsTab() != nil {
		t.Fatal("Escape did not close settings")
	}
}

func TestProfessionalSettingsPatternCancelKeepsRepositoryScope(t *testing.T) {
	language := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = language })
	shell, tester, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(shell.shutdown)
	repo := readyShellTab(shell, "/work/one")
	repo.app.session = fakeSession{snapshot: repo.app.snapshot}
	shell.activate(shell.indexOf(repo))
	page := parityOpenSettings(t, shell, tester, repo.app)
	page.app.settings.CommitPatterns = map[string]string{
		hostingBindingKey("/work/one"): "^one:",
		hostingBindingKey("/work/two"): "^two:",
	}
	if err := tester.Click("Commit templates"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Commit format check"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Pattern"); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Ctrl, ui.KeyA)
	tester.Type("^changed:")
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if page.app.commitPattern() != "^one:" || page.app.settings.CommitPatterns[hostingBindingKey("/work/two")] != "^two:" {
		t.Fatal("cancel changed a repository pattern")
	}
}

func TestProfessionalSettingsLeavingKeySearchReleasesEscape(t *testing.T) {
	language := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = language })
	shell, tester, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(shell.shutdown)
	page := parityOpenSettings(t, shell, tester, shell.tabs[0].app)
	clickProfessionalButton(t, tester, "Keyboard shortcuts")
	finishFrames(tester)
	if err := tester.Click("Find a shortcut by pressing it"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	finishFrames(tester)
	if !page.app.keyEdit.searchByKey || !page.app.settingsTabChildOpen() {
		t.Fatal("the visible key search recorder should own Escape")
	}
	tester.Key(0, ui.KeyK)
	tester.Frame()
	if page.app.keyEdit.searchChord == "" {
		t.Fatal("key search did not capture the pressed key")
	}
	clickProfessionalButton(t, tester, "Appearance")
	finishFrames(tester)
	if !page.app.keyEdit.idle() || page.app.keyEdit.searchChord != "" || page.app.keyEdit.searchLabel != "" {
		t.Fatal("the hidden shortcut recorder still owns input")
	}
	tester.Key(0, ui.KeyEscape)
	shell.applyPending()
	redraw()
	tester.Frame()
	finishFrames(tester)
	if shell.settingsTab() != nil {
		t.Fatal("Escape did not close settings after leaving key search")
	}
}

func TestProfessionalSettingsKeySearchSuspendsKeyword(t *testing.T) {
	a, tt := professionalReviewSettingsFixture(t)
	clickProfessionalButton(t, tt, "Keyboard shortcuts")
	finishFrames(tt)
	if err := tt.Click("Filter shortcuts"); err != nil {
		t.Fatal(err)
	}
	tt.Type("branch")
	tt.Frame()
	finishFrames(tt)
	if !tt.HasText("Check out the chosen branch") || tt.HasText("Commit the staged changes") {
		t.Fatal("keyword filter is not active")
	}
	clickProfessionalButton(t, tt, "Customize keys")
	clickProfessionalButton(t, tt, "Find a shortcut by pressing it")
	finishFrames(tt)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Frame()
	finishFrames(tt)
	if !tt.HasText("Commit the staged changes") || tt.HasText("Check out the chosen branch") || tt.HasText("Select all shown") {
		t.Fatal("the hidden keyword or bulk controls leaked into chord search")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	finishFrames(tt)
	if a.settingsTab == nil || !a.keyEdit.idle() || a.keybindingFilter != "branch" || !tt.HasText("Check out the chosen branch") {
		t.Fatal("Escape should restore the previous keyword and keep Settings open")
	}
}

func TestProfessionalSettingsResizeKeepsUnsavedDrafts(t *testing.T) {
	a, tt := professionalReviewSettingsFixture(t)
	clickProfessionalButton(t, tt, "Commit templates")
	if err := tt.Click("Personal template"); err != nil {
		t.Fatal(err)
	}
	tt.Type("draft across widths")
	for _, width := range []float32{820, 680, 1024} {
		tt.Resize(width, 800)
		finishFrames(tt)
	}
	if a.settings.PersonalCommitTemplate != "" {
		t.Fatal("resizing saved the draft")
	}
	clickProfessionalButton(t, tt, "Save · Personal template")
	if a.settings.PersonalCommitTemplate != "draft across widths" {
		t.Fatal("resizing dropped the draft")
	}
	clickProfessionalButton(t, tt, "Tools")
	clickProfessionalButton(t, tt, "Add merge tool")
	if err := tt.Click("File extension"); err != nil {
		t.Fatal(err)
	}
	tt.Type(".txt")
	tt.Resize(680, 900)
	finishFrames(tt)
	if field, ok := tt.AccessByRole(ui.RoleTextField, "File extension"); !ok || field.Value != ".txt" {
		t.Fatalf("resize discarded the tool draft: %+v", field)
	}
	clickProfessionalButton(t, tt, "Cancel")
	if len(a.settings.FileTools) != 0 {
		t.Fatal("cancel saved an incomplete tool")
	}
}

func TestProfessionalSettingsEditorRecordingReleasesOnSearch(t *testing.T) {
	a, tt := professionalReviewSettingsFixture(t)
	action, ok := editorShortcutActionForID(editor.MoveLinesUp.String())
	if !ok {
		t.Fatal("missing editor action")
	}
	a.code.shortcutQuery = "Move line up"
	a.selectSettingsTabPage(settingsPageCodeEditor)
	redraw()
	tt.Frame()
	finishFrames(tt)
	a.beginEditorShortcutRecording(action, 0)
	redraw()
	tt.Frame()
	finishFrames(tt)
	if !a.settingsTabChildOpen() {
		t.Fatal("the editor recorder does not guard the settings tab")
	}
	if err := tt.Click("Search settings"); err != nil {
		t.Fatal(err)
	}
	tt.Type("font")
	tt.Frame()
	finishFrames(tt)
	if a.code.shortcutRecording != "" || a.settingsTabChildOpen() || a.settingsUI.searchQuery != "font" {
		t.Fatal("the hidden editor recorder still owns input")
	}
}
