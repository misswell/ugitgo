package i18n

func init() {
	entries := map[string][6]string{
		"Refresh repositories": {
			"刷新仓库列表", "重新整理儲存庫清單", "リポジトリ一覧を更新", "저장소 목록 새로 고침", "Actualizar repositorios", "Actualiser les dépôts",
		},
		"Expand all groups": {
			"展开所有分组", "展開所有群組", "すべてのグループを展開", "모든 그룹 펼치기", "Expandir todos los grupos", "Développer tous les groupes",
		},
		"Collapse all groups": {
			"收起所有分组", "收合所有群組", "すべてのグループを折りたたむ", "모든 그룹 접기", "Contraer todos los grupos", "Réduire tous les groupes",
		},
		"Load more repositories": {
			"继续加载仓库", "繼續載入儲存庫", "リポジトリをさらに読み込む", "저장소 더 불러오기", "Cargar más repositorios", "Charger plus de dépôts",
		},
	}
	for key, values := range entries {
		for i, language := range [...]string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
			Translations[language][key] = values[i]
		}
	}
}
