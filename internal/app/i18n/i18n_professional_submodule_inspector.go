package i18n

func init() {
	for i, code := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for key, labels := range map[string][6]string{
			"Repository address":        {"仓库地址", "儲存庫位址", "リポジトリアドレス", "저장소 주소", "Dirección del repositorio", "Adresse du dépôt"},
			"Edit submodule":            {"编辑子模块", "編輯子模組", "サブモジュールを編集", "하위 모듈 편집", "Editar submódulo", "Modifier le sous-module"},
			"Close submodule inspector": {"关闭子模块面板", "關閉子模組面板", "サブモジュールパネルを閉じる", "하위 모듈 패널 닫기", "Cerrar panel del submódulo", "Fermer le panneau du sous-module"},
			"Read-only path and branch": {"路径和分支为只读", "路徑和分支為唯讀", "パスとブランチは読み取り専用", "경로와 브랜치는 읽기 전용", "Ruta y rama de solo lectura", "Chemin et branche en lecture seule"},
			"Updated submodule":         {"已更新子模块", "已更新子模組", "サブモジュールを更新しました", "하위 모듈을 업데이트했습니다", "Submódulo actualizado", "Sous-module mis à jour"},
			"Current version":           {"当前版本", "目前版本", "現在のバージョン", "현재 버전", "Versión actual", "Version actuelle"},
			"Commit Date":               {"提交日期", "提交日期", "コミット日時", "커밋 날짜", "Fecha del commit", "Date du commit"},
			"Commit Message":            {"提交信息", "提交訊息", "コミットメッセージ", "커밋 메시지", "Mensaje del commit", "Message du commit"},
			"Sync status":               {"同步状态", "同步狀態", "同期状態", "동기화 상태", "Estado de sincronización", "État de synchronisation"},
			"Not initialized":           {"尚未初始化", "尚未初始化", "未初期化", "초기화되지 않음", "Sin inicializar", "Non initialisé"},
			"Synchronized":              {"已同步", "已同步", "同期済み", "동기화됨", "Sincronizado", "Synchronisé"},
			"Out of sync":               {"未同步", "未同步", "未同期", "동기화되지 않음", "Sin sincronizar", "Non synchronisé"},
		} {
			Translations[code][key] = labels[i]
		}
	}
}
