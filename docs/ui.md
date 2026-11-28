# 界面：令牌、工具栏与阅读模式

纸堆界面让文档浮在安静的桌面上。配色画板、统计与默认应用规格见 [paper-ui.md](paper-ui.md)。

## 设计令牌（`appearance.go::newEditorStyle`）

- `application.style` 按系统或所选外观、暗色纸面选项和 HSB 主题色缓存 `editorStyle`。桌面用 `ui`，纸内用 `pageUI`，所以暗色桌面可以承载亮纸和浅色渲染器配色。
- 文档纸与 Diff 纸都距窗口边缘 8 点，分栏纸之间 18 点。纸张圆角 9 点，描边 1 点 `s.ui.Text.Alpha(.06)`，阴影只在纸外 3 点内（`0/1/3`，22%）。`SplitPercent` 会剪裁子面板，分栏纸的阴影由共用桌面绘制。
- `paper_colors.go` 存四套皮肤的画板渐变、六个取色预设和 HSB 推导。正文色与纸色按深浅指定。弱文字与强调色按相邻背景校正对比度。

## 工具栏（`toolbar.go`）

- 窗口用 `mygo.TitleBarHiddenInset` 和 `TrafficLightPosition{16, 11}`。顶栏拆成两行，各 36 点，都开 `DragWindow()`。
- 第一行：交通灯让位区、拖拽区、大纲开关、竖线、`Source / Mixed / Preview / Split`、折行、查找、竖线、保存、打开。第二行：标签、拖拽区、加号与 Diff。
- 文档纸不再有纸头。曾经的 `SOURCE / MIXED` 字标、统计、换行、查找都上移到第一行，Diff 纸头保留。
- 两行的按钮统一 28 点见方、间距 4、右内缩 8，图标统一 16 网格、笔画 1.5（`lineIcon` 的 `viewBox` 是 16）。折行按钮在整页预览里不显示，预览没有可折的源码行。
- 开关类按钮（折行、Diff 折叠、大纲、查找）打开时给 7% 墨底与正文色，悬停加深到 10%。`RoleToggleButton` 的 `Checked` 只进无障碍状态，画面上必须另有底纹，否则悬停的那层 6% 底看起来就像选中。视图切换保持下划线，与开关的底纹区分。
- 视图用 `RoleRadioGroup` 与选中下划线。窄窗 `<760` 只显示图标，并先隐藏统计角标。换行和 Diff 折叠用 `RoleToggleButton`。
- 打开文件用文件夹（`openIcon`），新建用 `+`，Diff 用带加号的方框，标签用文档页图标（`docIcon`）。
- 自建控件用 `quietButton`（`ButtonBase`、7 点圆角和弱文字色）。悬停与按下底色用 `Text.Alpha(.06)` 与 `.11`。**坑：不要用 `SurfaceHover` 画桌面上的悬停底色。** `Surface` 是纸张色，铺在深色桌面上会变成一块近黑的小方块。
- **坑：`ui.ButtonBase(...).Menu(...)` 在本主题下会画成筛选器样式的下拉，且紧邻时底色贴在一起。** 已全部换成显式按钮；新增控件不要用 `.Menu`，除非确实需要菜单。
- 右键/系统菜单仍在 `main.go::menu()`，与工具栏共用同一套动作。

## 标签栏（`toolbar.go::tabStrip`）

- 标签常驻在第二行。当前标签是纸色底（`style.paper`）加 1 点 `paperEdge` 描边，像一张小纸；未选中透明，悬停 5% 墨底。三种状态只差 2.5% 底纹的旧写法在浅色桌面上分不出选中与悬停。
- 每个标签 26 点高，依次是 12 点文档图标、标题、24 点关闭槽。宽度是名字加 56 点（图标、间距、内缩、关闭槽与当前标签的描边合计 53 点，留 3 点余量）。
- 关闭叉 24×24，静止用弱文字本色，悬停提亮到正文色并加 4% 圆底；未选中且干净的标签只在悬停或键盘聚焦时露出叉。脏标签在该槽位显示 5 点圆点，悬停时同一个槽位换成叉，标签宽度不跳。
- 关闭叉静止在旧版本是弱文字 55%，实测 1.88:1，低于 1.4.11 的 3:1；尺寸 21×24 也小于 24 点。这两条不要再退回去。
- 标签不挂悬停提示，标题就在下面，重复一次反而挡住上行。只有名字被截断的标签才给 `Tooltip`，用 `widths[i] < need[i]` 判断（`need` 计入圆点占位）。
- 标签滚动区测量文档名，宽度随标签长度与窗口剩余空间变化。溢出时 `Open tabs` 显示被遮挡的标签数量。
- 切换标签时 `revealTab` 记录目标，下一帧 `ScrollIntoView()` 把它带入视野（只做一帧，避免每帧抢滚动）。
- 拖拽排序从标签文字按钮发起。`ui.DragOver[*tab]` 显示细竖线，指针位于目标标签的左半或右半时分别表示插在前面或后面。
- **坑：不要在构建标签的循环里直接改 `a.tabs`。** 中途改切片会让同一帧里其它标签复用旧 key，MyGo 报 `two elements under one parent have the key` 并 panic。`tabButton` 只返回落点与前后方向，`tabStrip` 收完所有返回值后再调 `a.moveTab`。
- 新建 Markdown 与新建 Diff 固定在第二行右端，与第一行的保存、打开共用同一条右边界。

## 查找、大纲与跳转（`find.go` / `reading.go`）

- `tab.isReading()` 对应整页预览，查找匹配渲染文本。源码、Mixed、分栏使用同一个 MyGo 源码查找状态。查找条是纸内第一行的布局行，不再挂在纸头下面。源码查找的匹配范围与替换放在「Find Options」和替换行中。
- 分栏预览使用 `DecorateSourceSpan` 将源码命中映射到渲染文字。源码计数包括链接地址和 Markdown 语法，所以分栏里预览侧只高亮其中能映射到的命中（`reading.splitFind.count` 与源码计数通常不等）。进入新命中时，预览定位到包含该命中的块。
- `readingState.readingIndex()` 用 `parser.New(markdownExtensions)` 解析 `doc.markdown()`，缓存 headings（`{offset, level, label}`）与版本号；版本取 `Buffer.Version()`，变了才重建。
- 查找匹配建在 parser 的 PlainText 上（段落、标题、表格单元格）或 `Lines()` 上（代码、HTML、数学块）。匹配偏移是块内偏移，`anchor` 是外层块起点（表格单元格用 table 起点），跳转靠 `reveal(anchor)`。
- `reveal()` 设 `target` 并置 `pending`，渲染时由 `Options.ObserveBlock` 回调比对块起点，命中就 `el.ScrollIntoView()`。
- 整页预览查找用 `Options.DecorateSpans` 处理渲染文本偏移，分栏用同一渲染器的源码偏移回调。两者都保留行内对象，主题提供普通和当前命中的颜色。见 `docs/mygo.md`。
- 大纲当前项用 `Current(ui.CurrentLocation)` 表达语义，不再包 `RoleListItem`（会变成 `AXRow`）；`Selected(true)` 会强制涂 accent 底色，弱高亮用 `Checked` + 自设背景。
- 大纲展开时列宽 `outlineWidth`（168 点，窄窗收到 120），与纸顶齐，纸上不含底卡与表头。收起时整列消失，释放全部宽度；开关只在第一行与 `⇧⌘O`。列内当前项是白 7% 圆角块加 600 字重，长标题加省略号。标题行靠缩进显示层级。滚动正文时，高亮跟随视口顶部的章节。点标题立即高亮目标，保留编辑焦点。分栏同时定位两侧，以源码位置决定高亮。
- **坑：源码编辑器不能再无条件 `AutoFocus()`。** 查找条打开时每帧抢焦点，输入框拿不到键盘。`main.go` 只在 `!d.source.FindOpen()` 时给它 AutoFocus。
- 源码查找条由 `editor.State.BuildFindBar` 在纸内构建，`ExternalFindBar` 关掉编辑器自带的浮层。同一帧内先 BuildFindBar 再读 `CurrentFindMatch` / `VisitFindMatches`，它们读的是本帧刚算出的匹配。

## Mixed：连续编辑与图片预览（`mixed.go`）

- Mixed 与 Source 共用一个 `d.source`。键入、选择、撤销和保存均基于源码偏移。Markdown 标记始终可编辑，按编辑器偏好显示行号、字体和折行。正文占用编辑区可用宽度。
- 标记始终可见、不在光标附近展开或收起。原因：旧实现按选区折叠，拖选进入折叠范围时行数变化，拖动中的落点跟着偏移；链接地址一类长标记展开后重新换行，光标位移不稳定。
- 标题按 `mixedHeadingSizeDiffs = {5, 3, 1, 0, 0, 0}` 叠加在 `sourceFont.Size` 上（照 MarkEdit 的 `editor.headerFontSizeDiffs` 默认值），字重 650，行高 `min(1.32, LineHeight)`。叠加基准用 `sourceFont.Size` 而非当前字号，所以缩放和编辑器字号设置会一起生效。
- 语法着色在 `appearance.go` 的 `liveSource`：标题文字 `#245D78`（暗纸 `#9CDAFA`），标点 `#925337`（暗纸 `#D7977F`）。`**` 与 `*` 的定界符由 lexer 切分成 `TokenPunctuation`，粗体文字走 `TokenStrong` 的 Bold。
- Mermaid 围栏在闭合后也会在围栏最后一行下方生成一张光栅图，与图片共用 `LineImages` 与缓存（`mixedDiagrams`）。未闭合的围栏不渲染，避免边输入边出图。
- **坑：`VisibleLines` 报的是上一帧排版出的行范围。** 一次大跳（拖滚动条、`End`、快速一划）会让新进视口的围栏落在 ±16 窗口外，那一帧之后再没人要帧，图就一直缺着。`applyMixed` 记住上次用的范围，范围变了就 `c.Invalidate()` 补一帧。`ui.Tester` 的 `settle()` 会自动补帧到没有请求，所以这个缺陷在测试里复现不出来，只能真窗口验。
- 图片挂在对应源码行下方，保持宽高比，最大为可用正文宽度和 360 点高，上下各 6 点间距。只在可见行 `±16` 行内发起加载，窗口外的图继续从缓存取。已加载的图片离开视口后仍占原高度，避免滚动时页面跳动并重生跳动。
- Mixed 的行号最小宽度设为 1 位（`MinLineNumberDigits`），否则 19 行的文档也会留三位行号槽。Source 与其它视图仍为 3 位。
- Mixed 的表格与代码块按源码展示。Preview 提供完整排版。
- 验证入口：`TestMixedEditsAcrossParagraphsWithoutLeavingEditor`（标记不折叠、可跨段编辑与撤销）、`TestMixedKeepsWrappedLinkLayoutWhenSelectionMoves`（选区移动不改变换行）、`TestMixedShowsImageBelowEditableSource`（图片位置、窄窗缩放、滚动、切回 Source）。

## 空状态与文案

- 空文档不画 placeholder、空白占位或「没有内容」类说明。已删 `Start writing…`、`Nothing to preview yet.`、`No headings yet`、`Add text`，保存成功也不再写状态条。
- 保留必要的反馈：磁盘冲突提示、错误消息、查找结果计数。状态条带 `RoleStatus`，`view` 对变化的 `a.status` 调一次 `c.Announce`；新出现的状态节点本身不会被读屏读出，只靠角色不够。`TestStatusIsAnnounced` 守着这一条。视图变化（源码/混合/预览/分栏）会清空状态条，否则「Switch to Source…」会跟着用户进到他能编辑的视图里还挂着。
- 原因：用户认为这些文案只是复述眼前状态，要求「没内容就留白」。新增提示前先确认它带来新信息或可操作入口。

## 预览排版与来回定位

- 预览列宽上限 680 点，分栏上限 620 点。正文 16 点、行高 1.58，标题沿用系统字体，表格每行底部画横线。紧凑分栏减小一级标题与各表格列的宽度上限。
- `readingTheme(zoom, width, finding)` 选三档：宽度 `<305` 用紧凑档，分栏且查找条打开时用 14.5 点正文档（让同一句话在查找时仍在一两行内），其余用标准档。新增排版变体加在这个数组里，不要在调用处分条件。
- 进入预览：`setMode` 记滚动和所有选区，用 `topSourceOffset()` 得到顶部块及其相对视口的偏移。`ObserveBlock` 量到块 bounds 后写 `reading.alignY`，下一帧在 `TrackScroll` 之前赋值给 `ScrollState.Y`。
- **坑：不要在 `ObserveBlock` 里直接写 `scroll.Y`，也不要 `ScrollState.ScrollTo`。** 前者会被当帧布局回写覆盖，后者依赖动画帧，离屏或静止的真窗口不推帧，会卡在文首。
- 离开预览：先恢复选区（`previewEntrySelection`）再 `SetScrollY`。顺序相反时 `SetSelections` 的 reveal 会把滚动带偏，光标位置也跟着变。
- 大纲在整页预览中把标题对齐到顶部附近，并在下次手动滚动前高亮点击项。查找和分栏的跳转仍用 `reveal()`，把目标带到视口之内。
- Mermaid 和公式各自按需启动 JavaScriptCore 渲染环境。30 秒没有生成新图形就释放环境，已生成的图形继续从缓存读取。

## 设置窗口（`settings.go` / `settings_darwin.*`）

- 独立窗口默认 660×520，左侧起排五个页签（General / Editor / Appearance / Default Apps / Shortcuts），选中页签带下划线。Shortcuts 页按 File / Format / View / Tabs / Editing 分组，键帽是 `monospace` 小片。
- 值写 `PathUserData/settings.json`，改动后调 `preferencesChanged()`：落盘 + 刷新主窗口与设置窗口。启动先 `loadPreferences()` 再决定是否 `restoreSession()`。
- General 管理会话恢复。Editor 管理字体、行高、换行、行号、高亮和文本统计。
- Appearance 管理系统、浅色、深色外观，暗色桌面可选暗纸或亮纸。自定义色块旁显示十六进制色值，六个预设单独一行。`ui.ColorWell` 打开不透明主题色取色器。
- Default Apps 每行对应 `Info.plist` 的一个内容类型。点击单行按钮后调用 `NSWorkspace.setDefaultApplicationAtURL:toOpenContentType:`，再回读实际关联。使用显式声明的内容类型，避免 `.ts` 匹配到 MPEG 视频。
- **应用菜单需自定义 `RoleAppMenu` 子菜单**才能插入 `Settings…`（`⌘,`）；直接写 `{Role: mygo.RoleAppMenu}` 无法扩展。
- 窗口外观不随 `c.Theme().Dark` 自动变：统一由 `a.style(c)` 按 `prefs.Appearance` 决定，因为自定义 `NSApp.appearance` 后 MyGo 不再回写主题。
- 页序常量 `generalPage`/`editorPage`/`appearancePage`/`defaultAppsPage` 就是 `settingsPage` 的 0–3，`dogfood.go` 与测试直接赋值，新增页时改常量而不是写数字。
- `preferences` 的可选字段（`ThemeColor`、`BrightPaper`、`HideStats`、`TokenMode`、`TokenRate`、`LastDefault`）都带 `omitempty`，旧设置文件可平滑升级。`ThemeColor` 存 HSB 而非 hex，因为推导需要亮度。
- `a.style` 按 `paperStyleKey{dark, bright, color}` 缓存 `editorStyle`，未命中才重建；改主题时不要绕过它直接 `newEditorStyle`。

## 应用图标与 Dock

- 源图 `assets/01_hash_cursor.svg`（1024 画布）。`scripts/build-icon.swift` 在绘制时内缩画布约 9.75%，让可见图形占宽约 81%，对齐 MarkEdit 的 206/256 ≈ 80%。
- **坑：macOS 可能按应用路径缓存旧图标。** 已安装的包与构建包即使包含相同的 `.icns`，`NSWorkspace.icon(forFile:)` 也可能给安装路径返回旧图。更新包时改资源名并递增 `CFBundleVersion`。当前资源名为 `MarkdownEditor.icns`。
- **坑：仅换包内图片时，已运行实例的 Dock 仍是满幅。** 启动时用同一套图标生成的 256 像素 `DockIcon.png` 设置 `NSApp.applicationIconImage` 和 `NSDockTile.contentView`。Finder 和启动台继续从应用包读取 `MarkdownEditor.icns`。
- 卡片（无背景的 hash）导出到 1024 平方画布上会因内缩而变小；若要保留满幅观感，需要另做一份 macOS 专用组合图。
- 阅读主题按缩放和可用宽度选：`style.readingTheme(zoom, width)`，宽度 <305 用 compact 主题（缩窄表格列、减小内边距）。

## 视图状态与快捷键

- `tab.setMode` 是唯一的视图切换入口。预览往返的定位细节见上文「预览排版与来回定位」。
- `⌘⇧V` = `togglePreview()`，在预览与上一个编辑视图之间往返；`⌘1`–`⌘4` 直达。二者都在 `workspace.go::workspaceShortcuts` 与菜单里。
- `⌃Tab` / `⌃⇧Tab` 与 `⇧⌘[` / `⇧⌘]` 切换标签，`⌃⌘←` / `⌃⌘→` 移动标签，`⇧⌘T` 恢复关闭的标签（`application.closed`，上限 20，丢弃的草稿不入栈）。新建 Diff 让到 `⇧⌘D`。
- Format 菜单用 `⌘B` / `⌘I` / `⌘K` / `⇧⌘C` / `⇧⌘X`，标题 `⌥⌘1`–`⌥⌘6`、正文 `⌥⌘0`，列表 `⇧⌘7/8/9`，引用 `⇧⌘.`。`⌘K` 做成菜单项后，MyGo 的 `⌘K` 折叠和弦不再可达，Markdown 里没有需要它的场合。
- `⌘=`/`⌘-`/`⌘0` 缩放（`zoomLevels` 九档，`normalZoom = 3`），`⌘G` / `⌘⇧G` 在阅读模式步进查找。
- 键位定义集中在 `shortcuts.go` 的常量与 `shortcutGroups`，菜单与设置里的 Shortcuts 页读同一份，`keycaps` 负责把 `CmdOrCtrl+Shift+T` 写成 `⇧⌘T`。`TestMenuCarriesTheShortcutTable` 盯住两边不漂移。
- Format 命令在 `format.go`：行内标记再按一次去掉，空选区插入成对标记并把光标放中间；行首命令保留缩进，标题命令替换已有层级；一次命令只产生一步撤销。Preview 与非 Markdown 只出状态提示、不改文本。见 `format_test.go`。
- **坑：菜单 accelerator 解析不了 `CmdOrCtrl+Plus`**（`mygo/internal/darwin` 只把单字符或具名键转成 keyEquivalent），所以放大改用 `CmdOrCtrl+=`。
- 自动换行是应用级 `markdownNoWrap`，在 `documentView` 里写给源码与 Mixed 共用的 `d.source.SoftWrap`。Diff 用独立的 `DiffState.Wrap`（`TestMarkdownWrapAndDiffAreIndependent`）。
- 源码、Mixed 和分栏编辑区使用 `ScrollEndViewportFraction = .5`，滚到底时最后一行停在视口中间附近。点击下方留白会把光标放到文末。分栏预览按源码实际内容的滚动范围同步。
- 分栏滚动用 `splitScroll`，纯预览用 `scroll`，两者分开，避免切视图时串位。

## 文档语言与高亮

- 图片链接保持 UTF-8 原样，只有空格、括号、`[]` 才用 `<…>` 包裹（`markdownPath`）。`url.URL.String()` 会把中文目录写成 `%E8%8D%89…`，正文里读起来就是乱码。重命名文档时 `<旧名>.assets` 一起改名并改写正文链接。
- `documentLanguage(path)`：`.html/.htm/.xhtml` 等走 HTML 语言与 `htmlSource` 主题，其余一律 Markdown。**坑：曾把 `.html` 当 Markdown 高亮，整行标签刷成同一块亮绿，用户评价「雷人」。** 保存后也要重新 `SetLanguage`（`document.save`）。
- Markdown 的当前行用高亮行号标记，关闭行号时在光标所在的显示行旁画短线。选区用贴合字符范围的圆角底色。单光标的绘制可以短暂滑行，键入、滚动定位和输入法仍读即时位置。
- Source、Mixed 与 Preview 的统计仍是纸内右下角的角标：高 26、只左上圆角 10、右下角沿用纸张 9 点、上/左各一条白 6% 细线、底纹为纸色混入 2% 墨色、文字 10.5 点。它浮在纸上不占正文高度，窗口窄于 760 或纸窄于 230 时不显示。悬停给出完整统计，代价是纸内右下角约 175×26 的点击不再落在正文上（原来这块是统计页脚，同样不可编辑）。
- 预览里的代码块使用 `markdown.Theme.CodeColors = &source`，所以源码主题改动会同步到预览。

## 纸面阴影与分栏裁剪

- 单栏纸（源码、预览、Diff）用 `stylePaper` 的 `ui.Element.Shadow`，阴影画在纸张自身。
- **`ui.SplitPercent` 会 `Clip` 每个子面板，子面板上的阴影跨不出缝。** 分栏时两张纸改用 `NoShadow()`，阴影在 `splitPaper` 的共用桌面 `Draw` 里用 `paintPaperShadow`（底层 `Painter.Shadow`）按两侧宽度重画。
- 分栏宽度用 `splitWidths` 夹住最小 35 点，常数与 `ui.SplitPercent`（`Space(10)`）一致，否则拖到极窄时两栏宽度和布局对不上。

## 验证与截图

- 真实窗口：`make dogfood`，步骤、产物与断言见 `docs/dogfood.md`。截图改动互动或预览后优先跑这条。
- 离屏视图：`appearance_test.go::TestEditorScreenshots` 覆盖空文档、分栏、窄窗、最小窗口、混合、预览、查找+大纲、Diff、HTML。`MD_EDITOR_SCREENSHOTS=$PWD/.build/x make test` 导出 PNG。
- 导出目录不会自动建：先 `mkdir -p`，否则 `saveTestImage` 报 `no such file or directory`。`TestEditorScreenshots` 另有 `workspace-reference-size`（1440×900，对照画板用）。
- Diff 分栏多了 34 点纸头，`Find("Text comparison")` 的外框从纸头开始，点文本行要加 `paperHeadHeight`。拖分隔线用 `Find("Divider")`。文档纸已无纸头，编辑器从纸顶以下 12 点（Mixed 与 Preview 14 点）起排。
- `ui.Tester` 能力：`SetDark`、`SetScale`、`SetTitleBar`、`Find`（按 label）、`Click`、`Key`、`Press/Move/Release`（拖拽）、`DropFiles`、`HasText`、`Image`。
- 缩放查看：`sips --resampleWidth 1000 in.png --out review.png`。
- 看某个局部（图标、圆角、描边）要先裁后放大：`sips -c` 只能居中裁，先算偏移再用 image/png 裁一次、按整数倍放大，写成 `.build` 下的一次性 Go 小工具即可（本机无 Python PIL、无 ImageMagick）。取坐标用 `view.Find(label)` 打印的几何值，不要目测。
- 从截图取色（本机无 ImageMagick、无 Python PIL）：
  ```sh
  swift -e 'import AppKit
  let im=NSBitmapImageRep(data:try!Data(contentsOf:URL(fileURLWithPath:CommandLine.arguments.last!)))!
  for j in 120..<210 { for i in 108..<755 { let p=im.colorAt(x:i,y:j)!; print(String(format:"%02X%02X%02X",Int((p.redComponent*255).rounded()),Int((p.greenComponent*255).rounded()),Int((p.blueComponent*255).rounded()))) } }' shot.png | sort | uniq -c | sort -rn | head
  ```
  值需要用 `usingColorSpace(.sRGB)` 才是 sRGB；直接读 component 在 P3 屏截图里会偏。

## 已确认的产品决策

| 决策 | 原因 |
| --- | --- |
| 标签栏常驻，栏尾放新建入口 | 用户要立刻新建文档/ Diff 的路径 |
| 常用动作一键直达，不用下拉 | 用户明确说下拉效率低 |
| 保留 macOS 原生未保存圆点（关闭按钮内黑点） | 那是系统原生标记，非我们绘制；用户要求保留 |
| 纸色与正文色固定在浅、深两档 | 换皮肤时保持正文与纸面的对比 |
| Markdown 换行开关与 Diff 换行分开 | 两者场景不同，默认都开启 |
| 单标签也保留标签栏 | 常驻的可预期性高于省一行高度 |
| Mixed 使用单个编辑器，始终显示语法标记并在对应行下方显示图片 | 光标和选区共用源码位置，长链接保持稳定换行 |
| 空状态一律留白 | 用户认为「没有内容」类提示是废话 |
| Preview 只读，编辑在 Source/Mixed | 整页排版与光标编辑分开，避免交互冲突 |
| 不放当前行整块底色，改用行号提示与边缘短线 | 长源码软换行后每行涂满，叠起来像误选了一整段 |
| 统计浮动在纸内右下角，不占正文高度 | 右下角一行统计会常年吃掉 29 点正文高度，而它多数时候不用看 |
| 顶栏拆成两行，文档纸不再有纸头 | 同一批控件在顶栏与纸头重复出现，纸头又白占 34 点 |
| 纸张参数照 ArcMD：8 点内缩、9 点圆角、6% 描边 | 用户反复觉得「边框太宽」，实测差距来自圆角与纸缝，不在内缩 |
| Diff 纸与文档纸同吃 8 点边距 | 两种纸并排时缩进不同会读成两层桌面 |
| 图标统一 16 网格、笔画 1.5 | 24 网格按 16/19 混排时粗细不齐 |
| Preview 按正文块对齐，并恢复进入前的全部选区 | 两侧视口高度不同，按滚动比例对齐会漏掉一段正文 |
| 光标只滑行绘制位置，逻辑位置即时 | 键入、滚动定位和输入法候选框不能跟动画走 |
| Source 收窄右侧留白，把宽度还给正文 | 源码与正文一起读，宽行比窄列更省眼动 |
