package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func formatState(text string, sels ...editor.Selection) *editor.State {
	st := newEditor(text)
	st.SetSelections(sels...)
	return &st
}

func TestToggleInlineWrapsAndUnwraps(t *testing.T) {
	st := formatState("hello world", editor.Selection{Anchor: 0, Head: 5})
	if !toggleInline(st, "**") {
		t.Fatal("bold did nothing")
	}
	if got := st.Buffer.String(); got != "**hello** world" {
		t.Fatalf("bold wrote %q", got)
	}
	if sels := st.Selections(); len(sels) != 1 || sels[0].Anchor != 2 || sels[0].Head != 7 {
		t.Fatalf("bold selection = %+v", sels)
	}
	if !toggleInline(st, "**") {
		t.Fatal("bold did not come off")
	}
	if got := st.Buffer.String(); got != "hello world" {
		t.Fatalf("unwrapping bold wrote %q", got)
	}
	if sels := st.Selections(); sels[0].Anchor != 0 || sels[0].Head != 5 {
		t.Fatalf("unwrapped selection = %+v", sels)
	}
}

func TestToggleInlineOnEmptySelectionPutsTheCaretInside(t *testing.T) {
	st := formatState("text", editor.Selection{Anchor: 0, Head: 0})
	toggleInline(st, "*")
	if got := st.Buffer.String(); got != "**text" {
		t.Fatalf("italic wrote %q", got)
	}
	if sels := st.Selections(); sels[0].Anchor != 1 || sels[0].Head != 1 {
		t.Fatalf("caret = %+v, want inside the marks", sels)
	}
}

func TestFormatIsOneUndoStep(t *testing.T) {
	st := formatState("first\nsecond\n", editor.Selection{Anchor: 0, Head: 14})
	if !toggleBill(st) {
		t.Fatal("bullet list did nothing")
	}
	if got := st.Buffer.String(); got != "- first\n- second\n" {
		t.Fatalf("bullet list wrote %q", got)
	}
	if !st.Buffer.Undo() {
		t.Fatal("undo found no step")
	}
	if got := st.Buffer.String(); got != "first\nsecond\n" {
		t.Fatalf("undo restored %q", got)
	}
}

func toggleBill(st *editor.State) bool { return toggleLineStyle(st, bulletStyle) }

func TestHeadingReplacesLevelAndKeepsIndent(t *testing.T) {
	st := formatState("## Title\n  Sub\n", editor.Selection{Anchor: 0, Head: 14})
	if !toggleHeading(st, 1) {
		t.Fatal("heading did nothing")
	}
	if got := st.Buffer.String(); got != "# Title\n  # Sub\n" {
		t.Fatalf("heading wrote %q", got)
	}
	if !toggleHeading(st, 1) {
		t.Fatal("second press did nothing")
	}
	if got := st.Buffer.String(); got != "Title\n  Sub\n" {
		t.Fatalf("heading toggle wrote %q", got)
	}
	// Nothing carries a heading now, so clearing has nothing to write.
	if clearHeading(st) {
		t.Fatal("clear heading rewrote lines that had no heading")
	}
	if got := st.Buffer.String(); got != "Title\n  Sub\n" {
		t.Fatalf("clear heading wrote %q", got)
	}
}

func TestLineStylesTogglePerLine(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style lineStyle
		in    string
		want  string
	}{
		{"bullet", bulletStyle, "a\n  b\n", "- a\n  - b\n"},
		{"numbered", numberedStyle, "a\n", "1. a\n"},
		{"task", taskStyle, "a\n", "- [ ] a\n"},
		{"quote", quoteStyle, "a\n", "> a\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := formatState(tc.in, editor.Selection{Anchor: 0, Head: len(tc.in) - 1})
			if !toggleLineStyle(st, tc.style) {
				t.Fatal("style did nothing")
			}
			if got := st.Buffer.String(); got != tc.want {
				t.Fatalf("%s wrote %q, want %q", tc.name, got, tc.want)
			}
			if !toggleLineStyle(st, tc.style) {
				t.Fatal("style did not come off")
			}
			if got := st.Buffer.String(); got != tc.in {
				t.Fatalf("%s toggle wrote %q, want %q", tc.name, got, tc.in)
			}
		})
	}
}

func TestInsertLinkSelectsThePartToType(t *testing.T) {
	st := formatState("read this", editor.Selection{Anchor: 5, Head: 9})
	insertLink(st)
	if got := st.Buffer.String(); got != "read [this](url)" {
		t.Fatalf("link wrote %q", got)
	}
	if sels := st.Selections(); sels[0].Anchor != 12 || sels[0].Head != 15 {
		t.Fatalf("link selection = %+v, want the address", sels)
	}

	st = formatState("https://example.com", editor.Selection{Anchor: 0, Head: 19})
	insertLink(st)
	if got := st.Buffer.String(); got != "[text](https://example.com)" {
		t.Fatalf("url link wrote %q", got)
	}
	if sels := st.Selections(); sels[0].Anchor != 1 || sels[0].Head != 5 {
		t.Fatalf("url link selection = %+v, want the text", sels)
	}
}

func TestFormatDoesNothingInPreview(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add([]byte("hello"), "notes.md")
	a.active.setMode(previewMode)
	a.active.doc.source.Select(0, 5)
	a.format(formatBold)
	if got := a.active.doc.source.Buffer.String(); got != "hello" {
		t.Fatalf("preview formatted the source to %q", got)
	}
	if a.status == "" {
		t.Fatal("formatting in preview did not say how to get to an editable view")
	}
}

// Undo used to leave the selection at the end of the first replaced line, so
// the next format wrote its markers into the middle of the text.
func TestUndoKeepsTheWholeSelection(t *testing.T) {
	st := formatState("# Title\n\n一段文字。\n", editor.Selection{Anchor: 0, Head: 0})
	st.Select(0, st.Buffer.Len())
	if !toggleLineStyle(st, quoteStyle) {
		t.Fatal("quote did nothing")
	}
	if !st.Run(editor.Undo) {
		t.Fatal("undo found no step")
	}
	if got := st.Buffer.String(); got != "# Title\n\n一段文字。\n" {
		t.Fatalf("undo restored %q", got)
	}
	if !toggleInline(st, "**") {
		t.Fatal("bold did nothing")
	}
	if got := st.Buffer.String(); !strings.HasPrefix(got, "**# Title") || !strings.HasSuffix(got, "。**\n") {
		t.Fatalf("after undo and bold the text is %q, so the markers missed the ends", got)
	}
}
