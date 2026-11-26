# 纸堆界面

## 画板

设计源在 `.build/artifacts/md-ui-directions/project/`。画布入口是 `canvas.json`，每块画板对应一个 `.dc.html` 文件。当前画布在 [本机设计页](http://127.0.0.1:4800/a/art_0mww7hho8f84f9966cdc3c4d4)。

- 「纸堆」页包含源码、混合、预览、分栏和 Diff。
- 「状态与窗口」页包含标签、大纲与查找、设置。
- 「皮肤」「色板与深色」「主题色」页包含四套皮肤、深色亮纸和可拖动的取色器。
- 「默认应用」页以「行内直接设置」和「恢复到之前」为参考。按最终确认，每行单独设置，最近一次成功的单项变更可恢复。

修改画板或清理 `.build/` 之前，先复制设计源到目录外。

取画板截图时，`127.0.0.1:4800` 的画布页面不按看板标题定位，也拿不到 iframe。直接读 `.dc.html`，去掉 `support.js` 后用 Playwright 的 `page.setContent` 渲染，再截 `.win`：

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

`.build/paper-screens`（`MD_EDITOR_SCREENSHOTS`）与 `.build/paper-review`（对照用的缩放截图）都是临时产物，不进版本库。

## 配色与构图

纸张离窗口左右和底边 20 点，纸头高 34 点，纸头横向间距上限 24 点。每张纸有自己的圆角和投在桌面上的阴影。预览纸比源码纸亮一档，预览标题用衬线字。

| 角色 | 浅纸 | 暗纸 |
| --- | --- | --- |
| 源码纸 / 预览纸 | `#FDFCF9` / `#FFFEFB` | `#17181B` / `#191A1D` |
| 主文字 / 弱文字 | `#2B241B` / `#78694F` | `#E9E7E2` / `#9A9899` |
| 控件描边基色 | `#94856C` | `#8A85A0` |
| Markdown 标点 / 注释 / 行内代码 | `#94683C` / `#7B6A4E` / `#6A5A41` | `#C7A584` / `#9A9384` / `#C9BFA8` |

纸、石墨、靛蓝、苔绿采用各自画板的桌面渐变。梅、棕和自定义颜色按取色器的 HSB 值推导桌面、强调色、当前行和代码底色。`settings.json` 保存 HSB，避免重启时丢失亮度。文字与相邻表面的目标对比度是 4.5，控件描边是 3。Mermaid 的强调色跟主题，基础配色跟纸张深浅。公式用纸面正文色。

## 源码统计

默认显示在源码纸右下角，分栏只在左侧编辑纸显示。有选区时汇总选中文字。宽度不足时缩减统计项，完整结果可从提示查看。估算以 `≈` 标识。

默认「Mixed」按每个汉字 1.4 token、其余每四个字符 1 token 计算。「Chinese prose」将汉字系数调为 1.5，「Code」将其余字符的系数调为每 3.5 个字符 1 token。自定义值表示每字符 token 数。统计只在本机计算。

## 默认应用

设置窗口默认 660×520。28 个内容类型按用途分组，可折叠、搜索。每行给出当前应用与单项操作。设置成功且回读确认后，保存该类型和上一个应用的名字、路径。系统取消会保留已有记录。

「Restore previous app」恢复最近一次成功单项修改，记录跨重启保留。原应用消失或系统关联已另行变更时，恢复按钮说明原因。macOS 可能对每一项变更请求系统确认。

## 验收与安装

`make test`、MyGo 编辑器与 Markdown 测试、`make app` 和应用签名检查均已通过。用下方命令重新导出同尺寸分栏、窄窗、深色和设置截图。

```sh
mkdir -p .build/paper-screens
MD_EDITOR_SCREENSHOTS="$PWD/.build/paper-screens" make test
```

2026-11-26 同机对照 `e6364c6`。两万行 `BenchmarkDiffPaste` 离屏基准由约 56/33 ms 增至 70/43 ms，分别对应另一侧为空和已有两万行。真实窗口的粘贴耗时待测。

更新安装版时，先保存草稿并正常退出当前 md。运行 `make dogfood` 检查真实窗口的视图往返、保存及设置页，再按 [安装步骤](dogfood.md#安装)替换 `~/Applications/md.app`。本轮已构建 `dist/md.app`，本机安装版尚未替换。默认应用的系统确认和 Finder 关联也待真机验证。
