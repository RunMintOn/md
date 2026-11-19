# Markdown Editor

独立的 macOS `.app`。MyGo 原生窗口，文件直接打开与保存，运行时无 WebView、Node 或 Galley 服务。

- 多标签。支持 Finder 打开、新建、保存、另存为、查找替换。关闭前询问如何处理未保存内容。外部修改时，干净标签更新，带草稿的标签提示冲突。
- 四种视图共用 Markdown 源码。默认源码。混合编辑在文档中显示排版后的块，点击块后就地编辑源码。完整预览只读。分栏可拖动，左边源码变化时实时更新右边，左栏滚动带动右栏。
- 支持相对路径图片、剪贴板图片、公式和 Mermaid。暂存图片在保存时写入同名 `.assets` 目录。Mermaid 由系统 JavaScriptCore 运行 Pele，SVG 由原生图像接口绘制。公式由 MathJax 生成 SVG。
- 临时 Diff 以 [Text Diff](../05-vscode-style-text-diff-site/README.md) 为参考。独立标签页，左右原文可编辑，实时行级与行内高亮，可切换分栏和合并，可折叠未改行和切换自动换行。比较的内容暂存于标签页。
- 新应用可独立使用后，移除 Galley 的独立编辑窗口和入口。Galley 的工作台文件预览、Agent 回复和 Git Diff 维持当前行为。
