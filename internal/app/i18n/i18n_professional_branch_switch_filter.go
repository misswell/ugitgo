package i18n

func init() {
	labels := map[string]string{
		"zh-Hans": "应用切换选项",
		"zh-Hant": "套用切換選項",
		"ja":      "切り替えオプションを適用",
		"ko":      "전환 옵션 적용",
		"es":      "Aplicar opciones de cambio",
		"fr":      "Appliquer les options de changement",
	}
	for language, value := range labels {
		if Translations[language] == nil {
			Translations[language] = map[string]string{}
		}
		Translations[language]["Apply switch options"] = value
	}
}
