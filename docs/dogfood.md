# 开发自查与安装（`make dogfood`）

面向 Agent 的「自己用它」入口。改了交互、焦点、滚动、预览或设置之后，单元测试能守住控件与快捷键，但看不出真实窗口里的错位、跳位和空白。这里记录怎么用真窗口跑一遍、怎么读结果，以及安装与安装版验证。

## 何时用

- 改动涉及跨视图往返、滚动位置、焦点归属、图形渲染或设置生效。
- 要确认安装到 `~/Applications/md.app` 的包与仓库构建一致。
- 单靠 `ui.Tester` 无法覆盖的布局问题（尺寸、遮挡、AppKit 行为）。

## 跑一遍

```sh
make dogfood   # 构建带 dogfood 标签的二进制，在临时目录跑脚本场景
```

产物在 `.build/dogfood.<随机>/`：

- `NN-*.png`：每一步的窗口截图（空文档、Mixed、源码、编辑、预览、返回、大纲展开、窄窗、Diff、四页设置）。
- `Preview sample.md`：脚本写入、编辑并保存后的示例文档，可直接读回确认存盘内容。
- stdout：`Source Y: 进入前 → 返回后`、`Preview Y`、`caret` 前后值。

脚本以非零退出表示真实故障：预览未在预期帧数内定位、返回源码后滚动或选区与进入前不一致、存盘内容缺失。**这三条就是当前的自查完成标准。**

改了布局而截图里看不到变化时，先怀疑截图时机：`RunOnMain` 里的状态变更到 `CapturePage` 读回之间可能还差一帧。多 `CapturePage` 一次再存图，确认是状态问题还是录制问题。

脚本末尾不能留下未保存的草稿（包括新建的 Diff），否则退出会停在确认面板上，进程挂住不返回。

## 不打扰用户的真窗口走查（offstage）

在 offstage 的虚拟显示器上跑构建版，用户在物理桌面上的实例不碰。2026-11-28 已按这套流程跑过一轮。

- 先给构建版一个独立身份。拷一份 `dist/md.app`，用 `PlistBuddy` 把 `CFBundleIdentifier` 改成 `com.runminton.md-walk`、`CFBundleName` 改成 `MDWalk`，再 `codesign --force --sign -`。**不要用 `cua.getApp("md")`**：按名字会命中和安装版同 bundle id 的任何副本，本仓 `.build` 下旧副本被 LaunchServices 登记过，会直接启动那个旧版并在用户屏幕上开一个窗口。遇到就 `terminate()` 并用 `lsregister -u <旧 bundle>` 注销登记。
- 每次改完代码先 `make app`，再重新拷一份并重签名。旧标签页里的进程跑的是旧二进制，不要拿它的行为下结论。截图落在 `.build/walk/`，可直接作为验收证据。
- 启动用 `open -n -g --env HOME=<临时目录> -a <构建版>`，`-g` 不抢焦点，独立 HOME 不动用户的 `workspace.json`。主窗口有时直接落在虚拟显示器；**设置窗口默认开在物理屏幕**，开出来立刻 `offstage place --window <id>` 搬走。
- 每次 GUI 调用前后配 `offstage handoff begin/end`，窗口 id 要对得上。CUA 的 App 绑定跟着应用的前台窗口跑，**设置窗口开着时读到的 AX 树是设置窗口**，先关掉它再操作主窗口。
- 键盘：`pressKey` 的方向键要写 `Left`/`Right`/`Up`/`Down`，写 `left` 会报 `keyNotFound`；翻页与空格不生效，滚动用 `w.scroll([x,y],"down",页数)`。`⌘B`、`⌥⌘1`、`⇧⌘.` 这类组合直接写 `cmd+b`、`cmd+alt+1`、`cmd+shift+period`。
- 编辑器会把 Tab 吃成缩进，所以从编辑器无法用 Tab 走到顶栏，焦点环只能靠菜单键位与指针验。
- 收尾：删掉带草稿的标签会在退出时弹确认面板，进程挂着不退；用 CUA 点 Don't Save，或先关掉脏标签。最后确认虚拟显示器上没有残留窗口。

## 真窗口走查清单

2026-11-28 已用 offstage 的虚拟显示器跑过一轮，结果在 `docs/backlog.md`「真窗口走查」。下面保留仍需人工确认的部分。

离屏截图能守住的不用重复看，这里只列 `ui.Tester` 覆盖不到、必须在真窗口按的：

- 菜单键位逐个按：`⇧⌘[` / `⇧⌘]`、`⌃⌘←` / `⌃⌘→`、`⌥⌘1–6`、`⌥⌘0`、`⇧⌘7/8/9`、`⇧⌘.`、`⌘K`、`⌥⌘W`、`⇧⌘O`、`⇧⌘T`、`⇧⌘D`、`⇧⌘R`。（2026-11-28 已全部生效。）带 Shift 的标点最容易在 NSMenuItem 上失配，失配的改法见 `docs/mygo.md`。
- 标签：悬停把圆点换成叉、关闭叉的命中手感、标签拖拽。（双击改名、点别处提交、Esc 取消、Don't Save 不入恢复栈已验。）
- Format：Source / Mixed / Split 生效，Preview 与非 Markdown 文档只出状态提示、不改文本。（已验。）
- 中文输入法下的改名、`⌘B/I/K`，以及一次撤销。（改名当时用 `setValue` 写入，没经过输入法。）
- Tab 走顶栏、标签、编辑器、设置页签。已知编辑器会把 Tab 吃成缩进，从编辑器无法用 Tab 离开，见 `docs/backlog.md`「遗留」。
- Mixed 里把 Mermaid 滚出再滚回，图高不跳。（已验，并修了一处跳转后不出图。）
- 空文档、520 宽、浅色、深色各一遍。（浅色与深色已验，520 宽未验。）

## 写法（`dogfood.go`，`//go:build dogfood`）

- `init()` 给 `main.go` 的 `startDogfood` 钩子赋值；带 `--dogfood <dir>` 时接管启动，返回 `true` 阻止正常启动。
- 用 `mygo.App.SetPath(mygo.PathUserData, dir)` 隔离用户数据，不读写用户的 `workspace.json` 与 `settings.json`。
- 步骤用 `mygo.RunOnMain` 调应用自身函数（`setMode`、`togglePreview`、`openFiles`、`save`、`showSettings`），不合成按键。合成输入需要辅助功能权限，且会抢用户焦点。
- 结束时 `mygo.App.Quit()`。中途失败 `log.Fatal`，非零退出。

## 踩过的坑

- **离屏或被遮挡的窗口不推帧。** 布局与动画只在绘制时前进；`Window.CapturePage()` 会先重画一帧，所以把截图当推进手段。等待某个状态收敛时循环「CapturePage → 读状态」，不要 `time.Sleep` 空转。
- **`ScrollState.ScrollTo` 需要多帧。** 想在单帧内定稿滚动（例如进入预览时），直接写 `ScrollState.Y`，但必须在 `TrackScroll` 之前，见 `docs/ui.md`「预览排版与来回定位」。
- **`os.Args` 必须严格匹配。** 该钩子只在参数正好是 `--dogfood <dir>` 时接管，避免污染正常启动。
- **截图是窗口内容，不是屏幕。** 标题栏、Dock、其他应用不会出现；要看与邻居的视觉比例得用真实截图。

## 安装

```sh
make app
scratch=$(mktemp -d "$HOME/Applications/.md-install.XXXXXX")
ditto dist/md.app "$scratch/md.app"
# 用 renameatx_np(RENAME_SWAP) 原子换入，再把旧包移到 .build/previous-install.*
```

理由：直接 `ditto` 覆盖正在运行的 bundle 会与 LaunchServices 打架；原子交换能让 Finder 与 Dock 看到完整的新包，旧包留在 `.build` 便于回退。

先正常退出 `md`，有草稿就按退出提示保存。已命名的标签会记录到 `~/Library/Application Support/Markdown Editor/workspace.json`，开启恢复设置时下次启动会重新打开。安装前把该文件与旧包一起备份。临时 Diff 只存在于内存，退出前需要另存比较内容。

应用改动验证通过后，直接更新本机安装版。用 `NSRunningApplication.runningApplications(withBundleIdentifier:)` 按 `bundleURL` 找到实例，调 `terminate()` 走 `OnBeforeQuit`，等待退出后再用 `renameatx_np` 交换。草稿确认阻止退出时，保留运行中的实例与草稿。

替换后核对三件事：`codesign --verify --strict`、`cmp` 新旧二进制与 `go version -m` 里的 `dep github.com/egoist/mygo` 版本、`open -g -a` 启动后用 `CGWindowListCopyWindowInfo` 确认有该 pid 的 layer 0 主窗口。

已验证（2026-11，Mixed 改版）：先 `ditto dist/md.app` 到 `$HOME/Applications/.md-install.*` 暂存并校验签名，备份 `workspace.json`，再 `kill -TERM` 并按 0.25 秒轮询到进程消失（`OnBeforeQuit` 已写出会话），然后 `renameatx_np` 交换、把旧包移到 `.build/previous-install.*`。无草稿时全程在几秒内完成，退出后无残留实例。

可直接复用的换包片段（本机验证过三次，均为原子交换）：

```sh
stamp=$(date +%Y%m%d-%H%M%S)
scratch=$(mktemp -d "$HOME/Applications/.md-install.XXXXXX")
ditto dist/md.app "$scratch/md.app"
mkdir -p ".build/previous-install.$stamp"
cp "$HOME/Library/Application Support/Markdown Editor/workspace.json" ".build/previous-install.$stamp/"
swift .build/swap.swift "$scratch/md.app" "$HOME/Applications/md.app"   # renameatx_np(AT_FDCWD, a, AT_FDCWD, b, UInt32(RENAME_SWAP))
mv "$scratch/md.app" ".build/previous-install.$stamp/md.app" && rmdir "$scratch"
```

`swap.swift` 只有五句：`import Darwin`，取两个路径，`renameatx_np(AT_FDCWD, args[1], AT_FDCWD, args[2], UInt32(RENAME_SWAP))`，返回非 0 就 `perror` 退出。

判断「能不能安全换掉正在用的实例」：给目标 pid 发 `SIGTERM` 即可，MyGo 的 `quitOnSignals` 会转成 `App.Quit()` 并走 `OnBeforeQuit`。**有未保存草稿时进程不会退出**，会停在自己的确认面板上（10 秒内 `kill -0` 仍成立）。据此决定停手让用户自己保存，而不是强杀。

核对「装进去的是不是刚编出来的那份代码」时不要比 hash：`codesign` 会写入签名，同一份代码未签名与签过名的字节数不同。用 `cmp` 比候选包与安装包里的二进制（同源同签名），或用 `size -m` 比 `__text`、`__rodata`、`__data` 各段大小。

## 最近一次安装

2026-11-28 把 `be28334` 换入 `~/Applications/md.app`。用户实例先 `SIGTERM`，0.5 秒自行退出（无草稿）；`renameatx_np(RENAME_SWAP)` 原子换入，旧包与 `workspace.json` 留在 `.build/previous-install.20261128-034015`。核对通过：`codesign --verify --strict`、安装包与 `dist` 二进制 `cmp`/md5 一致、隔离 HOME 加 `-g` 启动后出现 layer 0 主窗口。当时的真窗口按键验收未做，已于同日补上，见「真窗口走查清单」。

**当前状态：安装版与仓库一致。** 2026-11-28 22:11 又把 `d2deecb`（含 Mixed 跳转补帧、状态条随视图清空、行级 Format 只写差异字节）换入 `~/Applications/md.app`。用户实例 `SIGTERM` 后 0.5 秒自行退出（无草稿），原子换入，旧包与 `workspace.json` 在 `.build/previous-install.20261128-221109`。核对：`codesign --verify --strict`、与 `dist` 二进制 `cmp` 一致、`dep github.com/egoist/mygo v0.10.0`、隔离 HOME 加 `-g` 启动后出现 `smoke-check.md` 的 layer 0 窗口。

## 安装版验证

```sh
home=$(mktemp -d "$PWD/.build/dock-probe.XXXXXX")
open -n -g --env "HOME=$home" -a "$HOME/Applications/md.app" "$PWD/.build/md-smoke.md"
```

再用 `NSRunningApplication.runningApplications(withBundleIdentifier:)` 按 `bundleURL` 找到进程，`CGWindowListCopyWindowInfo` 确认有 layer 0 窗口，最后 `terminate()`。`-g` 不抢焦点，独立 `HOME` 不碰用户数据。

要截真窗口（含交通灯）用窗口 id：

```sh
screencapture -x -o -l "$wid" shot.png    # wid 取自 CGWindowListCopyWindowInfo 的 kCGWindowNumber
```

`optionOnScreenOnly` 查不到主窗口时，换 `optionAll` 再看：窗口在别的 Space、被最小化或是刚启动都会出现这种差异。确认「跑的是刚装的那份」用 `ps -o lstart -p <pid>`，启动时间应晚于安装写入时间，再用 `cmp` 比二进制。

**不要** 对用户正在使用的实例做自动化：会抢焦点，也可能触发草稿确认面板。

测运行内存用 `footprint -p <PID> --swapped`。对比时固定窗口尺寸，分别量空白窗口、普通 Markdown 预览、渲染 Mermaid 和公式后、回到空白文档并等待 30 秒后。总量会随窗口绘制浮动，`IOSurface` 是图形缓冲，`WebKit malloc` 会随 JavaScriptCore 渲染环境的创建和释放变化。

启动台有独立图标缓存。`NSWorkspace.icon(forFile:)` 可验证系统从应用包取到的图标。更新后若启动台仍显示旧图或通用占位图，先用 `lsregister -f` 重新登记 `~/Applications/md.app`，再征得用户同意重启 Dock（`killall -TERM Dock`）。macOS 15 可只读查询 `$(getconf DARWIN_USER_DIR)com.apple.dock.launchpad/db/db`，用 `apps.bundleid` 定位应用，取 `image_cache.image_data` 检查实际缓存。已在这台机器验证：2026-11 换图标后，只读 `NSWorkspace` 仍返回 824/1024，而启动台 `image_cache` 存着通用占位图；`lsregister -f` 加重启 Dock 后，缓存变为 `#` 图标，可见宽度 206/256，与 Vimpo、Rex 一致。

图标宽度检查用 `NSWorkspace.shared.icon(forFile:)` 的 TIFF 转 `NSBitmapImageRep`，扫描中线 alpha > 0.25 的像素跨度。满幅是 1024/1024，正常约 824/1024。注意同一个包在旧安装位置可能报满幅，这不是打包错误，先复核路径与缓存。

已验证：安装版能启动、原生窗口显示内容、`make dogfood` 全流程通过。未验证：Dock 并排观感、系统默认应用切换、中文输入法、真实 Finder 双击与拖放、系统保存/打开面板。完整边界见 `AGENTS.md`「未验证」。
