# 首页、新标签与仓库管理验收表

参考 [UGit 5.56.0 Community 历史实测](ugitgo-parity-CN.md) 第 01、02、07 节及 GitHub 专项。表中「历史」仅指文档记录，「图」是改动前的 ugitgo 静态截图，「源码」是当前实现。测试列列出自动化入口，**本轮未编译、未跑测试、未操作实机**。无独立证据的操作标为待核。

截图取自本地布局回归记录。在 `after` 与 `followup` 中，`review-compact-{home,open,clone,clone-hosted,clone-github}.png` 和 `review-repository-open-path.png` 六对文件逐一相同。另看了 `after/parity-shell-zh-dark-{home,repositories}.png`。截图不能证明点击行为。

## 新标签与首页

| 可见入口 | 参考行为（历史） | 项目行为及证据 | 目标测试 | 明确缺口或待实机 |
|---|---|---|---|---|
| 顶栏文件夹、＋、标签、× | 独立首页，保留标签条，隐藏仓库工具栏和侧轨 | 图、源码。＋与文件夹进入首页，已有首页则复用，重复打开切回原仓库 | `TestShellPlusOpensThePickerAndClaimsAnOpenRepository`、`TestShellTabCloseControlClosesThePage` | 多次＋、溢出和 ⌘T 实际分派待核，外壳不在改动范围 |
| 克隆仓库、打开仓库、新建仓库、恢复、设置 | 左列从 (50,95) 起，180×36，步长 56 | 图、源码。前三项进管理页，恢复弹窗，设置独立入口 | `TestProfessionalHomeThreeColumnsAt1024AndResponsiveWidths`、`TestProfessionalHomeCompactEntriesAndRecentViews` | 设置标签返回与焦点待核 |
| 搜索 ⌘K、最近、收藏、全部、更多 | 500×36 搜索框，蓝色下划线，首屏十条，更多进管理页 | 图、源码。**本轮补齐** 10×31 高列表及超过十条时的更多。保留滚动、过滤和收藏范围 | `TestProfessionalHomeMoreKeepsFilteredFavorites`（新增）、`TestProfessionalHomeRecentTabsFitFontAndColumnBoundaries` | 图仅一条。最近与全部共用历史来源，全部的更多进管理页最近。待核原版排序及大字体 |
| 仓库行、图钉、工作树、编辑器、… | 单击选择，双击打开，可键盘确认 | 图、源码。上下键移动，回车打开。可置顶、选工作树、进编辑器或打开菜单 | `TestProfessionalHomeRecentClickSelectsAndDoubleClickOrEnterOpens` | 行内扩展按钮、右键和跨首屏键盘操作待核 |
| 资源、学习 Git、反馈、更多工具 | 右侧资源和反馈 | 图、源码。使用本项目链接，菜单保留工作台、安全日志、SSH/容器、托管、更新说明、请求箱、快捷键、主题、隐藏最近、仓库管理和经典首页 | `TestProfessionalHomeCompactEntriesAndRecentViews` | 仅部分菜单有断言，外链未访问 |
| 定时任务、表格比较 | 左列底部两个入口 | 图、源码。主窗口打开对应工具标签 | `TestParityScheduleHomeAndShortcutEntry`、`TestParityTableCompareHomeButtonAndFallback` | 本表仅验入口，实际调度及文件读写待核 |

## 仓库管理与打开

| 可见入口 | 参考行为（历史） | 项目行为及证据 | 目标测试 | 明确缺口或待实机 |
|---|---|---|---|---|
| ×、克隆、打开、添加 | 标题高 50，两级导航，关闭回首页 | 图、源码。× 或 Esc 关闭，分隔线约 x140/292，正文 x312，采用后续克隆实测位置 | `TestProfessionalManagerSidebarTabOrderBothDirections`、`TestProfessionalManagerCompactColumnsAndCloneForm` | 早期记录为双 140 列，项目第二列 152。系统焦点待核 |
| 最近、收藏、分组、过滤框、组标题 | 名称与路径分行，约 60 高，分组可收折 | 图、源码。过滤、收藏、按类型和自定义分组，收折后同步选择 | `TestProfessionalGroupCollapseAndSelection` | 组内键盘移动和取消过滤待核 |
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
| URL (Git)、⌘⇧O、地址下拉、路径、选择、确定、高级选项 | 先聚焦 URL，去掉 .git 补目录，清空还原父目录 | 图、源码。可选账号和目录，空值禁用，保留分支、子模块等高级选项 | `TestProfessionalCloneShortcutFromNewTab`、`TestProfessionalCloneURLDerivesDestinationAndPreservesEditedParent` | 历史验过公开克隆。当前进度、取消与重开待核 |
| URL (SVN)、打开 URL (Git) | 有 SVN 入口 | 源码。说明限制，输入与执行禁用，可切回 Git | `TestProfessionalClonePlatformFreshURLAndHostedAdd` 仅查入口 | 无 SVN 后端 |

## 新增与恢复

| 可见入口 | 参考行为（历史） | 项目行为及证据 | 目标测试 | 明确缺口或待实机 |
|---|---|---|---|---|
| 添加 → 仓库、名称、选择分组、Git Ignore、本地路径、初始化 README、在所选路径初始化 | 常规新仓字段及初始化选项 | 源码。名称作别名，忽略模板可选 Go、Node、Python、macOS 或无，未初始化可打开普通目录 | `TestProfessionalNewRepositorySavesGroupAndSelectedReadme`、`TestProfessionalNewFolderWithoutGitOpensAsPlainWorkspace` | 无新增页截图，模板组合与滚动待核 |
| 描述、游戏引擎、LFS、许可证、TMR | 可见字段或入口 | 源码。禁用并说明限制 | 未见逐项断言 | 对应创建能力缺失 |
| 取消、创建仓库 | 创建本地仓库 | 源码。校验路径，防止覆盖和软链写入，保留已开始初始化的文件 | `TestProfessionalNewRepositoryCancelDoesNotCreateFiles`、`TestProfessionalInitialFilesRejectSymlinksAndRollbackFailure` | 实机目录权限、已有仓库和失败回滚待核 |
| 恢复、上次打开、最近、展开/收起、勾选 | 两组列表及展开按钮 | 源码。**本轮补齐** 独立收折，默认展开，收起保留勾选并显示已选数量。异步加载不重置收折 | `TestProfessionalRestoreGroupsKeepSelectionAcrossLateLoad`（新增） | 原版默认展开状态和折叠后选中提示待核 |
| ×、取消、恢复所选 | 取消或确认，仅重开所选记录 | 源码。空选禁用，关闭使旧读取失效，确认仅按 Git 仓库打开，不改写历史 | `TestProfessionalRestoreCancelDiscardsPendingLoadAndSelection`、`TestProfessionalRestoreOpensOnlySelectedLocations` | 确认文案为恢复，多仓和失效路径待核 |
