package i18n

var professionalExternalToolLabels = map[string][6]string{
	"External diff":  {"外部差异工具", "外部差異工具", "外部差分ツール", "외부 비교 도구", "Comparación externa", "Comparaison externe"},
	"External merge": {"外部合并工具", "外部合併工具", "外部マージツール", "외부 병합 도구", "Fusión externa", "Fusion externe"},
	"Select a complete local text diff or a three-stage conflict in Changes.": {
		"请在更改页选择完整的本地文本差异，或具有三个阶段的冲突。",
		"請在變更頁選擇完整的本機文字差異，或具有三個階段的衝突。",
		"変更画面でローカルのテキスト差分全体、または 3 段階すべてが揃った競合を選択してください。",
		"변경 사항에서 전체 로컬 텍스트 차이 또는 세 단계가 모두 있는 충돌을 선택하세요.",
		"Selecciona una comparación de texto local completa o un conflicto con las tres etapas en Cambios.",
		"Dans Modifications, sélectionnez une comparaison locale de texte intégrale ou un conflit avec les trois versions.",
	},
}

func init() {
	for i, code := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for key, labels := range professionalExternalToolLabels {
			Translations[code][key] = labels[i]
		}
	}
}
