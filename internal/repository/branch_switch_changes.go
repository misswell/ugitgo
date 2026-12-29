package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

// BranchSwitchBlock is an immutable plan tied to the source, target and worktree.
type BranchSwitchBlock struct {
	Source, Head, Target, TargetHead, State string
}

func (b *BranchSwitchBlock) Error() string {
	return fmt.Sprintf("local changes would be overwritten by switching from %s to %s", b.Source, b.Target)
}

type BranchSwitchChoice int

const (
	BranchSwitchStash BranchSwitchChoice = iota
	BranchSwitchCarry
	BranchSwitchDiscard
)

var ErrBranchSwitchConflicts = errors.New("branch switch restored changes with conflicts")

// BranchSwitchRecovery identifies the saved work when Git could not finish
// the switch but left no unmerged entries for a conflict editor to display.
type BranchSwitchRecovery struct {
	Backup    string
	Cause     error
	Untracked bool
}

func (r *BranchSwitchRecovery) Error() string {
	return fmt.Sprintf("%v (backup in stash %s)", r.Cause, r.Backup)
}

func (r *BranchSwitchRecovery) Unwrap() error { return r.Cause }

var branchSwitchSequence atomic.Uint64

func (s *gitSession) branchSwitchCommand(ctx context.Context, args ...string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	command, err := s.commandContext(ctx, append([]string{"git"}, args...))
	if err != nil {
		return "", err
	}
	command.AddEnvVars("LC_ALL=C", "GIT_TERMINAL_PROMPT=0")
	return s.runWithOutputContext(ctx, command)
}

// branchSwitchPlan must be called with the worktree mutation lock held.
func (s *gitSession) branchSwitchPlan(ctx context.Context, target string) (BranchSwitchBlock, error) {
	var plan BranchSwitchBlock
	if err := ctx.Err(); err != nil {
		return plan, err
	}
	if s.sshClient != nil || s.remote != nil || s.jj.enabled() {
		return plan, errors.New("branch switch choices require a local Git worktree")
	}
	if target == "" || strings.HasPrefix(target, "-") {
		return plan, errors.New("a local branch name is required")
	}
	if _, err := s.branchSwitchCommand(ctx, "check-ref-format", "--branch", target); err != nil {
		return plan, fmt.Errorf("invalid branch name: %w", err)
	}
	if state := s.workingTreeState(); state.Any() {
		return plan, fmt.Errorf("finish the active %s operation before switching branches", state.Effective().CommandName())
	}
	operation, err := s.OperationState(ctx)
	if err != nil {
		return plan, fmt.Errorf("check active operation: %w", err)
	}
	if operation.Type != OperationTypeNone {
		return plan, errors.New("finish the active Git operation before switching branches")
	}
	unmerged, err := s.unmergedStages()
	if err != nil {
		return plan, fmt.Errorf("check unmerged files: %w", err)
	}
	if unmerged != "" {
		return plan, errors.New("resolve existing conflicts before switching branches")
	}
	read := func(args ...string) (string, error) {
		out, err := s.branchSwitchCommand(ctx, args...)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(out), nil
	}
	plan.Source, err = read("symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return plan, fmt.Errorf("read current branch: %w", err)
	}
	plan.Head, err = read("rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return plan, fmt.Errorf("read current commit: %w", err)
	}
	plan.Target = target
	plan.TargetHead, err = read("rev-parse", "--verify", "refs/heads/"+target+"^{commit}")
	if err != nil {
		return plan, fmt.Errorf("read target branch: %w", err)
	}
	plan.State, err = s.changeState()
	if err != nil {
		return plan, fmt.Errorf("read working tree state: %w", err)
	}
	return plan, ctx.Err()
}

func (s *gitSession) branchSwitchCheckout(ctx context.Context, name string) (string, error) {
	return s.branchSwitchCommand(ctx, "checkout", "--no-guess", "--no-overwrite-ignore", name, "--")
}

func (s *gitSession) TrySwitchBranch(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// Other backends and states retain their established checkout behavior.
	if s.sshClient != nil || s.remote != nil || s.jj.enabled() {
		return s.CheckoutBranch(ctx, name)
	}
	if name == "" || strings.HasPrefix(name, "-") {
		return s.CheckoutBranch(ctx, name)
	}
	if _, err := s.branchSwitchCommand(ctx, "check-ref-format", "--branch", name); err != nil {
		return s.CheckoutBranch(ctx, name)
	}
	if _, err := s.branchSwitchCommand(ctx, "rev-parse", "--verify", "refs/heads/"+name+"^{commit}"); err != nil {
		return s.CheckoutBranch(ctx, name)
	}
	if _, err := s.branchSwitchCommand(ctx, "symbolic-ref", "--quiet", "--short", "HEAD"); err != nil {
		return s.CheckoutBranch(ctx, name)
	}
	if _, err := s.branchSwitchCommand(ctx, "rev-parse", "--verify", "HEAD^{commit}"); err != nil {
		return s.CheckoutBranch(ctx, name)
	}
	unlock := s.lockWorktreeMutation()
	defer unlock()
	return s.runWorkspaceMutation(ctx, OperationCheckout, "Checkout "+name, true, func() error {
		out, err := s.branchSwitchCheckout(ctx, name)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		checkoutErr := fmt.Errorf("checkout branch: %w: %s", err, strings.TrimSpace(out))
		if strings.Contains(out, "Your local changes to the following files would be overwritten by checkout:") ||
			strings.Contains(out, "The following untracked working tree files would be overwritten by checkout:") {
			// Fingerprint the worktree only after Git has refused the checkout.
			// A conflict, active operation, or unsupported state is not a plan.
			plan, planErr := s.branchSwitchPlan(ctx, name)
			if planErr != nil {
				return fmt.Errorf("%w (cannot offer switch choices: %v)", checkoutErr, planErr)
			}
			return &plan
		}
		return checkoutErr
	})
}

// ResolveBranchSwitch performs the whole reviewed operation under one lock.
func (s *gitSession) ResolveBranchSwitch(ctx context.Context, block BranchSwitchBlock, choice BranchSwitchChoice) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if choice != BranchSwitchStash && choice != BranchSwitchCarry && choice != BranchSwitchDiscard {
		return errors.New("invalid branch switch choice")
	}
	unlock := s.lockWorktreeMutation()
	defer unlock()
	plan, err := s.branchSwitchPlan(ctx, block.Target)
	if err != nil {
		return err
	}
	if plan != block {
		return fmt.Errorf("branch switch plan is stale: %w", ErrOperationChanged)
	}
	return s.runWorkspaceMutation(ctx, OperationCheckout, "Checkout "+block.Target, true, func() error {
		// The recovery capture may take time: revalidate immediately before writing.
		current, err := s.branchSwitchPlan(ctx, block.Target)
		if err != nil {
			return err
		}
		if current != block {
			return fmt.Errorf("branch switch plan is stale: %w", ErrOperationChanged)
		}
		message := fmt.Sprintf("ugitgo switch to %s · %s #%d", block.Target, time.Now().Format("2006-01-02 15:04:05.000"), branchSwitchSequence.Add(1))
		out, err := s.branchSwitchCommand(ctx, "stash", "push", "-u", "-m", message)
		if err != nil {
			return fmt.Errorf("save branch switch backup %q (check stash list): %w: %s", message, err, strings.TrimSpace(out))
		}
		// The top entry can change independently of our process. Locate our
		// uniquely named reflog entry instead of assuming stash@{0} is ours.
		log, err := s.branchSwitchCommand(ctx, "stash", "list", "--format=%H%x00%gs")
		if err != nil {
			return fmt.Errorf("cannot locate backup %q; no checkout attempted: %w", message, err)
		}
		var saved string
		for _, line := range strings.Split(log, "\n") {
			oid, subject, ok := strings.Cut(line, "\x00")
			if ok && strings.HasSuffix(subject, ": "+message) {
				if saved != "" {
					return fmt.Errorf("backup %q is ambiguous; no checkout attempted", message)
				}
				saved = strings.TrimSpace(oid)
			}
		}
		if saved == "" {
			return fmt.Errorf("branch switch backup %q was not found; no checkout attempted", message)
		}
		backupErr := func(stage string, err error) *BranchSwitchRecovery {
			return &BranchSwitchRecovery{Backup: saved, Cause: fmt.Errorf("%s: %w", stage, err)}
		}
		out, err = s.branchSwitchCheckout(ctx, block.Target)
		if err != nil {
			return backupErr("checkout failed", fmt.Errorf("%w: %s", err, strings.TrimSpace(out)))
		}
		if choice == BranchSwitchStash {
			return nil
		}
		if choice == BranchSwitchCarry {
			beforeApply, stateErr := s.changeState()
			if stateErr != nil {
				return backupErr("cannot inspect target worktree", stateErr)
			}
			out, err = s.branchSwitchCommand(ctx, "stash", "apply", "--index", saved)
			if err != nil {
				if ctx.Err() != nil {
					return backupErr("restore interrupted", ctx.Err())
				}
				// Git may reject --index before doing a merge. Only retry without
				// it if nothing changed, to expose real conflicts for resolution.
				after, stateErr := s.changeState()
				if stateErr == nil && after == beforeApply && strings.Contains(out, "conflicts in index") {
					plain, plainErr := s.branchSwitchCommand(ctx, "stash", "apply", saved)
					if plainErr == nil {
						return backupErr("changes restored but staged state could not be restored", errors.New(strings.TrimSpace(out)))
					}
					out, err = plain, plainErr
				}
				unmerged, inspectErr := s.unmergedStages()
				if inspectErr == nil && unmerged != "" {
					return backupErr("resolve the unmerged files", fmt.Errorf("%w: %s", ErrBranchSwitchConflicts, strings.TrimSpace(out)))
				}
				recovery := backupErr("restore failed", fmt.Errorf("%w: %s", err, strings.TrimSpace(out)))
				recovery.Untracked = strings.Contains(out, "could not restore untracked files") ||
					strings.Contains(out, "already exists, no checkout")
				return recovery
			}
		}
		if err := ctx.Err(); err != nil {
			return backupErr("cleanup interrupted", err)
		}
		index, err := s.LocateStash(ctx, saved)
		if err != nil {
			return backupErr("cannot locate backup for cleanup", err)
		}
		ref := fmt.Sprintf("refs/stash@{%d}", index)
		check, err := s.gitText("rev-parse", "--verify", ref)
		if err != nil || strings.TrimSpace(check) != saved {
			return backupErr("backup position changed before cleanup", errors.New("stash list changed"))
		}
		if err := s.deleteStashEntry(ref, saved); err != nil {
			// The reflog deletion may have already succeeded.
			return fmt.Errorf("verify cleanup of backup %s: %w", saved, err)
		}
		return nil
	})
}
