package i18n

// Compact checkbox captions leave room for both columns in the GitHub picker.
func init() {
	translations := map[string][6]string{
		"Shallow clone":   {"浅克隆", "淺複製", "浅いクローン", "얕은 복제", "Clon superficial", "Clone superficiel"},
		"Skip submodules": {"不下载子模块", "不下載子模組", "サブモジュールなし", "하위 모듈 제외", "Sin submódulos", "Sans sous-modules"},
		"Single branch":   {"仅获取指定分支", "僅取得指定分支", "単一ブランチ", "단일 브랜치", "Una sola rama", "Une seule branche"},
	}
	for key, values := range translations {
		for i, lang := range professionalGitHubOptionLanguages {
			Translations[lang][key] = values[i]
		}
	}
}
