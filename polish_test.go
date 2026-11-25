package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestMixedEditsAcrossParagraphsWithoutLeavingEditor(t *testing.T) {
	a := &application{drawing: newDrawing(), outline: true}
	a.add([]byte("# 标题\n\n**正文**\n"), "")
	view := ui.NewTester(a.view, 880, 620)
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Mixed")
	t1 := a.active
	if len(t1.syntax.shown) != 2 {
		t.Fatalf("bold markers off the active line should collapse: %+v", t1.syntax.shown)
	}
	view.Key(0, ui.KeyDown)
	view.Key(0, ui.KeyDown)
	if got := t1.doc.source.CursorPos().Line; got != 2 {
		t.Fatalf("arrow keys could not reach the next paragraph: %d", got)
	}
	if len(t1.syntax.shown) != 1 || t1.syntax.shown[0].Start != 0 {
		t.Fatalf("leaving the heading should collapse its prefix: %+v", t1.syntax.shown)
	}
	view.Type("新")
	if got := t1.doc.markdown(); got != "# 标题\n\n**新正文**\n" {
		t.Fatalf("live edit did not update the shared source: %q", got)
	}
	view.Key(ui.Cmd, ui.KeyZ)
	if got := t1.doc.markdown(); got != "# 标题\n\n**正文**\n" {
		t.Fatalf("undo lost source formatting: %q", got)
	}
}

func TestMixedClickRevealsWrappedLinkSource(t *testing.T) {
	a := &application{drawing: newDrawing()}
	src := "# Title\n\n- [Link](https://example.com/" + strings.Repeat("path/", 120) + ")\n\nLast\n"
	a.add([]byte(src), "")
	a.active.setMode(mixedMode)
	view := ui.NewTester(a.view, 700, 500)
	e := &a.active.doc.source
	box, ok := view.Find("Live Markdown editor")
	if !ok {
		t.Fatal("mixed editor is missing")
	}
	line := e.LineTop(3) - e.LineTop(2)
	if line > e.LineTop(2)-e.LineTop(1)+1 {
		t.Fatal("collapsed URL still wraps")
	}
	view.ClickAt(box.X+32, box.Y+float32(e.LineTop(2)+line/2-e.ScrollY()))
	view.Frame()
	if pos := e.CursorPos(); pos.Line != 2 || pos.Col > len("- [Link") {
		t.Fatalf("clicking the folded list text put the caret at %+v", pos)
	}
	if e.LineTop(3)-e.LineTop(2) <= line {
		t.Fatal("revealed URL did not wrap")
	}
	if got := e.Buffer.String(); got != src {
		t.Fatalf("revealing the line changed its source: %q", got)
	}
}

func TestEditorPreferencesApplyAndPersist(t *testing.T) {
	a := &application{drawing: newDrawing(), prefsPath: filepath.Join(t.TempDir(), "settings.json"), settingsPage: 1}
	a.add(nil, "")
	settings := ui.NewTester(a.settingsView, 510, 360)
	for _, label := range []string{"Wrap lines", "Line numbers", "Highlight current line"} {
		if err := settings.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	doc := ui.NewTester(a.view, 880, 600)
	doc.Frame()
	st := a.active.doc.source
	if st.SoftWrap || st.LineNumbers != editor.LineNumbersOff || !st.NoActiveLine {
		t.Fatal("the open editor did not apply the preferences")
	}
	reopened := &application{prefsPath: a.prefsPath, drawing: newDrawing()}
	reopened.loadPreferences()
	reopened.add(nil, "")
	ui.NewTester(reopened.view, 880, 600).Frame()
	st = reopened.active.doc.source
	if st.SoftWrap || st.LineNumbers != editor.LineNumbersOff || !st.NoActiveLine {
		t.Fatal("the reopened editor lost the preferences")
	}
}
