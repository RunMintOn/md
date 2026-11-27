package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"
)

type mixedImage struct {
	line int
	dest string
}

type mixedPresentation struct {
	doc        *parser.Document
	version    uint64
	active     bool
	font       ui.Font
	lineHeight float32
	codeColor  ui.Color
	code       []editor.TextBackground
	images     []mixedImage
	shown      []editor.LineImage
}

var mixedHeadingSizeDiffs = [...]float32{5, 3, 1, 0, 0, 0}

func (t *tab) applyMixed(c *ui.Context, codeColor ui.Color, first, last int) {
	m, e := &t.mixed, &t.doc.source
	text := e.Buffer.Snapshot()
	changed := m.doc == nil || m.version != text.Version()
	if changed {
		if m.doc == nil {
			m.doc = parser.New(markdownExtensions)
		}
		m.version = text.Version()
		m.doc.Set(t.doc.markdown())
		clear(m.images)
		m.images = m.images[:0]
	}
	if changed || !m.active || m.font != e.Font || m.lineHeight != e.LineHeight || m.codeColor != codeColor {
		m.active, m.font, m.lineHeight, m.codeColor = true, e.Font, e.LineHeight, codeColor
		var styles []editor.LineStyle
		m.code = m.code[:0]
		for i := 1; i < m.doc.Len(); i++ {
			b := m.doc.Block(i)
			if b.Kind == parser.Heading {
				size := e.Font.Size * (1 + mixedHeadingSizeDiffs[b.Level-1]/sourceFont.Size)
				styles = append(styles, editor.LineStyle{
					Line: text.LineOf(b.Start), Font: ui.Font{Size: size, Weight: 650},
					LineHeight: min(e.LineHeight, 1.32),
				})
			}
			for _, n := range m.doc.Inlines(i) {
				switch n.Kind {
				case parser.Code:
					m.code = append(m.code, editor.TextBackground{
						Start: n.Start, End: n.End, Color: codeColor, Rounded: true,
					})
				case parser.Image:
					if changed && n.Dest != "" && !n.Pending {
						m.images = append(m.images, mixedImage{text.LineOf(max(n.Start, n.End-1)), n.Dest})
					}
				}
			}
		}
		e.SetLineStyles(styles)
		e.TextBackgrounds = m.code
	}
	// Keep the space occupied by images already loaded, even after they
	// scroll out. Only start new loads close to the viewport.
	shown := m.shown[:0]
	for _, img := range m.images {
		var src ui.ImageSource
		if img.line >= first-16 && img.line <= last+16 {
			src = t.doc.opts.Image(c, img.dest)
		} else {
			src = t.doc.opts.CachedImage(img.dest)
		}
		if src != nil {
			shown = append(shown, editor.LineImage{Line: img.line, Source: src, MaxHeight: 360})
		}
	}
	if len(shown) < len(m.shown) {
		clear(m.shown[len(shown):])
	}
	m.shown, e.LineImages = shown, shown
}
