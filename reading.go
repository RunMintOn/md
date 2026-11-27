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
	previewViewport  ui.Rect
	doc              *parser.Document
	version          uint64
	headings         []heading
	find             readingFind
	outlineAt        int // Clicked heading, held until the document scrolls.
	outlineY         float64
	outlinePending   bool
	previewSection   int
	previewActive    int
	target           int
	pending          bool
	previewAnchor    int
	previewAnchorTop float32
	alignPreview     bool
	alignY           *float32
	matchColor       ui.Color
	splitFind        splitFind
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
		r.outlineAt, r.outlinePending = 0, false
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
		if t.isReading() {
			bounds, viewport := el.Bounds(), r.previewViewport
			if bounds.W > 0 && viewport.H > 0 {
				if b.Kind == parser.Heading && bounds.Y <= viewport.Y+48 {
					r.previewSection = max(r.previewSection, start)
				}
				if r.outlinePending && start+1 == r.outlineAt {
					y := min(t.scroll.MaxY, max(0, t.scroll.Y+bounds.Y-viewport.Y-18))
					r.alignY, r.outlineY, r.outlinePending = &y, float64(y), false
				} else if r.alignPreview && start == r.previewAnchor {
					y := max(0, t.scroll.Y+bounds.Y-viewport.Y-previewTopInset-r.previewAnchorTop)
					r.alignY, r.alignPreview = &y, false
				}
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

func (t *tab) sourceOffsetAt(y float64) int {
	e := &t.doc.source
	lines := e.Buffer.Snapshot()
	after := sort.Search(lines.LineCount(), func(i int) bool { return e.LineTop(i) > y })
	return lines.LineStart(max(0, after-1))
}

func (t *tab) topSourceOffset() int {
	y := t.doc.source.ScrollY()
	if y == 0 {
		return 0
	}
	offset := t.sourceOffsetAt(y)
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

func outlineWidth(window float32) float32 { return min(218, max(116, window*.205)) }

var outlineChevron = lineIcon(`<path d="m11 7-5 5 5 5m7-10-5 5 5 5"/>`)

func (t *tab) updatePreviewOutline(c *ui.Context) {
	r := &t.reading
	if r.previewSection != r.previewActive || r.alignY != nil {
		r.previewActive = r.previewSection
		c.Invalidate()
	}
}

func (t *tab) activeHeading() int {
	r := &t.reading
	e := &t.doc.source
	y := e.ScrollY()
	if t.isReading() {
		y = float64(t.scroll.Y)
	}
	if r.outlineAt != 0 {
		if r.outlinePending || r.alignY != nil || r.outlineY == y {
			return r.outlineAt - 1
		}
		r.outlineAt = 0
	}
	if len(r.headings) == 0 {
		return -1
	}
	if t.isReading() {
		if r.previewActive < 0 {
			return r.headings[0].offset
		}
		return r.previewActive
	}
	at := t.sourceOffsetAt(y + 48)
	i := sort.Search(len(r.headings), func(i int) bool { return r.headings[i].offset > at })
	return r.headings[max(0, i-1)].offset
}

func (t *tab) jumpToHeading(h heading) {
	r, e := &t.reading, &t.doc.source
	r.outlineAt = h.offset + 1
	if t.isReading() {
		r.alignPreview, r.pending, r.outlinePending = false, false, true
		return
	}
	line := e.Buffer.Snapshot().LineOf(h.offset)
	e.SetScrollY(e.LineTop(line) - 18)
	r.outlineY = e.ScrollY()
	if t.mode == splitMode {
		r.reveal(h.offset)
	}
}

func (a *application) outlineView(c *ui.Context, t *tab, width float32) {
	theme := c.Theme()
	ui.Column(c.Key("outline-panel")).Width(width).Shrink(0).FillHeight().Padding(1, 0, 0, 0).
		Children(func() {
			ui.Row(c.Key("outline-head")).Height(paperHeadHeight).Shrink(0).AlignItems(ui.Center).Children(func() {
				tip := "Expand outline"
				if a.outline {
					tip = "Collapse outline"
				}
				btn := quietButton(c.Key("outline"), "Outline", false).Size(28, 28).Tooltip(tip).KeepFocus().
					Role(ui.RoleToggleButton).Expanded(a.outline).Checked(a.outline)
				btn.Children(func() {
					icon := ui.Icon(c, outlineChevron).Size(17, 17)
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
			active := t.activeHeading()
			top := 6
			for _, h := range headings {
				top = min(top, h.level)
			}
			ui.Scroll(c).Fill().Children(func() {
				ui.Column(c).FillWidth().Children(func() {
					for _, h := range headings {
						indent := 8 + min(float32(h.level-top)*12, max(0, width-88))
						item := quietButton(c.Key(h.offset), h.label, false).FillWidth().MinWidth(0).
							Height(28).Justify(ui.Start).Padding(0, 6, 0, indent).KeepFocus()
						weight := 400
						if h.offset == active {
							weight = 600
							item.Current(ui.CurrentLocation).Background(theme.Accent.Alpha(.11)).TextColor(theme.Text)
						}
						item.Children(func() {
							if h.offset == active {
								ui.Box(c.Key("current-section")).Absolute().Left(1).Top(6).Bottom(6).Width(2).
									Radius(1).Background(theme.Focus).PassThrough()
							}
							ui.Text(c, h.label).FontSize(13).FontWeight(weight).MinWidth(0).SingleLine()
						})
						item.OnClick(func() {
							t.jumpToHeading(h)
							c.Invalidate()
						})
					}
				})
			})
		})
}
