package i18n

func init() {
	registerTranslations("zh-Hans", map[string]string{
		"Show author":                         "显示作者",
		"Separate terms with |":               "多词用 | 分隔",
		"Branch lookup failed":                "查询包含此提交的分支失败",
		"Select as start revision":            "选为起始版本",
		"Select as end revision and compare":  "选为截止版本并比较",
		"Export change information…":          "导出变更信息…",
		"Saved change information":            "已保存变更信息",
		"Could not export change information": "无法导出变更信息",
	})
	registerTranslations("zh-Hant", map[string]string{
		"Show author":                         "顯示作者",
		"Separate terms with |":               "多個關鍵字用 | 分隔",
		"Branch lookup failed":                "查詢包含此提交的分支失敗",
		"Select as start revision":            "選為起始版本",
		"Select as end revision and compare":  "選為截止版本並比較",
		"Export change information…":          "匯出變更資訊…",
		"Saved change information":            "已儲存變更資訊",
		"Could not export change information": "無法匯出變更資訊",
	})
	registerTranslations("ja", map[string]string{
		"Show author":                         "作成者を表示",
		"Separate terms with |":               "検索語を | で区切る",
		"Branch lookup failed":                "ブランチの検索に失敗しました",
		"Select as start revision":            "開始リビジョンに設定",
		"Select as end revision and compare":  "終了リビジョンに設定して比較",
		"Export change information…":          "変更情報をエクスポート…",
		"Saved change information":            "変更情報を保存しました",
		"Could not export change information": "変更情報をエクスポートできませんでした",
	})
	registerTranslations("ko", map[string]string{
		"Show author":                         "작성자 표시",
		"Separate terms with |":               "검색어를 | 로 구분",
		"Branch lookup failed":                "브랜치 조회 실패",
		"Select as start revision":            "시작 리비전으로 선택",
		"Select as end revision and compare":  "끝 리비전으로 선택하고 비교",
		"Export change information…":          "변경 정보 내보내기…",
		"Saved change information":            "변경 정보를 저장했습니다",
		"Could not export change information": "변경 정보를 내보낼 수 없습니다",
	})
	registerTranslations("es", map[string]string{
		"Show author":                         "Mostrar autor",
		"Separate terms with |":               "Separar términos con |",
		"Branch lookup failed":                "Error al buscar ramas",
		"Select as start revision":            "Elegir como revisión inicial",
		"Select as end revision and compare":  "Elegir como revisión final y comparar",
		"Export change information…":          "Exportar información de cambios…",
		"Saved change information":            "Información de cambios guardada",
		"Could not export change information": "No se pudo exportar la información de cambios",
	})
	registerTranslations("fr", map[string]string{
		"Show author":                         "Afficher l’auteur",
		"Separate terms with |":               "Séparer les termes par |",
		"Branch lookup failed":                "Échec de la recherche de branches",
		"Select as start revision":            "Choisir comme révision de départ",
		"Select as end revision and compare":  "Choisir comme révision finale et comparer",
		"Export change information…":          "Exporter les informations de modification…",
		"Saved change information":            "Informations de modification enregistrées",
		"Could not export change information": "Impossible d’exporter les informations de modification",
	})
}
