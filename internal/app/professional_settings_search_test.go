package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestProfessionalSettingsSearchRevealsSpecialPages(t *testing.T) {
	previous := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = previous; seekSetting("") })
	shell, tester, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(shell.shutdown)
	repo := readyShellTab(shell, "/work/one")
	repo.app.session = fakeSession{snapshot: repo.app.snapshot}
	shell.activate(shell.indexOf(repo))
	page := parityOpenSettings(t, shell, tester, repo.app)
	tester.Resize(1024, 430)
	finishFrames(tester)
	for _, item := range []struct {
		label, title string
		page         int
	}{
		{"Repository template", "Commit templates", professionalSettingsPageCommitTemplates},
		{"Personal template", "Commit templates", professionalSettingsPageCommitTemplates},
		{"Commit format check", "Commit templates", professionalSettingsPageCommitTemplates},
		{"Diff and merge tools", "Tools", professionalSettingsPageFileTools},
		{"Keyboard shortcuts", "Keyboard shortcuts", professionalSettingsPageKeyboard},
		{"Git hosting settings", "Account", professionalSettingsPageAccount},
	} {
		if err := tester.Click("Search settings"); err != nil {
			t.Fatal(err)
		}
		tester.Type(item.label)
		redraw()
		tester.Frame()
		finishFrames(tester)
		clickProfessionalButton(t, tester, item.label+" — "+item.title)
		finishFrames(tester)
		if page.app.settingsUI.page != item.page || soughtSetting != "" {
			t.Fatalf("search for %q reached page %d with unresolved target %q", item.label, page.app.settingsUI.page, soughtSetting)
		}
		if item.label == "Repository template" || item.label == "Personal template" {
			if err := tester.Click(item.label); err != nil {
				t.Fatalf("template editor is not reachable after search: %v", err)
			}
		}
	}
}
