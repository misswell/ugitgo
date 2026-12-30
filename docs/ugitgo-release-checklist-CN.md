# ugitgo 首次 GitHub 发布与 macOS 公证检查

本清单补充 `docs/verification.md` 和 `docs/ugitgo-parity-CN.md`。目标是从同一 Git 提交交付可独立运行、经 Apple 公证的 macOS 应用和磁盘映像，并保留原有跨平台验证。只把已核验的提交、版本、架构和附件写入发布说明。

## 自动更新发布检查

- v0.1.9 已发布包仍需手工升级。首个支持自动更新的版本和后续版本均要发布同一 ugitgo 公钥对应的签名更新包。只推送标签不会生成附件。
- 在隔离的发版工作区通过安全入口传入 MyGo 的更新签名密钥。若用临时配置，`updates.privateKey` 仅填写仓库外受保护的文件路径。禁止把路径、密钥或带私钥的配置提交到 Git。测试使用独立临时密钥。
- macOS 使用正式 Developer ID 完成签名、公证和装订，再生成签名更新归档。核对归档内应用的签名、装订票据、架构、标识和版本。不得将未装订的中间产物作为更新发布。
- 每个支持的平台发布 `update-<系统>-<架构>.json` 及对应的 `ugitgo-<版本>-<系统>-<架构>.tar.gz`。验证当前渠道下载地址、清单中的附件名、签名和校验和，缺一不可。仅上传 DMG 无法自动更新。
- 隔离副本测试后台检查、关闭自动更新后重启、应用内立即检查、损坏包拒绝、保留未保存工作及正常退出后再次启动版本正确。记录用例结果和附件校验信息。

## 一、版本及更新来源

1. 核对当前 fork 的所有者、默认分支、候选提交、版本和远端标签。只向当前授权的 fork 发布。版本必须在包元数据、关于窗口、发布说明和 Git 标签中一致。已有标签不得覆盖。
2. 检查 `mygo.json` 的应用标识、slug、更新仓库和验证公钥，`internal/app/releases.go` 及 `releases_package.go` 的页面及 API 地址。逐一检查安装路径、命令行入口、单实例锁和数据目录。共存测试必须证明启动 ugitgo 不会转交给正在运行的上游应用，旧配置、仓库和未保存内容不受影响。明确需要兼容的旧数据须有备份和回滚方案。
3. 检查 `.github/workflows/release.yml` 的标签触发规则。推送到 `misswell/ugitgo` 的版本标签先调用只读 Verify，全部通过后才允许发布任务写入草稿。手动运行只做验证。每次发布前更新 `scripts/release/notes.md`。禁止将未公证的签名输入作为发布附件。
4. MyGo 上传需要独立的更新签名配置，Apple Developer ID 不能替代它。确认更新签名私钥可通过安全入口使用，公钥属于本产品。禁止沿用上游的发布目标或通过关闭验证规避失败。凭据只保存在系统钥匙串或授权的密钥管理服务中。

## 二、回归矩阵

| 触发条件 | 预期结果与自动化入口 | 还需在原生应用中核实 |
| --- | --- | --- |
| 新装、升级、恢复标签、显式启动项 | 运行 TestParityWorkspace 系列和设置兼容测试。检查缺少配置字段、未知值和旧数据恢复 | 普通新仓库默认工作区，指定编辑器或恢复会话不丢失，旧版可并行运行 |
| 首页路径入口更改 | 通过真实控件进入路径页并回车，检查新建、收藏、远程、失败重试。执行 Home、Recent、Picker 及依赖 openFixture 的测试 | 中文快捷键、焦点、双击和小窗口命中范围 |
| 暂存区已有内容、部分暂存、钩子或并发更新 | TestParitySelectedCommit、TestParityWorkingTreeDiff、TestParityIndependentPending。验证原索引与无关路径不变，钩子拒绝和 HEAD 再推进时不丢数据 | 用隔离 Git 仓库核对双击、批量、选中提交、取消、撤销及冲突中止 |
| 工作区与编辑器切换，异步加载和过期结果 | TestParityWorkspaceBreadcrumbDoubleClickAndBackToEditor、TestParityWorkspaceAsyncDropsStaleSessionGenerationPath、历史预览切换测试 | 切换目录和仓库后旧内容不回流，重新打开文件保留未保存编辑 |
| 窗口变宽、变窄、拖动分隔条 | MyGo vet，TestChangesFileTreeFoldsDirectoriesAndRestoresFlatPaths、TestParityShell、TestParityProfessionalChanges 和 TestParityHistory | 初始工作区、历史和变更按实测尺寸对照，手调宽度不被重置，Ctrl+H 与点击一致 |
| 高级功能、中断与恢复 | 保留 SSH、容器、工作树、jj、恢复日记、补丁及推送确认测试。执行验证工作流的 OpenSSH、并发、jj 及各平台冒烟检查 | 只用受控测试数据验证断连、取消重试、权限不足和重启恢复。使用真实旧版和外部服务的检查独立记录 |

每次候选版本先记录实际源码摘要、工具链与测试配置，执行格式检查、`go tool mygo vet .`、`CGO_ENABLED=0 GOWORK=off go test -count=1 -timeout=60m ./...` 及项目要求的竞态和各平台验证。测试脚本与说明不一致时逐项核对工作流。先处理所有失败再冻结版本。禁止以旧截图、开发版构建、跳过测试或手动勾选已验证来代替发布检查。

## 三、签名、公证与交付

1. 在干净的候选源码中生成容器助手，按项目的 `scripts/macoverlay` 配置 macOS 构建，核对每个目标架构。使用有效的 Developer ID Application、Hardened Runtime 和安全时间戳。检查最终程序的版本、标识、架构、权限、所有嵌套可执行文件与动态库签名。
2. 使用项目固定版本的 MyGo 构建工具。它支持通过本地 `macos.signingIdentity` 和 `macos.notarize.keychainProfile` 配置依次公证 App 与 DMG。使用已验证的本地安全入口。检查提交结果为 Accepted，保留提交记录。网络超时先查原提交，避免盲目重复上传。
3. 在制作 DMG 前完成 App 票据装订。用 `xcrun stapler validate`、`codesign --verify --deep --strict` 和 `spctl --assess --type execute` 验证。通过保留扩展属性的复制方式构造 DMG，签名最终 DMG 并单独公证，装订并验证 DMG 票据。验证磁盘映像、只读挂载后检查包内 App 签名与票据。对最终交付文件计算 SHA-256。
4. 核对标签解引用后的提交、全部必需 CI 结果、草稿附件名称、架构与摘要。公开 Release 后核对下载文件的 SHA-256、签名和 Gatekeeper 结果。分别记录已推送、CI 通过、Apple 接受、票据验证、GitHub 公开及下载验证状态。

## 四、首次候选的本地预检记录

本轮结论为不具备发布条件。记录对应新增本清单前的工作树。没有冻结候选提交、创建远端标签、提交公证或发布 Release。

| 项目 | 证据与结果 |
| --- | --- |
| 工作树 | `feat/professional-workflow`，基线 `93937cbf88ae3bdc9e6b15dc8076376682aace24`，124 个已跟踪文件修改，29 个新增文件。基线二进制差异加排序后的新增文件路径和内容的 SHA-256 为 `aeed8ebc065fea50f0822f335ed863fdd0a70155d07bfd954a7936a5fefed575` |
| 工具链 | Go 1.27.3 darwin/arm64，MyGo 工具 1.0.0-beta.15，替换库 v1.0.0-beta.11.0.20261224025838-cfe0d6cbff13 |
| 公证预检 | 本机存在有效 Developer ID Application 签名身份，ASC 公证接口只读查询成功。尚未验证正式包签名、Apple 接受、装订或 Gatekeeper |
| 静态检查 | gofmt、git diff --check 通过。MyGo vet 未通过，`internal/app/professional_changes.go:130` 在构建视图时直接读取宽度信号。修复后复测自动宽度和手动拖动 |
| 全量测试 | 本节前述全量命令，未要求 OpenSSH 必跑。internal/app 与 internal/repository 失败，internal/app/i18n 通过。256 个顶层测试失败，其中 129 个涉及原路径框或准备步骤，不能将每个测试都解释为独立产品缺陷 |
| 隔离复测 | 用临时 Git 配置排除全局签名者列表后 TestCommitSignatureWithSSHKeys 通过。TestCommitDetailsShowTheSignature 仍未显示有效和无效签名标识，必须恢复该能力。原全量结果仍为失败 |
| 发布来源 | 远端为用户的 fork，未发现已有版本标签和 Release。现有 mygo.json、releases.go、releases_package.go 仍指向上游，应用标识和单实例锁也沿用上游。仓库 Actions 密钥列表中未见 MYGO_UPDATER_PRIVATE_KEY。正式发布前重新核对配置和上传目标 |
| 未执行 | 竞态全套、必需的跨平台 CI、真实旧版升级与数据隔离、正式打包签名、App 和 DMG 公证装订、GitHub 上传发布及下载验证 |

### 第 11 轮更新

首发标签定为 `v0.1.0`。本地元数据使用 `ugitgo`、`0.1.0` 和 `dev.misswell.ugitgo`。发布页指向本项目 fork，自动安装更新保持关闭，直到配置独立更新签名。旧应用的数据只做一次非覆盖迁移，不读取或删除旧钥匙串服务中的凭据。新应用登录需重新授权。

第 9 轮 MyGo vet 通过。第 10 轮数据目录与翻译测试通过，正式源码因检查更新调用了不存在的方法而未通过编译。第 11 轮已修复并重新编译，筛选的版本、命令、更新、钥匙串及迁移等用例中 22 项通过，3 项语言服务安装用例因架构或外部下载条件跳过。详见同期逐页对照记录。仍有失败用例和合并阻断，不得将这批记录当作正式包的验证结果。

## 五、v0.1.1 回归清单

v0.1.0 预发布对应提交 `b1aed273`。该版本本地全量检查有六项失败，GitHub 未创建 CI 运行记录。以下项目在后续版本中继续核验。发布时按实际提交报告本地全量测试、远端 CI 和两个公证结果。

| 触发条件 | 预期行为及测试 | 需要在实际应用核对 |
| --- | --- | --- |
| 从变更列表放弃在编辑器中新建的文件 | 会话正确提供 Diff，编辑器关闭并刷新目录树。TestChangesDiscardOfEditorCreatedFileClosesTabAndRefreshesTree | 仅在隔离仓库确认新文件和其他编辑互不影响 |
| 窄分栏中点击行号和浮动操作条 | 点击空隙可多选，放弃块需先确认且只操作目标工作树块。TestClickingLineNumbersAutomaticallyEntersMultipleSelection、TestDiscardHunkConfirmsThenReversesOnlyTheWorktreeHunk | 窄窗、高分屏下复查命中区域及取消 |
| 在提交框内嵌按钮处向下移动 | 下方提交行可达，概览、历史向上导航不被改变。TestEveryRegionOfEveryPageIsReachableWithTheArrows、TestKeyboardUpClimbsFromTheOverviewCards、TestKeyboardCommitPageRowsOfButtons | 键盘按焦点顺序走完变更页 |
| 在窄栏行评论中切换 Markdown 与富文本 | 标签能点击，编辑区下一帧可输入。TestLineCommentChangesEditorAtOnce | 有权限的托管服务中复查草稿与图片上传 |
| 读取系统内存或停止背景场景 | 触页增加的占用可见，背景停用后画面与静止基准一致。TestDarwinFootprintIsRead、TestBackdropScenesDrawAndRest、TestBackdropStaysOutOfLightThemes | 核对实时状态读数、窗口切换、深浅主题 |
| 从历史或变更页按 ⌘B，筛选后检出、合并或取消 | 分支行可访问，工作树占用时禁止切换。Esc 返回原页，合并需经确认。TestParityBranchSwitch 系列、TestUGitWorkspaceAndBranchShortcuts | 复查原生快捷键、焦点恢复及分支切换 |
| 专业布局打开变更或改变主题 | 1864 × 1050 整窗内待提交标题约 y470，UGit Dark 已选行背景 #3c3c3c，手动分隔条与其他主题不受影响。TestParityProfessionalChanges 系列 | 检查高分屏和小窗口下的颜色及可读性 |

第 35 轮编译、MyGo vet 和 22 项专项验收通过，覆盖分支搜索、快捷键、完整框架的分栏坐标与颜色、共享样式和翻译。第 30 轮的内存及背景三项检查各执行三次，均通过。最终全量结果和签名包检查另随版本记录。

## 六、跨平台回归

候选 `9f0ee1a2` 的 macOS 本地全量通过。签名包内按 ⌘B 搜索并检出 feature/demo，已从隔离仓库的 reflog 核验。GitHub Actions 运行 51808178968 暴露出以下平台差异，因此保留该候选的草稿。

| 触发条件 | 验证入口与预期行为 |
| --- | --- |
| 非 macOS 上 Cmd 与 Ctrl 重合 | TestConflictedPatchPreviewOnlyDismissesWithoutApplying、TestParityScheduleHomeAndShortcutEntry、TestParityBranchSwitchRelativeTimeAndUserBinding。Ctrl+I 保留补丁导入，冲突不可应用，自定义快捷键优先 |
| 变更树上移或从点击切回键盘 | TestKeyboardChangesHeaderButtonsAreReachable、TestKeyboardUpFromTheChangesTreeNeverDropsTheFocus、TestKeyboardMovedFocusRingsTheButtonAfterAClick、TestKeyboardUpClimbsToTheToolbarAndTheTabStrip。焦点应经过变更工具栏再到仓库工具栏和页签 |
| 历史搜索已生效且清除按钮出现 | TestHistoryFilterNarrowsTheCommitList、TestCommitHeaderClearsEveryFilter。历史菜单仍可打开高级筛选、清空条件，详情菜单与列表菜单各自可定位 |
| jj 0.48.0 的工作副本和分叉变更 | TestJJRepositoryOpensWithJJHistory、TestJJMergeAndDivergentInWindow。历史列表显示 Working copy 和 Divergent，未安装 jj 的环境不能代替此项集成验收 |

## 七、v0.1.3 专业布局问题回归

以下是当前源码对应的待执行回归清单，不代表这些用例在最终候选上已经通过。曾有测试运行快照出现分支抽屉、历史工具栏、窄窗口、模板输入及自动合并用例失败或超时；源码和测试随后仍在变化，必须在冻结的候选上复跑并分别记录失败、修复和实机结果。测试名是入口，不是实机通过的证据。

| 真实问题或触发条件 | 对应用例与复核重点 |
| --- | --- |
| 仓库分组或别名在取消、失败时提前写入；新建时覆盖已有初始文件或通过软链越界 | `TestProfessionalOpenPersistsGroupAndAliasAfterSuccess`、`TestProfessionalPendingGroupDoesNotChangeFailedOrCanceledOpen`、`TestProfessionalInitialFilesConflictHasNoSideEffects`、`TestProfessionalInitialFilesRejectSymlinksAndRollbackFailure`、`TestProfessionalInitialFilesOnlyWriteSelected`。另核对普通新建路径、取消和失败后原文件 |
| 网格与目录抽屉在窄窗相互挤压，分支按钮和抽屉筛选目标混淆 | `TestProfessionalCompactWorkspaceTreeAndGrid`、`TestProfessionalWideWorkspaceKeepsTreeChoiceAcrossPages`、`TestProfessionalBranchSwitchAnchoredPopoverAndSelectedMerge`、`TestProfessionalBranchDrawerNestedLocalAndRemoteRefs`、`TestProfessionalBranchDrawerKeyboardFolderCannotTargetPreviousBranch`、`TestProfessionalBranchDrawerHonorsDoubleClickPreference`。复核真实窗口命中、焦点、完整分支名与取消 |
| 历史文件筛选或大小异步结果串到另一提交；窄栏丢失工具 | `TestProfessionalHistoryFileTypeFilterInteraction`、`TestProfessionalHistorySizeSwitchRejectsLateCommitResult`、`TestProfessionalHistoryDetailToolbarSharesOneRow`、`TestProfessionalHistoryNarrowDetailKeepsActionsInMore`。复核平铺、树形及筛选清除 |
| 差异标题误报编码或换行，切文件显示旧信息，软链读取越界 | `TestProfessionalDiffHeaderLayoutAndOptions`、`TestProfessionalDiffHeaderReturnsAfterConflictSelection`、`TestProfessionalDiffMetadataUsesCompleteContent`、`TestProfessionalDiffMetadataConservativeCases`、`TestProfessionalDiffMetadataViewSwitchesFiles`、`TestProfessionalDiffMetadataRejectsIntermediateSymlinkEscape`。检查二进制、缺失、超大、远程与不完整差异均不猜测；复核经典差异及全部原工具 |
| 冲突通栏、最后冲突的主动自动提交及安全回退 | `TestProfessionalConflictShellBannerAndNavigation`、`TestProfessionalConflictDetailKeepsRoomWithAnOpenTree`、`TestProfessionalMergeAutoDefaultOffDoesNotCommit`、`TestProfessionalMergeAutoRealCheckboxAndConflictResolution`、`TestProfessionalMergeAutoRealInteractionRejectsNewStaging`、`TestProfessionalMergeAutoAbortDoesNotReuseOptInForSameMerge`。仓库层另跑 `TestProfessionalMergeAutoRejectsChangedIndex`、`TestProfessionalMergeAutoHookFailureAllowsManualRetry`、`TestProfessionalMergeAutoRejectsExternalIndexChangeDuringHook`、`TestProfessionalMergeAutoRejectsConcurrentHeadMovement`。仅本地 Git 普通合并恰好剩一个冲突时可主动勾选，默认关闭；无法验证时手动检查并提交，不自动推送 |
| 模板保存作用域、全选输入及恢复后的草稿被合并消息覆盖 | `TestProfessionalCommitTemplateResolutionAndPersistence`、`TestProfessionalCommitTemplateEditing`、`TestProfessionalRepositoryTemplateSaveAndCancelStayScoped`、`TestCommitTemplateEditedThenRestoredSurvivesMerge`、`TestCommitTemplateFormEditRestoredBeforeMerge`、`TestCommitTemplateActualInputSurvivesMerge`、`TestCommitTemplateDirectAmendAndNoHooksDoNotUseTemplate`、`TestCommitTemplateKeepsManualDraftsPerRepository`。验证跨平台全选、个人回退、仓库优先、空草稿、修订和钩子 |
| 设置、定时任务或表格比较的作用域、窄窗和取消 | `TestProfessionalSettingsNavigationAndSearchInteraction`、`TestProfessionalSettingsPatternCancelKeepsRepositoryScope`、`TestParitySchedulePageScopeFormCancelDelete`、`TestParityScheduleLocalBareRemoteSafety`、`TestProfessionalScheduleListAndFormResponsive`、`TestParityTableComparePageRealFilesCompareExport`、`TestParityTableCompareInputLimits`、`TestParityTableCompareAsyncCancellationDropsStaleResult`、`TestProfessionalTableCompareOrderAndNarrowFields`。另核对独立标签、真实文件、取消与原文件不变 |

运行时同时保留经典布局、分块暂存、工作树、SSH、容器、jj、编辑器、快捷键、钩子和恢复能力的既有回归。未配置的企业服务、TMR、SVN 和外部服务分别标记为未验证，不能用本地替身冒充服务验收。发布前仍须完成全量、跨平台适用项、正式包签名和公证等前述门禁，并区分构建、公证、上传、发布及下载验证。

## 八、仓库改名、GitHub 克隆和紧凑窗口回归

- 发布仓库为 [misswell/ugitgo](https://github.com/misswell/ugitgo)，仓库 ID 为 `1510188118`。核对 origin、主页、Release API 和下载校验。旧地址的 GitHub 重定向不能代替更新项目内链接。上游 Go 模块路径保持不变。
- 以本机 UGit 5.56.0 Community 的可用页面为参照。隔离配置下，设置 → 账户 → 添加 Github 后，克隆的二级栏才显示 github.com。选择未登录的 github.com 后，先点登录，再确认是否用浏览器登录。取消应返回同一页。ugitgo 保留 GitHub CLI 和具名托管配置，未配置时也能从公开站点进入。不得把模拟身份测试记为真实 OAuth 授权。
- 同一公开仓库实测记录见 [逐页对照](ugitgo-parity-CN.md)。每次发布前在两份独立目录复查 HTTPS 克隆结果。核对 `git remote get-url origin`、`git rev-parse HEAD`、分支及工作区。不要在用户工作目录测试取消、覆盖或清理。
- 打包时先签名内嵌的 `libghostty-vt.dylib`，检查 Developer ID 和时间戳，再签外层 App。旧候选曾因该库缺少正式签名被 Apple 拒绝。App 和 DMG 均须取得对应候选自己的 Accepted 和装订验证。校验文件只写附件文件名，在独立下载目录运行 `shasum -a 256 -c`。

| 触发条件 | 应有行为与自动化入口 | 仍需实机核验 |
| --- | --- | --- |
| 1024 × 660 首页与克隆表单 | 首页三栏，输入框与分隔线间保留留白。TestProfessionalHomeThreeColumnsAt1024AndResponsiveWidths、TestProfessionalManagerCompactColumnsAndCloneForm | 缩放、焦点环、长路径、窗口恢复 |
| 从仓库或新标签按 ⌘⇧O | 直达 URL (Git)，编辑器、终端、自定义绑定优先。TestProfessionalCloneShortcut 系列 | 系统菜单与键盘分别触发 |
| 选择 GitHub、取消授权、切换账号 | 已保存凭据不可用时不静默切换身份。登录与列仓库各自取消，清除过期回调。TestProfessionalGitHub 系列 | 空配置、登录成功、过期凭据、没有网络及受限账户 |
| 克隆进度、子模块与目标目录 | 仅专业完整非稀疏克隆默认递归，可关闭。阻止危险传输，保留手改父目录，不覆盖非空目录。TestCloneRepositoryRecursiveSubmodulesAndUnsafeTransports、TestProfessionalClonePickerUsesEditedParent | 真实网络断连、取消、再次打开与恢复 |
| 变更、冲突与历史 | 待提交不误改索引，搜索或折叠不阻止定位冲突，筛选后预览正确路径。TestProfessionalReview 系列 | 隔离仓库核对工作树、索引和提交范围 |
| 目录树刷新、拖动和网格重排 | 已展开目录重新读取，窄窗调整后仍定位选中项。TestProfessionalWorkspaceTreeRefreshReadsExpandedLevels、TestProfessionalWorkspaceGridFollowsSelectionAcrossWidths | 高分屏和大目录滚动定位 |
| 账户页添加与编辑 | 新建平台不改变已有仓库绑定，再次使用相同账户不解绑。TestProfessionalSettingsAccount 系列 | 保存后重启、账户切换、删除取消 |

## v0.1.4 复查

- v0.1.3 对应提交 `38e69a4f` 的分支验证通过，标签验证 [52021832546](https://github.com/misswell/ugitgo/actions/runs/52021832546) 暴露时区测试写入全局 time.Local 和请求计数后台任务读取并发。保留原标签，不使用这批安装包发布。复测 TestShowRequestSelectsIt 和 TestHostingTimesKeepTheirMoment，检查请求回调已收尾、四个读取时区与三个来源时区的组合及默认显示，标签须重新通过竞态检查。
- 复验中文定时任务表头八列、740 宽首页标签、GitHub 未登录和真实凭据失效的区分。选中文件提交遭钩子拒绝或 HEAD 另行前进时，保持原始索引逐字节不变，保留恢复快照。
- 签名包隔离验收记录对应 38e69a4f。新装先进入 URL (Git)，添加 github.com 后看到登录提示，确认框取消可返回。实测 HTTPS 公开克隆、折叠与展开进度、成功进入工作区、⌘1 变更、⌘2 历史及 ⌘⇧O 恢复父目录。两端同为 main 和 93937cbf。此记录不覆盖完成 OAuth 或访问私有仓库。新版签名、公证、校验值及下载记录单独核验。

## v0.1.5 GitHub 克隆回归

- 已登录的 github.com 从同页选择仓库，核对默认分支、切换非默认分支、标签与路径、确认前禁用、进度及自动打开。比较 HEAD、跟踪关系、索引和工作区，见[实测记录](ugitgo-parity-CN.md#非默认分支实测)。
- 同一 fork 比较本地用户与父仓库，运行 TestGitHubCloneDefaults 和 TestGitHubCloneDefaultsAreLocal。普通 URL 克隆不得带入 GitHub 身份。私有 HTTPS 的凭据通道、作用域和子模块隔离由 TestGitHubCloneAuth 系列覆盖。
- 原问题为重复克隆到非空目录时经典 URL 弹窗覆盖 GitHub 页面。输入非空路径时提示并禁用，切换至新目录后恢复。失败重试仍保留仓库、检出引用和自定义目录。覆盖 TestProfessionalGitHubCheckoutStaysInline、TestProfessionalGitHubCheckoutCancellationAndPaging。
- 使用默认分支为 main 的隔离配置执行测试，子模块初始化样例通过当前 HEAD 推送，避免依赖 master。测试入口为 TestSubmoduleSetURLAndDeinit 和 TestSubmoduleBulkUpdateAndSync。目录检查须受 TestPlatformCallbacksAreWrapped 覆盖。TestProfessionalHeaderDetachedTag 区分已检出分支、分离提交的单个标签和多个标签。

## v0.1.6 私有 HTTPS 与 SSH 回归

| 触发条件 | 预期行为 | 回归入口 |
| --- | --- | --- |
| 私有 HTTPS 克隆需要代理，旧版隔离环境导致直连超时 | 仅读取匹配目标的全局 Git 代理或 HTTPS、ALL_PROXY 环境设置，保留 no_proxy。空代理可显式停用，拒绝含账号密码的代理地址。禁止继承 URL 重写、其他凭据助手、跟踪输出和钩子 | TestGitHubCloneAuthProxyScope、TestGitHubCloneAuthScopeAndOneUse、TestGitHubCloneAuthRecursive |
| 已在同一页勾选 SSH 再刷新 | 加载中不可提交，重获相同登录身份和有效仓库后恢复路径、引用和勾选。切换账号、仓库消失、协议不可用或读取失败时不复用旧选择。新页按全局偏好初始化 | TestGitHubPickerRefreshRestoresConfirmedDraft、TestGitHubPickerRefreshRejectsUnconfirmedDraft |
| HTTPS 失败返回，切换 SSH | 保留选中项和路径，清除旧错误。SSH 与浅克隆并排，子模块选项和单分支选项可操作 | TestGitHubPickerFailedCloneRestoresSelectedRow、TestProfessionalGitHubOptionsSSHChangeClearsCloneError、TestProfessionalGitHubOptionsGrid |
| 原生应用实测 | 从 github.com 登录列表选择同一私有仓库，分别使用 HTTPS 和 SSH 克隆到独立空目录。核对 origin 协议、HEAD、跟踪分支、索引、状态及打开后的分支栏。保持私有仓库只读，不公开仓库名、内容、提交或凭据 | 本机 UGit 与 ugitgo 实测另行记录。重新授权、多密钥和私有子模块需独立验收 |

## v0.1.7 操作与布局回归

沿用以上克隆、凭据隔离、冲突恢复及签名门禁。参照[分组验收记录](ugitgo-review-CN.md)，发布时区分原生观察、自动化测试和仍需实机复核的项目。

| 触发条件 | 预期行为 | 回归入口 |
| --- | --- | --- |
| 最近列表超过十条，折叠恢复分组 | 更多保留筛选范围，折叠不清空选择 | TestProfessionalHomeMoreKeepsFilteredFavorites、TestProfessionalRestoreGroupsKeepSelectionAcrossLateLoad |
| 从未展开的目录搜索，点结果后退出 | 按文件名匹配，定位父目录和文件，忽略版本库内部路径。直接取消不改变原目录展开状态 | TestProfessionalTreeSearchNestedFileAndEscape、TestProfessionalTreeSearchFiltersMetadataAndFolds、TestProfessionalWorkspaceRejectsNestedGitDirectories |
| 列表和网格收到 Git 刷新，深目录挤占文件名 | 保留选中并更新状态，缩进有上限，同层名称对齐 | TestProfessionalWorkspaceSnapshotUpdatesListAndGrid、TestProfessionalWorkspaceTreeIndentFitsAvailableWidth、TestProfessionalWorkspaceAlignsSiblingNames |
| 分支基点过滤、选择新工作树、合并目标被隐藏 | 不静默选中，不误改提交或完整引用，目标无效禁止继续 | TestProfessionalBranchCreateFilterAndWorktree、TestProfessionalBranchWorktreePreservesCommitBase、TestProfessionalMergeFilterClearsHiddenTarget |
| 在历史页标签抽屉右键操作 | 以所点标签为目标，可打开远端表单，推送及删除仍需确认 | TestProfessionalTagDrawerActions、TestTagToolbarAndMenuConfirmActions |
| 变更清空、缩窄或拖分隔条，手动编辑冲突 | 保留分组、搜索和提交操作。冲突行操作跟随标记更新 | TestProfessionalChangesCleanKeepsPendingHeaders、TestChangesToolbarAfterDividerDrag、TestProfessionalControlAlignment、TestConflict 系列 |
| 历史排序、顶部插入提交、预览选项改变 | 泳道重算，按哈希保持预览，刷新所选文件差异 | TestProfessionalHistorySortReplacesMiddleLanes、TestProfessionalHistoryPreviewRestoresHashAfterPrepend、TestProfessionalHistoryPreviewReloadsOptionsForPinnedFile |
| 分支比较无变更、交换方向、过滤与拖动 | 文件优先，空态不丢操作区，列表可缩放 | TestCompareWindowZeroFilesKeepsControlsAndSwap、TestCompareWindowFilterTreeAndResizableList |
| 搜索特殊设置，表格路径缺失，定时任务修正输入 | 定位真实分组，显示校验错误，编辑后旧错误清除 | TestProfessionalSettingsSearchRevealsSpecialPages、TestProfessionalTableCompareMissingPathsScrollIntoView、TestProfessionalScheduleValidationFollowsDraft |
| 全新用户目录启动，或从已有圆角配置升级 | 新配置采用 UGit Dark 直角和按钮边框，已有明确选项不被覆盖 | TestFreshProfessionalStyleAndSavedRoundedOverride、TestShellSurfaceIsSquareWithSquareCorners、TestShellSurfaceClipsAllWindowCorners |

## v0.1.8 跨平台文字与控件边界

v0.1.7 标签对应的 Linux 验证未通过，未发布安装包。保留原标签，后续候选用新版本号并重新签名及公证。

- 无中文系统字形时，首页的最近、收藏、全部三个标签有边界却没有字形。补齐已有 Noto Sans SC 2.004 导航字体子集，沿用系统字体优先的回退规则。TestProfessionalNavigationHanGlyphs 检查简繁体轮廓，TestProfessionalControlAlignment 在三档尺寸检查实际渲染的文字和图标。
- 320 像素变更栏右侧的收起按钮越界。为更宽的系统字体保留操作空间，窄窗搜索时让标题腾出位置，极窄面板的操作换行。TestChangesToolbarAfterDividerDrag 覆盖 160 至 380 像素及搜索前后的完整按钮边界。保留原有像素容差与可点击范围检查。

## v0.1.9 非空仓库与跨页操作回归

| 风险 | 每次验证 | 自动化入口 |
| --- | --- | --- |
| 树、网格和查找的范围不一致 | 初始只显示已跟踪文件，切换显示全部，从变更页定位未跟踪项。深目录点击、返回、清空搜索和切换列表保持选择 | TestProfessionalWorkspaceTreePreviewAndParent、TestProfessionalTreeSearchNestedFileAndEscape、TestSubmoduleBranchAndWorkspaceIndex |
| 预览覆盖编辑器或越界读取 | 未保存文件在预览和编辑器间往返，拒绝越界路径、任意层级的 Git 与 jj 元数据、符号链接和特殊文件 | TestProfessionalWorkspacePreviewKeepsDirtyEditor、TestProfessionalWorkspacePreviewReadBoundaries |
| 标签误检出或子模块点击带走主页面 | 标签单击只定位提交，右键保持原页面。子模块单击只选择，点详情或打开子模块才导航，未初始化路径不可作为仓库打开 | TestProfessionalTagDrawerSingleClickLocatesHistory、TestProfessionalTagDrawerActions、TestProfessionalSubmoduleDrawerSelectionAndOpen |
| 子模块错误检出默认分支 | 新建表单验证路径，指定非默认分支，核对 .gitmodules 和暂存的 gitlink。禁止修改全局 Git 配置 | TestProfessionalSubmoduleQuickFormUsesCheckoutPath、TestSubmoduleBranchAndWorkspaceIndex、TestAddSubmoduleFormStagesRealGitSubmodule |
| 分组、拖动导致索引或实际引用变化 | 在分叉仓库验证单击、双击、右键、拖动、取消及跳转，复核 HEAD、分支、工作树和索引。只对隔离的本地远端执行写入用例 | TestProfessionalChangeGroupInlineFoldAndPendingRoundTrip、TestProfessionalPending、TestProfessionalBranch |
| 控件间距与状态回退 | 宽窄窗口核对按钮、图标和文字的中心线，保留直角偏好。对照新增仓库、设置、定时任务、表格比较与历史导出 | TestProfessionalControlAlignment、TestProfessionalHome、TestProfessionalSettings、TestProfessionalSchedule、TestProfessionalTableCompare、TestProfessionalHistory |
| URL 克隆覆盖和重复启动 | 先填非空目录，试按钮和回车，再改空目录。启动后分别用 Esc 和取消按钮，检查取消生效、日志可关闭、管理器草稿保留且无第二个弹窗。执行前目录在外部变为非空也要拦截 | TestProfessionalCloneURLPastedOccupiedTargetAndRetry、TestProfessionalCloneURLRechecksDestinationBeforeGit |
| 储藏范围与覆盖 | 完整列表和筛选结果分别试搜索、取消破坏性确认、只导出选中项。检查匹配数、选中项和归档路径，禁止覆盖已有文件 | TestProfessionalStashDrawerSearchAndEmpty、TestProfessionalStashDrawerMenuGuards、TestProfessionalStashBatchArchive |
| 新建、翻译和表格 | 点击 Unity 自动选择 LFS 与 Ignore，单独覆盖预设。检查原位初始化、未安装 LFS 及取消行为，复核短窗口表格比较与差异定位 | TestProfessionalNewRepositoryUnityPreviewAndOverride、TestProfessionalLFSMissingLeavesNoTarget、TestProfessionalTableCompareAutoDebounceCancelAndViews、TestRawUIStringsAreTranslated |
| 历史跳转后空闲 CPU 占用持续增长 | 连续定位分支、标签、文件历史，离开列表再返回。每次应只立即定位一次并修正两帧，之后不再触发滚动或重绘。实机观察停留时的 CPU 和交互响应 | TestProfessionalHistoryJumpStopsScrollingAfterLayout、TestProfessionalBranchDrawerClickLocatesHistoryWithoutCheckout、TestProfessionalTagDrawerSingleClickLocatesHistory、TestFileHistoryHoverOpensCommitInHistory |

## v0.1.10 预览版升级与宽窄窗回归

- 从 1600 缩到 520 后，提交图标题行的“更多”必须完整可见、与视图切换同排，且能进入多选。TestCommitListHeaderPutsButtonsAwayWhenNarrow 和 TestAddSubmoduleFormStagesRealGitSubmodule 用当前仓库栏的实际下边界区分同名按钮。大目录 TestReadDirFastMatchesSFTP 保留原超时和性能断言，隔离通过后仍须跑完全量。

- 首次支持自动更新。预览版用 MyGo 的 SetPrereleases(true) 选择公开的最高版本，忽略草稿。GitHub 的 latest 接口会遗漏预览版。发布后用公开的 v 前缀标签核对 darwin-universal 更新清单、对应归档与应用内版本，确认签名有效且损坏包被拒绝。不能将测试密钥的验证记录当成正式更新附件验收。
- 关闭更新偏好、切换标签与正常退出时保留用户选择和未保存内容。覆盖 TestAutomaticUpdatesRespectSavedPreference、TestUpdateSettings、TestShellUpdateButton、TestReleaseConfigUsesUgitgoIdentity 和退出保护。早于 v0.1.10 的版本不带该更新通道，首次需要手动安装。
- 见 [尺寸记录](ugitgo-layout-review-CN.md)。TestProfessionalDesktopHeaderReference、TestProfessionalWorkspaceWideNativeGeometry、TestProfessionalHistoryReference、TestProfessionalChangesGroupPitch 对照主导航与工具栏。TestProfessionalManagerReferenceGeometry、TestProfessionalGitHubDesktopReference、TestProfessionalNewRepositoryFormDefaultsAndPicker 检查新建路径预览、初始化选项和克隆表单。保留 720 宽及长文本用例。

## v0.1.11 中文导航回归

v0.1.10 的 Linux 检查未通过，保留原标签，未发布该版安装包。首次安装自动更新版请下载 v0.1.11 的 DMG。

- 新版首页显示“最近使用的”和“收藏的”，旧导航字体只覆盖“最近”和“收藏”。在缺少中文字体的 Linux 环境，补齐“使用的”三个字，首页与仓库栏共用系统字体优先的回退路径。TestProfessionalNavigationHanGlyphs 按界面实际显示的简繁体文案逐字检查轮廓，TestProfessionalControlAlignment 检查 1024、1280 和 1864 宽窗口的前景像素。保留原有 1.5 像素容差。
- 从新标签全量回归并重新签名、公证和生成更新包，检查可执行文件和框架的强化运行时、装订、发行清单的版本和签名，禁止复用上一标签的产物。

## v0.1.12 标签与键盘回归

- 专业布局连续打开短名称、中文名称和长名称仓库。切换首帧所有标题可读，选中背景不遮盖相邻文字，关闭按钮出现时标题不跳动。固定后原位保留，取消固定恢复宽度。溢出时当前标签滚入可见区域。执行 TestProfessionalTabGeometry、TestProfessionalTabFirstFrameKeepsNamesVisible、TestProfessionalTabPinInPlace 和 TestProfessionalTabOverflowFollowsSelection。实机复测见[布局验收记录](ugitgo-layout-review-CN.md)。
- 验证变更页在搜索框展开与收起时的焦点顺序。左右键可到达全部可用按钮，列表与树形按钮分别报告选中状态。执行 TestKeyboardEveryButtonOfChangesIsReachable、TestKeyboardUpFromTheChangesTreeNeverDropsTheFocus、TestChangesFileTreeFoldsDirectoriesAndRestoresFlatPaths、TestTranslationSourceKeysAreCataloged 和 TestRawUIStringsAreTranslated。
- 检查新建定时任务的保存和取消按钮、表格比较的等宽路径输入框及窄窗换行。执行 TestProfessionalScheduleReferenceListAndForm 和 TestProfessionalTableComparePathPairsAndDisclosure。
- 从已公证的 v0.1.11 隔离副本验证首次跨版本自动更新。检查更新来源、签名、正常退出前后的版本、重启后设置及测试仓库状态。记录实际结果，避免影响用户的应用副本。

## v0.1.13 跨平台字体与文件权限回归

- v0.1.12 标签保留。该候选通过了本机测试与公证，Linux 验证未通过，未公开安装包。升级验收起点仍为 v0.1.11。
- [Linux 竞态检查](https://github.com/misswell/ugitgo/actions/runs/52487173711)中，InteractionDemo 的文字上、下留白为 11、15 像素。仅 macOS 对系统字体上移 1 像素，其他平台按行框居中。保留 TestProfessionalTabGeometry 和 TestProfessionalTabFirstFrameKeepsNamesVisible 的原有像素断言。
- 变更页的分区标题在 Linux 字体下按文字加内边距算出 26.3 像素，操作按钮高 26 像素。专业布局采用相同的 26 像素命中高度。TestProfessionalChangesEmptyHeaderReferenceSpacing 检查两个分区的标题、操作与右侧留白，窄栏和经典布局继续跑原有回归。
- 首次启动发版脚本时若将私有签名目录的 umask 077 带入测试进程，操作撤销和 OpenSSH 传输样本在创建时就会丢失权限位。仅 go test 子进程使用常规 umask 022，签名文件和工作目录仍受保护。保留 TestOperationWorkspaceUndoRestoresIgnoredPayloadAndIndex、TestUndoCheckoutHeadAndWorkspaceShapes 和 TestLocalOpenSSHWorkspace 对实际权限的断言。

## v0.1.15 分支切换与储藏回归

- 保留 v0.1.14 标签，该版本未发布安装包。[Linux Race app 1/4](https://github.com/misswell/ugitgo/actions/runs/52537134780) 的首项中文说明占一行，弹窗高度为 297。macOS 上说明换行后高度为 315。逐行核对第一项高度 58 或 76、其余两项高度 57、上下内边距各 20、标题栏 39 和按钮栏 46，避免将字体差异误判为布局偏移。

- 从有本地修改的分支切换到会覆盖修改的分支。验证关闭和 Esc 不写入，重开默认储藏，携带修改时可解决冲突，放弃仅作用于已确认的修改。检查已有储藏、暂存区、忽略文件、确认后工作区变化和其他工作树占用。运行 TestBranchSwitch、TestProfessionalBranchCheckout 系列。
- 目标分支有同名未跟踪文件时，从“查看备份”进入本次储藏并检查内容。验证切换文件、固定标签、全屏及退出后的预览和导出对象一致。运行 TestProfessionalStashDrawerDiffTabsFollowTheSavedFile。
- 回归文件夹按钮与红绿灯对齐、独立待提交区多选、子模块改名和删除前复核。运行 TestProfessionalRepositoryPicker、TestProfessionalChangesPointer、TestProfessionalSubmoduleInspector 和 TestEditSubmodule 系列。参见[原生窗口和隔离 Git 验收](ugitgo-interaction-review-CN.md)。
- 发布后使用 v0.1.13 已公证包的隔离副本验证签名更新、正常退出替换和重启，核对设置与仓库内容。旧版本、旧标签和用户安装目录保持原样。

## v0.1.16 顶栏宽度与更新回归

- 在专业布局使用长分支，缩放窗口并切回 main，核对分支名随空间伸缩、下拉箭头始终可见、同步操作未被挤走。保留 TestProfessionalHeaderBranchUsesSpareWidth、TestProfessionalShellToolbarBalance、TestProfessionalDesktopHeaderReference 和 TestProfessionalCompactChineseReference。
- 中文 740 宽点击工作区，扩至 1080 宽后核对文字实际绘制和选中态。TestProfessionalChineseNavigationRestoresTextAfterResize 取代只检查 740 宽文字的旧断言。
- 验证 TestCommitSignatureWithSSHKeys 时隔离宿主 Git 配置，避免本机 allowedSignersFile 干扰未配置签名者的场景。保持用户的信任配置原样。
- 从已公证的 v0.1.15 隔离副本自动更新，检查退出前后版本、重启、主题、语言、测试仓库和索引。上版部分暂存文件在界面中归类异常，本次仅调整顶栏，另行跟踪显示问题。

## GitHub Actions 与签名机交接

1. 核对标签、完整提交和 Release 工作流运行编号。只从该次运行下载 `signing-input-<完整提交>`，检查 `commit.txt` 和 `shasum -a 256 -c input.sha256`，只读挂载通用 DMG 并提取应用。检查包标识、版本及主程序与动态库的两种架构。
2. 签名机直接对该应用签名和公证，装订后放回同一个磁盘映像模板，按上文完成 DMG 公证、只读挂载检查及自动更新签名。禁止用其他来源的构建替换。签名凭据留在签名机。
3. Actions 在 Verify 通过后创建正式版草稿。核对草稿的标签、目标提交、说明及频道。仅向该草稿上传四个已验证文件，核对远端摘要后最后上传 `SHA256SUMS`。Actions 回下载五个文件，验证摘要、更新地址和两种签名，再检查标签和附件身份并发布为 Latest 正式版。签名机不执行公开操作。
4. 等待超过 90 分钟时保留草稿和已上传文件。先读回状态，校验已有文件，仅补齐缺失项，再重跑失败的发布任务。禁止覆盖已公开版本。

## v0.1.17 字体与分支选择器回归

- 在全新配置及已有 System、自定义字体配置下验证字体注册、独立选择和重启读取。执行 TestProfessionalBundledFontsRespectSavedSettings、TestSettingsSearchableFontsChooseIndependently 及设置容错测试。核对安装包中两份字体许可，原生抽查中英文混排。
- 复查默认分支、长分支及不同窗口宽度下的搜索框、工具按钮和列表。执行 TestProfessionalBranchSwitch、TestProfessionalHeaderBranchUsesSpareWidth 及 TestProfessionalBranchCheckout 系列，验证筛选后只操作所选分支，保留双击偏好与本地修改保护。
- 检查路径栏开关、网格图标和文字居中、变更分组与储藏入口、历史作者和日期，以及窄窗工具栏。执行 TestProfessionalWorkspace、TestProfessionalChanges 和 TestProfessionalHistory 系列，参见[界面验收记录](ugitgo-layout-review-CN.md)。
- 交付时仅使用与标签提交匹配的 Actions 通用构建。发布后通过 v0.1.16 隔离副本检查自动更新、正常退出替换、重启，以及已有字体、仓库状态和索引的保留情况。

## v0.1.18 历史详情与正式版更新回归

- 在 1024 × 660 下检查历史详情顶栏、作者、父提交和文件列表。验证拣选、新建分支和比较仍可从菜单进入，窄窗筛选可以收起。运行 TestProfessionalHistoryInitialSplitAt1024、TestProfessionalHistoryMetadataPrecedesFileControls 和 TestProfessionalHistoryNarrowScopeAndFilters。
- 从提交文件切换到完整目录树，搜索未改动的文件并查看旧版本，切回后保留原有变更列表。验证特殊路径、二进制、子模块、大文件、过期请求与只读边界。运行 TestProfessionalHistorySnapshot、TestProfessionalHistoryGroups 和 internal/repository 下的历史测试。
- 验证三方冲突处理窗口的草稿与应用、Git LFS 菜单及忽略并停止跟踪。运行 TestProfessionalThreeWayWindowDraftAndApply、TestProfessionalLFS、TestProfessionalIgnoreMenu 和 TestIgnoreUntrack。保留工作区文件与无关暂存项，检测并发修改。
- 运行 TestReleaseConfigUsesUgitgoIdentity 和 TestReleaseWorkflowRequiresVerifiedTagAndSignedAssets。正式版发布后核对 releases/latest、标签提交、五个附件和两种更新签名。用 v0.1.17 隔离副本检查更新、正常退出及重启，核对版本、偏好和仓库状态。正式版后续更新只跟随稳定渠道。
