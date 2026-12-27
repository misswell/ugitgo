package app

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSettingsSwitchKeepsLongLabelBesideControl(t *testing.T) {
	label := strings.Repeat("Long setting label ", 12)
	var value *ui.Signal[bool]
	tt := ui.NewTester(func() {
		newUI()
		value = ui.NewSignal(false)
		ui.Column().Style(s.Width(220)).Children(func() { settingsSwitch(label, "", value) })
	}, 220, 160)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	switchNode, ok := tt.AccessByRole(ui.RoleSwitch, label)
	if !ok {
		t.Fatal("switch missing")
	}
	var text ui.AccessInfo
	found := false
	for _, node := range tt.AccessAll() {
		if node.Name == label && node.Role != ui.RoleSwitch && node.Bounds.X >= switchNode.Bounds.X+switchNode.Bounds.W {
			text, found = node, true
			break
		}
	}
	if !found {
		t.Fatalf("label missing beside switch: %+v", tt.AccessAll())
	}
	if text.Bounds.Y >= switchNode.Bounds.Y+switchNode.Bounds.H || text.Bounds.X+text.Bounds.W > 221 || text.Description != label {
		t.Fatalf("label is not on the switch row, constrained, and discoverable: switch=%+v label=%+v", switchNode.Bounds, text)
	}
	tt.ClickAt(ui.Point{X: text.Bounds.X + text.Bounds.W/2, Y: text.Bounds.Y + text.Bounds.H/2})
	tt.Frame()
	if !value.Peek() {
		t.Fatal("clicking the label did not toggle the switch")
	}
}
