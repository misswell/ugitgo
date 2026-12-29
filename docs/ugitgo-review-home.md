# 首页、新标签与仓库管理验收表

参考 [UGit 5.56.0 Community 历史实测](ugitgo-parity-CN.md) 第 01、02、07 节及 GitHub 专项。表中「历史」仅指文档记录，「图」是改动前的 ugitgo 静态截图，「源码」是当前实现。测试列列出自动化入口，原生复验结果见[总表](ugitgo-review-CN.md)。无独立证据的操作标为待核。

截图取自本地布局回归记录。在 `after` 与 `followup` 中，`review-compact-{home,open,clone,clone-hosted,clone-github}.png` 和 `review-repository-open-path.png` 六对文件逐一相同。另看了 `after/parity-shell-zh-dark-{home,repositories}.png`。截图不能证明点击行为。

## v0.1.9 交接

本轮新增参考来自本机 UGit 操作记录。新建页先聚焦名称，描述为多行，README 和在所选路径初始化均默认未选。恢复页左侧列时间快照，右侧 Default 默认折叠，底部取消和确定。下表列出源码改动和回归用例。

| 操作 | 已改行为 | 回归测试与待核差异 |
|---|---|---|
| 仓库行拖动、右键、… | 首页和管理页可拖到已有组的仓库行，分组页还可拖到组标题。右键和 … 共用移动到分组、新建分组、未分组。归组只更改最近记录，按路径和编辑器标识校验目标。拖回相符的内置分类解除自定义分组 | `TestProfessionalManagerGroupDragAndAssignment`、`TestProfessionalGroupKeyRejectsStaleTarget`。待核原版允许的落点和菜单顺序 |
| 组标题拖动、右键 | 当前首页会话内调整组序。右键上移、下移、全部展开或收折。过滤中禁排序，不更改底层最近顺序 | `TestProfessionalManagerGroupDragAndAssignment`。原版跨重启组序待核 |
| 过滤、键盘 | 名称、路径、自定义组名均可匹配，搜索时临时展开，清空还原折叠。方向键遍历组和行，左右收展，Home、End、Page Up/Down 定位，Shift+F10 调菜单，回车仍走打开流程 | `TestProfessionalManagerGroupFilterAndKeyboard`、`TestProfessionalHomeRecentClickSelectsAndDoubleClickOrEnterOpens`。实机核输入法和跨页滚动 |
| 更多、收藏、恢复的焦点 | 更多进管理页聚焦过滤框，关闭还原来源视图、查询、选择并聚焦更多。入口消失时回搜索。收藏内点图钉取消收藏回搜索，隐藏的列表不响应搜索框回车。取消恢复回原按钮 | `TestProfessionalHomeMoreKeepsFilteredFavorites`、`TestProfessionalHomeUnpinLastFavoriteReturnsToFilter`。待核原版焦点落点 |
| 新建名称、描述、分组、目录 | 名称先聚焦，多行描述随本机最近记录保存并显示为名称提示。浏览只填目录。两个初始化框默认关闭。暂按填写名称时追加单级子目录并预览，勾选原位时直接用所选目录，隐藏名称且不写入别名，清空并禁用 README，保留其他字段。取消原位恢复名称草稿，README 维持未选。仍支持无名称手填完整目标路径。普通文件夹另设按钮 | `TestProfessionalNewRepositoryFormDefaultsAndPicker`、`TestProfessionalNewRepositoryDescriptionSurvivesReopen`、`TestProfessionalNewFolderWithoutGitOpensAsPlainWorkspace`。待核原版名称与路径联动、描述落点 |
| 初始化文件 | Git Ignore 增加 Unity 和 UnrealEngine 两套缓存规则，仍可单独改选其他模板。可选 MIT，要求填写著作权人。沿用初始文件冲突、软链、取消及回滚保护，平台不支持安全创建时禁用相关选项 | `TestProfessionalNewRepositoryTargetsAndTemplates`、`TestProfessionalInitialFilesWriteSelectedLicense`、`TestProfessionalInitialFilesRejectSymlinksAndRollbackFailure`。模板范围是本项目选择，未确认与原版完全相同 |
| 恢复来源和确认 | 左侧最多一个已保存会话，时间取 open-tabs.json 修改时间，另保留最近仓库。右侧 Default 初始收起，展开后勾选，收起保留计数。切换来源清除旧选择，迟到的读取不抢已操作的最近列表。确定按列表顺序仅重开选中项 | `TestProfessionalRestoreGroupsKeepSelectionAcrossLateLoad`、`TestProfessionalRestoreCancelDiscardsPendingLoadAndSelection`、`TestProfessionalRestoreOpensOnlySelectedLocations`。多时间快照需会话模块另行提供历史数据 |

## 新标签与首页

| 可见入口 | 参考行为（历史） | 项目行为及证据 | 目标测试 | 明确缺口或待实机 |
|---|---|---|---|---|
| 顶栏文件夹、＋、标签、× | 独立首页，保留标签条，隐藏仓库工具栏和侧轨 | [后续复验](ugitgo-interaction-review-CN.md)中，专业布局的文件夹恢复仓库管理上次位置，＋进入首页。重复打开管理器保留未关闭的草稿 | `TestProfessionalRepositoryPickerResumesManager`、`TestProfessionalRepositoryPickerTrafficLightAlignment`、`TestShellTabCloseControlClosesThePage` | macOS 共享窗口遮罩下，红绿灯中心以原生按钮位置和渲染测试交叉核对 |
| 克隆仓库、打开仓库、新建仓库、恢复、设置 | 左列从 (50,95) 起，180×36，步长 56 | 图、源码。前三项进管理页，恢复弹窗，设置独立入口 | `TestProfessionalHomeThreeColumnsAt1024AndResponsiveWidths`、`TestProfessionalHomeCompactEntriesAndRecentViews` | 设置标签返回与焦点待核 |
| 搜索 ⌘K、最近、收藏、全部、更多 | 500×36 搜索框，蓝色下划线，首屏十条，更多进管理页 | 图、源码。**本轮补齐** 10×31 高列表及超过十条时的更多。保留滚动、过滤和收藏范围 | `TestProfessionalHomeMoreKeepsFilteredFavorites`（新增）、`TestProfessionalHomeRecentTabsFitFontAndColumnBoundaries` | 图仅一条。最近与全部共用历史来源，全部的更多进管理页最近。待核原版排序及大字体 |
| 仓库行、图钉、工作树、编辑器、… | 单击选择，双击打开，可键盘确认 | 图、源码。上下键移动，回车打开。可置顶、选工作树、进编辑器或打开菜单 | `TestProfessionalHomeRecentClickSelectsAndDoubleClickOrEnterOpens` | 行内扩展按钮、右键和跨首屏键盘操作待核 |
| 资源、学习 Git、反馈、更多工具 | 右侧资源和反馈 | 图、源码。使用本项目链接，菜单保留工作台、安全日志、SSH/容器、托管、更新说明、请求箱、快捷键、主题、隐藏最近、仓库管理和经典首页 | `TestProfessionalHomeCompactEntriesAndRecentViews` | 仅部分菜单有断言，外链未访问 |
| 定时任务、表格比较 | 左列底部两个入口 | 图、源码。主窗口打开对应工具标签 | `TestParityScheduleHomeAndShortcutEntry`、`TestParityTableCompareHomeButtonAndFallback` | 本表仅验入口，实际调度及文件读写待核 |

## 仓库管理与打开

| 可见入口 | 参考行为（历史） | 项目行为及证据 | 目标测试 | 明确缺口或待实机 |
|---|---|---|---|---|
| ×、克隆、打开、添加 | 标题高 50，两级导航，关闭回首页 | 图、源码。× 或 Esc 关闭，分隔线约 x140/292，正文 x312，采用后续克隆实测位置 | `TestProfessionalManagerSidebarTabOrderBothDirections`、`TestProfessionalManagerCompactColumnsAndCloneForm` | 早期记录为双 140 列，项目第二列 152。系统焦点待核 |
| 最近、收藏、分组、过滤框、组标题 | 名称与路径分行，约 60 高，分组可收折 | 图、源码。过滤、收藏、按类型和自定义分组，支持移动和收折 | `TestProfessionalGroupCollapseAndSelection` | 键盘与过滤见上方交接 |
| 打开…、⌘O、路径、选择文件夹、本地/远程 | ⌘O 直达路径页，空路径不可提交 | 图、源码。路径自动聚焦，空值禁用，校验 SSH/Docker 与位置类型，丢弃失效的目录选择结果 | `TestProfessionalBrowseCancelKeepsPathAndDoesNotOpen`、`TestProfessionalBrowseIgnoresResultAfterManagerReopens` | ⌘O、系统选择器、真实远程连接待核 |
| 别名、分组、选择分组、无分组、取消、打开仓库 | 可选别名和分组，确定打开 | 图、源码。本地打开成功才应用元数据，取消返回首页，远程不应用 | `TestProfessionalOpenPersistsGroupAndAliasAfterSuccess`、`TestProfessionalPendingGroupDoesNotChangeFailedOrCanceledOpen` | 主按钮文案为打开仓库，失败重试待核 |

## 克隆

| 可见入口 | 参考行为（历史） | 项目行为及证据 | 目标测试 | 明确缺口或待实机 |
|---|---|---|---|---|
| 托管服务、添加 GitHub 平台、账号、选择账户、管理 Git 托管设置 | 默认工蜂、Git、SVN，添加后显示 github.com | 图、源码。新配置走 Git URL，显式启用 GitHub，保留其他托管源 | `TestProfessionalClonePlatformFreshURLAndHostedAdd` | 无工蜂后端，真实多账户切换待核 |
| github.com、登录、取消、浏览器授权 | 未登录提示并确认，取消留在原页 | 图、源码。使用 gh，确认后可打开设备授权页，切换身份使旧请求失效 | `TestProfessionalGitHubLoginConfirmCancelRetryAndSuccess`、`TestProfessionalGitHubLoginSourceChangeInvalidatesAttempt` | 历史只验证授权取消，首次 OAuth 完成待核 |
| 搜索、刷新、展开/折叠、仓库行、加载更多、重试 | 同页单击选中，默认分支及路径自动填入 | 源码。按所有者分组，未选禁用确定，刷新核实身份及目标后恢复草稿 | `TestProfessionalGitHubListGroupsFilterAndKeyboard`、`TestGitHubPickerRefreshRestoresConfirmedDraft` | 历史 v0.1.6 验过刷新，当前分页与断网待核 |
| 检出分支/标签、搜索、默认分支、复制 URL | 切换引用不改路径 | 源码。分支与标签分组，复制当前协议地址，旧请求失效 | `TestProfessionalGitHubCheckoutStaysInline`、`TestProfessionalGitHubCheckoutCancellationAndPaging` | 历史 v0.1.5 验过非默认分支和标签，剪贴板待核 |
| 本地、远程、主机选择、管理 SSH | 选择目标位置 | 源码。本地取消保留原值。远程限受信主机、公开 HTTPS、完整或浅克隆，跳过递归须确认 | `TestProfessionalGitHubRemoteGuardrails`、`TestProfessionalGitHubRemoteCheckoutDispatch` | 历史私有 SSH 检出到本机，远程主机未验 |
| 更多/收起、别名、分组、类型、SSH、浅克隆、深度、跳过子模块、单分支 | 默认 HTTPS、浅克隆初值 50、下载子模块、不限单分支 | 源码。保留部分克隆、稀疏检出、jj 和互斥校验 | `TestProfessionalGitHubOptionsDraftAndModes`、`TestProfessionalGitHubOptionsGrid` | 无极简、加速或任意排除规则，多密钥及私有子模块待核 |
| GitHub 确定、进度、取消 | 确认后克隆，完成进工作区 | 源码。非空目录阻止提交，失败恢复选仓，保留身份边界 | `TestProfessionalGitHubCheckoutStaysInline`、`TestGitHubPickerFailedCloneRestoresSelectedRow` | 历史 v0.1.6 验过私有 HTTPS/SSH，当前包未验 |
| URL (Git)、⌘⇧O、地址下拉、路径、选择、确定、高级选项 | 先聚焦 URL，去掉 .git 补目录，清空还原父目录 | 图、源码。可选账号和目录，空值禁用。编辑后异步检查，非空目标显示与 GitHub 相同的提醒并拦截按钮和回车，改填空目录恢复，执行前复查。取消和过期检查不触发克隆，保留分支、子模块等高级选项 | `TestProfessionalCloneShortcutFromNewTab`、`TestProfessionalCloneURLDerivesDestinationAndPreservesEditedParent`、`TestProfessionalCloneURLPastedOccupiedTargetAndRetry`、`TestProfessionalCloneURLRechecksDestinationBeforeGit` | 本轮通过两端原生窗口克隆同一公开仓库，核对结果见总表 |
| 取消 Git 任务、关闭日志、返回 | 本机 UGit 在收到本地测试请求后点取消，直接停止传输并保留已终止日志。关闭日志后保留任务标题 | 专业布局按按钮停止后留在终止页，日志可单独收起和重开。另保留返回和 Esc，恢复地址和目标草稿。经典布局沿用原操作 | `TestProfessionalCloneURLPastedOccupiedTargetAndRetry` 的 Escape 和 CancelButton 分支 | 使用延迟响应的本地服务复现，核对客户端实际断开，无远端写入 |
| URL (SVN)、打开 URL (Git) | 有 SVN 入口 | 源码。说明限制，输入与执行禁用，可切回 Git | `TestProfessionalClonePlatformFreshURLAndHostedAdd` 仅查入口 | 无 SVN 后端 |

## 新增与恢复

| 可见入口 | 参考行为（历史） | 项目行为及证据 | 目标测试 | 明确缺口或待实机 |
|---|---|---|---|---|
| 添加 → 仓库、名称、选择分组、Git Ignore、本地路径、初始化 README、在所选路径初始化 | 常规新仓字段及初始化选项 | 源码。名称、路径及原位选项见上。忽略模板可选 Unity、UnrealEngine、Go、Node、Python、macOS 或无，普通目录有独立入口 | `TestProfessionalNewRepositorySavesGroupAndSelectedReadme`、`TestProfessionalNewFolderWithoutGitOpensAsPlainWorkspace` | 无新增页截图，模板组合与滚动待核 |
| 原位初始化 | 本机实测。隐藏名称、README 未选且禁用，描述、分组、引擎、LFS、Ignore 和许可证保留 | 源码。展示和提交同时限制隐藏字段，切换不清空其他草稿 | `TestProfessionalNewRepositoryFormDefaultsAndPicker` | 往返切换的焦点与草稿恢复待核 |
| 引擎、Git LFS、Git Ignore、只读预览 | 本机实测。选 Unity 同步两个下拉框，LFS 包括无、Common、工蜂特供、Unity、UnrealEngine 等 | 源码。UnrealEngine、Unity、其它、无四项直接单选。Unity 与 UnrealEngine 同步选中同名 LFS 和 Ignore，可单独覆盖。其它不生成专属规则。Common 为通用 LFS 规则。预览直接显示将写入的 .gitattributes 和 .gitignore 文本 | `TestProfessionalNewRepositoryEngineProfiles`、`TestProfessionalNewRepositoryUnityPreviewAndOverride` | 上轮 Full 失败于找不到 Unity。已改为直接单选和真实菜单操作，待 Luna 复跑。自写通用二进制规则，未复刻原版素材或工蜂特供。UnrealEngine 联动、取消引擎和手动覆盖优先级待核 |
| 选择 LFS 后创建 | 本项目安全约束 | Unix 上仅允许独占创建尚不存在的目标。先检查 git-lfs 版本，已有目录、软链或同名文件拒绝写入。使用隔离环境、空 Git 模板和 `git-lfs install --local`，不强制覆盖钩子。失败保留已开始初始化的目录并提示 | `TestProfessionalLFSMissingLeavesNoTarget`、`TestProfessionalLFSExclusiveTargetAndConflict`、`TestProfessionalLFSRuleWriteAndRollback`、`TestProfessionalLFSLocalInstall` | 本轮命令环境未找到 git-lfs。真实安装测试缺工具时跳过，需在有工具的环境核对仓库过滤器、pre-push 和全局配置。已有目录原位初始化请将 LFS 设为无 |
| TMR | 可见入口 | 源码。禁用并说明限制 | 未见逐项断言 | 未接入 TMR 后端 |
| 取消、创建仓库 | 创建本地仓库 | 源码。校验路径，防止覆盖和软链写入，保留已开始初始化的文件 | `TestProfessionalNewRepositoryCancelDoesNotCreateFiles`、`TestProfessionalInitialFilesRejectSymlinksAndRollbackFailure` | 实机目录权限、已有仓库和失败回滚待核 |
| 恢复、时间、最近、Default | 左右两列，默认收起 | 源码。左侧选择来源，右侧展开勾选 | `TestProfessionalRestoreGroupsKeepSelectionAcrossLateLoad` | 只有当前保存会话，历史时间线待补 |
| ×、取消、确定 | 取消或确认，仅重开所选记录 | 源码。空选禁用，关闭使旧读取失效，确认仅按 Git 仓库打开，不改写历史 | `TestProfessionalRestoreCancelDiscardsPendingLoadAndSelection`、`TestProfessionalRestoreOpensOnlySelectedLocations` | 多仓与失效路径待核 |
