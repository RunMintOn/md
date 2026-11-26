# md — 实现说明

独立 macOS Markdown 编辑器，MyGo 原生 UI。无 WebView、无 Node 运行时依赖。需求范围见 `SPEC.md`，使用说明见 `README.md`。

- 改界面、控件、配色：先读 `docs/ui.md`（设计令牌、工具栏与标签栏规则、Mixed/预览/设置、已确认的产品决策）。下一版「纸堆」界面已定稿但未落地，动手前读 `docs/paper-ui.md`（悬浮纸、四套皮肤、可拖主题色、字数与 token、默认应用重做的决策与取值）。
- 改 MyGo 相关代码、升级依赖、用到陌生 API：先读 `docs/mygo.md`（`prepare-mygo.py` 的补丁清单与失效条件、可用 API 事实、踩坑）。
- 查看真实窗口或更新本机安装版时读 `docs/dogfood.md`。应用改动验证通过后，按其中的安装步骤更新 `~/Applications/md.app`。
- 预览里图片、公式与查找高亮共用行内对象与 `DecorateSpans`，改其中一处先读 `docs/mygo.md` 的补丁适用条件；Diff 粘贴性能用 `BenchmarkDiffPaste` 复测。

## 入口

```sh
make test          # Go 测试（构建产物 + 原生视图 + 渲染器）
make app           # dist/md.app
make dogfood       # 开发版真窗口，临时文档与截图落在 .build/dogfood.*
MD_EDITOR_SCREENSHOTS=$PWD/.build/screens make test   # 额外导出原生视图 PNG
```

依赖：Xcode CLT、Go（版本见 `go.mod`）、Node（`package.json`）、Python 3（构建脚本）。

## 构建机制（改依赖前必读）

- `scripts/prepare-mygo.py` 把固定版本的 MyGo 复制到 `.build/mygo` 并应用[补丁](docs/mygo.md)。编译统一用 `-modfile=.build/editor.mod`。
- 不要改 GOMODCACHE。`go test -overlay` 无法替换 GOMODCACHE 下的文件（Go 直接拒绝），必须用复制 + modfile 方案。
- `.build/`、`dist/`、`assets/*.js` 不进版本库；`assets/` 由 `npm run build`（esbuild）生成并 `go:embed`。

## 渲染：Pele 与 MathJax

- Mermaid：Pele 1.13.0（`renderer/pele.js`）→ SVG → AppKit 光栅化。**不重写为 Go**：发行包约 734KB JS，JavaScriptCore 直接可用，重写要复刻布局与语法解析。
- 公式：MathJax 3.2.2 + `liteAdaptor`（无 DOM）输出 SVG，`renderer/math.js` 返回 `[svg, width, height, depth]`；行内公式按 `ex = size/2` 缩放。
- JS 与 SVG 处理在 `render_darwin.go`（CGO 调 JavaScriptCore）、`raster_darwin.m`（NSImage → PNG）。
- **坑：AppKit 不解析 CSS 自定义属性和样式表。** Pele 输出大量 `var(--pele-*)`；`renderer/pele.js` 必须把变量内联展开并删除样式声明，深色模式显式覆盖调色板，否则图形全黑或透明。
- **坑：`ui.SVG` 不绘制 SVG 文字与 marker。** 直接显示 Pele 输出会丢标签和箭头，所以先光栅化为 Bitmap。光栅图显示宽度用 AppKit 的 `image.size.width`（DIP），不是像素宽，否则 Retina 下放大一倍。
- 缓存：`drawing.diagrams` / `formulas` 以源码为键，超过 48/256 项整体清空。

## 文档与视图模型

- 一个 `document` 持有一个 `editor.State`（MyGo 原生代码编辑器，Markdown 语言）；源码、Mixed、预览、分栏共用同一份 Markdown 源与同一份选区。
- 四种视图：源码、混合、预览、分栏（`main.go` 的 `sourceMode`…）。分栏用 `ui.SplitPercent`，滚动同步靠 `sourcePane.Bounds(c).H` 与 `LineTop(LineCount())` 的比例写 `ScrollState.Y`。
- 预览文本缓存：`document.markdown()` 按 `Buffer.Version()` 缓存字符串，预览每帧都取它，避免重复转换全文。

## 混合编辑（`mixed.go`）

- Mixed 复用源码的 `editor.State`，用 MyGo `SetReplacements` 在布局期折叠标记。规则与限制见 `docs/ui.md` 的 Mixed 一节。
- 预览排版参数、进入/离开预览的滚动与选区恢复在 `docs/ui.md`。空状态一律留白，不要加复述状态的提示文案。
- 设置窗口、外观与偏好持久化在 `settings.go`，值写 `PathUserData/settings.json`。

## 文件与图片

- **坑：图片路径 rebase 不能用正则扫全文。** 必须用 `parser` 遍历 `parser.Image` inline 与引用定义行（`[id]: path`），否则会改到行内代码与围栏代码里的示例。见 `document.go::rebaseImages` 与 `TestSaveAsRebasesImagesOutsideCode`。
- 粘贴图片：剪贴板 PNG 走 `transfer.PNG`，JPEG 需尝试 `"image/jpeg"` 与 `"public.jpeg"`；先存 `pending` 供预览，保存时写入 `<文件名>.assets/` 并改写为相对路径。
- 冲突保护：保存前比对磁盘内容与上次读入内容；保存后 `MarkSaved()`。窗口关闭与退出走 `OnBeforeQuit` / `OnClose` 的草稿确认，异步面板期间 `busy` 标记避免重入。
- 原生对话框（`files.go`）在后台 goroutine 里跑，回到主线程才改文档状态。

## 工作台（`workspace.go` / `toolbar.go` / `reading.go`）

- 一行标题栏 + 常驻标签栏，然后才是文档。视图、换行、大纲等常用操作是直接按钮，不加下拉菜单。
- `tab.setMode` 是唯一视图入口，记录 `lastEdit`、阅读位置与选区以便预览往返。
- 阅读模式的查找与大纲跳转基于 `readingState` 的 parser 索引，配 `Options.ObserveBlock` / `DecorateSpans` 回调定位与高亮，不切回源码。
- 会话恢复写 `PathUserData/workspace.json`，记录已命名文档、标签顺序、视图、滚动、选区与缩放。偏好设置写 `PathUserData/settings.json`，两者都在 `PathUserData` 下。
- 高亮按语言分流：HTML 走 HTML 语言与 `htmlSource` 主题，其余走 Markdown。`.html` 曾误用 Markdown 高亮，整行标签刷成同一块亮绿。
- 细节、色值与决策原因见 `docs/ui.md`。

## 未验证（不要当成已通过）

`make dogfood` 已在真实窗口跑通打开、编辑、Mixed、预览往返与保存（MyGo `v0.10.0`）。安装版能启动并显示原生窗口。Diff 粘贴性能只在离屏基准里测过（`BenchmarkDiffPaste`，两万行约 53–54 ms；另一侧已有两万行约 32 ms），真实窗口未计时。

- 启动台图标已在本机安装版验证并刷新缓存；与其他 Dock 邻居的并排观感仍需人眼判断，见 `docs/dogfood.md`「安装版验证」。
- `Default Apps` 已离屏验证只提交勾选的类型。系统确认及 Finder 双击是否按新关联打开，仍需在真实 macOS 会话验证。
- Dock 跨桌面移动已接入 AppKit。仍需验证在另一普通桌面点击 Dock 后，原窗口会移到当前桌面并保留标签和草稿。
- 系统保存/打开面板、Finder 双击与「打开方式」、真实剪贴板粘贴。
- 真实 Finder 拖放、系统菜单快捷键在真实窗口里的触发、中文输入法、触控板滚动与大文件（MB 级）性能。
- 公式在多行块、复杂 TeX（`\begin{align}` 等）未逐一验证。
