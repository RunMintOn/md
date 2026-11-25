# MyGo：补丁、API 事实与踩坑

本项目用固定版本的 MyGo（`go.mod`）做原生 UI，不套 WebView。本文件记录凡是改 UI 代码都用得上的结论。`AGENTS.md` 的构建机制一节是入口，这里给细节。

2026-11-25 查询到的最新 MyGo 是 `v0.10.0`，本次内存优化使用 `v0.7.4` 构建和验证。升级时按下文核对源码补丁。

## 补丁机制（`scripts/prepare-mygo.py`）

`make test` / `make app` 先跑该脚本，把模块复制到 `.build/mygo`，应用补丁后再生成 `.build/editor.mod`、`editor.sum`（含 `-replace`）。所有编译都带 `-modfile=.build/editor.mod`。

已打的补丁：

| 文件 | 内容 | 作用 |
| --- | --- | --- |
| `ui/editor/diffview.go` | `readOnly: old \|\| !d.Editable` → `readOnly: !d.Editable` | 让 Diff 左侧可编辑 |
| `ui/editor/diffmodel.go`、`diffside.go`、`difflayout.go`、`view.go` | 按绘制的行计算词级差异，批量测量换行高度 | 加快粘贴大量文本后的更新 |
| `ui/editor/lexers.go` | Markdown lexer 把 `#`、行内代码反引号、链接 `[]()` 切成独立 token | 让标点能单独着色，接近 MarkEdit |
| `ui/editor/view.go` | `SetSyntaxMasks` 在布局时替换指定的单行字节范围 | Mixed 的命中、选区和撤销沿用源码偏移 |
| `ui/markdown/view.go` | `Options.ObserveBlock`、`Options.DecorateSpans` 两个回调 + 调用点 | 阅读模式跳转定位、搜索高亮 |
| `ui/markdown/code.go` | 代码块按 chunk 应用 `DecorateSpans` | 高亮能落进代码块 |
| `ui/markdown/image.go`、`spans.go`、`view.go`、`table.go`、`copy.go` | 段落内的图片复用行内对象和异步图片缓存 | 在同一段落中显示文字和图片 |

脚本用 `str.replace`，**匹配串必须和上游源码逐字节一致**。左侧 Diff 编辑和 `scripts/mygo_views.py` 中的补丁都有匹配校验。升级 MyGo 后还需检查其余补丁，并运行构建和测试。

补丁的适用条件：

- Diff 补丁把 `hunkWords` 换成 `{offset, rows}`，行内差异在 `wordsAt` 按绘制的行惰性计算并缓存。`alignBySimilarity` 只在行长不相等且 `short <= 4096/(long-short+1)` 时调用，与原判断等价。`difflayout.go` 里 `pairing()` 的调用只取 `offset`。
- `wrapLinesNow` 依赖 `view.heights.wraps.known` 与 `text.EachLine`。纯文本按行批量测量换行，避开 shaping 缓存；有样式时仍走 `v.line`。
- 行内图片复用 `copy.go` 里原本给行内公式用的对象机制。`Options.InlineImageWidth` 由 `main.go` 按分栏宽度传入，0 表示窗口宽度。窄列（引用、列表、表格单元格）在 `inlineImageWidth` 里收缩。段落缓存键里包含宽度和等待图片的加载状态，图片加载完成后自动重建。
- `DecorateSpans` 用于查找高亮，`reading.go::highlightMatch` 跳过 `ObjectWidth != 0` 的 span，避免把行内对象切断。

`SetSyntaxMasks` 补丁（`scripts/mygo-syntax-masks.go.txt`）把新文件内容追加到 `ui/editor/view.go` 末尾（同包），并在 `display()`、`toDisp()`、`fromDisp()`、`measureWraps()` 里加 `segMask` 分支。**这是最脆的一处**：它假定 `display()` 的 `for i, r := range s` 循环与 `emitInlays(i)` 调用点原样存在。升级后验证三件事：非选区行仍显示原文、在 mask 中间点鼠标不丢光标、带 mask 的行仍能折行。

**坑：不要用 `shutil.copyfile` 往 `.build/mygo` 写新文件。** 拷贝出的模块可能只读，会以 `PermissionError` 中断构建；追加到已存在文件里没这个问题。

不要在 `.build/mygo` 手改：每次 `make` 都会被脚本覆盖。也不要改 GOMODCACHE，`go test -overlay` 无法覆盖那里（Go 直接拒绝），复制 + modfile 是唯一可行方案。

## 专项验证

`make test` 覆盖分栏中的行内图片和大纲交互。可用以下命令验证 MyGo 的 Diff 和 Markdown，并复测粘贴开销。

```sh
go test -modfile=.build/editor.mod github.com/egoist/mygo/ui/editor -run Diff
go test -modfile=.build/editor.mod github.com/egoist/mygo/ui/markdown
go test -modfile=.build/editor.mod -run '^$' -bench '^BenchmarkDiffPaste$'
```

本轮离屏测试中，另一侧已有两万行时粘贴两万行，由约 124 ms 降至约 30 ms。真实窗口粘贴尚未计时。完整 MyGo 编辑器测试的 `TestTokenizers` 在旧 Markdown lexer 补丁下会因 `# Title` 产生零长度 token 而失败，已在修改前的提交中复现。

## 常用 API 事实

- 窗口：`mygo.NewWindow(WindowOptions{TitleBarStyle: mygo.TitleBarHiddenInset, TrafficLightPosition: &mygo.Point{X, Y}, StateKey})`。隐藏标题栏后页面自己画标题栏，`c.TitleBar()` 给出 `{Height, Left, Right}`（红绿灯占位），`.DragWindow()` 让区域可拖动窗口。
- `Window.SetDocumentEdited(bool)` 会显示/隐藏关闭按钮里的原生未保存圆点，并触发 traffic light 重排。文档有改动就必须调，不要自己画圆点。
- `mygo.App.Path(mygo.PathUserData)` 是唯一的用户数据目录入口；`mygo.App.RecentDocuments()` / `AddRecentDocument` 维护最近文件（`RoleOpenRecent` 菜单自动填）。**坑：`mygo/session.go` 讲的是 WebView 的站点数据会话，和应用会话恢复无关。** 窗口位置由 `WindowOptions.StateKey` 持久化。
- 菜单：`mygo.NewMenu` + `{Role: mygo.RoleOpenRecent}` 等 Role 自动带标签和快捷键。自定义 `Accelerator` 只在形如 `CmdOrCtrl+X`、单字符或具名键（Enter/Tab/Up/F11…）时被 darwin 后端识别，`Plus` 不是合法键名，用 `CmdOrCtrl+=`。
- 手势与拖放：`ui.Drag(value)`、`ui.DragOver[T](el)`、`ui.Drop[T](el)` 做元素间拖拽（标签排序）。文件拖入用 `el.DroppedFiles()`、`el.FileDragOver()`；与内部拖拽的 `flagDraggable` 不冲突。
- 自绘控件：`ui.ButtonBase`、`ui.CheckboxBase`、`ui.SwitchBase`、`ui.RadioBase`、`ui.TabsBase` 等「Base」不带外观，自带焦点、键盘、无障碍语义。`Selected(bool)` 会强制涂 accent 底色，想要「弱高亮」就用 `Checked(bool)` + 自设背景。
- 主题：`c.SetTheme(&theme)` 改整窗（在 `ui.View` 函数开头调用）；`ui.Themed` 只对子树生效。`editor.DefaultTheme(*ui.Theme)`、`markdown.DefaultTheme(*ui.Theme)` 从窗口主题派生，改 `ui.Theme` 的 Surface/Border/Accent 会连带影响控件。
- 编辑器：`editor.State` 的 `Theme`、`Font`、`SoftWrap`、`Placeholder`、`OnInput`、`FitContent`、`ScrollY/SetScrollY`、`LineTop`、`ScrollTo`、`Selection/SetSelections`、`Select`、`Insert`、`CursorPos`、`Run(Command)`。`Command` 含 `Find`、`FindNext`、`FindPrevious`、`FindReplace`。
- Inlay：`State.SetInlays([]Inlay)` 在行内插入不属于文本的字符串，鼠标映射会自动忽略它。它只适合只读展示，**不适用** Mixed 的语法折叠（折叠后仍要正常编辑与移动光标），所以另做了 `SetSyntaxMasks`。
- 截图：`Window.CapturePage()` 返回 PNG，对 `Content` 窗口会重画一帧再取。**离屏或被遮挡的窗口不会自行推帧**，需要推进布局时就把 `CapturePage` 当作「再画一帧」用；`ScrollState.ScrollTo` 仍需多帧，不能靠它收尾。
- 系统默认应用：`NSWorkspace.setDefaultApplicationAtURL:toOpenContentType:`（macOS 12+）。系统会异步弹确认，完成回调不代表用户已同意；macOS 上不能靠改 URL scheme 冒充文件关联。
- 滚动：`ui.Scroll/ScrollHorizontal(...).TrackScroll(&ui.ScrollState)`，`ScrollState.Y`、`MaxY` 可读可写；元素 `ScrollIntoView()` 在下一帧滚动一次，**每帧调用会锁死滚动**。
- 输入：`ui.TextInput` 的 Enter 不会被 `Shortcut` 看到。要在输入框里处理 Enter，用 `OnTextKey(func(k ui.TextKey) bool)`（`k.Text()` 读当前文本）。同一帧里 `Shortcut(Shift,…)` 必须先于 `Shortcut(0,…)` 判断，否则无修饰键的分支吞掉带 Shift 的按键。
- 测试：`ui.NewTester(viewFn, w, h)`，`Find(label)` 返回的是**元素 label**（`Text`/`Label`/`Tooltip`），重叠文本会命中最后一个；`Click` 按 label 中心点击，越界会报错。`view.Type()` 会把文本发给有焦点的输入。
- 表格渲染：`markdown.Theme.TableMaxColumn` 是列宽上限（em），`TableCellPadding` 控制内边距；窄面板要缩这两个值，否则表格溢出。

## 已踩过的坑

- **`ui.SVG` 不画 SVG `<text>` 与 marker**：Pele 输出必须先光栅化（见 `AGENTS.md` 渲染一节）。
- **AppKit 不支持 CSS 变量与样式表**：`renderer/pele.js` 必须内联展开 `var(--pele-*)`，否则全黑或透明。
- **`.Menu(...)` 的视觉**：在按钮上开菜单会画成带下拉箭头的筛选器样式，连续摆放时底色会粘连。密集工具栏不要用菜单按钮，改成直接动作。
- **隐藏标题栏下 traffic light 位置**：`TrafficLightPosition.Y` 影响 `c.TitleBar().Height`，把 Y 从 18 调到 12 才让 36 点标题栏居中；改完必须看 `TitleBar().Left` 是否仍留够左侧空间。
- **`editor.LanguageFor(path)` 对未知扩展返回 nil**：`SetLanguage(nil)` 是纯文本。判断「是否 HTML」要比对 `LanguageFor("file.html")` 的指针，别用扩展名字符串比较散落各处。
- **macOS 按文件名缓存包内图标**：换掉 `Contents/Resources/AppIcon.icns` 后 Finder 与 Dock 仍出旧图。改文件名 + 递增 `CFBundleVersion` 才生效，运行时再显式设置 `NSApp.applicationIconImage` / `NSDockTile` 兜底。细节见 `docs/ui.md`「应用图标与 Dock」。
- **自定义 `NSApp.appearance` 后 `c.Theme().Dark` 不再反映偏好**：Light/Dark 设置要在自己画根视图时按偏好选样式。
