package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"
)

type mixedImage struct {
	line int
	dest string
}

type mixedDiagram struct {
	line   int
	source string
}

type mixedPresentation struct {
	doc        *parser.Document
	version    uint64
	active     bool
	font       ui.Font
	lineHeight float32
	codeColor  ui.Color
	first      int
	last       int
	code       []editor.TextBackground
	images     []mixedImage
	diagrams   []mixedDiagram
	shown      []editor.LineImage
}

var mixedHeadingSizeDiffs = [...]float32{5, 3, 1, 0, 0, 0}

// mixedDiagrams finds closed mermaid fences, which Mixed draws under the
// line that closes them, the way an image sits under its source line.
func mixedDiagrams(text editor.Snapshot, doc *parser.Document) []mixedDiagram {
	var diagrams []mixedDiagram
	for i := 1; i < doc.Len(); i++ {
		b := doc.Block(i)
		if b.Kind != parser.CodeBlock || !b.Fenced || b.Open || b.Language() != "mermaid" {
			continue
		}
		source := text.Slice(b.Start, b.End)
		if lines := strings.Split(source, "\n"); len(lines) >= 2 {
			source = strings.Join(lines[1:len(lines)-1], "\n")
		}
		diagrams = append(diagrams, mixedDiagram{
			line: text.LineOf(max(b.Start, b.End-1)), source: source,
		})
	}
	return diagrams
}

func (t *tab) applyMixed(a *application, c *ui.Context, style *editorStyle, first, last int) {
	m, e := &t.mixed, &t.doc.source
	codeColor := style.reading[0][normalZoom].CodeBackground
	text := e.Buffer.Snapshot()
	changed := m.doc == nil || m.version != text.Version()
	if changed {
		if m.doc == nil {
			m.doc = parser.New(markdownExtensions)
		}
		m.version = text.Version()
		m.doc.Set(t.doc.markdown())
		clear(m.images)
		clear(m.diagrams)
		m.images, m.diagrams = m.images[:0], m.diagrams[:0]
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
		if changed {
			m.diagrams = append(m.diagrams, mixedDiagrams(text, m.doc)...)
		}
		e.SetLineStyles(styles)
		e.TextBackgrounds = m.code
	}
	// Keep the space occupied by images already loaded, even after they
	// scroll out. Only start new loads close to the viewport.
	previous := make(map[int]ui.ImageSource, len(m.shown))
	for _, shown := range m.shown {
		previous[shown.Line] = shown.Source
	}
	// VisibleLines reports the range the editor laid out last frame. A jump
	// (scrollbar drag, End, a flick) lands past that range, so the fences it
	// brought into view get no picture until something else asks for a
	// frame. Ask for that frame here, once per range.
	jumped := first != m.first || last != m.last
	m.first, m.last = first, last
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
	for _, diagram := range m.diagrams {
		var src ui.ImageSource
		if diagram.line >= first-16 && diagram.line <= last+16 {
			if res := a.drawing.diagram(diagram.source, style.pageUI.Dark, style.pageUI.Accent); res.err == nil && res.image != nil {
				src = res.image
			}
		} else {
			src = previous[diagram.line]
		}
		if src != nil {
			shown = append(shown, editor.LineImage{Line: diagram.line, Source: src, MaxHeight: 360})
		}
	}
	slices.SortFunc(shown, func(x, y editor.LineImage) int { return x.Line - y.Line })
	if len(shown) < len(m.shown) {
		clear(m.shown[len(shown):])
	}
	m.shown, e.LineImages = shown, shown
	if jumped && len(m.diagrams) > 0 {
		c.Invalidate()
	}
}
