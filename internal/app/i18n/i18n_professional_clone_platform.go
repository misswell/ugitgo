package i18n

func init() {
	entries := map[string][6]string{
		"Choose a hosting account to browse repositories.": {
			"选择托管账户以浏览仓库。",
			"選擇託管帳戶以瀏覽儲存庫。",
			"リポジトリを閲覧するには、ホスティングアカウントを選択してください。",
			"저장소를 탐색할 호스팅 계정을 선택하세요.",
			"Elige una cuenta de alojamiento para explorar repositorios.",
			"Choisissez un compte d’hébergement pour parcourir les dépôts.",
		},
		"Add GitHub platform": {
			"添加 GitHub 平台", "新增 GitHub 平台", "GitHub プラットフォームを追加", "GitHub 플랫폼 추가", "Añadir la plataforma GitHub", "Ajouter la plateforme GitHub",
		},
		"GitHub is available in Clone. Sign in there to browse your repositories.": {
			"已在「克隆」中启用 GitHub。前往登录即可浏览你的仓库。",
			"已在「複製」中啟用 GitHub。前往登入即可瀏覽你的儲存庫。",
			"「クローン」で GitHub を利用できます。そこでサインインするとリポジトリを参照できます。",
			"이제 복제 화면에서 GitHub를 사용할 수 있습니다. 해당 화면에서 로그인하면 저장소를 볼 수 있습니다.",
			"GitHub está disponible en Clonar. Inicia sesión allí para ver tus repositorios.",
			"GitHub est disponible dans Cloner. Connectez-vous depuis cet écran pour parcourir vos dépôts.",
		},
		"Hide GitHub platform": {
			"隐藏 GitHub 平台", "隱藏 GitHub 平台", "GitHub プラットフォームを非表示", "GitHub 플랫폼 숨기기", "Ocultar la plataforma GitHub", "Masquer la plateforme GitHub",
		},
	}
	for key, values := range entries {
		for i, language := range [...]string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
			Translations[language][key] = values[i]
		}
	}
}
