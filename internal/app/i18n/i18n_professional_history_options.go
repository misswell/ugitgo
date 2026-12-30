package i18n

func init() {
	registerTranslations("zh-Hans", map[string]string{
		"%d copied files":              "%d 复制",
		"%d renamed files":             "%d 重命名",
		"%d deleted files":             "%d 删除",
		"%d modified files":            "%d 修改",
		"%d added files":               "%d 新增",
		"Search with wildcards":        "支持通配符搜索",
		"Show added and deleted lines": "显示增加/减少行数",
		"History file type":            "历史文件类型", "File type": "文件类型", "Filter changed files by type": "按类型筛选变更文件",
		"All file types": "全部文件类型", "Files without extension": "无扩展名文件", "Show branches": "显示分支",
		"Show file sizes": "显示大小", "Show committed file sizes": "显示提交中的文件大小", "Size": "大小",
		"File sizes unavailable": "文件大小不可用", "Size unavailable": "大小不可用", "More history detail actions": "更多历史详情操作",
	})
	registerTranslations("zh-Hant", map[string]string{
		"%d copied files":              "%d 複製",
		"%d renamed files":             "%d 重新命名",
		"%d deleted files":             "%d 刪除",
		"%d modified files":            "%d 修改",
		"%d added files":               "%d 新增",
		"Search with wildcards":        "支援萬用字元搜尋",
		"Show added and deleted lines": "顯示增加/減少行數",
		"History file type":            "歷史檔案類型", "File type": "檔案類型", "Filter changed files by type": "依類型篩選變更檔案",
		"All file types": "全部檔案類型", "Files without extension": "無副檔名檔案", "Show branches": "顯示分支",
		"Show file sizes": "顯示大小", "Show committed file sizes": "顯示提交中的檔案大小", "Size": "大小",
		"File sizes unavailable": "檔案大小無法取得", "Size unavailable": "大小無法取得", "More history detail actions": "更多歷史詳情操作",
	})
}
