//go:build unix

package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/executil"
	"golang.org/x/sys/unix"
)

// Neither an inherited GIT_DIR nor an external template or hooks directory
// may redirect writes. Use the application's tool PATH, excluding relative
// entries that would resolve against the newly selected folder.
func professionalLFSEnv(root string) []string {
	var paths []string
	for _, path := range filepath.SplitList(os.Getenv("PATH")) {
		if filepath.IsAbs(path) {
			paths = append(paths, path)
		}
	}
	env := []string{"PATH=" + strings.Join(paths, ":"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0"}
	if root != "" {
		gitDir := filepath.Join(root, ".git")
		env = append(env, "HOME="+gitDir, "GIT_DIR="+gitDir, "GIT_WORK_TREE="+root)
	}
	return env
}

func professionalLFSTool(ctx context.Context) (string, error) {
	tool, err := exec.LookPath("git-lfs")
	if err != nil || !filepath.IsAbs(tool) {
		return "", professionalCreationProblem(professionalLFSMissing)
	}
	check, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := executil.CommandContext(check, tool, "version")
	cmd.Dir, cmd.Env = "/", professionalLFSEnv("")
	if output, err := cmd.Output(); err != nil || !strings.HasPrefix(strings.TrimSpace(string(output)), "git-lfs/") {
		return "", professionalCreationProblem(professionalLFSMissing)
	}
	return tool, nil
}

func professionalCreateLFSRepository(ctx context.Context, path string, files map[string]string) (bool, func(bool), error) {
	noop := func(bool) {}
	for _, part := range strings.Split(filepath.Clean(path), "/") {
		if strings.EqualFold(part, ".git") {
			return false, noop, professionalCreationProblem(professionalLFSFreshOnly)
		}
	}
	tool, err := professionalLFSTool(ctx)
	if err != nil {
		return false, noop, err
	}
	git, err := exec.LookPath("git")
	if err != nil || !filepath.IsAbs(git) {
		return false, noop, professionalCreationProblem(professionalLFSMissing)
	}
	if err := ctx.Err(); err != nil {
		return false, noop, err
	}
	var dir *os.File
	cleanup, err := professionalPrepareTarget(path, true, &dir)
	if err != nil {
		return false, cleanup, err
	}
	defer dir.Close()
	started := false
	err = professionalWriteInitialFiles(dir, files, true, func() error {
		if err := ctx.Err(); err != nil {
			return professionalPreserveInitialFilesError{err}
		}
		if err := unix.Mkdirat(int(dir.Fd()), ".git", 0700); err != nil {
			return err
		}
		started = true
		gitDir, err := professionalSafeDirectory(filepath.Join(dir.Name(), ".git"), false)
		if err != nil {
			return professionalStartedInitError{err}
		}
		defer gitDir.Close()
		if err := unix.Mkdirat(int(gitDir.Fd()), "hooks", 0700); err != nil {
			return professionalStartedInitError{err}
		}
		// Use a private, empty Git directory and no user templates. Never
		// force existing hooks or run a global git-lfs installation.
		run := func(program string, args ...string) error {
			for _, held := range []*os.File{dir, gitDir} {
				current, err := professionalSafeDirectory(held.Name(), false)
				if err != nil {
					return err
				}
				a, errA := held.Stat()
				b, errB := current.Stat()
				current.Close()
				if errA != nil || errB != nil || !os.SameFile(a, b) {
					return professionalCreationProblem(professionalLFSFreshOnly)
				}
			}
			cmd := executil.CommandContext(ctx, program, args...)
			cmd.Dir, cmd.Env = dir.Name(), professionalLFSEnv(dir.Name())
			return cmd.Run()
		}
		if err := run(git, "init", "--template="); err != nil {
			return professionalStartedInitError{err}
		}
		if err := run(tool, "install", "--local"); err != nil {
			return professionalStartedInitError{professionalCreationProblem(professionalLFSInstallFailed)}
		}
		return nil
	})
	return started, cleanup, err
}
