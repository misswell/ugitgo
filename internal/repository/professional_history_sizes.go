package repository

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"
)

// CommitTreeSession reads paths and text from an immutable commit tree.
// Paths include submodules, but never directories.
type CommitTreeSession interface {
	CommitTreePaths(context.Context, string) ([]string, error)
	CommitTreeText(context.Context, string, string) (string, error)
}

// Keep this limit in step with the text editor's maxEditorTextBytes.
const commitTreeTextLimit int64 = 20_000_000

var (
	// ErrCommitTreeTextTooLarge reports content beyond the editor's text limit.
	ErrCommitTreeTextTooLarge = errors.New("commit tree file is too large to preview")
	// ErrCommitTreeTextBinary reports NUL-containing or non-UTF-8 content.
	ErrCommitTreeTextBinary = errors.New("commit tree file is binary or not UTF-8")
)

var _ CommitTreeSession = (*gitSession)(nil)

func validateProfessionalHistoryHash(hash string) error {
	if !validHistoryPatchSHA(hash) {
		return fmt.Errorf("invalid commit hash")
	}
	return nil
}

// CommitFileSizesSession reads blob sizes from a commit tree, never the worktree.
// Absent paths, deleted files, and submodules have no size in the result.
type CommitFileSizesSession interface {
	CommitFileSizes(context.Context, string, []string) (map[string]int64, error)
}

func (s *gitSession) CommitFileSizes(ctx context.Context, hash string, paths []string) (map[string]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validateProfessionalHistoryHash(hash); err != nil {
		return nil, err
	}
	wanted := make(map[string]bool, len(paths))
	for _, path := range paths {
		if path != "" && !strings.ContainsRune(path, 0) {
			wanted[path] = true
		}
	}
	result := make(map[string]int64)
	if len(wanted) == 0 {
		return result, nil
	}
	command, err := s.commandContext(ctx, []string{"git", "ls-tree", "-r", "-l", "-z", hash})
	if err != nil {
		return nil, err
	}
	output, err := s.runWithOutputContext(ctx, command)
	if err != nil {
		return nil, fmt.Errorf("read commit file sizes: %w", err)
	}
	return parseProfessionalHistorySizes(output, wanted)
}

type professionalHistoryTreeEntry struct {
	name, kind, object string
	size               int64
}

// professionalHistoryTree validates a commit object and reads one tree or a
// literal path in it. The path follows -- so dashes, tabs and newlines stay
// literal; the returned path is checked exactly before a blob is read.
func (s *gitSession) professionalHistoryTree(ctx context.Context, hash, name string) ([]professionalHistoryTreeEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validateProfessionalHistoryHash(hash); err != nil {
		return nil, err
	}
	command, err := s.commandContext(ctx, []string{"git", "cat-file", "-t", hash})
	if err != nil {
		return nil, err
	}
	typ, err := s.runWithOutputContext(ctx, command)
	if err != nil {
		return nil, fmt.Errorf("read commit object: %w", err)
	}
	if strings.TrimSpace(typ) != "commit" {
		return nil, fmt.Errorf("object is not a commit")
	}
	args := []string{"--literal-pathspecs", "ls-tree", "--full-tree", "-r", "-l", "-z", hash}
	if name != "" {
		args = append(args, "--", name)
		// A caller can name a directory. Bound even the metadata listing for
		// that case, before checking for an exact blob entry.
		listing := historyTreeTextWriter{limit: 1 << 20}
		if err := s.streamGitOutput(ctx, "read commit tree path", nil, "", &listing, args...); err != nil {
			return nil, err
		}
		return parseProfessionalHistoryTree(ctx, listing.data.String())
	}
	command, err = s.commandContext(ctx, append([]string{"git"}, args...))
	if err != nil {
		return nil, err
	}
	output, err := s.runWithOutputContext(ctx, command)
	if err != nil {
		return nil, fmt.Errorf("read commit tree: %w", err)
	}
	return parseProfessionalHistoryTree(ctx, output)
}

func parseProfessionalHistoryTree(ctx context.Context, output string) ([]professionalHistoryTreeEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if output != "" && !strings.HasSuffix(output, "\x00") {
		return nil, fmt.Errorf("truncated tree listing")
	}
	var entries []professionalHistoryTreeEntry
	for output != "" {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		record, rest, _ := strings.Cut(output, "\x00")
		output = rest
		if record == "" {
			continue
		}
		header, name, ok := strings.Cut(record, "\t")
		fields := strings.Fields(header)
		if !ok || name == "" || len(fields) != 4 || !validHistoryPatchSHA(fields[2]) {
			return nil, fmt.Errorf("invalid tree listing")
		}
		entry := professionalHistoryTreeEntry{name: name, kind: fields[1], object: fields[2], size: -1}
		if entry.kind == "blob" {
			size, err := strconv.ParseInt(fields[3], 10, 64)
			if err != nil || size < 0 {
				return nil, fmt.Errorf("invalid blob size")
			}
			entry.size = size
		} else if entry.kind != "commit" || fields[3] != "-" {
			return nil, fmt.Errorf("invalid tree entry")
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func (s *gitSession) CommitTreePaths(ctx context.Context, hash string) ([]string, error) {
	entries, err := s.professionalHistoryTree(ctx, hash, "")
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		paths = append(paths, entry.name)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return paths, nil
}

// historyTreeTextWriter bounds output even if a Git runner produces more than
// its advertised blob size. It applies to local, WSL and SSH command paths.
// Keep the buffer private: embedding it would promote ReadFrom and let
// io.Copy bypass the bounded Write method.
type historyTreeTextWriter struct {
	data  bytes.Buffer
	limit int64
}

func (w *historyTreeTextWriter) Write(p []byte) (int, error) {
	remaining := w.limit - int64(w.data.Len())
	if int64(len(p)) > remaining {
		n, _ := w.data.Write(p[:int(remaining)])
		return n, ErrCommitTreeTextTooLarge
	}
	return w.data.Write(p)
}

func (s *gitSession) CommitTreeText(ctx context.Context, hash, name string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if name == "" || strings.ContainsRune(name, 0) || strings.HasPrefix(name, "/") || path.Clean(name) != name || name == "." || name == ".." || strings.HasPrefix(name, "../") {
		return "", fmt.Errorf("invalid repository path")
	}
	entries, err := s.professionalHistoryTree(ctx, hash, name)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if entry.name != name {
			continue
		}
		if entry.kind != "blob" {
			return "", fmt.Errorf("commit tree path is not a file")
		}
		if entry.size > commitTreeTextLimit {
			return "", ErrCommitTreeTextTooLarge
		}
		output := historyTreeTextWriter{limit: commitTreeTextLimit}
		if err := s.streamGitOutput(ctx, "read commit tree file", nil, "", &output, "cat-file", "blob", entry.object); err != nil {
			return "", err
		}
		content := output.data.Bytes()
		if bytes.IndexByte(content, 0) >= 0 || !utf8.Valid(content) {
			return "", ErrCommitTreeTextBinary
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}
		return string(content), nil
	}
	return "", fmt.Errorf("path not found in commit tree")
}

func parseProfessionalHistorySizes(output string, wanted map[string]bool) (map[string]int64, error) {
	result := make(map[string]int64)
	if output != "" && !strings.HasSuffix(output, "\x00") {
		return nil, fmt.Errorf("truncated tree listing")
	}
	for _, record := range strings.Split(output, "\x00") {
		if record == "" {
			continue
		}
		header, path, ok := strings.Cut(record, "\t")
		if !ok {
			return nil, fmt.Errorf("invalid tree listing")
		}
		fields := strings.Fields(header)
		if len(fields) != 4 {
			return nil, fmt.Errorf("invalid tree listing")
		}
		if !wanted[path] || fields[1] != "blob" {
			continue
		}
		size, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil || size < 0 {
			return nil, fmt.Errorf("invalid blob size")
		}
		result[path] = size
	}
	return result, nil
}
