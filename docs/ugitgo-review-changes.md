# 变更页验收表

参考为 [本机 UGit 5.56.0 Community 历史实测](ugitgo-parity-CN.md) 第 04、07、08 节。下表“历史”指该文档中的项目旧版实测，“截图”指已有项目样图，“静态”指当前源码。“自动化”列仅列出可复验的测试名，★ 为本轮新增。**本轮未开 GUI，未运行 Go 测试，所有新行为均待实机。**

截图取自 `after/parity-shell-zh-dark-changes.png`、`followup/review-compact-changes.png`、`changes-divider-160.png`、`changes-divider-240.png`、`review-conflict.png`。前两图下栏为真实索引，不能据此验收独立待提交。截图均早于下列修复。

## 变更、分组与待提交

| 可见入口 | 参考行为 | 项目对应行为 | 自动化 | 缺口或待实机 |
|---|---|---|---|---|
| ⌘1、左右分隔线、收起文件列表 | 1864 宽时右侧 487，可拖 | 截图右栏约 487，静态支持记忆拖宽 | `TestParityProfessionalChangesFlatToolbarAndDiffRatio`、`TestChangesToolbarAfterDividerDrag` | 待复验重开和窄窗 |
| 排序、列表、树形、搜索、前后结果、过滤、更多 | 左排序、中间模式、右搜索及更多 | 静态可按路径、文件名、状态排序，窄窗排序进更多，保留刷新、审阅、补丁和恢复 | `TestProfessionalReviewChangesSortAndLayout`、`TestProfessionalChangesSearchAlignment` | 截图 160、240 宽搜索分两行，搜索落在模式旁，未完全靠右 |
| Default、折叠、分隔线、选中行 | 上区 Default，空区保留标题，行高 25，选中 #3c3c3c | 截图标题约 y136、y470。静态 Default 为标题内文字，深色选择限指定主题。新改动保留独立模式空仓库双标题和撤销入口 | ★ `TestProfessionalChangesCleanKeepsPendingHeaders`、`TestParityProfessionalChangesUGitDarkSelectedRows` | 右键创建、自定义分组未见实现。共用标题高 32，行距待量测。过滤无匹配仍为清空筛选页 |
| 单击、双击、上下箭头、批量、拖放 | 预览或在两区间移动，不改索引 | 历史 README 已暂存仍在上区，双击示例 3/0 → 2/1 → 3/0。静态支持匹配项批量移动，新改动保留移走最后一项时的分隔高度 | `TestParityIndependentPendingLayoutAndDoubleClick`、`TestParityIndependentPendingBatchAllAndFilteredStage`、★ `TestProfessionalChangesMovingLastFileKeepsDivider` | 行间跨区拖放未见绑定，拖动分隔线只改尺寸 |
| 文件右键添加或移出、储藏、放弃、补丁 | 随分区切换命令，取消无副作用 | 静态有对应菜单和放弃确认。索引模式同名命令直接走暂存或取消暂存 | `TestParityProfessionalChangesContextMenuPrimaryCommands`、`TestChangesDownloadAsPatch`、`TestStashSelectedFileKeepsScopeThroughConfirmation` | 首个用例测索引模式，独立模式右键、取消及隐藏项仍需复核 |
| 右键外部差异、历史、追溯、路径、编辑器 | 作用于所点文件 | 静态有工具、文件历史、追溯、复制相对及绝对路径、编辑器入口 | `TestProfessionalExternalDiffMenus`、`TestFileRowMenuOpensNewFileBlameInEditor` | Git 停止跟踪、LFS、树中定位及 Finder 同级入口未确认，jj 停止跟踪另计 |
| Git 索引模式、按块或按行暂存 | 普通选择独立，保留精细暂存 | 静态仅支持所选路径提交的普通本地 Git 使用独立模式。部分暂存提示切索引，冲突及操作中回到索引 | `TestParityIndependentPendingPartialOpensIndexMode`、`TestParityIndependentPendingModeSwitchAndDiffSession`、`TestCurrentHunkButtonsNavigateAndStageOnlyOneHunk`、`TestStageSelectedLinesSendsOnlyTheirPatch` | 待核对取消、模式往返及原索引对象 |

## 差异与提交

| 可见入口 | 参考行为 | 项目对应行为 | 自动化 | 缺口或待实机 |
|---|---|---|---|---|
| 文件名、编码、左右版本、暂存标识 | 默认并排显示基础版本和本地修改 | 截图有 UTF-8 但缺左右标题。静态修复后按两列展示，索引侧标暂存版本，换行仅在可验证时附加 | ★ `TestProfessionalDiffSidesWithoutVerifiedMetadata`、`TestProfessionalDiffMetadataViewSwitchesFiles`、`TestParityIndependentPendingFileHeaderShowsRealIndexState` | 待验快速切换、窄栏、二进制、远程、部分补丁和追溯 |
| 整文件、上下差异、并排或统一、追溯、历史、更多、⌘D | 文件与差异切换，⌘3/4 导航 | 静态整文件扩展上下文，另有编辑、忽略空白、折行、导出及外部工具 | `TestProfessionalDiffHeaderLayoutAndOptions`、`TestProfessionalDiffControlsStayVisibleAndOperate`、`TestProfessionalExternalDiffShortcutFocusAndOverride` | 整文件上下文与原版文件视图是否等价、快捷键焦点待验 |
| 推送到远程、修订、信息框、展开、头像、提交到分支 | 单多行框，未选或缺信息禁用 | 历史信息框 y837 高 100。静态推送主动勾选，本地成功后再确认，修订保留确认，长说明另有展开入口 | `TestProfessionalCommitBoxUnifiedMessageBindings`、`TestProfessionalCommitBoxAmendUsesExistingConfirmation`、`TestProfessionalCommitBoxPushAfterCommitCanRetryWithoutRecommitting` | 参考样例推送已勾选，项目默认关。待验窄栏、无身份和拒绝推送 |
| 提交、上次提交时间、摘要、撤销 | 只提交选中项，底行可撤销 | 历史只提交 example.go，README 暂存对象不变，确认撤销后两者暂存。静态仅可安全撤销的 HEAD 显示入口 | `TestParityIndependentPendingCommitRequestsSelectedPaths`、`TestParityIndependentPendingCommitFailureAndGuards`、`TestProfessionalCommitBoxOffersSafeUndoForHead` | 待在隔离库复验钩子拒绝、并发 HEAD、失败回滚和软重置 |

## 冲突与储藏

| 可见入口 | 参考行为 | 项目对应行为 | 自动化 | 缺口或待实机 |
|---|---|---|---|---|
| 通栏中止、查看冲突、继续 | 橙色通栏高 30，定位未解决项 | 截图全宽通栏，另有禁用的继续。静态查看冲突会清过滤并展开路径，中止需确认 | `TestProfessionalConflictShellBannerAndNavigation`、`TestProfessionalReviewConflictNavigationRevealsHiddenFile` | 下区分冲突与已暂存两个标题，参考同列。取消后三阶段待查 |
| 保留 HEAD、采用传入、标为已解决、编辑器、恢复、外部合并 | 专用入口处理冲突 | 静态空格与全部暂存保护冲突，另有逐块处理和恢复。历史手动解决后可提交双亲合并 | `TestProfessionalConflictSpaceGuardsAndMarkResolvedStillStages`、`TestConflictResolverLineActionsFitAndResolve`、`TestProfessionalExternalMergeMenuUsesStagesOnly` | 表格合并和右键恢复入口未逐项对齐 |
| 解决后自动提交 | 默认关闭 | 静态限可校验的普通本地合并，保留钩子，不自动推送 | `TestProfessionalMergeAutoDefaultOffDoesNotCommit`、`TestProfessionalMergeAutoRealInteractionRejectsNewStaging` | 截图禁用态不足以证明可用，待验最后一项、钩子拒绝和中止重开 |
| 储藏条、Ctrl+H、刷新、关闭 | 右侧两栏，保留左侧，空态分别提示 | 历史 Ctrl+H 可往返。静态默认各半，打开后条目提示改为返回差异 | ★ `TestProfessionalChangesStashToggleDescribesNextAction`、`TestParityProfessionalChangesCtrlHStashEmptyStates` | 待验真实窗口焦点与两栏宽度 |
| 应用、弹出、删除、文件详情 | 查看内容，核对确认、取消和失败保留 | 静态覆盖弹出取消、文件级操作及储藏编号变化 | `TestParityProfessionalChangesSideBySideAndCtrlHStashOverlay`、`TestStashFileApplyAndDiscardAskAndRun`、`TestStashActionsUseTheNumberTheStashHasNow` | 面板内各操作与独立储藏页需分开验收，失败保留未实测 |
