package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalNewRepositoryFormDefaultsAndPicker(t *testing.T) {
	a, tt, updates := recentTester(t)
	if err := tt.Click("New repository"); err != nil {
		t.Fatal(err)
	}
	homeKeyboardFrames(tt)
	if !tt.Focused("Name") || tt.Checked("Initialize README") || tt.Checked("Initialize in selected path") {
		t.Fatal("expected name focus and unchecked initial file and path options")
	}
	for _, label := range []string{"Description", "Group", "Game engine", "Git LFS", "Git Ignore", "License", "Local repository path", "Browse folder"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("missing form control %q", label)
		}
	}
	tt.Type("project")
	started, release := holdRepositoryFolderDialog(t)
	if err := tt.Click("Browse folder"); err != nil {
		t.Fatal(err)
	}
	options := <-started
	parent := t.TempDir()
	release <- []string{parent}
	updates.pump(t, tt, "new repository target", func() bool { return tt.HasExactText(filepath.Join(parent, "project")) })
	if !options.Directory || !options.CreateDirectories || a.state != stateEmpty {
		t.Fatal("folder selection must only fill the form")
	}
	if professionalCreationSafeSupported {
		if err := tt.Click("Initialize README"); err != nil {
			t.Fatal(err)
		}
		homeKeyboardFrames(tt)
		if !tt.Checked("Initialize README") {
			t.Fatal("README not selectable before in-place mode")
		}
	}
	if err := tt.Click("Initialize in selected path"); err != nil {
		t.Fatal(err)
	}
	homeKeyboardFrames(tt)
	if tt.HasExactText(filepath.Join(parent, "project")) {
		t.Fatal("in-place mode retained child target")
	}
	if _, ok := tt.Find("Name"); ok {
		t.Fatal("in-place mode retained the name field")
	}
	if info, ok := tt.AccessByRole(ui.RoleCheckBox, "Initialize README"); !ok || !info.Disabled || info.Checked {
		t.Fatal("in-place mode must clear and disable README")
	}
	for _, label := range []string{"Description", "Group", "Game engine", "Git LFS", "Git Ignore", "License"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("in-place mode hid %s", label)
		}
	}
	if err := tt.Click("Initialize in selected path"); err != nil {
		t.Fatal(err)
	}
	homeKeyboardFrames(tt)
	if !tt.HasExactText(filepath.Join(parent, "project")) || tt.Checked("Initialize README") {
		t.Fatal("leaving in-place mode must restore the name but keep README unchecked")
	}
	tt.Key(0, ui.KeyEscape)
	homeKeyboardFrames(tt)
	if _, err := os.Stat(filepath.Join(parent, "project")); !os.IsNotExist(err) {
		t.Fatal("preview created files")
	}
}

func TestProfessionalNewRepositoryTargetsAndTemplates(t *testing.T) {
	base := t.TempDir()
	for _, name := range []string{"", ".", "..", "../escape", "sub/folder", "a\\b", ".git"} {
		if _, ok := professionalCreationTarget(base, name, false, base); ok {
			t.Fatalf("unsafe child %q", name)
		}
	}
	if target, ok := professionalCreationTarget(base, "Demo", true, base); !ok || target != base {
		t.Fatal("in-place destination changed")
	}
	files, err := professionalCreationFiles(false, "Go", "")
	if err != nil || len(files) != 1 || !strings.Contains(files[".gitignore"], "*.test") {
		t.Fatal("ordinary ignore selection changed")
	}
	if _, ok := professionalLicenseText("MIT", ""); ok {
		t.Fatal("missing holder accepted")
	}
	license, ok := professionalLicenseText("MIT", "Example")
	if !ok || !strings.Contains(license, " Example\n") || !strings.HasPrefix(license, "MIT License") {
		t.Fatal("license did not use explicit holder")
	}
	if !professionalCreationSafeSupported {
		return
	}
	if err := os.WriteFile(filepath.Join(base, "LICENSE"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	files["LICENSE"] = license
	if err := professionalCreateInitialFiles(base, files, nil); err == nil {
		t.Fatal("existing license was not protected")
	}
	data, err := os.ReadFile(filepath.Join(base, "LICENSE"))
	if err != nil || string(data) != "keep" {
		t.Fatal("existing license overwritten")
	}
	if _, err := os.Stat(filepath.Join(base, ".gitignore")); !os.IsNotExist(err) {
		t.Fatal("partial write before validation")
	}
}

func TestProfessionalNewRepositoryDescriptionSurvivesReopen(t *testing.T) {
	path := cleanRecentPath(t.TempDir())
	a := newApp(&recordedOpener{})
	a.pathUserData = t.TempDir()
	a.prepareProfessionalPendingOpenResolved(path, "", "Team", false, "first\nsecond")
	a.generation++
	a.rememberOpened(path)
	stored := rememberRecent(loadRecentRepositories(a.pathUserData), path, timeNow())
	if len(stored) != 1 || stored[0].Description != "first\nsecond" || stored[0].Group != "Team" {
		t.Fatal("local description or group was lost")
	}
}

func TestProfessionalNewRepositoryEngineProfiles(t *testing.T) {
	home := newProfessionalHomeState()
	for _, pair := range []struct{ engine, pattern, ignore string }{
		{"Unity", "*.fbx", "[Ll]ibrary"},
		{"UnrealEngine", "*.uasset", "DerivedDataCache"},
	} {
		home.chooseEngine(pair.engine)
		if home.newIgnore.Peek() != pair.engine || home.newLFS.Peek() != pair.engine {
			t.Fatal("engine did not select both profiles")
		}
		files, err := professionalCreationFiles(false, home.newIgnore.Peek(), home.newLFS.Peek())
		if err != nil || len(files) != 2 || !strings.Contains(files[".gitignore"], pair.ignore) ||
			!strings.Contains(files[".gitattributes"], pair.pattern+" filter=lfs diff=lfs merge=lfs -text\n") {
			t.Fatalf("invalid %s rules: %v", pair.engine, err)
		}
		preview, ok := professionalLFSRules(pair.engine)
		if !ok || preview != files[".gitattributes"] {
			t.Fatal("preview does not match generated rules")
		}
	}
	home.newLFS.Set("Common")
	home.newIgnore.Set("Go")
	home.chooseEngine("")
	files, err := professionalCreationFiles(false, home.newIgnore.Peek(), home.newLFS.Peek())
	if err != nil || !strings.Contains(files[".gitignore"], "*.test") || !strings.Contains(files[".gitattributes"], "*.psd ") ||
		strings.Contains(files[".gitattributes"], "*.uasset ") {
		t.Fatal("clearing engine lost explicit overrides")
	}
	if _, err := professionalCreationFiles(false, "", "unknown"); err == nil {
		t.Fatal("unknown profile accepted")
	}
	home.chooseEngine("Unity")
	home.chooseEngine("")
	if home.newLFS.Peek() != "" || home.newIgnore.Peek() != "" {
		t.Fatal("engine defaults did not clear")
	}
}

func TestProfessionalNewRepositoryUnityPreviewAndOverride(t *testing.T) {
	if !professionalCreationSafeSupported {
		t.Skip("safe initial file creation unavailable")
	}
	_, tt, _ := recentTester(t)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		homeKeyboardFrames(tt)
	}
	click("New repository")
	for _, label := range []string{"UnrealEngine", "Unity", "Other", "None"} {
		if _, ok := tt.AccessByRole(ui.RoleRadio, label); !ok {
			t.Fatalf("missing direct engine choice %q", label)
		}
	}
	click("Unity")
	if !tt.HasExactText("Read-only preview") || !tt.HasText("*.fbx filter=lfs") || !tt.HasText("/[Ll]ibrary/") {
		t.Fatal("Unity did not update both previews")
	}
	choose := func(field, item string) {
		t.Helper()
		menu, ok := tt.AccessByRole(ui.RoleMenuButton, field)
		if !ok || menu.Disabled || menu.Offscreen {
			t.Fatalf("missing menu button %q", field)
		}
		tt.ClickAt(menu.Bounds.Center())
		homeKeyboardFrames(tt)
		if err := chooseMenuPath(tt, item); err != nil {
			t.Fatal(err)
		}
		homeKeyboardFrames(tt)
	}
	choose("Git LFS", "Common")
	if !tt.HasText("*.psd filter=lfs") || tt.HasText("*.fbx filter=lfs") || !tt.HasText("/[Ll]ibrary/") {
		t.Fatal("manual LFS selection changed the ignore template or retained Unity rules")
	}
	choose("Git LFS", "None")
	if tt.HasText("filter=lfs") || !tt.HasText("/[Ll]ibrary/") {
		t.Fatal("turning off LFS must keep the independent ignore selection")
	}
	choose("Git Ignore", "Go")
	click("Other")
	if !tt.HasText("*.test") || tt.HasText("filter=lfs") {
		t.Fatal("Other should keep independently selected templates")
	}
	click("UnrealEngine")
	if !tt.HasText("*.uasset filter=lfs") || !tt.HasText("DerivedDataCache") {
		t.Fatal("UnrealEngine did not refresh both previews")
	}
}
