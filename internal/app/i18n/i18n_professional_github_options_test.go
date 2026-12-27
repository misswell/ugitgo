package i18n

import (
	"strings"
	"testing"
)

func TestProfessionalGitHubOptionsTranslations(t *testing.T) {
	for _, choice := range Choices {
		if choice.Code == DefaultLanguage {
			continue
		}
		for key := range professionalGitHubOptionTranslations {
			got := Tr(key, choice.Code)
			if strings.TrimSpace(got) == "" || got == key {
				t.Errorf("%s missing translation for %q", choice.Code, key)
			}
		}
		label := Trf(choice.Code, "Fetch only the latest %d commits", 73)
		if strings.Count(label, "73") != 1 || strings.Contains(label, "%!") {
			t.Errorf("%s malformed shallow clone label %q", choice.Code, label)
		}
	}
}
