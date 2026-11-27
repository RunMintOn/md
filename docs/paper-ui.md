# 纸堆界面

## 画板

设计源在 `.build/artifacts/md-ui-directions/project/`。画布入口是 `canvas.json`，每块画板对应一个 `.dc.html` 文件。当前画布在 [本机设计页](http://127.0.0.1:4800/a/art_0mww7hho8f84f9966cdc3c4d4)。

- 「纸堆」页包含源码、混合、预览、分栏和 Diff。
- 「状态与窗口」页包含标签、大纲与查找、设置。
- 「皮肤」「色板与深色」「主题色」页包含四套皮肤、深色亮纸和可拖动的取色器。
- 「默认应用」页以「行内直接设置」和「恢复到之前」为参考。按最终确认，每行单独设置，最近一次成功的单项变更可恢复。

修改画板或清理 `.build/` 之前，先复制设计源到目录外。

取静态画板截图时，直接读 `.dc.html`，去掉 `support.js` 后用 Playwright 的 `page.setContent` 渲染，再截 `.win`：

```sh
CLI="$(command -v playwright-cli)" node --input-type=module - <<'JS'
import { createRequire } from 'node:module';
import { realpathSync, readFileSync } from 'node:fs';
const { chromium } = createRequire(realpathSync(process.env.CLI))('playwright');
const page = await (await chromium.launch({ headless: true, channel: 'chrome' })).newPage({ viewport: { width: 1440, height: 900 } });
await page.setContent(readFileSync('.build/artifacts/md-ui-directions/project/1a-split.dc.html', 'utf8').replace(/<script src="\.\/support\.js"><\/script>/, ''));
await page.evaluate(async () => { await document.fonts.ready; });
await page.locator('.win').screenshot({ path: '.build/paper-review/board-split.png' });
JS
```

### 交互画板

静态画板没有 JavaScript，展开、收起这类状态要连同交互一起截。画布页面 `http://127.0.0.1:4800/a/art_0mww7hho8f84f9966cdc3c4d4#page=<page>` 可以驱动：

- `page.frames()` 的第二帧才是画布，`frames[0]` 只是外壳。
- 按 `[data-board-title="5b-find.dc.html"]` 定位画板，点它的 `Play full screen`，画板会作为 `iframe[title="5b-find.dc.html"]` 出现，用 `frameLocator` 操作。
- 切页可点 `Pages: switch, add, rename or delete a page`，也可以改 URL 的 hash 后 `goto`。
- 先 `page.setDefaultTimeout(5000)`，再截 `.win`。读几何值用元素的 `offsetLeft/offsetTop/offsetWidth/offsetHeight`，不用页面坐标的 `getBoundingClientRect` 去跟原生截图比。

### 原生取样

不要为了对照往仓库加截图测试。测试文件放 `.build/paper-audit/native_test.go`，用 overlay 临时并入包：

```sh
mkdir -p .build/paper-audit
# overlay.json: {"Replace": {"paper_audit_probe_test.go": ".build/paper-audit/native_test.go"}}
go test -modfile=.build/editor.mod -overlay=.build/paper-audit/overlay.json -run '^TestPaperAuditProbe$' -count=1 -v .
```

- 目标文件名（`paper_audit_probe_test.go`）必须不存在，Go overlay 才按新增文件处理。
- 用 `ui.NewTester(a.view, 1440, 900)`、`SetDark`、`SetTitleBar(ui.TitleBar{Left: 70, Height: 36})` 对齐画板，`saveTestImage` 写到 `.build`，`view.Find(label)` 打印几何值做数值对照。
- 需要「指针在这里」的状态（悬停、拖拽落点）必须真的 `Move`，再 `Frame` 两次后截图；`Move` 到空白处才撤销悬停。
- 拼图用 `ffmpeg -i a.png -i b.png -filter_complex xstack ...`，画板、修前、修后三列一起看，比逐张快。

`.build/paper-screens`（`MD_EDITOR_SCREENSHOTS`）、`.build/paper-review` 与 `.build/paper-audit` 都是临时产物，不进版本库；清理前先另存需要保留的对照图。

## 配色与构图

文档纸与 Diff 纸都离窗口左右和底边 8 点，圆角 9 点，描边 1 点（白 6%），阴影只在纸外 3 点内。文档纸没有纸头：正文从纸顶下方 12 点（Mixed 与 Preview 14 点）起排，纸顶紧接第二行。Diff 纸头高 34 点，内距上限 24 点。Mixed 和 Preview 共用较亮一档的纸色。Mixed 的排版规则见 [Mixed](ui.md#mixed连续编辑与图片预览mixedgo)。

| 角色 | 浅纸 | 暗纸 |
| --- | --- | --- |
| 源码纸 / 预览纸 | `#FDFCF9` / `#FFFEFB` | `#17181B` / `#191A1D` |
| 主文字 / 弱文字 | `#2B241B` / `#78694F` | `#E9E7E2` / `#9A9899` |
| 控件描边基色 | `#94856C` | `#8A85A0` |
| Markdown 标点 / 注释 / 行内代码 | `#94683C` / `#7B6A4E` / `#6A5A41` | `#C7A584` / `#9A9384` / `#C9BFA8` |

纸、石墨、靛蓝、苔绿采用各自画板的桌面渐变。梅、棕和自定义颜色按取色器的 HSB 值推导桌面、强调色、当前行和代码底色。`settings.json` 保存 HSB，避免重启时丢失亮度。文字与相邻表面的目标对比度是 4.5，控件描边是 3。Mermaid 的强调色跟主题，基础配色跟纸张深浅。公式用纸面正文色。

## 源码统计

Source / Mixed / Preview / 分栏左纸的统计是纸内右下角的角标（高 26，只左上圆角，上/左各一条 6% 细线，字 10.5 点），不占正文高度。窗口窄于 760 点或纸窄于 230 点时隐藏。有选区时汇总选中文字。宽度不足时先退成 `≈ tokens`，再整个收起。完整结果可从提示查看。估算以 `≈` 标识。

默认「Mixed」按每个汉字 1.4 token、其余每四个字符 1 token 计算。「Chinese prose」将汉字系数调为 1.5，「Code」将其余字符的系数调为每 3.5 个字符 1 token。自定义值表示每字符 token 数。统计只在本机计算。

## 组件对照

「大纲与查找」画板用于核对大纲左侧箭头的两态、查找条占用的纸内空间、结果计数与高亮。分栏使用同一份源码查找结果，预览高亮并统计可映射到可见文字的命中。标签悬停、拖放与溢出逐态对照「标签状态」画板。Diff 按原始与修改后两张纸分别呈现行数和折叠提示。

## 默认应用

设置窗口默认 660×520。28 个内容类型按用途分组，可折叠、搜索。每行给出当前应用与单项操作。设置成功且回读确认后，保存该类型和上一个应用的名字、路径。系统取消会保留已有记录。

「Restore previous app」恢复最近一次成功单项修改，记录跨重启保留。原应用消失或系统关联已另行变更时，恢复按钮说明原因。macOS 可能对每一项变更请求系统确认。

## 验收与安装

MarkEdit 式 Mixed 通过离屏验证，覆盖图片渲染、窄窗缩放、滚动和切换 Source。全量测试与 MyGo editor、markdown 测试通过。旧实例正常退出后已原子替换 `~/Applications/md.app`，签名有效，二进制与 `dist/md.app` 一致。

两行顶栏与纸张改版（2026-11-27）的真窗口走查用 `make dogfood`，产物在 `.build/dogfood.<随机>/`：`01-06` 跑同一套预览往返断言，`07-source-outline` 是大纲展开（168 列、当前项白 7% 圆角块），`08-narrow-outline` 是 620 点宽的窄窗（视图图标化、统计角标隐藏），`09-diff` 是 Diff 两张纸同吃 8 点边距。已看过：两行 36+36 与交通灯不重叠、纸 8 点与 9 点圆角在深色桌上的观感、6% 描边可见、角标不压正文、纸顶紧接第二行。未走查：浅色外观的真窗口、真指针下的悬停与标签拖放、角标悬停提示、520 点最小宽度下两行的挤压。

Source / Mixed / Preview 统一这一轮的修前修后对照在 `.build/workspace-review/`：`*-before-after.png`（左旧右新）、`caret.mp4`（36 帧、60 fps 逐帧录制的光标滑行）、`frames/`（逐帧 PNG）、`md.app`（已签名测试包）。修前基线由 `git archive HEAD | tar -x` 到临时目录后用同一 probe 生成，probe 与 overlay 也在该目录。这些是临时产物，`make test` 不会重建，清理 `.build/` 前先另存。

本轮按组件对照 Open Artifact。大纲、查找、标签、Diff、正文和设置的画板、修前与修后截图汇总在 `.build/paper-audit/修前修后.md`。修前代码基线为 `96501d3`。本地截图与画板路径见本文「画板」一节，清理 `.build/` 前先另存需要保留的材料。

`make test`、MyGo 编辑器与 Markdown 测试、独立测试包构建和签名检查均已通过。`BenchmarkDiffPaste` 在同机测两万行，每种情形各测三次，中位约 37/39 ms，分别对应另一侧为空和已有两万行。真实窗口的粘贴耗时待测。

重新导出分栏、窄窗、深色和设置截图，或重建签名测试包：

```sh
mkdir -p .build/paper-audit/after
MD_EDITOR_SCREENSHOTS="$PWD/.build/paper-audit/after" make test
make app APP=.build/paper-audit/after/md.app
codesign --verify --strict .build/paper-audit/after/md.app
```

### 下次验证与安装

- 本轮测试包在 `.build/paper-audit/after/md.app`。收尾时 `dist/md.app` 和 `~/Applications/md.app` 都有运行实例，两处仍是上一版。
- 下次有真窗口操作授权时，先确认草稿和临时 Diff 已妥善保存，再正常退出运行实例。按 [真窗口走查](dogfood.md#跑一遍)检查预览往返、保存及设置，并补验大纲开合、分栏查找和标签拖放。验证通过后按 [安装步骤](dogfood.md#安装)更新安装版。
- 默认应用的系统确认与 Finder 关联仍需真机验证。Mixed 的行内代码底色、原生取色弹层与画板仍有视觉差异。
- 收尾时一次 `make test` 收到 `SIGTRAP`，macOS 崩溃报告的故障线程为 `JSC Heap Collector Thread`。单次详细复测与 `go test -modfile=.build/editor.mod -count=6 ./...` 均通过。若再出现，先用 `go test -modfile=.build/editor.mod -count=1 -json ./...` 定位中断时的测试，并保留对应的 `~/Library/Logs/DiagnosticReports/md-editor.test-*.ips`。
