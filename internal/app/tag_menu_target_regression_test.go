package app

import (
	"context"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

type delayedTagMenuSession struct {
	fakeSession
	started chan string
	release chan struct{}
}

func (s delayedTagMenuSession) TagDetails(ctx context.Context, name string) (repository.TagDetails, error) {
	if name == "build/interim" {
		s.started <- name
		select {
		case <-ctx.Done():
			return repository.TagDetails{}, ctx.Err()
		case <-s.release:
		}
	}
	return s.fakeSession.TagDetails(ctx, name)
}

func TestTagDrawerMenuCancelsPendingHistory(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	release := make(chan struct{})
	released := false
	t.Cleanup(func() {
		if !released {
			close(release)
		}
	})
	session := delayedTagMenuSession{
		fakeSession: fakeSession{snapshot: a.snapshot, calls: calls},
		started:     make(chan string, 1),
		release:     release,
	}
	a.session = session
	clickProfessionalButton(t, h.tester, "Tags")
	h.refresh()
	if a.workspaceTab != sectionHistory {
		t.Fatal("opening the tag drawer did not show History")
	}
	clickProfessionalButton(t, h.tester, "Changes")
	h.refresh()
	h.clickAndSettle(t, "build/interim")
	select {
	case name := <-session.started:
		if name != "build/interim" {
			t.Fatalf("read started for %q", name)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("tag detail read did not start")
	}
	if a.tagDetails.pending != tagActionShowInHistory {
		t.Fatal("single click did not schedule the history jump")
	}
	h.rightClick(t, "build/interim")
	h.requireMenuLabels(t, "Push tag")
	if a.tagDetails.pending != tagActionNone || a.workspaceTab != sectionChanges {
		t.Fatal("opening the same tag's menu kept the pending history jump")
	}
	close(release)
	released = true
	h.waitFor(t, "tag detail read after opening its menu", func() bool { return !a.tagDetails.loading })
	if a.workspaceTab != sectionChanges || a.tagDetails.detail.Name != "build/interim" {
		t.Fatal("the completed read changed pages or lost its cached detail")
	}
	h.requireMenuLabels(t, "Push tag")
}

func TestTagPushMenuResolvesTheClickedNameAfterRefresh(t *testing.T) {
	for _, removed := range []bool{false, true} {
		name := "reordered"
		if removed {
			name = "removed"
		}
		t.Run(name, func(t *testing.T) {
			h, _ := tagActionsTestApp(t)
			a := h.app
			h.rightClick(t, "build/interim")
			tags := a.snapshot.Tags
			if removed {
				a.snapshot.Tags = []repository.Tag{tags[0], tags[2]}
			} else {
				a.snapshot.Tags = []repository.Tag{tags[1], tags[0], tags[2]}
			}
			a.snapshotSeq++
			h.chooseMenuItem(t, "Push tag")
			if removed {
				if a.showTagPushForm {
					t.Fatal("a removed tag opened a push form for another row")
				}
				return
			}
			if !a.showTagPushForm || a.selectedTag < 0 || a.selectedTag >= len(a.snapshot.Tags) || a.snapshot.Tags[a.selectedTag].Name != "build/interim" {
				t.Fatal("push form did not follow the clicked tag after reordering")
			}
		})
	}
}

func TestTagPushFormKeepsTargetAcrossRefresh(t *testing.T) {
	for _, removed := range []bool{false, true} {
		name := "reordered"
		if removed {
			name = "removed"
		}
		t.Run(name, func(t *testing.T) {
			h, _ := tagActionsTestApp(t)
			a := h.app
			a.selectTagRow(1)
			a.beginPushSelectedTag()
			if !a.showTagPushForm {
				t.Fatal("shortcut did not open the push form")
			}
			selected := a.captureSelection("")
			tags := a.snapshot.Tags
			if removed {
				a.snapshot.Tags = []repository.Tag{tags[0], tags[2]}
			} else {
				a.snapshot.Tags = []repository.Tag{tags[1], tags[0], tags[2]}
			}
			a.restoreSelection(selected)
			if removed {
				if a.showTagPushForm || a.confirm != nil {
					t.Fatal("removing the target left a push form for a fallback tag")
				}
				return
			}
			if !a.showTagPushForm || a.selectedTag < 0 || a.selectedTag >= len(a.snapshot.Tags) || a.snapshot.Tags[a.selectedTag].Name != "build/interim" {
				t.Fatal("refresh lost the target of the open push form")
			}
			a.beginPushTag()
			if a.confirm == nil || a.confirm.message != "build/interim → origin" {
				t.Fatal("push confirmation did not name the original tag")
			}
		})
	}
}

func TestTagPushFormClosesWhenAnotherTagIsRightClicked(t *testing.T) {
	h, _ := tagActionsTestApp(t)
	a := h.app
	h.rightClick(t, "build/interim")
	h.chooseMenuItem(t, "Push tag")
	if !a.showTagPushForm {
		t.Fatal("push form was not opened")
	}
	h.rightClick(t, "v2.0.0")
	if a.showTagPushForm || a.selectedTag < 0 || a.selectedTag >= len(a.snapshot.Tags) || a.snapshot.Tags[a.selectedTag].Name != "v2.0.0" {
		t.Fatal("right-clicking a different tag left the old push form active")
	}
}
