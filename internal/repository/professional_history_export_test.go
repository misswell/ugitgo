package repository

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestHistoryChangeInfoRequiresFullCommitHash(t *testing.T) {
	for _, hash := range []string{strings.Repeat("ab", 20), strings.Repeat("CD", 32)} {
		if !IsHistoryExportHash(hash) {
			t.Fatalf("rejected full object ID of length %d", len(hash))
		}
	}
	// No command builder is installed: a rejected revision must never run Git.
	s := &gitSession{}
	for _, hash := range []string{"", "HEAD", "--help", strings.Repeat("a", 8), "main..other", "a^{commit}",
		strings.Repeat("a", 39), strings.Repeat("0", 63), strings.Repeat("x", 40),
		"-" + strings.Repeat("1", 39), strings.Repeat("2", 40) + "\n"} {
		if output, err := s.HistoryChangeInfo(t.Context(), hash); err == nil || output != "" {
			t.Fatalf("accepted invalid revision %q", hash)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.HistoryChangeInfo(ctx, strings.Repeat("a", 40)); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled query returned %v", err)
	}
}

func TestHistoryChangeInfoMatchesGitShowIncludingMerge(t *testing.T) {
	dir, session := newHistoryEditingSession(t)
	reader := session.(HistoryChangeInfoSession)
	writeHistoryCommit(t, dir, "base.txt", "base\n", "Initial subject")
	runGit(t, dir, "checkout", "-b", "feature")
	writeHistoryCommit(t, dir, "guide file.txt", "guide\n", "Add guide")
	runGit(t, dir, "checkout", "main")
	writeHistoryCommit(t, dir, "base.txt", "updated\n", "Edit base\n\nSecond paragraph")
	runGit(t, dir, "merge", "--no-ff", "feature", "-m", "Merge guide")
	originalHead := gitOutput(t, dir, "rev-parse", "HEAD")
	for _, rev := range []string{"HEAD~2", "HEAD^1", "feature", "HEAD"} {
		hash := strings.TrimSpace(gitOutput(t, dir, "rev-parse", rev))
		want := gitOutput(t, dir, "show", "--no-color", "--no-ext-diff", "--name-status", "--format=medium", hash)
		got, err := reader.HistoryChangeInfo(t.Context(), hash)
		if err != nil || got != want {
			t.Fatalf("export at %s: %v\ngot %q\nwant %q", rev, err, got, want)
		}
	}
	if gitOutput(t, dir, "rev-parse", "HEAD") != originalHead || gitOutput(t, dir, "status", "--porcelain") != "" {
		t.Fatal("export changed HEAD or the worktree")
	}
}

func TestHistoryChangeInfoRejectsNonCommitsAndIgnoresDisplayConfig(t *testing.T) {
	dir, session := newHistoryEditingSession(t)
	reader := session.(HistoryChangeInfoSession)
	writeHistoryCommit(t, dir, "note.txt", "test\n", "First")
	runGit(t, dir, "tag", "-a", "v1", "-m", "Not a commit")
	for _, ref := range []string{"HEAD:note.txt", "HEAD^{tree}", "refs/tags/v1"} {
		hash := strings.TrimSpace(gitOutput(t, dir, "rev-parse", ref))
		if got, err := reader.HistoryChangeInfo(t.Context(), hash); err == nil || got != "" {
			t.Fatalf("exported non-commit %s", ref)
		}
	}
	hash := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD"))
	want := gitOutput(t, dir, "show", "--no-color", "--no-ext-diff", "--name-status", "--format=medium", hash)
	runGit(t, dir, "config", "log.showSignature", "true")
	runGit(t, dir, "config", "log.decorate", "full")
	runGit(t, dir, "config", "log.abbrevCommit", "true")
	runGit(t, dir, "config", "color.ui", "always")
	runGit(t, dir, "config", "diff.external", "missing-external-diff")
	if got, err := reader.HistoryChangeInfo(t.Context(), hash); err != nil || got != want {
		t.Fatalf("configured display leaked into export: %v, %q", err, got)
	}
}
