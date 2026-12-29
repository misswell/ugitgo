# 历史、文件预览与分支比较验收

从历史页操作目录树、分支和标签菜单的后续结果见[交互复验](ugitgo-interaction-review-CN.md)。

**历史实测**取自 [UGit 5.56.0 Community 对照记录](ugitgo-parity-CN.md) 第 05、07 节。**截图**仅指项目旧图，宽窗为 `after/parity-shell-zh-dark-history.png`，窄窗与预览为 `followup/review-compact-history.png`、`followup/review-history-file-preview.png`，后两张与 after 同名图逐字节相同。截图不能证明点击结果。

本轮实测指本机原版补核，项目行为列描述当前实现，自动化列列出测试入口。旧截图不代表 v0.1.9，原生复验结果见[总表](ugitgo-review-CN.md)。

## 历史列表与工具栏

| 入口 | 参考行为 | 项目行为 | 自动化目标 | 缺口与实机检查 |
| --- | --- | --- | --- | --- |
| ⌘2、提交行、中间分隔线、分支抽屉 | 历史实测 1864 宽时左栏 765，工具行 44，行约 26。本轮实测中间可拖拽，时间在作者前 | 已改为图线、摘要、引用、时间、头像及作者、8 位 SHA。保留单击更新详情和列表与详情分隔条 | `TestProfessionalHistoryColumnOrderCompactAndAuthor`、`TestParityHistoryLayoutAndQuickControls`、`TestParityHistoryKeepsReferenceWidthWithBranchDrawer` | 拖动按左右面板理解，未加行内列宽拖动。待核缩放、长引用及窄窗 |
| 当前分支下拉 | 限定历史范围 | 当前、全部、本地和远端、更多分支，选择不检出 | `TestProfessionalHistoryBranchScopeControls` | 超过 30 项、分离 HEAD 待核 |
| 搜索、清除、筛选、更多 → 清空筛选 | 多词用竖线分隔 | 已加提示，空词和重复词去除，各词按同一范围查找，合并去重。按日期或拓扑排序时先修正可见的直接父子顺序再分页 | `TestProfessionalHistoryMultiTermOrderBeforePaging`、`TestParityHistoryMultiSearchWildcardAndFilterIsolation`、`TestProfessionalHistoryAdvancedFilterOpensFromToolbarAndMenu` | 跨隐藏祖先的全局拓扑与多分支分页待核 |
| 用户、日期 | 有独立入口 | 不限、作者及更多，7/30/90 天、1 年、自定义。窄窗收进更多 | `TestProfessionalHistoryQuickSearchAuthorAndDate`、`TestProfessionalHistoryNarrowMoreMenuKeepsAuthorAndSort` | 原版预设、边界日期和键盘焦点待核 |
| 高亮提交、排序 | 图线高亮、排序 | 选中、跟随、停止，日期或拓扑。本轮修复首尾相同而中间换序时图线沿用旧行 | `TestProfessionalHistorySortReplacesMiddleLanes`（新增）、`TestProfessionalHistoryLanesRefsAndFileCount` | 新测覆盖缓存，待点击两种排序并核对多分支高亮及选中 SHA |
| 更多 → 显示作者、紧凑行、多选、刷新、收起 | 本轮实测作者显示可切换。紧凑尺寸未测 | 已加本页作者开关，联动头像，不改作者筛选。普通行 26，紧凑 22 隐藏头像，窄于 430 隐藏作者。保留图模式、多选、历史变更与 Rebase TODO | `TestProfessionalHistoryColumnOrderCompactAndAuthor`、`TestProfessionalHistoryQuickBarFoldsForNarrowPanes`、`TestSwitchingCommitModesKeepsEachList` | 22 为项目取值，待核原版紧凑尺寸、批量勾选和开关位置 |

## 提交详情、文件和左侧预览

| 入口 | 参考行为 | 项目行为 | 自动化目标 | 缺口与实机检查 |
| --- | --- | --- | --- | --- |
| 标题、编辑、复制 SHA、说明折叠、作者 | 居中短哈希、说明、作者日期、统计 | 标题及短哈希、完整 SHA、说明、作者卡和签名。编辑受分支和操作状态限制 | `TestProfessionalHistoryTitleCenteredOnHash`、`TestParityHistoryDetailAuthorLineBesideAvatar`、`TestProfessionalHistoryDetailActionsOpenRealViews` | 空说明、长标题和取消编辑待核 |
| 显示分支、标签、显示大小、更多 | 本轮实测非 HEAD 祖先列出包含它的 main 与 feature/guide，无需是顶点 | 已复用本地分支包含查询，合并直接引用并去重。隐藏分支保留标签。切换提交、刷新、关闭后拒绝旧结果。不支持查询的会话仅显示直接引用 | `TestProfessionalHistoryAncestorBranchesRejectLateResult`、`TestProfessionalHistoryRefreshesRefsWithoutChangingCommit`、`TestProfessionalHistorySizeSwitchRejectsLateCommitResult` | 待核大仓库延时、远端是否也列祖先、无匹配、窄窗更多及大小不可用提示 |
| 文件类型、列表、树形、搜索、收起和展开 | 列表与树形、通配符 | 按扩展名或无扩展名筛选，星号及问号匹配新旧路径，Esc 退出搜索 | `TestProfessionalHistoryFileTypeFilterInteraction`、`TestProfessionalHistoryFileModesRemainAvailable`、`TestProfessionalReviewHistoryGlobMatchesEachRenamePath` | 窄窗搜索框宽度、目录折叠后选择和空结果待核 |
| 文件行、切换文件、关闭 | 左侧换为文件名、关闭、完整 SHA 和差异，右侧保留。返回恢复位置 | 预览图两栏同时在。切换先清旧差异。本轮按 SHA 恢复，顶部插入提交时调整滚动偏移 | `TestParityHistoryFilePreviewSwitchesFiles`、`TestParityHistoryPreviewSurvivesLateCommitFiles`、`TestParityHistoryFilePreviewRestoresSelectionAndScroll`、`TestProfessionalHistoryPreviewRestoresHashAfterPrepend`（新增） | 行尾空白、快速切换、原提交消失待核 |
| 上下差异、忽略空白、整文件、布局、换行、移动行、保存 | 有对比工具，具体子项未逐项记录 | 本轮修复选项清空差异后不重读，按预览文件重读，右侧筛选改选不串文件 | `TestProfessionalHistoryPreviewReloadsOptionsForPinnedFile`（新增）、`TestProfessionalHistoryOriginalControlsRemainVisibleWithPreview` | 新测覆盖忽略空白和整文件。导航边界、保存取消待核 |
| 追溯、历史、文件右键 | 文件级菜单未逐项记录 | 追溯、历史、编辑器、下载差异、自定义补丁、复制路径、确认后恢复 | `TestProfessionalHistoryDetailActionsOpenRealViews`、`TestRestoreSelectedHistoricalFileWaitsForConfirmationAndUsesSelection` | 恢复测试仅作相关保护，待逐项核对右键目标与取消后工作树 |

## 右键、批量和分支关系

| 入口 | 参考行为 | 项目行为 | 自动化目标 | 缺口与实机检查 |
| --- | --- | --- | --- | --- |
| 提交右键 → 创建、复制、检出 | 分支、标签、补丁、复制 SHA、检出 | 创建含工作树和邮箱补丁，复制含短哈希、全文、补丁。普通和强制检出分别确认 | `TestEveryCommitCommandWorksFromEveryControl`、`TestCommitRowMenuCreatesABranchAtTheCommit` | 各项禁用条件、脏树取消待核 |
| 选为起始版本 → 选为截止版本并比较 | 本轮实测两项均在提交右键 | 已接入。按仓库记录起点，筛选后保留，与变基基点隔离。没有起点或同一 SHA 时禁用截止项。按起点到截止的完整 SHA 打开精确比较，默认文件页 | `TestProfessionalHistoryCompareSelectedRange` | 待实机核反向、分叉、跨筛选、比较后起点是否应清除。当前保留起点 |
| 导出变更信息 → 保存、取消 | 本机实测默认完整 SHA 加 `.txt`，样本与 `git show --no-color --no-ext-diff --name-status --format=medium` 相同 | 已改为单提交只读查询，包含合并提交。仅接受 40 或 64 位十六进制哈希，拒绝非提交对象。关闭外部差异、textconv、签名显示，原样保留标准输出。取消不查询。邮箱补丁仍在创建子菜单 | `TestHistoryChangeInfoRequiresFullCommitHash`、`TestHistoryChangeInfoMatchesGitShowIncludingMerge`、`TestHistoryChangeInfoRejectsNonCommitsAndIgnoresDisplayConfig`、`TestProfessionalHistoryCancelExportSkipsQuery` | 待实机核对原生保存框、远端仓库的本地保存和 SHA-256 仓库。jj 与无能力会话禁用 |
| 导出变更信息 → 覆盖、失败、打开 | 原版覆盖及反馈未记录 | 原生保存框确认覆盖，拒绝符号链接、非普通文件和只读目标。同目录临时文件同步后，新文件优先用硬链接防止覆盖，已有文件或不支持硬链接时复查后替换。失败通知，成功可定位文件 | `TestProfessionalHistoryExportMergeAndFeedback`、`TestProfessionalHistoryExportFailuresPreserveTarget`、`TestProfessionalHistoryExportRejectsChangedTargetAndCancellation` | 待核磁盘满和覆盖提示。复查后替换仍无法排除外部进程在两步之间写入 |
| 编辑说明、压缩、Reset、Revert、拣选 | 依引用与选择启用 | 搜索和跨分支的改写、Reset 复用当前历史可编辑性检查；保留原确认 | `TestCurrentBranchCommitRowMenuOffersHistoryActions`、`TestCommitMenuOmitsCommandsThatCannotApply`、`TestProfessionalHistoryOtherBranchHidesRewrite` | 超出当前快照的搜索结果会保守隐藏改写操作 |
| 合并、变基、同步、回滚下载 | 历史实测按引用和选中数量启用 | 保留已有分支预检、确认和 TODO。提交右键未接这四项 | 现有分支测试 `TestMergeConfirmationNamesTheFilesThatWillConflict` 不覆盖提交菜单 | 待核提交或分支作为目标、同一 SHA 多分支的选择、同步方向、回滚范围与取消。不能把包含提交的分支直接当作操作目标 |
| 多选、勾选、批量操作、清除、选中项右键 | 多选改变可用命令 | 按可见选中集合处理。批量复制、标签、补丁、拣选、还原，压缩等需至少两项且可改写 | `TestBatchSelectionIgnoresHiddenCommits`、`TestBatchContextMenuConfirmsAndRunsSelection`、`TestBatchMenuButtonAndClearSelection` | 待核筛选前后目标、顺序与取消。未执行写操作 |
| 搜索结果 → 在历史中显示、图与历史互跳 | 跳转细节未记录 | 已统一按 SHA 定位，历史跳转清旧预览、文件搜索并展开列表。未加载时按唯一提交查询，延迟滚动校验页面、仓库和选择。只修正两帧，避免持续加入回调和重绘 | `TestProfessionalHistoryJumpStopsScrollingAfterLayout`、 `TestProfessionalHistoryJumpLeavesPreview`、`TestHashQueryOnlyCommitSkipsMessagesMentioningIt` | 待核命令面板入口、连续跳转和跨页滚动 |
| 在分支中显示 | 本轮实测包含关系，跳转优先级未记录 | 已定位分支和提交。优先已知本地顶点，其次包含该提交的当前分支，再取首个可见本地分支。清分支筛选，不检出 | `TestProfessionalHistoryRevealBranchSelectsCommit`、`TestBranchesHoldingACommit` | 无本地分支、超出首屏提交及多分支优先级待核 |

## 分支比较独立窗口

参考行为补入本机 UGit 实测。以下项目侧依据 `compare_window.go`、`compare_window_view.go` 和测试源码，未启动窗口。保留双向提交、精确差异、分支变化和只读冲突检查。

| 入口 | 参考行为 | 项目行为 | 自动化目标 | 缺口与实机检查 |
| --- | --- | --- | --- | --- |
| 详情或预览 → 比较、父提交 | 预览有比较工具 | 当前提交到 HEAD，第一父提交到当前提交。根提交禁用父提交 | `TestCompareCommitPrefillsRefsAndStartsImmediately`、`TestCompareRootCommitToParentIsNoOp` | 目标测试走嵌入路径，独立窗口接收方向待核 |
| ⌘⇧B、工具栏比较、关闭 | 独立窗口，宽高各减 100 | 专业布局优先独立窗口，受最小尺寸限制。创建失败回嵌入页 | `TestParityCompareProfessionalShortcutAndButtonOpenIndependentWindow`、`TestParityCompareClassicAndMissingWindowStayEmbedded`、`TestParityCompareWindowDimensionsAndNarrowLayout` | 本机复验 ⌘W 只关闭比较子窗口 |
| 源、目标、交换、比较 | 自定义输入，两框间交换 | 输入支持引用建议和自定义修订。双方非空可交换，比较过则按新方向重查，编辑使旧结果失效 | `TestCompareWindowZeroFilesKeepsControlsAndSwap`（新增）、`TestParityCompareDropsStaleWindowReadsAndCancelsOnClose` | 新测设置输入信号后点交换。逐字输入、候选焦点和同名引用待实机 |
| 文件、提交 | 默认文件，可切提交 | 修复有提交时自动跳转。初次显示文件，按两个方向分别列出独有提交，刷新保留所选页签 | `TestParityCompareRefsModesFilesCommitsTreeAndOptions`（更新） | 测试改为点提交再点文件。双向页签与原版层次待核 |
| 文件数为 0 | 没有差异文件 | 初始及零差异时保留计数、列表工具、筛选和分隔条，显示无变更，不绘制旧差异。成功取得空提交集也可切换提交 | `TestCompareWindowZeroFilesKeepsControlsAndSwap` | 使用已有本地化文案。提交查询失败时只显示文件结果 |
| 列表、树形、过滤、清除 | 切换视图并过滤 | 按新旧路径筛选，切换保留查询与源文件。无匹配时清除差异，Esc 或搜索框清除按钮恢复 | `TestCompareWindowFilterTreeAndResizableList`（新增） | 折叠目录内命中、中文输入法待核 |
| 分隔条、收起、展开、最大化、还原 | 左栏约 250，可拖动 | 固定线改为宽窗左右拖动、窄窗上下拖动，双击复位。子窗保存两种尺寸，空态禁用收起，窄窗可展开 | `TestCompareWindowFilterTreeAndResizableList`、`TestParityCompareWindowDimensionsAndNarrowLayout` | 新测拖动宽窗分隔条。窄窗实际拖动、缩放和双击待实机 |
| 刷新、取消、重试、差异选项、保存 | 原版细项未记录 | 刷新重查，取消重置输入与文件页，异常可重试。保留忽略空白、整文件、布局、连线、换行、移动行及单文件和整份导出 | `TestParityCompareRefsModesFilesCommitsTreeAndOptions`（部分） | 保存对话框、取消写入及全部按钮禁用条件待实机 |

**命令级核对**　Portal 样本为 274 字节、13 行，末尾有换行。当前项目仓库没有该样本对应的提交对象。另取项目 HEAD 和一条合并提交，用受限查询与关闭 textconv、签名展示的参考命令分别做 `cmp`，两组输出逐字节相同。另外通过两个客户端各自的保存对话框导出 Portal 仓库的同一条提交，文件内容相同。

分支查询在后台只读，界面线程按取消状态、仓库代次、快照及所选 SHA 核验结果。导出绑定点击时的会话和完整 SHA，仓库关闭或切换会取消旧请求。
