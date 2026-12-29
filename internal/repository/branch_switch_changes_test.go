package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func branchSwitchFixture(t *testing.T) (string, *gitSession) {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "--initial-branch=main")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "user.email", "test@example.com")
	branchSwitchWrite(t, dir, "shared.txt", "base\n")
	branchSwitchWrite(t, dir, "side.txt", "base side\n")
	branchSwitchWrite(t, dir, ".gitignore", "ignored.log\n")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "base")
	runGit(t, dir, "checkout", "-b", "target")
	branchSwitchWrite(t, dir, "shared.txt", "target\n")
	branchSwitchWrite(t, dir, "new.txt", "target new\n")
	branchSwitchWrite(t, dir, "ignored.log", "target ignored\n")
	runGit(t, dir, "add", "shared.txt", "new.txt")
	runGit(t, dir, "add", "-f", "ignored.log")
	runGit(t, dir, "commit", "-m", "target")
	runGit(t, dir, "checkout", "main")
	opened, err := openFullRepositorySessionForTest((Opener{}).Open(context.Background(), dir))
	if err != nil {
		t.Fatal(err)
	}
	s, ok := opened.(*gitSession)
	if !ok {
		t.Fatalf("unexpected session %T", opened)
	}
	t.Cleanup(func() { _ = s.Close() })
	return dir, s
}

func branchSwitchWrite(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func branchSwitchRead(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func branchSwitchBlocked(t *testing.T, s *gitSession) BranchSwitchBlock {
	t.Helper()
	err := s.TrySwitchBranch(context.Background(), "target")
	var block *BranchSwitchBlock
	if !errors.As(err, &block) {
		t.Fatalf("expected branch switch block, got %v", err)
	}
	if block.Source != "main" || block.Target != "target" || block.Head == "" || block.TargetHead == "" || block.State == "" {
		t.Fatalf("incomplete plan: %+v", block)
	}
	return *block
}

func TestBranchSwitchSafeCheckoutAndBlock(t *testing.T) {
	dir, s := branchSwitchFixture(t)
	branchSwitchWrite(t, dir, "side.txt", "unrelated local\n")
	if err := s.TrySwitchBranch(context.Background(), "target"); err != nil {
		t.Fatal(err)
	}
	if got := branchSwitchRead(t, dir, "side.txt"); got != "unrelated local\n" {
		t.Fatalf("unrelated change lost: %q", got)
	}
	if got := strings.TrimSpace(gitOutput(t, dir, "branch", "--show-current")); got != "target" {
		t.Fatal(got)
	}
	if got := strings.TrimSpace(gitOutput(t, dir, "stash", "list")); got != "" {
		t.Fatalf("safe checkout created stash: %s", got)
	}
}

func TestBranchSwitchStashAndDiscardKeepExistingStash(t *testing.T) {
	for _, choice := range []BranchSwitchChoice{BranchSwitchStash, BranchSwitchDiscard} {
		t.Run(map[BranchSwitchChoice]string{BranchSwitchStash: "stash", BranchSwitchDiscard: "discard"}[choice], func(t *testing.T) {
			dir, s := branchSwitchFixture(t)
			branchSwitchWrite(t, dir, "side.txt", "old stash\n")
			runGit(t, dir, "stash", "push", "-m", "previous")
			old := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "refs/stash"))
			branchSwitchWrite(t, dir, "shared.txt", "local\n")
			branchSwitchWrite(t, dir, "untracked.txt", "untracked local\n")
			block := branchSwitchBlocked(t, s)
			if err := s.ResolveBranchSwitch(context.Background(), block, choice); err != nil {
				t.Fatal(err)
			}
			if got := branchSwitchRead(t, dir, "shared.txt"); got != "target\n" {
				t.Fatalf("target file: %q", got)
			}
			if _, err := os.Stat(filepath.Join(dir, "untracked.txt")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("untracked still in worktree: %v", err)
			}
			stashes := gitOutput(t, dir, "stash", "list", "--format=%H")
			if choice == BranchSwitchStash {
				message := gitOutput(t, dir, "stash", "list", "--format=%gs")
				if !strings.Contains(message, "ugitgo switch to target") || strings.Contains(message, "lazygitGo branch switch") {
					t.Fatalf("unexpected stash description: %s", message)
				}
			}
			if !strings.Contains(stashes, old) {
				t.Fatalf("existing stash lost: %s", stashes)
			}
			count := len(strings.Fields(stashes))
			if choice == BranchSwitchStash && count != 2 || choice == BranchSwitchDiscard && count != 1 {
				t.Fatalf("wrong stash count: %s", stashes)
			}
		})
	}
}

func TestBranchSwitchCarryConflictRetainsBackup(t *testing.T) {
	dir, s := branchSwitchFixture(t)
	branchSwitchWrite(t, dir, "shared.txt", "local\n")
	block := branchSwitchBlocked(t, s)
	err := s.ResolveBranchSwitch(context.Background(), block, BranchSwitchCarry)
	if !errors.Is(err, ErrBranchSwitchConflicts) {
		t.Fatalf("expected conflict: %v", err)
	}
	if strings.TrimSpace(gitOutput(t, dir, "ls-files", "-u")) == "" {
		t.Fatal("conflict has no unmerged index entries")
	}
	if strings.TrimSpace(gitOutput(t, dir, "stash", "list")) == "" {
		t.Fatal("conflict lost the backup stash")
	}
	if !strings.Contains(branchSwitchRead(t, dir, "shared.txt"), "<<<<<<<") {
		t.Fatal("conflict markers missing")
	}
}

func TestBranchSwitchCarryRestoresStagingAndUntracked(t *testing.T) {
	dir, s := branchSwitchFixture(t)
	// Checkout is blocked by this untracked collision; the staged change is
	// on an unrelated path and must retain its staged/unstaged distinction.
	branchSwitchWrite(t, dir, "new.txt", "local untracked\n")
	branchSwitchWrite(t, dir, "side.txt", "staged\n")
	runGit(t, dir, "add", "side.txt")
	branchSwitchWrite(t, dir, "side.txt", "staged and unstaged\n")
	block := branchSwitchBlocked(t, s)
	err := s.ResolveBranchSwitch(context.Background(), block, BranchSwitchCarry)
	// The target owns new.txt, so restoring that untracked file cannot succeed.
	var recovery *BranchSwitchRecovery
	if !errors.As(err, &recovery) || !recovery.Untracked || recovery.Backup == "" || errors.Is(err, ErrBranchSwitchConflicts) {
		t.Fatalf("missing recovery for untracked file collision: %v", err)
	}
	if got := gitOutput(t, dir, "show", recovery.Backup+"^3:new.txt"); got != "local untracked\n" {
		t.Fatalf("lost local untracked file: %q", got)
	}
	if got := branchSwitchRead(t, dir, "new.txt"); got != "target new\n" {
		t.Fatalf("overwrote target content: %q", got)
	}
	index, err := s.LocateStash(context.Background(), recovery.Backup)
	if err != nil {
		t.Fatal(err)
	}
	savedFiles, err := s.StashFiles(context.Background(), index)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, file := range savedFiles {
		if file.Path == "new.txt" {
			patch, err := s.StashFilePatch(context.Background(), index, file)
			if err != nil || !strings.Contains(patch, "+local untracked") {
				t.Fatalf("unable to review untracked file in backup: %v %q", err, patch)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("saved work did not include the colliding file")
	}
	if got := gitOutput(t, dir, "show", ":side.txt"); got != "staged\n" {
		t.Fatalf("staged content not restored: %q", got)
	}
}

func TestBranchSwitchRejectsStaleCancelledAndActiveConflict(t *testing.T) {
	dir, s := branchSwitchFixture(t)
	branchSwitchWrite(t, dir, "shared.txt", "local\n")
	block := branchSwitchBlocked(t, s)
	branchSwitchWrite(t, dir, "shared.txt", "changed again\n")
	if err := s.ResolveBranchSwitch(context.Background(), block, BranchSwitchDiscard); !errors.Is(err, ErrOperationChanged) {
		t.Fatalf("stale plan: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.ResolveBranchSwitch(ctx, block, BranchSwitchStash); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	if err := s.ResolveBranchSwitch(context.Background(), block, BranchSwitchChoice(99)); err == nil {
		t.Fatal("invalid choice accepted")
	}
	if got := branchSwitchRead(t, dir, "shared.txt"); got != "changed again\n" {
		t.Fatalf("worktree changed: %q", got)
	}
	if got := strings.TrimSpace(gitOutput(t, dir, "stash", "list")); got != "" {
		t.Fatalf("unexpected stash: %s", got)
	}
	// A genuine merge conflict is refused rather than offered as a switch plan.
	runGit(t, dir, "add", "shared.txt")
	runGit(t, dir, "commit", "-m", "local")
	runGitExpectFailure(t, dir, "merge", "target")
	var blocked *BranchSwitchBlock
	if err := s.TrySwitchBranch(context.Background(), "target"); err == nil || errors.As(err, &blocked) {
		t.Fatalf("active conflict must not return a choice: %v", err)
	}
}

func TestBranchSwitchNeverOverwritesIgnoredFile(t *testing.T) {
	dir, s := branchSwitchFixture(t)
	branchSwitchWrite(t, dir, "shared.txt", "local\n")
	branchSwitchWrite(t, dir, "ignored.log", "ignored local\n")
	block := branchSwitchBlocked(t, s)
	if err := s.ResolveBranchSwitch(context.Background(), block, BranchSwitchDiscard); err == nil {
		t.Fatal("ignored collision should block checkout")
	}
	if got := branchSwitchRead(t, dir, "ignored.log"); got != "ignored local\n" {
		t.Fatalf("ignored file overwritten: %q", got)
	}
	if strings.TrimSpace(gitOutput(t, dir, "stash", "list")) == "" {
		t.Fatal("failed checkout lost its backup")
	}
}

func TestBranchSwitchCarryCleanMergeRestoresIndexAndUntracked(t *testing.T) {
	dir, s := branchSwitchFixture(t)
	// Separate additions by enough unchanged lines for a clean three-way merge.
	base := "line 01\nline 02\nline 03\nline 04\nline 05\nline 06\nline 07\nline 08\nline 09\nline 10\n"
	branchSwitchWrite(t, dir, "shared.txt", base)
	runGit(t, dir, "add", "shared.txt")
	runGit(t, dir, "commit", "-m", "larger base")
	runGit(t, dir, "update-ref", "refs/heads/target", "HEAD")
	runGit(t, dir, "checkout", "target")
	branchSwitchWrite(t, dir, "shared.txt", base+"target addition\n")
	runGit(t, dir, "add", "shared.txt")
	runGit(t, dir, "commit", "-m", "target appends")
	runGit(t, dir, "checkout", "main")
	branchSwitchWrite(t, dir, "shared.txt", "local addition\n"+base)
	branchSwitchWrite(t, dir, "side.txt", "staged\n")
	runGit(t, dir, "add", "side.txt")
	branchSwitchWrite(t, dir, "side.txt", "staged plus unstaged\n")
	branchSwitchWrite(t, dir, "local.txt", "untracked\n")
	block := branchSwitchBlocked(t, s)
	if err := s.ResolveBranchSwitch(context.Background(), block, BranchSwitchCarry); err != nil {
		t.Fatal(err)
	}
	if got := branchSwitchRead(t, dir, "shared.txt"); got != "local addition\n"+base+"target addition\n" {
		t.Fatalf("merged file: %q", got)
	}
	if got := gitOutput(t, dir, "show", ":side.txt"); got != "staged\n" {
		t.Fatalf("staged content: %q", got)
	}
	if got := branchSwitchRead(t, dir, "side.txt"); got != "staged plus unstaged\n" {
		t.Fatalf("unstaged content: %q", got)
	}
	if got := branchSwitchRead(t, dir, "local.txt"); got != "untracked\n" {
		t.Fatalf("untracked content: %q", got)
	}
	if got := strings.TrimSpace(gitOutput(t, dir, "stash", "list")); got != "" {
		t.Fatalf("temporary backup remains: %s", got)
	}
}

func TestBranchSwitchRejectsChangedRefsAndUntrackedContents(t *testing.T) {
	for _, change := range []string{"target", "head", "untracked"} {
		t.Run(change, func(t *testing.T) {
			dir, s := branchSwitchFixture(t)
			branchSwitchWrite(t, dir, "shared.txt", "local\n")
			branchSwitchWrite(t, dir, "local.txt", "original\n")
			block := branchSwitchBlocked(t, s)
			switch change {
			case "target":
				runGit(t, dir, "update-ref", "refs/heads/target", block.Head)
			case "head":
				branchSwitchWrite(t, dir, "other.txt", "new commit\n")
				runGit(t, dir, "add", "other.txt")
				runGit(t, dir, "commit", "-m", "new head")
			case "untracked":
				branchSwitchWrite(t, dir, "local.txt", "changed\n")
			}
			if err := s.ResolveBranchSwitch(context.Background(), block, BranchSwitchStash); !errors.Is(err, ErrOperationChanged) {
				t.Fatalf("%s changed but plan was accepted: %v", change, err)
			}
			if got := strings.TrimSpace(gitOutput(t, dir, "branch", "--show-current")); got != "main" {
				t.Fatalf("switched to %s", got)
			}
			if got := strings.TrimSpace(gitOutput(t, dir, "stash", "list")); got != "" {
				t.Fatalf("stale plan created a stash: %s", got)
			}
		})
	}
}

func TestBranchSwitchDetachedHeadRetainsNormalCheckout(t *testing.T) {
	dir, s := branchSwitchFixture(t)
	runGit(t, dir, "checkout", "--detach", "HEAD")
	if err := s.TrySwitchBranch(context.Background(), "target"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(gitOutput(t, dir, "branch", "--show-current")); got != "target" {
		t.Fatalf("branch = %q", got)
	}
}

func TestBranchSwitchSameNamedFileDoesNotChangeCheckoutTarget(t *testing.T) {
	dir, s := branchSwitchFixture(t)
	branchSwitchWrite(t, dir, "target", "same-name file\n")
	if err := s.TrySwitchBranch(context.Background(), "target"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(gitOutput(t, dir, "branch", "--show-current")); got != "target" {
		t.Fatalf("branch = %q", got)
	}
	if got := branchSwitchRead(t, dir, "target"); got != "same-name file\n" {
		t.Fatalf("same-name file changed: %q", got)
	}
}
