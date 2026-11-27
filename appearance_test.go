package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCompactToolbarAndOverflowTabs(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add(nil, "")
	view := ui.NewTester(a.view, 520, 360)
	view.SetTitleBar(ui.TitleBar{Left: 70, Height: 36})
	source, ok := view.Find("Markdown source")
	if !ok || source.Y < 83 || source.Y > 90 {
		t.Fatalf("the editor should start below the two rows: %+v", source)
	}
	for _, label := range []string{"Source", "Mixed", "Preview", "Split", "Wrap lines", "Find", "Save", "Open…"} {
		box, ok := view.Find(label)
		if !ok || box.X < 70 || box.X+box.W > 520 || box.Y+box.H > 36 {
			t.Fatalf("%s is outside the title row: %+v", label, box)
		}
	}
	for _, label := range []string{"New Markdown", "New Diff"} {
		box, ok := view.Find(label)
		if !ok || box.X < 8 || box.X+box.W > 512 || box.Y < 36 || box.Y+box.H > 72 {
			t.Fatalf("%s is outside the tab row: %+v", label, box)
		}
	}

	for i := range 8 {
		a.add(nil, fmt.Sprintf("/tmp/%02d-long-document-filename-for-the-tab-strip.md", i))
	}
	latest := a.active
	view.Frame()
	if err := view.Click("Open tabs"); err != nil {
		t.Fatal(err)
	}
	if err := view.ChooseMenuItem(a.tabs[0].name()); err != nil {
		t.Fatal(err)
	}
	if a.active != a.tabs[0] {
		t.Fatal("the tab picker did not activate the first document")
	}
	if err := view.Click("Open tabs"); err != nil {
		t.Fatal(err)
	}
	if err := view.ChooseMenuItem(latest.name()); err != nil {
		t.Fatal(err)
	}
	close, ok := view.Find("Close " + latest.name())
	newTab, _ := view.Find("New Markdown")
	if a.active != latest || !ok || close.X < 0 || close.X+close.W > newTab.X {
		t.Fatalf("the activated tab did not scroll into view: %+v", close)
	}
}

func TestDirtyTabSwapsDotForClose(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add(nil, "draft.md")
	a.active.doc.source.Insert("draft")
	view := ui.NewTester(a.view, 900, 520)
	if _, ok := view.Find("Unsaved changes"); !ok {
		t.Fatal("an idle dirty tab did not show its unsaved indicator")
	}
	tab, _ := view.Find("draft.md")
	view.Move(tab.X+8, tab.Y+8)
	view.Frame()
	if _, ok := view.Find("Unsaved changes"); ok {
		t.Fatal("the unsaved dot stayed beside the close control")
	}
	if _, ok := view.Find("Close draft.md"); !ok {
		t.Fatal("hovering the tab did not reveal its close control")
	}
	view.Move(880, 500)
	view.Frame()
	if _, ok := view.Find("Unsaved changes"); !ok {
		t.Fatal("leaving the tab did not give the unsaved dot back")
	}
}

func TestDragTabBeforeAnotherTab(t *testing.T) {
	a := &application{drawing: newDrawing()}
	for _, name := range []string{"first.md", "second.md", "third.md"} {
		a.add(nil, name)
	}
	view := ui.NewTester(a.view, 900, 520)
	first, _ := view.Find("first.md")
	third, _ := view.Find("third.md")
	view.Press(third.X+8, third.Y+8)
	view.Move(first.X+8, first.Y+8)
	view.Release(first.X+8, first.Y+8)
	if a.tabs[0].name() != "third.md" || a.tabs[1].name() != "first.md" || a.tabs[2].name() != "second.md" {
		t.Fatalf("dropping on the left reordered tabs incorrectly: %s, %s, %s",
			a.tabs[0].name(), a.tabs[1].name(), a.tabs[2].name())
	}
}

const sampleMarkdown = "# 工作区交接：项目与本机\n\n" +
	"记录本周已经确认的工作区。路径均相对于 `~/20-dev/10-projects/`，分支以本机为准。\n\n" +
	"先运行 `git status --short`，再检查远端地址和最近提交。详情见[交接清单](https://example.com/notes)。\n\n" +
	"## 已确认的项目\n\n" +
	"| 项目 | 本地目录 | 分支 |\n| --- | --- | --- |\n" +
	"| Palimpsest | `16-palimpsest-obsd` | main |\n" +
	"| Wick | `22-local-deck` | main |\n" +
	"| Galley | `31-galley` | workbench |\n\n" +
	"> 文件有未提交的改动时，先保留草稿，再与远端核对。\n\n" +
	"```sh\ngit status --short\ngit branch --show-current\n```\n"

func TestEditorScreenshots(t *testing.T) {
	out := os.Getenv("MD_EDITOR_SCREENSHOTS")
	if out == "" {
		t.Skip("set MD_EDITOR_SCREENSHOTS to export view snapshots")
	}
	a := &application{drawing: newDrawing()}
	a.add(nil, "")
	view := ui.NewTester(a.view, 1080, 750)
	view.SetScale(2)
	view.SetDark(true)
	view.SetTitleBar(ui.TitleBar{Left: 70, Height: 36})
	save := func(name string) {
		t.Helper()
		view.Frame()
		saveTestImage(t, filepath.Join(out, name+".png"), view.Image())
	}
	save("empty-dark")
	a.tabs = nil
	a.add([]byte(sampleMarkdown), "/tmp/workspace-notes.md")
	doc := a.active
	doc.mode = splitMode
	save("workspace-dark")
	view.SetDark(false)
	save("workspace-light")
	view.SetSize(1440, 900)
	save("workspace-reference-size")
	view.SetSize(1080, 750)
	view.SetDark(true)
	for _, size := range []struct {
		name string
		w, h int
	}{
		{"narrow", 520, 750}, {"short", 1080, 360}, {"minimum", 520, 360},
	} {
		view.SetSize(size.w, size.h)
		save("workspace-" + size.name)
	}
	view.SetSize(1080, 750)
	doc.mode = mixedMode
	save("mixed-dark")
	if view.HasText("|") {
		t.Fatal("a table's closing pipe rendered as a separate block")
	}
	doc.mode = previewMode
	save("preview-dark")
	a.outline = true
	doc.openReadingFind()
	doc.reading.find.query = "git status"
	save("find-outline-dark")
	view.SetSize(520, 360)
	view.SetDark(false)
	save("find-outline-minimum")
	doc.closeReadingFind()
	a.outline = false
	view.SetSize(1080, 750)
	view.SetDark(true)
	a.add([]byte("# Changelog\n"), "/tmp/An intentionally long changelog filename for the tab strip.md")
	a.newDiff()
	a.active.diff.Old.Set("Workspace handoff\nDrafts stay local until confirmed.\nRelease: Tuesday\n")
	a.active.diff.New.Set("Workspace handoff\nDrafts stay local until reviewed.\nRelease: Thursday\n")
	view.Frame()
	fold, _ := view.Find("Fold unchanged")
	wrap, _ := view.Find("Wrap lines")
	find, _ := view.Find("Find")
	t.Logf("Diff toolbar at 1080 pt: fold/wrap gap %.0f pt, wrap/find gap %.0f pt",
		wrap.X-fold.X-fold.W, find.X-wrap.X-wrap.W)
	view.Move(find.X+find.W/2, find.Y+find.H/2)
	save("comparison-dark")

	a.add([]byte(`<!DOCTYPE html>
<html lang="zh-CN"><head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>项目交接</title>
</head>
<body>
  <nav class="navfoot">
    基于源码阅读：<br><span class="mono">index.ts</span>
    <a href="#config">配置项与验证方法</a>
  </nav>
</body>
</html>
`), "markup.html")
	save("html-dark")
}

func TestTabStatesScreenshots(t *testing.T) {
	out := os.Getenv("MD_EDITOR_SCREENSHOTS")
	if out == "" {
		t.Skip("no output directory")
	}
	a := &application{drawing: newDrawing()}
	a.add([]byte("first"), "/tmp/first.md")
	a.add([]byte("second"), "/tmp/second.md")
	a.active.doc.source.Insert("edit ")
	a.add([]byte("third"), "/tmp/third.md")
	view := ui.NewTester(a.view, 900, 520)
	view.Move(880, 500)
	view.Frame()
	saveTestImage(t, filepath.Join(out, "tabs-idle.png"), view.Image())
	box, _ := view.Find("second.md")
	view.Move(box.X+box.W/2, box.Y+box.H/2)
	view.Frame()
	saveTestImage(t, filepath.Join(out, "tabs-hover.png"), view.Image())
	a.requestRename(a.tabs[1])
	view.Frame()
	saveTestImage(t, filepath.Join(out, "tabs-rename.png"), view.Image())
}

func TestTabWidthDoesNotChangeWhenDirty(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add(nil, "draft.md")
	view := ui.NewTester(a.view, 900, 520)
	before, _ := view.Find("Close draft.md")
	a.active.doc.source.Insert("x")
	view.Frame()
	after, _ := view.Find("Close draft.md")
	if before != after {
		t.Fatalf("the tab moved when it became dirty: %+v then %+v", before, after)
	}
}
