package i18n

func init() {
	entries := map[string][6]string{
		"Choose an SSH connection": {
			"选择 SSH 连接", "選擇 SSH 連線", "SSH 接続を選択", "SSH 연결 선택", "Elegir una conexión SSH", "Choisir une connexion SSH",
		},
		"Manage SSH": {
			"管理 SSH", "管理 SSH", "SSH を管理", "SSH 관리", "Gestionar SSH", "Gérer SSH",
		},
		"Choose a public GitHub repository and HTTPS. Local credentials cannot be forwarded.": {
			"请选择公开的 GitHub 仓库和 HTTPS 方式。无法转发本地凭据。",
			"請選擇公開的 GitHub 儲存庫和 HTTPS 方式。無法轉送本機憑證。",
			"公開 GitHub リポジトリと HTTPS を選択してください。ローカルの認証情報は転送できません。",
			"공개 GitHub 저장소와 HTTPS를 선택하세요. 로컬 인증 정보는 전달할 수 없습니다.",
			"Elige un repositorio público de GitHub y HTTPS. No se pueden reenviar credenciales locales.",
			"Choisissez un dépôt GitHub public et HTTPS. Les identifiants locaux ne peuvent pas être transmis.",
		},
		"Use a full or shallow clone without sparse checkout or jj.": {
			"请选择完整克隆或浅克隆，并关闭稀疏检出和 jj。", "請選擇完整複製或淺層複製，並關閉稀疏簽出和 jj。",
			"スパースチェックアウトと jj を無効にし、完全または浅いクローンを選択してください。",
			"희소 체크아웃과 jj를 끄고 전체 또는 얕은 복제를 선택하세요.",
			"Elige una clonación completa o superficial sin extracción dispersa ni jj.",
			"Choisissez un clonage complet ou superficiel sans extraction partielle ni jj.",
		},
		"Remote clones skip submodules to avoid contacting other repositories.": {
			"远程克隆会跳过子模块，避免访问其他仓库。", "遠端複製會略過子模組，避免存取其他儲存庫。",
			"他のリポジトリへの接続を避けるため、リモートクローンではサブモジュールをスキップします。",
			"다른 저장소에 연결하지 않도록 원격 복제 시 하위 모듈을 건너뜁니다.",
			"La clonación remota omite los submódulos para evitar acceder a otros repositorios.",
			"Le clonage distant ignore les sous-modules pour éviter de contacter d’autres dépôts.",
		},
		"Clone without submodules": {
			"跳过子模块并克隆", "略過子模組並複製", "サブモジュールなしでクローン", "하위 모듈 없이 복제",
			"Clonar sin submódulos", "Cloner sans sous-modules",
		},
		"Enter a new remote folder starting with / or ~/ under an existing directory.": {
			"请在已有远程目录下指定新文件夹，路径以 / 或 ~/ 开头。",
			"請在現有遠端目錄下指定新資料夾，路徑以 / 或 ~/ 開頭。",
			"既存のリモートディレクトリ内に新しいフォルダーを / または ~/ で始まるパスで指定してください。",
			"기존 원격 디렉터리 아래에 / 또는 ~/ 로 시작하는 새 폴더 경로를 입력하세요.",
			"Indica una carpeta remota nueva dentro de un directorio existente con una ruta que empiece por / o ~/.",
			"Indiquez un nouveau dossier distant dans un répertoire existant avec un chemin commençant par / ou ~/.",
		},
		"Choose a valid branch or tag, or leave it blank for the default branch.": {
			"请选择有效的分支或标签，留空则使用默认分支。", "請選擇有效的分支或標籤，留空則使用預設分支。",
			"有効なブランチかタグを選択してください。空欄の場合は既定のブランチを使用します。",
			"올바른 브랜치나 태그를 선택하세요. 비워 두면 기본 브랜치를 사용합니다.",
			"Elige una rama o etiqueta válida o deja el campo vacío para usar la rama predeterminada.",
			"Choisissez une branche ou une étiquette valide ou laissez ce champ vide pour utiliser la branche par défaut.",
		},
		"Check the SSH connection and trust its host key in SSH workspaces first.": {
			"请先在 SSH 工作区检查连接并确认信任主机密钥。", "請先在 SSH 工作區檢查連線並確認信任主機金鑰。",
			"先に SSH ワークスペースで接続を確認し、ホスト鍵を信頼してください。",
			"먼저 SSH 작업 공간에서 연결을 확인하고 호스트 키를 신뢰하세요.",
			"Primero verifica la conexión SSH y acepta la clave del servidor en los espacios de trabajo SSH.",
			"Vérifiez la connexion et approuvez la clé de l’hôte dans les espaces de travail SSH au préalable.",
		},
		"Remote clone failed": {
			"远程克隆失败", "遠端複製失敗", "リモートクローンに失敗しました", "원격 복제 실패", "Error de clonación remota", "Échec du clonage distant",
		},
		"Check Git on the remote host and inspect the destination before retrying.": {
			"请检查远程主机上的 Git 和目标目录后再重试。", "請檢查遠端主機上的 Git 和目標目錄後再試一次。",
			"リモートホストの Git と保存先を確認してから再試行してください。",
			"원격 호스트의 Git과 대상 디렉터리를 확인한 후 다시 시도하세요.",
			"Comprueba Git en el servidor remoto y revisa el destino antes de volver a intentarlo.",
			"Vérifiez Git sur l’hôte distant et inspectez le dossier cible avant de réessayer.",
		},
		"SSH settings changed. Open the remote repository manually.": {
			"SSH 配置已更改。请手动打开远程仓库。", "SSH 設定已變更。請手動開啟遠端儲存庫。",
			"SSH 設定が変更されました。リモートリポジトリを手動で開いてください。",
			"SSH 설정이 변경되었습니다. 원격 저장소를 직접 여세요.",
			"La configuración SSH ha cambiado. Abre el repositorio remoto manualmente.",
			"Les réglages SSH ont changé. Ouvrez le dépôt distant manuellement.",
		},
	}
	for key, values := range entries {
		for i, lang := range [...]string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
			Translations[lang][key] = values[i]
		}
	}
}
