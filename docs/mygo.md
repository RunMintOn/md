# MyGo：补丁、API 事实与踩坑

本项目用固定版本的 MyGo（`go.mod`）做原生 UI，不套 WebView。本文件记录凡是改 UI 代码都用得上的结论。`AGENTS.md` 的构建机制一节是入口，这里给细节。

2026-11-25 核对 GitHub Releases 和 Go 模块代理，仓库固定到稳定版 `v0.10.0`。升级时按下文核对源码补丁。

## 补丁机制（`scripts/prepare-mygo.py`）

`make test` / `make app` 先跑该脚本，重建 `.build/mygo` 模块副本，应用补丁后再生成 `.build/editor.mod`、`editor.sum`（含 `-replace`）。所有编译都带 `-modfile=.build/editor.mod`。

已打的补丁：

| 文件 | 内容 | 作用 |
| --- | --- | --- |
| `ui/editor/diffview.go` | `readOnly: old \|\| !d.Editable` → `readOnly: !d.Editable` | 让 Diff 左侧可编辑 |
| `ui/editor/diffmodel.go`、`diffside.go`、`difflayout.go`、`view.go` | 按绘制的行计算词级差异，批量测量换行高度 | 加快粘贴大量文本后的更新 |
| `ui/editor/lexers.go`、`syntax_test.go` | Markdown lexer 把 `#`、强调定界符、反引号和链接 `[]()` 切成独立 token，测试期望同步切分 | 标点和正文可分别着色 |
| `ui/markdown/view.go` | `Options.ObserveBlock`、`Options.DecorateSpans` 两个回调 + 调用点 | 阅读模式跳转定位、搜索高亮 |
| `ui/markdown/code.go` | 代码块按 chunk 应用 `DecorateSpans` | 高亮能落进代码块 |
| `ui/markdown/image.go`、`spans.go`、`view.go`、`table.go`、`copy.go` | 段落内的图片复用行内对象和异步图片缓存 | 在同一段落中显示文字和图片 |
| `ui/markdown/theme.go`、`view.go`、`table.go` | 可选的标题字体和横线表格 | Preview 主题可指定标题字体 |
| `ui/editor/diffview.go`、`diffparts.go`、`diffside.go` | 分栏纸头、间距、折叠区间的分栏宽度及空缺行背景 | 共用 Diff 滚动、编辑和拖动手柄，折叠条各自收在纸内 |
| `ui/editor/state.go`、`editor.go`、`build.go`、`parts.go`、`find.go` | 外置查找条、源码命中范围 | 纸头下方放置原生查找条。分栏预览使用与源码相同的一套命中 |
| `ui/editor/state.go`、`editor.go`、`paint.go` | 文本边距、当前行边缘标记、圆角选区与背景、绘制光标滑行 | 排版正文列，同时把滚动条留在边缘。保留真实光标位置给命令与输入法 |
| `ui/editor/state.go` | `MinLineNumberDigits` | Mixed 的行号宽度随实际位数变化，其它编辑器沿用三位最小宽度 |
| `ui/editor/{state,editor}.go` | `ScrollEndViewportFraction` | 文档编辑区滚到底时留出半屏 |
| `ui/markdown/view.go`、`code.go` | `Options.DecorateSourceSpan` | 用段落的复制映射和代码行的源码偏移画分栏命中 |
| `ui/editor/{state,editor,display,paint,line_images}.go`、`ui/markdown/image.go` | `State.LineImages` 和共享图片缓存 | Mixed 图片与源码共用滚动和可见行布局 |
| `ui/colorpicker.go`、`api_gen.go` | `ColorWell` 的不透明模式 | 主题色取色保留 HSB、色值和色板，透明度固定为 100% |

所有补丁都经 `replace()` 校验匹配次数，**匹配串必须和上游源码逐字节一致**，命中数不为 1 会直接报错退出。

新增的 Go 文件（如 `ui/editor/line_images.go`）放在 `scripts/mygo_line_images.go.txt`，脚本 `chmod u+w` 后复制进包目录。`.build/mygo` 是只读模块副本，不能直接往里写文件；`.txt` 已列入 `Makefile` 的 `.build/editor.mod` 依赖，改它即触发重建。

**坑：`go build -overlay` 只能新增 `.go`。** 新增 `.m` 会失败：cgo 把相对文件名原样交给 clang，overlay 不参与，报 `clang: error: no such file or directory`。临时 Objective-C 只能先写进包目录，编完删掉。诊断用 Go 文件用 overlay 挂在 `.build` 下即可，不污染工作区。

## 升级 MyGo

1. `go get github.com/egoist/mygo@vX.Y.Z && go mod tidy`。
2. `python3 -B scripts/prepare-mygo.py`：报错即指出失效的补丁文件和首行匹配串，按上游新代码重写该段。
3. `make test`，再跑 `docs/mygo.md`「专项验证」里的 MyGo 自带测试。上游 `TestTokenizers` 的 Markdown 用例依赖我们的 lexer 补丁，脚本会一起改写它。
4. `make dogfood` 看真实窗口，然后按 `docs/dogfood.md`「安装」换包。

**坑：`.build/mygo` 是模块副本，目录只读。** `shutil.copytree(dirs_exist_ok=True)` 往已存在的只读目录写新文件会 `PermissionError: Errno 13`。脚本现在先递归 `chmod u+w` 再 `rmtree` 重建，所以换版本不必手动清理，也不会残留上游已删的文件。

补丁的适用条件：

- Diff 补丁把 `hunkWords` 换成 `{offset, rows}`，行内差异在 `wordsAt` 按绘制的行惰性计算并缓存。`alignBySimilarity` 只在行长不相等且 `short <= 4096/(long-short+1)` 时调用，与原判断等价。`difflayout.go` 里 `pairing()` 的调用只取 `offset`。
- `wrapLinesNow` 依赖 `view.heights.wraps.known` 与 `text.EachLine`。纯文本批量测量换行，带样式、替换、行内提示或制表符的行走上游 `wrapLineNow`。`canBreak` 和 `isWordRune` 对 ASCII 使用等价的快速判断，保留上游 Unicode 换行规则。
- 行内图片复用 `copy.go` 里原本给行内公式用的对象机制。`Options.InlineImageWidth` 由 `main.go` 按分栏宽度传入，0 表示窗口宽度。窄列（引用、列表、表格单元格）在 `inlineImageWidth` 里收缩。段落缓存键里包含宽度和等待图片的加载状态，图片加载完成后自动重建。
- `DecorateSpans` 用于查找高亮，`reading.go::highlightMatch` 跳过 `ObjectWidth != 0` 的 span，避免把行内对象切断。`DecorateSourceSpan` 是它的互斥替代：两者同时设时段落只走源码版（因为 `DecorateSpans` 已会把 spans 切碎，与 `para.marks` 不再一一对应），代码块仍走 `DecorateSpans`。
- 分栏查找用 `State.BuildFindBar` 构建源码查找条，后续才读取 `CurrentFindMatch` 和 `VisitFindMatches`。后两者读本帧查找的字节区间，依赖按源码顺序排列的结果。渲染侧把 `para.marks` 与原始 span 一一对应，替换样式时保留文字与行内对象的顺序。代码块按 `Document.Line` 的起点推进源码偏移，带合成缩进的行保守跳过高亮。
- `SmoothCaret` 的不变量：光标逻辑位置必须即时。滑行只在单个空选区、`CursorShape == CursorBar`、编辑器有焦点、无输入法组字、系统未要求减弱动态时生效（`paint.go` 里 `f.glideCaret`）。鼠标主键按下时 MyGo 立即设置 `gesture.active`，即使只是单击。字符选择手势仍可滑行，拖出非空选区时立即跟随指针。`caretMotion` 在画布矩形、`scrollX/Y` 或 `textX` 变化时重置。同一视口内长距离点击也可滑行。绘制走 `paintMovingCaret`，缓动 75 ms、三次 ease-out。键入目标、滚动定位和输入法候选框始终读 `sels`。
- `paintSoftSelection` 依赖 `l.ascent`、`l.descent` 与 `rowHeight`：行内代码和选区因此比整行矮，`fillRange` 的整行高涂法不再适用于这两处。改行高或字体时要一起看这两个值，凭 `lh` 直接居中会让圆角压到文字。
- `ExternalFindBar` 只做两件事：`build.go` 与 `paint.go` 不再自动构建/测量浮层，`buildFindBar` 拆出 `drawFindBar` 供 `BuildFindBar` 复用。编辑器仍在 `View` 里处理 Cmd+G 与 `Cancel`，所以查找框失焦（如点回正文）后快捷步进仍有效。
- 排版与取色相关的补丁统一由 `scripts/mygo_views.py::patch_editor_paint` 打进 `ui/editor/{state,editor,paint}.go`（原函数名 `patch_active_line`，已改名，grep 旧名不会命中）。加四个默认关闭的选项：
  - `GutterActiveLine` 去掉正文里的当前行整块底色，保留当前行号的提示；关闭行号时只在光标所在的**显示行**（`caretInRow` 比对行内行号）旁画 2 点短线。整行底色涂满的写法见 `paintLine` 的 `!ed.o.gutterActiveLine` 分支。
  - `TextInset` 设 `textX = max(gutterW+pad, TextInset)`，换行宽度留出同量右侧空间（`max(trackWidth+4, TextInset)`），滚动条仍在纸边。**有行号时不起作用**，`gutterW` 已大于常用值。
  - `RoundedSelection` 让选区走 `paintSoftSelection`：矩形按文字高度收窄 2 点、竖直居中、圆角 `min(4, W/2)`，行尾换行用小方块补一格。
  - `SmoothCaret` 只滑行**绘制**位置，见下方不变量。
  - `TextBackground` 新增 `Rounded bool`，同一个 `paintSoftSelection` 画行内代码底色。
- Diff 的 `SplitDecoration` 只作用于分栏。修改间距时，侧栏布局、绘制宽度、手柄和键盘步进共用 `d.split.gap`。折叠行与查找控件的覆盖层以纸头底部为坐标原点。

纸堆版新增的补丁都靠逐字节匹配，上游一改就报错退出，按报错给出的文件与匹配串重写即可：

- **`markdown/theme.go` + `view.go`：`HeadingStyle.Font`**。结构体加字段；`defaultBlock` 的 Heading 分支在 `h.Font != ""` 时写 `s.font`。空字符串继承正文，现有主题不受影响。
- **`markdown/theme.go` + `table.go`：`TableRulesOnly`**。去掉网格外框与竖线，列宽乘 `max(1, viewport/content)` 铺满正文列。视口宽度在 `scroll.Draw` 里比对，差超过 `0.25` 点才 `c.Invalidate()`，防每帧重绘。**先画一帧才知道视口宽度，首帧按 scale=1 布局**，截图与断言要等第二帧。
- **`editor/diffview.go`：`DiffSplitDecoration`**。`Gap` 进 `widths`（`free := w - gap`）、`room` 与手柄宽度，`HeaderHeight` 从 `eds[i].layout` 的可用高度里减去，`Handle` 的 `Left` 用 `(grip-gap)/2` 补正。分隔行与查找栏放进 `Top(header)` 的 `Clip` 覆盖层，坐标仍相对文本视口。分栏纸的圆角、背景与标题由 `Pane` 和 `Header` 回调构建。
`State.LineImages` 把图片作为源码行下方的编辑器块参与高度计算。`Options.Image` 和 `CachedImage` 让 Mixed 与 Preview 共用同一份异步加载结果。

- **`heights.setBlocks` 按切片身份判断是否需要重排**（比较 `&blocks[0]` 与上次的 `src`）。`imageLayout.update` 在宽度、行数或图片列表变化时 `make` 一块新 storage 再返回，复用旧切片会让改了尺寸的图片沿用旧高度。
- `line_images.go` 的 `blockImage` 在 `paint.go` 里由编辑器自己绘制，不经过 `decor`。为此 `paintLines` 与 `paintBlock` 去掉了 `ed.o.decor == nil` 的提前返回，Diff 路径仍走 `decor.paintBlock`。
- 图片宽度取布局期的换行宽度 `ww`（已扣除行号与滚动条），高度上限由调用方的 `MaxHeight` 决定。改 `TextInset` 或行号宽度后图片宽度会跟着变，不需要单独同步。

不要在 `.build/mygo` 手改：每次 `make` 都会被脚本覆盖。也不要改 GOMODCACHE，`go test -overlay` 无法覆盖那里（Go 直接拒绝），复制 + modfile 是唯一可行方案。

## 专项验证

`make test` 覆盖分栏中的行内图片和大纲交互。可用以下命令验证 MyGo 的 Diff 和 Markdown，并复测粘贴开销。

```sh
go test -modfile=.build/editor.mod github.com/egoist/mygo/ui/editor
go test -modfile=.build/editor.mod github.com/egoist/mygo/ui/markdown
go test -modfile=.build/editor.mod -run '^$' -bench '^BenchmarkDiffPaste$'
```

离屏测试中，升级后粘贴两万行约 53–54 ms（另一侧为空）或 32 ms（另一侧已有两万行）。升级前同机约 31–41 ms 或 29 ms。真实窗口粘贴尚未计时。

## 常用 API 事实

- 窗口：`mygo.NewWindow(WindowOptions{TitleBarStyle: mygo.TitleBarHiddenInset, TrafficLightPosition: &mygo.Point{X, Y}, StateKey})`。隐藏标题栏后页面自己画标题栏，`c.TitleBar()` 给出 `{Height, Left, Right}`（红绿灯占位），`.DragWindow()` 让区域可拖动窗口。
- `Window.SetDocumentEdited(bool)` 会显示/隐藏关闭按钮里的原生未保存圆点，并触发 traffic light 重排。文档有改动就必须调，不要自己画圆点。
- `mygo.App.Path(mygo.PathUserData)` 是唯一的用户数据目录入口；`mygo.App.RecentDocuments()` / `AddRecentDocument` 维护最近文件（`RoleOpenRecent` 菜单自动填）。**坑：`mygo/session.go` 讲的是 WebView 的站点数据会话，和应用会话恢复无关。** 窗口位置由 `WindowOptions.StateKey` 持久化。
- 菜单：`mygo.NewMenu` + `{Role: mygo.RoleOpenRecent}` 等 Role 自动带标签和快捷键。自定义 `Accelerator` 只在形如 `CmdOrCtrl+X`、单字符或具名键（Enter/Tab/Up/F11…）时被 darwin 后端识别，`Plus` 不是合法键名，用 `CmdOrCtrl+=`。
- 手势与拖放：`ui.Drag(value)`、`ui.DragOver[T](el)`、`ui.Drop[T](el)` 做元素间拖拽（标签排序）。文件拖入用 `el.DroppedFiles()`、`el.FileDragOver()`；与内部拖拽的 `flagDraggable` 不冲突。
- 自绘控件：`ui.ButtonBase`、`ui.CheckboxBase`、`ui.SwitchBase`、`ui.RadioBase`、`ui.TabsBase` 等「Base」不带外观，自带焦点、键盘、无障碍语义。`Selected(bool)` 会强制涂 accent 底色，想要「弱高亮」就用 `Checked(bool)` + 自设背景。
- 颜色控件：`ui.ColorPicker(c, &color)` 是 AppKit 风格的取色面板（色相滑条 + 饱和度/明度方块 + hex 输入 + 常用色块），`ui.ColorWell(c, &color)` 是点击弹出它的色块。两者都自带焦点、方向键与无障碍语义，做主题色一类别自绘取色器。单值滑杆用 `ui.Slider(c, &v, lo, hi)`。
- 主题：`c.SetTheme(&theme)` 改整窗（在 `ui.View` 函数开头调用）；`ui.Themed` 只对子树生效。`editor.DefaultTheme(*ui.Theme)`、`markdown.DefaultTheme(*ui.Theme)` 从窗口主题派生，改 `ui.Theme` 的 Surface/Border/Accent 会连带影响控件。
- 编辑器：`editor.State` 的 `Theme`、`Font`、`SoftWrap`、`Placeholder`、`OnInput`、`FitContent`、`ScrollY/SetScrollY`、`LineTop`、`ScrollTo`、`Selection/SetSelections`、`Select`、`Insert`、`CursorPos`、`Run(Command)`。`Command` 含 `Find`、`FindNext`、`FindPrevious`、`FindReplace`。
- 改文本与撤销：直接调 `Buffer.Edit(...)` 不会把当前选区记进撤销步骤，撤销时按编辑范围映射已有选区，**落在被替换范围里的端点会被推到该范围的末尾**。所以「整行替换」会让选区从行首跳到行尾，紧接着的 `⌘B` 就写进正文中间。改一行时只替换新旧内容的公共前缀与后缀之间的差异字节（见 `format.go` 的 `commonPrefix` / `commonSuffix`）。`State.Insert` 走编辑器自己的粘贴路径，会记录选区。
- 行内显示：`State.SetInlays([]Inlay)` 插入显示提示。`State.SetReplacements([]Replacement)` 用 `Text` 替换源码范围的显示内容，源码偏移、复制和撤销仍基于原内容。`State.VisibleLines()` 返回的是**上一帧排版**出的可见行范围，大跳之后会落后于实际视口；依赖它决定「要不要渲染」时，范围变化后调一次 `c.Invalidate()` 补帧。
- 截图：`Window.CapturePage()` 返回 PNG，对 `Content` 窗口会重画一帧再取。**离屏或被遮挡的窗口不会自行推帧**，需要推进布局时就把 `CapturePage` 当作「再画一帧」用；`ScrollState.ScrollTo` 仍需多帧，不能靠它收尾。
- 系统默认应用：`NSWorkspace.setDefaultApplicationAtURL:toOpenContentType:`（macOS 12+）。系统可能异步请求确认。完成后用 `URLForApplicationToOpenContentType:` 回读实际关联。
- Dock 重开：`App.OnActivate` 接收 AppKit 的 `applicationShouldHandleReopen:hasVisibleWindows:`。已有主窗口时调用 `Show()`，用 `NativeHandle()` 给主窗口保留原有 `collectionBehavior` 并追加 `NSWindowCollectionBehaviorMoveToActiveSpace`。
- 滚动：`ui.Scroll/ScrollHorizontal(...).TrackScroll(&ui.ScrollState)`，`ScrollState.Y`、`MaxY` 可读可写；元素 `ScrollIntoView()` 在下一帧滚动一次，**每帧调用会锁死滚动**。
- 输入：`ui.TextInput` 的 Enter 不会被 `Shortcut` 看到。要在输入框里处理 Enter，用 `OnTextKey(func(k ui.TextKey) bool)`（`k.Text()` 读当前文本）。同一帧里 `Shortcut(Shift,…)` 必须先于 `Shortcut(0,…)` 判断，否则无修饰键的分支吞掉带 Shift 的按键。
- 测试：`ui.NewTester(viewFn, w, h)`，`Find(label)` 返回的是**元素 label**（`Text`/`Label`/`Tooltip`），重叠文本会命中最后一个；`Click` 按 label 中心点击，越界会报错。`view.Type()` 会把文本发给有焦点的输入。
- 表格渲染：`markdown.Theme.TableMaxColumn` 是列宽上限（em），`TableCellPadding` 控制内边距；窄面板要缩这两个值，否则表格溢出。
- 间距与圆角：`Padding/Margin(v...)` 是 CSS 写法，1 个值是四边、2 个是垂直/水平、**3 个是上/水平/下**、4 个是上右下左。`Radius(v...)` 同理，4 个值是左上、右上、右下、左下，可以只圆一个角。
- 描边：`Border(width, color)` 画在元素边缘内侧且**占位**，子元素与内边距都被它挤进去 1 点。只画部分边用 `BorderWidth(top, right, bottom, left)`，例如分隔线 `BorderWidth(1, 0, 0, 0)`，颜色另用 `BorderColor` 设。
- 绝对定位与圆角：`Absolute()` 子元素跟着父元素 `Clip()` + `Radius` 一起被裁。想把角标贴在纸的右下角且与纸的圆角吻合，给角标自己设 `Radius(10, 0, paperRadius, 0)`，不要指望裁切兜住外角。
- `Tooltip(s)` 的气泡用 `theme.inverse()`：深色界面里是浅底深字的系统样式气泡，颜色跟随系统外观而不是应用主题。它同时写入 `Description`，所以别在可见文字旁再挂一次同名提示。提示气泡压在相邻行上，只有信息不重复时才值得挂。
- `Theme.SurfaceHover/SurfacePressed` 是从 `Surface`（本应用里是纸张色）派生的。桌面层控件用它会出现近黑方块，桌面上的悬停底色改用 `Theme.Text.Alpha(.06)` 与 `.11`，浅纸内效果不变。

## 已踩过的坑

- **`view.styled` 在 v0.10.0 恒为真**：它由主题 token 的 Bold/Italic 得出。判断某行是否真的要 shaping／带样式，用 `v.hl != nil && v.styled`；只看 `v.styled` 会让纯文本批量换行测量全部退回逐行 shaping。
- **`synctest.Test` 里不要用 `view.Frame()` 等异步图片加载。** `Frame` 会一直推进到没有待办帧，而图片 goroutine 完成后 `Services.Invalidate` 又请求新帧，测试会挂到 `go test` 的 10 分钟超时，堆栈停在 `synctest.Run`、`TestMixedShowsImageBelowEditableSource`。改用普通 `t.Run`，`time.Sleep` 轮询 `d.opts.CachedImage(url)` 后再 `view.Frame()`。
- **`ui.Tester` 不吃窗口级快捷键。** `⌘1` 等视图切换在 `workspaceShortcuts` 与菜单里，`view.Key(ui.Cmd, ui.Key1)` 不会切视图，断言前会一直停留在 Mixed。测试里用 `view.Click("Source")` 或直接调 `setMode`。
- **`ui.Tester` 自己判连击**：`Click` 与 `ClickAt` 走同一个 click counter，短时间同一位置连点会变成双击（选中一个词）甚至三击（选中整段）。先 `view.Click("Mixed")` 再在同一按钮位置 `ClickAt` 断言光标会失败。测试里直接调应用的 `setMode(...)` 切视图，`NewTester` 之后再打点。
- **`SetReplacements` 的折叠范围里点击**：`fromDisp` 把范围中间的显示位置映射回源码起点，所以点折叠后的列表文字，光标落在该范围开头；行内靠后的位置按显示列近似，可能与源码列有偏差。断言用上界（`Col <= len(前缀)`）而不是精确值。
- **`ui.SVG` 不画 SVG `<text>` 与 marker**：Pele 输出必须先光栅化（见 `AGENTS.md` 渲染一节）。
- **AppKit 不支持 CSS 变量与样式表**：`renderer/pele.js` 必须内联展开 `var(--pele-*)`，否则全黑或透明。
- **`.Menu(...)` 的视觉**：在按钮上开菜单会画成带下拉箭头的筛选器样式，连续摆放时底色会粘连。密集工具栏不要用菜单按钮，改成直接动作。
- **隐藏标题栏下 traffic light 位置**：`TrafficLightPosition.Y` 影响 `c.TitleBar().Height`。当前 `{X: 16, Y: 11}` 让 12 点直径的三枚按钮在 36 点行内垂直居中（真窗口截图复核）；改完必须看 `TitleBar().Left` 是否仍留够左侧空间，以及两行顶栏时第二行是否压在按钮带下面。
- **`Tooltip` 的浅底气泡与深色界面**：`inverse()` 取的是系统观感，深色纸面下仍出浅底气泡。它是 MyGo 的统一观感，不是主题没生效；嫌扎眼就去掉提示而不是改颜色。
- **`editor.LanguageFor(path)` 对未知扩展返回 nil**：`SetLanguage(nil)` 是纯文本。判断「是否 HTML」要比对 `LanguageFor("file.html")` 的指针，别用扩展名字符串比较散落各处。
- **macOS 按文件名缓存包内图标**：换掉 `Contents/Resources/AppIcon.icns` 后 Finder 与 Dock 仍出旧图。改文件名 + 递增 `CFBundleVersion` 才生效，运行时再显式设置 `NSApp.applicationIconImage` / `NSDockTile` 兜底。细节见 `docs/ui.md`「应用图标与 Dock」。
- **自定义 `NSApp.appearance` 后 `c.Theme().Dark` 不再反映偏好**：Light/Dark 设置要在自己画根视图时按偏好选样式。
- **元素必须建在父容器的 `Children` 回调里。** 在回调外直接 `ui.TextInput(...)`，元素会挂到外层容器上：标签里的就地改名输入曾因此挂到 tab strip，输入框跑到标签之外并把整行布局带乱。修正方式是把输入包进 `region.Children(func(){ … })`。`TestDoubleClickTabRenamesAndEnterCommits` 守着这个位置。
- **带 Shift 的标点或数字做菜单加速键时，实际匹配未验证。** `keyEquivalent` 只认单字符与具名键，`⇧⌘[`/`⇧⌘]`、`⇧⌘.`、`⌥⌘1–6` 这类组合只断言过字符串。真窗口验收先按 `⇧⌘[`，失配就换成不带 Shift 的键或改用可命名的键。
