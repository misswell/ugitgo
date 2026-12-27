package i18n

func init() {
	entries := map[string][6]string{
		"Parent commit":                 {"父提交", "父提交", "親コミット", "부모 커밋", "Commit padre", "Commit parent"},
		"Filter by name or message (*)": {"按名称或消息过滤（*）", "按名稱或訊息篩選（*）", "名前やメッセージで検索 (*)", "이름 또는 메시지 필터 (*)", "Filtrar por nombre o mensaje (*)", "Filtrer par nom ou message (*)"},
		"Restore stash":                 {"恢复", "還原", "復元", "복원", "Restaurar", "Restaurer"},
		"Delete stash":                  {"删除", "刪除", "削除", "삭제", "Eliminar", "Supprimer"},
		"Restore and delete":            {"恢复并删除", "還原並刪除", "復元して削除", "복원 후 삭제", "Restaurar y eliminar", "Restaurer et supprimer"},
		"Delete all stashes":            {"全部删除", "全部刪除", "すべて削除", "모두 삭제", "Eliminar todo", "Tout supprimer"},
		"Batch download":                {"批量下载", "批次下載", "一括ダウンロード", "일괄 다운로드", "Descarga por lotes", "Téléchargement groupé"},

		"Move to":            {"移动到", "移動到", "移動先", "다음으로 이동", "Mover a", "Déplacer vers"},
		"Create group":       {"创建分组", "建立群組", "グループを作成", "그룹 만들기", "Crear grupo", "Créer un groupe"},
		"Close Create group": {"关闭创建分组", "關閉建立群組", "グループ作成を閉じる", "그룹 만들기 닫기", "Cerrar la creación de grupo", "Fermer la création du groupe"},
		"Selected files will move to the new group.":     {"所选文件将移入新分组。", "所選檔案將移入新群組。", "選択したファイルを新しいグループに移動します。", "선택한 파일을 새 그룹으로 이동합니다.", "Los archivos seleccionados se moverán al nuevo grupo.", "Les fichiers sélectionnés seront déplacés vers le nouveau groupe."},
		"The selection changed. Select the files again.": {"选择已变化，请重新选择文件。", "選取範圍已變更，請重新選取檔案。", "選択が変わりました。ファイルを選択し直してください。", "선택이 변경되었습니다. 파일을 다시 선택하세요.", "La selección cambió. Vuelve a seleccionar los archivos.", "La sélection a changé. Sélectionnez à nouveau les fichiers."},
		"Repository-relative path":                       {"仓库相对路径", "儲存庫相對路徑", "リポジトリからの相対パス", "저장소 기준 상대 경로", "Ruta relativa al repositorio", "Chemin relatif au dépôt"},
		"Absolute path":                                  {"绝对路径", "絕對路徑", "絶対パス", "절대 경로", "Ruta absoluta", "Chemin absolu"},
		"Show in repository tree":                        {"在仓库目录树中显示", "在儲存庫目錄樹中顯示", "リポジトリツリーで表示", "저장소 트리에 표시", "Mostrar en el árbol del repositorio", "Afficher dans l’arborescence du dépôt"},
		"Open with default application":                  {"用默认程序打开", "以預設程式開啟", "既定のアプリで開く", "기본 앱으로 열기", "Abrir con la aplicación predeterminada", "Ouvrir avec l’application par défaut"},
	}
	for key, values := range entries {
		for i, language := range [...]string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
			Translations[language][key] = values[i]
		}
	}
}
