# 界面：令牌、工具栏与阅读模式

面向修改界面的 Agent。目标是接近 MarkEdit 的「安静、紧凑、精致」：文档是主角，工具栏退到后面。改动前先读本文件，再读 `appearance.go`、`toolbar.go`、`reading.go`、`workspace.go`。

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

- `tab.isReading()` = 预览或混合。阅读模式下的查找在渲染文本上跑，不切回源码。
- `readingState.readingIndex()` 用 `parser.New(markdownExtensions)` 解析 `doc.markdown()`，缓存 headings（`{offset, level, label}`）与版本号；版本取 `Buffer.Version()`，变了才重建。
- 查找匹配建在 parser 的 PlainText 上（段落、标题、表格单元格）或 `Lines()` 上（代码、HTML、数学块）。匹配偏移是块内偏移，`anchor` 是外层块起点（表格单元格用 table 起点），跳转靠 `reveal(anchor)`。
- 跳转不直接操作滚动：`reveal()` 设 `target` 并置 `pending`，渲染时由 `Options.ObserveBlock` 回调比对块起点，命中就 `el.ScrollIntoView()`。混合模式下只有一个子视图，用 `reading.renderBase` 把局部偏移换算成全文偏移。
- 高亮用 `Options.DecorateSpans` 回调（MyGo 补丁提供，见 `docs/mygo.md`）。回调返回 `nil` 表示「不改」，返回新 spans 才替换；当前匹配的块用 `r.matchColor = Warning.Alpha(.35)`。
- 混合模式不改整篇重解析：`mixedSection` 只解析块前/块后文本。表格块要向外扩到行尾（parser 把表格 End 停在最后一个单元格），否则行尾的 `|` 会变成一个独立块。
- 大纲面板固定在左侧，宽度 `min(208, max(146, window*.235))`，由 `⌘⌥1` 或工具栏切换；点击标题在阅读模式走 `reveal`，在源码模式走 `LineOf` + `ScrollTo`。
- 阅读主题按缩放和可用宽度选：`style.readingTheme(zoom, width)`，宽度 <305 用 compact 主题（缩窄表格列、减小内边距）。

## 视图状态与快捷键

- `tab.setMode` 是唯一的视图切换入口：先 `flushMixed()`；进入预览时记录 `lastEdit`，首次进预览把源码顶部块位置带过去（`topSourceOffset()` 或混合模式的 `reading.mixedTop`）。
- `⌘⇧V` = `togglePreview()`，在预览与上一个编辑视图之间往返；`⌘1`–`⌘4` 直达。二者都在 `workspace.go::workspaceShortcuts` 与菜单里。
- `⌃Tab` / `⌃⇧Tab` 切换标签；`⌘=`/`⌘-`/`⌘0` 缩放（`zoomLevels` 九档，`normalZoom = 3`），`⌘G` / `⌘⇧G` 在阅读模式步进查找。
- **坑：菜单 accelerator 解析不了 `CmdOrCtrl+Plus`**（`mygo/internal/darwin` 只把单字符或具名键转成 keyEquivalent），所以放大改用 `CmdOrCtrl+=`。
- 自动换行是应用级 `markdownNoWrap`，在 `documentView` 里写给 `d.source.SoftWrap`，混合编辑块继承它。Diff 的 `DiffState.Wrap` 独立，两者互不影响（`TestMarkdownWrapAndDiffAreIndependent`）。
- 分栏滚动用 `splitScroll`，纯预览用 `scroll`，两者分开，避免切视图时串位。

## 文档语言与高亮

- `documentLanguage(path)`：`.html/.htm/.xhtml` 等走 HTML 语言与 `htmlSource` 主题，其余一律 Markdown。**坑：曾把 `.html` 当 Markdown 高亮，整行标签刷成同一块亮绿，用户评价「雷人」。** 保存后也要重新 `SetLanguage`（`document.save`）。
- 预览里的代码块使用 `markdown.Theme.CodeColors = &source`，所以源码主题改动会同步到预览。

## 验证与截图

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
