package i18n

func init() {
	languages := [...]string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"}
	for key, values := range map[string][len(languages)]string{
		"Filter by status":          {"按状态筛选", "依狀態篩選", "状態で絞り込む", "상태로 필터링", "Filtrar por estado", "Filtrer par état"},
		"Switch options":            {"切换选项", "切換選項", "切り替え設定", "전환 옵션", "Opciones de cambio", "Options de changement"},
		"All remotes":               {"所有远程", "所有遠端", "すべてのリモート", "모든 원격 저장소", "Todos los remotos", "Tous les dépôts distants"},
		"No Remote Found":           {"未找到远程仓库", "找不到遠端儲存庫", "リモートが見つかりません", "원격 저장소를 찾을 수 없습니다", "No hay remotos", "Aucun dépôt distant"},
		"File view":                 {"文件视图", "檔案檢視", "ファイル表示", "파일 보기", "Vista de archivo", "Vue du fichier"},
		"Diff view":                 {"差异视图", "差異檢視", "差分表示", "차이 보기", "Vista de diferencias", "Vue des différences"},
		"Edit path":                 {"编辑路径", "編輯路徑", "パスを編集", "경로 편집", "Editar ruta", "Modifier le chemin"},
		"More status actions":       {"更多状态栏操作", "更多狀態列操作", "ステータスバーのその他の操作", "상태 표시줄의 추가 작업", "Más acciones de la barra de estado", "Autres actions de la barre d’état"},
		"Three-way merge":           {"三方合并", "三方合併", "3 方向マージ", "3방향 병합", "Fusión de tres vías", "Fusion à trois voies"},
		"Cannot apply merge result": {"无法应用合并结果", "無法套用合併結果", "マージ結果を適用できません", "병합 결과를 적용할 수 없습니다", "No se puede aplicar la fusión", "Impossible d’appliquer la fusion"},
		"The conflict changed or is busy. Reopen the merge window.": {
			"冲突内容已变更或正在处理，请重新打开三方合并窗口。", "衝突內容已變更或正在處理，請重新開啟三方合併視窗。",
			"競合が変更されたか処理中です。マージ画面を開き直してください。", "충돌이 변경되었거나 처리 중입니다. 병합 창을 다시 여세요.",
			"El conflicto ha cambiado o se está procesando. Vuelve a abrir la ventana de fusión.", "Le conflit a changé ou son traitement est en cours. Rouvrez la fenêtre de fusion.",
		},
	} {
		for i, language := range languages {
			Translations[language][key] = values[i]
		}
	}
}
