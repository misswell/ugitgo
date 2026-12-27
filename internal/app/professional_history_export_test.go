package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type historyExportTestSession struct {
	fakeSession
	read func(string) (string, error)
}

func (s historyExportTestSession) HistoryChangeInfo(_ context.Context, hash string) (string, error) {
	s.calls.record("change-info:" + hash)
	return s.read(hash)
}

func historyExportFixture(t *testing.T, dialog *saveDialog) (*harness, *callRecorder, string) {
	t.Helper()
	h, calls := historyHarness(t)
	a := h.app
	h.waitFor(t, "history rows", func() bool { return !a.historyFilter.loading && len(a.visibleCommits()) >= 2 })
	a.session = historyExportTestSession{a.session.(fakeSession), func(hash string) (string, error) {
		return "commit " + hash + "\nMerge: a123456 b123456\n\n    Merge guide\n", nil
	}}
	commits := slices.Clone(a.visibleCommits())
	hash := strings.Repeat("af", 20)
	commits[1].Hash = hash
	commits[1].ShortHash = hash[:8]
	commits[1].Parents = []string{strings.Repeat("a", 40), strings.Repeat("b", 40)}
	if a.historyFilter.narrows() {
		a.historyFilter.matches = commits
	} else {
		a.snapshot.Commits = commits
	}
	dialog.done = make(chan struct{})
	stubSaveDialog(t, dialog)
	return h, calls, hash
}

func TestProfessionalHistoryCancelExportSkipsQuery(t *testing.T) {
	dialog := &saveDialog{}
	h, calls, hash := historyExportFixture(t, dialog)
	h.rightClick(t, "Initial commit")
	h.requireMenuLabels(t, "Export change information…", "Export as mailbox patch")
	h.chooseMenuItem(t, "Export change information…")
	select {
	case <-dialog.done:
	case <-time.After(5 * time.Second):
		t.Fatal("merge commit did not open the save dialog")
	}
	if got := filepath.Base(dialog.opts.DefaultPath); got != hash+".txt" {
		t.Fatalf("suggested filename %q", got)
	}
	if len(dialog.opts.Filters) != 1 || !slices.Equal(dialog.opts.Filters[0].Extensions, []string{"txt"}) {
		t.Fatalf("unexpected save filters: %v", dialog.opts.Filters)
	}
	if calls.has("change-info:" + hash) {
		t.Fatal("canceling the dialog read the commit")
	}
}

func TestProfessionalHistoryExportMergeAndFeedback(t *testing.T) {
	dialog := &saveDialog{path: filepath.Join(t.TempDir(), "change.txt")}
	h, calls, hash := historyExportFixture(t, dialog)
	h.app.exportHistoryChangeInfo(hash)
	toast := waitForHistoryExportToast(t, h, "Saved change information")
	if toast.kind != "success" || toast.description != dialog.path || toast.onAction == nil {
		t.Fatal("success must identify the saved file and offer to reveal it")
	}
	got, err := os.ReadFile(dialog.path)
	want := "commit " + hash + "\nMerge: a123456 b123456\n\n    Merge guide\n"
	if err != nil || string(got) != want || !calls.has("change-info:"+hash) {
		t.Fatalf("wrong commit or modified export: %q, %v", got, err)
	}
}

func waitForHistoryExportToast(t *testing.T, h *harness, title string) appToast {
	t.Helper()
	// Read notifications before the next frame consumes them.
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		for _, toast := range h.app.pendingToasts {
			if toast.title == title {
				return toast
			}
		}
		h.updates.waitForUpdate(t)
	}
	t.Fatalf("missing export notification %q", title)
	return appToast{}
}

func TestProfessionalHistoryExportFailuresPreserveTarget(t *testing.T) {
	for _, which := range []string{"dialog", "query", "destination", "read-only"} {
		t.Run(which, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "keep.txt")
			if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
				t.Fatal(err)
			}
			dialog := &saveDialog{path: path}
			switch which {
			case "dialog":
				dialog.err = errors.New("save dialog failed")
			case "destination":
				dialog.path = filepath.Dir(path)
			case "read-only":
				if err := os.Chmod(path, 0400); err != nil {
					t.Skipf("read-only mode unavailable: %v", err)
				}
				t.Cleanup(func() { _ = os.Chmod(path, 0600) })
			}
			h, calls, hash := historyExportFixture(t, dialog)
			if which == "query" {
				s := h.app.session.(historyExportTestSession)
				s.read = func(string) (string, error) { return "partial", errors.New("Git failed") }
				h.app.session = s
			}
			h.app.exportHistoryChangeInfo(hash)
			toast := waitForHistoryExportToast(t, h, "Could not export change information")
			if toast.kind != "error" || toast.description == "" || calls.has("change-info:"+hash) != (which == "query") {
				t.Fatalf("unexpected failure handling for %s", which)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != "keep" {
				t.Fatalf("failure changed target: %q, %v", got, err)
			}
		})
	}
}

func TestProfessionalHistoryExportRejectsChangedTargetAndCancellation(t *testing.T) {
	for _, which := range []string{"appeared", "replaced", "canceled", "symlink"} {
		t.Run(which, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "target.txt")
			protected := filepath.Join(dir, "kept.txt")
			if err := os.WriteFile(protected, []byte("keep"), 0600); err != nil {
				t.Fatal(err)
			}
			switch which {
			case "replaced":
				if err := os.WriteFile(target, []byte("initial"), 0600); err != nil {
					t.Fatal(err)
				}
			case "symlink":
				if err := os.Symlink(protected, target); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			hash := strings.Repeat("b", 64)
			calls := &callRecorder{}
			reader := historyExportTestSession{fakeSession{calls: calls}, func(string) (string, error) {
				if which == "canceled" {
					cancel()
				} else if which != "symlink" {
					if err := os.WriteFile(target, []byte("other writer"), 0600); err != nil {
						t.Fatal(err)
					}
				}
				return "commit " + hash + "\n", nil
			}}
			err := saveHistoryChangeInfo(ctx, reader, hash, target)
			if err == nil {
				t.Fatal("unsafe export succeeded")
			}
			switch which {
			case "canceled":
				if _, statErr := os.Stat(target); !errors.Is(err, context.Canceled) || !os.IsNotExist(statErr) {
					t.Fatal("canceled query created a file")
				}
			case "symlink":
				if got, _ := os.ReadFile(protected); string(got) != "keep" || calls.has("change-info:"+hash) {
					t.Fatal("followed a symlink or started a query for it")
				}
			default:
				if got, _ := os.ReadFile(target); !errors.Is(err, errLocalFileModified) || string(got) != "other writer" {
					t.Fatalf("unexpected overwrite: %q, %v", got, err)
				}
			}
			if files, _ := filepath.Glob(filepath.Join(dir, ".history-export-*.tmp")); len(files) != 0 {
				t.Fatal("temporary export left behind")
			}
		})
	}
}
