# 界面：令牌、工具栏与阅读模式

面向修改界面的 Agent。目标是接近 MarkEdit 的「安静、紧凑、精致」：文档是主角，工具栏退到后面。改动前先读本文件，再读 `appearance.go`、`toolbar.go`、`reading.go`、`workspace.go`。

**本文描述的是已实现版本。下一版「纸堆」界面（悬浮纸、四套皮肤、可拖主题色、字数与 token、默认应用重做）已定稿但未落地，见 `docs/paper-ui.md`。两者冲突时以那份为准再回改这里。**

## 设计令牌（`appearance.go::newEditorStyle`）

两套 `editorStyle` 在包初始化时构建：`lightEditorStyle`、`darkEditorStyle`。每个持有 `ui.Theme`、chrome/strip/paper/current 四个 surface 色、`editor.Theme`（源码与 HTML 各一份）、`markdown.Theme`（含按缩放级别和窄宽预乘的一族 `reading`）。

深色取值（从 MarkEdit 参考截图取色，`sips`/Swift 采样得到）：

| 角色 | 值 |
| --- | --- |
| 窗口背景 / 源码背景 | `#1e1e1e` |
| 预览纸张 | `#0d1117` |
| 工具栏 chrome | `#28292b` |
| 标签栏 strip | `#222325` |
| 当前标签 | `#34363a` |
| 边框 / 主文字 / 弱文字 | `#373a3e` / `#e6e8ec` / `#a4a8b0` |
| 正文文字、行号、当前行 | `#d4d4d4`、`#838383`、`#282828` |
| Markdown 标题 / 链接 / 行内代码 / 标点 | `#9ddcfe` / `#6a9956` / `#2aa198` / `#ce9178` |
| HTML 标签 / 属性 / 字符串 / 括号 | `#4ec9b0` / `#9ddcfe` / `#ce9178` / `#808080` |

浅色沿用 `ui.LightTheme()` 并把 accent 降到 `#175ea9`。令牌写死在各主题里，没有独立的 token 文件。

## 工具栏（`toolbar.go`）

- 窗口用 `mygo.TitleBarHiddenInset` + `TrafficLightPosition{Y: 12}`。标题栏高度 `titleHeight = 36`，`max(titleHeight, c.TitleBar().Height)` 决定实际高度。
- 一行结构：左侧文件名（`Grow(1)` 撑开、本身即拖拽区，行上挂 `DragWindow`）→ 右侧控件。控件按 `toolbarGap = 6` 分隔，组内 gap 4。
- 常用动作一律直接按钮，**不用下拉菜单**：用户明确嫌下拉效率低。视图切换是 `RoleRadioGroup` 的分段按钮（窄窗 `<800` 只显示图标），换行、大纲、Diff 折叠是 `RoleToggleButton`。
- 打开文件用带加号的文件夹（`openIcon`），新建用 `+`，Diff 用带加号的方框加 `Diff` 文字。
- 自建控件的样式基础是 `quietButton`（`ButtonBase` + 圆角 `controlRadius = 6` + `TextMuted`，hover 换 `SurfaceHover`，按下换 `SurfacePressed`）；`toolButton` 是 34 点方形图标按钮，`toolbarOption` 是带文字的 26 点高选项。
- **坑：`ui.ButtonBase(...).Menu(...)` 在本主题下会画成筛选器样式的下拉，且紧邻时底色贴在一起。** 已全部换成显式按钮；新增控件不要用 `.Menu`，除非确实需要菜单。
- 右键/系统菜单仍在 `main.go::menu()`，与工具栏共用同一套动作。

## 标签栏（`toolbar.go::tabStrip`）

- **常驻**，单标签时也显示。高度 36，`style.strip` 背景，底部 1 点分隔线。
- 标签宽度上限 214，`ScrollHorizontal` 承载；标签多到溢出时右侧出现 `Open tabs` 菜单按钮，阈值按 `len(tabs)*(maxTabWidth+3)+115 > 窗口宽` 估算。
- 切换标签时 `revealTab` 记录目标，下一帧 `ScrollIntoView()` 把它带入视野（只做一帧，避免每帧抢滚动）。
- 拖拽排序：标签按钮 `.Drag(t)`，每个标签区域用 `ui.DragOver[*tab](region)` 高亮、`ui.Drop[*tab](region)` 用 `slices.Insert`/`Delete` 改序。**按下的点必须落在标签文字按钮上**，落在关闭按钮上拖不走（关闭按钮自己带拖拽路线）。
- 栏尾固定：分隔线 + 新建 Markdown（`+`）+ 新建 Diff。

## 阅读模式：查找、大纲、跳转（`reading.go`）

- `tab.isReading()` 只对应整页预览。整页预览在渲染文本里查找，Mixed 使用源码编辑器的查找和选区。
- `readingState.readingIndex()` 用 `parser.New(markdownExtensions)` 解析 `doc.markdown()`，缓存 headings（`{offset, level, label}`）与版本号；版本取 `Buffer.Version()`，变了才重建。
- 查找匹配建在 parser 的 PlainText 上（段落、标题、表格单元格）或 `Lines()` 上（代码、HTML、数学块）。匹配偏移是块内偏移，`anchor` 是外层块起点（表格单元格用 table 起点），跳转靠 `reveal(anchor)`。
- `reveal()` 设 `target` 并置 `pending`，渲染时由 `Options.ObserveBlock` 回调比对块起点，命中就 `el.ScrollIntoView()`。
- 高亮用 `Options.DecorateSpans` 回调（MyGo 补丁提供，见 `docs/mygo.md`）。回调返回 `nil` 表示「不改」，返回新 spans 才替换；当前匹配的块用 `r.matchColor = Warning.Alpha(.35)`。
- Mixed 只在源码版本改变时更新解析结果，选区改变时筛出当前应隐藏的标记范围。

## Mixed：连续编辑与语法收起（`mixed.go`）

- Mixed 与 Source 共用同一个 `d.source`，没有块编辑器、没有 `Done`。键入、选择、撤销、保存全在源码 offset 上。
- `mixedSyntax` 按 `Buffer.Version()` 缓存 parser 结果；选区首尾行变化时才重筛替换范围。应用排版参数前调 `applyMixedSyntax()`，非 Mixed 或 HTML 文件调 `SetReplacements(nil)`。
- **只收起选区之外的行**，光标所在行原样显示源码：编辑时随时能看到自己写的 Markdown。
- 当前收起范围：ATX 标题的 `#` 前缀与闭尾、`*`/`_` 强调与粗体、删除线、链接文字外的括号与地址、行内代码反引号、无序列表 `-`→`•`。引用、表格、围栏代码块、HTML 保持源码。
- 渲染态用 `style.liveSource`（纸面背景 + 正文色 + 系统字体 + 关行号），标题与粗体只改字重，不用 Markdown token 颜色。
- 不要再改回「每块一个 `markdown.View` + 单独 editor」的做法：它把文档切成多个焦点，必须点铅笔进、点 Done 出，用户明确否决。
- 已知取舍：表格与代码块在 Mixed 里是源码，完整排版看 Preview。

## 空状态与文案

- 空文档不画 placeholder、空白占位或「没有内容」类说明。已删 `Start writing…`、`Nothing to preview yet.`、`No headings yet`、`Add text`，保存成功也不再写状态条。
- 保留必要的反馈：磁盘冲突提示、错误消息、查找结果计数。
- 原因：用户认为这些文案只是复述眼前状态，要求「没内容就留白」。新增提示前先确认它带来新信息或可操作入口。

## 预览排版与来回定位

- 正文列宽 `previewMeasure = 940`，左右 `previewInset(width)`（3%–5%，上限 25），上边距 25。`markdown.FontSize = 16`、`LineHeight = 1.5`、`BlockSpacing = 1`，一级与二级标题带下划线。参考 MarkEdit 的 GitHub 主题（16px / 1.5、25px padding、内容列随窗口宽度伸展）。
- 进入预览：`setMode` 记 `previewEntryY` 与 `previewEntrySelection`，用 `topSourceOffset()` 得到顶部块放 `reading.previewAnchor`。`ObserveBlock` 量到块 bounds 后写 `reading.alignY`，下一帧在 `TrackScroll` 之前赋值给 `ScrollState.Y`。
- **坑：不要在 `ObserveBlock` 里直接写 `scroll.Y`，也不要 `ScrollState.ScrollTo`。** 前者会被当帧布局回写覆盖，后者依赖动画帧，离屏或静止的真窗口不推帧，会卡在文首。
- 离开预览：先恢复选区（`previewEntrySelection`）再 `SetScrollY`。顺序相反时 `SetSelections` 的 reveal 会把滚动带偏，光标位置也跟着变。
- 大纲跳转到预览位置仍走 `reveal()` + `pending`，不要与 `alignY` 混用。
- Mermaid 和公式各自按需启动 JavaScriptCore 渲染环境。30 秒没有生成新图形就释放环境，已生成的图形继续从缓存读取。

## 设置窗口（`settings.go` / `settings_darwin.*`）

- 独立窗口 510×360，顶部 `ui.Segmented` 三页（General / Editor / Default Apps），行布局用 `settingsRow`（112 宽标签 +控件）。
- 值写 `PathUserData/settings.json`，改动后调 `preferencesChanged()`：落盘 + 刷新主窗口与设置窗口。启动先 `loadPreferences()` 再决定是否 `restoreSession()`。
- General：Appearance（System/Light/Dark，走 `NSApp.appearance`）、Restore open documents。
- Editor：字体（`System Monospace`/Menlo/Monaco/Courier New）、字号 9–36、行高 Tight/Normal/Loose、换行、行号、当前行高亮。
- Default Apps：`Info.plist` 每项文档声明对应一行，共用内容类型的后缀合在一行。只对勾选的类型串行调用 `NSWorkspace.setDefaultApplicationAtURL:toOpenContentType:`，结束后回读每行的默认应用。只关联显式声明的内容类型，避免 `.ts` 后缀匹配到 MPEG 视频类型。
- **应用菜单需自定义 `RoleAppMenu` 子菜单**才能插入 `Settings…`（`⌘,`）；直接写 `{Role: mygo.RoleAppMenu}` 无法扩展。
- 窗口外观不随 `c.Theme().Dark` 自动变：统一由 `a.style(c)` 按 `prefs.Appearance` 决定，因为自定义 `NSApp.appearance` 后 MyGo 不再回写主题。

## 应用图标与 Dock

- 源图 `assets/01_hash_cursor.svg`（1024 画布）。`scripts/build-icon.swift` 在绘制时内缩画布约 9.75%，让可见图形占宽约 81%，对齐 MarkEdit 的 206/256 ≈ 80%。
- **坑：macOS 可能按应用路径缓存旧图标。** 已安装的包与构建包即使包含相同的 `.icns`，`NSWorkspace.icon(forFile:)` 也可能给安装路径返回旧图。更新包时改资源名并递增 `CFBundleVersion`。当前资源名为 `MarkdownEditor.icns`。
- **坑：仅换包内图片时，已运行实例的 Dock 仍是满幅。** 启动时用同一套图标生成的 256 像素 `DockIcon.png` 设置 `NSApp.applicationIconImage` 和 `NSDockTile.contentView`。Finder 和启动台继续从应用包读取 `MarkdownEditor.icns`。
- 卡片（无背景的 hash）导出到 1024 平方画布上会因内缩而变小；若要保留满幅观感，需要另做一份 macOS 专用组合图。
- 大纲面板固定在左侧，宽度 `min(208, max(146, window*.235))`，由 `⌘⌥1` 或工具栏切换；点击标题在阅读模式走 `reveal`，在源码模式走 `LineOf` + `ScrollTo`。
- 阅读主题按缩放和可用宽度选：`style.readingTheme(zoom, width)`，宽度 <305 用 compact 主题（缩窄表格列、减小内边距）。

## 视图状态与快捷键

- `tab.setMode` 是唯一的视图切换入口。预览往返的定位细节见上文「预览排版与来回定位」。
- `⌘⇧V` = `togglePreview()`，在预览与上一个编辑视图之间往返；`⌘1`–`⌘4` 直达。二者都在 `workspace.go::workspaceShortcuts` 与菜单里。
- `⌃Tab` / `⌃⇧Tab` 切换标签；`⌘=`/`⌘-`/`⌘0` 缩放（`zoomLevels` 九档，`normalZoom = 3`），`⌘G` / `⌘⇧G` 在阅读模式步进查找。
- **坑：菜单 accelerator 解析不了 `CmdOrCtrl+Plus`**（`mygo/internal/darwin` 只把单字符或具名键转成 keyEquivalent），所以放大改用 `CmdOrCtrl+=`。
- 自动换行是应用级 `markdownNoWrap`，在 `documentView` 里写给源码与 Mixed 共用的 `d.source.SoftWrap`。Diff 用独立的 `DiffState.Wrap`（`TestMarkdownWrapAndDiffAreIndependent`）。
- 分栏滚动用 `splitScroll`，纯预览用 `scroll`，两者分开，避免切视图时串位。

## 文档语言与高亮

- `documentLanguage(path)`：`.html/.htm/.xhtml` 等走 HTML 语言与 `htmlSource` 主题，其余一律 Markdown。**坑：曾把 `.html` 当 Markdown 高亮，整行标签刷成同一块亮绿，用户评价「雷人」。** 保存后也要重新 `SetLanguage`（`document.save`）。
- 预览里的代码块使用 `markdown.Theme.CodeColors = &source`，所以源码主题改动会同步到预览。

## 验证与截图

- 真实窗口：`make dogfood`，步骤、产物与断言见 `docs/dogfood.md`。截图改动互动或预览后优先跑这条。
- 离屏视图：`appearance_test.go::TestEditorScreenshots` 覆盖空文档、分栏、窄窗、最小窗口、混合、预览、查找+大纲、Diff、HTML。`MD_EDITOR_SCREENSHOTS=$PWD/.build/x make test` 导出 PNG。
- `ui.Tester` 能力：`SetDark`、`SetScale`、`SetTitleBar`、`Find`（按 label）、`Click`、`Key`、`Press/Move/Release`（拖拽）、`DropFiles`、`HasText`、`Image`。
- 缩放查看：`sips --resampleWidth 1000 in.png --out review.png`。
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
| 深色源码背景 `#1E1E1E`，高亮向 MarkEdit 靠 | 用户指定背景值与参考 App |
| Markdown 换行开关与 Diff 换行分开 | 两者场景不同，默认都开启 |
| 单标签也保留标签栏 | 常驻的可预期性高于省一行高度 |
| Mixed 是同一个编辑器 + 折叠标记，不是可点击启动的块 | 用户否决了逐块进出、每段一个 Done 的做法 |
| 空状态一律留白 | 用户认为「没有内容」类提示是废话 |
| Preview 只读，编辑在 Source/Mixed | 整页排版与光标编辑分开，避免交互冲突 |
