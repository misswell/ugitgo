package repository

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

// ProfessionalFileLFSSession is an optional capability for single-file LFS
// actions. It never stages changes or initializes LFS in the repository.
type ProfessionalFileLFSSession interface {
	ProfessionalLFSLock(context.Context, string, string, bool) error
	ProfessionalLFSTrack(context.Context, string, bool) error
}

// Restrict patterns to portable literal names. This keeps both track and
// untrack from interpreting a filename as a glob or an attributes directive.
func professionalLFSLiteralPath(name string) bool {
	if name == "" || path.Clean(name) != name || path.IsAbs(name) {
		return false
	}
	if strings.EqualFold(path.Base(name), ".gitattributes") {
		return false
	}
	for _, component := range strings.Split(name, "/") {
		if component == "" || component == "." || component == ".." || strings.EqualFold(component, ".git") {
			return false
		}
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("/._-", r)) {
			return false
		}
	}
	return true
}

func (s *gitSession) professionalLFSPath(name string) error {
	if s.remote != nil || s.sshClient != nil || isWSLDir(s.git.RepoPaths.WorktreePath()) {
		return fmt.Errorf("LFS file actions require a local Git worktree")
	}
	if !professionalLFSLiteralPath(name) {
		return fmt.Errorf("unsupported LFS file path")
	}
	if _, err := exec.LookPath("git-lfs"); err != nil {
		return fmt.Errorf("git-lfs is unavailable: %w", err)
	}
	root := s.git.RepoPaths.WorktreePath()
	current := root
	parts := strings.Split(name, "/")
	for i, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil {
			return fmt.Errorf("inspect LFS path: %w", err)
		}
		if info.Mode()&os.ModeSymlink != 0 || (i < len(parts)-1 && !info.IsDir()) || (i == len(parts)-1 && !info.Mode().IsRegular()) {
			return fmt.Errorf("LFS file path must contain no symlinks and name a regular file")
		}
	}
	return nil
}

func (s *gitSession) professionalLFSRun(ctx context.Context, args ...string) (string, error) {
	command, err := s.commandContext(ctx, append([]string{"git", "lfs"}, args...))
	if err != nil {
		return "", err
	}
	cmd := command.GetCmd()
	cmd.Env = append(cmd.Environ(), "GIT_TERMINAL_PROMPT=0")
	// commandContext already creates a process group for cancellation. A PTY
	// would also create a session and conflicts with Setpgid on Unix. LFS
	// actions are non-interactive and use configured credential helpers.
	return s.runWithOutputContext(ctx, command)
}

// ProfessionalLFSLock never forces an unlock. Git LFS checks ownership and
// clean status on the server and refuses a dirty worktree for unlock.
func (s *gitSession) ProfessionalLFSLock(ctx context.Context, name, remote string, unlock bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.professionalLFSPath(name); err != nil {
		return err
	}
	if remote == "" || strings.HasPrefix(remote, "-") || strings.ContainsAny(remote, "\x00\r\n") {
		return fmt.Errorf("an explicit remote is required")
	}
	command, err := s.commandContext(ctx, []string{"git", "remote", "get-url", "--", remote})
	if err != nil {
		return err
	}
	if _, err = s.runWithOutputContext(ctx, command); err != nil {
		return fmt.Errorf("LFS remote is unavailable: %w", err)
	}
	action := "lock"
	if unlock {
		action = "unlock"
	}
	if _, err = s.professionalLFSRun(ctx, action, "--remote="+remote, "--", name); err != nil {
		return fmt.Errorf("git lfs %s failed: %w", action, err)
	}
	return nil
}

// ProfessionalLFSTrack modifies only an exact literal rule in the root
// .gitattributes. Existing staged, unstaged, untracked, or symlinked attribute
// files are refused. Git LFS does not stage files or rewrite their content.
func (s *gitSession) ProfessionalLFSTrack(ctx context.Context, name string, track bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	unlock := s.lockWorktreeMutation()
	defer unlock()
	if err := s.professionalLFSPath(name); err != nil {
		return err
	}
	attrs := filepath.Join(s.git.RepoPaths.WorktreePath(), ".gitattributes")
	info, statErr := os.Lstat(attrs)
	if statErr != nil && !os.IsNotExist(statErr) {
		return statErr
	}
	if statErr == nil && (!info.Mode().IsRegular() || info.Size() > 1024*1024) {
		return fmt.Errorf(".gitattributes must be a regular file smaller than 1 MiB")
	}
	tracked, err := s.commandContext(ctx, []string{"git", "ls-files", "--error-unmatch", "--", ".gitattributes"})
	if err != nil {
		return err
	}
	_, trackedErr := s.runWithOutputContext(ctx, tracked)
	if err := ctx.Err(); err != nil {
		return err
	}
	if (statErr == nil) != (trackedErr == nil) {
		return fmt.Errorf(".gitattributes is untracked or missing from the worktree")
	}
	if statErr == nil {
		// Status can hide working-tree edits under assume-unchanged or
		// skip-worktree. Compare bytes with the index independently.
		data, readErr := os.ReadFile(attrs)
		if readErr != nil {
			return readErr
		}
		show, showErr := s.commandContext(ctx, []string{"git", "show", ":.gitattributes"})
		if showErr != nil {
			return showErr
		}
		indexed, showErr := s.runWithOutputContext(ctx, show)
		if showErr != nil || string(data) != indexed {
			return fmt.Errorf(".gitattributes differs from the index")
		}
	}
	command, err := s.commandContext(ctx, []string{"git", "--no-optional-locks", "status", "--porcelain=v1", "--untracked-files=all", "--", ".gitattributes"})
	if err != nil {
		return err
	}
	status, err := s.runWithOutputContext(ctx, command)
	if err != nil {
		return fmt.Errorf("check .gitattributes: %w", err)
	}
	if status != "" {
		return fmt.Errorf(".gitattributes has staged, unstaged, or untracked changes")
	}
	// Never let git-lfs rewrite a same-path rule that carries other user
	// attributes, including duplicate or quoted variants of the pattern.
	exact := name + " filter=lfs diff=lfs merge=lfs -text"
	count := 0
	if statErr == nil {
		data, err := os.ReadFile(attrs)
		if err != nil {
			return fmt.Errorf("read .gitattributes: %w", err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSuffix(line, "\r")
			fields := strings.Fields(line)
			if len(fields) == 0 {
				continue
			}
			pattern := strings.Trim(fields[0], "\"")
			if pattern != name && pattern != "/"+name {
				continue
			}
			if line != exact {
				return fmt.Errorf("existing same-file attributes must be preserved")
			}
			count++
		}
	}
	if count > 1 || (!track && count != 1) {
		return fmt.Errorf("no unique exact LFS tracking rule for this file")
	}
	args := []string{"untrack", "--", name}
	if track {
		args = []string{"track", "--filename", "--", name}
	}
	if _, err := s.professionalLFSRun(ctx, args...); err != nil {
		return fmt.Errorf("change LFS tracking rule: %w", err)
	}
	if track {
		data, err := os.ReadFile(attrs)
		if err != nil {
			return fmt.Errorf("verify LFS tracking rule: %w", err)
		}
		exact := name + " filter=lfs diff=lfs merge=lfs -text"
		found := false
		for _, line := range strings.Split(string(data), "\n") {
			if strings.TrimSuffix(line, "\r") == exact {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("no exact LFS rule was added; another rule may already cover this file")
		}
	}
	return nil
}
