package main

import (
	"image"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	if line > e.LineTop(5)-e.LineTop(4)+1 {
		t.Fatal("collapsed URL still wraps")
	}
	view.ClickAt(box.X+e.TextInset+25, box.Y+float32(e.LineTop(2)+line/2-e.ScrollY()))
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

func TestMixedRevealsOnlyTheInlineBeingEdited(t *testing.T) {
	a := &application{drawing: newDrawing()}
	const src = "Here is **bold**, `code`, and [a link](relative.md).\n"
	a.add([]byte(src), "notes.md")
	tab := a.active
	tab.setMode(mixedMode)
	view := ui.NewTester(a.view, 760, 480)
	inside := strings.Index(src, "a link") + 2
	tab.doc.source.Select(inside, inside)
	view.Frame()
	if len(tab.syntax.shown) != 4 || tab.syntax.shown[3].Start != strings.Index(src, "`,") {
		t.Fatalf("editing the link also unfolded nearby syntax: %+v", tab.syntax.shown)
	}
	tab.doc.source.Select(strings.Index(src, "bold"), inside)
	view.Frame()
	if len(tab.syntax.shown) != 4 {
		t.Fatalf("drag selection should keep its original wrap geometry: %+v", tab.syntax.shown)
	}
	tab.doc.source.Select(5, 5)
	view.Frame()
	tab.doc.source.Select(5, inside)
	view.Frame()
	if len(tab.syntax.shown) != 6 {
		t.Fatalf("a selection across inline styles unfolded the text: %+v", tab.syntax.shown)
	}
}

func TestCaretMotionKeepsTypingAndCompositionAtTheLiveCaret(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add([]byte("first\nsecond\n"), "notes.md")
	view := ui.NewTester(a.view, 710, 460)
	for range 3 {
		view.Key(0, ui.KeyRight)
	}
	view.Key(0, ui.KeyDown)
	view.Compose("中文", 2)
	view.Type("中文")
	if got := a.active.doc.markdown(); got != "first\nsec中文ond\n" {
		t.Fatalf("rapid caret moves and composition wrote to the wrong location: %q", got)
	}
	view.Key(ui.Cmd, ui.KeyZ)
	if got := a.active.doc.markdown(); got != "first\nsecond\n" {
		t.Fatalf("undo after composition left %q", got)
	}
}

func TestCaretGlidesOnPointerPress(t *testing.T) {
	line := strings.Repeat("m", 42) + "\n"
	for _, tc := range []struct {
		name string
		mode int
		to   int
	}{
		{"Source", sourceMode, 8},
		{"Mixed", mixedMode, 7*len(line) + 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &application{drawing: newDrawing()}
			a.add([]byte(strings.Repeat(line, 10)), "notes.md")
			a.active.setMode(tc.mode)
			view := ui.NewTester(a.view, 920, 540)
			view.SetScale(2)
			source := &a.active.doc.source
			// Use a distinct caret color so the test reads the painted position
			// independently of the editor's logical selection.
			a.paperStyle.source.Cursor = ui.Hex("#FF00FF")
			a.paperStyle.liveSource.Cursor = a.paperStyle.source.Cursor
			caret := func() image.Point {
				t.Helper()
				img := view.Image()
				box := image.Rectangle{}
				for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
					for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
						c := img.RGBAAt(x, y)
						if c.R > 230 && c.G < 110 && c.B > 230 {
							box = box.Union(image.Rect(x, y, x+1, y+1))
						}
					}
				}
				if box.Empty() {
					t.Fatal("caret was not painted")
				}
				return box.Min.Add(box.Max).Div(2)
			}
			source.Select(tc.to, tc.to)
			view.Frame()
			view.Advance(120 * time.Millisecond)
			target := caret()
			source.Select(0, 0)
			view.Frame()
			view.Advance(120 * time.Millisecond)
			start := caret()
			x, y := float32(target.X)/2, float32(target.Y)/2
			view.Press(x, y)
			if sel := source.Selection(); sel.Head != tc.to || sel.Anchor != tc.to {
				t.Fatalf("press did not place the logical caret immediately: %+v", sel)
			}
			view.Advance(20 * time.Millisecond)
			held := caret()
			if held.X <= start.X || held.X >= target.X || (target.Y != start.Y && (held.Y <= start.Y || held.Y >= target.Y)) {
				t.Fatalf("while pressed, caret painted at %v, want a point between %v and %v", held, start, target)
			}
			view.Release(x, y)
			view.Advance(100 * time.Millisecond)
			if got := caret(); got != target {
				t.Fatalf("after release caret painted at %v, want %v", got, target)
			}
			view.ClickAt(float32(start.X)/2, float32(start.Y)/2)
			view.Advance(20 * time.Millisecond)
			if got := caret(); got.X <= start.X || got.X >= target.X {
				t.Fatalf("after a quick click, caret painted at %v, want a point between %v and %v", got, target, start)
			}
			view.Press(x, y)
			view.Move(float32(start.X)/2, float32(start.Y)/2)
			if sel := source.Selection(); sel.Anchor != tc.to || sel.Head != 0 {
				t.Fatalf("drag did not immediately extend the selection: %+v", sel)
			}
			view.Release(float32(start.X)/2, float32(start.Y)/2)
			source.Select(tc.to, tc.to)
			view.SetPreferences(ui.Preferences{ReduceMotion: true})
			view.ClickAt(float32(start.X)/2, float32(start.Y)/2)
			if got := caret(); got != start {
				t.Fatalf("with Reduce Motion, caret painted at %v, want immediate placement at %v", got, start)
			}
		})
	}
}

func TestStatisticsBadgeFloatsInPaperCorner(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add([]byte(strings.Repeat("正文 and text.\n", 60)), "notes.md")
	view := ui.NewTester(a.view, 870, 500)
	body, _ := view.Find("Markdown source")
	badge, ok := view.Find("Document statistics")
	if !ok {
		t.Fatal("statistics badge is missing")
	}
	// The badge hangs in the paper's bottom right corner, below the text column.
	if badge.Y < body.Y+body.H-32 || badge.Y+badge.H > body.Y+body.H+8 ||
		badge.X < body.X+body.W/2 || badge.X+badge.W > body.X+body.W+8 {
		t.Fatalf("statistics should sit in the paper corner: badge %+v, editor %+v", badge, body)
	}
	a.prefs.HideStats = true
	view.Frame()
	without, _ := view.Find("Markdown source")
	if body != without {
		t.Fatalf("hiding statistics changed the editor's viewport: %+v → %+v", body, without)
	}
	if _, ok := view.Find("Document statistics"); ok {
		t.Fatal("statistics stayed visible after being hidden")
	}
}

func TestStatisticsBadgeHidesInNarrowWindow(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add([]byte(strings.Repeat("正文 and text.\n", 20)), "notes.md")
	wide := ui.NewTester(a.view, 900, 500)
	wide.Frame()
	if _, ok := wide.Find("Document statistics"); !ok {
		t.Fatal("statistics are missing in a wide window")
	}
	narrow := ui.NewTester(a.view, 700, 500)
	narrow.Frame()
	if _, ok := narrow.Find("Document statistics"); ok {
		t.Fatal("statistics should give their room up first in a narrow window")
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
