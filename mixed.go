package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// mixedSyntax is a projection of the Markdown source. The active selection's
// lines always show their original syntax for editing.
type mixedSyntax struct {
	doc          *parser.Document
	version      uint64
	first, last  int
	masks, shown []editor.Replacement
	mono         ui.Font
	lineHeight   float32
}

func (t *tab) applyMixedSyntax(mono ui.Font) {
	m, e := &t.syntax, &t.doc.source
	text := e.Buffer.Snapshot()
	sel := e.Selection()
	first, last := text.LineOf(min(sel.Anchor, sel.Head)), text.LineOf(max(sel.Anchor, sel.Head))
	changed := m.doc == nil || m.version != text.Version()
	if changed {
		if m.doc == nil {
			m.doc = parser.New(markdownExtensions)
		}
		m.version, m.first = text.Version(), -1
		src := t.doc.markdown()
		m.doc.Set(src)
		m.masks = syntaxMasks(m.doc, src, m.masks[:0])
	}
	if changed || m.first < 0 || m.mono != mono || m.lineHeight != e.LineHeight {
		m.mono, m.lineHeight = mono, e.LineHeight
		var styles []editor.LineStyle
		for i := 1; i < m.doc.Len(); i++ {
			b := m.doc.Block(i)
			switch b.Kind {
			case parser.Heading:
				styles = append(styles, editor.LineStyle{
					Line: text.LineOf(b.Start), Font: ui.Font{Size: mono.Size * (16.5 / 13)}, LineHeight: e.LineHeight,
				})
			case parser.Table, parser.CodeBlock:
				font := mono
				font.Size *= 12.5 / 13
				for line, end := text.LineOf(b.Start), text.LineOf(max(b.Start, b.End-1)); line <= end; line++ {
					styles = append(styles, editor.LineStyle{Line: line, Font: font, LineHeight: e.LineHeight})
				}
			}
		}
		e.SetLineStyles(styles)
	}
	if m.first != first || m.last != last {
		m.first, m.last = first, last
		start, end := text.LineStart(first), text.LineEnd(last)
		m.shown = m.shown[:0]
		for _, mask := range m.masks {
			if mask.End <= start || mask.Start >= end {
				m.shown = append(m.shown, mask)
			}
		}
		e.SetReplacements(m.shown)
	}
}

func syntaxMasks(doc *parser.Document, src string, masks []editor.Replacement) []editor.Replacement {
	add := func(start, end int, display string) {
		if start >= 0 && start < end && end <= len(src) && !strings.ContainsRune(src[start:end], '\n') {
			masks = append(masks, editor.Replacement{Start: start, End: end, Text: display})
		}
	}
	for i := 1; i < doc.Len(); i++ {
		b := doc.Block(i)
		in := doc.Inlines(i)
		switch b.Kind {
		case parser.Heading:
			if len(in) > 0 && src[b.Start] == '#' {
				add(b.Start, in[0].Start, "")
				add(in[len(in)-1].End, b.End, "")
			}
		case parser.Item:
			if b.Start+1 < b.End && strings.ContainsRune("-*+", rune(src[b.Start])) &&
				(src[b.Start+1] == ' ' || src[b.Start+1] == '\t') {
				add(b.Start, b.Start+1, "•")
			}
		}
		for j, n := range in {
			switch n.Kind {
			case parser.Emphasis, parser.Strong, parser.Strikethrough, parser.Link:
				if !n.Auto && j+1 < n.Next {
					add(n.Start, in[j+1].Start, "")
					last := in[n.Next-1].End
					for k := n.Next - 2; k > j && in[k].Next == n.Next; k-- {
						last = max(last, in[k].End)
					}
					add(last, n.End, "")
				}
			case parser.Code:
				s := src[n.Start:n.End]
				fence := len(s) - len(strings.TrimLeft(s, "`"))
				add(n.Start, n.Start+fence, "")
				add(n.End-fence, n.End, "")
			}
		}
	}
	slices.SortFunc(masks, func(a, b editor.Replacement) int {
		if a.Start == b.Start {
			return b.End - a.End
		}
		return a.Start - b.Start
	})
	out := masks[:0]
	for _, m := range masks {
		if len(out) == 0 || out[len(out)-1].End <= m.Start {
			out = append(out, m)
		}
	}
	return out
}
