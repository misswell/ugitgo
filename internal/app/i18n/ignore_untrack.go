package i18n

func init() {
	additions := map[string]map[string]string{
		"zh-Hans": {
			"Ignore file and stop tracking":                "忽略文件并停止跟踪",
			"Ignore %s and stop tracking":                  "忽略 %s 并停止跟踪",
			"Ignore and stop tracking":                     "忽略并停止跟踪",
			"Ignored and stopped tracking":                 "已忽略并停止跟踪",
			"Cannot ignore and stop tracking":              "无法忽略并停止跟踪",
			"Review the affected files before continuing.": "继续前请检查受影响的文件。",
			"The following tracked files will be removed from the index. Their local contents will be kept:": "以下已跟踪文件将从索引中移除，本地内容会保留：",
			"The following untracked files will also be hidden by the ignore rule:":                          "忽略规则还会隐藏以下未跟踪文件：",
			"Ignore rule: %s": "忽略规则：%s",
		},
		"zh-Hant": {
			"Ignore file and stop tracking":                "忽略檔案並停止追蹤",
			"Ignore %s and stop tracking":                  "忽略 %s 並停止追蹤",
			"Ignore and stop tracking":                     "忽略並停止追蹤",
			"Ignored and stopped tracking":                 "已忽略並停止追蹤",
			"Cannot ignore and stop tracking":              "無法忽略並停止追蹤",
			"Review the affected files before continuing.": "繼續前請檢查受影響的檔案。",
			"The following tracked files will be removed from the index. Their local contents will be kept:": "以下已追蹤檔案將從索引中移除，本機內容會保留：",
			"The following untracked files will also be hidden by the ignore rule:":                          "忽略規則也會隱藏以下未追蹤檔案：",
			"Ignore rule: %s": "忽略規則：%s",
		},
		"ja": {
			"Ignore file and stop tracking":                "ファイルを無視して追跡を停止",
			"Ignore %s and stop tracking":                  "%s を無視して追跡を停止",
			"Ignore and stop tracking":                     "無視して追跡を停止",
			"Ignored and stopped tracking":                 "無視して追跡を停止しました",
			"Cannot ignore and stop tracking":              "無視して追跡を停止できません",
			"Review the affected files before continuing.": "続行する前に対象ファイルを確認してください。",
			"The following tracked files will be removed from the index. Their local contents will be kept:": "次の追跡対象ファイルはインデックスから削除されます。ローカルの内容は保持されます：",
			"The following untracked files will also be hidden by the ignore rule:":                          "無視ルールにより、次の未追跡ファイルも非表示になります：",
			"Ignore rule: %s": "無視ルール：%s",
		},
		"ko": {
			"Ignore file and stop tracking":                "파일을 무시하고 추적 중지",
			"Ignore %s and stop tracking":                  "%s을(를) 무시하고 추적 중지",
			"Ignore and stop tracking":                     "무시하고 추적 중지",
			"Ignored and stopped tracking":                 "무시하고 추적을 중지했습니다",
			"Cannot ignore and stop tracking":              "무시하고 추적을 중지할 수 없습니다",
			"Review the affected files before continuing.": "계속하기 전에 영향을 받는 파일을 확인하세요.",
			"The following tracked files will be removed from the index. Their local contents will be kept:": "다음 추적 중인 파일은 인덱스에서 제거되며 로컬 내용은 유지됩니다:",
			"The following untracked files will also be hidden by the ignore rule:":                          "무시 규칙에 따라 다음 추적되지 않은 파일도 숨겨집니다:",
			"Ignore rule: %s": "무시 규칙: %s",
		},
		"fr": {
			"Ignore file and stop tracking":                "Ignorer le fichier et arrêter son suivi",
			"Ignore %s and stop tracking":                  "Ignorer %s et arrêter le suivi",
			"Ignore and stop tracking":                     "Ignorer et arrêter le suivi",
			"Ignored and stopped tracking":                 "Ignoré et suivi arrêté",
			"Cannot ignore and stop tracking":              "Impossible d'ignorer et d'arrêter le suivi",
			"Review the affected files before continuing.": "Vérifiez les fichiers concernés avant de continuer.",
			"The following tracked files will be removed from the index. Their local contents will be kept:": "Les fichiers suivis suivants seront retirés de l'index. Leur contenu local sera conservé :",
			"The following untracked files will also be hidden by the ignore rule:":                          "Les fichiers non suivis suivants seront également masqués par la règle d'exclusion :",
			"Ignore rule: %s": "Règle d'exclusion : %s",
		},
		"es": {
			"Ignore file and stop tracking":                "Ignorar archivo y dejar de rastrearlo",
			"Ignore %s and stop tracking":                  "Ignorar %s y dejar de rastrear",
			"Ignore and stop tracking":                     "Ignorar y dejar de rastrear",
			"Ignored and stopped tracking":                 "Ignorado y seguimiento detenido",
			"Cannot ignore and stop tracking":              "No se puede ignorar y dejar de rastrear",
			"Review the affected files before continuing.": "Revisa los archivos afectados antes de continuar.",
			"The following tracked files will be removed from the index. Their local contents will be kept:": "Los siguientes archivos rastreados se eliminarán del índice. Su contenido local se conservará:",
			"The following untracked files will also be hidden by the ignore rule:":                          "La regla de exclusión también ocultará los siguientes archivos no rastreados:",
			"Ignore rule: %s": "Regla de exclusión: %s",
		},
	}
	for lang, entries := range additions {
		for key, value := range entries {
			Translations[lang][key] = value
		}
	}
}
