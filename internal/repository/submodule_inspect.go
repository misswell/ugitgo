package repository

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// SubmoduleInspection describes a configured submodule's checked-out HEAD.
// SyncKnown is false when the gitlink or working-tree state cannot be checked
// without making assumptions. Date is the HEAD commit's committer time.
type SubmoduleInspection struct {
	Branch, Hash, Subject          string
	Date                           time.Time
	Initialized, InSync, SyncKnown bool
}

var submoduleInspectInclude = regexp.MustCompile(`(?i)\[[\t ]*include(?:if)?(?:[\t ]|[".\]])`)

// InspectSubmodule is an optional, on-demand capability of local Git sessions.
// It does not initialize the checkout, fetch objects or modify an index.
func (s *gitSession) InspectSubmodule(ctx context.Context, relative string) (SubmoduleInspection, error) {
	var result SubmoduleInspection
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if s == nil || s.git == nil || s.cmd == nil || s.remote != nil || s.sshClient != nil || s.location.IsRemote() {
		return result, errors.New("submodule inspection requires a local Git repository")
	}
	if !validSubmoduleInspectPath(relative) {
		return result, errors.New("invalid submodule path")
	}
	root := s.git.RepoPaths.WorktreePath()
	if root == "" || isWSLDir(root) {
		return result, errors.New("submodule inspection requires a local working tree")
	}
	root, err := filepath.EvalSymlinks(root)
	if err != nil || !filepath.IsAbs(root) {
		return result, errors.New("cannot resolve the repository working tree")
	}
	parentGitDir, err := submoduleInspectGitDirectory(ctx, s.git.RepoPaths.WorktreeGitDirPath(), false)
	if err != nil {
		return result, err
	}
	modules := filepath.Join(root, ".gitmodules")
	if err := submoduleInspectRegularFile(modules, false); err != nil {
		return result, errors.New("submodule configuration is unavailable or unsafe")
	}
	content, err := submoduleInspectReadFile(modules, 4<<20)
	if err != nil {
		return result, errors.New("submodule configuration is unavailable or unsafe")
	}
	name, branch, err := s.submoduleInspectConfig(ctx, root, string(content), relative)
	if err != nil {
		return result, err
	}
	result.Branch = branch

	child, present, err := submoduleInspectDirectories(root, relative)
	if err != nil {
		return result, err
	}
	if !present {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		return result, nil
	}
	marker := filepath.Join(child, ".git")
	markerInfo, err := os.Lstat(marker)
	if errors.Is(err, os.ErrNotExist) {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		return result, nil
	}
	if err != nil || markerInfo.Mode()&os.ModeSymlink != 0 {
		return result, errors.New("unsafe submodule Git metadata")
	}
	gitDir := marker
	if markerInfo.Mode().IsRegular() {
		content, readErr := submoduleInspectReadFile(marker, 16<<10)
		if readErr != nil {
			return result, errors.New("invalid submodule Git metadata")
		}
		line := strings.TrimSuffix(strings.TrimSuffix(string(content), "\n"), "\r")
		gitPath, ok := strings.CutPrefix(line, "gitdir: ")
		if !ok || gitPath == "" || strings.ContainsAny(gitPath, "\x00\r\n") || !validSubmoduleInspectPath(name) {
			return result, errors.New("invalid submodule Git metadata")
		}
		if !filepath.IsAbs(gitPath) {
			gitPath = filepath.Join(child, gitPath)
		}
		gitDir = filepath.Clean(gitPath)
		expected := filepath.Join(parentGitDir, "modules", filepath.FromSlash(name))
		if gitDir != expected {
			return result, errors.New("submodule Git metadata is outside its repository")
		}
		if _, present, err := submoduleInspectDirectories(parentGitDir, "modules/"+name); err != nil || !present {
			return result, errors.New("unsafe submodule Git metadata")
		}
	} else if !markerInfo.IsDir() {
		return result, errors.New("unsafe submodule Git metadata")
	}
	gitDir, err = submoduleInspectGitDirectory(ctx, gitDir, true)
	if err != nil {
		return result, err
	}
	result.Initialized = true
	base := []string{"--git-dir=" + gitDir, "--work-tree=" + child}
	args := append(append([]string{}, base...), "show", "--no-patch", "--no-show-signature", "--no-notes", "--no-decorate", "--format=%H%x00%s%x00%cI", "HEAD", "--")
	output, err := s.submoduleInspectGit(ctx, child, "", args...)
	if err != nil {
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		// An initialized checkout can have an unborn or unavailable HEAD.
		return result, nil
	}
	fields := strings.SplitN(output, "\x00", 3)
	if len(fields) != 3 || !fileRecoveryOID(fields[0]) {
		return result, errors.New("invalid submodule HEAD metadata")
	}
	date, err := time.Parse(time.RFC3339, strings.TrimSpace(fields[2]))
	if err != nil {
		return result, errors.New("invalid submodule HEAD date")
	}
	result.Hash, result.Subject, result.Date = fields[0], fields[1], date

	gitlink, known, err := s.submoduleInspectGitlink(ctx, root, parentGitDir, relative)
	if err != nil {
		return result, err
	}
	if !known {
		return result, nil
	}
	clean, known, err := s.submoduleInspectClean(ctx, child, base)
	if err != nil {
		return result, err
	}
	if !known {
		return result, nil
	}
	// A refresh or checkout during the read must not make two different
	// observations look like one reliable sync result.
	afterLink, linkKnown, err := s.submoduleInspectGitlink(ctx, root, parentGitDir, relative)
	if err != nil {
		return result, err
	}
	head, headErr := s.submoduleInspectGit(ctx, child, "", append(append([]string{}, base...), "rev-parse", "--verify", "HEAD^{commit}")...)
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	if headErr == nil && linkKnown && afterLink == gitlink && strings.TrimSpace(head) == result.Hash {
		result.SyncKnown = true
		result.InSync = clean && result.Hash == gitlink
	}
	return result, nil
}

func validSubmoduleInspectPath(value string) bool {
	if value == "" || value == "." || strings.ContainsAny(value, "\\\x00") || path.Clean(value) != value || !filepath.IsLocal(filepath.FromSlash(value)) {
		return false
	}
	for _, component := range strings.Split(value, "/") {
		if strings.EqualFold(component, ".git") || strings.EqualFold(component, ".jj") {
			return false
		}
	}
	return true
}

func submoduleInspectDirectories(root, relative string) (string, bool, error) {
	current := root
	for _, component := range strings.Split(relative, "/") {
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			return current, false, nil
		}
		if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return "", false, errors.New("unsafe submodule directory")
		}
	}
	return current, true, nil
}

func submoduleInspectRegularFile(name string, optional bool) error {
	info, err := os.Lstat(name)
	if optional && errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("unsafe Git metadata file")
	}
	return nil
}

func submoduleInspectReadFile(name string, limit int64) ([]byte, error) {
	before, err := os.Lstat(name)
	if err != nil || !before.Mode().IsRegular() {
		if err != nil {
			return nil, err
		}
		return nil, errors.New("unsafe Git metadata file")
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(before, opened) {
		return nil, errors.New("unsafe Git metadata file")
	}
	content, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(content)) > limit {
		return nil, errors.New("Git metadata file is unavailable or too large")
	}
	return content, nil
}

func submoduleInspectGitDirectory(ctx context.Context, name string, scanObjects bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	info, err := os.Lstat(name)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return "", errors.New("unsafe Git metadata directory")
	}
	dir, err := filepath.EvalSymlinks(name)
	if err != nil {
		return "", errors.New("unsafe Git metadata directory")
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return "", errors.New("unsafe Git metadata directory")
	}
	if err := submoduleInspectRegularFile(filepath.Join(dir, "HEAD"), false); err != nil {
		return "", err
	}
	for _, item := range []string{"info", "objects", "objects/info"} {
		_, present, err := submoduleInspectDirectories(dir, item)
		if err != nil || item == "objects" && !present {
			return "", errors.New("unsafe Git metadata directory")
		}
	}
	for _, item := range []string{"config", "config.worktree", "index", "packed-refs", "shallow", "info/attributes", "info/exclude"} {
		if err := submoduleInspectRegularFile(filepath.Join(dir, filepath.FromSlash(item)), true); err != nil {
			return "", err
		}
	}
	for _, item := range []string{"commondir", "objects/info/alternates"} {
		if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(item))); !errors.Is(err, os.ErrNotExist) {
			return "", errors.New("unsupported Git metadata layout")
		}
	}
	for _, item := range []string{"config", "config.worktree"} {
		name := filepath.Join(dir, item)
		content, err := submoduleInspectReadFile(name, 1<<20)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || submoduleInspectInclude.Match(content) {
			return "", errors.New("unsupported Git configuration")
		}
	}
	objects := filepath.Join(dir, "objects")
	objectsInfo, err := os.Lstat(objects)
	if err != nil || objectsInfo.Mode()&os.ModeSymlink != 0 || !objectsInfo.IsDir() {
		return "", errors.New("unsafe Git object directory")
	}
	if scanObjects {
		for _, subtree := range []string{"objects", "refs", "reftable"} {
			root := filepath.Join(dir, subtree)
			if _, err := os.Lstat(root); errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err := filepath.WalkDir(root, func(_ string, entry fs.DirEntry, err error) error {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				if err != nil || entry.Type()&os.ModeSymlink != 0 {
					return errors.New("unsafe Git metadata entry")
				}
				return nil
			}); err != nil {
				return "", err
			}
		}
	}
	return dir, nil
}

func (s *gitSession) submoduleInspectConfig(ctx context.Context, root, modules, wanted string) (string, string, error) {
	out, err := s.submoduleInspectGit(ctx, root, modules, "config", "--file", "-", "--no-includes", "--null", "--get-regexp", `^submodule\..*\.(path|branch)$`)
	if err != nil {
		if ctx.Err() != nil {
			return "", "", ctx.Err()
		}
		return "", "", errors.New("submodule configuration cannot be read")
	}
	type module struct {
		path, branch string
		paths        int
	}
	configs := map[string]module{}
	for _, record := range strings.Split(out, "\x00") {
		if record == "" {
			continue
		}
		key, value, ok := strings.Cut(record, "\n")
		if !ok || !strings.HasPrefix(key, "submodule.") {
			return "", "", errors.New("invalid submodule configuration")
		}
		key = strings.TrimPrefix(key, "submodule.")
		name, field, ok := strings.Cut(key, ".")
		if !ok {
			return "", "", errors.New("invalid submodule configuration")
		}
		// A subsection may itself contain dots; the variable is the last part.
		if i := strings.LastIndex(key, "."); i >= 0 {
			name, field = key[:i], key[i+1:]
		}
		config := configs[name]
		switch field {
		case "path":
			config.path, config.paths = value, config.paths+1
		case "branch":
			config.branch = value
		}
		configs[name] = config
	}
	name, branch := "", ""
	for candidate, config := range configs {
		if config.path != wanted {
			continue
		}
		if name != "" || config.paths != 1 || !validSubmoduleInspectPath(candidate) || strings.ContainsAny(config.branch, "\x00\r\n:") || urlContainsCredentials(config.branch) {
			return "", "", errors.New("ambiguous or invalid submodule configuration")
		}
		name, branch = candidate, config.branch
	}
	if name == "" {
		return "", "", errors.New("submodule is not configured")
	}
	return name, branch, nil
}

func (s *gitSession) submoduleInspectGitlink(ctx context.Context, root, gitDir, relative string) (string, bool, error) {
	out, err := s.submoduleInspectGit(ctx, root, "", "--git-dir="+gitDir, "--work-tree="+root, "--literal-pathspecs", "ls-files", "--stage", "-z", "--", relative)
	if err != nil {
		if ctx.Err() != nil {
			return "", false, ctx.Err()
		}
		return "", false, nil
	}
	var oid string
	for _, record := range strings.Split(out, "\x00") {
		if record == "" {
			continue
		}
		meta, name, ok := strings.Cut(record, "\t")
		fields := strings.Fields(meta)
		if !ok || name != relative || len(fields) != 3 || fields[0] != "160000" || fields[2] != "0" || !fileRecoveryOID(fields[1]) || oid != "" {
			return "", false, nil
		}
		oid = fields[1]
	}
	return oid, oid != "", nil
}

func (s *gitSession) submoduleInspectClean(ctx context.Context, child string, base []string) (bool, bool, error) {
	args := append(append([]string{}, base...), "ls-files", "--stage", "-z")
	out, err := s.submoduleInspectGit(ctx, child, "", args...)
	if err != nil {
		return false, false, ctx.Err()
	}
	var names strings.Builder
	for _, record := range strings.Split(out, "\x00") {
		if record == "" {
			continue
		}
		meta, name, ok := strings.Cut(record, "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 3 || name == "" || fields[0] == "160000" {
			// Do not run nested repositories or their configured filters.
			return false, false, nil
		}
		names.WriteString(name)
		names.WriteByte(0)
	}
	if names.Len() > 0 {
		args = append(append([]string{}, base...), "check-attr", "--stdin", "-z", "filter")
		attrs, err := s.submoduleInspectGit(ctx, child, names.String(), args...)
		if err != nil {
			return false, false, ctx.Err()
		}
		parts := strings.Split(attrs, "\x00")
		if len(parts) == 0 || parts[len(parts)-1] != "" || (len(parts)-1)%3 != 0 {
			return false, false, nil
		}
		for i := 0; i+2 < len(parts); i += 3 {
			if parts[i+1] != "filter" || parts[i+2] != "unspecified" && parts[i+2] != "unset" {
				// A clean/process filter can execute arbitrary code or use the
				// network. Its effect cannot safely be inferred here.
				return false, false, nil
			}
		}
	}
	args = append(append([]string{}, base...), "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignore-submodules=none")
	status, err := s.submoduleInspectGit(ctx, child, "", args...)
	if err != nil {
		return false, false, ctx.Err()
	}
	return status == "", true, nil
}

func (s *gitSession) submoduleInspectGit(ctx context.Context, dir, stdin string, args ...string) (string, error) {
	argv := []string{"git", "--no-pager", "--no-optional-locks", "--no-replace-objects", "-c", "core.fsmonitor=false", "-c", "core.attributesFile=" + os.DevNull, "-c", "core.hooksPath=" + os.DevNull, "-c", "protocol.allow=never"}
	argv = append(argv, args...)
	command, err := s.commandContext(ctx, argv)
	if err != nil {
		return "", errors.New("cannot start read-only Git inspection")
	}
	command.DontLog()
	cmd := command.GetCmd()
	cmd.Dir = dir
	env := cmd.Env
	if env == nil {
		env = os.Environ()
	}
	clean := make([]string, 0, len(env)+8)
	for _, item := range env {
		key, _, _ := strings.Cut(item, "=")
		upper := strings.ToUpper(key)
		if strings.HasPrefix(upper, "GIT_") || upper == "LC_ALL" || upper == "SSH_ASKPASS" {
			continue
		}
		clean = append(clean, item)
	}
	cmd.Env = append(clean, "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_NO_LAZY_FETCH=1", "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL=", "GIT_ATTR_NOSYSTEM=1")
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	stdout, _, err := command.RunWithOutputs()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", errors.New("read-only Git inspection failed")
	}
	return stdout, nil
}
