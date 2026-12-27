package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalTreeSearchNestedFileAndEscape(t *testing.T) {
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"docs/usage.md": "hello", "example.go": "world"}, true, 1024)
	s := &h.app.professionalWorkspace
	if !s.treeOpen {
		h.app.toggleParityDirectory()
		h.refresh()
	}
	h.waitFor(t, "root tree", func() bool { return len(s.tree.rows) > 1 })
	if s.tree.expanded["docs"] {
		t.Fatal("fixture must start collapsed")
	}
	search := func() {
		t.Helper()
		if err := h.tester.Click("Search directory tree"); err != nil {
			t.Fatal(err)
		}
		h.tester.Type("UsAgE")
		h.waitFor(t, "nested result", func() bool { _, ok := h.tester.Find("Found 1 match"); return ok })
	}
	search()
	h.press(t, ui.KeyEscape)
	if s.tree.search.query != "" || s.tree.expanded["docs"] {
		t.Fatal("cancelling changed tree state")
	}
	search()
	if err := h.tester.Click("usage.md"); err != nil {
		t.Fatal(err)
	}
	h.waitFor(t, "selected result", func() bool {
		return s.path == "docs" && s.loaded && s.selected >= 0 && s.ordered[s.selected].Path == "docs/usage.md" && len(s.tree.children["docs"]) == 1
	})
	if s.tree.search.query != "UsAgE" {
		t.Fatal("result cleared query")
	}
	h.press(t, ui.KeyEscape)
	if s.tree.search.query != "" || !s.tree.expanded["docs"] || s.tree.rows[s.tree.selected].Entry.Path != "docs/usage.md" {
		t.Fatal("Escape lost selected path")
	}
}

func TestProfessionalTreeSearchFiltersMetadataAndFolds(t *testing.T) {
	files := []string{"docs/usage.md", ".git/usage", "foo/.git/usage", "foo/.jj/usage", "../usage", "usage/a.go"}
	rows, n := workspaceTreeMatches(files, "USAGE", map[string]bool{fileTreeCollapseKey("workspace", "docs"): true})
	if n != 1 || len(rows) != 1 || rows[0].Entry.Name != "docs" || rows[0].Expanded {
		t.Fatalf("matches %d rows %+v", n, rows)
	}
}
