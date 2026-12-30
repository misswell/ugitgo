package app

import (
	"fmt"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var historyHeadIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12"><circle cx="6" cy="6" r="4" fill="none" stroke="currentColor" stroke-width="2"/></svg>`))

// The right column describes the selected commit, independently of the file
// finder and any filter applied to the rows below it.
func (o *professionalHistoryDetailOptions) historySummary(commit repository.Commit, state commitDetailViewState) {
	a := o.a
	files := func() []repository.CommitFile { return *state.files }
	type fileSet struct {
		first *repository.CommitFile
		count int
	}
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Wrap(true), s.Gap(5), s.MinHeight(26), s.Padding(4, 0, 0, 0)).Children(func() {
		ui.DynamicOn(live(func() fileSet {
			if *state.filesHash != commit.Hash || *state.filesLoading || *state.filesError != "" || len(files()) == 0 {
				return fileSet{}
			}
			return fileSet{&files()[0], len(files())}
		}), func(set fileSet) {
			if set.count == 0 {
				return
			}
			ui.Icon(fileIcon).Style(s.FontSize(14))
			count := trf("%d files", set.count)
			if set.count == 1 {
				count = tr("1 file")
			}
			ui.Text(count).Style(smallText(2), s.SingleLine(true))
			groups := historyFileGroups(ui.Untrack(files))
			if groups != "" {
				ui.Text(groups).Style(smallText(2), s.SingleLine(true), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Ellipsis("…")).Tooltip(groups)
			}
		})
		ui.Show(liveBool(func() bool { return o.showLineCounts }), func() {
			if commit.LinesAdded != 0 || commit.LinesDeleted != 0 || commit.StatsPending {
				a.commitDiffStatBlocks(commit, func() bool { return false })
			}
		})
		type counted struct {
			hash    string
			state   *largeCommitState
			skipped bool
		}
		ui.DynamicOn(live(func() counted {
			shown := files()
			if len(shown) == 0 {
				return counted{hash: commit.Hash}
			}
			large := a.largeCommitFor(commit.Hash)
			if large.seen {
				return counted{commit.Hash, large, large.skipped}
			}
			return counted{commit.Hash, large, shown[0].LinesSkipped}
		}), func(counted) { a.largeCommitBadge(commit, ui.Untrack(files), state) })
	})
	// Direct decorations stay visible even before the optional, slower
	// containing-branches lookup. Snapshot commits may lack decorations.
	type decorations struct{ marks, tips *repository.CommitMarks }
	ui.DynamicOn(live(func() decorations {
		current, ok := a.selectedVisibleCommit()
		if !ok || current.Hash != commit.Hash {
			return decorations{}
		}
		d := decorations{marks: current.Marks}
		if len(current.Refs()) == 0 {
			d.tips = a.historyTipMarks(commit.Hash)
		}
		return d
	}), func(d decorations) {
		current := repository.Commit{Marks: d.marks}
		tags := current.Tags()
		if d.tips != nil {
			current.Marks = d.tips
		}
		if len(current.Refs())+len(tags) == 0 {
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5), s.Wrap(true), s.Padding(2, 0)).Children(func() {
			seen := map[string]bool{}
			badge := func(label string, icon *ui.SVG) {
				if label == "" || seen[label] {
					return
				}
				seen[label] = true
				ui.Row().Style(s.Height(22), s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Align(s.Center), s.Padding(0, 5), s.Gap(4), s.Background(s.Palette.Surface)).Tooltip(label).Children(func() {
					ui.Icon(icon).Style(s.FontSize(12), s.TextColor(s.Palette.Accent), s.NoShrink(true))
					ui.Text(label).Style(smallText(1), s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"))
				})
			}
			for _, ref := range current.Refs() {
				if ref.Head {
					badge("HEAD", historyHeadIcon)
				}
				badge(ref.Name, tagsIcon)
			}
			for _, tag := range tags {
				badge(tag, tagsIcon)
			}
		})
	})
	ui.Show(live(func() bool { return !o.showBranches || !o.showSizes }), func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
			action := func(caption string, run func()) {
				navButtonBase().Label(tr(caption)).Tooltip(tr(caption)).OnClick(handler(run)).
					Style(s.Height(27), s.MinWidth(73), s.MaxWidth(s.Percent(100)), s.Padding(0, 12), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover))).
					Children(func() { ui.Text(tr(caption)).Style(smallText(1), s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…")) })
			}
			ui.Show(live(func() bool { return !o.showBranches }), func() { action("Show branches", o.toggleBranches) })
			ui.Show(live(func() bool { return !o.showSizes }), func() { action("Show file sizes", o.toggleSizes) })
		})
	})
	result := func(label string) {
		if label != "" {
			ui.Text(label).Style(smallText(1), s.LineHeight(1.5), s.SingleLine(true), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Ellipsis("…")).Tooltip(label).Selectable()
		}
	}
	ui.DynamicOn(live(func() string {
		current, ok := a.selectedVisibleCommit()
		if !ok || current.Hash != commit.Hash || !o.showBranches {
			return ""
		}
		label := o.branchLabel(current)
		if label == "" {
			label = "—"
		}
		if o.branches.cancel != nil {
			label = "…"
		}
		return tr("Branches") + ": " + label
	}), result)
	ui.DynamicOn(live(func() string {
		if !o.showSizes || o.hash != commit.Hash || o.generation != a.generation {
			return ""
		}
		if o.failed {
			return tr("File sizes unavailable")
		}
		if o.loading {
			return tr("Size") + ": …"
		}
		if len(o.sizes) == 0 {
			return tr("Size unavailable")
		}
		return fmt.Sprintf("%s: %d   %s: %s", tr("Files"), len(files()), tr("Size"), formatBytes(o.totalSize))
	}), result)
}

func historyFileGroups(files []repository.CommitFile) string {
	var counts [256]int
	for _, file := range files {
		if file.Status != "" {
			counts[file.Status[0]]++
		}
	}
	var groups []string
	for _, group := range []struct {
		code  byte
		label string
	}{
		{'A', "%d added files"}, {'M', "%d modified files"}, {'D', "%d deleted files"}, {'R', "%d renamed files"}, {'C', "%d copied files"},
	} {
		if n := counts[group.code]; n > 0 {
			groups = append(groups, trf(group.label, n))
		}
	}
	return strings.Join(groups, "  ")
}

func historyStatusMark(status string, selected func() bool) {
	label := statusLetter(status)
	glyph := label
	color := s.Palette.Warning
	switch label {
	case "A":
		glyph, color = "+", s.Palette.Success
	case "D":
		glyph, color = "−", s.Palette.Danger
	case "R", "C":
		color = s.Palette.Accent
	}
	ui.Box().Style(s.Width(12), s.Height(12), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1),
		s.BorderColor(color), s.TextColor(color), s.When(selected, s.BorderColor(s.Palette.AccentText), s.TextColor(s.Palette.AccentText))).Tooltip(status).Children(func() {
		ui.Text(glyph).Style(s.FontSize(10), s.LineHeight(1), s.SingleLine(true))
	})
}
