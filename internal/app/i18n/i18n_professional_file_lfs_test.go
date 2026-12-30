package i18n

import "testing"

func TestProfessionalFileLFSTranslations(t *testing.T) {
	keys := []string{
		"Lock file", "Unlock file", "Track file with Git LFS", "Stop tracking file with Git LFS",
		"Locked file", "Unlocked file", "Added LFS tracking rule", "Removed LFS tracking rule",
		"Lock this file on the configured LFS server. The configured LFS URL may override the selected remote.",
		"Unlock this file on the configured LFS server without force. Git LFS refuses an unlock if the file is dirty or locked by someone else.",
		"Add a literal rule for this file to .gitattributes. The file and index are not converted. Git LFS filters must already be installed before staging.",
		"Remove only this file's exact LFS rule from .gitattributes. Other rules may still track it; existing objects and the index are not changed.",
	}
	for _, language := range []string{"zh-Hans", "zh-Hant"} {
		for _, key := range keys {
			if value := Translations[language][key]; value == "" || value == key {
				t.Errorf("%s missing translation for %q", language, key)
			}
		}
	}
}
