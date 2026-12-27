package repository

import (
	"context"
	"crypto/sha256"
	"errors"
	"strconv"
	"strings"
)

// BranchPushSession publishes one local branch to an explicitly chosen remote.
// Ordinary PushReviewed resolves the checked-out branch's configured destination.
type BranchPushSession interface {
	PushHookSession
	ReviewBranchPush(context.Context, string, string) (BranchPushReview, error)
	PushBranchTo(context.Context, BranchPushReview) error
}

type BranchPushReview struct {
	PushReview
	// Bind the confirmation to the actual push URL without keeping credentials.
	destination [32]byte
}

func (s *gitSession) branchPushTarget(ctx context.Context, branch, remote string) (BranchPushReview, error) {
	var r BranchPushReview
	if branch == "" || remote == "" || strings.HasPrefix(remote, "-") || remote == "." {
		return r, ErrPushReviewStale
	}
	ref := "refs/heads/" + branch
	tracking := "refs/remotes/" + remote + "/" + branch
	for _, name := range []string{ref, tracking} {
		if _, err := s.quietGit(ctx, nil, "check-ref-format", name); err != nil {
			return r, ErrPushReviewStale
		}
	}
	url, err := s.quietGit(ctx, nil, "remote", "get-url", "--push", "--all", remote)
	if err != nil || url == "" || strings.ContainsAny(url, "\r\n") {
		return r, errors.New("push: select a remote with a single push URL")
	}
	r.Branch, r.Remote, r.Target = branch, remote, branch
	if r.Head, err = s.quietGit(ctx, nil, "show-ref", "--verify", "--hash", ref); err != nil || r.Head == "" {
		return r, ErrPushReviewStale
	}
	// Match the exact tracking ref, never a similarly named tag or child ref.
	refs, err := s.quietGit(ctx, nil, "for-each-ref", "--format=%(objectname) %(refname)", tracking)
	if err != nil {
		return r, err
	}
	for line := range strings.SplitSeq(refs, "\n") {
		if hash, name, ok := strings.Cut(line, " "); ok && name == tracking {
			r.RemoteHead = hash
		}
	}
	r.NewBranch = r.RemoteHead == ""
	r.destination = sha256.Sum256([]byte(strings.Join([]string{remote, url, ref, r.Head, r.RemoteHead}, "\x00")))
	return r, ctx.Err()
}

func (s *gitSession) ReviewBranchPush(ctx context.Context, branch, remote string) (BranchPushReview, error) {
	r, err := s.branchPushTarget(ctx, branch, remote)
	if err != nil {
		return r, err
	}
	outgoing := []string{r.Head, "^" + r.RemoteHead, "--"}
	if r.NewBranch {
		outgoing = []string{r.Head, "--not", "--remotes=" + remote, "--"}
	} else {
		behind, err := s.quietGit(ctx, nil, "rev-list", "--count", r.RemoteHead, "^"+r.Head, "--")
		if err != nil {
			return r, err
		}
		if r.BehindTotal, err = strconv.Atoi(behind); err != nil {
			return r, err
		}
	}
	count, err := s.quietGit(ctx, nil, append([]string{"rev-list", "--count"}, outgoing...)...)
	if err != nil {
		return r, err
	}
	if r.Total, err = strconv.Atoi(count); err != nil || r.Total == 0 {
		return r, err
	}
	args := []string{"log", "--max-count=" + strconv.Itoa(PushReviewCommitLimit), "--no-show-signature",
		"--topo-order", "--diff-merges=dense-combined", "--raw", "--no-abbrev", "-z", "-M", pushLogFormat}
	output, err := s.quietGit(ctx, nil, append(args, outgoing...)...)
	if err != nil {
		return r, err
	}
	commits, blobs, modules := parsePushLog(output)
	r.Commits = commits
	r.Files, r.FilesTruncated = pushFiles(commits, pushReviewFileLimit)
	r.LargeFiles, r.Submodules = s.largeFiles(blobs), s.unpushedSubmodules(modules)
	if mine, _ := s.quietGit(ctx, nil, "config", "user.email"); mine != "" {
		emails, err := s.quietGit(ctx, nil, append([]string{"log", "--no-show-signature", "--format=%ae"}, outgoing...)...)
		if err != nil {
			return r, err
		}
		seen := map[string]bool{strings.ToLower(mine): true}
		for email := range strings.SplitSeq(emails, "\n") {
			if key := strings.ToLower(email); key != "" && !seen[key] {
				seen[key] = true
				r.OtherAuthors = append(r.OtherAuthors, email)
			}
		}
	}
	return r, ctx.Err()
}

func (s *gitSession) PushBranchTo(ctx context.Context, review BranchPushReview) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r, err := s.branchPushTarget(ctx, review.Branch, review.Remote)
	if err != nil || r.destination != review.destination || review.Head != r.Head || review.Target != r.Target ||
		review.RemoteHead != r.RemoteHead || review.BehindTotal != 0 {
		return ErrPushReviewStale
	}
	// A frozen OID also prevents a concurrent local update after the last
	// check from sending commits that have not passed the app's hooks.
	err = s.cmd.New([]string{"git", "push", "--no-follow-tags", "--recurse-submodules=no", "--", r.Remote, r.Head + ":refs/heads/" + r.Target}).
		AddEnvVars(GitHookJudgedEnv + "=1").StreamOutput().PromptOnCredentialRequest(nil).Run()
	if err != nil {
		return safeNetworkError(err, false)
	}
	return nil
}
