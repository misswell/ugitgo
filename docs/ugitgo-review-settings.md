# 设置、工具和扩展验收表

参考列只取 [UGit 5.56.0 Community 历史实测](ugitgo-parity-CN.md) 第 06 至 08 节及 GitHub 克隆专项。「未记录」表示没有该按钮的原版操作证据。项目列为当前源码静态核查。标「图」处另有 ugitgo 既有截图，不能据此认定原版一致。自动化列是 internal/app 中可定位的测试名，含相关子能力测试，原生复验结果见[总表](ugitgo-review-CN.md)。

截图来自 ugitgo-align.B5vFmP9U 的 after 和 followup。两组 review-settings-account、review-settings-advanced、review-scheduled-tasks、review-scheduled-task-new、review-table-compare 同名文件的摘要分别相同。模板采用 followup 的 review-settings-templates。日志采用 after 的 command-log-wide-dark 和 command-log-narrow-light。截图早于本轮修改。

## v0.1.9 本轮交接

- 本轮依据本机 UGit 5.56.0 Community 实测更正外观和表格行为。
- 「浅色-白色背景 默认」「浅色-浅灰背景 护眼模式」「深色」分别选用 GitHub Light（#ffffff）、Grok Light（#eeeeee）和 UGit Dark。颜色取自项目色板，未对原版取色。「默认」是原版标签，安装默认值与已有主题不变。跟随系统和自定义仍在完整主题选择器中。
- 客户端字体和编辑器字体标题进入对应字体页，点 Inter 只写界面字体，点 JetBrains Mono 只写编辑器字体。无字体下载，未安装时实际回退待验。独立差异字体、手工配色、快捷键默认值和调度权限均保留。
- 表格追加实测为两条有效 CSV 路径自动比较，上一单元格、下一单元格、详情、切换文件与差异视图、手动比较、差异设置可见。项目沿用 CSV、TSV、XLSX 引擎。400 毫秒去抖、按差异前后定位、首尾禁用、详情在页内展开和并排文件视图均为项目实现，原版时长、边界及详情布局待确认。
- 待实机从专业设置的「外观」及「高级 → 外观」分别进入。先选自定义主题，再打开设置，确认不会自动套用预设。手动选择预设后重启，检查直角、强调色和已保存主题。分别进入两类字体并切换差异页。
- 待实机在快捷键页输入关键词，再按键查找、Esc 返回并切换分类。分别核对录入、取消和 ⌘T。编辑模板和合并工具时将窗口从 1024 缩到 820、680 再恢复，检查原草稿仍在且未自动保存。切换分类或仓库后的草稿保留另验。
- 待实机用隔离目录核对定时任务和表格比较的原生选择、取消、手工改路径与窗口关闭。长表比较中取消应保留输入，重试后旧结果不能覆盖新结果。用独立副本核对导出成功和失败提示，不启用危险调度策略。

## 设置一级和二级

| 页面与可见入口 | 原版历史实测 | ugitgo 静态对应 | 自动化定位 | 明确缺口及待验 |
|---|---|---|---|---|
| 首页设置、⌘,、完成、×、Esc | 独立标签，八个一级分类 | 图。专业布局复用设置标签，保存来源仓库，经典布局仍为浮层 | TestParitySettingsSingleTabContextAndMemory、TestParitySettingsClassicLayoutKeepsOverlay | 多仓切换、子弹窗关闭顺序和返回焦点 |
| 分类、搜索、已修改、恢复默认 | 左栏 190，按钮 150×37，步长 44，正文起点 211、65，最大宽 960 | 图。普通宽屏按上述值，账户双栏另用 150×36、步长 43，搜索起点 400、59。重置需确认 | TestParitySettingsLayoutAndAdvancedReachability、TestProfessionalSettingsAccountWideSpacingAndAddRow、TestSettingsChangedFilterListsOnlyWhatDiffers、TestSettingsResetAsksForConfirmationBeforeChangingAnything | 账户专用几何须单独量原版。已修改列表是否覆盖全部专业项待核 |
| 搜索结果 → 账户、工具、模板、格式、快捷键 | 未记录具体滚动位置 | 定位到标题、编辑框或无仓库提示，格式检查定位到格式分组，工具定位到首张表 | TestProfessionalSettingsSearchRevealsSpecialPages、TestProfessionalSettingsNavigationAndSearchInteraction | 短窗、中文输入法、无仓库提示及同页再次搜索 |
| 账户 → 提供方、＋、齿轮、添加或隐藏 GitHub、添加主机 | 依提供方展示。添加 Github 后克隆页显示 github.com，登录可取消 | 图。GitHub、GitLab、Bitbucket 和保存的域名。平台显隐与主机编辑分开 | TestProfessionalSettingsAccountAddGitHubFeedsCloneWithoutRebinding、TestProfessionalSettingsAccountAddOpensRealEditor、TestProfessionalGitHubLoginConfirmCancelRetryAndSuccess | 工蜂后端缺失，首次授权及多账号切换待验 |
| 账户 → 导入、编辑、保存、取消、使用配置、删除 | 详细绑定规则未记录 | 主机配置与当前仓库绑定分开，已绑定项重复使用不解绑，删除有确认 | TestProfessionalSettingsAccountEditUsesSavedProfile、TestProfessionalSettingsAccountSwitchUsesRepositoryBinding、TestProfessionalSettingsAccountUseAlreadyBoundDoesNotUnbind、TestProfessionalSettingsAccountDeleteCanBeCanceled | 导入、凭据存取和跨主机误绑定实机复核 |
| Git → Git 身份 → 添加、编辑、删除、规则、保存、取消 | 姓名、邮箱 | 可按目录或服务器匹配，保存会影响用户 Git 配置 | TestAnIdentityIsAddedReviewedAndUsed | 用隔离配置核对默认身份及仓库覆盖 |
| Git / 高级 → 钩子 → 开关、添加、导入、重置、测试 | 仓库钩子表含类型、状态、范围、优先级、结果、规则、白名单和描述 | 管理钩子列表、导入校验、测试和记录 | TestHooksSettingsPageManagesTheList、TestHooksImportExportAndCommandValidation、TestHookTestRunsOneHookAndIsRecorded | 未确认仓库表全列或作用域等价 |
| Git / 高级 → 行为 | 高级有确认、换行符、冲突选项 | 差异排列、分块按钮、推送前检查、换行符显示、保护记录、后台获取间隔和清理失效引用 | TestBehaviorSettingsChooseTheSafetyJournalLevel、TestProfessionalSettingsNavigationAndSearchInteraction | 后台获取不等于仓库自动更新。分叉、脏树与取消待验 |
| SSH 密钥 / 高级 → SSH 配置 → 添加、编辑、删除、测试连接、保存、取消、× | 密钥管理 | 主机、端口、用户名、Agent、私钥或密码、默认目录 | TestSettingsRailOpensSSHProfileForm、TestSSHProfileFormTakesEnter、TestSSHProfilePersistenceContainsNoSecrets | 连接配置无法证明具备原版密钥管理全流程 |
| 外观 / 高级 → 外观 → 语言、主题、定制、强调色、背景 | 追加实测白底默认、浅灰护眼、深色，语言列在高级 | 三项预设按实测顺序排列，保留跟随系统、主题目录、定制与语言入口，未点预设不会改写当前主题 | TestProfessionalSettingsAppearancePresetsPreserveManualTheme、TestProfessionalSettingsAppearanceShortcutTranslations、TestThemeCatalogAppliesMetricsAndFollowsSystem、TestThemeJSONValidatesPreviewsSavesAndDeletes、TestSettingsDoesNotFlashWhenTheLanguageChanges | 深浅色、切语言后的焦点与重启保持 |
| 外观 / 高级 → 布局与密度 → 经典布局、边缘、间距 | 未记录对应控件 | 经典布局开关、圆角、边框、阴影、面板间距 | TestClassicLayout、TestParitySettingsClassicLayoutKeepsOverlay | 切布局后高级入口与未保存内容 |
| 外观 / 高级 → 文字与字体 → 界面、代码、差异 | 追加实测客户端 Inter、编辑器 JetBrains Mono | 字体名独立应用，两类标题直达对应页，差异字体仍独立，代码和差异另有字重与行距 | TestProfessionalSettingsPresetBackgroundsAndFontScope、TestProfessionalSettingsFontShortcutsOpenIndependentGroups、TestSettingsSearchableFontsChooseIndependently、TestSettingsBufferTypographyControlsAreIndependent | 未装字体时的回退、放大后的截断及差异页独立性 |
| 提交模板 → 使用、个人、仓库、各自保存和取消 | 开关、仓库优先，仓库设置另有团队优先 | 图。默认关闭，仓库空值回退个人，草稿分开保存。缩放仅重建导航及页头 | TestProfessionalSettingsResizeKeepsUnsavedDrafts、TestProfessionalCommitTemplateResolutionAndPersistence、TestProfessionalRepositoryTemplateSaveAndCancelStayScoped | 本地仓库覆盖不能证明支持团队共享。切仓、改变窗口宽度时的草稿待验 |
| 提交模板 → 格式检查、正则、类型语言 | 未记录 | 图。按仓库提示，格式不符不阻止提交 | TestProfessionalSettingsPatternCancelKeepsRepositoryScope | 核对正则取消及多语言提交，不与模板混用 |
| 键盘快捷键 → 快捷键、文字过滤、按键查找、自定义、启停、恢复默认 | 关键词过滤、录入。⌘T 在设置和搜索中的描述不同 | 按键查找暂存关键词，退出恢复。批量操作保留在文字模式。编辑器录入优先，离页释放按键 | TestProfessionalSettingsKeySearchSuspendsKeyword、TestProfessionalSettingsEditorRecordingReleasesOnSearch、TestProfessionalSettingsLeavingKeySearchReleasesEscape、TestShortcutsCanBeSwitchedOffOneByOneAndInBulk、TestUGitShortcutDefaultsDoNotStealCustomBindings | 实按 ⌘T，复核冲突、恢复、编辑框及终端抢键 |
| 高级 → 编辑器及其他二级入口 | 另有 Shell、rebase、自动解锁、权限、冲突后提交、表格、双击切换、历史加载、LFS 并发 | 图。默认编辑器。复用外观三页、工作区、行为、编辑器、LSP、钩子、Git 身份、SSH 配置、命令、存储与缓存、更新 | TestParitySettingsLayoutAndAdvancedReachability | 该测试只检查页面集合。上述原版选项尚无逐项等价证据 |

## 工具和高级共用页面

| 页面与可见入口 | 原版历史实测 | ugitgo 静态对应 | 自动化定位 | 明确缺口及待验 |
|---|---|---|---|---|
| 工具 → 差异和合并工具 → 两表的添加、编辑、删除、选择程序、保存、取消 | 后缀、工具、路径、参数。仓库本地工具另有范围列 | 先合并、后差异，分表配置，缩放保留编辑草稿，验证程序和占位符，删除需确认 | TestProfessionalSettingsResizeKeepsUnsavedDrafts、TestProfessionalSettingsFileToolsNavigationAndCancel、TestFileToolRulesPersistAndSeparateModes、TestFileToolArgumentsRejectCommandsAndMissingFiles | 个人工具未覆盖仓库范围列。实际文件选择和程序替换待验 |
| 打开、运行确认、保存合并副本、丢弃 | 有外部工具入口，写回行为未记录 | 完整本地文本或三阶段冲突，执行前复查规则及选择，只传临时副本，丢弃有确认 | TestFileToolSelectionRequiresCompleteMatchingSnapshot、TestFileToolSnapshotsAndExclusiveMergeExport、TestFileToolRejectsScriptsCheckoutsAndReplacedProgram | 外部程序退出、取消和原索引不变 |
| 工作区 → 导航配置、显示、拖动、工具栏、终端位置、启动页 | 导航项可排序和开关，Gitflow 默认关，配置自身不可移除 | 仓库上层打开导航配置，可进工作区设置，至少保留一个分区 | TestParityShellChineseNavigationAndRailConfiguration、TestWorkspaceSectionDragReordersSidebar、TestSettingsChooseDefaultTerminalDockWithoutRelocatingExistingSessions | 目录树、分支、标签、子模块、搜索顺序和重启保持须对照 |
| 工作区 → Git LFS、容器、jj 路径 | 仓库 LFS 有并发、模板、下载排除、缓存天数和历史范围 | git-lfs 路径校验和缺失提示，另有 Docker、Podman、jj 路径 | TestRepositoryUsesGitLFS、TestSettingsSearchScrollsToTheChosenOption | 仅路径与检测相关，未确认仓库级五项、锁或清理行为 |
| 编辑器 → 内置、预设、＋、移除、排除目录、清空和恢复 | 可指定外部编辑器 | 图。内置及外部命令，排除依赖或自定目录，空白、换行、补全和自动保存 | TestSettingsPresetsFillTheEditorCommand、TestSettingsAddCustomEditorToExternalMenu、TestSettingsSearchExclusionsDefaultNormalizeAndPersistEmpty | 外部程序启动和空白策略的实际作用域 |
| LSP → 选择、添加自定义、测试、安装、移除 | 未记录 | 独立服务目录和配置，区分托管及外部服务 | TestCustomLanguageServerFormStacksOverSettings、TestGoLanguageServerSettingsPersistAndTestWithoutAShell、TestExternalCustomAndLegacySharedLanguageServersCannotRemoveDirectories | 真实服务及远端安装未验 |
| 命令 → 自定义命令、示例、快捷键 | 未记录 | 仓库命令列表，可编辑和运行 | TestCommandsSettingsPageListsAndEmptyState、TestCustomCommandExamplesAddOnce、TestCustomCommandWritesRealSessionLog | 命令入口不等于 Shell 首选项，真实执行未验 |
| 存储与缓存 → 管理仓库、刷新、清除、取消 | 未记录 | 搜索索引和头像缓存分项，清除需确认 | TestSettingsCachePageShowsBreakdownAndRefreshesAfterClear、TestCacheConfirmationCancelKeepsSettingsOpen | 与 LFS 缓存分开验收 |
| 更新 → 版本、状态、仓库、导出诊断 | 未记录 | 展示更新状态，导出本地诊断文件 | TestUpdateSettingsShowsStatus、TestDiagnosticsInSettings | 未检查线上更新或导出实际日志 |

## 定时任务与表格比较

| 页面与可见入口 | 原版历史实测 | ugitgo 静态对应 | 自动化定位 | 明确缺口及待验 |
|---|---|---|---|---|
| 首页、文件菜单、⌘I、返回、新建任务 | 独立标签，名称、地址、本地路径、触发时间、策略、状态、最后同步、操作 | 图。八列横向滚动，空列表有新建入口。本轮拓宽最后同步列，列头、状态和删除长名称可悬停查看 | TestParityScheduleHomeAndShortcutEntry、TestProfessionalScheduleColumnsAndRowAlignment | 原生菜单、窄窗横滚及返回焦点 |
| 新建 → 类型、名称、仓库、选目录、触发时间、策略、保存、取消 | 定时更新或锁分支，分号分隔，多种更新策略。原版只测取消 | 图。支持仅同步、受保护快进。锁分支、自动储藏和强制更新禁用并解释。保存默认停用，取消清空。错误滚入视口，修改草稿清旧提示，手改路径或取消后丢弃旧目录选择 | TestProfessionalScheduleFolderPickerExpiresOnEditAndCancel、TestProfessionalScheduleValidationFollowsDraft、TestParitySchedulePageScopeFormCancelDelete、TestParityScheduleTriggersAndPersistence | 原版保存及后台调度未知。实际目录选择、窄窗回车和取消待验 |
| 开始、停止、删除、确认删除、取消删除 | 仅见操作列 | 仅应用运行时显式启动，停止取消计时及执行，删除二次确认 | TestParityScheduleStartStopDeleteAndErrorRedaction、TestParityScheduleLocalBareRemoteSafety、TestProfessionalScheduleActionsFitLongPaths | 休眠唤醒、重启、脏树、分叉和受保护分支实机待验 |
| 表格比较 → 返回、差异设置、源和目标路径、两个选择文件、比较、取消比较 | 独立标签，缺一或两项均提示 | 图。差异设置现可收起，默认展开。表头、空行、首尾空白、大小写、未更改行、目标值优先和键列。窄窗上下排列，缺路径错误滚入视口。手改路径仅作废同侧选择，取消比较保留输入 | TestProfessionalTableCompareManualPathSupersedesPicker、TestProfessionalTableCompareCancelKeepsInputs、TestProfessionalTableCompareMissingPathsScrollIntoView、TestParityTableComparePageValidationAndReturn、TestProfessionalTableCompareOrderAndNarrowFields | 真实选择器取消、中文短窗、原版各选项语义 |
| A / B 粘贴、手动比较、取消 | 追加实测两条有效 CSV 路径粘贴后自动出结果 | 双本地路径通过格式检查后延迟启动，先核对两个普通文件。手动比较替代待执行计时器，编辑和离页使旧任务失效，取消后仅改选项不重启 | TestProfessionalTableCompareAutoDebounceCancelAndViews、TestProfessionalTableCompareRejectsNetworkAndLinks、TestParityTableCompareAsyncCancellationDropsStaleResult | 待验快速连续粘贴、计时中及读入中取消、离页和挂载盘识别 |
| 上一单元格、下一单元格、详情、切换到文件视图 / 差异视图 | 追加实测入口 | 表头、变化值和单侧非空单元格依次定位。详情显示 A/B 坐标及值，长值沿用 4096 字符预览。文件视图并排显示原始解析顺序，切换不重新读盘 | TestProfessionalTableCompareStepHeaderAndOneSided、TestProfessionalTableCompareAutoDebounceCancelAndViews、TestTableCompareLongCellsAndHeaders | 待验宽表横移、首尾、键列重排、窄窗和原版详情形态 |
| 结果、列头、导出副本 | 原版 CSV 已实测，合并未实测 | CSV、TSV、XLSX 首张表，比较前禁用导出，另存独立结果。导出成功或失败时滚动到提示 | TestParityTableComparePageRealFilesCompareExport、TestParityTableCompareXLSXWorkbook、TestParityTableCompareExportSafetyAndFormats、TestParityTableCompareInputLimits、TestParityTableCompareAsyncCancellationDropsStaleResult | 复杂工作簿、超限、中途切页、输入文件不变。不能等同 Office 冲突解决 |

## 日志与条件服务

| 页面与可见入口 | 原版历史实测 | ugitgo 静态对应 | 自动化定位 | 明确缺口及待验 |
|---|---|---|---|---|
| 状态栏 → 日志、关闭、完成、Esc | 事件日志可打开和关闭 | 图。命令日志浮层，后台 Git、用户命令、快捷键、通知和钩子 | TestCommandLogUsesStandardOrderedTabsAndKeyboard、TestCommandLogNarrowGeometry | 未确认事件种类相同，关闭后原焦点待验 |
| 搜索、状态、来源、时间、清筛选、展开、复制、清空、下载 | 未记录 | 图。按条件筛选，滚动加载，复制行或筛选结果，清空需确认，下载当前页签 | TestCommandLogStatusAndSourceMenusUpdateRowsAndResetPages、TestCommandLogLazyPagesFollowUserScrollAndStableIDs、TestCommandLogCompactRowOutputToggle、TestCommandLogModalShowsAndClearsCommands | 下载文件和清空范围需实机复核 |
| 通知、钩子记录 | 未记录 | 通知按工作区搜索、复制单条或多条，钩子记录推送与测试 | TestNotificationLogIsScopedToWorkspaceAndCopiesFullError、TestHookTestRunsOneHookAndIsRecorded | 跨仓库隔离、jj 下可见性待验 |
| 仓库设置、忽略规则、Gitflow 初始化 | 仓库覆盖层、远端、模板追加和取消，Gitflow 分支及前缀 | 个人设置和钩子仅覆盖部分需求 | 未定位整页等价用例 | 未核实仓库级覆盖层、极简模式、忽略模板和 Gitflow 初始化。未改仓库 |
| 合并请求、评论、评审、CI 日志与重跑 | 仅组件线索 | 项目有托管请求、评论、检查日志和重跑确认 | TestPullRequestCommentMutationClearsDraftAndRefreshesDetail、TestCheckLogOpensAtTheFirstError、TestRerunFailedChecksAsksFirst | 各平台权限和真实服务未验，未发送评论或触发 CI |
| TMR、成员、看板、TAPD、批量推送、SVN 迁移、引擎和美术工具、插件、USync、所有者规则 | 仅组件或入口线索 | TMR 模板标明不可用，其余未建立逐按钮对应 | 未定位等价用例 | 需相应账号、服务、仓库或插件。不能由组件名推断支持 |

自动与手动比较仅接受本地绝对路径或展开后的主目录路径，拒绝 URI、UNC、符号链接和无法判定为本地的卷。macOS 处理 /var、/tmp、/etc 系统别名。macOS 使用挂载表，Linux 按文件系统类型筛选，Windows 检查盘符类型和重解析点。其他平台保守拒绝。预检与打开之间存在文件系统被替换的时间窗口，尚未验证特殊挂载、同步占位文件和跨平台行为。

未新增持久化字段。计时器和状态更新在 UI 线程执行，后台使用输入快照，结果回到 UI 后检查序号和当前输入。源与目标选择分别作废，取消比较同时作废两侧未返回的选择。
