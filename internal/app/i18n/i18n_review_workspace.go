package i18n

func init() {
	entries := map[string][6]string{
		"Push to…":               {"推送到…", "推送到…", "プッシュ先…", "푸시 대상…", "Enviar a…", "Pousser vers…"},
		"Track remote branch":    {"跟踪远端分支", "追蹤遠端分支", "リモートブランチを追跡", "원격 브랜치 추적", "Seguir rama remota", "Suivre la branche distante"},
		"Remove branch worktree": {"移除分支工作目录", "移除分支工作目錄", "ブランチの作業ツリーを削除", "브랜치 작업 트리 제거", "Eliminar árbol de trabajo de la rama", "Supprimer l’arbre de travail de la branche"},
		"Push %s to the same branch on the selected remote?": {"将 %s 推送到所选远端的同名分支？", "將 %s 推送到所選遠端的同名分支？", "%s を選択したリモートの同名ブランチにプッシュしますか？", "%s 브랜치를 선택한 원격의 동일한 이름의 브랜치로 푸시할까요?", "¿Enviar %s a la rama del mismo nombre en el remoto seleccionado?", "Pousser %s vers la branche du même nom sur le dépôt distant sélectionné ?"},
	}
	for key, values := range entries {
		for i, language := range [...]string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
			Translations[language][key] = values[i]
		}
	}
}
