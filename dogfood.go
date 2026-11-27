//go:build dogfood

package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"
)

func init() {
	startDogfood = func(a *application) bool {
		if len(os.Args) != 3 || os.Args[1] != "--dogfood" {
			return false
		}
		dir := os.Args[2]
		mygo.App.SetPath(mygo.PathUserData, dir)
		a.prefsPath = filepath.Join(dir, "settings.json")
		mygo.App.SetMenu(a.menu())
		mygo.App.WhenReady(func() {
			a.window()
			go func() {
				if err := a.dogfood(dir); err != nil {
					log.Fatal(err)
				}
				mygo.App.Quit()
			}()
		})
		if err := mygo.App.Run(); err != nil {
			log.Fatal(err)
		}
		return true
	}
}

func (a *application) dogfood(dir string) error {
	shot := func(name string, window *mygo.Window) error {
		img, err := window.CapturePage()
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return os.WriteFile(filepath.Join(dir, name+".png"), img, 0600)
	}
	mygo.RunOnMain(a.toggleOutline)
	if err := shot("01-empty-source", a.win); err != nil {
		return err
	}
	mygo.RunOnMain(func() { a.active.setMode(mixedMode); a.update() })
	if err := shot("02-empty-mixed", a.win); err != nil {
		return err
	}
	var sample strings.Builder
	sample.WriteString("# 预览走查\n\n正文有 **加粗**、[链接](https://example.com) 和 `行内代码`。\n\n> 通过实际窗口确认 Markdown 排版和视图切换。\n\n")
	for i := 1; i <= 8; i++ {
		fmt.Fprintf(&sample, "## 第 %d 节\n\n段落用于观察切换预览后是否定位到对应内容。\n\n- 标题、段落和列表的垂直间距\n- 浅色和深色模式下的文字层级\n\n| 文件 | 状态 |\n| --- | --- |\n| 日常笔记 | 已编辑 |\n\n```js\nconst message = 'markdown';\n```\n\n", i)
	}
	path := filepath.Join(dir, "Preview sample.md")
	if err := os.WriteFile(path, []byte(sample.String()), 0600); err != nil {
		return err
	}
	var t *tab
	mygo.RunOnMain(func() {
		a.toggleOutline()
		a.openFiles([]string{path})
		t = a.active
	})
	if err := shot("03-source", a.win); err != nil {
		return err
	}
	var sourceY, returnedY float64
	var head, returnedHead int
	mygo.RunOnMain(func() {
		editor := &t.doc.source
		at := strings.Index(sample.String(), "## 第 4 节")
		editor.Select(at, at)
		editor.Insert("**从开发入口编辑。**\n\n")
		editor.ScrollTo(editor.Buffer.Snapshot().LineOf(at))
		a.update()
	})
	if err := shot("04-edit", a.win); err != nil {
		return err
	}
	var previewY float32
	mygo.RunOnMain(func() {
		sourceY, head = t.doc.source.ScrollY(), t.doc.source.Selection().Head
		a.togglePreview()
	})
	// CapturePage also draws a frame when the test window is occluded.
	// The preview measures the new layout before applying its scroll target.
	for frame := 0; ; frame++ {
		var settling bool
		mygo.RunOnMain(func() { settling = t.reading.alignPreview || t.reading.alignY != nil })
		if !settling {
			break
		}
		if frame == 4 {
			return fmt.Errorf("preview did not settle at offset %d", t.reading.previewAnchor)
		}
		if _, err := a.win.CapturePage(); err != nil {
			return err
		}
	}
	if err := shot("05-preview", a.win); err != nil {
		return err
	}
	mygo.RunOnMain(func() { previewY = t.scroll.Y; a.togglePreview() })
	if _, err := a.win.CapturePage(); err != nil {
		return err
	}
	if err := shot("06-back-to-source", a.win); err != nil {
		return err
	}
	mygo.RunOnMain(func() {
		returnedY, returnedHead = t.doc.source.ScrollY(), t.doc.source.Selection().Head
	})
	if !a.save(a.win, t, false) {
		return fmt.Errorf("saving the sample failed")
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !strings.Contains(string(saved), "**从开发入口编辑。**") {
		return fmt.Errorf("the saved sample is missing the edit")
	}
	mygo.RunOnMain(func() {
		a.toggleOutline()
		a.update()
	})
	if _, err := a.win.CapturePage(); err != nil {
		return err
	}
	fmt.Printf("outline at 07: %v\n", a.outline)
	if err := shot("07-source-outline", a.win); err != nil {
		return err
	}
	mygo.RunOnMain(func() {
		a.win.SetSize(620, 700)
		a.update()
	})
	if err := shot("08-narrow-outline", a.win); err != nil {
		return err
	}
	var diffTab *tab
	mygo.RunOnMain(func() {
		a.win.SetSize(1080, 750)
		a.toggleOutline()
		diffTab = &tab{diff: &editor.DiffState{
			Old: editor.NewBuffer("Workspace handoff\nDrafts stay local until confirmed.\nRelease: Tuesday\n"),
			New: editor.NewBuffer("Workspace handoff\nDrafts stay local until reviewed.\nRelease: Thursday\n"),
			Editable: true, Layout: editor.DiffSplit, Inline: editor.DiffInlineWordAlt, Wrap: true,
		}}
		a.tabs = append(a.tabs, diffTab)
		a.selectTab(diffTab)
	})
	if err := shot("09-diff", a.win); err != nil {
		return err
	}
	// Leave no draft behind, so quitting does not wait on a confirmation.
	mygo.RunOnMain(func() {
		diffTab.diff.Old.Set("")
		diffTab.diff.New.Set("")
	})
	mygo.RunOnMain(a.showSettings)
	if err := shot("10-settings-general", a.settingsWindow); err != nil {
		return err
	}
	mygo.RunOnMain(func() {
		a.settingsPage = editorPage
		a.settingsWindow.Invalidate()
	})
	if err := shot("11-settings-editor", a.settingsWindow); err != nil {
		return err
	}
	mygo.RunOnMain(func() {
		a.settingsPage = appearancePage
		a.invalidateSettings()
	})
	if err := shot("12-settings-appearance", a.settingsWindow); err != nil {
		return err
	}
	mygo.RunOnMain(func() {
		a.settingsPage = defaultAppsPage
		a.invalidateSettings()
	})
	if err := shot("13-settings-default-apps", a.settingsWindow); err != nil {
		return err
	}
	fmt.Printf("Screenshots and saved Markdown: %s\nSource Y: %.1f → %.1f; Preview Y: %.1f; caret: %d → %d\n", dir, sourceY, returnedY, previewY, head, returnedHead)
	if sourceY == 0 || previewY == 0 || sourceY != returnedY || head != returnedHead {
		return fmt.Errorf("preview round trip lost the reading or editing position")
	}
	return nil
}
