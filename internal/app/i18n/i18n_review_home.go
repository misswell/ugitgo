package i18n

func init() {
	addMissing(map[string][6]string{
		"Clone %s":          {"克隆 %s", "複製 %s", "%s をクローン", "Clonar %s", "Cloner %s", "%s 복제"},
		"Terminated":        {"已终止", "已終止", "終了しました", "Finalizado", "Terminé", "종료됨"},
		"Close log":         {"关闭日志", "關閉記錄", "ログを閉じる", "Cerrar registro", "Fermer le journal", "로그 닫기"},
		"Show log":          {"显示日志", "顯示記錄", "ログを表示", "Mostrar registro", "Afficher le journal", "로그 표시"},
		"Read-only preview": {"只读预览", "唯讀預覽", "読み取り専用プレビュー", "Vista previa de solo lectura", "Aperçu en lecture seule", "읽기 전용 미리 보기"},
		"Git LFS requires a new folder that does not exist yet.":                          {"Git LFS 仅可用于尚不存在的新目录。", "Git LFS 僅可用於尚不存在的新目錄。", "Git LFS には未作成の新規フォルダーが必要です。", "Git LFS requiere una carpeta que aún no exista.", "Git LFS nécessite un nouveau dossier qui n’existe pas encore.", "Git LFS에는 아직 존재하지 않는 새 폴더가 필요합니다."},
		"Git LFS is unavailable. Install git-lfs or select None to continue without LFS.": {"Git LFS 不可用。请安装 git-lfs，或将 Git LFS 设为“无”后继续。", "Git LFS 無法使用。請安裝 git-lfs 或將 Git LFS 設為「無」後繼續。", "Git LFS が使えません。git-lfs をインストールするか「なし」を選んでください。", "Git LFS no está disponible. Instala git-lfs o selecciona Ninguno.", "Git LFS est indisponible. Installez git-lfs ou choisissez Aucun.", "Git LFS를 사용할 수 없습니다. git-lfs를 설치하거나 없음을 선택하세요."},
		"Local Git LFS setup failed. Check this repository before adding files.":          {"仓库本地 Git LFS 配置失败。请在添加文件前检查该仓库。", "儲存庫本機 Git LFS 設定失敗。請先檢查儲存庫再加入檔案。", "ローカル Git LFS 設定に失敗しました。ファイル追加前にリポジトリを確認してください。", "Falló la configuración local de Git LFS. Revisa el repositorio antes de añadir archivos.", "Échec de la configuration locale de Git LFS. Vérifiez le dépôt avant d’ajouter des fichiers.", "로컬 Git LFS 설정에 실패했습니다. 파일을 추가하기 전에 저장소를 확인하세요."},
		"Move group up":                   {"上移分组", "上移群組", "グループを上へ", "Subir grupo", "Monter le groupe", "그룹 위로 이동"},
		"Move group down":                 {"下移分组", "下移群組", "グループを下へ", "Bajar grupo", "Descendre le groupe", "그룹 아래로 이동"},
		"Move to group":                   {"移动到分组", "移至群組", "グループに移動", "Mover al grupo", "Déplacer vers un groupe", "그룹으로 이동"},
		"New group…":                      {"新建分组…", "新增群組…", "新規グループ…", "Nuevo grupo…", "Nouveau groupe…", "새 그룹…"},
		"Could not save repository group": {"无法保存仓库分组", "無法儲存儲存庫群組", "リポジトリのグループを保存できません", "No se pudo guardar el grupo del repositorio", "Impossible d’enregistrer le groupe du dépôt", "저장소 그룹을 저장할 수 없습니다"},
		"Filter by name, path or group":   {"按名称、路径或分组筛选", "依名稱、路徑或群組篩選", "名前、パス、グループで絞り込む", "Filtrar por nombre, ruta o grupo", "Filtrer par nom, chemin ou groupe", "이름, 경로 또는 그룹으로 필터링"},
		"Open as plain folder":            {"作为普通文件夹打开", "以一般資料夾開啟", "通常のフォルダーとして開く", "Abrir como carpeta normal", "Ouvrir comme simple dossier", "일반 폴더로 열기"},
		"Saved with this recent repository on this device.":               {"描述仅保存在本机的最近仓库记录中。", "描述僅儲存於本機的最近儲存庫記錄。", "この端末の最近のリポジトリにのみ保存します。", "Se guarda con el repositorio reciente en este dispositivo.", "Enregistré avec le dépôt récent sur cet appareil.", "이 기기의 최근 저장소 기록에만 저장됩니다."},
		"Use this folder directly instead of adding the repository name.": {"直接使用此目录，不追加仓库名。", "直接使用此目錄，不附加儲存庫名稱。", "リポジトリ名を追加せずこのフォルダーを使用します。", "Usar esta carpeta sin añadir el nombre del repositorio.", "Utiliser ce dossier sans ajouter le nom du dépôt.", "저장소 이름을 붙이지 않고 이 폴더를 사용합니다."},
		"Enter a single folder name or initialize in the selected path.":  {"请输入单个文件夹名称，或勾选在所选路径初始化。", "請輸入單一資料夾名稱，或勾選在所選路徑初始化。", "フォルダー名を入力するか、選択したパスで初期化してください。", "Indica una carpeta o inicializa en la ruta seleccionada.", "Saisissez un nom de dossier ou initialisez dans le chemin choisi.", "폴더 이름을 입력하거나 선택한 경로에서 초기화하세요."},
		"Copyright holder": {"著作权人", "著作權人", "著作権者", "Titular de los derechos", "Titulaire des droits", "저작권자"},
		"Enter the copyright holder for the license.": {"请填写许可证的著作权人。", "請填寫授權條款的著作權人。", "ライセンスの著作権者を入力してください。", "Indica el titular de los derechos de la licencia.", "Indiquez le titulaire des droits pour la licence.", "라이선스의 저작권자를 입력하세요."},
	})
}
