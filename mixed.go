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
	b.state.Buffer.SetLanguage(t.doc.source.Buffer.Language())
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

func (t *tab) mixedView(c *ui.Context, style *editorStyle, width float32) {
	t.flushMixed()
	src := t.doc.markdown()
	if t.parse == nil {
		t.parse = parser.New(markdownExtensions)
		t.parseTail = parser.New(markdownExtensions)
	}
	t.reading.mixedTop = 0
	t.reading.mixedTopY = t.mixedScroll.Bounds(c).Y
	// Keep the active source range open across block splits and merges while
	// typing. Render the ranges before and after it from the same document.
	ui.Scroll(c).TrackScroll(&t.mixedScroll).Fill().Background(style.paper).Children(func() {
		ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(26, documentInset(width), 40).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(documentMeasure + 38).Gap(10).Children(func() {
				if b := t.mixed; b != nil {
					t.mixedSection(c, src, 0, b.start, t.parse)
					t.mixedEditor(c, b, style)
					t.mixedSection(c, src, b.end, len(src), t.parseTail)
				} else {
					t.mixedSection(c, src, 0, len(src), t.parse)
				}
				if (t.mixed == nil || t.mixed.end != len(src)) && quietButton(c.Key("add-block"), "Add text", false).
					AlignSelf(ui.Start).Padding(0, 8).Gap(5).Children(func() {
					ui.Icon(c, plusIcon).Size(15, 15)
					ui.Text(c, "Add text").FontSize(12)
				}).Clicked() {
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
		// The parser ends a table at its last cell. Keep trailing pipes and
		// spaces on that row in the same editable block.
		if b.Kind == parser.Table && to > from && src[to-1] != '\n' {
			lineEnd := strings.IndexByte(src[to:end], '\n')
			if lineEnd < 0 {
				lineEnd = end - to
			}
			to += lineEnd
		}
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
	row := ui.Row(c).FillWidth().Gap(8)
	bounds := row.Bounds()
	if bounds.H > 0 && bounds.Y <= t.reading.mixedTopY+2 {
		t.reading.mixedTop = r.start
	}
	row.Children(func() {
		body := ui.Column(c).Grow(1).MinWidth(0)
		body.Children(func() {
			t.reading.renderBase = r.start
			markdown.View(c, src[r.start:r.end], &t.doc.opts).FillWidth()
		})
		if toolButton(c, "Edit Markdown block", editIcon, false).Width(30).
			AlignSelf(ui.Start).Clicked() || body.DoubleClicked() {
			t.editBlock(r)
			c.Invalidate()
		}
	})
}

func (t *tab) mixedEditor(c *ui.Context, b *mixedEdit, style *editorStyle) {
	b.state.Theme = t.doc.source.Theme
	b.state.Font.Size = sourceFont.Size * t.doc.opts.Theme.FontSize / style.markdown.FontSize
	b.state.SoftWrap = t.doc.source.SoftWrap
	ui.Column(c.Key(b)).FillWidth().Gap(4).Children(func() {
		ui.Column(c).FillWidth().Padding(6, 8).Background(style.source.Background).
			Border(1, style.ui.Border).Radius(controlRadius).Clip().Children(func() {
			edit := editor.View(c.Key("editor"), &b.state).FillWidth().Label("Markdown block source")
			if b.focus {
				edit.Focus()
				b.focus = false
			}
		})
		if quietButton(c.Key("done"), "Done", false).AlignSelf(ui.End).Padding(0, 9).Children(func() {
			ui.Text(c, "Done").FontSize(12)
		}).Clicked() {
			t.flushMixed()
			t.mixed = nil
			c.Invalidate()
		}
	})
}
