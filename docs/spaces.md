# 跨桌面唤出与桌面焦点

`main.go::(*application).window` 建主窗口时调 `setMoveToActiveSpace`（`settings_darwin.m`），给窗口永久加上 `NSWindowCollectionBehaviorMoveToActiveSpace`。这样在任何桌面点 Dock 都能把窗口带过来，代价是切回该桌面时前台可能被别的应用拿走。2026-11 在这台机器上复现、取证过，公开 API 下两个需求互斥，当前选择保留常驻标记。

## 现象

- 桌面 3 上 md 前台可输入，切到桌面 4 再切回 3，md 仍原地可见但落在别的窗口后面，菜单栏显示的是另一个应用。
- 从别的桌面点 Dock 唤出也会以同样的方式结束，虽然当次窗口确实移动过来了。
- 菜单栏归属才是判据。只看窗口层级会误判成 z-order 问题。

## 机制

- Apple 对该选项的原文：`When the window becomes active, move it to the active space instead of switching spaces.` 标记在窗口「变为活动」的瞬间被读取。
- 窗口带这个标记时，那张桌面不把它当作固定归属的前台窗口，返回时 macOS 激活该桌面上的另一个应用。窗口本身还在，所以看起来只是掉下去一层。
- 标记不在时 macOS 走默认路径：激活跨桌面的应用会把用户带到应用所在桌面，窗口不跟过来。

## 已验证的失败路径（不要重跑）

1. **只在 `applicationShouldHandleReopen` 里临时挂标记，`Show()` 返回后立刻还原。** 窗口不跟过来。
2. **md 失焦时挂标记，窗口成为 key 时摘掉。** 唤出成立：日志里窗口从别的桌面落到当前桌面，全程没有 `space-changed`。但返回时焦点又被别的应用拿走，等于把原问题换回来。
3. **切回桌面后由应用自己抢回前台。** 没有上线。判据只能取「md 刚失焦」，区分不了「离开时 md 是前台」和「在同一桌面上点了别的应用」，会在用户切回时误抢焦点。

第 1 条和调用时机有关，同一台机器上的时间线：

```
118.049 win-became-key   md 被激活，窗口仍在别的桌面（onSpace=0）
118.222 arm              reopen 回调此时才挂标记，晚了 173ms
118.331 space-changed    桌面被切走，落回后前台是 com.superlogical.rex
```

也就是说切换决定在激活那一刻已经做完，`applicationShouldHandleReopen` 再动手来不及。

## 未尝试

- 用私人 API 自己搬窗口：`CGSGetActiveSpace` 取当前桌面，`CGSMoveWindowsToManagedSpace` 把窗口移过去再激活。yabai 走这条，风险是私有接口随系统变化。
- 多显示器、以及「显示器有单独空间」的组合没有测。

## 取证

查某个窗口在哪张桌面，`mask` 取 7 表示全部空间类型：

```swift
@_silgen_name("CGSMainConnectionID") func CGSMainConnectionID() -> UInt32
@_silgen_name("CGSCopySpacesForWindows") func CGSCopySpacesForWindows(_ cid: UInt32, _ mask: Int32, _ w: CFArray) -> Unmanaged<CFArray>?
@_silgen_name("CGSGetActiveSpace") func CGSGetActiveSpace(_ cid: UInt32) -> Int
// 窗口取自 CGWindowListCopyWindowInfo，筛 layer == 0 与 kCGWindowIsOnscreen
// CGSCopySpacesForWindows(cid, 7, [wid])
```

应用内打点用四类通知，每条记 `NSWorkspace.frontmostApplication.bundleIdentifier`、`NSApp.isActive`、`window.isOnActiveSpace`、`window.collectionBehavior`：

- `NSApplicationWillBecomeActiveNotification`、`DidBecomeActive`、`DidResignActive`
- `NSWindowDidBecomeKeyNotification`、`DidResignKeyNotification`
- `NSWorkspaceActiveSpaceDidChangeNotification`
- `NSWorkspaceDidActivateApplicationNotification`

单条事件没有意义，要看「窗口成为 key」和「space 变化」的先后。`isOnActiveSpace` 在切换刚开始时就已经翻成 false，用它判断「用户是否已在该桌面」会晚一步。

## 复现

桌面 A 上让 md 前台可输入，切到桌面 B，直接切回 A。菜单栏不是 md 即复现。
