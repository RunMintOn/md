package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

type sourceRange struct{ start, end int }

type mixedEdit struct {
	sourceRange
	state   editor.State
	version uint64
	focus   bool
}

func (t *tab) editBlock(region sourceRange) {
	b := &mixedEdit{sourceRange: region, state: newEditor(t.doc.source.Buffer.Slice(region.start, region.end)), focus: true}
	b.state.Buffer.SetLanguage(editor.LanguageFor("file.md"))
	b.state.FitContent, b.state.NoFolding = true, true
	b.state.LineNumbers = editor.LineNumbersOff
	b.state.Select(region.end-region.start, region.end-region.start)
	b.version = b.state.Buffer.Version()
	b.state.OnInput = func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape {
			t.flushMixed()
			t.mixed = nil
			return true
		}
		return pasteImage(t.doc, &b.state, ev)
	}
	t.mixed = b
}

// Write the visible block back into the only document buffer, preserving
// the exact source outside the block, including blank lines and comments.
func (t *tab) flushMixed() {
	b := t.mixed
	if b == nil || b.version == b.state.Buffer.Version() {
		return
	}
	text := b.state.Buffer.String()
	t.doc.source.Buffer.Edit(editor.Edit{Start: b.start, End: b.end, Text: text})
	b.end = b.start + len(text)
	b.version = b.state.Buffer.Version()
}

func (t *tab) mixedView(c *ui.Context) {
	t.flushMixed()
	src := t.doc.markdown()
	if t.parse == nil {
		t.parse = parser.New(markdownExtensions)
		t.parseTail = parser.New(markdownExtensions)
	}
	// Keep the active source range open across block splits and merges while
	// typing. Render the ranges before and after it from the same document.
	ui.Scroll(c).TrackScroll(&t.mixedScroll).Fill().Children(func() {
		ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(18, 22).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(780).Gap(10).Children(func() {
				if b := t.mixed; b != nil {
					t.mixedSection(c, src, 0, b.start, t.parse)
					t.mixedEditor(c, b)
					t.mixedSection(c, src, b.end, len(src), t.parseTail)
				} else {
					t.mixedSection(c, src, 0, len(src), t.parse)
				}
				if (t.mixed == nil || t.mixed.end != len(src)) && ui.Button(c.Key("add-block"), "Add text").Clicked() {
					start := t.doc.source.Buffer.Len()
					if start > 0 {
						padding := ""
						switch {
						case strings.HasSuffix(src, "\n\n"):
						case strings.HasSuffix(src, "\n"):
							padding = "\n"
						default:
							padding = "\n\n"
						}
						t.doc.source.Buffer.Edit(editor.Edit{Start: start, End: start, Text: padding})
						start += len(padding)
					}
					t.editBlock(sourceRange{start, start})
					c.Invalidate()
				}
			})
		})
	})
}

func (t *tab) mixedSection(c *ui.Context, src string, start, end int, p *parser.Document) {
	p.Set(src[start:end])
	at := start
	for i := range p.Children(0) {
		b := p.Block(i)
		from, to := start+b.Start, start+b.End
		if from > at && strings.TrimSpace(src[at:from]) != "" {
			t.mixedBlock(c, src, sourceRange{at, from})
		}
		t.mixedBlock(c, src, sourceRange{from, to})
		at = to
	}
	if at < end && strings.TrimSpace(src[at:end]) != "" {
		t.mixedBlock(c, src, sourceRange{at, end})
	}
}

func (t *tab) mixedBlock(c *ui.Context, src string, r sourceRange) {
	c = c.Key(r.start)
	ui.Row(c).FillWidth().Gap(8).Children(func() {
		body := ui.Column(c).Grow(1).MinWidth(0)
		body.Children(func() {
			markdown.View(c, src[r.start:r.end], &t.doc.opts).FillWidth()
		})
		if ui.Button(c, "Edit").Label("Edit Markdown block").Clicked() || body.DoubleClicked() {
			t.editBlock(r)
			c.Invalidate()
		}
	})
}

func (t *tab) mixedEditor(c *ui.Context, b *mixedEdit) {
	ui.Column(c.Key(b)).FillWidth().Gap(4).Children(func() {
		edit := editor.View(c.Key("editor"), &b.state).FillWidth().Label("Markdown block source")
		if b.focus {
			edit.Focus()
			b.focus = false
		}
		if ui.Button(c.Key("done"), "Done").Clicked() {
			t.flushMixed()
			t.mixed = nil
			c.Invalidate()
		}
	})
}
