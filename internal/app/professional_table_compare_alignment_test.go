package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTableCompareLongCellsAndHeaders(t *testing.T) {
	previous := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = previous })
	value := strings.Repeat("long cell value ", 20)
	report := &tableCompareReport{
		Columns:    []tableCompareColumn{{Index: 0, SourceHeader: strings.Repeat("long header ", 12), TargetHeader: "target"}},
		MaxColumns: 1,
		Rows:       []tableCompareRow{{Index: 1, SourceRow: 1, TargetRow: 1, Status: tableCompareChanged, Source: []string{value}, Target: []string{"other"}, Changed: []bool{true}}},
		Summary:    tableCompareSummary{Rows: 1, Changed: 1},
	}
	columns := tableCompareTableColumns(report)
	if columns[0].Width < 100 || columns[1].Width < 100 || columns[2].Width < 130 {
		t.Fatalf("metadata columns too narrow: %+v", columns[:3])
	}
	tt := ui.NewTester(func() { newUI(); (&tableComparePageState{}).resultView(report, true) }, 1100, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	header, ok := tt.AccessByRole(ui.RoleColumnHeader, columns[3].Title)
	if !ok || header.Description != columns[3].Title {
		t.Fatalf("full header tooltip missing: %+v", header)
	}
	var found bool
	for _, node := range tt.AccessAll() {
		if node.Name == value {
			found = true
			if node.Description != value || node.UnclippedBounds.W > columns[3].Width-19 {
				t.Errorf("long cell is not constrained or lacks tooltip: %+v", node)
			}
		}
	}
	if !found {
		t.Fatal("long cell missing")
	}
}
