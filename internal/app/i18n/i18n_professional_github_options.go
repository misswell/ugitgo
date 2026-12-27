package i18n

var professionalGitHubOptionLanguages = [...]string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"}

var professionalGitHubOptionTranslations = map[string][6]string{
	"Repository alias (optional)": {
		"仓库别名（可选）", "儲存庫別名（選填）", "リポジトリの別名（任意）", "저장소 별칭(선택 사항)",
		"Alias del repositorio (opcional)", "Alias du dépôt (facultatif)",
	},
	"Clone type": {
		"克隆类型", "複製類型", "クローンの種類", "복제 유형", "Tipo de clonación", "Type de clonage",
	},
	"Default (full clone)": {
		"默认（完整克隆）", "預設（完整複製）", "既定（完全クローン）", "기본값(전체 복제)",
		"Predeterminado (clonación completa)", "Par défaut (clonage complet)",
	},
	"Use SSH": {
		"使用 SSH", "使用 SSH", "SSH を使用", "SSH 사용", "Usar SSH", "Utiliser SSH",
	},
	"Fetch only the latest %d commits": {
		"仅获取最近 %d 条历史", "僅取得最近 %d 筆提交", "最新 %d 件のコミットのみ取得", "최근 커밋 %d개만 가져오기",
		"Obtener solo los últimos %d commits", "Récupérer uniquement les %d derniers commits",
	},
	"Limit commit history": {
		"限制提交历史", "限制提交歷史", "コミット履歴を制限", "커밋 기록 제한",
		"Limitar el historial de commits", "Limiter l’historique des commits",
	},
	"Do not download submodules": {
		"不下载子模块", "不下載子模組", "サブモジュールをダウンロードしない", "하위 모듈 다운로드 안 함",
		"No descargar submódulos", "Ne pas télécharger les sous-modules",
	},
	"Fetch only the specified branch": {
		"仅获取指定分支", "僅取得指定分支", "指定したブランチのみ取得", "지정한 브랜치만 가져오기",
		"Obtener solo la rama indicada", "Récupérer uniquement la branche indiquée",
	},
	"Download exclusions": {
		"下载排除", "下載排除", "ダウンロードの除外設定", "다운로드 제외", "Exclusiones de descarga", "Exclusions de téléchargement",
	},
	"Blobless and treeless clones defer downloads. Sparse checkout limits the folders on disk.": {
		"无 Blob 或无树克隆会按需下载对象。稀疏检出只控制哪些文件夹出现在工作区。",
		"無 Blob 或無樹複製會按需下載物件。稀疏簽出只控制工作區顯示哪些資料夾。",
		"Blob やツリーを省略すると、必要なときにダウンロードします。スパースチェックアウトは作業フォルダーを絞り込みます。",
		"Blob 또는 트리를 제외하면 필요할 때 다운로드합니다. 희소 체크아웃은 디스크의 폴더만 제한합니다.",
		"Los clones sin blobs o sin árboles aplazan la descarga. El checkout disperso limita las carpetas en disco.",
		"Les clones sans blobs ou sans arbres diffèrent les téléchargements. L’extraction partielle limite les dossiers sur le disque.",
	},
}

func init() {
	for key, translations := range professionalGitHubOptionTranslations {
		for i, lang := range professionalGitHubOptionLanguages {
			Translations[lang][key] = translations[i]
		}
	}
}
