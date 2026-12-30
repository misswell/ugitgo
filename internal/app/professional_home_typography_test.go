package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalCloneURLFormSpacing(t *testing.T) {
	previous := currentLanguage
	t.Cleanup(func() { currentLanguage = previous })
	for _, lang := range []string{"zh-Hans", "en"} {
		t.Run(lang, func(t *testing.T) {
			(&fakeHost{}).use(t)
			currentLanguage = lang
			a := newApp(fakeOpener{})
			a.pathUserData = ""
			a.settings.Language = lang
			h := &harness{app: a, updates: newUpdates(), tester: ui.NewTester(a.view, 1280, 800)}
			t.Cleanup(h.tester.Close)
			a.update = h.updates.update
			h.refresh()
			clickProfessionalButton(t, h.tester, tr("Clone repository"))
			h.refresh()
			clickProfessionalButton(t, h.tester, tr("URL (Git)"))
			h.refresh()
			for _, width := range []float32{820, 1040} {
				h.tester.Resize(width, 660)
				h.refresh()
				url := homeLayoutRect(t, h.tester, tr("Remote repository URL"), ui.RoleTextField)
				path := homeLayoutRect(t, h.tester, tr("Local repository path"), ui.RoleTextField)
				label, ok := h.tester.Find(tr("Local path"))
				if !ok || !homeLayoutAligned(label.Y-(url.Y+url.H), 14) || !homeLayoutAligned(path.Y-(label.Y+label.H), 0) {
					t.Fatalf("width %.0f: url=%+v path label=%+v found=%v path=%+v", width, url, label, ok, path)
				}
				homeLayoutRect(t, h.tester, tr("Advanced clone options"))
			}
		})
	}
}
