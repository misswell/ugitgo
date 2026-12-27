package app

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func (a *app) exportHistoryChangeInfo(hash string) {
	reader, ok := a.session.(repository.HistoryChangeInfoSession)
	if !ok || !repository.IsHistoryExportHash(hash) || a.actionBusy || a.jjMode() {
		return
	}
	options := mygo.SaveDialogOptions{
		Parent:      a.window,
		Title:       tr("Export change information…"),
		DefaultPath: a.patchDialogDefaultPath(hash + ".txt"),
		ButtonLabel: tr("Save"),
		Filters:     []mygo.FileFilter{{Name: tr("Text files"), Extensions: []string{"txt"}}},
	}
	ctx, generation := a.repositoryWork.Context(), a.generation
	choose := chooseSavePath
	go func() {
		defer a.recoverBackground()
		target, err := choose(options)
		if ctx.Err() != nil || errors.Is(err, context.Canceled) || (err == nil && target == "") {
			return
		}
		if err == nil {
			err = saveHistoryChangeInfo(ctx, reader, hash, target)
		}
		a.update(func() {
			if generation != a.generation || ctx.Err() != nil {
				return
			}
			if err != nil {
				a.notify("error", "Could not export change information", safeError(err))
				return
			}
			a.notifySaved("Saved change information", target)
		})
	}()
}

// The native save dialog asks before overwriting. Keep the original intact
// if the Git read fails or the destination changes while the export runs.
func saveHistoryChangeInfo(ctx context.Context, reader repository.HistoryChangeInfoSession, hash, target string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	before, err := os.Lstat(target)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if before != nil {
		if !before.Mode().IsRegular() {
			return &os.PathError{Op: "save", Path: target, Err: os.ErrInvalid}
		}
		if before.Mode().Perm()&0222 == 0 {
			return &os.PathError{Op: "save", Path: target, Err: os.ErrPermission}
		}
	}
	text, err := reader.HistoryChangeInfo(ctx, hash)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if text == "" {
		return io.ErrUnexpectedEOF
	}
	// Replace only the chosen directory entry. Never truncate through a
	// symlink or modify another hard link to the old file in place.
	f, err := os.CreateTemp(filepath.Dir(target), ".history-export-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = io.WriteString(f, text); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if before == nil {
		// Publish new files without replacing a concurrent creator. Volumes
		// without hard links still use the checked rename below.
		if err := os.Link(f.Name(), target); err == nil {
			return nil
		} else if errors.Is(err, os.ErrExist) {
			return errLocalFileModified
		}
	}
	now, err := os.Lstat(target)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if (before == nil) != (now == nil) {
		return errLocalFileModified
	}
	if before != nil && (!os.SameFile(before, now) || before.Size() != now.Size() ||
		before.Mode() != now.Mode() || !before.ModTime().Equal(now.ModTime())) {
		return errLocalFileModified
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(f.Name(), target)
}
