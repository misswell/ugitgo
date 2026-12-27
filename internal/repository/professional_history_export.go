package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// HistoryChangeInfoSession exports Git's commit header, message and name-status
// list. A merge is shown as Git shows it, without walking back to a patch.
type HistoryChangeInfoSession interface {
	HistoryChangeInfo(context.Context, string) (string, error)
}

// IsHistoryExportHash restricts both the revision and the proposed filename to
// a full hexadecimal object name. No refs, ranges or abbreviated IDs.
func IsHistoryExportHash(hash string) bool {
	return validHistoryPatchSHA(hash)
}

func (s *gitSession) HistoryChangeInfo(ctx context.Context, hash string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !IsHistoryExportHash(hash) {
		return "", errors.New("a full commit hash is required")
	}
	hash = strings.ToLower(hash)
	// Require a commit before asking show for output. In particular a blob
	// must never be exported as raw file contents. Check the header too:
	// an annotated tag could otherwise peel to a different object.
	command, err := s.commandContext(ctx, []string{
		"git", "--no-pager", "--no-optional-locks", "--no-replace-objects",
		"-c", "log.showSignature=false", "show", "--no-color", "--no-ext-diff",
		"--no-textconv", "--no-show-signature", "--no-decorate", "--no-notes",
		"--no-abbrev-commit", "--name-status", "--format=medium",
		"--end-of-options", hash + "^{commit}", "--",
	})
	if err != nil {
		return "", err
	}
	command.DontLog().AddEnvVars("GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0")
	// Preserve stdout byte-for-byte. A successful Git command can also
	// print warnings, which must not end up in the user's text file.
	var stdout string
	if s.remote != nil {
		stdout, _, err = s.remote.runWithOutputsContext(ctx, command)
	} else {
		wslContexts.Store(command, ctx)
		defer wslContexts.Delete(command)
		stdout, _, err = command.RunWithOutputs()
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}
	if err != nil {
		return "", fmt.Errorf("read commit change information: %w", err)
	}
	if !strings.HasPrefix(stdout, "commit "+hash+"\n") {
		return "", errors.New("Git did not return the requested commit")
	}
	return stdout, nil
}
