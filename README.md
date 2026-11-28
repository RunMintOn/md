<p align="center">
  <img src="docs/images/icon.png" width="112" height="112" alt="">
</p>

<h1 align="center">md</h1>

<p align="center">A macOS Markdown editor drawn by MyGo's native UI.<br>
One file, four views, and a two-sided diff — no WebView, no bundled browser runtime.</p>

<p align="center">
  <img alt="macOS 13 or later" src="https://img.shields.io/badge/macOS-13%2B-1c1c1e?logo=apple&logoColor=white">
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white">
  <a href="https://github.com/egoist/mygo"><img alt="MyGo v0.10.0" src="https://img.shields.io/badge/MyGo-v0.10.0-3ddc84"></a>
  <img alt="Native UI" src="https://img.shields.io/badge/UI-native-EE654D">
  <a href="LICENSE"><img alt="MIT" src="https://img.shields.io/badge/license-MIT-3da639"></a>
</p>

<p align="center"><a href="README.zh-CN.md">简体中文</a></p>

![Split view: the Markdown source on the left, the rendered page on the right](docs/images/split.webp)

## One file, four views

Every view reads the same Markdown source and shares one selection, so switching views never loses work.

| View | What it shows | Key |
| --- | --- | --- |
| **Source** | The file itself, with line numbers, syntax colour and soft wrap. | `⌘1` |
| **Mixed** | The same editable text, with headings, emphasis and markers drawn at their own size, and images shown under the line that links them. | `⌘2` |
| **Preview** | A read-only page: tables, quotes, code with a copy button, images, formulas and Mermaid diagrams. | `⌘3` |
| **Split** | Source on the left, page on the right, scrolled together. Drag the divider to trade width. | `⌘4` |

`⌘⇧V` opens Preview at the paragraph you were reading and returns you to the same place, with the selection intact.

![Mixed view: a Mermaid diagram below the fence that draws it](docs/images/mixed.webp)

## Writing

- **Format menu, not markup typing.** `⌘B`, `⌘I`, `⌘K`, `⇧⌘C` and `⇧⌘X` for bold, italic, link, inline code and strikethrough. `⌥⌘1`–`⌥⌘6` for headings, `⇧⌘7` / `⇧⌘8` / `⇧⌘9` for ordered, unordered and task lists, `⇧⌘.` for quotes.
- **Mixed edit across paragraphs.** Typing, selecting and undo work over the whole document while the markers stay visible.
- **Find where you are.** `⌘F` searches the current view, `⌘G` and `⇧⌘G` step through matches, and `⌘⌥F` opens find and replace over the source. In Split and Preview, one search highlights the source and the rendered text — the rendered page is not switched back to source to show a match.
- **Outline.** `⇧⌘O` lists headings beside the page; click one to jump. `⌘+`, `⌘−` and `⌘0` scale the reading text.
- **Word and token count** sits in the lower-right corner of the page, and counts only the selected text when there is a selection. The estimate method and visibility live in Settings.

## Files

- **Open** from the app, from Finder, or by dropping a UTF-8 text file on the window. Recently opened files sit under *File → Open Recent*.
- **Save** with `⌘S`. A conflict check compares the file on disk against what was last read, and asks before overwriting. Closing a dirty window or quitting asks first.
- **Images** can be pasted or linked. A pasted image is held in memory until you save, then written into `<document name>.assets/` beside the file and linked by relative path.
- **Rename** with `⇧⌘R` or by double-clicking the tab. The `.assets` directory and the links in the document follow the new name.
- **Tabs** restore on next launch with their order, view, scroll position and selection, as long as the document had been saved to disk. `⇧⌘T` reopens a closed tab, up to the last 20.

## Diff

A temporary two-sided comparison, opened as its own tab with `⇧⌘D`. Both sides are editable and recompute line and word highlights as you type. Switch between split and unified, fold unchanged lines, and wrap long lines independently of the document's own setting. The compared text lives in the tab until you close it.

![Text diff: two editable pages with line and word highlights](docs/images/diff.webp)

## Appearance

Settings holds four pages.

| Page | What it controls |
| --- | --- |
| **Appearance** | Light or dark, the paper colour in dark mode, and the accent. Six presets, or pick any colour with the colour picker. |
| **Editor** | Token estimate method, and whether the corner statistics show. |
| **Shortcuts** | Every shortcut the app defines, including the editor's line moves, line duplication and multiple cursors. |
| **Default Apps** | 28 content types, grouped and searchable. Each row sets that one type to `md`, or restores the app it used before. |

![Dark appearance](docs/images/preview-dark.webp)

Dock clicks bring the existing window to the current desktop, keeping its tabs and drafts.

## Build

```sh
make app         # dist/md.app
open dist/md.app
make dogfood     # dev build that walks a real window through editing, preview and saving
make test        # Go tests: files and images, workspace, both diff sides, Mermaid and formulas
```

Requirements: Xcode Command Line Tools, Go 1.27.3, Node, Python 3. macOS 13 or later to run. Mermaid and formulas run on the system JavaScriptCore.

`make` copies a pinned MyGo into `.build/mygo`, applies the patches the editor needs, and builds against `-modfile=.build/editor.mod`. Nothing is installed into your module cache. `npm run build` bundles `renderer/pele.js` and `renderer/math.js` into `assets/`, which `go:embed` picks up.

## How it is put together

| Path | What it holds |
| --- | --- |
| `document.go` | One document: a MyGo editor state over the Markdown source, plus saving, conflict checks and image rebasing. |
| `mixed.go`, `preview.go`, `reading.go` | The three rendered views and the reading state they share. |
| `render_darwin.go`, `renderer/` | Mermaid through Pele and formulas through MathJax, both rasterised by AppKit. |
| `workspace.go`, `toolbar.go`, `find.go`, `rename.go` | Tabs, the two top rows, search, and renaming with its assets. |
| `format.go`, `shortcuts.go`, `settings.go` | The Format menu, the single shortcut table, and persisted preferences. |
| `docs/` | Notes on the UI, MyGo patches, the real-window walk-through and the desktop behaviour. |

## Status

`0.1.0`, built and used on one machine. There is no signed or notarised release to download yet, so the app is built from source. Native dialogs, Finder drag and drop, input methods and very large files are the parts that have been exercised least — `docs/backlog.md` keeps the list.

## License

MIT. The bundled Pele, MathJax and MyGo notices are copied into the app's `Resources/Notices` by `make app`.
