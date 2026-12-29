package app

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Row -1 denotes a header. The visible row offset differs from the report
// index when unchanged rows are hidden. No per-cell index is allocated.
type tableComparePosition struct{ row, column, index int }

func tableCompareStep(report *tableCompareReport, rows []tableCompareRow, from tableComparePosition, step int) tableComparePosition {
	col := from.column + step
	for r := from.row; r >= -1 && r < len(rows); r += step {
		limit := len(report.Columns)
		if r >= 0 {
			row := rows[r]
			switch row.Status {
			case tableCompareSame:
				limit = 0
			case tableCompareChanged:
				limit = len(row.Changed)
			default:
				limit = max(len(row.Source), len(row.Target))
			}
		}
		if step < 0 {
			col = min(col, limit-1)
		}
		for ; col >= 0 && col < limit; col += step {
			if r < 0 {
				if report.Columns[col].HeaderDiffers {
					return tableComparePosition{-1, col, -1}
				}
				continue
			}
			row := rows[r]
			if row.Status == tableCompareChanged {
				if !row.Changed[col] {
					continue
				}
			} else if tableCompareNormalizedCell(tableCompareCell(row.Source, col), report.Options) == "" && tableCompareNormalizedCell(tableCompareCell(row.Target, col), report.Options) == "" {
				continue
			}
			return tableComparePosition{r, col, row.Index}
		}
		col = 0
		if step < 0 {
			col = report.MaxColumns - 1
		}
	}
	return tableComparePosition{-1, -1, -1}
}

func tableCompareResultViews(report *tableCompareReport, rows []tableCompareRow) {
	fileMode := ui.NewSignal(false)
	details := ui.NewSignal(false)
	selected := ui.NewSignal(tableCompareStep(report, rows, tableComparePosition{-1, -1, -1}, 1))
	var table *ui.TableElement[tableCompareRow, int]
	columns := tableCompareTableColumns(report)
	toolbarButton := style.Of(style.Height(28), style.Padding(0, 8), style.Radius(0), style.NoShrink(true))
	ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(4), style.Align(style.Center)).Children(func() {
		if report.sourceFile != nil && report.targetFile != nil {
			ui.DynamicOn(fileMode.Get, func(files bool) {
				label := tr("Switch to file view")
				if files {
					label = tr("Switch to difference view")
				}
				navButton(label).Style(toolbarButton).OnClick(handler(func() { fileMode.Set(!files) }))
			})
		}
		ui.Show(func() bool { return !fileMode.Get() }, func() {
			for _, action := range []struct {
				label string
				step  int
			}{{"Previous cell", -1}, {"Next cell", 1}} {
				dest := ui.NewMemo(func() tableComparePosition {
					pos := selected.Get()
					if pos.column < 0 {
						return pos
					}
					return tableCompareStep(report, rows, pos, action.step)
				})
				navButton(tr(action.label)).Style(toolbarButton).Disabled(func() bool { return dest.Get().column < 0 }).OnClick(handler(func() {
					next := dest.Get()
					if next.column < 0 {
						return
					}
					selected.Set(next)
					if table != nil && len(rows) > 0 {
						x := float32(0)
						if next.column > 0 {
							for _, c := range columns[:3+2*next.column] {
								x += max(c.Width, c.MinWidth)
							}
						}
						table.Rows.Element.ScrollTo(x, 0)
						table.Rows.ScrollTo(max(0, next.row), style.Start)
					}
				}))
			}
			navButton(tr("Cell details")).Style(toolbarButton).Checked(details).Disabled(func() bool { return selected.Get().column < 0 }).OnClick(handler(func() { details.Set(!details.Peek()) }))
			ui.DynamicOn(selected.Get, func(pos tableComparePosition) {
				if pos.column < 0 {
					return
				}
				left, right := 1, 1
				a, b := report.Columns[pos.column].SourceHeader, report.Columns[pos.column].TargetHeader
				if pos.row >= 0 {
					row := rows[pos.row]
					left, right = row.SourceRow, row.TargetRow
					a, b = tableCompareCell(row.Source, pos.column), tableCompareCell(row.Target, pos.column)
				}
				address := func(n int) string {
					if n == 0 {
						return "—"
					}
					return tableCompareColumnLetters(pos.column+1) + strconv.Itoa(n)
				}
				ui.Text("A · " + address(left) + "   B · " + address(right)).Style(style.FontWeight(style.Bold))
				ui.Show(details.Get, func() {
					ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(108), style.MinWidth(0)).Children(func() {
						ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Gap(4), style.Padding(4, 8)).Children(func() {
							ui.Text("A · " + tableCompareTooltipText(a)).Selectable()
							ui.Text("B · " + tableCompareTooltipText(b)).Selectable()
						})
					})
				})
			})
		})
	})
	ui.DynamicOn(fileMode.Get, func(files bool) {
		if files {
			table = nil
			ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Start)).Children(func() {
				tableCompareOriginal("A", report.sourceFile)
				tableCompareOriginal("B", report.targetFile)
			})
			return
		}
		if len(rows) == 0 {
			ui.Text(tr("No rows to display.")).Style(style.TextColor(style.Palette.TextMuted))
			return
		}
		table = ui.Table(rows, func(row tableCompareRow) int { return row.Index }, columns, func(row tableCompareRow, column int) {
			tableCompareCellView(report, row, column, selected)
		}).HeaderCell(func(cell ui.Element, column int) { cell.Tooltip(columns[column].Title) }).Style(style.Width(style.Fill), style.Height(420), style.NoShrink(true))
	})
}

// Reuse the original parsed matrices, including ignored rows and pre-key order.
func tableCompareOriginal(side string, file *tableCompareTable) {
	ui.Column().Style(style.Basis(0), style.Grow(1), style.MinWidth(0), style.Gap(4)).Children(func() {
		ui.Text(side+" · "+file.Path).Tooltip(file.Path).Style(style.Width(style.Fill), style.FixedLineHeight(20), style.SingleLine(true), style.Ellipsis("…"))
		columns := []ui.TableColumn{{Title: "#", ID: "row", Width: 60}}
		width, minWidth := float32(160), float32(0)
		if file.MaxColumns <= 3 {
			width, minWidth = 0, 100
		}
		for col := range file.MaxColumns {
			name := tableCompareColumnLetters(col + 1)
			columns = append(columns, ui.TableColumn{Title: name, ID: name, Width: width, MinWidth: minWidth})
		}
		indices := make([]int, len(file.Rows))
		for i := range indices {
			indices[i] = i
		}
		ui.Table(indices, func(i int) int { return i }, columns, func(i, col int) {
			if col == 0 {
				ui.Text(strconv.Itoa(i + 1))
				return
			}
			v := tableCompareCell(file.Rows[i], col-1)
			ui.Text(v).Tooltip(tableCompareTooltipText(v)).Style(style.SingleLine(true), style.Ellipsis("…"))
		}).Label(side+" · "+file.Path).Style(style.Width(style.Fill), style.Height(420), style.NoShrink(true))
	})
}
