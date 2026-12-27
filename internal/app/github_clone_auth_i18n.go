package app

import (
	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func init() {
	entries := map[string][6]string{
		repository.ErrGitHubCloneTarget.Error(): {
			"克隆地址与所选 github.com 仓库不匹配。", "複製位址與所選的 github.com 儲存庫不符。",
			"クローン URL が選択した github.com リポジトリと一致しません。", "복제 URL이 선택한 github.com 저장소와 일치하지 않습니다.",
			"La URL de clonación no corresponde al repositorio de github.com seleccionado.", "L’URL de clonage ne correspond pas au dépôt github.com sélectionné.",
		},
		repository.ErrGitHubCloneScope.Error(): {
			"通过 HTTPS 克隆 GitHub 私有仓库需要支持 Unix 套接字的本地完整克隆或浅克隆。请改用 SSH。",
			"透過 HTTPS 複製 GitHub 私人儲存庫需要支援 Unix 通訊端的本機完整複製或淺層複製。請改用 SSH。",
			"GitHub のプライベートリポジトリを HTTPS でクローンするには、Unix ソケットに対応したローカルの完全クローンまたは浅いクローンが必要です。SSH をご利用ください。",
			"비공개 GitHub 저장소를 HTTPS로 복제하려면 Unix 소켓을 지원하는 로컬 전체 복제 또는 얕은 복제가 필요합니다. SSH를 사용하세요.",
			"La clonación privada de GitHub por HTTPS requiere una clonación local completa o superficial con sockets Unix. Usa SSH.",
			"Le clonage privé GitHub par HTTPS nécessite un clone local complet ou superficiel avec des sockets Unix. Utilisez SSH.",
		},
		repository.ErrGitHubCloneFailed.Error(): {
			"克隆 GitHub 私有仓库失败。请检查网络、代理和仓库权限，或改用 SSH。",
			"無法複製 GitHub 私人儲存庫。請檢查網路、代理與儲存庫權限，或改用 SSH。",
			"GitHub のプライベートリポジトリをクローンできませんでした。ネットワーク、プロキシ、アクセス権を確認するか、SSH をご利用ください。",
			"비공개 GitHub 저장소를 복제하지 못했습니다. 네트워크, 프록시 및 저장소 권한을 확인하거나 SSH를 사용하세요.",
			"No se pudo clonar el repositorio privado de GitHub. Comprueba la conexión, el proxy y los permisos o usa SSH.",
			"Échec du clonage du dépôt privé GitHub. Vérifiez la connexion, le proxy et les droits d’accès au dépôt ou utilisez SSH.",
		},
		repository.ErrCloneSubmodules.Error(): {
			"主仓库已克隆，但子模块初始化失败。", "主儲存庫已複製，但子模組初始化失敗。",
			"メインリポジトリのクローンは完了しましたが、サブモジュールを初期化できませんでした。", "기본 저장소는 복제했지만 하위 모듈 초기화에 실패했습니다.",
			"Se clonó el repositorio principal, pero no se pudieron inicializar los submódulos.", "Le dépôt principal a été cloné, mais ses sous-modules n’ont pas pu être initialisés.",
		},
	}
	for key, values := range entries {
		for i, lang := range [...]string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
			i18n.Translations[lang][key] = values[i]
		}
	}
}
