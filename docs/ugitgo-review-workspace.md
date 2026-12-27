# 工作区、抽屉与分支切换验收表

参考列取自 [UGit 5.56.0 Community 历史实测](ugitgo-parity-CN.md) 第 01、03、07、08 节。项目列为本轮静态核查。图证为项目历史截图，不能证明当前包或原版行为。自动化列只列测试名，★ 为本轮新增，全部未在本轮运行。末列均待实机。

| 页面和可见入口 | 参考行为 | 项目对应行为与图证 | 自动化用例 | 明确缺口或待实机项 |
|---|---|---|---|---|
| 工作区 · 路径、根目录、逐级面包屑、输入回车 | 逐层进退，可输入目录 | 仓库相对路径，保留目录名首尾空格，拒绝任意层级的 .git、.jj 和越界路径 | ★ `TestProfessionalWorkspaceRejectsNestedGitDirectories`、`TestParityWorkspaceBreadcrumbDoubleClickAndBackToEditor` | 深路径横向裁切、远程路径待验 |
| 工作区 · 刷新、重试、编辑器 | 状态跟随工作树，返回保留目录 | 刷新异步重读目录，失败可重试。已打开的列表和网格随 Git 快照更新现有项状态，编辑器独立 | ★ `TestProfessionalWorkspaceSnapshotUpdatesListAndGrid`、`TestParityWorkspaceAsyncDropsStaleSessionGenerationPath` | 新增、删除文件的目录成员变化仍需重读。待验未保存文件往返 |
| 列表 · 名称、大小、锁定者、状态 | 表头和行高 30，目录优先，前三列约 600、200、200 | 名称、大小、状态可切换排序，锁定者只读，缺数据留空 | `TestParityWorkspaceLayoutMatchesUGitGeometry`、`TestParityWorkspaceSortListGridAndVirtualizedLargeDirectory` | 无真实锁主数据，窄窗列宽待验 |
| 列表和网格 · 切换、单击、双击、右键 | 40 × 30 切换按钮，选中和打开分离 | 图 A、B 可见网格。单击选择，双击进入目录或编辑器，右键提供打开、文件管理器、复制路径、刷新 | `TestProfessionalCompactWorkspaceTreeAndGrid`、`TestProfessionalWorkspaceGridFollowsSelectionAcrossWidths` | 原版右键逐项记录不足，待验实际命中与滚动 |
| 目录树 · 侧轨、路径栏开关、分隔线 | 再点收起，抽屉互斥，切主页面保留 | 图 B 左侧树宽 200，宽窗支持 246，拖动宽度随窗口限幅 | `TestProfessionalWorkspaceTreeDragKeepsGridAndWidth`、`TestProfessionalWideWorkspaceKeepsTreeChoiceAcrossPages` | 窄屏切页、缩放和重新展开待验 |
| 目录树 · 展开箭头、目录、文件、刷新、⌘⇧T | 浏览层级、刷新树 | 按需读目录，选文件定位到父目录对应项，刷新已展开层级 | `TestProfessionalWorkspaceTreeRefreshReadsExpandedLevels`、`TestProfessionalMacDirectoryRefreshKeepsPageAndRespectsTextFocus` | 子目录读取失败的提示、重试待验 |
| 目录树 · 搜索、结果、Esc | 折叠目录也可搜索，保留匹配层级和计数 | 复用工作区文件索引，按文件名忽略大小写，选择后定位父目录和文件，直接取消保留原展开状态 | `TestProfessionalTreeSearchNestedFileAndEscape`、`TestProfessionalTreeSearchFiltersMetadataAndFolds` | 忽略文件、空文件夹和超大仓库截断范围待对照 |
| 分支抽屉 · 新建、刷新、筛选、设置、搜索 | 标题旁四入口，下方按本地和远端分层，当前项打勾 | 图 C 标题有刷新、多选、筛选、更多、收起。新建和工具在本地组，远端组可添加及管理远端 | `TestProfessionalBranchDrawerSearchAndIndependentSwitchDialog`、`TestProfessionalRemoteBranchRowsFlattenAndRestore` | 新建与设置位置不同，公共标题在范围外的 view_branches.go |
| 分支抽屉 · 本地与远端目录、单击、双击、回车 | 目录只展开或收起，双击模式下单击只选中 | 本地折叠保留目录焦点，远端目录清除旧重命名表单，当前分支缺少行标志时沿用切换浮层的判定 | ★ `TestProfessionalBranchDrawerFoldKeepsFolderFocus`、★ `TestProfessionalBranchDrawerRemoteFolderCancelsRename`、★ `TestProfessionalBranchDrawerRespectsCurrentBranchFallback` | 真实刷新后连续键盘操作、长前缀待验 |
| 分支右键 · 检出、快进、推送、跟踪、创建、合并、变基、比较、工作树、重命名、删除、历史、复制 | 按引用操作，保留危险确认 | 按本地、远端和上游状态提供命令。图形历史、完整分支名、确认流程和高级工具保留 | `TestProfessionalBranchDrawerFoldersAndFullRefActions`、`TestProfessionalBranchDrawerNestedLocalAndRemoteRefs`、`TestProfessionalDrawerShortcutsWaitForCheckoutAndStillConfirm` | 本地分支右键未见直接创建标签、任意推送到指定远端。真实写操作仅在隔离仓库复验 |
| 分支切换 · 顶栏下拉、⌘B、过滤、上下键、回车、Esc | 本机 UGit 实测过滤框聚焦，main 已选，显示「9 分钟前」及「选择一个分支合并到main」 | 按分支提交时间计算。异步数据到达更新行，当前分支缺时间时按 HEAD 哈希匹配已加载提交，保留过滤焦点和选择 | ★ `TestProfessionalBranchSwitchLiveRelativeTime`、`TestParityBranchSwitchFilterKeyboardAndCheckout`、`TestProfessionalBranchSwitchRefreshDoesNotReuseStaleTimes` | 图 D 未显示时间。无可靠时间仍留空，中文提示在 main 前多一个空格 |
| 创建分支 · ⌘⇧N、名称、起点过滤、新工作区、取消、创建 | 本机 UGit 实测名称聚焦，空名禁用，基于 main，可过滤，检出到新工作区默认未选 | 保留起点下拉，新增可过滤的本地分支列表。过滤未确认时禁用创建，勾选「新建工作树」后进入原有路径确认，未自动切换或执行 Git | ★ `TestProfessionalBranchCreateFilterAndWorktree`、`TestBranchCreateModalPicksTheBase` | 过滤框和下拉分列，工作树文案不同。真实创建、取消和窄窗待验 |
| 合并 · ⌘⇧M、过滤、方式、自动储藏并恢复、详情、合并 | 本机 UGit 实测目标 main，焦点过滤，默认快进，自动储藏未选，显示详情，未选来源禁合并 | 先过滤并下拉选择来源，未选或选自身禁用「继续」，再进入详情确认。默认可快进则快进，否则允许合并提交。预检发现阻挡的本地改动时自动勾选储藏 | ★ `TestProfessionalMergePickerRequiresExplicitSource`、`TestProfessionalMacBranchShortcutsAskBeforeMutation` | 过滤见 `TestProfessionalMergeFilterClearsHiddenTarget`。详情位于下一步，储藏默认值有差异。原版分叉时是否仅快进待验 |
| 分支切换 · 双击开关、合并到当前、取消 | 双击模式下单击不检出，合并针对选中项 | 开关与抽屉共用，合并前确认，取消返回浮层 | `TestProfessionalBranchSwitchAnchoredPopoverAndSelectedMerge`、`TestParityBranchSwitchWorktreeAndMergeConfirmation`、`TestProfessionalBranchDrawerUsesPopoverDoubleClickPreference` | 实仓检出、冲突与取消后的焦点待验 |
| 分支管理 · ⌘⇧H、本地、远端、全部、活跃、不活跃、搜索、多选 | 数量和表格，当前项禁选 | 支持跟踪、最新提交、时间、作者和行操作，保护当前及已占用分支 | `TestProfessionalBranchManagerTableAndFilteredBatch`、`TestProfessionalBranchManagerRowActionsAndStaleTargets` | 原版活跃阈值未确认 |
| 标签抽屉 · 创建、刷新、筛选、获取、多选、收起 | 创建、刷新、过滤 | 非空时可按名称或消息搜索，右键含比较、检出、建分支、推送、复制和删除 | ★ `TestProfessionalTagAndSubmoduleDrawersKeepMainPage`、`TestTagToolbarAndMenuConfirmActions` | 空态不显示文本搜索。抽屉内另开远端确认表单，新增从标签创建标签，见 `TestProfessionalTagDrawerActions`。真实远端写入未执行 |
| 子模块抽屉 · 添加、刷新、筛选、收起 | 随仓库状态展示 | 空态提示，非空按名称、路径、URL 搜索。右键含更新、同步、编辑、停用和删除 | ★ `TestProfessionalTagAndSubmoduleDrawersKeepMainPage`、`TestSubmoduleDeinitAsksFirstAndEditURLReachesSession` | 原版非空菜单细节缺记录，需带子模块仓库复验 |
| 搜索 · 侧轨、⌘K、键入、Esc | 自动聚焦，Esc 退出 | 打开全局命令面板，退出回原页，⌘P 另开文件搜索 | `TestParityShellRailSearchOpensGlobalPalette`、`TestUGitGlobalSearchShortcutFocusesThePalette` | 当前为浮层，原版在 ⌘K 搜索本地标签名返回零条，退出焦点待对照 |

图 A、C 分别为 `after/parity-shell-zh-dark-workspace.png`、`after/parity-shell-zh-dark-branches.png`。图 B、D 分别为 `followup/review-workspace-grid-1024.png`、`followup/review-branch-switch.png`。

本轮静态检查未发现新增跨线程写入。状态观察和分支操作在 UI 线程执行，目录异步读取沿用会话、代次、路径及请求标记校验。未运行竞态检测、构建或真机验收。
