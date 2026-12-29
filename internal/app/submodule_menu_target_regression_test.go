package app

import (
	"context"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

type submoduleMenuTargetSession struct{ fakeSession }

func (s submoduleMenuTargetSession) UpdateSubmodule(_ context.Context, path string) error {
	s.calls.record("update-submodule:" + path)
	return nil
}

func (s submoduleMenuTargetSession) DeleteSubmodule(_ context.Context, path string) error {
	s.calls.record("delete-submodule:" + path)
	return nil
}

func submoduleMenuTargetTestApp(t *testing.T) (*harness, *callRecorder) {
	t.Helper()
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Submodules = []repository.Submodule{
		{Name: "alpha", Path: "modules/a", URL: "old-a"},
		{Name: "beta", Path: "modules/b", URL: "old-b"},
		{Name: "gamma", Path: "modules/c", URL: "old-c"},
	}
	a.snapshotSeq++
	a.session = submoduleMenuTargetSession{fakeSession: fakeSession{snapshot: a.snapshot, calls: calls}}
	h.refresh()
	clickProfessionalButton(t, h.tester, "Submodules")
	h.refresh()
	return h, calls
}

func TestSubmoduleMenuActionsKeepTheirPathAfterRefresh(t *testing.T) {
	for _, action := range []struct {
		item, confirm, call string
		edit                bool
	}{
		{"Initialize / update", "Continue", "update-submodule:modules/b", false},
		{"Update recursively", "", "update-submodules:modules/b:recursive=true:remote=false", false},
		{"Update to remote tracking branch", "", "update-submodules:modules/b:recursive=false:remote=true", false},
		{"Sync URL from .gitmodules", "", "sync-submodules:modules/b", false},
		{"Edit URL", "", "", true},
		{"Deinitialize", "Deinitialize", "submodule-deinit:modules/b", false},
		{"Update all recursively", "", "update-submodules::recursive=true:remote=false", false},
		{"Sync all submodule URLs", "", "sync-submodules:", false},
		{"Deinitialize all submodules", "Deinitialize", "submodule-deinit:", false},
		{"Delete submodule", "Delete", "delete-submodule:modules/b", false},
	} {
		for _, removed := range []bool{false, true} {
			name := action.item + "/reordered"
			if removed {
				name = action.item + "/removed"
			}
			t.Run(name, func(t *testing.T) {
				h, calls := submoduleMenuTargetTestApp(t)
				a := h.app
				h.rightClick(t, "modules/b")
				before := len(calls.all())
				subs := a.snapshot.Submodules
				if removed {
					a.snapshot.Submodules = []repository.Submodule{subs[0], subs[2]}
				} else {
					updated := subs[1]
					updated.URL = "new-b"
					a.snapshot.Submodules = []repository.Submodule{updated, subs[0], subs[2]}
				}
				a.snapshotSeq++
				h.chooseMenuItem(t, action.item)
				if removed {
					if a.confirm != nil || a.showSubmoduleEdit || a.actionBusy {
						t.Fatal("a removed target started an action on a different row")
					}
					for _, call := range calls.all()[before:] {
						if strings.HasPrefix(call, "update-submodule") || strings.HasPrefix(call, "sync-submodules:") ||
							strings.HasPrefix(call, "submodule-deinit:") || strings.HasPrefix(call, "delete-submodule:") {
							t.Fatalf("a removed target caused %q", call)
						}
					}
					return
				}
				if action.edit {
					if !a.showSubmoduleEdit || a.submoduleEditPath != "modules/b" || a.submoduleEditURL != "new-b" {
						t.Fatal("edit form did not use the current data for the clicked path")
					}
					return
				}
				if action.confirm != "" {
					if a.confirm == nil {
						t.Fatal("the existing confirmation was skipped")
					}
					if action.item == "Initialize / update" && a.confirm.message != "modules/b" {
						t.Fatalf("update confirmation targets %q", a.confirm.message)
					}
					h.clickButton(t, action.confirm)
				}
				h.waitForCall(t, calls, action.call)
			})
		}
	}
}

func TestSubmoduleMenuRejectsAnotherRepository(t *testing.T) {
	h, calls := submoduleMenuTargetTestApp(t)
	h.rightClick(t, "modules/b")
	h.app.generation++
	h.chooseMenuItem(t, "Initialize / update")
	if h.app.confirm != nil || h.app.actionBusy || calls.has("update-submodule:modules/b") {
		t.Fatal("a menu from the previous repository remained actionable")
	}
}
