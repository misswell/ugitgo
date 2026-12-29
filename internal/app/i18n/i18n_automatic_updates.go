package i18n

func init() {
	registerTranslations("zh-Hans", map[string]string{
		"Install updates automatically":             "自动安装更新",
		"Apply verified updates on the next launch": "已验证的更新会在下次启动时生效",
	})
	registerTranslations("zh-Hant", map[string]string{
		"Install updates automatically":             "自動安裝更新",
		"Apply verified updates on the next launch": "已驗證的更新會在下次啟動時生效",
	})
	registerTranslations("ja", map[string]string{
		"Install updates automatically":             "更新を自動的にインストール",
		"Apply verified updates on the next launch": "検証済みの更新は次回起動時に適用されます",
	})
	registerTranslations("ko", map[string]string{
		"Install updates automatically":             "업데이트 자동 설치",
		"Apply verified updates on the next launch": "검증된 업데이트는 다음 실행 시 적용됩니다",
	})
	registerTranslations("es", map[string]string{
		"Install updates automatically":             "Instalar actualizaciones automáticamente",
		"Apply verified updates on the next launch": "Las actualizaciones verificadas se aplican en el próximo inicio",
	})
	registerTranslations("fr", map[string]string{
		"Install updates automatically":             "Installer automatiquement les mises à jour",
		"Apply verified updates on the next launch": "Les mises à jour vérifiées seront appliquées au prochain démarrage",
	})
}
