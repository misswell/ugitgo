package forge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// HostedRepository is a repository an account can reach, as a list to clone
// from shows it.
type HostedRepository struct {
	// FullName is owner/name, with every group on GitLab.
	FullName      string
	DefaultBranch string
	Description   string
	HTTPS, SSH    string
	WebURL        string
	Private       bool
	Archived      bool
	Fork          bool
	UpdatedAt     time.Time
}

// RepositoryOwner is who a new repository can belong to: the account itself or
// an organisation or group it may create them in.
type RepositoryOwner struct {
	Name string
	// Self is the account's own space.
	Self bool
	// group is GitLab's namespace number.
	group int
}

type Visibility string

const (
	VisibilityPrivate Visibility = "private"
	// VisibilityInternal is GitLab's: anyone signed in to the server.
	VisibilityInternal Visibility = "internal"
	VisibilityPublic   Visibility = "public"
)

// NewRepository describes an empty repository to create.
type NewRepository struct {
	Owner       RepositoryOwner
	Name        string
	Description string
	Visibility  Visibility
}

// HostedRepositoryLimit is how many repositories are listed, latest first.
const HostedRepositoryLimit = 1000

// CanHostRepositories says the app can list and create repositories there.
func CanHostRepositories(provider Provider) bool {
	return provider == GitHub || provider == GitLab || provider == Gitea
}

// RepositoryHost lists and creates the repositories of one account.
type RepositoryHost struct{ c *cliClient }

func NewRepositoryHost(runner CommandRunner) RepositoryHost {
	return RepositoryHost{&cliClient{runner: runner}}
}

type githubRepository struct {
	FullName      string `json:"full_name"`
	DefaultBranch string `json:"default_branch"`
	Description   string `json:"description"`
	HTTPS         string `json:"clone_url"`
	SSH           string `json:"ssh_url"`
	WebURL        string `json:"html_url"`
	Private       bool   `json:"private"`
	Internal      bool   `json:"internal"`
	Archived      bool   `json:"archived"`
	Fork          bool   `json:"fork"`
	UpdatedAt     string `json:"updated_at"`
	PushedAt      string `json:"pushed_at"`
}

// hosted reads GitHub's shape, which Gitea shares.
func (r githubRepository) hosted() HostedRepository {
	updated := parseTime(r.PushedAt)
	if updated.IsZero() {
		updated = parseTime(r.UpdatedAt)
	}
	return HostedRepository{FullName: r.FullName, DefaultBranch: r.DefaultBranch, Description: oneLine(r.Description), HTTPS: r.HTTPS, SSH: r.SSH,
		WebURL: safeWebURL(r.WebURL), Private: r.Private || r.Internal, Archived: r.Archived, Fork: r.Fork, UpdatedAt: updated}
}

type gitlabRepository struct {
	FullName    string    `json:"path_with_namespace"`
	Description string    `json:"description"`
	HTTPS       string    `json:"http_url_to_repo"`
	SSH         string    `json:"ssh_url_to_repo"`
	WebURL      string    `json:"web_url"`
	Visibility  string    `json:"visibility"`
	Archived    bool      `json:"archived"`
	Fork        *struct{} `json:"forked_from_project"`
	UpdatedAt   string    `json:"last_activity_at"`
}

func (r gitlabRepository) hosted() HostedRepository {
	return HostedRepository{FullName: r.FullName, Description: oneLine(r.Description), HTTPS: r.HTTPS, SSH: r.SSH,
		WebURL: safeWebURL(r.WebURL), Private: r.Visibility != "" && r.Visibility != "public", Archived: r.Archived,
		Fork: r.Fork != nil, UpdatedAt: parseTime(r.UpdatedAt)}
}

func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// List reads the account's repositories a page at a time, handing each page to
// found as it arrives. more says there are others past the limit.
func (h RepositoryHost) List(ctx context.Context, found func([]HostedRepository)) (more bool, err error) {
	tool, err := h.c.runner.PullRequestTool(ctx)
	if err != nil {
		return false, err
	}
	return h.listFrom(ctx, tool, 0, found)
}

// GitHubListFrom reads another batch in List order. offset counts server
// rows, not filtered or deduplicated items. A full batch may be the last.
func (h RepositoryHost) GitHubListFrom(ctx context.Context, offset int, found func([]HostedRepository)) (more bool, err error) {
	if offset < 0 || found == nil {
		return false, errors.New("invalid GitHub repository page")
	}
	if err := h.requireGitHub(ctx); err != nil {
		return false, err
	}
	more, err = h.listFrom(ctx, "gh", offset, found)
	return more, githubReadError(err)
}

func (h RepositoryHost) listFrom(ctx context.Context, tool string, offset int, found func([]HostedRepository)) (more bool, err error) {
	size, endpoint := 100, ""
	switch tool {
	case "gh":
		endpoint = "user/repos?sort=pushed&per_page=100&page=%d"
	case "glab":
		endpoint = "projects?membership=true&order_by=last_activity_at&per_page=100&page=%d"
	case giteaTool:
		// Servers cap a page at 50 unless told otherwise.
		size, endpoint = 50, "user/repos?limit=50&page=%d"
	default:
		return false, errNoWrite
	}
	remaining, skip := HostedRepositoryLimit, offset%size
	for page := 1 + offset/size; ; page++ {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		repositories, err := h.page(ctx, tool, fmt.Sprintf(endpoint, page))
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		if err != nil {
			return false, explainRepositoryAccess(err)
		}
		count := len(repositories)
		if count <= skip {
			return false, nil
		}
		repositories = repositories[skip:]
		skip = 0
		take := len(repositories)
		if tool == "gh" {
			take = min(remaining, take)
		}
		found(repositories[:take:take])
		if err := ctx.Err(); err != nil {
			return false, err
		}
		remaining -= take
		if take < len(repositories) {
			return true, nil
		}
		// A Gitea server may be set to smaller pages than asked for, so there
		// only an empty one is the last.
		if tool != giteaTool && count < size {
			return false, nil
		}
		if remaining <= 0 {
			return true, nil
		}
	}
}

func (h RepositoryHost) page(ctx context.Context, tool, endpoint string) ([]HostedRepository, error) {
	args := []string{"api", endpoint}
	if tool == "glab" {
		return decodeHosted[gitlabRepository](ctx, h.c, tool, args)
	}
	return decodeHosted[githubRepository](ctx, h.c, tool, args)
}

func decodeHosted[T interface{ hosted() HostedRepository }](ctx context.Context, c *cliClient, tool string, args []string) ([]HostedRepository, error) {
	var items []T
	if err := c.run(ctx, tool, args, &items); err != nil {
		return nil, err
	}
	repositories := make([]HostedRepository, len(items))
	for i, item := range items {
		repositories[i] = item.hosted()
	}
	return repositories, nil
}

// Only literal path components. In particular, prevent gh placeholders,
// URL escapes and query parameters. Dot-prefixed repos like .github are valid.
var githubFullName = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,37}[A-Za-z0-9])?/[A-Za-z0-9_.-]{1,100}$`)

func (h RepositoryHost) requireGitHub(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if h.c == nil || h.c.runner == nil {
		return errors.ErrUnsupported
	}
	tool, err := h.c.runner.PullRequestTool(ctx)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return githubReadError(err)
	}
	if tool != "gh" {
		return errors.ErrUnsupported
	}
	return nil
}

// Keep actionable categories without forwarding the command output or a
// private repository path through the error message or its unwrap chain.
func githubReadError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	case credentialsRejected(err):
		return &AccessError{HintSignInRejected, errors.New("HTTP 401")}
	case accessForbidden(err):
		return &AccessError{HintNoRepositories, errors.New("HTTP 403")}
	default:
		return errors.New("could not read GitHub repositories or references")
	}
}

func validGitHubFullName(fullName string) bool {
	owner, repo, ok := strings.Cut(fullName, "/")
	return ok && githubFullName.MatchString(fullName) && !strings.Contains(owner, "--") && repo != "." && repo != ".."
}

// GitHubViewer returns the login of this host's active account only.
func (h RepositoryHost) GitHubViewer(ctx context.Context) string {
	if h.requireGitHub(ctx) != nil {
		return ""
	}
	var user struct{ Login string }
	if h.c.run(ctx, "gh", []string{"api", "user", "--hostname", "github.com"}, &user) == nil && validGitHubFullName(user.Login+"/repo") {
		return user.Login
	}
	return ""
}

// GitHubCloneDefaults reads the signed-in login (not the repository owner)
// and the immediate parent of a fork. Both are optional. A missing field or
// denied endpoint must not cause a fallback to another identity.
func (h RepositoryHost) GitHubCloneDefaults(ctx context.Context, fullName string, fork bool) (login, parent string) {
	if !validGitHubFullName(fullName) {
		return "", ""
	}
	login = h.GitHubViewer(ctx)
	if fork && h.requireGitHub(ctx) == nil {
		var detail struct {
			FullName string `json:"full_name"`
			Parent   githubRepository
		}
		if h.c.run(ctx, "gh", []string{"api", "repos/" + fullName, "--hostname", "github.com"}, &detail) == nil &&
			strings.EqualFold(detail.FullName, fullName) && validGitHubFullName(detail.Parent.FullName) && !strings.EqualFold(detail.Parent.FullName, fullName) {
			parent = detail.Parent.FullName
		}
	}
	return login, parent
}

// GitHubRefs reads branches and tags independently in server order. A
// failed page never discards previously read names in either namespace.
func (h RepositoryHost) GitHubRefs(ctx context.Context, fullName string) (branches, tags []string, err error) {
	if !validGitHubFullName(fullName) {
		return nil, nil, errors.New("invalid GitHub repository name")
	}
	if err := h.requireGitHub(ctx); err != nil {
		return nil, nil, err
	}
	branches, branchErr := h.githubRefNames(ctx, fullName, "branches")
	if errors.Is(branchErr, context.Canceled) || errors.Is(branchErr, context.DeadlineExceeded) {
		return branches, nil, branchErr
	}
	tags, tagErr := h.githubRefNames(ctx, fullName, "tags")
	return branches, tags, errors.Join(branchErr, tagErr)
}

const githubRefPageLimit = 10

func (h RepositoryHost) githubRefNames(ctx context.Context, fullName, kind string) ([]string, error) {
	var names []string
	seen := make(map[string]bool)
	// Probe once after ten full pages so exactly 1,000 refs is a success.
	for page := 1; ; page++ {
		if err := ctx.Err(); err != nil {
			return names, err
		}
		endpoint := fmt.Sprintf("repos/%s/%s?per_page=100&page=%d", fullName, kind, page)
		var rows []struct {
			Name string `json:"name"`
		}
		err := h.c.run(ctx, "gh", []string{"api", endpoint, "--hostname", "github.com"}, &rows)
		if ctx.Err() != nil {
			return names, ctx.Err()
		}
		if err != nil {
			return names, githubReadError(err)
		}
		if rows == nil || len(rows) > 100 {
			return names, errors.New("invalid GitHub reference page")
		}
		if page > githubRefPageLimit && len(rows) != 0 {
			return names, errors.New("GitHub reference list truncated")
		}
		for _, row := range rows {
			name := row.Name
			if name == "" || seen[name] || strings.HasPrefix(name, "-") || strings.ContainsAny(name, "\x00\r\n\t ") {
				continue
			}
			seen[name] = true
			names = append(names, name)
		}
		if len(rows) < 100 {
			return names, nil
		}
	}
}

// explainRepositoryAccess is explainAccess for calls about no one repository,
// which need other permissions.
func explainRepositoryAccess(err error) error {
	if accessForbidden(err) {
		return &AccessError{HintNoRepositories, err}
	}
	return explainAccess("", err)
}

// Owners are where the account can create a repository, itself first. Where its
// organisations cannot be read it comes with the error.
func (h RepositoryHost) Owners(ctx context.Context) ([]RepositoryOwner, error) {
	tool, err := h.c.runner.PullRequestTool(ctx)
	if err != nil {
		return nil, err
	}
	var self struct {
		Login    string `json:"login"`
		Username string `json:"username"`
	}
	if err := h.c.run(ctx, tool, []string{"api", "user"}, &self); err != nil {
		return nil, explainRepositoryAccess(err)
	}
	name := self.Login
	if name == "" {
		name = self.Username
	}
	owners := []RepositoryOwner{{Name: name, Self: true}}
	var groups []struct {
		ID       int    `json:"id"`
		Login    string `json:"login"`
		Username string `json:"username"`
		FullPath string `json:"full_path"`
	}
	endpoint := "user/orgs?per_page=100"
	switch tool {
	case "glab":
		// Developers and up may create projects, unless the group says otherwise.
		endpoint = "groups?min_access_level=30&per_page=100&order_by=path"
	case giteaTool:
		endpoint = "user/orgs?limit=50"
	}
	if err := h.c.run(ctx, tool, []string{"api", endpoint}, &groups); err != nil {
		return owners, explainRepositoryAccess(err)
	}
	for _, group := range groups {
		owner := RepositoryOwner{Name: group.Login, group: group.ID}
		if tool == "glab" {
			owner.Name = group.FullPath
		} else if owner.Name == "" {
			owner.Name = group.Username
		}
		if owner.Name != "" {
			owners = append(owners, owner)
		}
	}
	return owners, nil
}

// Create makes an empty repository, with no first commit that a push of an
// existing one would collide with.
func (h RepositoryHost) Create(ctx context.Context, request NewRepository) (HostedRepository, error) {
	request.Name = strings.TrimSpace(request.Name)
	request.Description = strings.TrimSpace(request.Description)
	if request.Name == "" || request.Owner.Name == "" {
		return HostedRepository{}, errors.New("an owner and a name are required")
	}
	tool, err := h.c.runner.PullRequestTool(ctx)
	if err != nil {
		return HostedRepository{}, err
	}
	created, err := h.create(ctx, tool, request)
	return created, explainRepositoryAccess(err)
}

func (h RepositoryHost) create(ctx context.Context, tool string, request NewRepository) (HostedRepository, error) {
	private := request.Visibility != VisibilityPublic
	switch tool {
	case "gh":
		endpoint := "user/repos"
		if !request.Owner.Self {
			endpoint = "orgs/" + request.Owner.Name + "/repos"
		}
		args := writeAPIFields(http.MethodPost, endpoint, [][2]string{{"name", request.Name}, {"description", request.Description}})
		var created githubRepository
		err := h.c.run(ctx, tool, append(args, "--field", fmt.Sprintf("private=%t", private)), &created)
		return created.hosted(), err
	case "glab":
		visibility := request.Visibility
		if visibility == "" {
			visibility = VisibilityPrivate
		}
		fields := [][2]string{{"name", request.Name}, {"path", request.Name}, {"description", request.Description}, {"visibility", string(visibility)}}
		if !request.Owner.Self {
			fields = append(fields, [2]string{"namespace_id", fmt.Sprint(request.Owner.group)})
		}
		var created gitlabRepository
		err := h.c.run(ctx, tool, writeAPIFields(http.MethodPost, "projects", fields), &created)
		return created.hosted(), err
	case giteaTool:
		endpoint := "user/repos"
		if !request.Owner.Self {
			endpoint = "orgs/" + request.Owner.Name + "/repos"
		}
		body, err := json.Marshal(map[string]any{"name": request.Name, "description": request.Description, "private": private, "auto_init": false})
		if err != nil {
			return HostedRepository{}, err
		}
		var created githubRepository
		err = h.c.run(ctx, tool, []string{"api", "--method", http.MethodPost, endpoint, "--body", string(body)}, &created)
		return created.hosted(), err
	}
	return HostedRepository{}, errNoWrite
}
