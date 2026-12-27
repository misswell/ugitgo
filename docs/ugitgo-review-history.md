# 历史、文件预览与分支比较验收

**历史实测**取自 [UGit 5.56.0 Community 对照记录](ugitgo-parity-CN.md) 第 05、07 节。**截图**仅指项目旧图，宽窗为 `after/parity-shell-zh-dark-history.png`，窄窗与预览为 `followup/review-compact-history.png`、`followup/review-history-file-preview.png`，后两张与 after 同名图逐字节相同。截图不能证明点击结果。

下表项目行为均为**静态核查**。**自动化**列是测试入口，本轮未执行。原版未记录的子项单列为待核，不按项目行为反推。所有本轮修复均**待实机**。

## 历史列表与工具栏

| 入口 | 参考行为 | 项目行为 | 自动化目标 | 缺口与实机检查 |
| --- | --- | --- | --- | --- |
| ⌘2、提交行、分隔线、分支抽屉 | 1864 宽时左栏 765，工具行 44，行约 26，单击更新右侧 | 宽图首行约 y145，图线、摘要、作者、相对时间、8 位 SHA。窄图隐藏作者 | `TestParityHistoryLayoutAndQuickControls`、`TestParityHistoryKeepsReferenceWidthWithBranchDrawer` | 宽图作者在时间前，与记录列序有别。行渲染在范围外，待核原版列序、拖动和缩放 |
| 当前分支下拉 | 限定历史范围 | 当前、全部、本地和远端、更多分支，选择不检出 | `TestProfessionalHistoryBranchScopeControls` | 超过 30 项、分离 HEAD 待核 |
| 搜索、清除、筛选、更多 → 清空筛选 | 多词用竖线分隔 | 回车按消息或哈希搜索，按 SHA 合并去重。清除搜索与全部筛选分开 | `TestParityHistoryMultiSearchWildcardAndFilterIsolation`、`TestProfessionalHistoryAdvancedFilterOpensFromToolbarAndMenu` | 截图提示未说明分隔符。多词拓扑模式按词拼接，跨词父子顺序未保证，见范围外 `view_commit_filter.go` |
| 用户、日期 | 有独立入口 | 不限、作者及更多，7/30/90 天、1 年、自定义。窄窗收进更多 | `TestProfessionalHistoryQuickSearchAuthorAndDate`、`TestProfessionalHistoryNarrowMoreMenuKeepsAuthorAndSort` | 原版预设、边界日期和键盘焦点待核 |
| 高亮提交、排序 | 图线高亮、排序 | 选中、跟随、停止，日期或拓扑。本轮修复首尾相同而中间换序时图线沿用旧行 | `TestProfessionalHistorySortReplacesMiddleLanes`（新增）、`TestProfessionalHistoryLanesRefsAndFileCount` | 新测覆盖缓存，待点击两种排序并核对多分支高亮及选中 SHA |
| 更多 → 图模式、多选、紧凑行、刷新、收起 | 保留图模式及批量 | 另保留高级筛选、历史变更和 Rebase TODO 等条件入口 | `TestProfessionalHistoryQuickBarFoldsForNarrowPanes`、`TestSwitchingCommitModesKeepsEachList` | 专业行固定 26，紧凑切换效果待查 `view_history.go` |

## 提交详情、文件和左侧预览

| 入口 | 参考行为 | 项目行为 | 自动化目标 | 缺口与实机检查 |
| --- | --- | --- | --- | --- |
| 标题、编辑、复制 SHA、说明折叠、作者 | 居中短哈希、说明、作者日期、统计 | 标题及短哈希、完整 SHA、说明、作者卡和签名。编辑受分支和操作状态限制 | `TestProfessionalHistoryTitleCenteredOnHash`、`TestParityHistoryDetailAuthorLineBesideAvatar`、`TestProfessionalHistoryDetailActionsOpenRealViews` | 空说明、长标题和取消编辑待核 |
| 显示分支、标签、显示大小、更多 | HEAD 和引用、大小开关 | 本轮修复相同 SHA 增删引用后详情未更新。隐藏分支保留标签。大小异步按仓库和提交校验 | `TestProfessionalHistoryRefreshesRefsWithoutChangingCommit`（新增）、`TestProfessionalHistorySizeSwitchRejectsLateCommitResult` | 这里只列指向该提交的引用。窄窗从更多开关，大小不可用提示待核 |
| 文件类型、列表、树形、搜索、收起和展开 | 列表与树形、通配符 | 按扩展名或无扩展名筛选，星号及问号匹配新旧路径，Esc 退出搜索 | `TestProfessionalHistoryFileTypeFilterInteraction`、`TestProfessionalHistoryFileModesRemainAvailable`、`TestProfessionalReviewHistoryGlobMatchesEachRenamePath` | 窄窗搜索框宽度、目录折叠后选择和空结果待核 |
| 文件行、切换文件、关闭 | 左侧换为文件名、关闭、完整 SHA 和差异，右侧保留。返回恢复位置 | 预览图两栏同时在。切换先清旧差异。本轮按 SHA 恢复，顶部插入提交时调整滚动偏移 | `TestParityHistoryFilePreviewSwitchesFiles`、`TestParityHistoryPreviewSurvivesLateCommitFiles`、`TestParityHistoryFilePreviewRestoresSelectionAndScroll`、`TestProfessionalHistoryPreviewRestoresHashAfterPrepend`（新增） | 行尾空白、快速切换、原提交消失待核 |
| 上下差异、忽略空白、整文件、布局、换行、移动行、保存 | 有对比工具，具体子项未逐项记录 | 本轮修复选项清空差异后不重读，按预览文件重读，右侧筛选改选不串文件 | `TestProfessionalHistoryPreviewReloadsOptionsForPinnedFile`（新增）、`TestProfessionalHistoryOriginalControlsRemainVisibleWithPreview` | 新测覆盖忽略空白和整文件。导航边界、保存取消待核 |
| 追溯、历史、文件右键 | 文件级菜单未逐项记录 | 追溯、历史、编辑器、下载差异、自定义补丁、复制路径、确认后恢复 | `TestProfessionalHistoryDetailActionsOpenRealViews`、`TestRestoreSelectedHistoricalFileWaitsForConfirmationAndUsesSelection` | 恢复测试仅作相关保护，待逐项核对右键目标与取消后工作树 |

## 右键、批量和分支关系

| 入口 | 参考行为 | 项目行为 | 自动化目标 | 缺口与实机检查 |
| --- | --- | --- | --- | --- |
| 提交右键 → 创建、复制、检出 | 分支、标签、补丁、复制 SHA、检出 | 创建含工作树和邮箱补丁，复制含短哈希、全文、补丁。普通和强制检出分别确认 | `TestEveryCommitCommandWorksFromEveryControl`、`TestCommitRowMenuCreatesABranchAtTheCommit` | 各项禁用条件、脏树取消待核 |
| 编辑说明、压缩、Reset、Revert、拣选 | 依引用与选择启用 | 改写仅限可编辑历史，保留三种 Reset、拣选与还原确认 | `TestCurrentBranchCommitRowMenuOffersHistoryActions`、`TestCommitMenuOmitsCommandsThatCannotApply` | 提交右键未见同级合并、变基到此、同步、回滚下载。分支菜单或 TODO 不计作等价 |
| 多选、勾选、批量操作、清除、选中项右键 | 多选改变可用命令 | 按可见选中集合处理。批量复制、标签、补丁、拣选、还原，压缩等需至少两项且可改写 | `TestBatchSelectionIgnoresHiddenCommits`、`TestBatchContextMenuConfirmsAndRunsSelection`、`TestBatchMenuButtonAndClearSelection` | 待核筛选前后目标、顺序与取消。未执行写操作 |
| 在图中显示、在分支中显示 | 分支关系细节未记录 | 图可高亮关联提交。分支入口异步找包含提交的本地分支并定位 | `TestBranchesHoldingACommit`、`TestHighlightingShowsTheCommitsBranches` | 图测试不证明右键跳转。多分支同时包含、无本地分支待核 |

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

首轮修改专业历史，复核仅修改独立分支比较及相关测试。共享菜单、表格比较和查询合并逻辑未改。未新增并发任务，分隔条信号归子窗，异步结果沿用取消和请求版本校验。未运行 Go 测试或竞态检测，以上不构成发版验收。
