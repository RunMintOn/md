# Markdown Editor — 实现说明

独立 macOS Markdown 编辑器，MyGo 原生 UI。无 WebView、无 Node 运行时依赖。需求范围见 `SPEC.md`，使用说明见 `README.md`。

## 入口

```sh
make test          # Go 测试（构建产物 + 原生视图 + 渲染器）
make app           # dist/Markdown Editor.app
MD_EDITOR_SCREENSHOTS=$PWD/.build/screens make test   # 额外导出原生视图 PNG
```

依赖：Xcode CLT、Go（版本见 `go.mod`）、Node（`package.json`）、Python 3（构建脚本）。

## 构建机制（改依赖前必读）

- MyGo 固定版本见 `go.mod`。`scripts/prepare-mygo.py` 把模块复制到 `.build/mygo`，改一处后生成 `.build/editor.mod` 与 `editor.sum`，编译统一用 `-modfile=.build/editor.mod`。
- 唯一补丁：`ui/editor/diffview.go` 中 `readOnly: old || !d.Editable` → `readOnly: !d.Editable`，使 Diff 左侧也能编辑。脚本找不到该字符串会直接失败，升级 MyGo 后先核对这里。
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

- 一个 `document` 持有一个 `editor.State`（MyGo 原生代码编辑器，Markdown 语言）；混合、预览、分栏共用同一份 Markdown 源。
- 四种视图：源码、混合、预览、分栏（`main.go` 的 `sourceMode`…）。分栏用 `ui.SplitPercent`，滚动同步靠 `sourcePane.Bounds(c).H` 与 `LineTop(LineCount())` 的比例写 `ScrollState.Y`。
- 预览文本缓存：`document.markdown()` 按 `Buffer.Version()` 缓存字符串，预览每帧都取它，避免重复转换全文。

## 混合编辑（`mixed.go`）

- 只在编辑某一块时切分解析：`parse` 解析块前文本、`parseTail` 解析块后文本，当前块单独用编辑器。**不要整篇重新解析后按块渲染**，焦点和滚动会丢。
- `flushMixed()` 用 `Buffer.Edit` 写回，源码其余部分（含空行）逐字保留；视图切换、保存、关闭、重新检查前都必须调用。
- 块渲染用 `markdown.View`，编辑态是 MyGo `editor` + `FitContent`；Escape 退出编辑。

## 文件与图片

- **坑：图片路径 rebase 不能用正则扫全文。** 必须用 `parser` 遍历 `parser.Image` inline 与引用定义行（`[id]: path`），否则会改到行内代码与围栏代码里的示例。见 `document.go::rebaseImages` 与 `TestSaveAsRebasesImagesOutsideCode`。
- 粘贴图片：剪贴板 PNG 走 `transfer.PNG`，JPEG 需尝试 `"image/jpeg"` 与 `"public.jpeg"`；先存 `pending` 供预览，保存时写入 `<文件名>.assets/` 并改写为相对路径。
- 冲突保护：保存前比对磁盘内容与上次读入内容；保存后 `MarkSaved()`。窗口关闭与退出走 `OnBeforeQuit` / `OnClose` 的草稿确认，异步面板期间 `busy` 标记避免重入。
- 原生对话框（`files.go`）在后台 goroutine 里跑，回到主线程才改文档状态。

## 未验证（不要当成已通过）

- 系统保存/打开面板、Finder 双击与「打开方式」、真实剪贴板粘贴。
- 真实窗口截图、中文输入法、触控板滚动与大文件（MB 级）性能。
- 混合模式每次进出块会重解析前后两段，长文档成本未测。
- 公式在多行块、复杂 TeX（`\begin{align}` 等）未逐一验证。
