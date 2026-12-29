package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Compare the visible hit area with the uncut control. A clipped button can
// otherwise appear to line up perfectly with the right edge of its panel.
func homeLayoutRect(t *testing.T, tt *ui.Tester, name string, roles ...ui.AccessRole) ui.Rect {
	t.Helper()
	if len(roles) == 0 {
		roles = []ui.AccessRole{ui.RoleButton, ui.RoleMenuButton, ui.RolePopUpButton}
	}
	for _, role := range roles {
		if info, ok := tt.AccessByRole(role, name); ok {
			r, full := info.Bounds, info.UnclippedBounds
			if info.Offscreen || r.W <= 0 || r.H <= 0 || full.W-r.W > 1 || full.H-r.H > 1 {
				t.Fatalf("%q clipped: visible=%+v full=%+v", name, r, full)
			}
			return full
		}
	}
	t.Fatalf("missing control %q", name)
	return ui.Rect{}
}

// Equal thirds and text metrics can leave fractional device-independent pixels.
func homeLayoutAligned(a, b float32) bool {
	return a >= b-0.5 && a <= b+0.5
}

func homeLayoutPair(t *testing.T, left, right ui.Rect, gap, height float32) {
	t.Helper()
	dx := right.X - left.X - left.W
	if left.H != height || right.H != height || !homeLayoutAligned(left.Y, right.Y) || !homeLayoutAligned(dx, gap) {
		t.Fatalf("want height %.0f and gap %.0f, got %+v and %+v", height, gap, left, right)
	}
}

func TestProfessionalHomeNewFieldsAndFixedActions(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			previous := currentLanguage
			t.Cleanup(func() { currentLanguage = previous })
			a := newApp(fakeOpener{})
			a.state, a.settings.Language, a.settings.Theme = stateEmpty, lang, "System"
			a.update = newUpdates().update
			tt := ui.NewTester(a.view, 1040, 655)
			t.Cleanup(tt.Close)
			tt.SetDark(lang == "zh-Hans")
			homeKeyboardFrames(tt)
			if err := tt.Click(tr("New repository")); err != nil {
				t.Fatal(err)
			}
			homeKeyboardFrames(tt)
			tt.Type("project")
			footer := func() ui.Rect {
				t.Helper()
				cancel := homeLayoutRect(t, tt, tr("Cancel"))
				plain := homeLayoutRect(t, tt, tr("Open as plain folder"))
				create := homeLayoutRect(t, tt, tr("Create repository"))
				if create.H != 28 && create.H != 30 {
					t.Fatalf("unexpected footer height: %+v", create)
				}
				homeLayoutPair(t, create, cancel, 8, create.H)
				homeLayoutPair(t, cancel, plain, 8, create.H)
				if create.W != 120 {
					t.Fatalf("unexpected create width: %+v", create)
				}
				return create
			}
			for _, width := range []float32{820, 960, 1040, 1280, 1440} {
				tt.Resize(width, 655)
				homeKeyboardFrames(tt)
				name := homeLayoutRect(t, tt, tr("Name"), ui.RoleTextField)
				desc := homeLayoutRect(t, tt, tr("Description"), ui.RoleTextField)
				create := footer()
				if name.X != 302 || name.H != 28 || desc.H != 56 || desc.Y < name.Y+name.H+16 ||
					name.X != desc.X || name.W != desc.W || desc.W != min(width-322, 1160) || !homeLayoutAligned(create.X, desc.X) {
					t.Fatalf("width %.0f name=%+v description=%+v create=%+v", width, name, desc, create)
				}
				lfs := homeLayoutRect(t, tt, tr("Git LFS"))
				ignore := homeLayoutRect(t, tt, tr("Git Ignore"))
				license := homeLayoutRect(t, tt, tr("License"))
				homeLayoutPair(t, lfs, ignore, 8, 30)
				homeLayoutPair(t, ignore, license, 8, 30)
				if lfs.X != name.X || !homeLayoutAligned(license.X+license.W, name.X+name.W) || max(lfs.W, ignore.W, license.W)-min(lfs.W, ignore.W, license.W) > 1 {
					t.Fatalf("width %.0f uneven profile columns: %+v %+v %+v", width, lfs, ignore, license)
				}
				group := homeLayoutRect(t, tt, tr("Group"), ui.RoleTextField)
				choose := homeLayoutRect(t, tt, tr("Choose group"))
				path := homeLayoutRect(t, tt, tr("Local repository path"), ui.RoleTextField)
				browse := homeLayoutRect(t, tt, tr("Browse folder"))
				homeLayoutPair(t, group, choose, 8, 30)
				homeLayoutPair(t, path, browse, 8, 30)
				if path.X != name.X || group.W != path.W || browse.X+browse.W != name.X+name.W || path.Y+path.H > create.Y-12 {
					t.Fatalf("width %.0f group=%+v path=%+v browse=%+v footer=%+v", width, group, path, browse, create)
				}
			}
			// a.view omits the 45px shell tab strip.
			tt.Resize(820, 600-titleBarHeight)
			homeKeyboardFrames(tt)
			homeLayoutCheckInitializers(t, tt)
			tt.Resize(1440, 655)
			homeKeyboardFrames(tt)
			tt.ClickAt(homeLayoutRect(t, tt, tr("Local repository path"), ui.RoleTextField).Center())
			tt.Type(nativePath("/work/" + strings.Repeat("long-directory/", 16) + "parent"))
			tt.Resize(820, 600-titleBarHeight)
			homeKeyboardFrames(tt)
			before := footer()
			if professionalCreationSafeSupported {
				if err := tt.Click("Unity"); err != nil {
					t.Fatal(err)
				}
				homeKeyboardFrames(tt)
				if after := footer(); after != before {
					t.Fatalf("preview moved actions from %+v to %+v", before, after)
				}
			}
		})
	}
}

func TestProfessionalHomeOpenPathAndGroupAlignment(t *testing.T) {
	a, tt, _, _ := professionalBrowseRegressionApp(t)
	a.path = nativePath("/work/" + strings.Repeat("long-directory/", 16) + "project")
	for _, width := range []float32{820, 960, 1040, 1280, 1440} {
		tt.Resize(width, 655)
		homeKeyboardFrames(tt)
		path := homeLayoutRect(t, tt, "Folder path", ui.RoleTextField)
		browse := homeLayoutRect(t, tt, "Browse folder")
		alias := homeLayoutRect(t, tt, "Alias (optional)", ui.RoleTextField)
		group := homeLayoutRect(t, tt, "Group", ui.RoleTextField)
		choose := homeLayoutRect(t, tt, "Choose group")
		homeLayoutPair(t, path, browse, 8, 28)
		homeLayoutPair(t, group, choose, 8, 28)
		if path.X != 302 || path.X != group.X || alias.H != 28 ||
			alias.X+alias.W != choose.X+choose.W || choose.X+choose.W != min(width-20, 1048) || browse.X+browse.W >= alias.X+alias.W {
			t.Fatalf("width %.0f path=%+v browse=%+v alias=%+v group=%+v", width, path, browse, alias, group)
		}
	}
}

func TestProfessionalHomeLongWorktreeActions(t *testing.T) {
	repo := recentRepository{Path: nativePath("/work/" + strings.Repeat("subdirectory/", 16) + "project"), Name: strings.Repeat("project", 10),
		Pinned: true, Worktree: true, RepositoryPath: nativePath("/work/root"), Branch: strings.Repeat("feature-", 18), Group: strings.Repeat("team-", 8)}
	_, tt, _ := recentTester(t, repo)
	for _, height := range []float32{31, 60} {
		if height == 60 {
			if err := tt.Click("Open repository"); err != nil {
				t.Fatal(err)
			}
		}
		for _, width := range []float32{820, 960, 1040, 1440} {
			tt.Resize(width, 655)
			homeKeyboardFrames(tt)
			row := homeLayoutRect(t, tt, "Open "+repo.Path)
			if row.H != height {
				t.Fatalf("width %.0f wrong row %+v", width, row)
			}
			var end float32
			for _, label := range []string{"Unpin from top " + repo.Path, "Open worktree " + repo.Path, "Open " + repo.Path + " in editor", "More actions " + repo.Path} {
				// Nested actions are inside a button row and are not separate
				// accessibility nodes on every backend. Check the actual element.
				r, found := tt.Find(label)
				if !found || r.W != 26 || r.H != 26 || r.X < end || r.X+r.W > row.X+row.W || r.Center().Y < row.Center().Y-1 || r.Center().Y > row.Center().Y+1 {
					t.Fatalf("width %.0f %q=%+v in %+v", width, label, r, row)
				}
				end = r.X + r.W
			}
			if height == 60 {
				group, gok := tt.Find(repo.Group)
				identity, iok := tt.Find(professionalRecentIdentityLabel(repo))
				if !gok || !iok || !homeLayoutAligned(group.Center().Y, identity.Center().Y) || group.X+group.W+7 > identity.X ||
					max(group.Y+group.H, identity.Y+identity.H) > row.Y+row.H {
					t.Fatalf("worktree metadata not on one line: group=%+v identity=%+v row=%+v", group, identity, row)
				}
			}
		}
	}
}

func TestProfessionalHomeRestoreLongRows(t *testing.T) {
	root := nativePath("/work/" + strings.Repeat("directory/", 20))
	a, tt, _ := recentTester(t, recentRepository{Path: root + "alpha"}, recentRepository{Path: root + "beta"})
	a.settings.HomeRecentHidden = true
	a.pathUserData = ""
	tt.Resize(820, 655)
	homeKeyboardFrames(tt)
	for _, label := range []string{"Restore", "Default"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		homeKeyboardFrames(tt)
	}
	group := homeLayoutRect(t, tt, "Default")
	first := homeLayoutRect(t, tt, root+"alpha", ui.RoleCheckBox)
	second := homeLayoutRect(t, tt, root+"beta", ui.RoleCheckBox)
	if first.X != group.X || first.W != group.W || first.H != 28 || second.H != 28 || first.W != second.W || !homeLayoutAligned(second.Y-first.Y, 32) {
		t.Fatalf("restore group=%+v first=%+v second=%+v", group, first, second)
	}
	homeLayoutPair(t, homeLayoutRect(t, tt, "Cancel"), homeLayoutRect(t, tt, "Restore selected repositories"), 8, 30)
}

func TestProfessionalHomeShortWindowColumnGeometry(t *testing.T) {
	var repos []recentRepository
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"} {
		repos = append(repos, recentRepository{Path: nativePath("/work/" + name)})
	}
	_, tt, _ := recentTester(t, repos...)
	for _, size := range []struct{ width, x, center float32 }{{820, 240, 388}, {960, 275, 458}, {1040, 280, 500}, {1440, 280, 500}} {
		tt.Resize(size.width, 600)
		homeKeyboardFrames(tt)
		search := homeLayoutRect(t, tt, "Search recent folders", ui.RoleTextField)
		clone := homeLayoutRect(t, tt, "Clone repository")
		more := homeLayoutRect(t, tt, "More")
		status, found := tt.Find("Status bar")
		if !found || search.X != size.x || search.W != size.center || search.H != 36 || search.Y != clone.Y ||
			more.Y+more.H > status.Y || more.X+more.W > search.X+search.W {
			t.Fatalf("width %.0f search=%+v clone=%+v more=%+v status=%+v", size.width, search, clone, more, status)
		}
	}
}

func homeLayoutCheckInitializers(t *testing.T, tt *ui.Tester) {
	t.Helper()
	readme := homeLayoutRect(t, tt, tr("Initialize README"), ui.RoleCheckBox)
	inPlace := homeLayoutRect(t, tt, tr("Initialize in selected path"), ui.RoleCheckBox)
	path := homeLayoutRect(t, tt, tr("Local repository path"), ui.RoleTextField)
	create := homeLayoutRect(t, tt, tr("Create repository"))
	if readme.H < 16 || inPlace.H < 16 || !homeLayoutAligned(readme.Center().Y, inPlace.Center().Y) ||
		readme.Y < path.Y+path.H+7 || inPlace.X < readme.X+readme.W+11 ||
		max(readme.Y+readme.H, inPlace.Y+inPlace.H) > create.Y-8 {
		t.Fatalf("initialization row: path=%+v readme=%+v in-place=%+v create=%+v", path, readme, inPlace, create)
	}
}

// Resize one real shell, including its tab and status bars. Check both a
// height-only resize and the transition between two and three columns.
func TestProfessionalHomeShellResizeActionsAndInitializers(t *testing.T) {
	previous := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = previous })
	s, tt, updates, home, _ := parityReviewFixture(t, false, 1040, 700)
	s.activate(s.indexOf(home))
	updates.pump(t, tt, "home", func() bool { return s.activeTab() == home && tt.HasText(tr("Clone repository")) })
	for _, size := range [][2]float32{{1040, 700}, {720, 600}, {720, 480}, {820, 480}, {820, 600}, {720, 480}, {1040, 700}} {
		tt.Resize(size[0], size[1])
		homeKeyboardFrames(tt)
		bottom := size[1] - professionalStatusBarHeight
		var end float32
		for _, label := range []string{"Clone repository", "Open repository", "New repository", "Restore", "Settings", "Scheduled tasks", "Table compare"} {
			r := homeLayoutRect(t, tt, tr(label))
			if r.W != 180 || r.H != 36 || r.Y < end+8 || r.Y+r.H > bottom-12 {
				t.Fatalf("size %v %s=%+v previous bottom=%.1f status=%.1f", size, label, r, end, bottom)
			}
			end = r.Y + r.H
		}
		if size[0] == 720 {
			for _, label := range []string{"Resources", "Learn Git", "Feedback", "More tools"} {
				r := homeLayoutRect(t, tt, tr(label))
				if r.H != 28 || r.Y+r.H > bottom-8 {
					t.Fatalf("size %v %s=%+v status=%.1f", size, label, r, bottom)
				}
			}
		}
	}
	if err := tt.Click(tr("New repository")); err != nil {
		t.Fatal(err)
	}
	s.applyPending()
	updates.pump(t, tt, "new repository", func() bool { return home.app.professionalHomeManagerOpen })
	for _, size := range [][2]float32{{720, 480}, {820, 600}, {820, 700}, {820, 600}, {1040, 700}} {
		tt.Resize(size[0], size[1])
		homeKeyboardFrames(tt)
		if size[0] >= 820 {
			homeLayoutCheckInitializers(t, tt)
		}
	}
}
