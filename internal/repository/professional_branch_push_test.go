package repository

import (
	"context"
	"errors"
	"testing"
)

func TestProfessionalBranchPushExplicitRemoteAndRef(t *testing.T) {
	s, _, _, git, _ := pushFixture(t)
	other := t.TempDir()
	runGit(t, other, "init", "--bare", "--initial-branch=main")
	git("remote", "add", "backup", other)
	git("switch", "-c", "feature/topic", "--track", "origin/main")
	git("commit", "--allow-empty", "-m", "feature change")
	want := git("rev-parse", "HEAD")
	git("switch", "main")
	git("tag", "feature/topic")
	git("config", "push.followTags", "true")
	git("tag", "-a", "private-tag", "-m", "local only", want)
	ctx := context.Background()
	review, err := s.ReviewBranchPush(ctx, "feature/topic", "backup")
	if err != nil || review.Head != want || review.Remote != "backup" || !review.NewBranch || review.Total != 2 || len(review.Commits) != 2 {
		t.Fatalf("unexpected review %+v: %v", review, err)
	}
	if err := s.PushBranchTo(ctx, review); err != nil {
		t.Fatal(err)
	}
	if got := git("ls-remote", "backup"); got != want+"\trefs/heads/feature/topic" {
		t.Fatalf("sent wrong ref(s): %q", got)
	}
	if git("ls-remote", "origin", "refs/heads/feature/topic") != "" || git("branch", "--show-current") != "main" ||
		git("config", "branch.feature/topic.remote") != "origin" || git("config", "branch.feature/topic.merge") != "refs/heads/main" {
		t.Fatal("changed another remote, checkout or tracking configuration")
	}
}

func TestProfessionalBranchPushRejectsStaleReview(t *testing.T) {
	for _, change := range []string{"source", "remote", "tracking", "multiple push URLs"} {
		t.Run(change, func(t *testing.T) {
			s, _, remote, git, _ := pushFixture(t)
			git("branch", "topic")
			git("commit", "--allow-empty", "-m", "new tip")
			ctx := context.Background()
			r, err := s.ReviewBranchPush(ctx, "topic", "origin")
			if err != nil || !r.NewBranch || r.Total != 0 {
				t.Fatalf("new branch already reachable on remote: %+v, %v", r, err)
			}
			switch change {
			case "source":
				git("branch", "-f", "topic", "HEAD")
			case "remote":
				git("remote", "set-url", "--push", "origin", t.TempDir())
			case "tracking":
				git("update-ref", "refs/remotes/origin/topic", "HEAD")
			case "multiple push URLs":
				git("remote", "set-url", "--add", "--push", "origin", remote)
				git("remote", "set-url", "--add", "--push", "origin", t.TempDir())
			}
			if err := s.PushBranchTo(ctx, r); !errors.Is(err, ErrPushReviewStale) {
				t.Fatalf("accepted stale review: %v", err)
			}
			if git("ls-remote", remote, "refs/heads/topic") != "" {
				t.Fatal("published stale branch")
			}
		})
	}
}

func TestProfessionalBranchPushRefusesBehindTarget(t *testing.T) {
	s, _, _, git, _ := pushFixture(t)
	git("branch", "topic")
	git("commit", "--allow-empty", "-m", "remote only")
	git("push", "origin", "HEAD:refs/heads/topic")
	ctx := context.Background()
	r, err := s.ReviewBranchPush(ctx, "topic", "origin")
	if err != nil || r.BehindTotal != 1 || r.Total != 0 {
		t.Fatalf("wrong divergence: %+v, %v", r, err)
	}
	if err := s.PushBranchTo(ctx, r); !errors.Is(err, ErrPushReviewStale) {
		t.Fatalf("accepted a behind target: %v", err)
	}
}
