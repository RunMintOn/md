<p align="center">
  <img src="docs/images/icon.png" width="112" height="112" alt="">
</p>

<h1 align="center">md</h1>

<p align="center">独立的 macOS Markdown 编辑器，窗口由 MyGo 原生界面绘制。<br>
一份源码，四种视图，加一个双侧 Diff。没有 WebView，也不带浏览器运行时。</p>

<p align="center">
  <img alt="macOS 13 或更高" src="https://img.shields.io/badge/macOS-13%2B-1c1c1e?logo=apple&logoColor=white">
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white">
  <a href="https://github.com/egoist/mygo"><img alt="MyGo v0.10.0" src="https://img.shields.io/badge/MyGo-v0.10.0-3ddc84"></a>
  <img alt="原生界面" src="https://img.shields.io/badge/UI-native-EE654D">
  <a href="LICENSE"><img alt="MIT" src="https://img.shields.io/badge/license-MIT-3da639"></a>
</p>

<p align="center"><a href="README.md">English</a></p>

![分栏：左侧 Markdown 源码，右侧渲染后的页面](docs/images/split.webp)

## 一份源码，四种视图

四种视图读同一份 Markdown，共用同一个选区，切换时不会把正在写的内容放下。

| 视图 | 内容 | 键位 |
| --- | --- | --- |
| **源码** | 文件本身，带行号、语法着色与自动换行。 | `⌘1` |
| **混合** | 同一份可编辑文本，标题、强调与标记按各自字号和样式绘制，图片语法下方显示图片。 | `⌘2` |
| **预览** | 只读页面：表格、引用、带复制按钮的代码、图片、公式与 Mermaid。 | `⌘3` |
| **分栏** | 左侧源码，右侧页面，两边一起滚动。拖动分隔线分配宽度。 | `⌘4` |

`⌘⇧V` 从当前阅读位置打开预览，再按一次回到原编辑视图，选区与滚动位置都留着。

![混合编辑：Mermaid 图显示在绘出它的围栏下方](docs/images/mixed.webp)

## 写作

- **用菜单改格式，不必手打标记。** `⌘B`、`⌘I`、`⌘K`、`⇧⌘C`、`⇧⌘X` 加粗、斜体、链接、行内代码与删除线，`⌥⌘1` 到 `⌥⌘6` 设标题，`⇧⌘7` / `⇧⌘8` / `⇧⌘9` 切换有序、无序与任务列表，`⇧⌘.` 引用。
- **混合模式可以跨段落编辑。** 整个文档范围内键入、选择和撤销都成立，标记同时留在原处。
- **在当前视图里查找。** `⌘F` 查找，`⌘G` 和 `⇧⌘G` 跳到下一处和上一处，`⌘⌥F` 打开源码查找替换。分栏与预览用同一次检索同时标出源码和渲染文字，不会为了显示命中切回源码。
- **大纲与缩放。** `⇧⌘O` 打开标题大纲，点击即可跳转。`⌘+`、`⌘−`、`⌘0` 调整或重置正文缩放。
- **字数与 token 估算**在纸右下角，有选区时只算选中的文本。估算方式与显示开关在设置里。源码与混合模式的自动换行按钮在顶栏，默认开启，也可以按 `⌥⌘W`。

## 文件

- **打开**可以从应用、Finder，或把 UTF-8 文本文件拖进窗口。最近打开的文档在「File → Open Recent」。
- **保存**用 `⌘S`。保存前比对磁盘内容与上次读入的内容，冲突时先问再覆盖。关闭带草稿的窗口或退出应用时也会先问。
- **图片**可以粘贴或链接。粘贴的图片先留在内存，保存时写入文件同名的 `.assets` 目录，并改写为相对路径。
- **重命名**用 `⇧⌘R`，或双击标签。同名 `.assets` 目录与正文链接一起更新。
- **标签**可一键新建文档和 Diff（`⌘T`、`⇧⌘D`），拖动排序，`⇧⌘[` / `⇧⌘]` 或 `⌃Tab` / `⌃⇧Tab` 按顺序切换，`⌃⌘←` / `⌃⌘→` 挪动。`⇧⌘T` 恢复刚关掉的标签，最近 20 个。重启后恢复已保存文档的标签顺序、视图、滚动位置与选区。

## Diff

临时双侧比较，用 `⇧⌘D` 单独开一个标签。两侧都能改，行级与行内高亮随输入实时重算。可在分栏与合并之间切换，折叠未改动的行，换行开关独立于文档本身。比较的内容存在标签里，关掉就没了。

![文本 Diff：两张可编辑的纸，带行级与行内高亮](docs/images/diff.webp)

## 外观

设置窗口分四页。

| 页面 | 内容 |
| --- | --- |
| **Appearance** | 深浅外观、暗色下的纸张颜色与主题色。六个预设色，也可以用取色器自选。 |
| **Editor** | token 估算方式，以及是否显示角标统计。 |
| **Shortcuts** | 应用定义的全部键位，包括编辑器自带的移动行、复制行与多光标。 |
| **Default Apps** | 28 个内容类型，可分组、可筛选。每行单独设成 `md`，或者用 “Restore previous app” 恢复最近一次成功更改。 |

![深色外观](docs/images/preview-dark.webp)

点击 Dock 上的 `md` 会唤出已有主窗口。主窗口会请求移到当前桌面，保留打开的标签和草稿。

## 构建

```sh
make app         # dist/md.app
open dist/md.app
make dogfood     # 开发版真窗口，走一遍打开、编辑、预览往返和保存
make test        # Go 测试：文件与图片、工作区、两侧 Diff、Mermaid 与公式
```

构建需要 Xcode Command Line Tools、Go 1.27.3、Node 和 Python 3。应用运行需要 macOS 13 或更高版本，Mermaid 和公式使用系统 JavaScriptCore。

`make` 把固定版本的 MyGo 复制到 `.build/mygo`，加上编辑器需要的补丁，并用 `-modfile=.build/editor.mod` 编译，不往模块缓存里装东西。`npm run build` 把 `renderer/pele.js` 与 `renderer/math.js` 打包进 `assets/`，由 `go:embed` 带进程序。`make dogfood` 用独立工作区启动开发版，截图与示例文档写到 `.build/dogfood.*`。

## 代码结构

| 路径 | 内容 |
| --- | --- |
| `document.go` | 一个文档：MyGo 编辑器状态加 Markdown 源码，以及保存、冲突检查与图片路径改写。 |
| `mixed.go`、`preview.go`、`reading.go` | 三种渲染视图与它们共用的阅读状态。 |
| `render_darwin.go`、`renderer/` | Mermaid 走 Pele，公式走 MathJax，都由 AppKit 光栅化。 |
| `workspace.go`、`toolbar.go`、`find.go`、`rename.go` | 标签、两行顶栏、查找，以及连图片目录一起改的重命名。 |
| `format.go`、`shortcuts.go`、`settings.go` | Format 菜单、唯一的键位表、偏好持久化。 |
| `docs/` | 界面取值、MyGo 补丁、真窗口走查与桌面行为的记录。 |

## 现状

`0.1.0`，目前只在一台机器上构建和使用。还没有签名、公证过的发行包，需要从源码构建。系统对话框、Finder 拖放、输入法和 MB 级文件是验证最少的部分，清单在 `docs/backlog.md`。

首版范围见 [SPEC.md](SPEC.md)。

## 许可

MIT。`make app` 会把 Pele、MathJax 与 MyGo 的许可证一并复制到应用的 `Resources/Notices`。
