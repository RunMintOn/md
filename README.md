# md

独立的 macOS Markdown 编辑器，使用 MyGo 原生界面。文档可以切换源码、混合编辑、预览和分栏。临时文本 Diff 支持双侧编辑及实时比较。

```sh
make app
open dist/md.app
```

构建需要 Xcode Command Line Tools、Go 1.27.3、Node 和 Python 3。应用运行需要 macOS 13 或更高版本，Mermaid 和公式使用系统 JavaScriptCore。可从应用打开文件，或在 Finder 的「打开方式」中选择 md。

- 点击标题栏的视图按钮或按 `⌘1` 到 `⌘4` 直达四种视图。`⌘⇧V` 从当前阅读位置打开预览，再按一次回到原编辑视图。Mixed 保留可编辑的 Markdown 标记，用字号和样式区分标题与强调，并在图片语法下方显示图片。
- 源码和混合模式的自动换行按钮在纸张顶部，默认开启。临时 Diff 有独立的换行按钮。
- 标签栏可一键新建文档和 Diff，对应 `⌘T` 和 `⌘⇧T`。拖动标签可排序，`⌃Tab` 和 `⌃⇧Tab` 按顺序切换。可从 Finder 拖入 UTF-8 文本文件，或用「File → Open Recent」找回最近打开的文档。源码和配置文件在源码视图中编辑。
- `⌘F` 在当前视图查找，`⌘G` 和 `⌘⇧G` 跳到下一处和上一处。`⌘⌥F` 打开源码查找替换。
- `⌘⌥1` 打开标题大纲，点击标题即可跳转。`⌘+`、`⌘−`、`⌘0` 调整或重置正文缩放。
- `⌘S` 保存当前文档及粘贴的图片。重启后恢复上次打开的磁盘文档、标签顺序、视图和阅读位置。
- 在 `Settings… → Appearance` 切换深浅外观、暗色下的纸张颜色与主题色。可以选六个预设色，也可以打开取色器。
- 字数与 token 估算显示在源码纸右下角，有选区时只计算选中的文本。在 `Settings… → Editor` 可以切换估算方式或隐藏统计。
- 在 `Settings… → Default Apps` 筛选类型，点击对应行的 “Set to md”。macOS 可能要求确认。“Restore previous app” 恢复最近一次成功更改。
- 点击 Dock 上的 `md` 会唤出已有主窗口。主窗口会请求移到当前桌面，保留打开的标签和草稿。

`make test` 检查文件与图片、工作区交互、两侧 Diff 编辑，以及 Pele 和 MathJax 的本地渲染。构建期间在 `.build` 中复制固定版本的 MyGo，并加入 Diff 左侧编辑和 Markdown 导航、高亮所需的入口。

`make dogfood` 用独立工作区启动开发版窗口，执行打开、编辑、预览往返和保存，并把窗口内容截图与示例文档写到 `.build/dogfood.*`。这个入口随 `dogfood` 构建标签启用。

首版范围见 [SPEC.md](SPEC.md)。
