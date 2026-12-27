package i18n

func init() {
	for i, code := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for key, labels := range map[string][6]string{
			"Show all files":          {"显示全部文件", "顯示全部檔案", "すべてのファイルを表示", "모든 파일 표시", "Mostrar todos los archivos", "Afficher tous les fichiers"},
			"Show tracked files only": {"只显示已跟踪文件", "只顯示已追蹤檔案", "追跡中のファイルのみ表示", "추적 중인 파일만 표시", "Mostrar solo archivos rastreados", "Afficher uniquement les fichiers suivis"},
			"New submodule":           {"新建子模块", "新增子模組", "新規サブモジュール", "새 하위 모듈", "Nuevo submódulo", "Nouveau sous-module"},
			"Open submodule":          {"打开子模块", "開啟子模組", "サブモジュールを開く", "하위 모듈 열기", "Abrir submódulo", "Ouvrir le sous-module"},
		} {
			Translations[code][key] = labels[i]
		}
	}
}
