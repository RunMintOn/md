# MyGo：补丁、API 事实与踩坑

本项目用固定版本的 MyGo（`go.mod`）做原生 UI，不套 WebView。本文件记录凡是改 UI 代码都用得上的结论。`AGENTS.md` 的构建机制一节是入口，这里给细节。

## 补丁机制（`scripts/prepare-mygo.py`）

`make test` / `make app` 先跑该脚本：把模块复制到 `.build/mygo`，用字符串替换改四处源码，再生成 `.build/editor.mod`、`editor.sum`（含 `-replace`）。所有编译都带 `-modfile=.build/editor.mod`。

已打的补丁：

| 文件 | 内容 | 作用 |
| --- | --- | --- |
| `ui/editor/diffview.go` | `readOnly: old \|\| !d.Editable` → `readOnly: !d.Editable` | 让 Diff 左侧可编辑 |
| `ui/editor/lexers.go` | Markdown lexer 把 `#`、行内代码反引号、链接 `[]()` 切成独立 token | 让标点能单独着色，接近 MarkEdit |
| `ui/markdown/view.go` | `Options.ObserveBlock`、`Options.DecorateSpans` 两个回调 + 调用点 | 阅读模式跳转定位、搜索高亮 |
| `ui/markdown/code.go` | 代码块按 chunk 应用 `DecorateSpans` | 高亮能落进代码块 |

脚本用 `str.replace`，**匹配串必须和上游源码逐字节一致**，改完上游被 gofmt 重排过就匹配不上。只有 diffview 那处有 `raise SystemExit` 校验，其余三处匹配失败会静默不生效。升级 MyGo 后逐条确认：`ObserveBlock` 出现在 `ui/markdown/view.go` 的 `Options` 里，`DecorateSpans` 在 `blocks()` 与 `code.go` 的 chunk 循环里各被调用一次。

不要在 `.build/mygo` 手改：每次 `make` 都会被脚本覆盖。也不要改 GOMODCACHE，`go test -overlay` 无法覆盖那里（Go 直接拒绝），复制 + modfile 是唯一可行方案。

## 常用 API 事实

- 窗口：`mygo.NewWindow(WindowOptions{TitleBarStyle: mygo.TitleBarHiddenInset, TrafficLightPosition: &mygo.Point{X, Y}, StateKey})`。隐藏标题栏后页面自己画标题栏，`c.TitleBar()` 给出 `{Height, Left, Right}`（红绿灯占位），`.DragWindow()` 让区域可拖动窗口。
- `Window.SetDocumentEdited(bool)` 会显示/隐藏关闭按钮里的原生未保存圆点，并触发 traffic light 重排。文档有改动就必须调，不要自己画圆点。
- `mygo.App.Path(mygo.PathUserData)` 是唯一的用户数据目录入口；`mygo.App.RecentDocuments()` / `AddRecentDocument` 维护最近文件（`RoleOpenRecent` 菜单自动填）。**坑：`mygo/session.go` 讲的是 WebView 的站点数据会话，和应用会话恢复无关。** 窗口位置由 `WindowOptions.StateKey` 持久化。
- 菜单：`mygo.NewMenu` + `{Role: mygo.RoleOpenRecent}` 等 Role 自动带标签和快捷键。自定义 `Accelerator` 只在形如 `CmdOrCtrl+X`、单字符或具名键（Enter/Tab/Up/F11…）时被 darwin 后端识别，`Plus` 不是合法键名，用 `CmdOrCtrl+=`。
- 手势与拖放：`ui.Drag(value)`、`ui.DragOver[T](el)`、`ui.Drop[T](el)` 做元素间拖拽（标签排序）。文件拖入用 `el.DroppedFiles()`、`el.FileDragOver()`；与内部拖拽的 `flagDraggable` 不冲突。
- 自绘控件：`ui.ButtonBase`、`ui.CheckboxBase`、`ui.SwitchBase`、`ui.RadioBase`、`ui.TabsBase` 等「Base」不带外观，自带焦点、键盘、无障碍语义。`Selected(bool)` 会强制涂 accent 底色，想要「弱高亮」就用 `Checked(bool)` + 自设背景。
- 主题：`c.SetTheme(&theme)` 改整窗（在 `ui.View` 函数开头调用）；`ui.Themed` 只对子树生效。`editor.DefaultTheme(*ui.Theme)`、`markdown.DefaultTheme(*ui.Theme)` 从窗口主题派生，改 `ui.Theme` 的 Surface/Border/Accent 会连带影响控件。
- 编辑器：`editor.State` 的 `Theme`、`Font`、`SoftWrap`、`Placeholder`、`OnInput`、`FitContent`、`ScrollY/SetScrollY`、`LineTop`、`ScrollTo`、`Selection/SetSelections`、`Run(Command)`。`Command` 含 `Find`、`FindNext`、`FindPrevious`、`FindReplace`。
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
- **parser 的块 End 不含行尾**：表格块 `End` 停在最后一个单元格，混合模式切块时要把尾部 `|`、空白扩回来，否则渲染出一个孤立的 `|`。
