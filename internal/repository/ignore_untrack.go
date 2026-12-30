package repository

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// IgnoreUntrackSession previews a bounded operation and applies only that preview.
type IgnoreUntrackSession interface {
	PreviewIgnoreUntrack(context.Context, string, bool) (IgnoreUntrackPlan, error)
	ApplyIgnoreUntrack(context.Context, IgnoreUntrackPlan) error
}

type IgnoreUntrackPlan struct {
	Path               string
	Extension          bool
	Rule               string
	Tracked, Untracked []string
	index              selectedIndexFingerprint
	head               string
	contents           [32]byte
	ignore             []byte
	ignoreExists       bool
	ignoreMode         os.FileMode
}

// readIgnoreFile refuses symlinks and checks that the opened file is the one inspected.
func readIgnoreFile(name string) ([]byte, bool, os.FileMode, error) {
	info, err := os.Lstat(name)
	if os.IsNotExist(err) {
		return nil, false, 0644, nil
	}
	if err != nil {
		return nil, false, 0, err
	}
	if !info.Mode().IsRegular() {
		return nil, false, 0, fmt.Errorf(".gitignore is not a regular file")
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, false, 0, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, false, 0, err
	}
	if !os.SameFile(info, opened) {
		return nil, false, 0, fmt.Errorf(".gitignore changed while opening")
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, false, 0, err
	}
	end, err := f.Stat()
	if err != nil || info.Size() != end.Size() || !info.ModTime().Equal(end.ModTime()) {
		return nil, false, 0, fmt.Errorf(".gitignore changed while reading")
	}
	return data, true, info.Mode().Perm(), nil
}

func (s *gitSession) PreviewIgnoreUntrack(ctx context.Context, name string, extension bool) (IgnoreUntrackPlan, error) {
	var p IgnoreUntrackPlan
	if s.remote != nil || s.sshClient != nil || s.jj != nil && s.jj.enabled() {
		return p, fmt.Errorf("requires a local Git workspace")
	}
	if !filepath.IsLocal(name) || strings.HasPrefix(name, ":") || strings.ContainsAny(name, "\\\r\n\x00") || name == ".gitignore" {
		return p, fmt.Errorf("invalid file path")
	}
	ext := path.Ext(name)
	if extension {
		if len(ext) < 2 || strings.Trim(ext[1:], "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-") != "" {
			return p, fmt.Errorf("unsupported file extension")
		}
		p.Rule = "*" + ext
	} else {
		p.Rule = ignoreRule(name)
	}
	p.Path, p.Extension = name, extension
	var err error
	p.index, err = s.captureSelectedIndex(ctx)
	if err != nil {
		return p, err
	}
	if !p.index.exists {
		return p, fmt.Errorf("Git index is missing")
	}
	p.head, err = s.selectedCurrentHead(ctx)
	if err != nil {
		return p, err
	}
	listing, err := s.selectedGit(ctx, nil, "--no-optional-locks", "ls-files", "--stage", "-z")
	if err != nil {
		return p, err
	}
	found := false
	for _, rec := range strings.Split(listing, "\x00") {
		if rec == "" {
			continue
		}
		meta, file, ok := strings.Cut(rec, "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 3 {
			return p, fmt.Errorf("invalid Git index entry")
		}
		if file != name && (!extension || path.Ext(file) != ext) {
			continue
		}
		if file == ".gitignore" || !filepath.IsLocal(file) || strings.HasPrefix(file, ":") || strings.ContainsAny(file, "\\\r\n") || fields[2] != "0" || fields[0] != "100644" && fields[0] != "100755" {
			return p, fmt.Errorf("unsupported or conflicted path: %q", file)
		}
		p.Tracked = append(p.Tracked, file)
		found = found || file == name
	}
	if !found {
		return p, fmt.Errorf("selected file is no longer tracked")
	}
	slices.Sort(p.Tracked)
	if len(p.Tracked) > 1000 {
		return p, fmt.Errorf("too many files to confirm")
	}
	stagedPaths := append([]string(nil), p.Tracked...)
	stagedPaths = append(stagedPaths, ".gitignore")
	args := append([]string{"--no-optional-locks", "--literal-pathspecs", "diff", "--cached", "--name-only", "-z", "--no-renames", "--"}, stagedPaths...)
	staged, err := s.selectedGit(ctx, nil, args...)
	if err != nil {
		return p, err
	}
	if staged != "" {
		return p, fmt.Errorf("affected files or .gitignore have staged changes")
	}
	flags, err := s.selectedGit(ctx, nil, append([]string{"--no-optional-locks", "--literal-pathspecs", "ls-files", "-v", "-z", "--"}, p.Tracked...)...)
	if err != nil {
		return p, err
	}
	for _, rec := range strings.Split(flags, "\x00") {
		if rec != "" && (len(rec) < 3 || rec[:2] != "H ") {
			return p, fmt.Errorf("unsupported index flags: %q", rec)
		}
	}
	if extension {
		others, err := s.selectedGit(ctx, nil, "--no-optional-locks", "ls-files", "--others", "--exclude-standard", "-z")
		if err != nil {
			return p, err
		}
		for _, file := range strings.Split(others, "\x00") {
			if file != "" && ignoreExtensionMatches(file, ext) {
				if strings.ContainsAny(file, "\r\n") {
					return p, fmt.Errorf("unsupported untracked path")
				}
				p.Untracked = append(p.Untracked, file)
			}
		}
		slices.Sort(p.Untracked)
		if len(p.Untracked) > 1000 {
			return p, fmt.Errorf("too many files to confirm")
		}
	}
	root := s.git.RepoPaths.WorktreePath()
	p.ignore, p.ignoreExists, p.ignoreMode, err = readIgnoreFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		return p, err
	}
	// Hash each target to reject edits between confirmation and execution. OpenRoot
	// prevents a malicious parent symlink from escaping the checkout.
	dir, err := os.OpenRoot(root)
	if err != nil {
		return p, err
	}
	defer dir.Close()
	h := sha256.New()
	for _, file := range p.Tracked {
		info, err := dir.Lstat(file)
		if err != nil || !info.Mode().IsRegular() {
			return p, fmt.Errorf("affected path must be a regular file: %q", file)
		}
		f, err := dir.Open(file)
		if err != nil {
			return p, err
		}
		opened, err := f.Stat()
		if err != nil || !os.SameFile(info, opened) {
			f.Close()
			return p, fmt.Errorf("file changed while opening: %q", file)
		}
		_, err = io.Copy(h, f)
		after, statErr := f.Stat()
		closeErr := f.Close()
		if err != nil {
			return p, err
		}
		if statErr != nil || info.Size() != after.Size() || !info.ModTime().Equal(after.ModTime()) {
			return p, fmt.Errorf("file changed while reading: %q", file)
		}
		if closeErr != nil {
			return p, closeErr
		}
		fmt.Fprintf(h, "\x00%s\x00%d\x00%d\x00", file, info.Size(), info.ModTime().UnixNano())
	}
	copy(p.contents[:], h.Sum(nil))
	return p, nil
}

// An unanchored ignore pattern also matches directory components.
func ignoreExtensionMatches(name, ext string) bool {
	for _, component := range strings.Split(name, "/") {
		if path.Ext(component) == ext {
			return true
		}
	}
	return false
}

func equalIgnoreUntrack(a, b IgnoreUntrackPlan) bool {
	return a.Path == b.Path && a.Extension == b.Extension && a.Rule == b.Rule && slices.Equal(a.Tracked, b.Tracked) && slices.Equal(a.Untracked, b.Untracked) && a.index.equal(b.index) && a.head == b.head && a.contents == b.contents && a.ignoreExists == b.ignoreExists && a.ignoreMode == b.ignoreMode && slices.Equal(a.ignore, b.ignore)
}

// replaceIgnoreFile writes a temporary sibling and checks the old file before rename.
func replaceIgnoreFile(name string, before []byte, exists bool, mode os.FileMode, after []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), ".ugitgo-ignore-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err = tmp.Chmod(mode); err == nil {
		_, err = tmp.Write(after)
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	current, present, currentMode, err := readIgnoreFile(name)
	if err != nil {
		return err
	}
	if present != exists || present && (currentMode != mode || !slices.Equal(current, before)) {
		return fmt.Errorf(".gitignore changed concurrently")
	}
	return os.Rename(tmp.Name(), name)
}

func (s *gitSession) ApplyIgnoreUntrack(ctx context.Context, plan IgnoreUntrackPlan) error {
	unlock := s.lockWorktreeMutation()
	defer unlock()
	current, err := s.PreviewIgnoreUntrack(ctx, plan.Path, plan.Extension)
	if err != nil {
		return err
	}
	if !equalIgnoreUntrack(plan, current) {
		return fmt.Errorf("workspace changed since confirmation")
	}
	// Own Git's index lock for the final validation and prepare the removal in it.
	indexLock := plan.index.path + ".lock"
	f, err := os.OpenFile(indexLock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer os.Remove(indexLock)
	indexInfo, err := os.Stat(plan.index.path)
	if err != nil {
		f.Close()
		return err
	}
	if err = f.Chmod(indexInfo.Mode().Perm()); err != nil {
		f.Close()
		return err
	}
	indexData, err := os.ReadFile(plan.index.path)
	if err == nil {
		_, err = f.Write(indexData)
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	current, err = s.PreviewIgnoreUntrack(ctx, plan.Path, plan.Extension)
	if err != nil {
		return err
	}
	if !equalIgnoreUntrack(plan, current) {
		return fmt.Errorf("workspace changed since confirmation")
	}
	ignoreName := filepath.Join(s.git.RepoPaths.WorktreePath(), ".gitignore")
	updated := append([]byte(nil), plan.ignore...)
	if len(updated) > 0 && updated[len(updated)-1] != '\n' {
		updated = append(updated, '\n')
	}
	updated = append(updated, []byte(plan.Rule+"\n")...)
	if err = replaceIgnoreFile(ignoreName, plan.ignore, plan.ignoreExists, plan.ignoreMode, updated); err != nil {
		return err
	}
	// A writer may have changed a target while the rule was being installed.
	// The new rule naturally changes the untracked listing, so compare the
	// remaining preview fields separately before removing anything.
	afterRule, checkErr := s.PreviewIgnoreUntrack(ctx, plan.Path, plan.Extension)
	if checkErr == nil && (!afterRule.index.equal(plan.index) || afterRule.head != plan.head || afterRule.contents != plan.contents || !slices.Equal(afterRule.Tracked, plan.Tracked) || !afterRule.ignoreExists || afterRule.ignoreMode != plan.ignoreMode || !slices.Equal(afterRule.ignore, updated)) {
		checkErr = fmt.Errorf("workspace changed while applying the ignore rule")
	}
	// Check the rule actually ignores every selected path, including when a
	// nested .gitignore overrides the root rule.
	var matched string
	err = checkErr
	if err == nil {
		command, commandErr := s.commandContext(ctx, []string{"git", "check-ignore", "--no-index", "-z", "--stdin"})
		if commandErr != nil {
			err = commandErr
		} else {
			command.GetCmd().Stdin = strings.NewReader(strings.Join(plan.Tracked, "\x00") + "\x00")
			matched, err = s.runWithOutputContext(ctx, command)
		}
	}
	if err == nil {
		matchedPaths := selectedPathSet(matched)
		if len(matchedPaths) != len(plan.Tracked) {
			err = fmt.Errorf("the ignore rule is overridden for an affected file")
		} else {
			for _, name := range plan.Tracked {
				if !matchedPaths[name] {
					err = fmt.Errorf("the ignore rule is overridden for %q", name)
					break
				}
			}
		}
	}
	if err == nil {
		var before string
		before, err = s.selectedGit(ctx, nil, "--no-optional-locks", "ls-files", "--stage", "-z")
		if err == nil {
			args := append([]string{"--literal-pathspecs", "rm", "--cached", "--quiet", "--"}, plan.Tracked...)
			_, err = s.selectedGit(ctx, []string{"GIT_INDEX_FILE=" + indexLock}, args...)
		}
		if err == nil {
			var after string
			after, err = s.selectedGit(ctx, []string{"GIT_INDEX_FILE=" + indexLock}, "--no-optional-locks", "ls-files", "--stage", "-z")
			if err == nil && !ignoreUntrackIndexMatches(before, after, plan.Tracked) {
				err = fmt.Errorf("prepared index changed paths outside the confirmed scope")
			}
		}
	}
	if err == nil {
		var final IgnoreUntrackPlan
		final, err = s.PreviewIgnoreUntrack(ctx, plan.Path, plan.Extension)
		if err == nil && (!final.index.equal(plan.index) || final.head != plan.head || final.contents != plan.contents || !slices.Equal(final.Tracked, plan.Tracked) || !final.ignoreExists || final.ignoreMode != plan.ignoreMode || !slices.Equal(final.ignore, updated)) {
			err = fmt.Errorf("workspace changed while preparing the index")
		}
	}
	if err == nil {
		err = os.Rename(indexLock, plan.index.path)
	}
	if err == nil {
		return nil
	}
	// Never erase another process's edits. A failed rollback is reported explicitly.
	if plan.ignoreExists {
		if rollback := replaceIgnoreFile(ignoreName, updated, true, plan.ignoreMode, plan.ignore); rollback != nil {
			return fmt.Errorf("stop tracking failed: %v; .gitignore was not restored: %w", err, rollback)
		}
	} else {
		now, exists, _, readErr := readIgnoreFile(ignoreName)
		if readErr != nil || !exists || !slices.Equal(now, updated) {
			return fmt.Errorf("stop tracking failed: %v; .gitignore changed and was not restored", err)
		}
		if rollback := os.Remove(ignoreName); rollback != nil {
			return fmt.Errorf("stop tracking failed: %v; .gitignore was not restored: %w", err, rollback)
		}
	}
	return err
}

func ignoreUntrackIndexMatches(before, after string, paths []string) bool {
	removed := make(map[string]bool, len(paths))
	for _, name := range paths {
		removed[name] = true
	}
	expected := make(map[string]bool)
	seen := make(map[string]bool)
	for _, record := range strings.Split(before, "\x00") {
		if record == "" {
			continue
		}
		_, name, ok := strings.Cut(record, "\t")
		if !ok {
			return false
		}
		if removed[name] {
			seen[name] = true
		} else {
			expected[record] = true
		}
	}
	if len(seen) != len(removed) {
		return false
	}
	actual := selectedPathSet(after)
	if len(actual) != len(expected) {
		return false
	}
	for record := range expected {
		if !actual[record] {
			return false
		}
	}
	return true
}
