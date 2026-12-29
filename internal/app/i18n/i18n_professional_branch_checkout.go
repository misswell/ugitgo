package i18n

func init() {
	labels := map[string][6]string{
		"Branch switch needs attention": {
			"切换分支需要处理", "切換分支需要處理", "ブランチ切り替えの確認が必要です",
			"브랜치 전환 확인 필요", "Revisa el cambio de rama", "Vérifier le changement de branche",
		},
		"Review backup": {
			"查看备份", "檢視備份", "バックアップを確認",
			"백업 확인", "Ver copia de seguridad", "Voir la sauvegarde",
		},
		"The branch switch backup is no longer listed.": {
			"储藏列表中已找不到这次切换的备份。", "儲藏清單中已找不到這次切換的備份。", "切り替え時のバックアップがスタッシュ一覧にありません。",
			"전환 백업이 스태시 목록에 없습니다.", "La copia del cambio de rama ya no está en el alijo.", "La sauvegarde du changement de branche ne figure plus dans la réserve.",
		},
		"Git could not restore all untracked files. Review the originals in the backup before applying them individually.": {
			"有未跟踪文件无法恢复。请在备份中查看原始内容，再逐个选择要恢复的文件。", "有未追蹤檔案無法還原。請在備份中檢視原始內容，再逐一選擇要還原的檔案。", "一部の未追跡ファイルを復元できませんでした。バックアップで元の内容を確認し、個別に復元してください。",
			"일부 추적되지 않은 파일을 복원할 수 없습니다. 백업에서 원본을 확인한 후 개별적으로 복원하세요.", "Git no pudo restaurar todos los archivos sin seguimiento. Revisa los originales en la copia antes de restaurarlos uno a uno.", "Git n’a pas pu rétablir tous les fichiers non suivis. Vérifiez les originaux dans la sauvegarde avant de les rétablir un par un.",
		},
		"Current is %s. Incoming is your local version from before the switch. A backup is in Stashed Changes.": {
			"当前版本来自 %s，传入版本是切换前的本地修改。备份在“储藏的变更”中。", "目前版本來自 %s，傳入版本是切換前的本機修改。備份在「儲藏的變更」中。", "現在の内容は %s、取り込み側は切り替え前のローカル変更です。スタッシュにバックアップがあります。",
			"현재 버전은 %s, 수신 버전은 전환 전의 로컬 변경 사항입니다. 스태시에 백업이 있습니다.", "La versión actual es de %s. La entrante contiene tus cambios locales. Hay una copia en el alijo.", "La version actuelle vient de %s, la version entrante contient vos modifications locales. Une sauvegarde est disponible dans la réserve.",
		},
		"Choose an option": {
			"请选择", "請選擇", "処理を選択",
			"처리 방법 선택", "Elige una opción", "Choisissez une option",
		},
		"Keep my changes in Stashed Changes": {
			"保留我的修改在“储藏的变更”中", "將我的修改保留在「儲藏的變更」中", "変更をスタッシュに保存",
			"변경 사항을 스태시에 보관", "Guardar mis cambios en el alijo", "Mettre mes modifications de côté",
		},
		"Save changed files in Stashed Changes. Restore them from the bottom of the Changes list.": {
			"变更列表中的修改文件将保存在“储藏的变更”，可通过变更列表下方“储藏的变更”恢复", "將檔案儲藏起來，稍後可從變更清單下方的「儲藏的變更」還原。", "変更一覧の下にあるスタッシュから、保存したファイルを復元できます。",
			"변경 목록 아래의 스태시에서 저장한 파일을 복원할 수 있습니다.", "Podrás restaurar los archivos desde el alijo al pie de la lista de cambios.", "Vous pourrez les restaurer depuis la réserve au bas de la liste des modifications.",
		},
		"Bring my changes to %s": {
			"把我的修改带到%s", "將我的修改帶到%s", "変更を %s に引き継ぐ",
			"내 변경 사항을 %s 브랜치로 가져가기", "Llevar mis cambios a %s", "Transférer mes modifications vers %s",
		},
		"Bring the files in the Changes list to the new branch.": {
			"变更列表中的修改文件将跟随您到新分支", "變更清單中的檔案將跟隨您到新分支。", "変更したファイルを切り替え先に適用します。",
			"변경 목록에 있는 파일을 새 브랜치에 적용합니다.", "Los archivos modificados se aplicarán en la nueva rama.", "Vos fichiers modifiés seront appliqués à la nouvelle branche.",
		},
		"Discard local changes": {
			"放弃变更", "放棄變更", "変更を破棄",
			"변경 사항 버리기", "Descartar los cambios locales", "Abandonner les modifications locales",
		},
		"Discard all local changes": {
			"放弃所有本地的变更", "放棄所有本機變更", "ローカルの変更をすべて破棄",
			"모든 로컬 변경 사항 버리기", "Descartar todos los cambios locales", "Abandonner toutes les modifications locales",
		},
		"Discard all local changes before switching branches. This cannot be undone.": {
			"切换到新分支前放弃所有本地的变更(放弃的变更无法恢复)", "切換分支前放棄所有本機變更，放棄後將無法復原。", "切り替え前にローカルの変更をすべて破棄します。元に戻せません。",
			"전환하기 전에 모든 로컬 변경 사항 버리기. 이 작업은 되돌릴 수 없습니다.", "Descartar todos los cambios locales antes de cambiar de rama. No se puede deshacer.", "Abandonner toutes les modifications locales avant le changement de branche. Cette action est irréversible.",
		},
		"A backup is available in Stashed Changes.": {
			"原始修改已备份，可在“储藏的变更”中查看。", "原始修改已備份，可在「儲藏的變更」中查看。", "元の変更はスタッシュに保存されています。",
			"원래 변경 사항의 백업이 스태시에 있습니다.", "Hay una copia en el alijo.", "Une sauvegarde est disponible dans la réserve.",
		},
		"Save your open editors before switching branches.": {
			"请先保存编辑器中的修改，再切换分支。", "請先儲存編輯器中的修改，再切換分支。", "切り替える前に編集中のファイルを保存してください。",
			"브랜치를 전환하기 전에 편집 내용을 저장하세요.", "Guarda los archivos abiertos antes de cambiar de rama.", "Enregistrez les fichiers ouverts avant de changer de branche.",
		},
		"There are file conflicts in this repository. Resolve them before continuing.": {
			"当前仓库存在文件冲突，请解决冲突", "目前的儲存庫有檔案衝突，請先解決。", "競合を解決してから続行してください。",
			"이 저장소의 파일 충돌을 먼저 해결하세요.", "Resuelve los conflictos de archivos antes de continuar.", "Résolvez les conflits de fichiers avant de continuer.",
		},
	}
	for i, language := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		entries := make(map[string]string, len(labels))
		for key, translations := range labels {
			entries[key] = translations[i]
		}
		registerTranslations(language, entries)
	}
}
