package app

import (
	_ "embed"
	"runtime"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const professionalNavigationHanFamily = "UGitgo Navigation Han"

// Noto Sans SC Regular 2.004, subset to the simplified and traditional
// Chinese repository header and home tab labels. See professional_navigation/OFL.txt.
//
//go:embed professional_navigation/UGitgoNavigationHan.otf
var professionalNavigationHan []byte

var registerProfessionalNavigationHan = sync.OnceValue(func() error {
	return ui.RegisterFont(professionalNavigationHan, "")
})

// Use the displayed wording, which may differ from the accessibility label.
func professionalNavigationText(localized string) ui.Element {
	text := ui.Text(localized)
	// Pango can measure missing glyphs even when MyGo paints no ink for
	// them. Keep the user's font first and supply the missing Han glyphs.
	if runtime.GOOS == "linux" && (currentLanguage == "zh-Hans" || currentLanguage == "zh-Hant") &&
		registerProfessionalNavigationHan() == nil {
		text.Style(themed(func(t *ui.Theme) s.Attr {
			family := t.Font
			if family == "" {
				family = "system-ui"
			}
			return s.Font(family + ", " + professionalNavigationHanFamily)
		}))
	}
	return text
}
