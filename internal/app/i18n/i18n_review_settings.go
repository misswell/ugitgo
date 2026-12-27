package i18n

func init() {
	for i, code := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for key, labels := range map[string][6]string{
			"Theme presets":                               {"主题预设", "主題預設", "テーマのプリセット", "테마 프리셋", "Temas predefinidos", "Thèmes prédéfinis"},
			"Light - white background (default)":          {"浅色-白色背景 默认", "淺色-白色背景 預設", "ライト・白背景（既定）", "밝게 - 흰색 배경 (기본)", "Claro - fondo blanco (predeterminado)", "Clair - fond blanc (par défaut)"},
			"Light - light gray background (eye comfort)": {"浅色-浅灰背景 护眼模式", "淺色-淺灰背景 護眼模式", "ライト・薄灰色背景（目に優しい）", "밝게 - 연회색 배경 (눈 보호)", "Claro - fondo gris claro (descanso visual)", "Clair - fond gris clair (confort visuel)"},
			"Dark":                      {"深色", "深色", "ダーク", "어둡게", "Oscuro", "Sombre"},
			"Client font":               {"客户端字体", "用戶端字型", "クライアントフォント", "클라이언트 글꼴", "Fuente del cliente", "Police du client"},
			"Editor font":               {"编辑器字体", "編輯器字型", "エディターフォント", "편집기 글꼴", "Fuente del editor", "Police de l’éditeur"},
			"Previous cell":             {"上一单元格", "上一儲存格", "前のセル", "이전 셀", "Celda anterior", "Cellule précédente"},
			"Next cell":                 {"下一单元格", "下一儲存格", "次のセル", "다음 셀", "Celda siguiente", "Cellule suivante"},
			"Cell details":              {"详情", "詳情", "セルの詳細", "셀 세부 정보", "Detalles de celda", "Détails de la cellule"},
			"Switch to file view":       {"切换到文件视图", "切換到檔案檢視", "ファイル表示に切り替え", "파일 보기로 전환", "Cambiar a vista de archivos", "Passer à la vue des fichiers"},
			"Switch to difference view": {"切换到差异视图", "切換到差異檢視", "差分表示に切り替え", "차이 보기로 전환", "Cambiar a vista de diferencias", "Passer à la vue des différences"},
			"Choose two local files without symbolic links.": {"请选择两个不含符号链接的本地文件。", "請選擇兩個不含符號連結的本機檔案。", "シンボリックリンクを含まないローカルファイルを2つ選択してください。", "심볼릭 링크가 없는 로컬 파일 두 개를 선택하세요.", "Seleccione dos archivos locales sin enlaces simbólicos.", "Sélectionnez deux fichiers locaux sans liens symboliques."},
		} {
			if Translations[code][key] == "" {
				Translations[code][key] = labels[i]
			}
		}
	}
}
