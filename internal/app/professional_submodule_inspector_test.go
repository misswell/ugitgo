package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/FleetingEcho/lazygitGo/internal/workspace"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalSubmoduleInspectorClickMenuAndEscape(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	h.tester.Resize(1024, 660)
	a.snapshot.Submodules = []repository.Submodule{{Name: "helper", Path: "modules/helper", URL: "https://example.test/helper.git"}}
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	clickProfessionalButton(t, h.tester, "Submodules")
	h.refresh()
	h.clickAndSettle(t, "modules/helper")
	if a.workspaceTab != sectionHistory || !a.submoduleDrawer() || a.selectedSubmodule != 0 {
		t.Fatal("opening the inspector changed the main page or selection")
	}
	panel, ok := h.tester.AccessByRole(ui.RoleDialog, "Edit submodule")
	if !ok || panel.Offscreen {
		t.Fatal("single click did not show the inspector")
	}
	if dir := os.Getenv("MYGO_SHOTS"); dir != "" {
		saveScreenshot(t, dir, "submodule-inspector", h.tester)
	}
	// This harness renders the workspace below the native title bar.
	if r := panel.UnclippedBounds; r.W != 600 || r.Y != 41 || r.Y+r.H != 660-professionalStatusBarHeight {
		t.Fatalf("inspector geometry at 1024x660: %+v", panel.UnclippedBounds)
	}
	for _, label := range []string{"Local path", "Branch"} {
		field, found := h.tester.AccessByRole(ui.RoleTextField, label)
		if !found || !field.ReadOnly {
			t.Fatalf("%s must be read-only: %+v", label, field)
		}
	}
	if !h.tester.HasText("Not available") {
		t.Fatal("unsupported inspection should not invent version data")
	}
	a.submoduleInspector.url.Set("draft-url")
	row, found := h.tester.AccessByRole(ui.RoleButton, "modules/helper")
	if !found || row.Offscreen {
		t.Fatal("the submodule row is not reachable while its inspector is open")
	}
	if row.Bounds.H != 32 || row.Bounds.Y != panel.Bounds.Y+30 || panel.Bounds.X < row.Bounds.X+row.Bounds.W {
		t.Fatalf("inspector overlaps the 32 DIP row: panel=%+v row=%+v", panel.Bounds, row.Bounds)
	}
	h.tester.Resize(720, 480)
	h.refresh()
	narrow, ok := h.tester.AccessByRole(ui.RoleDialog, "Edit submodule")
	row, found = h.tester.AccessByRole(ui.RoleButton, "modules/helper")
	if !ok || !found || narrow.Offscreen || narrow.Bounds.X < row.Bounds.X+row.Bounds.W ||
		narrow.Bounds.X+narrow.Bounds.W > 720 || narrow.Bounds.Y+narrow.Bounds.H != 480-professionalStatusBarHeight {
		t.Fatalf("narrow inspector hides the row or exceeds the window: panel=%+v row=%+v", narrow.Bounds, row.Bounds)
	}
	h.tester.Resize(1024, 660)
	h.refresh()
	row, found = h.tester.AccessByRole(ui.RoleButton, "modules/helper")
	if !found || row.Offscreen {
		t.Fatal("resizing lost the submodule row")
	}
	point := row.Bounds.Center()
	h.tester.PressButton(point, 0, 1)
	h.tester.ReleaseButton(point, 0)
	h.tester.PressButton(point, 0, 2)
	h.tester.ReleaseButton(point, 0)
	if a.submoduleInspector.url.Peek() != "draft-url" {
		t.Fatal("double-clicking the open row discarded its draft")
	}
	h.rightClick(t, "modules/helper")
	h.requireMenuLabels(t, "Initialize / update", "Edit URL", "Delete submodule")
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if _, ok := h.tester.AccessByRole(ui.RoleDialog, "Edit submodule"); !ok {
		t.Fatal("closing the row menu also closed the inspector")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if _, ok := h.tester.AccessByRole(ui.RoleDialog, "Edit submodule"); ok || a.workspaceTab != sectionHistory {
		t.Fatal("Escape did not close the inspector while preserving History")
	}
	h.clickAndSettle(t, "modules/helper")
	if err := h.tester.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if _, ok := h.tester.AccessByRole(ui.RoleDialog, "Edit submodule"); ok {
		t.Fatal("Cancel did not close the inspector")
	}
}

func TestProfessionalSubmoduleInspectorDeleteUsesConfirmation(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Submodules = []repository.Submodule{{Name: "helper", Path: "modules/helper", URL: "url"}}
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	clickProfessionalButton(t, h.tester, "Submodules")
	h.refresh()
	h.clickAndSettle(t, "modules/helper")
	if err := h.tester.Click("Delete submodule"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if a.confirm == nil || calls.has("delete-submodule:modules/helper") {
		t.Fatal("delete did not request confirmation before mutating the repository")
	}
	if a.confirm.message != "Delete submodule modules/helper?" {
		t.Fatalf("confirmation must identify the checkout path, got %q", a.confirm.message)
	}
	a.cancelConfirm()
	if a.actionBusy || calls.has("delete-submodule:modules/helper") {
		t.Fatal("cancelled delete modified the checkout")
	}
	a.confirmDeleteSubmodule(a.snapshot.Submodules[0])
	a.snapshot.Submodules[0].URL = "replacement"
	a.acceptConfirm()
	if a.actionBusy || calls.has("delete-submodule:modules/helper") {
		t.Fatal("delete acted on a replacement checkout")
	}
	if a.workspaceTab != sectionHistory {
		t.Fatal("delete confirmation changed the main page")
	}
}

func TestProfessionalSubmoduleInspectorOpenUsesCheckedLocation(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.snapshot.Root = t.TempDir()
	writeCodeTestFile(t, a.snapshot.Root, "modules/helper/.git", "gitdir: ../../.git/modules/helper")
	a.snapshot.Submodules = []repository.Submodule{{Name: "helper", Path: "modules/helper", URL: "url"}}
	var opened string
	a.openTab = func(path string, policy openPolicy) {
		if policy == openGitOnly {
			opened = path
		}
	}
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	clickProfessionalButton(t, h.tester, "Submodules")
	h.refresh()
	h.clickAndSettle(t, "modules/helper")
	if err := h.tester.Click("Open submodule"); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(a.snapshot.Root, "modules", "helper"); opened != want {
		t.Fatalf("opened %q, want %q", opened, want)
	}
}

func TestProfessionalSubmoduleInspectorSavesOnlySelectedURL(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Submodules = []repository.Submodule{{Name: "helper", Path: "modules/helper", URL: "old-url"}}
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	clickProfessionalButton(t, h.tester, "Submodules")
	h.refresh()
	h.clickAndSettle(t, "modules/helper")
	if err := h.tester.Click("Repository address"); err != nil {
		t.Fatal(err)
	}
	h.tester.Key(ui.Cmd, ui.KeyA)
	h.tester.Type("new-url")
	if a.submoduleInspector.url.Peek() != "new-url" {
		t.Fatalf("address edit did not reach the draft: %q", a.submoduleInspector.url.Peek())
	}
	if err := h.tester.Click("OK"); err != nil {
		t.Fatal(err)
	}
	h.waitForCall(t, calls, "submodule-url:modules/helper:new-url")
	if a.workspaceTab != sectionHistory {
		t.Fatal("saving the address changed the main page")
	}
}

func TestProfessionalSubmoduleInspectorRejectsStaleSnapshot(t *testing.T) {
	for _, change := range []string{"name", "url"} {
		t.Run(change, func(t *testing.T) {
			h, calls := menuTestAppWithCalls(t)
			a := h.app
			a.snapshot.Submodules = []repository.Submodule{{Name: "helper", Path: "modules/helper", URL: "old-url"}}
			a.setWorkspaceTab(sectionHistory)
			h.refresh()
			clickProfessionalButton(t, h.tester, "Submodules")
			h.refresh()
			h.clickAndSettle(t, "modules/helper")
			a.submoduleInspector.url.Set("new-url")
			h.refresh()
			if button, found := h.tester.AccessByRole(ui.RoleButton, "OK"); !found || button.Disabled {
				t.Fatal("the original target should accept a safe new address")
			}
			if change == "name" {
				a.snapshot.Submodules[0].Name = "replacement"
			} else {
				a.snapshot.Submodules[0].URL = "updated-elsewhere"
			}
			// Press without a redraw first: the handler itself must reject a
			// target that changed after the button was last laid out.
			if err := h.tester.Click("OK"); err != nil {
				t.Fatal(err)
			}
			h.refresh()
			if a.actionBusy {
				t.Fatal("a stale inspector started a write")
			}
			for _, call := range calls.all() {
				if strings.HasPrefix(call, "submodule-url:") {
					t.Fatal("a stale inspector wrote a URL")
				}
			}
			if a.submoduleInspector.open.Peek() || a.submoduleInspector.url.Peek() != "" || a.submoduleInspector.originalURL != "" {
				t.Fatal("the stale inspector did not close and clear its draft")
			}
		})
	}
}

func TestProfessionalSubmoduleInspectorSensitiveAddressGuard(t *testing.T) {
	for _, tc := range []struct {
		name, original, input string
		unchanged             bool
	}{
		{"redacted", "old-url", "https://[redacted]@example.test/repo", false},
		{"redacted-uppercase", "old-url", "https://[REDACTED]@example.test/repo", false},
		{"credential", "old-url", "https://user:dummy@example.test/repo", false},
		{"unchanged-redacted", "https://[redacted]@example.test/repo", "https://[redacted]@example.test/repo", true},
		{"unchanged-credential", "https://user:dummy@example.test/repo", "https://user:dummy@example.test/repo", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, calls := menuTestAppWithCalls(t)
			a := h.app
			a.snapshot.Submodules = []repository.Submodule{{Name: "helper", Path: "modules/helper", URL: tc.original}}
			a.setWorkspaceTab(sectionHistory)
			h.refresh()
			clickProfessionalButton(t, h.tester, "Submodules")
			h.refresh()
			h.clickAndSettle(t, "modules/helper")
			a.submoduleInspector.url.Set(tc.input)
			h.refresh()
			ok, found := h.tester.AccessByRole(ui.RoleButton, "OK")
			if !found || ok.Disabled == tc.unchanged {
				t.Fatal("address guard has the wrong enabled state")
			}
			label := "Cancel"
			if tc.unchanged {
				label = "OK"
			}
			if err := h.tester.Click(label); err != nil {
				t.Fatal(err)
			}
			h.refresh()
			if a.actionBusy || a.submoduleInspector.url.Peek() != "" || a.submoduleInspector.originalURL != "" {
				t.Fatal("closing retained the address or started a write")
			}
			for _, call := range calls.all() {
				if strings.HasPrefix(call, "submodule-url:") {
					t.Fatal("a sensitive or unchanged address was written")
				}
			}
		})
	}
}

type professionalEditableSubmoduleTestSession struct {
	fakeSession
	inspection repository.SubmoduleInspection
	edits      chan repository.SubmoduleEdit
	release    chan struct{}
}

var _ repository.HistorySession = (*professionalEditableSubmoduleTestSession)(nil)

func professionalSubmoduleInspectorBaseSession(t *testing.T, a *app) fakeSession {
	t.Helper()
	base, ok := a.session.(fakeSession)
	if !ok {
		t.Fatalf("expected the standard fake session, got %T", a.session)
	}
	base.snapshot = a.snapshot
	return base
}

func TestProfessionalSubmoduleInspectorEditNeedsKnownInitializedGitlink(t *testing.T) {
	a := newApp(fakeOpener{})
	a.snapshot.Root = "/repository"
	a.snapshot.Submodules = []repository.Submodule{{Name: "helper", Path: "modules/helper", URL: "old-url"}}
	session := &professionalEditableSubmoduleTestSession{}
	a.session = session
	state := &a.submoduleInspector
	state.open, state.root, state.path, state.name, state.originalURL, state.session = ui.NewSignal(true), a.snapshot.Root, "modules/helper", "helper", "old-url", session
	state.loaded = true
	state.inspection = repository.SubmoduleInspection{Initialized: true, SyncKnown: true}
	if !a.professionalSubmoduleInspectorCanEdit(state) {
		t.Fatal("an initialized, known gitlink with edit support should be editable")
	}
	remote, err := workspace.Parse("ssh://server/repository")
	if err != nil {
		t.Fatal(err)
	}
	a.location = remote
	if a.professionalSubmoduleInspectorCanEdit(state) {
		t.Fatal("a remote session must not enable path and branch editing")
	}
	a.location = workspace.Location{}
	state.inspection.SyncKnown = false
	if a.professionalSubmoduleInspectorCanEdit(state) {
		t.Fatal("an unknown gitlink must not be editable")
	}
	state.inspection.SyncKnown, state.inspection.Initialized = true, false
	if a.professionalSubmoduleInspectorCanEdit(state) {
		t.Fatal("an uninitialized submodule must not be editable")
	}
	state.inspection.Initialized = true
	a.snapshot.Submodules[0].Name = "replacement"
	if a.professionalSubmoduleInspectorCanEdit(state) {
		t.Fatal("a stale submodule must not be editable")
	}
}

func (s *professionalEditableSubmoduleTestSession) InspectSubmodule(context.Context, string) (repository.SubmoduleInspection, error) {
	return s.inspection, nil
}

func (s *professionalEditableSubmoduleTestSession) EditSubmodule(ctx context.Context, edit repository.SubmoduleEdit) error {
	s.edits <- edit
	select {
	case <-s.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestProfessionalSubmoduleInspectorEditableSaveAndCancel(t *testing.T) {
	for _, save := range []bool{false, true} {
		name := "cancel"
		if save {
			name = "save"
		}
		t.Run(name, func(t *testing.T) {
			h := menuTestApp(t)
			a := h.app
			a.snapshot.Submodules = []repository.Submodule{{Name: "helper", Path: "modules/helper", URL: "old-url"}}
			session := &professionalEditableSubmoduleTestSession{fakeSession: professionalSubmoduleInspectorBaseSession(t, a), inspection: repository.SubmoduleInspection{Branch: "main", Initialized: true, SyncKnown: true, InSync: true}, edits: make(chan repository.SubmoduleEdit, 2), release: make(chan struct{})}
			t.Cleanup(func() { close(session.release) })
			a.session = session
			a.setWorkspaceTab(sectionHistory)
			h.refresh()
			clickProfessionalButton(t, h.tester, "Submodules")
			h.refresh()
			h.clickAndSettle(t, "modules/helper")
			h.waitFor(t, "submodule inspection", func() bool { return a.submoduleInspector.loaded })
			for _, label := range []string{"Local path", "Branch"} {
				field, found := h.tester.AccessByRole(ui.RoleTextField, label)
				if !found || field.ReadOnly {
					t.Fatalf("%s should be editable after inspection", label)
				}
			}
			a.submoduleInspector.url.Set("https://[redacted]@example.test/repo")
			a.submoduleInspector.pathDraft.Set("modules/renamed")
			h.refresh()
			if button, found := h.tester.AccessByRole(ui.RoleButton, "OK"); !found || !button.Disabled {
				t.Fatal("editing a path must not permit a redacted URL to be written")
			}
			for _, field := range [][2]string{{"Repository address", "new-url"}, {"Local path", "modules/renamed"}, {"Branch", "topic/demo"}} {
				if err := h.tester.Click(field[0]); err != nil {
					t.Fatal(err)
				}
				h.tester.Key(ui.Cmd, ui.KeyA)
				h.tester.Type(field[1])
			}
			label := "Cancel"
			if save {
				label = "OK"
			}
			if err := h.tester.Click(label); err != nil {
				t.Fatal(err)
			}
			if !save {
				h.refresh()
				if a.actionBusy || len(session.edits) != 0 || a.submoduleInspector.url.Peek() != "" || a.submoduleInspector.pathDraft.Peek() != "" || a.submoduleInspector.branch.Peek() != "" {
					t.Fatal("cancel wrote or retained the draft")
				}
				return
			}
			select {
			case edit := <-session.edits:
				if edit.Path != "modules/helper" || edit.URL != "old-url" || edit.Branch != "main" || edit.NewPath != "modules/renamed" || edit.NewURL != "new-url" || edit.NewBranch != "topic/demo" {
					t.Fatalf("unexpected edit payload: %+v", edit)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("editable save did not reach the backend")
			}
			h.refresh()
			if ok, found := h.tester.AccessByRole(ui.RoleButton, "OK"); found && !ok.Disabled {
				t.Fatal("save remained enabled while the edit was running")
			}
			if len(session.edits) != 0 || a.workspaceTab != sectionHistory {
				t.Fatal("save was duplicated or changed the main page")
			}
			session.release <- struct{}{}
			h.waitFor(t, "submodule edit completion", func() bool { return !a.actionBusy })
			if a.submoduleInspector.open.Peek() || a.submoduleInspector.url.Peek() != "" || a.submoduleInspector.originalURL != "" {
				t.Fatal("completed edit did not close and clear the inspector")
			}
		})
	}
}

func TestProfessionalSubmoduleInspectorUnknownGitlinkKeepsURLFallback(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Submodules = []repository.Submodule{{Name: "helper", Path: "modules/helper", URL: "old-url"}}
	session := &professionalEditableSubmoduleTestSession{fakeSession: professionalSubmoduleInspectorBaseSession(t, a), inspection: repository.SubmoduleInspection{Initialized: true}, edits: make(chan repository.SubmoduleEdit, 1), release: make(chan struct{})}
	t.Cleanup(func() { close(session.release) })
	a.session = session
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	clickProfessionalButton(t, h.tester, "Submodules")
	h.refresh()
	h.clickAndSettle(t, "modules/helper")
	h.waitFor(t, "submodule inspection", func() bool { return a.submoduleInspector.loaded })
	for _, label := range []string{"Local path", "Branch"} {
		field, found := h.tester.AccessByRole(ui.RoleTextField, label)
		if !found || !field.ReadOnly {
			t.Fatalf("%s must stay read-only when the gitlink is unknown", label)
		}
	}
	if err := h.tester.Click("Repository address"); err != nil {
		t.Fatal(err)
	}
	h.tester.Key(ui.Cmd, ui.KeyA)
	h.tester.Type("new-url")
	if err := h.tester.Click("OK"); err != nil {
		t.Fatal(err)
	}
	h.waitForCall(t, calls, "submodule-url:modules/helper:new-url")
	if len(session.edits) != 0 {
		t.Fatal("an unknown gitlink should use the URL-only fallback")
	}
}

func TestProfessionalSubmoduleInspectorEditableDoesNotResubmitRedactedURL(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.snapshot.Submodules = []repository.Submodule{{Name: "helper", Path: "modules/helper", URL: "https://[redacted]@example.test/repo"}}
	session := &professionalEditableSubmoduleTestSession{fakeSession: professionalSubmoduleInspectorBaseSession(t, a), inspection: repository.SubmoduleInspection{Branch: "main", Initialized: true, SyncKnown: true}, edits: make(chan repository.SubmoduleEdit, 1), release: make(chan struct{})}
	t.Cleanup(func() { close(session.release) })
	a.session = session
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	clickProfessionalButton(t, h.tester, "Submodules")
	h.refresh()
	h.clickAndSettle(t, "modules/helper")
	h.waitFor(t, "submodule inspection", func() bool { return a.submoduleInspector.loaded })
	a.submoduleInspector.pathDraft.Set("modules/renamed")
	h.refresh()
	if button, found := h.tester.AccessByRole(ui.RoleButton, "OK"); !found || !button.Disabled || len(session.edits) != 0 {
		t.Fatal("a path edit must not submit the unchanged redacted address")
	}
	if err := h.tester.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if a.submoduleInspector.url.Peek() != "" || a.submoduleInspector.originalURL != "" {
		t.Fatal("closing retained the redacted address")
	}
}

func TestProfessionalSubmoduleInspectorEditableRejectsChangedSnapshot(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.snapshot.Submodules = []repository.Submodule{{Name: "helper", Path: "modules/helper", URL: "old-url"}}
	session := &professionalEditableSubmoduleTestSession{fakeSession: professionalSubmoduleInspectorBaseSession(t, a), inspection: repository.SubmoduleInspection{Branch: "main", Initialized: true, SyncKnown: true}, edits: make(chan repository.SubmoduleEdit, 2), release: make(chan struct{})}
	t.Cleanup(func() { close(session.release) })
	a.session = session
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	clickProfessionalButton(t, h.tester, "Submodules")
	h.refresh()
	h.clickAndSettle(t, "modules/helper")
	h.waitFor(t, "submodule inspection", func() bool { return a.submoduleInspector.loaded })
	a.submoduleInspector.pathDraft.Set("modules/renamed")
	h.refresh()
	if button, found := h.tester.AccessByRole(ui.RoleButton, "OK"); !found || button.Disabled {
		t.Fatal("the original submodule should allow a safe path edit")
	}
	a.snapshot.Submodules[0].URL = "updated-elsewhere"
	if err := h.tester.Click("OK"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if a.actionBusy || len(session.edits) != 0 || a.submoduleInspector.open.Peek() {
		t.Fatal("a changed snapshot was submitted or left open")
	}
}

type professionalSubmoduleInspectorRequest struct {
	path  string
	ctx   context.Context
	reply chan repository.SubmoduleInspection
}

type professionalSubmoduleInspectorTestSession struct {
	fakeSession
	requests chan professionalSubmoduleInspectorRequest
	stop     chan struct{}
}

var _ repository.HistorySession = (*professionalSubmoduleInspectorTestSession)(nil)

func (s *professionalSubmoduleInspectorTestSession) InspectSubmodule(ctx context.Context, path string) (repository.SubmoduleInspection, error) {
	request := professionalSubmoduleInspectorRequest{path: path, ctx: ctx, reply: make(chan repository.SubmoduleInspection, 1)}
	s.requests <- request
	select {
	case result := <-request.reply:
		return result, nil
	case <-s.stop:
		return repository.SubmoduleInspection{}, context.Canceled
	}
}

func TestProfessionalSubmoduleInspectorDiscardsLateResults(t *testing.T) {
	a := newApp(fakeOpener{})
	a.snapshot.Root = "/repository"
	a.snapshot.Submodules = []repository.Submodule{{Path: "a", URL: "url-a"}, {Path: "b", URL: "url-b"}}
	session := &professionalSubmoduleInspectorTestSession{fakeSession: fakeSession{snapshot: a.snapshot}, requests: make(chan professionalSubmoduleInspectorRequest, 2), stop: make(chan struct{})}
	t.Cleanup(func() { close(session.stop) })
	a.session = session
	publications := make(chan func() bool, 2)
	a.updateChanged = func(fn func() bool) { publications <- fn }
	request := func() professionalSubmoduleInspectorRequest {
		t.Helper()
		select {
		case r := <-session.requests:
			return r
		case <-time.After(10 * time.Second):
			t.Fatal("inspection did not start")
			return professionalSubmoduleInspectorRequest{}
		}
	}
	publication := func() bool {
		t.Helper()
		select {
		case fn := <-publications:
			return fn()
		case <-time.After(10 * time.Second):
			t.Fatal("inspection result was not published")
			return false
		}
	}
	first, second := ui.NewSignal(false), ui.NewSignal(false)
	a.openProfessionalSubmoduleInspector(a.snapshot.Submodules[0], first)
	one := request()
	a.openProfessionalSubmoduleInspector(a.snapshot.Submodules[1], second)
	two := request()
	if one.path != "a" || two.path != "b" || one.ctx.Err() == nil || first.Peek() || !second.Peek() {
		t.Fatal("switching rows did not cancel and replace the first request")
	}
	one.reply <- repository.SubmoduleInspection{Branch: "stale", Hash: "old"}
	if publication() || a.submoduleInspector.loaded {
		t.Fatal("an obsolete result updated the new inspector")
	}
	two.reply <- repository.SubmoduleInspection{Branch: "main", Hash: "new", Initialized: true, SyncKnown: true, InSync: true}
	if !publication() || !a.submoduleInspector.loaded || a.submoduleInspector.branch.Peek() != "main" || a.submoduleInspector.inspection.Hash != "new" {
		t.Fatal("the current inspection was not applied")
	}
	a.closeProfessionalSubmoduleInspector()
	if second.Peek() || two.ctx.Err() == nil {
		t.Fatal("closing the inspector did not cancel its request")
	}
}
