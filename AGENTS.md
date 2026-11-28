# md — 实现说明

独立 macOS Markdown 编辑器，MyGo 原生 UI。无 WebView、无 Node 运行时依赖。需求范围见 `SPEC.md`，使用说明见 `README.md`。

- 改界面、控件、配色：先读 `docs/ui.md`。对照画板或改纸面配色、统计和默认应用时，再读 `docs/paper-ui.md`。
- 改 MyGo 相关代码、升级依赖、用到陌生 API：先读 `docs/mygo.md`（`prepare-mygo.py` 的补丁清单与失效条件、可用 API 事实、踩坑）。
- 查看真实窗口时先读 `docs/dogfood.md`。应用改动验证通过后，直接按其中的安装步骤更新 `~/Applications/md.app`，无需再次确认。
- 预览里图片、公式与查找高亮共用行内对象与 `DecorateSpans` / `DecorateSourceSpan`，改其中一处先读 `docs/mygo.md` 的补丁适用条件；Diff 粘贴性能用 `BenchmarkDiffPaste` 复测。
- 改窗口、桌面（Space）、Dock 唤出与焦点相关的行为：先读 `docs/spaces.md`（`MoveToActiveSpace` 的取舍、已验证的失败改法、桌面取证手法）。
- 改 README、截图素材、许可证或往 awesome-mygo 提收录：先读 `docs/publishing.md`（公开仓库现状、截图生成命令、对方 catalog 的硬性规则与踩坑）。
- 改动界面后要对照画板，照 `docs/paper-ui.md`「画板」的取图与 `.build` overlay 取样流程，不要往仓库加临时截图测试。

## 入口

```sh
make test          # Go 测试（构建产物 + 原生视图 + 渲染器）
make app           # dist/md.app
make dogfood       # 开发版真窗口，临时文档与截图落在 .build/dogfood.*
MD_EDITOR_SCREENSHOTS=$PWD/.build/screens make test   # 额外导出原生视图 PNG
```

依赖：Xcode CLT、Go（版本见 `go.mod`）、Node（`package.json`）、Python 3（构建脚本）。

## 构建机制（改依赖前必读）

- `scripts/prepare-mygo.py` 把固定版本的 MyGo 复制到 `.build/mygo` 并应用[补丁](docs/mygo.md)。新增的 Go 文件以 `scripts/mygo_line_images.go.txt` 这类模板放进包里。编译统一用 `-modfile=.build/editor.mod`。
- 不要改 GOMODCACHE。`go test -overlay` 无法替换 GOMODCACHE 下的文件（Go 直接拒绝），必须用复制 + modfile 方案。
- `.build/`、`dist/`、`assets/*.js` 不进版本库；`assets/` 由 `npm run build`（esbuild）生成并 `go:embed`。
- **坑：在仓库根 `go build ./...` 会落一个 `md-editor` 二进制**（包名来自目录名），进 `git status` 的未跟踪列表。补编译检查后把它 `trash` 掉，或只用 `make test` / `make app` / `go vet`。

## 渲染：Pele 与 MathJax

- Mermaid：Pele 1.13.0（`renderer/pele.js`）→ SVG → AppKit 光栅化。**不重写为 Go**：发行包约 734KB JS，JavaScriptCore 直接可用，重写要复刻布局与语法解析。
- 公式：MathJax 3.2.2 + `liteAdaptor`（无 DOM）输出 SVG，`renderer/math.js` 返回 `[svg, width, height, depth]`；行内公式按 `ex = size/2` 缩放。
- JS 与 SVG 处理在 `render_darwin.go`（CGO 调 JavaScriptCore）、`raster_darwin.m`（NSImage → PNG）。
- **坑：AppKit 不解析 CSS 自定义属性和样式表。** Pele 输出大量 `var(--pele-*)`；`renderer/pele.js` 必须把变量内联展开并删除样式声明，深色模式显式覆盖调色板，否则图形全黑或透明。
- **坑：`ui.SVG` 不绘制 SVG 文字与 marker。** 直接显示 Pele 输出会丢标签和箭头，所以先光栅化为 Bitmap。光栅图显示宽度用 AppKit 的 `image.size.width`（DIP），不是像素宽，否则 Retina 下放大一倍。
- **坑：原生 SVG 渲染不认 `tspan` 的定位。** Pele 把折行的标签写成多个带 x/y 的 `<tspan>`，原生渲染会叠成一行，长中文标签因此跑出节点框并被画布裁掉。`renderer/pele.js` 在返回前把带定位的 `tspan` 拆成各自绝对坐标的 `<text>`，`TestMermaidWrappedLabelsStayInTheirNodes` 盯住这条。
- 缓存：`drawing.diagrams` / `formulas` 以源码为键，超过 48/256 项整体清空。

## 文档与视图模型

- 一个 `document` 持有一个 `editor.State`（MyGo 原生代码编辑器，Markdown 语言）；源码、Mixed、预览、分栏共用同一份 Markdown 源与同一份选区。
- 四种视图：源码、混合、预览、分栏（`main.go` 的 `sourceMode`…）。分栏用 `ui.SplitPercent`，滚动同步按源码实际内容的滚动比例写 `ScrollState.Y`。
- 预览文本缓存：`document.markdown()` 按 `Buffer.Version()` 缓存字符串，预览每帧都取它，避免重复转换全文。

## 混合编辑（`mixed.go`）

- 改 Mixed 的标题、语法着色或图片位置前，读 `docs/ui.md` 的 Mixed 一节。Mixed 与 Source 共用 `editor.State`，图片是源码行下方的编辑器块（`State.LineImages`），规则见 `docs/mygo.md`。
- 预览排版参数、进入/离开预览的滚动与选区恢复在 `docs/ui.md`。空状态一律留白，不要加复述状态的提示文案。
- 设置窗口、外观与偏好持久化在 `settings.go`，值写 `PathUserData/settings.json`。

## 文件与图片

- **坑：图片路径改写不能用正则扫全文。** 必须用 `parser` 遍历 `parser.Image` inline 与引用定义行（`[id]: path`），否则会改到行内代码与围栏代码里的示例。入口是 `document.go::rewriteImageTargets`，`rebaseImages` 与重命名都走它。`TestSaveAsRebasesImagesOutsideCode` 覆盖。
- 图片链接保持 UTF-8 原样（`markdownPath`），只有空格与括号才用 `<…>` 包裹。用 `url.URL.String()` 会把中文目录写成百分号转义，正文里看起来像乱码。旧文档里的 `%E8…` 仍能读取。
- 粘贴图片：剪贴板 PNG 走 `transfer.PNG`，JPEG 需尝试 `"image/jpeg"` 与 `"public.jpeg"`；先存 `pending` 供预览，保存时写入 `<文件名>.assets/` 并改写为相对路径。
- 冲突保护：保存前比对磁盘内容与上次读入内容；保存后 `MarkSaved()`。窗口关闭与退出走 `OnBeforeQuit` / `OnClose` 的草稿确认，异步面板期间 `busy` 标记避免重入。
- 原生对话框（`files.go`）在后台 goroutine 里跑，回到主线程才改文档状态。

## 工作台（`workspace.go` / `toolbar.go` / `find.go` / `reading.go`）

- 桌面顶两行各 36 点：第一行窗口按钮、大纲开关、视图切换、折行、查找、保存、打开，第二行标签与新建。文档纸没有纸头，统计是右下角浮标的角标。视觉取值见 `docs/ui.md`。
- `tab.setMode` 是唯一视图入口，记录 `lastEdit`、阅读位置与选区以便预览往返。
- 源码、Mixed、分栏共用一套源码查找；整页预览用 `readingState` 的 parser 索引，配 `Options.ObserveBlock` / `DecorateSpans` 定位与高亮，不切回源码。分栏把命中用 `DecorateSourceSpan` 映射到渲染文字。检索入口是 `find.go`。
- 键位只在 `shortcuts.go` 定义一次：常量给菜单，`shortcutGroups` 给设置里的 Shortcuts 页，`keycaps` 统一写成 `⇧⌘T`。新增快捷键时改这里，不要另写一份。`⌘K` 已让给链接，MyGo 的折叠和弦不再可达。
- 恢复关闭的标签走 `application.closed`（`workspace.go::rememberClosed` / `reopenClosed`），上限 20，选 Don't Save 的草稿不入栈。重命名在 `rename.go` 与 `document.rename`，`<旧名>.assets` 跟着改名并改写正文链接。
- 会话恢复写 `PathUserData/workspace.json`，记录已命名文档、标签顺序、视图、滚动、选区与缩放。偏好设置写 `PathUserData/settings.json`，两者都在 `PathUserData` 下。
- 高亮按语言分流：HTML 走 HTML 语言与 `htmlSource` 主题，其余走 Markdown。`.html` 曾误用 Markdown 高亮，整行标签刷成同一块亮绿。
- 细节、色值与决策原因见 `docs/ui.md`。

## 未验证（不要当成已通过）

上一版已在真实窗口跑通打开、编辑、Mixed、预览往返与保存（MyGo `v0.10.0`）。纸堆版的离屏结果、Diff 粘贴基准和安装状态见 `docs/paper-ui.md`「验收与安装」。

`be28334` 已于 2026-11-28 换入 `~/Applications/md.app`，签名、与 `dist` 的二进制 `cmp`、隔离 HOME 的启动窗口都核对过。同日完成真窗口走查，发现的三处缺陷（Mixed 跳转后不出图、状态条留旧提示、行级 Format 撤销后选区跑偏）已修，当晚把含修复的构建（`d2deecb`）也换入安装版。结论与仍需人工确认的部分见 `docs/backlog.md`「真窗口走查」与「遗留」。

- 启动台图标已在本机安装版验证并刷新缓存；与其他 Dock 邻居的并排观感仍需人眼判断，见 `docs/dogfood.md`「安装版验证」。
- `Default Apps` 已离屏验证逐项设置、取消后保留恢复记录和跨重启恢复。系统确认与 Finder 双击待真机验证。
- Dock 跨桌面唤出已验证（2026-11）：在另一普通桌面点 Dock，原窗口移动到当前桌面，标签与草稿保留。代价是切回该桌面时前台可能被别的应用拿走，原因、已验证的失败改法与未尝试的私人 API 路线见 `docs/spaces.md`。
- 系统保存/打开面板、Finder 双击与「打开方式」、真实剪贴板粘贴。
- 真实 Finder 拖放、中文输入法、触控板滚动的真实手感与大文件（MB 级）性能。
- 菜单键位（`⇧⌘[`/`⇧⌘]`、`⌃⌘←→`、`⌘⇧7/8/9`、`⌥⌘1–6`、`⌘⇧.`、`⌘K`、`⌥⌘W`、`⇧⌘O`、`⇧⌘T`、`⇧⌘D`、`⇧⌘R`）已于 2026-11-28 在真窗口逐个按过，全部生效。带 Shift 的标点最容易在 NSMenuItem 上失配，新加键位时仍要复测，失配的改法见 `docs/mygo.md`「已踩过的坑」。
- 标签双击改名与 Esc 取消已过真窗口，真实指针悬停态与标签拖拽未走查。
- Mixed 里的 Mermaid 已在真窗口看过（浅色、深色、滚入滚出、跳转）。大图与十几个围栏同屏的性能未测。
- 本轮按组件对齐的界面只过了离屏断言：大纲两态、分栏查找与预览命中、标签悬停/拖放/溢出、Diff 行数与折叠都未在真窗口走查。
- 收尾时一次 `make test` 收到 `SIGTRAP`（故障线程 `JSC Heap Collector Thread`），后续七次复测全通过，原因未定。复现步骤见 `docs/paper-ui.md`「下次验证与安装」。
- 公式在多行块、复杂 TeX（`\begin{align}` 等）未逐一验证。
- 光标滑行的真实手感、圆角选区与行内代码底色的 Retina 观感待真窗口走查。Mixed 的 MarkEdit 排版和图片预览用离屏测试验证。
- 两行顶栏与纸张改版（同一天）过了 `make dogfood` 的深色真窗口：两行 36+36、纸 8 点内缩与 9 点圆角、右下角统计角标、大纲 168 列、620 宽窄窗。未走查：浅色外观真窗口、真指针悬停与标签拖放、角标悬停提示、520 点最小宽度下的挤压、角标下沿点击是否会落在角标上而不是正文。
