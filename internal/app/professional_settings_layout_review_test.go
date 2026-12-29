package app

import (
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/sshworkspace"
	"github.com/egoist/mygo/ui"
)

func settingsReviewField(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	field, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok || field.Offscreen || field.Bounds.W <= 0 || field.Bounds.H <= 0 {
		t.Fatalf("missing visible field %q: %+v", label, field)
	}
	return field.Bounds
}

func TestProfessionalSettingsNavigationGeometryAcrossCategories(t *testing.T) {
	_, tt := professionalAccountSettingsFixture(t, nil)
	for _, category := range []string{"Account", "Git", "Advanced"} {
		clickProfessionalButton(t, tt, category)
		finishFrames(tt)
		first := professionalButtonBounds(t, tt, "Account")
		second := professionalButtonBounds(t, tt, "Git")
		if absF(first.X-20) > 1 || absF(first.Y-59) > 1 || absF(first.W-150) > 1 || absF(first.H-36) > 1 ||
			absF(second.Y-first.Y-first.H-7) > 1 {
			t.Fatalf("%s navigation geometry: account=%+v git=%+v", category, first, second)
		}
	}
	for _, width := range []float32{820, 720, 1024} {
		tt.Resize(width, 660)
		finishFrames(tt)
		search := settingsReviewField(t, tt, "Search settings")
		close := professionalButtonBounds(t, tt, "Close settings")
		if search.W <= 0 || close.X+close.W > width+1 {
			t.Fatalf("width %.0f: search=%+v close=%+v", width, search, close)
		}
	}
}

func TestProfessionalSettingsHeaderAndSubpageRhythm(t *testing.T) {
	_, tt := professionalReviewSettingsFixture(t)
	clickProfessionalButton(t, tt, "Advanced")
	finishFrames(tt)
	for _, w := range []float32{1040, 820, 960, 1280, 1440} {
		tt.Resize(w, 700)
		finishFrames(tt)
		search := settingsReviewField(t, tt, "Search settings")
		expectedLeft := float32(211)
		if w == 820 {
			expectedLeft = 166
		}
		closeBox := professionalButtonBounds(t, tt, "Close settings")
		if absF(search.X-expectedLeft) > 1 || absF(closeBox.X+closeBox.W-min(expectedLeft+960, w-12)) > 1.5 {
			t.Fatalf("width %.0f: incorrect margins: field=%+v close=%+v", w, search, closeBox)
		}
		for _, label := range []string{"Modified settings", "Done", "Close settings"} {
			b := professionalButtonBounds(t, tt, label)
			if absF(b.Y+b.H/2-search.Y-search.H/2) > 1.5 {
				t.Fatalf("width %.0f: %s and search centers differ: %+v %+v", w, label, b, search)
			}
		}
		layout := professionalButtonBounds(t, tt, "Layout & density")
		fonts := professionalButtonBounds(t, tt, "Text & fonts")
		if gap := layout.Y - search.Y - search.H; gap < 7 || gap > 11 {
			t.Fatalf("header/tab gap %.1f at %.0f", gap, w)
		}
		if absF(layout.H-30) > 1 || absF(layout.Y-fonts.Y) > 1 || absF(fonts.X-layout.X-layout.W-4) > 1 {
			t.Fatalf("adjacent tabs at %.0f: %+v %+v", w, layout, fonts)
		}
		last := professionalButtonBounds(t, tt, "Updates")
		if last.X+last.W > closeBox.X+closeBox.W+1 || last.Y < layout.Y-1 {
			t.Fatalf("wrapped tabs exceed body %.0f: %+v", w, last)
		}
	}
}

func TestProfessionalSettingsNarrowAccountAndSSHLongLabels(t *testing.T) {
	name := strings.Repeat("workspace-", 15)
	a, tt := professionalAccountSettingsFixtureAtWidth(t, []hostingAccount{{ID: "team", Name: name, Provider: hostingProviderGitHub, URL: "https://github.com"}}, 820)
	search := settingsReviewField(t, tt, "Search settings")
	done := professionalButtonBounds(t, tt, "Done")
	if search.W < 140 || absF(done.Y+done.H/2-search.Y-search.H/2) > 1.5 {
		t.Fatalf("narrow account header: %+v %+v", search, done)
	}
	for _, label := range []string{"Use configuration " + name, "Edit configuration " + name, "Delete configuration " + name} {
		b := professionalButtonBounds(t, tt, label)
		if b.X < search.X || b.X+b.W > 801 {
			t.Fatalf("long account action %s exceeds card: %+v", label, b)
		}
	}
	profile := sshworkspace.Profile{ID: "sample", Name: name, Host: "example.test", Username: "git", DefaultRoot: "/" + strings.Repeat("repo/", 70)}
	a.settings.SSHProfiles = []sshworkspace.Profile{profile}
	clickProfessionalButton(t, tt, "SSH keys")
	finishFrames(tt)
	edit := professionalButtonBounds(t, tt, "Edit SSH profile "+name)
	remove := professionalButtonBounds(t, tt, "Delete SSH profile "+name)
	if absF(remove.X-edit.X-edit.W-4) > 1 || absF(edit.Y-remove.Y) > 1 || remove.X+remove.W > 808 {
		t.Fatalf("SSH action pair: %+v %+v", edit, remove)
	}
	summary, ok := tt.Find(sshProfileSummary(profile))
	if !ok || summary.X+summary.W > edit.X-6 {
		t.Fatalf("SSH summary runs into Edit: %+v %+v", summary, edit)
	}
}

func TestProfessionalSettingsAppearanceAndShortcutVerticalFit(t *testing.T) {
	_, tt := professionalReviewSettingsFixture(t)
	tt.Resize(820, 700)
	clickProfessionalButton(t, tt, "Appearance")
	finishFrames(tt)
	for _, pair := range [][2]string{{"Client font", "Inter"}, {"Editor font", "JetBrains Mono"}} {
		left := professionalButtonBounds(t, tt, pair[0])
		right := professionalButtonBounds(t, tt, pair[1])
		if absF(left.H-28) > 1 || absF(left.H-right.H) > 1 || absF(left.Y-right.Y) > 1 || absF(right.X-left.X-left.W-4) > 1 {
			t.Fatalf("font pair %v: %+v %+v", pair, left, right)
		}
	}
	clickProfessionalButton(t, tt, "Keyboard shortcuts")
	finishFrames(tt)
	for _, height := range []float32{700, 620, 800} {
		tt.Resize(820, height)
		finishFrames(tt)
		field := settingsReviewField(t, tt, "Filter shortcuts")
		last, ok := tt.Find("Shortcut notifications")
		if !ok || last.Y+last.H > height-4 || last.Y < field.Y+field.H+180 {
			t.Fatalf("height %.0f: filter=%+v last switch=%+v", height, field, last)
		}
	}
}

func TestProfessionalSettingsEditorAndTemplateSpacing(t *testing.T) {
	_, tt := professionalReviewSettingsFixture(t)
	tt.Resize(1040, 700)
	clickProfessionalButton(t, tt, "Advanced")
	finishFrames(tt)
	add := professionalButtonBounds(t, tt, "Add custom editor")
	exclusions, ok := tt.Find("Search exclusions")
	// The 42 DIP preset row ends 8 DIP after its 26 DIP add button.
	// Two 12 DIP section gaps and a separator follow, without an empty note.
	if gap := exclusions.Y - add.Y - add.H; !ok || absF(gap-33) > 2 {
		t.Fatalf("unexpected preset/exclusions gap %.1f: %+v %+v", gap, add, exclusions)
	}
	clickProfessionalButton(t, tt, "Commit templates")
	finishFrames(tt)
	save := professionalButtonBounds(t, tt, "Save · Personal template")
	cancel := professionalButtonBounds(t, tt, "Cancel · Personal template")
	if absF(save.X-211) > 1 || absF(cancel.Y-save.Y) > 1 || absF(cancel.X-save.X-save.W-4) > 1 {
		t.Fatalf("template actions: %+v %+v", save, cancel)
	}
}
