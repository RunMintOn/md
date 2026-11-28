# 发布、README 素材与 awesome-mygo 收录

对外发布相关的事实与踩坑。仓库内部的构建、界面与测试规则见 `AGENTS.md` 与 `docs/`，本文只记对外那部分。

## 仓库现状（2026-11-28）

- 公开仓库 `RunMintOn/md`，默认分支 `main`，许可证 MIT（`LICENSE`），topics 已设（macos、markdown、markdown-editor、mygo、golang、native-ui、diff）。
- `README.md` 英文、`README.zh-CN.md` 中文，两版结构一致：居中图标、四个徽章（macOS 13+、Go 1.27、MyGo v0.10.0、MIT）、语言切换、四张截图、视图表、写作、文件、Diff、外观、构建、代码结构、现状、许可。
- 没有 `mygo.json`：应用由 `Makefile` 手工组装 bundle，不走 `mygo build`。这决定了 awesome-mygo 拿不到本仓图标（见下）。
- 没有签名、公证的发行包，README 的「现状」一节已写明要从源码构建。

## README 截图的生成

截图是离屏渲染，不进版本库的探针挂进包即可，方法同 `docs/paper-ui.md`「原生取样」（overlay + 不存在的目标文件名）。

```sh
mkdir -p .build/readme-shots
cat > .build/readme-shots/overlay.json <<'JSON'
{"Replace": {"readme_shots_probe_test.go": ".build/readme-shots/native_test.go"}}
JSON
go test -modfile=.build/editor.mod -overlay=.build/readme-shots/overlay.json \
  -run '^TestReadmeShots$' -count=1 .
```

- 探针用 `ui.NewTester(a.view, 1440, 900)`、`SetScale(2)`、`SetTitleBar(ui.TitleBar{Left: 70, Height: 36})`，`doc.mode` 切视图，`saveTestImage` 存 PNG；示例文档写在探针里的常量（`readmeSample` / `readmeMixed` / `readmeDiffOld`）。
- `doc.scroll.Y` 对 Mixed 无效，界面不出图的段落改为缩短示例文档，别指望滚动。
- 转 WebP 用 `cwebp`：本机 ffmpeg 没有 libwebp 编码器（`Unknown encoder 'libwebp'`）。先 `ffmpeg -vf scale=1800:-1 -pix_fmt rgba` 缩到 1800 宽，再 `cwebp -q 86`，单张 33–100 KB。
- 图标 `docs/images/icon.png` 由 `assets/01_hash_cursor.svg` 用 AppKit 脚本按 512 渲染（`NSImage` 直接读 SVG）。**不要**用 `scripts/build-icon.swift`：它按 Dock 光学尺寸内缩 9.75%，README 里需要满幅。
- UI 改动后这批截图会过期，需要重跑探针并重新转码；探针本身不提交。

## awesome-mygo 收录

数据在 `yldm-tech/awesome-mygo` 的 `packages/catalog/data/apps/<slug>.json`，一条一个文件。入口是 issue，由机器人转成 PR。

### issue 正文格式

三部分缺一不可，缺了机器人直接忽略（`.github/workflows/issue-submission.yml` 要求正文含 `` `packages/catalog/data/` ``）。

```
Showcase: `packages/catalog/data/apps/md.json`

```json
{ 完整条目，字段与 app.schema.json 一致 }
```

Screenshot: https://raw.githubusercontent.com/RunMintOn/md/main/docs/images/split.webp
```

- 冒号前的中文/英文类目名不限，解析只看 `packages/catalog/data/<dir>/<slug>.json` 里的目录（`apps`、`ui`、`state`、`templates`、`ai`、`plugins`、`articles`、`docs`）。
- `Screenshot:` 可选（仓库 README 有图时机器人自己去取），但要的是 https 图片直链，不能有空格。
- 提交后机器人开 PR 并关闭 issue。

### 会被 CI 判红的规则

- **`summary` 加固定尾句后，显示宽度必须 ≤160 列**，五种语言各算一遍，CJK 记 2 列。这条在 `packages/catalog/src/catalog.test.ts`「gives every app page its own description that fits the snippet」，尾句取自 `locales/<lang>.json` 的 `app_desc_tail`。英文尾句 `A desktop app by {x}, built with Go and MyGo.` 占 52 列，所以英文 summary 上限约 108 列。**单个页面还会检查与其它应用不重复。**
- `description`（详情文案）没有长度上限，schema 只要求有 `en`。
- `slug` 匹配 `^[a-z0-9-]+$`；`platforms` 取 `win|linux|mac` 子集；`kind` 取 `native|web`；`group` 取 `agents|dev|ai|network|notes|system|devices|media|game|chat`（Markdown 与文档归 `notes`）。
- 图标：机器人只读 `mygo.json` 里的 `icon`，或 `mygo.json` 同级的 `resources/icon.png`。本仓两者都没有，站点改用作者 GitHub 头像占位。要换成本仓图标，需要在提交 PR 上添加 `apps/web/public/icons/md.webp` 并写 `"icon": { "file": "md.webp" }`，或给仓库补一个真实的 `mygo.json`（**未验证**，本仓的 Makefile 不读它，加了属于配置与实际构建不一致，需先决定）。

### 踩坑

- **PR 分支在对方仓库**（`submit/showcase-<slug>-<hash>`），提交者没有写权限。`Complete submission` 跑失败时，自己能做的只有在 PR 下评论给出可直接替换的完整 JSON，等维护者改；重新开 issue 会再开一个重复 PR（站点只限制每人的未决数量，不查重复）。
- 机器人会补图标、截图与五语言文案；文案已经齐全时它保留原文（PR 评论里写明 "Copy: kept"）。
- 手工核对宽度：

```sh
python3 - <<'PY'
import re
w = lambda s: sum(2 if re.match(r'[\u1100-\u115F\u2E80-\uA4CF\uAC00-\uD7A3\uF900-\uFAFF\uFE30-\uFE4F\uFF00-\uFF60\uFFE0-\uFFE6]', c) else 1 for c in s)
PY
```

### 当前状态（2026-11-28）

- issue `#1036` 已关闭，机器人开了 PR `#1037`（条目 `apps/md.json`，`group: notes`、`platforms: [mac]`、`kind: native`）。
- PR 的 `check` 红：初版英日韩 summary 加尾句后为 180/202/187 列。已在 PR 评论给出改短后的五语言 `summary`（139/136/138/138/124 列），等维护者替换后 CI 才会转绿。
- 图标仍是作者头像占位，同一评论里说明了本仓图标位置。
- 未定：维护者可能改写文案、`group` 或截图的取舍；上线后站点地址形如 `awesomemygo.dev/showcase/md`。
