# Markdown Editor

独立的 macOS Markdown 编辑器，使用 MyGo 原生界面。文档可以切换源码、混合编辑、预览和分栏。临时文本 Diff 支持双侧编辑及实时比较。

```sh
make app
open 'dist/Markdown Editor.app'
```

构建需要 Xcode Command Line Tools、Go 1.27.3、Node 和 Python 3。应用运行需要 macOS 13 或更高版本，Mermaid 和公式使用系统 JavaScriptCore。可从应用打开文件，或在 Finder 的「打开方式」中选择 Markdown Editor。

- `⌘1` 到 `⌘4` 切换视图。混合模式可通过块旁的 Edit 就地编辑，按 Escape 或 Done 恢复排版。
- `⌘T` 新建文档标签，`⌘⇧T` 新建 Text Diff，`⌘S` 保存当前文档及粘贴的图片。
- `⌘F` 查找，`⌘⌥F` 查找替换。

`make test` 检查文件与图片、原生视图、两侧 Diff 编辑，以及 Pele 和 MathJax 的本地渲染。构建期间在 `.build` 中复制一份固定版本的 MyGo，开启原生 Diff 左侧编辑，保持共享 Go 模块缓存原样。

首版范围见 [SPEC.md](SPEC.md)。
