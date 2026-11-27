package main

import (
	"slices"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

type mixedSpan struct{ start, end int }

type mixedMask struct {
	editor.Replacement
	owner mixedSpan
}

type mixedOwner struct {
	mixedSpan
	through int
}

// Mixed folds markers outside the inline construct being edited.
type mixedSyntax struct {
	doc        *parser.Document
	version    uint64
	active     bool
	revealed   mixedSpan
	masks      []mixedMask
	owners     []mixedOwner
	shown      []editor.Replacement
	mono       ui.Font
	lineHeight float32
	theme      *markdown.Theme
	code       []editor.TextBackground
}

func (m *mixedSyntax) updateOwners() {
	m.owners = m.owners[:0]
	for _, mask := range m.masks {
		m.owners = append(m.owners, mixedOwner{mixedSpan: mask.owner})
	}
	slices.SortFunc(m.owners, func(a, b mixedOwner) int {
		if a.start != b.start {
			return a.start - b.start
		}
		return a.end - b.end
	})
	m.owners = slices.Compact(m.owners)
	through := 0
	for i := range m.owners {
		through = max(through, m.owners[i].end)
		m.owners[i].through = through
	}
}

func (m *mixedSyntax) ownerAt(at int) (best mixedSpan) {
	i := sort.Search(len(m.owners), func(i int) bool { return m.owners[i].start > at })
	for j := i - 1; j >= 0 && m.owners[j].through >= at; j-- {
		s := m.owners[j].mixedSpan
		if at <= s.end && (best == (mixedSpan{}) || s.end-s.start < best.end-best.start) {
			best = s
		}
	}
	return best
}

func (t *tab) applyMixedSyntax(mono ui.Font, theme *markdown.Theme) {
	m, e := &t.syntax, &t.doc.source
	text := e.Buffer.Snapshot()
	sel := e.Selection()
	changed := m.doc == nil || m.version != text.Version()
	if changed {
		if m.doc == nil {
			m.doc = parser.New(markdownExtensions)
		}
		m.version = text.Version()
		src := t.doc.markdown()
		m.doc.Set(src)
		m.masks = syntaxMasks(m.doc, src, m.masks[:0])
		m.updateOwners()
	}
	if changed || !m.active || m.mono != mono || m.lineHeight != e.LineHeight || m.theme != theme {
		m.mono, m.lineHeight, m.theme = mono, e.LineHeight, theme
		var styles []editor.LineStyle
		m.code = m.code[:0]
		for i := 1; i < m.doc.Len(); i++ {
			b := m.doc.Block(i)
			for _, n := range m.doc.Inlines(i) {
				if n.Kind == parser.Code {
					m.code = append(m.code, editor.TextBackground{
						Start: n.Start, End: n.End, Color: theme.CodeBackground, Rounded: true,
					})
				}
			}
			switch b.Kind {
			case parser.Heading:
				h := theme.Headings[b.Level-1]
				styles = append(styles, editor.LineStyle{
					Line: text.LineOf(b.Start), Font: ui.Font{Size: e.Font.Size * float32(h.Size)},
					LineHeight: min(e.LineHeight, 1.3),
				})
			case parser.Table, parser.CodeBlock:
				font := mono
				font.Size *= .94
				for line, end := text.LineOf(b.Start), text.LineOf(max(b.Start, b.End-1)); line <= end; line++ {
					styles = append(styles, editor.LineStyle{Line: line, Font: font, LineHeight: min(e.LineHeight, 1.45)})
				}
			}
		}
		prevEnd := -1
		for i := range m.doc.Children(0) {
			b := m.doc.Block(i)
			line := text.LineOf(b.Start) - 1
			if line > prevEnd && line >= 0 && text.LineStart(line) == text.LineEnd(line) {
				gap := float32(theme.BlockSpacing)
				if b.Kind == parser.Heading {
					gap = float32(theme.Headings[b.Level-1].Top)
				}
				styles = append(styles, editor.LineStyle{Line: line, LineHeight: gap})
			}
			prevEnd = text.LineOf(max(b.Start, b.End-1))
		}
		e.SetLineStyles(styles)
		e.TextBackgrounds = m.code
	}
	var revealed mixedSpan
	if sel.Anchor == sel.Head {
		revealed = m.ownerAt(sel.Head)
	} else if !changed {
		// Keep the same wrapping from mouse-down to the end of the selection.
		revealed = m.revealed
	}
	if changed || !m.active || revealed != m.revealed {
		m.active, m.revealed = true, revealed
		m.shown = m.shown[:0]
		for _, mask := range m.masks {
			if mask.owner != revealed {
				m.shown = append(m.shown, mask.Replacement)
			}
		}
		e.SetReplacements(m.shown)
	}
}

func syntaxMasks(doc *parser.Document, src string, masks []mixedMask) []mixedMask {
	add := func(start, end int, display string, owner mixedSpan) {
		if start >= 0 && start < end && end <= len(src) && !strings.ContainsRune(src[start:end], '\n') {
			masks = append(masks, mixedMask{editor.Replacement{Start: start, End: end, Text: display}, owner})
		}
	}
	for i := 1; i < doc.Len(); i++ {
		b := doc.Block(i)
		in := doc.Inlines(i)
		switch b.Kind {
		case parser.Heading:
			if len(in) > 0 && src[b.Start] == '#' {
				left, right := in[0].Start, in[len(in)-1].End
				add(b.Start, left, "", mixedSpan{b.Start, left})
				add(right, b.End, "", mixedSpan{right, b.End})
			}
		case parser.Item:
			if b.Start+1 < b.End && strings.ContainsRune("-*+", rune(src[b.Start])) &&
				(src[b.Start+1] == ' ' || src[b.Start+1] == '\t') {
				add(b.Start, b.Start+1, "•", mixedSpan{b.Start, b.Start + 1})
			}
		}
		for j, n := range in {
			owner := mixedSpan{n.Start, n.End}
			switch n.Kind {
			case parser.Emphasis, parser.Strong, parser.Strikethrough, parser.Link:
				if !n.Auto && j+1 < n.Next {
					add(n.Start, in[j+1].Start, "", owner)
					last := in[n.Next-1].End
					for k := n.Next - 2; k > j && in[k].Next == n.Next; k-- {
						last = max(last, in[k].End)
					}
					add(last, n.End, "", owner)
				}
			case parser.Code:
				s := src[n.Start:n.End]
				fence := len(s) - len(strings.TrimLeft(s, "`"))
				add(n.Start, n.Start+fence, "", owner)
				add(n.End-fence, n.End, "", owner)
			}
		}
	}
	slices.SortFunc(masks, func(a, b mixedMask) int {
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
