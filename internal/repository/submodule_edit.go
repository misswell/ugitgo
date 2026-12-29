package repository

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// SubmoduleEdit contains the displayed old values and the desired new values.
// URL is compared with the redacted value shown by the repository snapshot.
type SubmoduleEdit struct {
	Path, URL, Branch          string
	NewPath, NewURL, NewBranch string
}

// EditSubmodule edits a directly configured local submodule. A path move is a
// Git move; URL and branch changes remain unstaged in .gitmodules.
func (s *gitSession) EditSubmodule(ctx context.Context, edit SubmoduleEdit) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !validSubmoduleInspectPath(edit.Path) || !validSubmoduleInspectPath(edit.NewPath) {
		return errors.New("invalid submodule path")
	}
	if path.Dir(edit.Path) != path.Dir(edit.NewPath) {
		return errors.New("the new submodule path must have the same parent directory")
	}
	if strings.TrimSpace(edit.NewURL) == "" || strings.HasPrefix(edit.NewURL, "-") || strings.ContainsAny(edit.NewURL, "\x00\r\n") {
		return errors.New("invalid submodule URL")
	}
	if edit.NewURL != edit.URL && urlContainsCredentials(edit.NewURL) {
		return ErrCredentialsInURL
	}
	if strings.ContainsAny(edit.NewBranch, "\x00\r\n") {
		return errors.New("invalid submodule branch")
	}
	if s == nil || s.git == nil || s.remote != nil || s.sshClient != nil || s.location.IsRemote() {
		return errors.New("submodule editing requires a local Git repository")
	}
	unlock := s.lockWorktreeMutation()
	defer unlock()
	inspection, err := s.InspectSubmodule(ctx, edit.Path)
	if err != nil {
		return fmt.Errorf("inspect submodule before editing: %w", err)
	}
	if !inspection.Initialized && (edit.Path != edit.NewPath || edit.URL != edit.NewURL) {
		return errors.New("initialize the submodule before moving it or changing its URL")
	}
	root, err := filepath.EvalSymlinks(s.git.RepoPaths.WorktreePath())
	if err != nil || !filepath.IsAbs(root) {
		return errors.New("cannot resolve the repository working tree")
	}
	gitDir, err := submoduleInspectGitDirectory(ctx, s.git.RepoPaths.WorktreeGitDirPath(), false)
	if err != nil {
		return err
	}
	modules := filepath.Join(root, ".gitmodules")
	content, err := submoduleInspectReadFile(modules, 4<<20)
	if err != nil {
		return errors.New("submodule configuration is unavailable or unsafe")
	}
	name, currentURL, currentBranch, err := s.submoduleEditConfig(ctx, root, string(content), edit.Path, edit.NewPath)
	if err != nil {
		return err
	}
	if strings.ContainsAny(currentURL, "\x00\r\n") {
		return errors.New("invalid existing submodule URL")
	}
	if RedactSecrets(currentURL) != edit.URL || currentBranch != edit.Branch || inspection.Branch != edit.Branch {
		return errors.New("submodule settings changed; refresh before editing")
	}
	if edit.NewBranch != "" && edit.NewBranch != "." {
		out, err := s.submoduleInspectGit(ctx, root, "", "check-ref-format", "--branch", edit.NewBranch)
		if err != nil || strings.TrimSuffix(out, "\n") != edit.NewBranch {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return errors.New("invalid submodule branch")
		}
	}
	move := edit.Path != edit.NewPath
	urlChange := edit.URL != edit.NewURL
	branchChange := edit.Branch != edit.NewBranch
	if !move && !urlChange && !branchChange {
		return nil
	}
	if RedactSecrets(string(content)) != string(content) || submoduleInspectInclude.Match(content) {
		return errors.New("submodule configuration contains credentials or unsupported includes")
	}
	if move || urlChange {
		childGitDir := filepath.Join(root, filepath.FromSlash(edit.Path), ".git")
		if info, err := os.Lstat(childGitDir); err == nil && info.Mode().IsRegular() {
			childGitDir = filepath.Join(gitDir, "modules", filepath.FromSlash(name))
		}
		for _, config := range []string{filepath.Join(gitDir, "config"), filepath.Join(childGitDir, "config")} {
			data, err := submoduleInspectReadFile(config, 1<<20)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil || RedactSecrets(string(data)) != string(data) {
				return errors.New("Git configuration contains credentials or is unsafe to rewrite")
			}
		}
	}
	// Git takes its own index and configuration locks. A failure after a write
	// is reported without attempting a rollback.
	if err := s.submoduleEditPreflight(ctx, root, gitDir, edit, content); err != nil {
		return err
	}
	changed := false
	failed := func(what string) error {
		if ctx.Err() != nil {
			return fmt.Errorf("%s interrupted; inspect the working tree and index before retrying: %w", what, ctx.Err())
		}
		if changed {
			return fmt.Errorf("%s failed after another change; inspect the working tree and index before retrying", what)
		}
		return fmt.Errorf("%s failed; inspect the working tree and index before retrying", what)
	}
	if move {
		_, err = s.submoduleInspectGit(ctx, root, "", "--git-dir="+gitDir, "--work-tree="+root,
			"--literal-pathspecs", "mv", "--", edit.Path, edit.NewPath)
		if err != nil {
			return failed("moving the submodule")
		}
		changed = true
	}
	if urlChange {
		_, err = s.submoduleInspectGit(ctx, root, "", "config", "--file", modules, "--replace-all", "--", "submodule."+name+".url", edit.NewURL)
		if err != nil {
			return failed("updating the submodule URL")
		}
		changed = true
		// sync copies the configured URL locally; it does not fetch or contact
		// a remote. The shared command wrapper disables Git transports.
		_, err = s.submoduleInspectGit(ctx, root, "", "--literal-pathspecs", "-c", "submodule.recurse=false", "submodule", "sync", "--", edit.NewPath)
		if err != nil {
			return failed("synchronizing the submodule URL")
		}
	}
	if branchChange {
		args := []string{"config", "--file", modules}
		if edit.NewBranch == "" {
			args = append(args, "--unset-all", "--", "submodule."+name+".branch")
		} else {
			args = append(args, "--replace-all", "--", "submodule."+name+".branch", edit.NewBranch)
		}
		if _, err := s.submoduleInspectGit(ctx, root, "", args...); err != nil {
			return failed("updating the submodule branch")
		}
	}
	return nil
}

func (s *gitSession) submoduleEditConfig(ctx context.Context, root, content, wanted, destination string) (string, string, string, error) {
	out, err := s.submoduleInspectGit(ctx, root, content, "config", "--file", "-", "--no-includes", "--null", "--get-regexp", `^submodule\..*\.(path|url|branch)$`)
	if err != nil {
		if ctx.Err() != nil {
			return "", "", "", ctx.Err()
		}
		return "", "", "", errors.New("cannot read submodule configuration")
	}
	type entry struct {
		path, url, branch     string
		paths, urls, branches int
	}
	entries := map[string]entry{}
	for _, record := range strings.Split(out, "\x00") {
		if record == "" {
			continue
		}
		key, value, ok := strings.Cut(record, "\n")
		key = strings.TrimPrefix(key, "submodule.")
		i := strings.LastIndex(key, ".")
		if !ok || i <= 0 {
			return "", "", "", errors.New("invalid submodule configuration")
		}
		name, field := key[:i], key[i+1:]
		item := entries[name]
		switch field {
		case "path":
			item.path, item.paths = value, item.paths+1
		case "url":
			item.url, item.urls = value, item.urls+1
		case "branch":
			item.branch, item.branches = value, item.branches+1
		}
		entries[name] = item
	}
	var name string
	var selected entry
	for candidate, item := range entries {
		if item.paths > 1 || item.urls > 1 || item.branches > 1 {
			return "", "", "", errors.New("ambiguous submodule configuration")
		}
		if item.path != "" && item.path != wanted && (strings.HasPrefix(wanted, item.path+"/") || strings.HasPrefix(item.path, wanted+"/") ||
			wanted != destination && (item.path == destination || strings.HasPrefix(destination, item.path+"/") || strings.HasPrefix(item.path, destination+"/"))) {
			return "", "", "", errors.New("submodule paths overlap another configured submodule")
		}
		if item.path == wanted {
			if name != "" || item.paths != 1 || item.urls != 1 || !validSubmoduleInspectPath(candidate) || strings.ContainsAny(candidate, "\r\n\x00") {
				return "", "", "", errors.New("ambiguous submodule configuration")
			}
			name, selected = candidate, item
		}
	}
	if name == "" {
		return "", "", "", errors.New("submodule is not configured")
	}
	return name, selected.url, selected.branch, nil
}

func (s *gitSession) submoduleEditPreflight(ctx context.Context, root, gitDir string, edit SubmoduleEdit, original []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	fail := func(message string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		return errors.New(message)
	}
	modules := filepath.Join(root, ".gitmodules")
	current, err := submoduleInspectReadFile(modules, 4<<20)
	if err != nil || !bytes.Equal(current, original) {
		return fail("submodule configuration changed; refresh before editing")
	}
	for _, lock := range []string{modules + ".lock", filepath.Join(gitDir, "index.lock")} {
		if _, err := os.Lstat(lock); !errors.Is(err, os.ErrNotExist) {
			return errors.New("repository configuration or index is locked")
		}
	}
	prefix := []string{"--git-dir=" + gitDir, "--work-tree=" + root, "--literal-pathspecs"}
	index, err := s.submoduleInspectGit(ctx, root, "", append(append([]string{}, prefix...), "ls-files", "--stage", "-z", "--", ".gitmodules")...)
	if err != nil {
		return fail("cannot check the .gitmodules index entry")
	}
	stage, name, ok := strings.Cut(strings.TrimSuffix(index, "\x00"), "\t")
	parts := strings.Fields(stage)
	if !ok || name != ".gitmodules" || len(parts) != 3 || (parts[0] != "100644" && parts[0] != "100755") || parts[2] != "0" || !fileRecoveryOID(parts[1]) {
		return errors.New(".gitmodules is missing or conflicted in the index")
	}
	info, err := os.Lstat(modules)
	if err != nil || !info.Mode().IsRegular() || (info.Mode().Perm()&0o111 != 0) != (parts[0] == "100755") {
		return errors.New(".gitmodules has working-tree mode changes")
	}
	head, err := s.submoduleInspectGit(ctx, root, "", append(append([]string{}, prefix...), "ls-tree", "-z", "HEAD", "--", ".gitmodules")...)
	if err != nil {
		return fail("cannot check the committed .gitmodules")
	}
	wantHead := parts[0] + " blob " + parts[1] + "\t.gitmodules\x00"
	if head != wantHead {
		return errors.New(".gitmodules has staged changes")
	}
	blob, err := s.submoduleInspectGit(ctx, root, "", append(append([]string{}, prefix...), "cat-file", "blob", parts[1])...)
	if err != nil || !bytes.Equal([]byte(blob), original) {
		return fail(".gitmodules has working-tree changes")
	}
	flags, err := s.submoduleInspectGit(ctx, root, "", append(append([]string{}, prefix...), "ls-files", "-v", "-z", "--", ".gitmodules")...)
	if err != nil || flags != "H .gitmodules\x00" {
		return fail(".gitmodules has unsupported index flags")
	}
	attrs, err := s.submoduleInspectGit(ctx, root, "", append(append([]string{}, prefix...), "check-attr", "-z", "filter", "--", ".gitmodules")...)
	fields := strings.Split(attrs, "\x00")
	if err != nil || len(fields) != 4 || fields[0] != ".gitmodules" || fields[1] != "filter" || fields[2] != "unspecified" && fields[2] != "unset" || fields[3] != "" {
		return fail(".gitmodules uses an unsupported filter")
	}
	_, known, err := s.submoduleInspectGitlink(ctx, root, gitDir, edit.Path)
	if err != nil {
		return err
	}
	if !known {
		return errors.New("submodule gitlink is missing or conflicted")
	}
	if edit.Path == edit.NewPath {
		return nil
	}
	parent := path.Dir(edit.NewPath)
	if parent != "." {
		if _, present, err := submoduleInspectDirectories(root, parent); err != nil || !present {
			return errors.New("the destination parent directory is unavailable or unsafe")
		}
	}
	if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(edit.NewPath))); !errors.Is(err, os.ErrNotExist) {
		return errors.New("the destination already exists or is inaccessible")
	}
	tracked, err := s.submoduleInspectGit(ctx, root, "", append(append([]string{}, prefix...), "ls-files", "-z", "--", edit.NewPath)...)
	if err != nil || tracked != "" {
		return fail("the destination conflicts with an indexed path")
	}
	return nil
}
