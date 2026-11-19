# Markdown Editor

独立的 macOS Markdown 编辑器，使用 MyGo 原生界面。文档可以切换源码、混合编辑、预览和分栏。临时文本 Diff 支持双侧编辑及实时比较。

```sh
make app
open 'dist/Markdown Editor.app'
```

构建需要 Xcode Command Line Tools、Go 1.27.3、Node 和 Python 3。应用运行需要 macOS 13 或更高版本，Mermaid 和公式使用系统 JavaScriptCore。可从应用打开文件，或在 Finder 的「打开方式」中选择 Markdown Editor。

- 点击标题栏的视图按钮或按 `⌘1` 到 `⌘4` 直达四种视图。`⌘⇧V` 在纯预览与上一个编辑视图之间切换。混合模式可点铅笔就地编辑，按 Escape 或 Done 恢复排版。
- 标题栏的自动换行按钮默认开启，适用于 Markdown 源码区和混合模式里的编辑块。临时 Diff 有独立的换行按钮。
- 标签栏可一键新建文档和 Diff，对应 `⌘T` 和 `⌘⇧T`。拖动标签可排序，`⌃Tab` 和 `⌃⇧Tab` 按顺序切换。可从 Finder 拖入 Markdown，或用「File → Open Recent」找回最近打开的文档。
- `⌘F` 在当前视图查找，`⌘G` 和 `⌘⇧G` 跳到下一处和上一处。`⌘⌥F` 打开源码查找替换。
- `⌘⌥1` 打开标题大纲，点击标题即可跳转。`⌘+`、`⌘−`、`⌘0` 调整或重置正文缩放。
- `⌘S` 保存当前文档及粘贴的图片。重启后恢复上次打开的磁盘文档、标签顺序、视图和阅读位置。

`make test` 检查文件与图片、工作区交互、两侧 Diff 编辑，以及 Pele 和 MathJax 的本地渲染。构建期间在 `.build` 中复制固定版本的 MyGo，并加入 Diff 左侧编辑和 Markdown 导航、高亮所需的入口。

首版范围见 [SPEC.md](SPEC.md)。
