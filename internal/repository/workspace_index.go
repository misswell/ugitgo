package repository

import (
	"context"
	"strings"
)

// WorkspaceIndexPaths returns tracked paths, including gitlinks, without
// walking ignored folders. Preserve whitespace and newlines in Git filenames.
func (s *gitSession) WorkspaceIndexPaths(ctx context.Context) ([]string, error) {
	out, err := s.fileGit(ctx, "ls-files", "--cached", "-z", "--")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00"), nil
}
