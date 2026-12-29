package i18n

func init() {
	registerTranslations("zh-Hans", map[string]string{
		"Hosting": "托管服务", "Templates": "模板", "1 file": "1 个文件",
	})
	registerTranslations("zh-Hant", map[string]string{
		"Hosting": "託管服務", "Templates": "範本", "1 file": "1 個檔案",
	})
	registerTranslations("ja", map[string]string{
		"Hosting": "ホスティング", "Templates": "テンプレート", "1 file": "1 個のファイル",
	})
	registerTranslations("ko", map[string]string{
		"Hosting": "호스팅", "Templates": "템플릿", "1 file": "파일 1개",
	})
	registerTranslations("es", map[string]string{
		"Hosting": "Servicios", "Templates": "Plantillas", "1 file": "1 archivo",
	})
	registerTranslations("fr", map[string]string{
		"Hosting": "Services", "Templates": "Modèles", "1 file": "1 fichier",
	})
}
