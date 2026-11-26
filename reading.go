package main

import (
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
	previewViewport ui.Rect
	doc             *parser.Document
	version         uint64
	headings        []heading
	find            readingFind
	outlineAt       int
	target          int
	pending         bool
	previewAnchor   int
	alignPreview    bool
	alignY          *float32
	matchColor      ui.Color
	splitFind       splitFind
}

func (t *tab) isReading() bool { return t.mode == previewMode }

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
		start := b.Start
		if t.mode == previewMode && r.alignPreview && start == r.previewAnchor {
			bounds, viewport := el.Bounds(), r.previewViewport
			if bounds.W > 0 && viewport.H > 0 {
				y := max(0, t.scroll.Y+bounds.Y-viewport.Y-previewTopInset)
				r.alignY = &y
				r.alignPreview = false
			}
		}
		if r.pending && start == r.target {
			el.ScrollIntoView()
			r.pending = false
		}
		if f := &r.splitFind; t.mode == splitMode && f.reveal && f.hitCurrent {
			el.ScrollIntoView()
			f.reveal = false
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
		if b.Start != m.block {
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
		if a < b && span.ObjectWidth == 0 {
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
		if b.Kind == parser.FootnoteDefinition {
			continue
		}
		best = b.Start
	}
	return best
}

func (t *tab) openReadingFind() {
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

func outlineWidth(window float32) float32 { return min(208, max(146, window*.235)) }

var outlineChevron = lineIcon(`<path d="m14 6-6 6 6 6"/>`)

func (a *application) outlineView(c *ui.Context, t *tab, width float32) {
	ui.Column(c.Key("outline-panel")).Width(width).Shrink(0).FillHeight().Padding(2, 0, 0, 0).
		Children(func() {
			ui.Row(c.Key("outline-head")).Height(paperHeadHeight).Shrink(0).AlignItems(ui.Center).Children(func() {
				btn := quietButton(c.Key("outline"), "Outline", false).Size(22, 22).
					Role(ui.RoleToggleButton).Expanded(a.outline).Checked(a.outline)
				btn.Children(func() {
					icon := ui.Icon(c, outlineChevron).Size(14, 14)
					if !a.outline {
						icon.Rotate(180)
					}
				})
				btn.OnClick(a.toggleOutline)
			})
			if !a.outline {
				return
			}
			t.readingIndex()
			headings := t.reading.headings
			ui.Scroll(c).Fill().Children(func() {
				ui.Column(c).FillWidth().Children(func() {
					for i, h := range headings {
						nested := i+1 < len(headings) && headings[i+1].level > h.level
						indent := min(float32(h.level-1)*22, max(0, width-88))
						if nested {
							indent += 16
						}
						item := quietButton(c.Key(h.offset), h.label, false).FillWidth().MinWidth(0).
							Height(31).Justify(ui.Start).Padding(0, 4, 0, indent)
						active := t.reading.outlineAt == h.offset+1 || t.reading.outlineAt == 0 && i == 0
						weight := 400
						if active {
							weight = 600
							item.TextColor(c.Theme().Text)
						}
						item.Children(func() {
							if nested {
								ui.Box(c).Absolute().Left(indent-16).Top(10).Size(11, 11).PassThrough().Children(func() {
									ui.Icon(c, downIcon).Size(11, 11)
								})
							}
							ui.Text(c, h.label).FontSize(12.5).FontWeight(weight).MinWidth(0).SingleLine()
						})
						item.OnClick(func() {
							t.reading.outlineAt = h.offset + 1
							if t.isReading() || t.mode == splitMode {
								t.reading.reveal(h.offset)
							}
							if !t.isReading() {
								line := t.doc.source.Buffer.Snapshot().LineOf(h.offset)
								t.doc.source.ScrollTo(line)
							}
							c.Invalidate()
						})
					}
				})
			})
		})
}
