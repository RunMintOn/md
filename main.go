package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

const appName = "Markdown Editor"

const (
	sourceMode = iota
	mixedMode
	previewMode
	splitMode
)

type tab struct {
	doc          *document
	diff         *editor.DiffState
	mode         int
	width        float32
	scroll       ui.ScrollState
	sourcePane   ui.Handle
	mixedScroll  ui.ScrollState
	sourceScroll float64
	mixed        *mixedEdit
	parse        *parser.Document
	parseTail    *parser.Document
}

func (t *tab) name() string {
	if t.doc != nil {
		return t.doc.name()
	}
	return "Text Diff"
}

func (t *tab) dirty() bool {
	if t.doc != nil {
		return t.doc.source.Buffer.Modified()
	}
	return t.diff.Old.Len() != 0 || t.diff.New.Len() != 0
}

type application struct {
	win     *mygo.Window
	tabs    []*tab
	active  *tab
	drawing drawing
	status  string
	busy    bool
	closing bool
}

func main() {
	app := &application{drawing: newDrawing()}
	mygo.App.SetName(appName)
	mygo.App.SetMenu(app.menu())
	mygo.App.OnOpenFile(func(path string) {
		mygo.App.WhenReady(func() {
			app.openFiles([]string{path})
			app.window()
		})
	})
	mygo.App.OnActivate(func(visible bool) {
		if !visible {
			app.window()
		}
	})
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if app.closing || app.win == nil || !app.hasDrafts() {
			return
		}
		e.PreventDefault()
		app.requestClose(nil, true)
	})
	mygo.App.WhenReady(func() {
		app.openFiles(os.Args[1:])
		app.window()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *application) window() {
	if a.win != nil {
		a.win.Show()
		return
	}
	if a.active == nil {
		a.add(nil, "")
	}
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title: appName, Width: 1080, Height: 750, MinWidth: 520, MinHeight: 360,
		StateKey: "editor", Content: ui.View(a.view),
	})
	a.win.OnFocus(func() {
		if !a.busy {
			a.recheck()
		}
	})
	a.win.OnClose(func(e *mygo.CloseEvent) {
		if !a.closing && a.hasDrafts() {
			e.PreventDefault()
			a.requestClose(nil, false)
		}
	})
	a.win.OnClosed(func() {
		a.win, a.active, a.tabs = nil, nil, nil
		a.closing = false
	})
	a.update()
}

func (a *application) hasDrafts() bool {
	for _, t := range a.tabs {
		t.flushMixed()
		if t.dirty() {
			return true
		}
	}
	return false
}

func (a *application) add(data []byte, path string) {
	d := newDocument(path, data)
	d.source.OnInput = func(ev ui.InputEvent) bool { return pasteImage(d, &d.source, ev) }
	a.drawing.configure(d)
	t := &tab{doc: d, width: 50}
	a.tabs = append(a.tabs, t)
	a.selectTab(t)
}

func (a *application) newDiff() {
	t := &tab{diff: &editor.DiffState{
		Old: editor.NewBuffer(""), New: editor.NewBuffer(""), Editable: true,
		Layout: editor.DiffSplit, Inline: editor.DiffInlineWordAlt, Wrap: true,
	}}
	a.tabs = append(a.tabs, t)
	a.selectTab(t)
}

func (a *application) selectTab(t *tab) {
	if a.active != nil {
		a.active.flushMixed()
	}
	a.active, a.status = t, ""
	a.update()
}

func (a *application) update() {
	if a.win != nil {
		a.syncTitle()
		a.win.Invalidate()
	}
}

func (a *application) syncTitle() {
	t := a.active
	if t == nil || a.win == nil {
		return
	}
	path := ""
	if t.doc != nil {
		path = t.doc.path
	}
	if a.win.RepresentedFile() != path {
		a.win.SetRepresentedFile(path)
	}
	if a.win.Title() != t.name() {
		a.win.SetTitle(t.name())
	}
	a.win.SetDocumentEdited(t.dirty())
}

func (a *application) openFiles(paths []string) {
	for _, path := range paths {
		abs, err := filepath.Abs(path)
		if err != nil {
			a.status = err.Error()
			continue
		}
		if i := a.indexPath(abs); i >= 0 {
			a.selectTab(a.tabs[i])
			continue
		}
		data, err := os.ReadFile(abs)
		if err != nil {
			a.status = err.Error()
			continue
		}
		if len(a.tabs) == 1 {
			first := a.tabs[0]
			if first.doc != nil && first.doc.path == "" && first.doc.source.Buffer.Len() == 0 {
				a.tabs = nil
			}
		}
		a.add(data, abs)
	}
	a.update()
}

func (a *application) indexPath(path string) int {
	for i, t := range a.tabs {
		if t.doc != nil && t.doc.path == path {
			return i
		}
	}
	return -1
}

func (a *application) recheck() {
	for _, t := range a.tabs {
		if d := t.doc; d != nil {
			t.flushMixed()
			version := d.source.Buffer.Version()
			if err := d.recheck(); err != nil {
				a.status = err.Error()
			}
			if d.source.Buffer.Version() != version {
				t.mixed = nil
			}
		}
	}
	a.update()
}

func pasteImage(d *document, state *editor.State, ev ui.InputEvent) bool {
	if ev.Kind != ui.InputCommand || ev.Text != "paste" {
		return false
	}
	for _, f := range []transfer.Format{transfer.PNG, "image/jpeg", "public.jpeg"} {
		data, err := mygo.Clipboard.ReadFormat(f)
		if err != nil {
			continue
		}
		ext := ".png"
		if f != transfer.PNG {
			ext = ".jpg"
		}
		name := "image-" + rand.Text() + ext
		d.mu.Lock()
		d.pending[name] = data
		d.mu.Unlock()
		state.Insert("![Image](" + attachmentScheme + name + ")")
		return true
	}
	return false
}

func (a *application) view(c *ui.Context) {
	if a.active == nil {
		return
	}
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(4).Padding(6, 10).Children(func() {
			ui.Button(c.Key("new"), "+").Label("New Markdown tab").OnClick(func() { a.add(nil, "") })
			ui.Button(c.Key("open"), "Open…").OnClick(a.pick)
			ui.Button(c.Key("diff"), "New Diff").OnClick(a.newDiff)
		})
		ui.ScrollHorizontal(c.Key("tabs")).FillWidth().Children(func() {
			ui.Row(c).FillWidth().Gap(3).Padding(2, 10, 6).Children(func() {
				for _, t := range a.tabs {
					tc := c.Key(t)
					ui.Row(tc).AlignItems(ui.Center).Gap(1).Children(func() {
						label := t.name()
						if t.dirty() {
							label += " •"
						}
						if t == a.active {
							ui.PrimaryButton(tc.Key("activate"), label)
						} else {
							ui.Button(tc.Key("activate"), label).OnClick(func() { a.selectTab(t) })
						}
						ui.Button(tc.Key("close"), "×").Label("Close " + t.name()).OnClick(func() { a.requestClose(t, false) })
					})
				}
			})
		})
		t := a.active
		if t.doc != nil {
			a.documentView(c.Key(t), t)
		} else {
			a.diffView(c.Key(t), t.diff)
		}
		if a.status != "" {
			ui.Text(c, a.status).Wrap().Padding(4, 12).FontSize(12).TextColor(c.Theme().TextMuted)
		}
	})
}

func (a *application) documentView(c *ui.Context, t *tab) {
	d := t.doc
	ui.Row(c.Key("document-tools")).FillWidth().Padding(6, 10).Gap(8).AlignItems(ui.Center).Children(func() {
		if ui.Segmented(c, &t.mode, "Source", "Mixed", "Preview", "Split").Label("Markdown view").Changed() {
			t.flushMixed()
			t.mixed = nil
			t.sourceScroll = -1
		}
		ui.Button(c.Key("save"), "Save").Disabled(a.busy).OnClick(func() { a.requestSave(t, false) })
		ui.Button(c.Key("find"), "Find").OnClick(func() { a.command(editor.Find) })
	})
	if d.conflict {
		ui.Row(c.Key("conflict")).FillWidth().Padding(5, 10).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Changed on disk. Your draft is still here.").Wrap().Grow(1)
			ui.Button(c, "Revert…").OnClick(func() { a.revert(t) })
		})
	}
	source := func() {
		editor.View(c.Key("source"), &d.source).Fill().Label("Markdown source").AutoFocus().Bind(&t.sourcePane)
	}
	preview := func() {
		ui.Scroll(c.Key("preview")).Fill().TrackScroll(&t.scroll).Children(func() {
			ui.Column(c).Padding(20, 24).FillWidth().AlignItems(ui.Center).Children(func() {
				markdown.View(c, d.markdown(), &d.opts).FillWidth().MaxWidth(780)
			})
		})
	}
	switch t.mode {
	case mixedMode:
		t.mixedView(c)
	case previewMode:
		preview()
	case splitMode:
		ui.SplitPercent(c, &t.width, func() {
			source()
			y := d.source.ScrollY()
			if y != t.sourceScroll {
				total := d.source.LineTop(d.source.Buffer.LineCount())
				h := t.sourcePane.Bounds(c).H
				t.scroll.Y = t.scroll.MaxY * float32(y/max(1, total-float64(h)))
				t.sourceScroll = y
			}
		}, preview).Fill()
	default:
		source()
	}
	if a.win != nil {
		a.syncTitle()
	}
}

func (a *application) diffView(c *ui.Context, d *editor.DiffState) {
	ui.Row(c.Key("diff-tools")).FillWidth().Padding(6, 10).Gap(10).AlignItems(ui.Center).Children(func() {
		layout := 0
		if d.Layout == editor.DiffUnified {
			layout = 1
		}
		if ui.Segmented(c, &layout, "Split", "Unified").Label("Diff layout").Changed() {
			d.Layout = []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified}[layout]
		}
		show := !d.ExpandUnchanged
		if ui.Checkbox(c, &show, "Fold unchanged").Changed() {
			d.ExpandUnchanged = !show
		}
		ui.Checkbox(c, &d.Wrap, "Wrap")
		if d.Layout == editor.DiffUnified {
			if ui.Button(c, "Edit original").Clicked() {
				d.Layout = editor.DiffSplit
			}
		}
	})
	ui.Row(c.Key("diff-legend")).FillWidth().Padding(1, 12, 5).Children(func() {
		ui.Text(c, "Original").Grow(1).FontSize(12).TextColor(c.Theme().TextMuted)
		ui.Text(c, "Modified").Grow(1).FontSize(12).TextColor(c.Theme().TextMuted)
	})
	editor.DiffView(c, d).Fill().Label("Text comparison")
	if a.win != nil {
		a.syncTitle()
	}
}

func (a *application) command(cmd editor.Command) {
	t := a.active
	if t == nil {
		return
	}
	switch {
	case t.diff != nil:
		t.diff.Run(cmd)
	case (t.mode == previewMode || t.mode == mixedMode) && (cmd == editor.Find || cmd == editor.FindReplace):
		t.flushMixed()
		t.mode, t.mixed = sourceMode, nil
		t.doc.source.Run(cmd)
	case t.mode == previewMode || t.mode == mixedMode && t.mixed == nil:
	case t.mode == mixedMode:
		t.mixed.state.Run(cmd)
	default:
		t.doc.source.Run(cmd)
	}
	a.update()
}

func (a *application) menu() *mygo.Menu {
	item := func(label, key string, f func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Accelerator: key, Click: func(*mygo.MenuItem, *mygo.Window) { f() }}
	}
	view := func(m int) func() {
		return func() {
			if t := a.active; t != nil && t.doc != nil {
				t.flushMixed()
				t.mode, t.mixed, t.sourceScroll = m, nil, -1
				a.update()
			}
		}
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "File", Submenu: []*mygo.MenuItem{
			item("New Markdown", "CmdOrCtrl+N", func() { a.add(nil, ""); a.window() }),
			item("New Tab", "CmdOrCtrl+T", func() { a.add(nil, ""); a.window() }),
			item("New Text Diff", "CmdOrCtrl+Shift+T", func() { a.newDiff(); a.window() }),
			item("Open…", "CmdOrCtrl+O", a.pick),
			{Type: mygo.MenuItemSeparator},
			item("Save", "CmdOrCtrl+S", func() { a.requestSave(a.active, false) }),
			item("Save As…", "CmdOrCtrl+Shift+S", func() { a.requestSave(a.active, true) }),
			item("Revert to Saved…", "", func() { a.revert(a.active) }),
			{Type: mygo.MenuItemSeparator},
			item("Close Tab", "CmdOrCtrl+W", func() { a.requestClose(a.active, false) }),
			item("Close Window", "CmdOrCtrl+Shift+W", func() {
				if a.win != nil {
					a.win.Close()
				}
			}),
		}},
		{Label: "Edit", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleUndo}, {Role: mygo.RoleRedo}, {Type: mygo.MenuItemSeparator},
			{Role: mygo.RoleCut}, {Role: mygo.RoleCopy}, {Role: mygo.RolePaste}, {Role: mygo.RoleSelectAll},
			{Type: mygo.MenuItemSeparator},
			item("Find…", "CmdOrCtrl+F", func() { a.command(editor.Find) }),
			item("Find and Replace…", "CmdOrCtrl+Alt+F", func() { a.command(editor.FindReplace) }),
		}},
		{Label: "View", Submenu: []*mygo.MenuItem{
			item("Source", "CmdOrCtrl+1", view(sourceMode)), item("Mixed", "CmdOrCtrl+2", view(mixedMode)),
			item("Preview", "CmdOrCtrl+3", view(previewMode)), item("Split", "CmdOrCtrl+4", view(splitMode)),
		}},
		{Role: mygo.RoleWindowMenu},
	})
}

func (a *application) error(err error) {
	if err != nil {
		a.status = strings.TrimSpace(fmt.Sprint(err))
	}
	a.update()
}
