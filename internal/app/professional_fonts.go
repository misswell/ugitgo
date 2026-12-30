package app

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

// Unmodified variable fonts from google/fonts (ofl/inter and ofl/jetbrainsmono).
// The packaged licenses are in resources/licenses. Registration is process-local.
// Keep the embedded bytes alive as long as the renderer can refer to them.
const (
	professionalInterfaceFont = "Inter"
	professionalEditorFont    = "JetBrains Mono"
)

//go:embed professional_fonts/Inter.ttf
var professionalInter []byte

//go:embed professional_fonts/JetBrainsMono.ttf
var professionalJetBrainsMono []byte

var registerProfessionalFonts = sync.OnceValues(func() (error, error) {
	return ui.RegisterFont(professionalInter, ""), ui.RegisterFont(professionalJetBrainsMono, "")
})

// Only initialize a brand-new profile. System is a real choice, including in
// existing profiles, and the independently configurable diff font stays intact.
func freshProfessionalSettings() appSettings {
	s := defaultSettings()
	client, editor := registerProfessionalFonts()
	if client == nil {
		s.Font = professionalInterfaceFont
	}
	if editor == nil {
		s.BufferFont = professionalEditorFont
	}
	return s
}
