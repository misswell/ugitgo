package app

import (
	"context"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

type professionalLFSTestSession struct{ fakeSession }

func (professionalLFSTestSession) ProfessionalLFSLock(context.Context, string, string, bool) error {
	return nil
}
func (professionalLFSTestSession) ProfessionalLFSTrack(context.Context, string, bool) error {
	return nil
}

func TestProfessionalLFSMenuAvailability(t *testing.T) {
	a := newApp(fakeOpener{})
	a.session = professionalLFSTestSession{}
	a.snapshot.Root = "/work/project"
	file := repository.File{Path: "asset.bin", Tracked: true}
	blocked, remote := a.professionalLFSAvailability(file, false)
	if !blocked || remote != "" {
		t.Fatal("enabled LFS actions without a tool or remote")
	}
	blocked, remote = a.professionalLFSAvailability(file, true)
	if blocked || remote != "" {
		t.Fatal("local tracking should work without a remote; locking should not")
	}
	a.snapshot.Remotes = []repository.Remote{{Name: "origin"}}
	blocked, remote = a.professionalLFSAvailability(file, true)
	if blocked || remote != "origin" {
		t.Fatal("failed to use the sole remote")
	}
	a.snapshot.Remotes = append(a.snapshot.Remotes, repository.Remote{Name: "upstream"})
	_, remote = a.professionalLFSAvailability(file, true)
	if remote != "" {
		t.Fatal("selected an ambiguous remote for locking")
	}
	file.HasMergeConflicts = true
	blocked, _ = a.professionalLFSAvailability(file, true)
	if !blocked {
		t.Fatal("enabled actions for a conflicted file")
	}
	a.session = fakeSession{}
	file.HasMergeConflicts = false
	blocked, _ = a.professionalLFSAvailability(file, true)
	if !blocked {
		t.Fatal("enabled actions without the optional capability")
	}
}
