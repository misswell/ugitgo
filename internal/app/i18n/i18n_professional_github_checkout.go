package i18n

func init() {
	entries := map[string][6]string{
		"Choose a new or empty destination folder.": {"该目录不为空，只能克隆到空目录，请修改克隆路径", "請選擇新目錄或空目錄。", "新しいフォルダーまたは空のフォルダーを選択してください。", "새 폴더 또는 빈 폴더를 선택하세요.", "Elige una carpeta nueva o vacía.", "Choisissez un dossier nouveau ou vide."},
		"Check out branch/tag":                      {"检出分支/标签", "簽出分支/標籤", "ブランチ/タグをチェックアウト", "브랜치/태그 체크아웃", "Extraer rama o etiqueta", "Extraire une branche ou une étiquette"},
		"Local or remote path":                      {"本地或远程路径", "本機或遠端路徑", "ローカルまたはリモートのパス", "로컬 또는 원격 경로", "Ruta local o remota", "Chemin local ou distant"},
		"Search branches and tags":                  {"搜索分支和标签", "搜尋分支與標籤", "ブランチとタグを検索", "브랜치 및 태그 검색", "Buscar ramas y etiquetas", "Rechercher des branches et des étiquettes"},
		"No matching branches or tags":              {"无匹配的分支或标签", "沒有相符的分支或標籤", "一致するブランチやタグがありません", "일치하는 브랜치 또는 태그 없음", "No hay ramas ni etiquetas coincidentes", "Aucune branche ou étiquette correspondante"},
		"More…":                                     {"更多…", "更多…", "その他…", "더 보기…", "Más…", "Plus…"},
		"Collapse…":                                 {"收起…", "收合…", "折りたたむ…", "접기…", "Contraer…", "Réduire…"},
	}
	for key, values := range entries {
		for i, lang := range [...]string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
			Translations[lang][key] = values[i]
		}
	}
}
