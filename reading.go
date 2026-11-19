package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

var (
	upIcon   = lineIcon(`<path d="m6 15 6-6 6 6"/>`)
	downIcon = chevronIcon
)

type heading struct {
	offset, level int
	label         string
}

type readingMatch struct {
	block, anchor int
	start, end    int
}

type readingFind struct {
	open, focus bool
	query       string
	searched    string
	version     uint64
	matches     []readingMatch
	current     int
}

type readingState struct {
	doc            *parser.Document
	version        uint64
	headings       []heading
	find           readingFind
	renderBase     int
	mixedTop       int
	mixedTopY      float32
	outlineAt      int
	target         int
	pending        bool
	previewVisited bool
	matchColor     ui.Color
}

func (t *tab) isReading() bool { return t.mode == previewMode || t.mode == mixedMode }

func (t *tab) readingIndex() *parser.Document {
	r := &t.reading
	version := t.doc.source.Buffer.Version()
	if r.doc == nil || r.version != version {
		if r.doc == nil {
			r.doc = parser.New(markdownExtensions)
		}
		r.version = version
		r.doc.Set(t.doc.markdown())
		r.headings = r.headings[:0]
		for i := 1; i < r.doc.Len(); i++ {
			b := r.doc.Block(i)
			if b.Kind == parser.Heading {
				label := strings.TrimSpace(parser.PlainText(r.doc.Inlines(i)))
				if label != "" {
					r.headings = append(r.headings, heading{b.Start, b.Level, label})
				}
			}
		}
	}
	return r.doc
}

func (r *readingState) reveal(offset int) { r.target, r.pending = offset, true }

func (t *tab) setupReading() {
	r := &t.reading
	t.doc.opts.ObserveBlock = func(b *parser.Block, el ui.Element) {
		start := r.renderBase + b.Start
		if r.pending && start == r.target {
			el.ScrollIntoView()
			r.pending = false
		}
		if t.isReading() && r.find.open && len(r.find.matches) > 0 {
			m := r.find.matches[r.find.current]
			if start == m.anchor && (b.Kind == parser.CodeBlock || b.Kind == parser.HTMLBlock || b.Kind == parser.MathBlock) {
				el.BorderWidth(0, 0, 0, 1).BorderColor(r.matchColor)
			}
		}
	}
	t.doc.opts.DecorateSpans = func(b *parser.Block, at int, spans []ui.Span) []ui.Span {
		if !t.isReading() || !r.find.open || len(r.find.matches) == 0 {
			return nil
		}
		m := r.find.matches[r.find.current]
		if r.renderBase+b.Start != m.block {
			return nil
		}
		return highlightMatch(spans, m.start-at, m.end-at, r.matchColor)
	}
}

func highlightMatch(spans []ui.Span, start, end int, color ui.Color) []ui.Span {
	if end <= 0 {
		return nil
	}
	var out []ui.Span
	for _, span := range spans {
		n := len(span.Text)
		a, b := max(0, start), min(n, end)
		if a < b {
			left, hit, right := span, span, span
			left.Text, hit.Text, right.Text = span.Text[:a], span.Text[a:b], span.Text[b:]
			hit.Background, hit.Radius = color, 2
			if a != 0 {
				out = append(out, left)
			}
			out = append(out, hit)
			if b < n {
				out = append(out, right)
			}
		} else {
			out = append(out, span)
		}
		start, end = start-n, end-n
	}
	return out
}

func (t *tab) topSourceOffset() int {
	e := &t.doc.source
	y := e.ScrollY()
	if y == 0 {
		return 0
	}
	lines := e.Buffer.Snapshot()
	after := sort.Search(lines.LineCount(), func(i int) bool { return e.LineTop(i) > y })
	offset := lines.LineStart(max(0, after-1))
	p := t.readingIndex()
	best := 0
	for i := range p.Children(0) {
		b := p.Block(i)
		if b.Start > offset {
			break
		}
		best = b.Start
	}
	return best
}

func (t *tab) openReadingFind() {
	if t.mixed != nil {
		if !t.reading.find.open {
			t.reading.find.query = t.mixed.state.SelectedText()
		}
		t.flushMixed()
		t.mixed = nil
	}
	t.reading.find.open, t.reading.find.focus = true, true
}

func (t *tab) refreshReadingFind() {
	f := &t.reading.find
	doc := t.readingIndex()
	if f.searched == f.query && f.version == t.reading.version {
		return
	}
	f.searched, f.version = f.query, t.reading.version
	f.matches, f.current = f.matches[:0], 0
	t.reading.pending = false
	if f.query == "" {
		return
	}
	pattern := regexp.MustCompile("(?i)" + regexp.QuoteMeta(f.query))
	for i := 1; i < doc.Len(); i++ {
		b := doc.Block(i)
		var text string
		anchor := b.Start
		switch b.Kind {
		case parser.Paragraph, parser.Heading:
			text = parser.PlainText(doc.Inlines(i))
		case parser.TableCell:
			text = parser.PlainText(doc.Inlines(i))
			anchor = doc.Block(doc.Block(b.Parent).Parent).Start
		case parser.CodeBlock, parser.HTMLBlock, parser.MathBlock:
			text = doc.Lines(i)
		default:
			continue
		}
		for _, loc := range pattern.FindAllStringIndex(text, -1) {
			f.matches = append(f.matches, readingMatch{b.Start, anchor, loc[0], loc[1]})
		}
	}
	if len(f.matches) != 0 {
		t.reading.reveal(f.matches[0].anchor)
	}
}

func (t *tab) stepReadingFind(previous bool) {
	f := &t.reading.find
	if !f.open {
		t.openReadingFind()
		return
	}
	t.refreshReadingFind()
	n := len(f.matches)
	if n == 0 {
		return
	}
	step := 1
	if previous {
		step = -1
	}
	f.current = (f.current + step + n) % n
	t.reading.reveal(f.matches[f.current].anchor)
}

func (t *tab) closeReadingFind() {
	t.reading.find.open = false
	t.reading.find.focus = false
}

func (t *tab) findBar(c *ui.Context, style *editorStyle) {
	r := &t.reading
	f := &r.find
	r.matchColor = style.ui.Warning.Alpha(.35)
	ui.Row(c.Key("find-bar")).FillWidth().Shrink(0).Height(39).Padding(0, 10).Gap(5).
		AlignItems(ui.Center).Background(style.strip).Children(func() {
		ui.Box(c).Grow(1).MinWidth(0)
		input := ui.TextInput(c, &f.query).Label("Find in document").Placeholder("Find in document").
			Width(232).MinWidth(0).Shrink(1).FontSize(13).
			OnTextKey(func(k ui.TextKey) bool {
				switch {
				case k.Key == ui.KeyEnter && (k.Mods == 0 || k.Mods == ui.Shift):
					f.query = k.Text()
					t.stepReadingFind(k.Mods == ui.Shift)
					return true
				case k.Key == ui.KeyEscape:
					t.closeReadingFind()
					return true
				}
				return false
			})
		if f.focus {
			input.Focus()
			f.focus = false
		}
		t.refreshReadingFind()
		status := ""
		if f.query != "" {
			status = "No results"
			if len(f.matches) > 0 {
				status = fmt.Sprintf("%d of %d", f.current+1, len(f.matches))
			}
		}
		ui.Text(c, status).FontSize(12).TextColor(style.ui.TextMuted).Width(68).SingleLine()
		if toolButton(c, "Find Previous", upIcon, len(f.matches) == 0).Width(28).Clicked() {
			t.stepReadingFind(true)
		}
		if toolButton(c, "Find Next", downIcon, len(f.matches) == 0).Width(28).Clicked() {
			t.stepReadingFind(false)
		}
		if toolButton(c, "Close Find", closeIcon, false).Width(28).Clicked() ||
			c.Shortcut(0, ui.KeyEscape) {
			t.closeReadingFind()
			c.Invalidate()
		}
	})
	ui.Box(c).FillWidth().Height(1).Shrink(0).Background(style.ui.Border)
}

func (a *application) outlineWidth(window float32) float32 {
	if !a.outline {
		return 0
	}
	return outlineWidth(window)
}

func outlineWidth(window float32) float32 { return min(208, max(146, window*.235)) }

func (t *tab) outlineView(c *ui.Context, style *editorStyle, width float32) {
	t.flushMixed()
	t.readingIndex()
	ui.Column(c.Key("outline-panel")).Width(width).Shrink(0).FillHeight().Background(style.strip).
		BorderWidth(0, 1, 0, 0).BorderColor(style.ui.Border).Children(func() {
		ui.Text(c, "Outline").FontSize(12).FontWeight(650).TextColor(style.ui.TextMuted).Padding(12, 13, 7)
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).FillWidth().Padding(0, 5, 10).Children(func() {
				for _, h := range t.reading.headings {
					item := quietButton(c.Key(h.offset), h.label, false).FillWidth().MinWidth(0).
						Height(28).Justify(ui.Start).Padding(0, 6, 0, 7+float32(h.level-1)*9).Tooltip(h.label)
					if t.reading.outlineAt == h.offset+1 {
						item.Background(style.current).TextColor(style.ui.Text)
					}
					item.Children(func() {
						ui.Text(c, h.label).FontSize(12).MinWidth(0).SingleLine()
					})
					item.OnClick(func() {
						t.reading.outlineAt = h.offset + 1
						if t.isReading() {
							t.flushMixed()
							t.mixed = nil
							t.reading.reveal(h.offset)
						} else {
							line := t.doc.source.Buffer.Snapshot().LineOf(h.offset)
							t.doc.source.ScrollTo(line)
						}
						c.Invalidate()
					})
				}
				if len(t.reading.headings) == 0 {
					ui.Text(c, "No headings yet").FontSize(12).TextColor(style.ui.TextMuted).Padding(4, 8)
				}
			})
		})
	})
}
