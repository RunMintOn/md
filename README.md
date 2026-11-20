# md

独立的 macOS Markdown 编辑器，使用 MyGo 原生界面。文档可以切换源码、混合编辑、预览和分栏。临时文本 Diff 支持双侧编辑及实时比较。

```sh
make app
open dist/md.app
```

构建需要 Xcode Command Line Tools、Go 1.27.3、Node 和 Python 3。应用运行需要 macOS 13 或更高版本，Mermaid 和公式使用系统 JavaScriptCore。可从应用打开文件，或在 Finder 的「打开方式」中选择 md。

- 点击标题栏的视图按钮或按 `⌘1` 到 `⌘4` 直达四种视图。`⌘⇧V` 从当前阅读位置打开预览，再按一次回到原编辑视图。Mixed 支持连续编辑，光标所在行显示源码，其余位置收起常见 Markdown 标记。
- 标题栏的自动换行按钮默认开启，适用于源码和混合模式。临时 Diff 有独立的换行按钮。
- 标签栏可一键新建文档和 Diff，对应 `⌘T` 和 `⌘⇧T`。拖动标签可排序，`⌃Tab` 和 `⌃⇧Tab` 按顺序切换。可从 Finder 拖入 Markdown，或用「File → Open Recent」找回最近打开的文档。
- `⌘F` 在当前视图查找，`⌘G` 和 `⌘⇧G` 跳到下一处和上一处。`⌘⌥F` 打开源码查找替换。
- `⌘⌥1` 打开标题大纲，点击标题即可跳转。`⌘+`、`⌘−`、`⌘0` 调整或重置正文缩放。
- `⌘S` 保存当前文档及粘贴的图片。重启后恢复上次打开的磁盘文档、标签顺序、视图和阅读位置。
- 从 `md → Settings…` 或 `⌘,` 打开设置。可调整外观、文档恢复和编辑器显示。General 中的 “Make md the Default” 可将 `md` 设为 `.md` 和 `.markdown` 的系统默认应用。

`make test` 检查文件与图片、工作区交互、两侧 Diff 编辑，以及 Pele 和 MathJax 的本地渲染。构建期间在 `.build` 中复制固定版本的 MyGo，并加入 Diff 左侧编辑和 Markdown 导航、高亮所需的入口。

`make dogfood` 用独立工作区启动开发版窗口，执行打开、编辑、预览往返和保存，并把窗口内容截图与示例文档写到 `.build/dogfood.*`。这个入口随 `dogfood` 构建标签启用。

首版范围见 [SPEC.md](SPEC.md)。
