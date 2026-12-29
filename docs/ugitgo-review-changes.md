# 变更页验收表

独立待提交区多选、切换分支后查看冲突和恢复备份的后续结果见[交互复验](ugitgo-interaction-review-CN.md)。

参考为 [本机 UGit 5.56.0 Community 历史实测](ugitgo-parity-CN.md) 第 04、07、08 节和本轮对原版右键、AX 行序、组头折叠、双击往返及非空储藏的实测。下表“历史”指项目旧版实测，“截图”指已有项目样图，“静态”指当前源码。“自动化”列只列测试名，★ 为 v0.1.9 新增。原生复验结果见[总表](ugitgo-review-CN.md)。

截图取自 `after/parity-shell-zh-dark-changes.png`、`followup/review-compact-changes.png`、`changes-divider-160.png`、`changes-divider-240.png`、`review-conflict.png`。前两图下栏为真实索引，不能据此验收独立待提交。截图均早于下列修复。

## 变更、分组与待提交

| 可见入口 | 参考行为 | 项目对应行为 | 自动化 | 缺口或待实机 |
|---|---|---|---|---|
| ⌘1、左右分隔线、收起文件列表 | 1864 宽时右侧 487，可拖 | 截图右栏约 487，静态支持记忆拖宽 | `TestParityProfessionalChangesFlatToolbarAndDiffRatio`、`TestChangesToolbarAfterDividerDrag` | 待复验重开和窄窗 |
| 排序、列表、树形、搜索、前后结果、过滤、更多 | 左排序、中间模式、右搜索及更多 | 静态可按路径、文件名、状态排序，窄窗排序进更多，保留刷新、审阅、补丁和恢复 | `TestProfessionalReviewChangesSortAndLayout`、`TestProfessionalChangesSearchAlignment` | 截图 160、240 宽搜索分两行，搜索落在模式旁，未完全靠右 |
| Default、折叠、分隔线、选中行 | 上区 Default，空区保留标题，行高 25，选中 #3c3c3c | 截图标题约 y136、y470。静态独立模式空仓库保留双标题和撤销入口 | `TestProfessionalChangesCleanKeepsPendingHeaders`、`TestParityProfessionalChangesUGitDarkSelectedRows` | 共用标题高 32，行距待量测，深色选择限指定主题 |
| 右键 → 移动到 → 创建分组 | 本机实测输入 UI review，提示移动所选文件，确定后 Default 保留，变更 4、待提交 0 不变 | 静态新增名称框、确定、取消、Esc，允许移回默认组。归组只改所选路径，不写索引 | ★ `TestProfessionalChangeGroupMenuCreateAndCancel` | 当前仓库标签页内存保存，外部 HEAD 或分支变化清除。跨重启保留待原版确认 |
| 工作区列表内 Default、UI review 组头 | 本机 AX 实测 Default 在前。单击可折叠，双击组内唯一文件移入待提交后原组头保留，再双击移回原组 | 静态无自建组沿用原布局。Default 在首，自定义组按创建顺序排列，单击或 Enter 折叠。无筛选时保留空组头，搜索或筛选隐藏无匹配组。组头不计入文件总数 | ★ `TestProfessionalChangeGroupInlineFoldAndPendingRoundTrip` | 实机核对变更/待提交 4/0 → 3/1 → 4/0 和 UI review 1 → 0 → 1。多个自定义组之间的排序待原版确认 |
| 移动到 → Default、全部移入待提交、清空搜索 | 取消文件的自定义归属后总数不变 | 静态移回 Default 仅清除该路径的归属，保留自建组。全部移入待提交后上区保留空组，计数 0/4，搜索仅命中待提交时不显示工作区空组。组头不可勾选 | ★ `TestProfessionalChangeGroupEmptyHeadersAndReturnToDefault` | 撤销归组按移回 Default 验收。无独立撤销分组或删除组命令，未改 Git 撤销 |
| 分组后搜索、全选、批量、拖放、同名目录 | 搜索与批量不得误操作其他文件 | 静态搜索按文件过滤，临时展开匹配组，清空恢复原折叠。上区批量仅处理可见文件，全选及清除只更新可见项，隐藏勾选不随拖放移动，折叠使旧拖放失效。树形同名目录分开折叠，索引模式不插入组头 | ★ `TestProfessionalChangeGroupFoldSearchAndCheckedDrop`、★ `TestProfessionalChangeGroupTreeScopes` | 待实机核对同名目录、搜索前后焦点、滚动及跨组多选。原版搜索与多选规则待核 |
| 单击、双击、上下箭头、批量 | 预览或在两区间移动，不改索引 | 历史 README 已暂存仍在上区，双击示例 3/0 → 2/1 → 3/0 | `TestParityIndependentPendingLayoutAndDoubleClick`、`TestParityIndependentPendingBatchAllAndFilteredStage`、`TestProfessionalChangesMovingLastFileKeepsDivider` | 复核部分暂存文件和取消 |
| 文件右键、Shift+F10、组头菜单 | 键盘和鼠标应指向同一行 | 静态共用 `professionalChangeRowMenu`，按当前分区校验行号。组头只展开或折叠，目录保留目录菜单，文件可移动到分组、复制路径、定位、添加或移出待提交 | ★ `TestProfessionalChangeGroupKeyboardMenu`、`TestKeyboardJKMovesSelectedFileAndUsesItsMenu` | 待实机在折叠后按 J/K、上下键及 Shift+F10，核对实际操作路径和取消 |
| 跨区拖放 | 双向移动，只改独立待提交集合 | 静态按路径捕获单项或同区可见勾选项，落入另一区后跟随原文件。越区失败、同区、Esc、切索引模式不执行 Git 操作 | ★ `TestProfessionalPendingDragAcrossSections`、★ `TestProfessionalPendingDragUsesVisibleChecksOnly`、★ `TestProfessionalPendingDropRejectsStaleSelectionAndPartialBatch` | 待实机验证 Esc、滚动与折叠目录、部分暂存混选、切仓和行选择；核对 HEAD、索引对象及工作树前后一致 |
| 文件右键添加或移出、储藏、放弃、补丁 | 随分区切换命令，取消无副作用 | 静态独立模式用真实状态处理文件操作，补丁取两侧；显式索引模式标暂存或取消暂存，保留原确认 | ★ `TestProfessionalPendingContextMenuSeparatesIndex`、`TestChangesDownloadAsPatch`、`TestStashSelectedFileKeepsScopeThroughConfirmation` | 不支持独立模式的会话保留原文件命令。Git 停止跟踪、LFS 未补，jj 另计 |
| 复制文件路径、目录树、Finder、外部编辑器、默认程序 | 本机实测相对路径和绝对路径在子菜单内，其余为文件入口 | 静态使用所点路径及目录树接口。本地文件检查路径、软链和文件类型，保留内置编辑器、外部差异、历史及追溯 | ★ `TestProfessionalChangeLocalFileRejectsEscape`、`TestProfessionalExternalDiffMenus`、`TestFileRowMenuOpensNewFileBlameInEditor` | 待核对剪贴板、树定位、系统关联程序与访达选中效果；远程和已删除项不交给本地程序 |
| Git 索引模式、按块或按行暂存 | 普通选择独立，保留精细暂存 | 静态仅支持所选路径提交的普通本地 Git 使用独立模式。部分暂存提示切索引，冲突及操作中回到索引 | `TestParityIndependentPendingPartialOpensIndexMode`、`TestParityIndependentPendingModeSwitchAndDiffSession`、`TestCurrentHunkButtonsNavigateAndStageOnlyOneHunk`、`TestStageSelectedLinesSendsOnlyTheirPatch` | 待核对取消、模式往返及原索引对象 |

## 差异与提交

| 可见入口 | 参考行为 | 项目对应行为 | 自动化 | 缺口或待实机 |
|---|---|---|---|---|
| 文件名、编码、左右版本、暂存标识 | 默认并排显示基础版本和本地修改 | 截图有 UTF-8 但缺左右标题。静态修复后按两列展示，索引侧标暂存版本，换行仅在可验证时附加 | `TestProfessionalDiffSidesWithoutVerifiedMetadata`、`TestProfessionalDiffMetadataViewSwitchesFiles`、`TestParityIndependentPendingFileHeaderShowsRealIndexState` | 待验快速切换、窄栏、二进制、远程、部分补丁和追溯 |
| 整文件、上下差异、并排或统一、追溯、历史、更多、⌘D | 文件与差异切换，⌘3/4 导航 | 静态整文件扩展上下文，另有编辑、忽略空白、折行、导出及外部工具 | `TestProfessionalDiffHeaderLayoutAndOptions`、`TestProfessionalDiffControlsStayVisibleAndOperate`、`TestProfessionalExternalDiffShortcutFocusAndOverride` | 整文件上下文与原版文件视图是否等价、快捷键焦点待验 |
| 推送到远程、修订、信息框、展开、头像、提交到分支 | 单多行框，未选或缺信息禁用 | 历史信息框 y837 高 100。静态推送主动勾选，本地成功后再确认，修订保留确认，长说明另有展开入口 | `TestProfessionalCommitBoxUnifiedMessageBindings`、`TestProfessionalCommitBoxAmendUsesExistingConfirmation`、`TestProfessionalCommitBoxPushAfterCommitCanRetryWithoutRecommitting` | 参考样例推送已勾选，项目默认关。待验窄栏、无身份和拒绝推送 |
| 提交、上次提交时间、摘要、撤销 | 只提交选中项，底行可撤销 | 历史只提交 example.go，README 暂存对象不变，确认撤销后两者暂存。静态仅可安全撤销的 HEAD 显示入口 | `TestParityIndependentPendingCommitRequestsSelectedPaths`、`TestParityIndependentPendingCommitFailureAndGuards`、`TestProfessionalCommitBoxOffersSafeUndoForHead` | 待在隔离库复验钩子拒绝、并发 HEAD、失败回滚和软重置 |

## 冲突与储藏

| 可见入口 | 参考行为 | 项目对应行为 | 自动化 | 缺口或待实机 |
|---|---|---|---|---|
| 通栏中止、查看冲突、继续 | 橙色通栏高 30，定位未解决项 | 截图全宽通栏，另有禁用的继续。静态查看冲突会清过滤并展开路径，中止需确认 | `TestProfessionalConflictShellBannerAndNavigation`、`TestProfessionalReviewConflictNavigationRevealsHiddenFile` | 下区分冲突与已暂存两个标题，参考同列。取消后三阶段待查 |
| 保留 HEAD、采用传入、标为已解决、编辑器、恢复、外部合并 | 专用入口处理冲突 | 静态空格与全部暂存保护冲突，另有逐块处理和恢复。历史手动解决后可提交双亲合并 | `TestProfessionalConflictSpaceGuardsAndMarkResolvedStillStages`、`TestConflictResolverLineActionsFitAndResolve`、`TestProfessionalExternalMergeMenuUsesStagesOnly` | 表格合并和右键恢复入口未逐项对齐 |
| 解决后自动提交 | 默认关闭 | 静态限可校验的普通本地合并，保留钩子，不自动推送 | `TestProfessionalMergeAutoDefaultOffDoesNotCommit`、`TestProfessionalMergeAutoRealInteractionRejectsNewStaging` | 截图禁用态不足以证明可用，待验最后一项、钩子拒绝和中止重开 |
| 储藏条、Ctrl+H、刷新、关闭 | 右侧两栏，保留左侧，空态分别提示 | 历史 Ctrl+H 可往返。静态默认各半，打开后条目提示改为返回差异 | `TestProfessionalChangesStashToggleDescribesNextAction`、`TestParityProfessionalChangesCtrlHStashEmptyStates` | 待验真实窗口焦点与两栏宽度 |
| Ctrl+H 非空储藏、搜索、清空、选中 | 本机实测可按名称、消息等过滤，有计数、时间、父提交短哈希和选中行 | 静态抽屉支持 * 通配、名称、编号、哈希、作者和时间，显示匹配数/总数。输入后选首个匹配，无匹配清空选中和详情。按储藏对象只读查询首个父提交，显示前 8 位，读不到留空。关闭后恢复独立页搜索及勾选 | ★ `TestProfessionalStashDrawerSearchAndEmpty` | 待实机验证输入、清空、刷新、时间和父哈希，窄栏及远程读取待测 |
| 储藏右键 → 恢复、删除、恢复并删除、全部删除、重命名 | 本机实测非空抽屉可见这些入口 | 静态沿用原确认和按哈希重新定位。全部删除复用已选储藏的破坏性确认，按清单逐项处理，失败即停。筛选、多选、哈希缺失或重复、不支持重新定位时禁用全部删除 | ★ `TestProfessionalStashDrawerMenuGuards` | 待隔离仓库验证取消、重命名、恢复冲突和编号变化。批量删除不具备整体回滚 |
| 储藏右键 → 批量下载 | 本机实测有该入口 | 静态导出 ZIP，每项一个数字编号补丁，默认取可见结果，多选时仅取可见勾选。取消或失败清理新文件，不覆盖已有文件 | ★ `TestProfessionalStashBatchArchive` | 原版下载格式和默认范围未核实，待验保存对话框和补丁内容 |
| 应用、弹出、删除、文件详情 | 查看内容，核对确认、取消和失败保留 | 静态覆盖弹出取消、文件级操作及储藏编号变化 | `TestParityProfessionalChangesSideBySideAndCtrlHStashOverlay`、`TestStashFileApplyAndDiscardAskAndRun`、`TestStashActionsUseTheNumberTheStashHasNow` | 面板内各操作与独立储藏页需分开验收，失败保留未实测 |
