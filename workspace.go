package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var zoomLevels = [...]float32{.75, .85, .93, 1, 1.10, 1.22, 1.38, 1.55, 1.75}

const normalZoom = 3

func (a *application) editorFont() ui.Font {
	font := sourceFont
	if a.prefs.FontFamily != "" && a.prefs.FontFamily != systemMonospace {
		font.Family = a.prefs.FontFamily
	}
	if a.prefs.FontSize != 0 {
		font.Size = float32(a.prefs.FontSize)
	}
	font.Size *= zoomLevels[a.zoom+normalZoom]
	return font
}

func (a *application) changeZoom(step int) {
	a.zoom = max(-normalZoom, min(a.zoom+step, len(zoomLevels)-normalZoom-1))
	a.update()
}

func (a *application) resetZoom() {
	a.zoom = 0
	a.update()
}

func (a *application) cycleTab(step int) {
	if len(a.tabs) < 2 {
		return
	}
	i := slices.Index(a.tabs, a.active)
	a.selectTab(a.tabs[(i+step+len(a.tabs))%len(a.tabs)])
}

func (a *application) togglePreview() {
	t := a.active
	if t == nil || t.doc == nil || !t.doc.isMarkdown() {
		return
	}
	if t.mode == previewMode {
		t.setMode(t.lastEdit)
	} else {
		t.setMode(previewMode)
	}
	a.update()
}

func (a *application) toggleOutline() {
	a.outline = !a.outline
	a.update()
}

func (a *application) toggleMarkdownWrap() {
	a.markdownNoWrap = !a.markdownNoWrap
	a.preferencesChanged()
}

func (a *application) workspaceShortcuts(c *ui.Context) {
	switch {
	case c.Shortcut(ui.Ctrl, ui.KeyTab):
		a.cycleTab(1)
	case c.Shortcut(ui.Ctrl|ui.Shift, ui.KeyTab):
		a.cycleTab(-1)
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyV):
		a.togglePreview()
	case c.Shortcut(ui.Cmd, ui.KeyEqual), c.Shortcut(ui.Cmd|ui.Shift, ui.KeyEqual):
		a.changeZoom(1)
	case c.Shortcut(ui.Cmd, ui.KeyMinus):
		a.changeZoom(-1)
	case c.Shortcut(ui.Cmd, ui.Key0):
		a.resetZoom()
	}
	if t := a.active; t != nil && t.isReading() {
		switch {
		case c.Shortcut(ui.Cmd, ui.KeyF):
			a.command(editor.Find)
		case c.Shortcut(ui.Cmd, ui.KeyG):
			a.command(editor.FindNext)
		case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyG):
			a.command(editor.FindPrevious)
		}
	}
}

// rememberClosed keeps a tab for reopening, dropping the oldest past 20 so
// a long session does not hold every draft forever.
func (a *application) rememberClosed(t *tab) {
	if t == nil {
		return
	}
	if len(a.closed) == 20 {
		a.closed = a.closed[1:]
	}
	a.closed = append(a.closed, t)
}

// reopenClosed restores the tab closed last, with its draft, view, scroll
// and selection. Discarded drafts never entered the stack.
func (a *application) reopenClosed() {
	for len(a.closed) > 0 {
		t := a.closed[len(a.closed)-1]
		a.closed = a.closed[:len(a.closed)-1]
		if t.doc != nil && t.doc.path != "" {
			if i := a.indexPath(t.doc.path); i >= 0 {
				a.selectTab(a.tabs[i])
				return
			}
		}
		a.tabs = append(a.tabs, t)
		a.selectTab(t)
		return
	}
	a.status = "No closed tab to reopen."
	a.update()
}

func (a *application) noteRecent(path string) {
	if a.session != "" {
		if err := mygo.App.AddRecentDocument(path); err != nil {
			log.Print(err)
		}
	}
}

type workspaceSession struct {
	Active         string
	Zoom           int
	Outline        bool
	MarkdownNoWrap bool
	Tabs           []workspaceTab
}

type workspaceTab struct {
	Path           string
	Mode, LastEdit int
	Width          float32
	SourceY        float64
	PreviewY       float32
	Selection      editor.Selection
}

func (a *application) saveSession() {
	if a.session == "" {
		return
	}
	s := workspaceSession{Zoom: a.zoom, Outline: a.outline, MarkdownNoWrap: a.markdownNoWrap}
	for _, t := range a.tabs {
		if t.doc == nil || t.doc.path == "" {
			continue
		}
		source := &t.doc.source
		y := source.ScrollY()
		if t.restoreY != nil {
			y = *t.restoreY
		}
		s.Tabs = append(s.Tabs, workspaceTab{
			Path: t.doc.path, Mode: t.mode, LastEdit: t.lastEdit, Width: t.width,
			SourceY: y, PreviewY: t.scroll.Y,
			Selection: source.Selection(),
		})
		if t == a.active {
			s.Active = t.doc.path
		}
	}
	data, _ := json.Marshal(s)
	err := os.MkdirAll(filepath.Dir(a.session), 0700)
	if err == nil {
		err = os.WriteFile(a.session, data, 0600)
	}
	if err != nil {
		log.Printf("save workspace: %v", err)
	}
}

func (a *application) restoreSession() {
	data, err := os.ReadFile(a.session)
	if err != nil {
		return
	}
	var s workspaceSession
	if err := json.Unmarshal(data, &s); err != nil {
		log.Printf("restore workspace: %v", err)
		return
	}
	a.zoom, a.outline = max(-normalZoom, min(s.Zoom, len(zoomLevels)-normalZoom-1)), s.Outline
	if _, err := os.Stat(a.prefsPath); os.IsNotExist(err) {
		a.markdownNoWrap = s.MarkdownNoWrap
	}
	for _, tab := range s.Tabs {
		content, err := readTextFile(tab.Path)
		if err != nil {
			continue
		}
		a.add(content, tab.Path)
		t := a.active
		if t.doc.isMarkdown() {
			t.mode, t.lastEdit, t.width = tab.Mode, tab.LastEdit, tab.Width
		}
		t.restoreY = &tab.SourceY
		t.scroll.Y = tab.PreviewY
		t.doc.source.SetSelections(tab.Selection)
	}
	if i := a.indexPath(s.Active); i >= 0 {
		a.selectTab(a.tabs[i])
	} else if len(a.tabs) != 0 {
		a.selectTab(a.tabs[0])
	}
}
