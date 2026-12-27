package forge

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func githubRepositoryRows(first, n int) string {
	rows := make([]string, n)
	for i := range rows {
		rows[i] = fmt.Sprintf(`{"full_name":"team/repo-%d","default_branch":"release/v2"}`, first+i)
	}
	return "[" + strings.Join(rows, ",") + "]"
}

func TestGitHubListFromContinuationAndDefaultBranch(t *testing.T) {
	r := &hostRunner{tool: "gh"}
	r.answer = func(call string) (string, error) {
		page := len(r.calls)
		if call != fmt.Sprintf("api user/repos?sort=pushed&per_page=100&page=%d", page) {
			t.Fatalf("wrong page %q", call)
		}
		if page == 21 {
			return `[{"full_name":"team/last","default_branch":null}]`, nil
		}
		return githubRepositoryRows((page-1)*100, 100), nil
	}
	h := NewRepositoryHost(r)
	var got []HostedRepository
	found := func(rows []HostedRepository) { got = append(got, rows...) }
	more, err := h.List(t.Context(), found)
	if err != nil || !more || len(got) != 1000 || len(r.calls) != 10 {
		t.Fatalf("first batch: %d repositories, more=%v err=%v", len(got), more, err)
	}
	more, err = h.GitHubListFrom(t.Context(), len(got), found)
	if err != nil || !more || len(got) != 2000 || len(r.calls) != 20 {
		t.Fatalf("second batch: %d repositories, more=%v err=%v", len(got), more, err)
	}
	more, err = h.GitHubListFrom(t.Context(), len(got), found)
	if err != nil || more || len(got) != 2001 || len(r.calls) != 21 || got[2000].FullName != "team/last" || got[2000].DefaultBranch != "" {
		t.Fatalf("last batch: %d repositories, more=%v err=%v", len(got), more, err)
	}
	for i, item := range got[:2000] {
		if item.FullName != fmt.Sprintf("team/repo-%d", i) || item.DefaultBranch != "release/v2" {
			t.Fatalf("unexpected repository at offset %d: %+v", i, item)
		}
	}
}

func TestGitHubListFromUnalignedOffset(t *testing.T) {
	r := &hostRunner{tool: "gh"}
	r.answer = func(call string) (string, error) {
		page := len(r.calls) + 1
		if !strings.HasSuffix(call, fmt.Sprintf("&page=%d", page)) {
			t.Fatalf("unexpected call %q", call)
		}
		return githubRepositoryRows((page-1)*100, 100), nil
	}
	var got []HostedRepository
	more, err := NewRepositoryHost(r).GitHubListFrom(t.Context(), 175, func(items []HostedRepository) { got = append(got, items...) })
	if err != nil || !more || len(got) != 1000 || got[0].FullName != "team/repo-175" || got[999].FullName != "team/repo-1174" || len(r.calls) != 11 {
		t.Fatalf("unaligned batch: %d items %d calls more=%v err=%v", len(got), len(r.calls), more, err)
	}
}

func TestGitHubListFromKeepsCompletedPages(t *testing.T) {
	for _, stop := range []bool{false, true} {
		ctx, cancel := context.WithCancel(t.Context())
		r := &hostRunner{tool: "gh", answer: func(call string) (string, error) {
			if strings.HasSuffix(call, "&page=11") {
				return githubRepositoryRows(1000, 100), nil
			}
			return "private-response", errors.New("HTTP 403 private-detail")
		}}
		n := 0
		more, err := NewRepositoryHost(r).GitHubListFrom(ctx, 1000, func(items []HostedRepository) {
			n += len(items)
			if stop {
				cancel()
			}
		})
		cancel()
		if err == nil || more || n != 100 {
			t.Fatalf("delivered %d rows, more=%v err=%v", n, more, err)
		}
		if stop {
			if !errors.Is(err, context.Canceled) || len(r.calls) != 1 {
				t.Fatalf("cancellation: %v, %d calls", err, len(r.calls))
			}
		} else {
			var access *AccessError
			if len(r.calls) != 2 || !errors.As(err, &access) || access.Hint != HintNoRepositories || strings.Contains(err.Error(), "private-") {
				t.Fatalf("missing safe permission error: %v", err)
			}
		}
	}
}

func TestGitHubRefsRejectsUnsafeNamesAndProviders(t *testing.T) {
	r := &hostRunner{tool: "gh", answer: func(string) (string, error) { t.Fatal("unexpected API request"); return "", nil }}
	h := NewRepositoryHost(r)
	for _, name := range []string{"", "owner", "/repo", "owner/", "a/b/c", "a//b", "-o/repo", "o-/repo", "o--x/repo", "o/.", "o/..", "o/../b", "o/%2F", "a/b?query", "a/b#ref", "a/b\n", "a/b\\c", "a/{repo}", "a/b c", "https://github.com/o/r", "a/b;cmd", "a/b:ref", strings.Repeat("x", 40) + "/r", "a/" + strings.Repeat("x", 101)} {
		if _, _, err := h.GitHubRefs(t.Context(), name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if _, err := h.GitHubListFrom(t.Context(), -1, func([]HostedRepository) {}); err == nil {
		t.Fatal("accepted negative offset")
	}
	if _, err := h.GitHubListFrom(t.Context(), 0, nil); err == nil {
		t.Fatal("accepted nil callback")
	}
	r.tool = "glab"
	if _, _, err := h.GitHubRefs(t.Context(), "team/repo"); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("wrong provider: %v", err)
	}
	if _, err := h.GitHubListFrom(t.Context(), 1000, func([]HostedRepository) {}); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("wrong provider: %v", err)
	}
}

func githubRefRows(count int, name string) string {
	return "[" + strings.TrimSuffix(strings.Repeat(fmt.Sprintf(`{"name":%q},`, name), count), ",") + "]"
}

func TestGitHubRefsPagesAndNamespaces(t *testing.T) {
	r := &hostRunner{tool: "gh", answer: func(call string) (string, error) {
		switch call {
		case "api repos/Team-1/.github/branches?per_page=100&page=1 --hostname github.com":
			return githubRefRows(100, "main"), nil
		case "api repos/Team-1/.github/branches?per_page=100&page=2 --hostname github.com":
			return `[{"name":"main"},{"name":"release/新"},{"name":"Main"},{"name":""}]`, nil
		case "api repos/Team-1/.github/tags?per_page=100&page=1 --hostname github.com":
			return githubRefRows(100, "main"), nil
		case "api repos/Team-1/.github/tags?per_page=100&page=2 --hostname github.com":
			return `[{"name":"v2"},{"name":"main"},{"name":"v2"}]`, nil
		default:
			t.Fatalf("unexpected call %q", call)
			return "", nil
		}
	}}
	branches, tags, err := NewRepositoryHost(r).GitHubRefs(t.Context(), "Team-1/.github")
	if err != nil || len(r.calls) != 4 || !slices.Equal(branches, []string{"main", "release/新", "Main"}) || !slices.Equal(tags, []string{"main", "v2"}) {
		t.Fatalf("branches %q, tags %q, err %v", branches, tags, err)
	}
}

func TestGitHubRefsPartialFailureAndRedaction(t *testing.T) {
	r := &hostRunner{tool: "gh", answer: func(call string) (string, error) {
		switch {
		case strings.Contains(call, "/branches?") && strings.Contains(call, "&page=1 "):
			return githubRefRows(100, "release"), nil
		case strings.Contains(call, "/branches?"):
			return "private-response", errors.New("HTTP 401 private-detail")
		case strings.Contains(call, "&page=1 "):
			return githubRefRows(100, "v1"), nil
		default:
			return `{"private-response":1}`, nil
		}
	}}
	branches, tags, err := NewRepositoryHost(r).GitHubRefs(t.Context(), "org/project")
	var access *AccessError
	if !errors.As(err, &access) || access.Hint != HintSignInRejected || strings.Contains(err.Error(), "private-") ||
		!slices.Equal(branches, []string{"release"}) || !slices.Equal(tags, []string{"v1"}) {
		t.Fatalf("lost partial results or unsafe error: %q %q %v", branches, tags, err)
	}
}

func TestGitHubRefsCancellationRetainsCompletedPages(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	r := &hostRunner{tool: "gh", answer: func(call string) (string, error) {
		if strings.Contains(call, "/branches?per_page=100&page=1 ") {
			return githubRefRows(100, "main"), nil
		}
		cancel()
		return githubRefRows(1, "late"), nil
	}}
	h := NewRepositoryHost(r)
	branches, tags, err := h.GitHubRefs(ctx, "org/project")
	if !errors.Is(err, context.Canceled) || len(r.calls) != 2 || !slices.Equal(branches, []string{"main"}) || len(tags) != 0 {
		t.Fatalf("after cancel: %q %q calls=%d err=%v", branches, tags, len(r.calls), err)
	}
	if _, _, err = h.GitHubRefs(ctx, "org/project"); !errors.Is(err, context.Canceled) {
		t.Fatal("ignored initial cancellation")
	}
	if _, err = h.GitHubListFrom(ctx, 0, func([]HostedRepository) { t.Fatal("late list") }); !errors.Is(err, context.Canceled) || len(r.calls) != 2 {
		t.Fatal("canceled read reached the runner")
	}
}

func TestGitHubRefsBoundedIncludingFinalProbe(t *testing.T) {
	for _, extra := range []bool{false, true} {
		r := &hostRunner{tool: "gh"}
		r.answer = func(call string) (string, error) {
			if len(r.calls) > githubRefPageLimit+2 {
				t.Fatal("unbounded page request")
			}
			if strings.Contains(call, "/tags?") {
				return "[]", nil
			}
			if len(r.calls) == githubRefPageLimit+1 && !extra {
				return "[]", nil
			}
			rows := make([]string, 100)
			for i := range rows {
				rows[i] = fmt.Sprintf(`{"name":"feature/%d/%d"}`, len(r.calls), i)
			}
			return "[" + strings.Join(rows, ",") + "]", nil
		}
		branches, tags, err := NewRepositoryHost(r).GitHubRefs(t.Context(), "org/project")
		if len(branches) != 100*githubRefPageLimit || len(tags) != 0 || (err != nil) != extra || len(r.calls) != githubRefPageLimit+2 {
			t.Fatalf("extra=%v: %d names %d requests err=%v", extra, len(branches), len(r.calls), err)
		}
	}
}

func TestGitHubCloneDefaults(t *testing.T) {
	r := &hostRunner{tool: "gh", answer: func(call string) (string, error) {
		switch call {
		case "api user --hostname github.com":
			return `{"login":"viewer"}`, nil
		case "api repos/team/fork --hostname github.com":
			return `{"full_name":"team/fork","parent":{"full_name":"parent/repo","clone_url":"https://example.invalid/other"}}`, nil
		case "api repos/team/bad --hostname github.com":
			return `{"full_name":"team/bad","parent":{"full_name":"other/.."}}`, nil
		default:
			t.Fatalf("unexpected call: %s", call)
			return "", nil
		}
	}}
	h := NewRepositoryHost(r)
	if u, p := h.GitHubCloneDefaults(t.Context(), "team/fork", true); u != "viewer" || p != "parent/repo" {
		t.Fatalf("defaults %q %q", u, p)
	}
	if u, p := h.GitHubCloneDefaults(t.Context(), "team/repo", false); u != "viewer" || p != "" {
		t.Fatal("non-fork inherited a parent")
	}
	if _, p := h.GitHubCloneDefaults(t.Context(), "team/bad", true); p != "" {
		t.Fatal("unsafe parent")
	}
}
