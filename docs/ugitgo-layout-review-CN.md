# ugitgo 窗口布局复查

本轮以 v0.1.9（`bd0d87e4`）为基线，保留直角轮廓、蓝色选中态和原有高级入口。参照本机 UGit 5.56.0 Community 中文深色界面。重点检查横向空间不足、窗口高度不足、长文本和连续缩放，不改变用户选择的分屏比例、提交选项或 Git 操作。

## 回归时要看什么

| 区域 | 复查重点 |
| --- | --- |
| 主框架 | 中文紧凑窗口保留三个页面的图标、变更计数和拉取菜单。分支按钮按名称伸缩，长分支与连接名不挤走右侧操作。路径框上下留边，底栏的编辑器按钮不高于状态条内沿。 |
| 首页和仓库管理 | 主操作与资源链接分层，计数紧跟结果。短窗下七个入口可见。打开、新建、克隆保持输入框和选择按钮的右边线一致，长路径、分支名不挤掉操作按钮。 |
| 文件和分支 | 目录树标题与路径栏共用水平中心线，状态点与文件图标分开。列表状态列和预览按钮保留间距。分支、标签及子模块支持长名称和窄抽屉。 |
| 变更和储藏 | 工具栏可换行，短窗压缩提交区，工作区和暂存区均留出一行。提交草稿在窗口缩放前后保留。普通和短窗的消息框到主按钮间距分别为 6 和 4 像素。储藏时间与父提交在窄抽屉中左对齐。 |
| 历史和比较 | 短窗口的提交说明独立滚动，文件工具和列表仍可操作。比较窗口的两个引用框等宽，交换按钮两侧各留 8 像素。无匹配提示留在下拉层。 |
| 多语言和搜索 | 搜索框扣除放大镜和清除按钮占用的宽度，根据当前字体选择能完整显示的提示语。缩小时保留完整控件名称，历史筛选用法仍可悬停查看。设置导航的长标题优先使用有明确含义的短名称。 |
| 设置和工具 | 核对 8 个设置分类、13 个高级子页、搜索与快捷键。新建定时任务固定保存和取消区域，表格比较两侧输入框等宽。 |
| 弹窗、编辑器和终端 | 确认框和仓库表单统一标题与左右内边距。终端分屏窄到放不下三个按钮时收进更多菜单，极窄时从窗格标题的上下文菜单操作。 |

## 本轮验收结果

在相同测试条件下为基线版和修复版各导出 413 张图。主窗口的 38 个页面状态各测 5 种尺寸，另有 223 个主题、弹窗、面板及交互状态样本。部分入口共享默认视图。另查了 5 张 GitHub 克隆和工作区专项截图。对照图比较的是 ugitgo 的两个版本。

| 窗口和位置 | 调整前 | 调整后 |
| --- | --- | --- |
| 720×480 变更页 | 未暂存和已暂存列表的首行各只露出 4 像素 | 各能完整显示 26 像素高的首行，后续内容可滚动 |
| 720×480 和 820×600 差异页 | 文件标签只显示 46.7 像素宽 | 完整显示 106.5 像素宽的标签 |
| 720×480 首页 | 表格比较入口只有 27 像素高度可见 | 完整显示 36 像素高的按钮 |
| 720×480 新建定时任务 | 保存和取消在首屏外 | 两个按钮固定在底部，各为 64×30 像素 |
| 1040×700 英文界面 | 历史搜索提示截在单词中间，两个侧栏标题过早省略 | 搜索显示完整的 Search commits，设置和克隆侧栏分别显示 Shortcuts 和 Hosting，完整名称保留在辅助功能树中 |

修复版的 418 个样本共记录 18,723 个可见控件实例。按可见边界和原始边界核对，没有检出超过 1.1 像素的横向裁切或同级控件局部交叠。101 处包含关系为消息框内的展开按钮和预设行内的移除按钮。67 处纵向裁切位于可滚动列表或表单的视窗边缘，短窗中仍会看到下一行的一部分。几何检查不判断字形内部的截断，因此另做字体宽度测试和实机抽查。

- 布局主体改完后，应用包全量测试通过 4,778 项，跳过 74 项，失败 0 项。可选截图另行开启。
- 补齐搜索和侧栏文字处理后，界面专项通过 942 项，跳过 5 项，失败 0 项。跳过项涉及两个旧键盘用例需要的页面位置、两个真实语言服务环境以及 Git LFS。搜索框在英语、简繁中文、日语、韩语、西班牙语和法语下复测。翻译包测试与 MyGo 静态检查通过。
- 最后仅修正截图测试的重绘及弹窗校验，两个版本各通过 172 项截图测试。以上各轮包含重叠用例，均按 Go 的测试和子测试事件计数。
- macOS arm64 测试副本使用独立配置和示例仓库。实机抽查了工作区、变更、历史、分支、标签、子模块、设置与快捷键、仓库管理、托管服务、URL 克隆、定时任务和表格比较。本轮未登录企业服务或执行远端写入。

## 复现

在项目目录运行下面的可选截图测试。样本使用隔离仓库，截图可能包含系统路径，输出目录应留在本地。

```sh
out=$(mktemp -d)
GOWORK=off CGO_ENABLED=0 UGITGO_LAYOUT_SHOTS="$out/grid" MYGO_SHOTS="$out/more" \
  go test -count=1 -timeout=30m ./internal/app \
  -run '^(Test.*(Screenshot|ScreenShot).*|TestProfessionalLayoutReview)$'

# 额外的 GitHub 克隆与工作区样本
GOWORK=off CGO_ENABLED=0 UGITGO_LAYOUT_SHOTS="$out/grid" MYGO_SHOTS="$out/more" \
  go test -count=1 ./internal/app \
  -run '^(TestProfessionalGitHubCheckoutScreens|TestParityWorkspaceLayoutMatchesUGitGeometry)$'
```

`TestProfessionalLayoutReview` 在同一个窗口内依次切换 1040×700、720×480、820×600、1280×800、1440×900。每个状态导出原始 PNG 和同名 JSON。JSON 的 `Full` 是控件原始边界，`Visible` 是实际可见区域。通过控件几何用例检查中心线、列间距、工具按钮和可点击区域。多语言、长分支、字体放大和单独的比较窗口另有专项用例。

截图前主动重绘并等待布局稳定。活动中心和恢复记录还要校验弹窗可见，避免把背景页误当作弹窗。可用相同的测试代码分别渲染基准版和修复版，再按文件名核对。

检查时区分三类现象。固定操作被遮挡需要修复，滚动容器边缘的部分行需要验证可滚入视窗，输入框内的展开按钮和预设行内的移除按钮允许嵌套。截图记录不等于实机逐个点击，也不能用于推断企业账号或远端认证的行为。

## 2026-12-29 按钮与间距复核

参考端为本机 UGit 5.56.0 Community，中文，窗口 1864 × 1050。工作区、变更和历史均使用无远端的本地示例仓库。下表记录全窗坐标，单位为逻辑像素。单页测试不含 45 高的原生标签栏，比较时加回该高度。窄窗优先保留可操作区域，长名称、用户设置的分隔条位置、字体和行高均需保留。

| 页面 | 参考尺寸与行为 | 自动检查 |
| --- | --- | --- |
| 首页 | 主按钮起点 (50, 95)，180 × 36，纵向步长 56。搜索框 (280, 95)，500 × 36。标签按文案宽度排列，间距 20。定时任务、表格比较分别位于 y=864、920 | TestProfessionalHomeReferenceDesktop、TestProfessionalLayoutReview |
| 仓库管理 | 主列和二级列的起点 x=20、161。常规导航 100 × 39，克隆来源 111 × 37。打开页从 x=302 开始，克隆页从 x=313 开始 | TestProfessionalManagerReferenceGeometry |
| Git URL | 远端和本地行分别在 y=126、186，高 28。选择按钮 58 × 28，确定按钮 120 × 25 | TestProfessionalManagerCloneReferenceGeometry |
| GitHub | 搜索 683 × 28，分支和路径 y=556、617，本地和远程按钮各 50 × 28，确认按钮在 y=713。控件测试使用模拟托管数据 | TestProfessionalGitHubDesktopReference、TestProfessionalGitHubLongRefAndToolGeometry |
| 新增仓库 | 名称 y=136，描述 y=192、高 100，路径 y=606，创建按钮 y=678。选择目录后，路径预览和初始化选项不能挤到固定按钮下方 | TestProfessionalManagerReferenceGeometry、TestProfessionalNewRepositoryFormDefaultsAndPicker |
| 主导航 | 中文宽窗中工作区、变更、历史按钮宽 90、98、90，高 46，间距 4。分支按钮宽 96。侧栏按钮 38 × 38，中心距 48 | TestProfessionalDesktopHeaderReference、TestProfessionalShellToolbarBalance |
| 工作区 | 网格和列表切换各 40 × 30，间距 8，右边距 20。列表行高 30，网格横向步距 100。列表与网格单击文件仅选中，目录树另有预览逻辑 | TestProfessionalWorkspaceWideNativeGeometry、TestProfessionalWorkspaceFileSingleClickOnlySelects |
| 变更 | 宽窗列表和树形切换各 50 × 25，默认文件行距 25。提交框两侧各留 10，提交按钮高 25，与输入框间距 10。jj 模式隐藏不适用的排序 | TestProfessionalChangesGroupPitch、TestProfessionalChangesSortButtonMatchesRepositoryMode、TestProfessionalReviewChangesSortAndLayout |
| 历史 | 765 宽的栏内，分支筛选 212 × 30、搜索 163 × 30，间距 8。详情中列表和树形按钮各 50 × 25，文件搜索高 27 | TestProfessionalHistoryReferenceToolbarGeometry、TestProfessionalHistoryReferenceFileControls |

布局检查覆盖 38 个页面状态，每个状态导出 720、820、1040、1280、1440、1864 六档宽度。统计中不把滚动容器边沿的部分行、输入框内嵌按钮或跨侧栏的相邻图标当成互相遮挡。截图与控件坐标保存在本机测试缓存，避免将路径写入版本库。

保留 ugitgo 的直角、编辑器、终端与高级操作入口。帮助、问题反馈和更新使用 ugitgo 自己的来源。控件尺寸通过只证明相应样本，未覆盖所有系统对话框、企业服务、真实远程写入或每个按钮的执行结果。

### 本轮实测结果

- 228 张页面截图共记录 11,575 条控件边界，包含同一控件在不同窗口下的重复记录。未发现水平裁切及同级控件局部交叉。另有 48 处内嵌按钮、32 处滚动区边缘行和 1 处跨栏中心线差异，不能据此推断每个控件都通过人工验收。
- 首次应用与翻译两包测试有 10 项失败，修复后按失败项和受影响的页面复测。最后一轮定向回归与单项复测按用例去重后为 579 通过，2 跳过。独立历史截图未设置 MYGO_SHOTS，Git LFS 本地安装缺少 git-lfs。MyGo vet 与 git diff --check 通过。没有对最终工作树重跑全仓测试。
- macOS arm64 隔离测试只使用临时密钥和本地更新源。QA 旧宿主调用正式的 setupUpdater，应用就绪后约 10 秒自动读取清单，下载并验签，触发 OnInstalled。此时仍运行 0.1.9，测试宿主正常退出后版本为 0.1.10。另一次损坏包测试拒绝安装，原版本保持 0.1.9。未使用正式更新私钥、线上更新源或正式公证包。测试版本号不表示已发布。

## 2026-12-29 标签四边、控件和工具页复查

此节针对 v0.1.11 之后的开发改动。参考端为本机 UGit 5.56.0 Community，简体中文。用相同的仓库名称比较标签，按逻辑像素记录。测量时分开看文字实际着色范围、按钮命中区域和相邻控件间距，保留 ugitgo 直角外观。

| 标签状态 | 本机 UGit | ugitgo 开发版 |
|---|---|---|
| 普通仓库 | 顶边 y=9，高 36，短名最小宽 120，标题起点距左约 15 | 同高，按渲染字体度量名称。模拟 macOS 左侧留位时首标签 x=103，给更宽的系统窗口按钮留足空间 |
| abc、研发仓库、InteractionDemo | 宽度依次为 120、120、139 | 自动测得 120、120、139 |
| example-with-an-extra-long-repository-title-for-layout-checks | 约 402 | 自动测得 401。不设 220 像素上限，单个标题比整个可滚动区域还宽时才截断 |
| 文字四边 | 左边约 15，上下约 12，右侧预留关闭按钮 | 着色范围按上、右、下、左记录。abc 为 13、85、14、15，InteractionDemo 为 13、31、14、16，研发仓库未选中时为 13、59、13、16，长名称为 13、31、12、15。短标题的额外宽度留在右边 |
| 关闭、固定及加号 | 关闭按钮中心距右 20。固定留在原位。加号中心距最后标签右侧约 31，溢出时约 17 | 关闭按钮 20 × 20，隐藏时预留位置。固定隐藏关闭按钮并保留名称，最小宽 40。切换、滚动、同名仓库路径提示与固定独立测试，经典布局保留原来的置顶方式 |

### 按页面验收

| 页面 | 本轮核对的项目 | 关键回归用例 |
|---|---|---|
| 标签栏 | 文字前景四边、关闭热区、选中不挪位、键盘选择和滚动 | TestProfessionalTabGeometry、TestProfessionalTabFirstFrameKeepsNamesVisible、TestProfessionalTabPinInPlace、TestProfessionalTabOverflowFollowsSelection |
| 首页和仓库管理 | 1024 × 660 搜索框从 (280, 95) 开始，宽约 308，高 36。资源链接步距 28。仓库管理普通按钮 100 × 39、克隆来源 111 × 37，紧凑窗纵向步距 45、43。保留高度 60 的仓库行和原有更多操作 | TestProfessionalHomeReferenceAt1024、TestProfessionalManagerCompactColumnsAndCloneForm |
| 主导航和工作区 | 1024 宽中文仓库名左对齐。工作区、变更、历史按钮宽 40、58、40，高 28。保留拉取选项和计数。目录树标题高 30，搜索左距 5、高 25，行距 24，每级缩进 16 | TestProfessionalShellToolbarBalance、TestProfessionalWorkspaceDirectoryReference |
| 变更和历史 | 变更文件栏默认保留 350 宽。列表和树形共用两枚 50 × 25 按钮。搜索展开保持输入焦点。历史详情标题高 44，消息框左右各留 10，文件搜索高 27。矮窗优先留出完整文件行和展开按钮 | TestProfessionalChangesCenteredFileModesAndSearch、TestProfessionalHistoryShortPaneKeepsFileToolsAndScrollsMessage |
| 设置 | 账户左栏按钮 150 × 36，步距 43。平台选择栏最大 500 × 28，添加按钮 50 × 28，间距 10。更换平台后仅打开当前平台的添加草稿 | TestProfessionalSettingsAccountEmptyActionsReferenceGeometry、TestProfessionalSettingsAccountSelectorAddsSelectedHost |
| 定时任务 | 参考左上创建按钮、标签下划线、等高表头和居中空状态。新建页标题高 50，表单左右留 40，保存和取消间距 10。保留本地执行权限提示、固定操作区及不支持选项的禁用状态 | TestProfessionalScheduleReferenceListAndForm、TestProfessionalScheduleFormPinnedFooter |
| 表格比较 | 顶部按差异设置、源文件、交换、目标文件、刷新排列。两边输入等宽，最大宽度 300。UGit 在 1024 宽时标题会挤成多行，ugitgo 将路径移到第二行，保留返回和导出 | TestProfessionalTableComparePathPairsAndDisclosure、TestProfessionalTableCompareToolbarSwapsPaths |

### 截图、键盘和原生窗口验收

- 从 v0.1.11 发布提交 `6ae56370` 另开开发快照。主窗口在 720 × 480、820 × 600、1040 × 700、1280 × 800、1440 × 900 和 1864 × 1050 六种尺寸下各检查 38 个场景。对照页的两组图片都由 ugitgo 的测试仓库生成。本机 UGit 用于人工参照和尺寸取样。
- 228 张主窗口截图共记录 12,293 条控件边界，含不同尺寸的重复记录。可见区域未检出水平裁切及同级控件局部相交。另有 48 处内嵌按钮和 53 处滚动边缘。720 宽文件预览中左侧导航与右侧差异工具栏的中心线相差 2 像素，分属两组独立操作。
- 444 张独立测试截图覆盖了 GitHub 克隆、弹窗、菜单、主题、文件差异、编辑器、终端等状态，也包含经典布局。17,821 条控件边界中未检出同级控件局部相交。1 处水平裁切来自横向滚动后左侧露出的部分标签。另有 90 处内嵌和 63 处纵向边界记录。边界检测无法说明所有文字的光学居中或所有操作都与 UGit 一致。
- 完整回归中发现变更页搜索框展开会把右侧操作隔开。现在 Tab 先进入整行操作，左右键沿行移动，之后 Tab 进入搜索。分别验证列表、树形的选中状态，补齐提交标题栏和变更分区的六种语言辅助说明。修复后应用包 4,990 项、翻译包 14 项通过，零失败，56 项跳过。跳过项包括外部语言服务器、WSL、Jujutsu、Git LFS 和需要真实远端的场景。
- 在隔离的 macOS arm64 开发窗口打开四个示例仓库，窗口为 1040 × 700，系统保留区域使第一个标签从约 x=106 开始。实测切换、固定和取消固定中文仓库，核对了变更页平铺和目录模式、输入检索、清空后用 Tab 移出、历史页标题及工具栏。四个仓库的 HEAD、索引清单和工作区状态与测试前相同。
- 实机连续打开四个仓库时，移动中的选中背景曾遮住前一个名称。开启动画的首帧用例在原代码复现了底色仍落在旧标签的问题。专业布局改为由选中标签直接绘制底色，经典布局保留动画。修改后 77 项定向测试通过，1 项因首页旧标题不在屏幕内跳过，MyGo vet 通过。重新生成了 228 张主窗口图和 3 张专项图，其他 441 张专项图沿用前一步完整回归。最后一次首帧修改未重跑全仓测试。
- 再次冷启动相同的四仓库组合，四个名称同时可读，长标题和选中底色同步。连续切换后点击中文标签关闭区，只有对应页面关闭。随后用加号新建页，打开仓库管理，检查 URL 表单、分支选项、稀疏检出、子模块和托管服务入口。测试仓库的 HEAD、索引清单和工作区状态保持不变。
- 范围限本机可用的页面。定时分支锁、自动储藏后更新和强制更新依旧禁用。企业账号专属页面、系统授权对话框以及真实远端写入没有纳入本轮逐项验收。

## v0.1.15 后的仓库顶栏复查

本机 UGit 5.56.0 中文版分别打开短分支 `main` 和长分支 `feat/professional-workflow`。约 1865 宽时，分支按钮从约 96 增至约 242，后续同步操作随之右移。约 1024 宽时，导航与同步操作改为图标，分支按钮仍约 239 宽，保留下拉箭头，长名称末尾略有省略。两次取样均按窗口坐标估算，未测出 UGit 的精确切换阈值。

ugitgo 的专业布局按实际字体测量分支名。中文窗口宽 700 至 1079 时收起导航和同步操作的文字，右侧工具收入「更多操作」。宽度足够时显示完整名称，即使参考窗口在相同宽度已经省略。空间不足时保留下拉箭头和完整名称提示。

- `TestProfessionalHeaderBranchUsesSpareWidth` 从 1867 缩至 720 后再放大并切回短分支。设置 `UGITGO_HEADER_SHOTS` 为已有目录可保存各宽度截图。
- `TestProfessionalDesktopHeaderReference` 和 `TestProfessionalCompactChineseReference` 核对短分支的按钮尺寸和位置。`TestProfessionalShellToolbarBalance` 覆盖超长名称、远端有无、中英文和临界宽度。

## 2026-12-30 字体、行高和分支选择器

参考本机 UGit 5.56.0 Community 中文界面，使用 InteractionDemo 示例仓库。坐标按窗口左上角计算，单位为逻辑像素。下表的桌面尺寸取自 1864 × 1050 窗口，文字尺寸按默认设置记录。原生截图用于人工核对，自动化截图由 ugitgo 自己的测试仓库生成。

| 区域 | 本轮核对结果 | 复查方法 |
| --- | --- | --- |
| 字体 | 新配置的客户端使用 Inter，编辑器使用 JetBrains Mono。保留已保存的 System、自选字体和单独的差异字体。中文由平台回退，字号相同也可能产生不同的字形边界。 | 在设置的外观页点选字体，再进入文字与字体页查看独立选项。用 TestProfessionalBundledFontsRespectSavedSettings 检查实际注册和旧配置读取。 |
| 仓库顶栏 | 工作区、变更、历史从 x=308、402、504 开始，宽 90、98、90，高 46，间距 4。主要文字为 14/20，计数为 12/18，仓库和分支的上行说明为 12/16。状态栏高 24。 | TestProfessionalHeaderBranchUsesSpareWidth 覆盖长分支，TestProfessionalLayoutReview 使用短分支。 |
| 工作区 | 列表表头和文件行高 30，单元格内边距 12。首个网格图标中心约为 (120,186)，名称中心约为 y=230，横向步距 100。打开目录树后内容起点右移 200。 | TestProfessionalWorkspaceWideNativeGeometry 检查表头、图标和文字像素。保留路径输入框、刷新及编辑器入口，点击“路径”仍能切换目录树。 |
| 变更 | 分组标题和文件行高 25，储藏入口高 30，左内边距 10，图标与文字间距 5。 | TestProfessionalChangesGroupPitch 和 TestProfessionalChangesStashEntrySpacing 从实际绘制像素检查首字位置。 |
| 分支选择器 | 宽屏面板在分支按钮下方居中，宽 666，顶部 y=104，距状态栏 5。搜索框与合并按钮高 25，分支行高 30。搜索、排序、创建、刷新、筛选、齿轮按从左至右排列。双击偏好放在齿轮内。 | TestProfessionalBranchSwitchWideTypography、TestProfessionalBranchSwitchToolActions 和 TestProfessionalBranchSwitchCompactStableFilterLayout。面板宽度取自本机当前值，未复刻 UGit 的拖动调宽。窄窗按项目现有的 360 宽布局处理。 |
| 历史 | 默认提交行高 25。详情标题 12，正文和日期 11，作者 14，头像 36。日期放在作者下方，详情各块纵向间隔 5。 | TestProfessionalHistoryAuthorDateGeometry、TestProfessionalHistoryDetailCentersWrappedActionGroups 及短窗滚动测试。 |
| 仓库管理 | 仓库路径小字为 11。URL、目标路径、确认按钮的上边缘分别保留在 y=126、186、234。 | TestProfessionalManagerCloneReferenceGeometry 和中英文 TestProfessionalCloneURLFormSpacing。 |

字体来自 Google Fonts 的 [Inter](https://github.com/google/fonts/tree/main/ofl/inter) 和 [JetBrains Mono](https://github.com/google/fonts/tree/main/ofl/jetbrainsmono)，对应 Git blob 为 `047c92f6e2212473dc436020afed689527076d44` 和 `aa310be8b717fe3774f9444dd89d5f4101cc6d10`。字体随应用进程加载，无需安装系统字体。macOS 开发包的 `Contents/Resources/licenses` 包含两份 OFL 许可。

### 验收证据与边界

- 以 v0.1.16 的 `380790c4` 为起点。全仓 `go test ./...` 通过 6,925 项，跳过 150 项。最后调整历史详情的上下间距、作者日期排列和分支面板后，增量测试通过 141 项，两轮 MyGo vet 均通过。数量按含测试名的 JSON 事件统计，排除包级记录。
- 最终快照用 38 个场景、6 种窗口尺寸重新生成 228 张图，共 12,607 条控件边界记录。按 1.1 逻辑像素阈值检查，未检出横向裁切或同级控件局部相交。48 处包含关系为内嵌按钮。47 处纵向裁切位于滚动视口边缘。720 × 480 的历史工具栏第二排原先被截去 3 像素，调整后按钮完整可见。该尺寸下文件预览页的侧栏与差异工具栏属于独立区域，两组按钮中心相差 2 像素。
- 全仓测试另生成 447 张专项截图和 7 张长分支截图。专项检查中横向滚动的标签栏左端有一个部分露出的标签。没有检出同级控件局部交叠。滚动区边缘可能显示半行，几何检查也不能判断每个字形的视觉重心。
- 使用隔离配置的 macOS arm64 开发包复核工作区、分支筛选、双击偏好入口和历史详情。在 1040 × 700 下，顶栏完整显示 `feat/professional-workflow`，点击“路径”可以收起目录树，作者与日期左边缘对齐。未对受限账号页面做原生验收。
