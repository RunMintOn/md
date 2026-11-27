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
)

const appName = "md"

const (
	sourceMode = iota
	mixedMode
	previewMode
	splitMode
)

type tab struct {
	doc                     *document
	diff                    *editor.DiffState
	mode                    int
	width                   float32
	scroll                  ui.ScrollState
	splitScroll             ui.ScrollState
	sourcePane              ui.Handle
	sourceScroll            float64
	syntax                  mixedSyntax
	lastEdit                int
	focusSource             bool
	findOptions             bool
	previewEntryY           float64
	previewEntrySelection   []editor.Selection
	restorePreviewSelection bool
	reading                 readingState
	restoreY                *float64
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
	win            *mygo.Window
	settingsWindow *mygo.Window
	prefs          preferences
	paperStyle     *editorStyle
	paperStyleKey  paperStyleKey
	prefsPath      string
	settingsPage   int
	associations   associationSettings
	tabs           []*tab
	active         *tab
	revealTab      *tab
	tabScroll      ui.ScrollState
	drawing        drawing
	status         string
	busy           bool
	closing        bool
	outline        bool
	zoom           int
	session        string
	markdownNoWrap bool
}

var startDogfood func(*application) bool

func main() {
	app := &application{drawing: newDrawing()}
	mygo.App.SetName(appName)
	if startDogfood != nil && startDogfood(app) {
		return
	}
	// Keep the workspace and recent files in their original folder after the rename.
	if dir, err := mygo.App.Path(mygo.PathAppData); err == nil {
		mygo.App.SetPath(mygo.PathUserData, filepath.Join(dir, "Markdown Editor"))
	}
	mygo.App.SetMenu(app.menu())
	mygo.App.OnOpenFile(func(path string) {
		mygo.App.WhenReady(func() {
			app.openFiles([]string{path})
			app.window()
		})
	})
	mygo.App.OnActivate(func(visible bool) {
		if app.win != nil || !visible {
			app.window()
		}
	})
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if app.closing || app.win == nil {
			return
		}
		if app.hasDrafts() {
			e.PreventDefault()
			app.requestClose(nil, true)
		} else {
			app.saveSession()
		}
	})
	mygo.App.WhenReady(func() {
		loadDockIcon()
		if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
			app.session = filepath.Join(dir, "workspace.json")
			app.prefsPath = filepath.Join(dir, "settings.json")
			app.loadPreferences()
			app.applyAppearance()
			if !app.prefs.SkipRestore {
				app.restoreSession()
			}
		}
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
		TitleBarStyle: mygo.TitleBarHiddenInset, TrafficLightPosition: &mygo.Point{X: 18, Y: 15},
		StateKey: "editor", Content: ui.View(a.view),
	})
	setMoveToActiveSpace(a.win.NativeHandle())
	a.win.OnFocus(func() {
		if !a.busy {
			a.recheck()
		}
	})
	a.win.OnClose(func(e *mygo.CloseEvent) {
		if !a.closing {
			if a.hasDrafts() {
				e.PreventDefault()
				a.requestClose(nil, false)
			} else {
				a.saveSession()
			}
		}
	})
	a.win.OnClosed(func() {
		a.win, a.active, a.tabs = nil, nil, nil
		a.revealTab = nil
		a.closing = false
	})
	a.update()
}

func (a *application) hasDrafts() bool {
	for _, t := range a.tabs {
		if t.dirty() {
			return true
		}
	}
	return false
}

func (a *application) add(data []byte, path string) {
	d := newDocument(path, data)
	a.drawing.configure(d)
	t := &tab{doc: d, width: 51.5}
	d.source.OnInput = func(ev ui.InputEvent) bool {
		return d.isMarkdown() && pasteImage(d, &d.source, ev)
	}
	t.setupReading()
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
	a.active, a.revealTab, a.status = t, t, ""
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
			a.noteRecent(abs)
			continue
		}
		data, err := readTextFile(abs)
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
		a.noteRecent(abs)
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
			if err := d.recheck(); err != nil {
				a.status = err.Error()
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
	a.workspaceShortcuts(c)
	t := a.active
	if t == nil {
		return
	}
	style := a.style(c)
	c.SetTheme(&style.ui)
	window := desktop(c, style)
	if files := window.DroppedFiles(); len(files) > 0 {
		a.openFiles(files)
		t = a.active
	}
	window.Children(func() {
		a.toolbar(c, t, style)
		w, _ := c.Size()
		margin := float32(paperMargin)
		if t.doc != nil {
			margin = min(14, max(8, w*.015))
		}
		ui.Column(c.Key(t)).Fill().MinHeight(0).Padding(2, margin, margin).Children(func() {
			if t.doc == nil {
				a.diffView(c.Key(t), t.diff, style)
				return
			}
			tc := c.Key(t)
			ui.Row(tc.Key("workspace")).Fill().MinHeight(0).Children(func() {
				w := w - 2*margin
				if t.doc.isMarkdown() {
					width := float32(30)
					if a.outline {
						width = outlineWidth(w)
					}
					gap := min(float32(12), w*.021)
					a.outlineView(tc, t, width)
					ui.Box(tc).Width(gap).Shrink(0)
					w -= width + gap
				}
				a.documentView(tc, t, style, w)
			})
		})
		if a.status != "" {
			ui.Text(c, a.status).FillWidth().Background(style.ui.Surface).Wrap().
				Padding(6, 16).FontSize(12).TextColor(style.ui.TextMuted)
		}
	})
	if window.FileDragOver() {
		window.Border(1, style.ui.Focus)
	}
	if a.win != nil {
		a.syncTitle()
	}
}

func (t *tab) setMode(mode int) {
	if t.mode == mode || (mode != sourceMode && !t.doc.isMarkdown()) {
		return
	}
	if mode == previewMode {
		t.lastEdit = t.mode
		t.previewEntryY = t.doc.source.ScrollY()
		t.previewEntrySelection = t.doc.source.Selections()
		offset := t.topSourceOffset()
		e := &t.doc.source
		line := e.Buffer.Snapshot().LineOf(offset)
		t.reading.previewAnchorTop = float32(max(-48, e.LineTop(line)-e.ScrollY()))
		t.reading.pending = false
		t.reading.alignY = nil
		t.scroll = ui.ScrollState{}
		t.reading.previewAnchor, t.reading.alignPreview = offset, offset != 0
	}
	if t.mode == previewMode {
		t.focusSource = true
		if t.restoreY == nil {
			t.restoreY = &t.previewEntryY
			t.restorePreviewSelection = true
		}
	}
	if mode == mixedMode || t.mode == mixedMode && mode != previewMode {
		t.focusSource = true
	}
	t.mode, t.sourceScroll = mode, -1
	t.reading.outlineAt, t.reading.outlinePending = 0, false
}

func (a *application) documentView(c *ui.Context, t *tab, style *editorStyle, width float32) {
	d := t.doc
	sourceWidth, previewWidth := width, width
	split := t.mode == splitMode
	if split {
		sourceWidth, previewWidth = splitWidths(width, t.width)
	}
	d.source.Theme, d.source.Font = style.sourceTheme(d.source.Buffer.Language()), a.editorFont()
	d.source.SoftWrap = !a.markdownNoWrap
	d.source.LineHeight = a.prefs.lineHeight()
	d.source.NoActiveLine = a.prefs.NoActiveLine
	d.source.ExternalFindBar = d.isMarkdown()
	d.source.LineNumbers = editor.LineNumbersOn
	if a.prefs.NoLineNumbers {
		d.source.LineNumbers = editor.LineNumbersOff
	}
	live := t.mode == mixedMode
	d.source.GutterActiveLine = d.isMarkdown()
	d.source.RoundedSelection = true
	d.source.SmoothCaret = d.isMarkdown()
	d.source.TextInset = 0
	if live {
		d.source.Theme = &style.liveSource
		d.source.TextInset = max(previewInset(width), (width-previewMeasure)/2)
		d.source.Font.Family = "system-ui"
		d.source.Font.Size *= proseSize / sourceFont.Size
		d.source.LineHeight *= proseLineHeight / sourceLineHeight
		d.source.LineNumbers = editor.LineNumbersOff
		t.applyMixedSyntax(a.editorFont(), style.readingTheme(a.zoom, width, false))
	} else if t.syntax.active {
		d.source.SetReplacements(nil)
		d.source.SetLineStyles(nil)
		d.source.TextBackgrounds = nil
		t.syntax.active = false
	}
	d.opts.Theme = style.readingTheme(a.zoom, previewWidth, split && d.source.FindOpen())
	ui.Column(c.Key("document")).Fill().MinWidth(0).MinHeight(0).Children(func() {
		if d.conflict {
			ui.Row(c.Key("conflict")).FillWidth().Shrink(0).Background(style.ui.Warning.Alpha(.09)).
				Padding(5, 16).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Changed on disk. Your draft is still here.").Wrap().Grow(1)
				ui.Button(c, "Revert…").OnClick(func() { a.revert(t) })
			})
		}
		source := func() {
			label, title := "Text editor", "Text"
			if d.isMarkdown() {
				label, title = "Markdown source", "Source"
			}
			if live {
				label, title = "Live Markdown editor", "Mixed"
			}
			page := c.Key("source-pane")
			sheet := stylePaper(ui.Themed(page, &style.pageUI).Fill().MinWidth(0).MinHeight(0), style, d.source.Theme.Background)
			if split {
				sheet.NoShadow()
			}
			sheet.Children(func() {
				paperHead(page, title, sourceWidth, func() {
					a.paperStatistics(page, d, sourceWidth)
					toolbarOption(page.Key("wrap"), "Wrap lines", "Wrap source lines", wrapIcon, true, !a.markdownNoWrap).Size(24, 24).
						Role(ui.RoleToggleButton).OnClick(a.toggleMarkdownWrap)
					findControl(page.Key("find"), "Find", searchIcon, false).
						OnClick(func() { a.command(editor.Find) })
				})
				if d.source.ExternalFindBar && d.source.FindOpen() {
					t.sourceFindBar(page, style, sourceWidth)
				}
				left, right, top := min(12, sourceWidth*.032), float32(4), float32(4)
				if live {
					left, right, top = 0, 0, previewTopInset
				}
				ui.Column(page.Key("source-body")).FillWidth().Grow(1).MinHeight(0).MinWidth(0).Padding(top, right, 5, left).Children(func() {
					edit := editor.View(page.Key("source"), &d.source).Fill().Label(label).Bind(&t.sourcePane)
					if !d.source.FindOpen() {
						edit.AutoFocus()
					}
					if t.focusSource {
						t.focusSource = false
						if !d.source.FindOpen() {
							edit.Focus()
						}
					}
					if t.restoreY != nil {
						if edit.Bounds().H > 0 {
							if t.restorePreviewSelection {
								d.source.SetSelections(t.previewEntrySelection...)
								t.restorePreviewSelection = false
								t.previewEntrySelection = nil
							}
							d.source.SetScrollY(*t.restoreY)
							t.restoreY = nil
						}
						c.Invalidate()
					}
				})
			})
		}
		preview := func() {
			t.prepareSplitFind()
			scroll := &t.scroll
			measure := float32(previewMeasure)
			if split {
				scroll = &t.splitScroll
				measure = min(620, previewWidth)
			} else if y := t.reading.alignY; y != nil {
				scroll.Y, t.reading.alignY = *y, nil
			}
			inset := previewInset(previewWidth)
			topInset := float32(previewTopInset)
			if split {
				topInset = 6
			}
			d.opts.InlineImageWidth = max(1, min(previewWidth-2*inset, measure))
			page := c.Key("preview-paper")
			sheet := stylePaper(ui.Themed(page, &style.pageUI).Fill().MinHeight(0).MinWidth(0), style, style.paper)
			if split {
				sheet.NoShadow()
			}
			sheet.Children(func() {
				paperHead(page, "Preview", previewWidth, func() {
					detail := fmt.Sprintf("%.0f%%", 100*zoomLevels[a.zoom+normalZoom])
					if t.reading.splitFind.active {
						detail = fmt.Sprintf("%d matches", t.reading.splitFind.count)
						if t.reading.splitFind.count == 1 {
							detail = "1 match"
						}
					}
					ui.Text(page, detail).
						FontSize(11).TextColor(style.pageUI.TextMuted)
					if t.mode == previewMode {
						findControl(page.Key("find"), "Find", searchIcon, false).
							OnClick(func() { a.command(editor.Find) })
					}
				})
				if t.isReading() && t.reading.find.open {
					t.readingFindBar(page, style, previewWidth)
				}
				pane := ui.Scroll(page.Key("preview")).FillWidth().Grow(1).MinHeight(0).TrackScroll(scroll)
				t.reading.previewViewport = pane.Bounds()
				t.reading.previewSection = -1
				pane.Children(func() {
					ui.Column(page).Padding(topInset, inset, 36).FillWidth().AlignItems(ui.Center).Children(func() {
						ui.Column(page).FillWidth().MinWidth(0).MaxWidth(measure).Children(func() {
							if d.source.Buffer.Len() != 0 {
								if t.mode == previewMode && t.reading.alignPreview {
									c.Invalidate()
								}
								markdown.View(page, d.markdown(), &d.opts).FillWidth()
							}
						})
					})
				})
				if t.isReading() && (a.outline || t.reading.alignY != nil) {
					t.updatePreviewOutline(page)
				}
				if f := &t.reading.splitFind; f.active && f.count != len(f.visible) {
					f.count = len(f.visible)
					c.Invalidate()
				}
			})
		}
		switch t.mode {
		case previewMode:
			preview()
		case splitMode:
			splitPaper(c, t, style, source, preview)
		default:
			source()
		}
	})
}

func splitPaper(c *ui.Context, t *tab, style *editorStyle, source, preview func()) {
	desk := ui.Themed(c, &style.splitUI).Fill().MinHeight(0).Background(ui.Color{})
	// SplitPercent clips each child at the divider. Paint the elevation
	// on the common desktop so the shadow can cross that clip.
	desk.Draw(func(p *ui.Painter, r ui.Rect) {
		left, right := splitWidths(r.W, t.width)
		paintPaperShadow(p, ui.Rect{X: r.X, Y: r.Y, W: left, H: r.H}, style.shadow)
		paintPaperShadow(p, ui.Rect{X: r.X + r.W - right, Y: r.Y, W: right, H: r.H}, style.shadow)
	})
	desk.Children(func() {
		ui.SplitPercent(c, &t.width, func() {
			ui.Column(c).Fill().Padding(0, paperGap/2, 0, 0).Children(source)
			d := t.doc
			y := d.source.ScrollY()
			if y != t.sourceScroll {
				total := d.source.LineTop(d.source.Buffer.LineCount())
				h := t.sourcePane.Bounds(c).H
				t.splitScroll.Y = t.splitScroll.MaxY * float32(y/max(1, total-float64(h)))
				t.sourceScroll = y
			}
		}, func() {
			ui.Column(c).Fill().Padding(0, 0, 0, paperGap/2).Children(preview)
		}).Fill()
	})
}

func paperHead(c *ui.Context, label string, width float32, controls func()) {
	ui.Row(c.Key("paper-head")).FillWidth().Height(paperHeadHeight).Shrink(0).
		AlignItems(ui.Center).Gap(4).Padding(0, min(24, max(8, width*.08))).Children(func() {
		ui.Text(c, strings.ToUpper(label)).LetterSpacing(1.1).FontSize(10).FontWeight(600).
			TextColor(c.Theme().TextMuted).Grow(1).MinWidth(0).SingleLine()
		if controls != nil && width >= 110 {
			controls()
		}
	})
}

func (a *application) diffView(c *ui.Context, d *editor.DiffState, style *editorStyle) {
	d.Theme, d.Font, d.LineHeight = &style.source, a.editorFont(), sourceLineHeight
	d.RenderSeparator = nil
	d.Indicators = editor.DiffBars
	if d.Layout == editor.DiffSplit {
		d.Indicators = editor.DiffNoIndicators
		d.RenderSeparator = func(c *ui.Context, sep ui.Element, s *editor.DiffSeparator) {
			if s.OriginalWidth() <= 0 || s.Lines == 0 {
				editor.DefaultSeparator(c, sep, s)
				return
			}
			sep.Row().Gap(paperGap).Children(func() {
				editor.DefaultSeparator(c, ui.Box(c.Key("original")).FillHeight().Width(s.OriginalWidth()).Shrink(0), s)
				editor.DefaultSeparator(c, ui.Box(c.Key("modified")).FillHeight().Grow(1).MinWidth(0), s)
			})
		}
		d.SplitDecoration = &editor.DiffSplitDecoration{
			Gap: paperGap, HeaderHeight: paperHeadHeight,
			FillerBackground: style.source.ActiveLine.Mix(style.source.Background, .46),
			Pane:             func(pane ui.Element) { stylePaper(pane, style, style.source.Background) },
			Header: func(c *ui.Context, side editor.DiffSide) {
				paperHead(c, [...]string{"Original", "Modified"}[side], 300, func() {
					buf := [...]*editor.Buffer{d.Old, d.New}[side]
					count := 0
					if buf.Len() != 0 {
						count = buf.LineCount()
					}
					label := fmt.Sprintf("%d lines", count)
					if count == 1 {
						label = "1 line"
					}
					ui.Text(c, label).FontSize(11).TextColor(style.pageUI.TextMuted).SingleLine()
				})
			},
		}
		ui.Themed(c, &style.pageUI).Fill().MinHeight(0).Background(ui.Color{}).Children(func() {
			editor.DiffView(c, d).Fill().Label("Text comparison")
		})
		return
	}
	d.SplitDecoration = nil
	stylePaper(ui.Themed(c, &style.pageUI).Fill().MinHeight(0), style, style.source.Background).Children(func() {
		paperHead(c, "Changes", 300, nil)
		editor.DiffView(c, d).Fill().Label("Text comparison")
	})
}

func (a *application) command(cmd editor.Command) {
	t := a.active
	if t == nil {
		return
	}
	switch {
	case t.diff != nil:
		t.diff.Run(cmd)
	case t.isReading() && cmd == editor.Find:
		t.openReadingFind()
	case t.isReading() && (cmd == editor.FindNext || cmd == editor.FindPrevious):
		t.stepReadingFind(cmd == editor.FindPrevious)
	case t.isReading() && cmd == editor.FindReplace:
		t.setMode(sourceMode)
		t.doc.source.Run(cmd)
	case t.mode == previewMode:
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
				t.setMode(m)
				a.update()
			}
		}
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout}, mygo.Separator(),
			item("Settings…", "CmdOrCtrl+,", a.showSettings), mygo.Separator(),
			{Role: mygo.RoleServices}, mygo.Separator(),
			{Role: mygo.RoleHide}, {Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide},
			mygo.Separator(), {Role: mygo.RoleQuit},
		}},
		{Label: "File", Submenu: []*mygo.MenuItem{
			item("New Markdown", "CmdOrCtrl+N", func() { a.add(nil, ""); a.window() }),
			item("New Tab", "CmdOrCtrl+T", func() { a.add(nil, ""); a.window() }),
			item("New Text Diff", "CmdOrCtrl+Shift+T", func() { a.newDiff(); a.window() }),
			item("Open…", "CmdOrCtrl+O", a.pick),
			{Role: mygo.RoleOpenRecent},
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
			item("Find Next", "CmdOrCtrl+G", func() { a.command(editor.FindNext) }),
			item("Find Previous", "CmdOrCtrl+Shift+G", func() { a.command(editor.FindPrevious) }),
			item("Find and Replace…", "CmdOrCtrl+Alt+F", func() { a.command(editor.FindReplace) }),
		}},
		{Label: "View", Submenu: []*mygo.MenuItem{
			item("Source", "CmdOrCtrl+1", view(sourceMode)), item("Mixed", "CmdOrCtrl+2", view(mixedMode)),
			item("Preview", "CmdOrCtrl+3", view(previewMode)), item("Split", "CmdOrCtrl+4", view(splitMode)),
			item("Toggle Preview", "CmdOrCtrl+Shift+V", a.togglePreview),
			item("Toggle Outline", "CmdOrCtrl+Alt+1", a.toggleOutline),
			{Type: mygo.MenuItemSeparator},
			item("Zoom In", "CmdOrCtrl+=", func() { a.changeZoom(1) }),
			item("Zoom Out", "CmdOrCtrl+-", func() { a.changeZoom(-1) }),
			item("Actual Size", "CmdOrCtrl+0", a.resetZoom),
		}},
		{Label: "Tabs", Submenu: []*mygo.MenuItem{
			item("Next Tab", "Ctrl+Tab", func() { a.cycleTab(1) }),
			item("Previous Tab", "Ctrl+Shift+Tab", func() { a.cycleTab(-1) }),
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
