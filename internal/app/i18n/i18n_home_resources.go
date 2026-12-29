package i18n

func init() {
	registerTranslations("zh-Hans", map[string]string{
		"List": "列表", "Tree": "树形", "Workspace path bar": "工作区路径栏",
		"Resource links":     "资源链接",
		"ugitgo help":        "ugitgo 帮助文档",
		"Feedback & support": "反馈与支持",
	})
	registerTranslations("zh-Hant", map[string]string{
		"List": "列表", "Tree": "樹狀", "Workspace path bar": "工作區路徑列",
		"Resource links":     "資源連結",
		"ugitgo help":        "ugitgo 說明文件",
		"Feedback & support": "意見與支援",
	})
	registerTranslations("ja", map[string]string{
		"List": "一覧", "Tree": "ツリー", "Workspace path bar": "作業ツリーのパスバー",
		"Resource links":     "リソース",
		"ugitgo help":        "ugitgo ヘルプ",
		"Feedback & support": "ご意見とサポート",
	})
	registerTranslations("ko", map[string]string{
		"List": "목록", "Tree": "트리", "Workspace path bar": "작업 공간 경로 표시줄",
		"Resource links":     "자료 링크",
		"ugitgo help":        "ugitgo 도움말",
		"Feedback & support": "피드백 및 지원",
	})
	registerTranslations("es", map[string]string{
		"List": "Lista", "Tree": "Árbol", "Workspace path bar": "Barra de ruta del espacio de trabajo",
		"Resource links":     "Recursos",
		"ugitgo help":        "Ayuda de ugitgo",
		"Feedback & support": "Ayuda y sugerencias",
	})
	registerTranslations("fr", map[string]string{
		"List": "Liste", "Tree": "Arbre", "Workspace path bar": "Barre de chemin de l’espace de travail",
		"Resource links":     "Ressources",
		"ugitgo help":        "Aide ugitgo",
		"Feedback & support": "Avis et assistance",
	})
}
