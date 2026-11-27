def replace(path, old, new, *, count=1):
    source = path.read_text()
    if source.count(old) != count:
        raise SystemExit(f"MyGo's {path.name} changed near {old.splitlines()[0]!r}.")
    path.write_text(source.replace(old, new))


def patch_line_images(editor, markdown):
    state = editor / "state.go"
    replace(state, "\tTextBackgrounds []TextBackground", """	TextBackgrounds []TextBackground
	// LineImages are previews placed below their lines of source.
	LineImages []LineImage""")
    replace(state, "textBgs: st.TextBackgrounds, diffBase:", "textBgs: st.TextBackgrounds, lineImages: st.LineImages, diffBase:")
    ed = editor / "editor.go"
    replace(ed, "\ttextBgs       []TextBackground", "\ttextBgs       []TextBackground\n\tlineImages    []LineImage")
    replace(ed, "\tview  view\n", "\tview  view\n\timages imageLayout\n")
    replace(editor / "display.go", "\tblockHeader\n", "\tblockHeader\n\tblockImage\n")
    paint = editor / "paint.go"
    replace(paint, """		blocks = ds.blocks()
	}
	v.heights.setHidden""", """		blocks = ds.blocks()
	} else {
		blocks = ed.images.update(ed.o.lineImages, ww, v.text.LineCount())
	}
	v.heights.setHidden""")
    replace(paint, "if ed.o.decor == nil || len(ed.view.heights.blocks) == 0 {", "if len(ed.view.heights.blocks) == 0 {")
    replace(paint, """	if ed.o.decor == nil {
		return
	}
	br := ui.Rect""", """	br := ui.Rect""")
    replace(paint, """	ed.o.decor.paintBlock(p, ed, b, br, top)""", """	if b.kind == blockImage {
		img := b.id.(blockPicture)
		br.X += ed.textX
		br.Y += imageGap
		br.W, br.H = img.width, br.H-2*imageGap
		p.Image(img.src, br, ui.Contain)
	} else if ed.o.decor != nil {
		ed.o.decor.paintBlock(p, ed, b, br, top)
	}""")

    img = markdown / "image.go"
    replace(img, """// imageEntry starts loading the image the first time a view needs it.
func (st *viewState) imageEntry(c *ui.Context, url string) *imageEntry {
	o := st.o""", """// Image returns the cached image and starts loading it if needed. The
// window is invalidated when loading finishes.
func (o *Options) Image(c *ui.Context, url string) ui.ImageSource {
	src, _ := o.imageEntry(c, url).result()
	return src
}

// CachedImage reads the image cache without starting a load.
func (o *Options) CachedImage(url string) ui.ImageSource {
	if v, ok := o.images.Load(url); ok {
		src, _ := v.(*imageEntry).result()
		return src
	}
	return nil
}

// imageEntry starts loading the image the first time a view needs it.
func (o *Options) imageEntry(c *ui.Context, url string) *imageEntry {""")
    replace(img, "st.imageEntry(c,", "st.o.imageEntry(c,", count=2)


def patch_line_number_width(editor):
    state = editor / "state.go"
    replace(state, "\tLineNumbers LineNumbers\n", """	LineNumbers LineNumbers
	// MinLineNumberDigits reserves room for at least this many digits.
	// Zero keeps the default of three.
	MinLineNumberDigits int
""")
    replace(state, "noInputMethod: st.NoInputMethod, minDigits: 3,", "noInputMethod: st.NoInputMethod, minDigits: minDigits,")
    replace(state, "\treturn options{\n\t\treadOnly: st.ReadOnly,", """	minDigits := st.MinLineNumberDigits
	if minDigits <= 0 {
		minDigits = 3
	}
	return options{
		readOnly: st.ReadOnly,""")


def patch_scroll_end(editor):
    state = editor / "state.go"
    replace(state, "\tNoScrollPastEnd bool\n", """	NoScrollPastEnd bool
	// ScrollEndViewportFraction keeps this fraction of the viewport above
	// the end of the content at the scroll limit, when scrolling past the
	// end is enabled. Zero lets the last display row reach the top.
	ScrollEndViewportFraction float64
""")
    replace(state, "scrollMargin: scrollMargin,", "scrollMargin: scrollMargin,\n\t\tscrollEndViewportFraction: st.ScrollEndViewportFraction,")
    ed = editor / "editor.go"
    replace(ed, "\tscrollPastEnd bool\n", "\tscrollPastEnd bool\n\tscrollEndViewportFraction float64\n")
    replace(ed, """	if ed.o.scrollPastEnd {
		return max(0, total-float64(ed.view.lineHeight))
	}
	return max(0, total-float64(ed.viewH))""", """	visible := float64(ed.viewH)
	if ed.o.scrollPastEnd {
		visible = max(float64(ed.view.lineHeight), visible*ed.o.scrollEndViewportFraction)
	}
	return max(0, total-visible)""")
    replace(ed, """	line := v.heights.lineAt(y)
	g := v.heights.geometry(line)
	if g.hidden {
		return v.text.LineEnd(line)
	}""", """	if ed.o.scrollPastEnd && y >= v.heights.total() {
		return v.text.Len()
	}
	line := v.heights.lineAt(y)
	g := v.heights.geometry(line)
	if g.hidden {
		return v.text.LineEnd(line)
	}""")


def patch_diff(editor):
    # An aligned hunk needs the pairing offset up front. Only painted
    # rows need their two lines tokenized and compared.
    model = editor / "diffmodel.go"
    source = model.read_text()
    start = source.index("// hunkWords is the inline diff")
    end = source.index("// alignBySimilarity", start)
    replace(model, source[start:end], """type wordPair struct {
	old, new []diffRange
}

// hunkWords holds the alignment and the inline diffs of rows drawn so far.
type hunkWords struct {
	offset int
	rows   map[int]wordPair // by paired old line
}

func (d *diffModel) pairing(i int, mode DiffInline) *hunkWords {
	h := d.hunks[i]
	key := wordKey{h.A0, h.A1, h.B0, h.B1, mode}
	if w, ok := d.words[key]; ok {
		return w
	}
	if d.words == nil {
		d.words = map[wordKey]*hunkWords{}
	}
	w := &hunkWords{}
	d.words[key] = w
	short, long := min(h.A1-h.A0, h.B1-h.B0), max(h.A1-h.A0, h.B1-h.B0)
	if mode != DiffInlineNone && short > 0 && short != long && short <= 4096/(long-short+1) {
		w.offset = alignBySimilarity(ropeLines(d.oldText, h.A0, h.A1), ropeLines(d.newText, h.B0, h.B1))
	}
	return w
}

func (d *diffModel) wordsAt(i, line int, old bool, mode DiffInline) []diffRange {
	h := d.hunks[i]
	if mode == DiffInlineNone || h.A0 == h.A1 || h.B0 == h.B1 {
		return nil
	}
	w := d.pairing(i, mode)
	offset := w.offset
	if h.A1-h.A0 > h.B1-h.B0 {
		offset = -offset
	}
	a, b := line, line-h.A0+h.B0+offset
	if !old {
		a, b = line-h.B0+h.A0-offset, line
	}
	if a < h.A0 || a >= h.A1 || b < h.B0 || b >= h.B1 {
		return nil
	}
	pair, ok := w.rows[a]
	if !ok {
		if d.oldText.LineEnd(a)-d.oldText.LineStart(a) <= 1000 &&
			d.newText.LineEnd(b)-d.newText.LineStart(b) <= 1000 {
			pair.old, pair.new = inlineDiff(d.oldText.Line(a), d.newText.Line(b), mode)
		}
		if w.rows == nil {
			w.rows = make(map[int]wordPair)
		}
		w.rows[a] = pair
	}
	if old {
		return pair.old
	}
	return pair.new
}

""")
    side = editor / "diffside.go"
    replace(side, """	w := d.model.wordsOf(i, d.Inline)
	if s.old {
		return w.oldWords[line]
	}
	return w.newWords[line]""", "	return d.model.wordsAt(i, line, s.old, d.Inline)")
    replace(side, "\twords := d.model.wordsOf(b.hunk, d.Inline)\n", "")
    replace(side, """		for _, pl := range lines {
			l := pl.l
			ov.colorsOf(l, &cc)""", """		for _, pl := range lines {
			l := pl.l
			words := d.model.wordsAt(b.hunk, pl.line, true, d.Inline)
			ov.colorsOf(l, &cc)""")
    replace(side, "range words.oldWords[pl.line]", "range words")

    layout = editor / "difflayout.go"
    replace(layout, "d.model.wordsOf(hi, d.Inline)", "d.model.pairing(hi, d.Inline)")
    replace(layout, '\t"sort"\n', '\t"sort"\n\t"strings"\n')
    replace(layout, """			for i := h.A0; i < h.A1; i++ {
				viewA.wrapLineNow(i)
			}
			for i := h.B0; i < h.B1; i++ {
				viewB.wrapLineNow(i)
			}""", """			viewA.wrapLinesNow(h.A0, h.A1)
			viewB.wrapLinesNow(h.B0, h.B1)""")
    replace(layout, "// wrapLineNow measures", """// wrapLinesNow measures plain lines in one rope traversal, without
// slicing each line from the rope or allocating a display layout for it.
func (v *view) wrapLinesNow(from, to int) {
	w := &v.heights.wraps
	if !w.on || w.known == len(w.extra) {
		return
	}
	if (v.hl != nil && v.styled) || len(v.inlays) > 0 || len(v.repls) > 0 {
		for i := from; i < to; i++ {
			v.wrapLineNow(i)
		}
		return
	}
	v.text.EachLine(from, to, func(i, _ int, s string) bool {
		if w.extra[i] == wrapUnknown {
			if l, ok := v.lines.m[i]; ok {
				w.set(i, len(l.rows))
			} else if strings.IndexByte(s, '\\t') >= 0 {
				v.wrapLineNow(i)
			} else {
				w.set(i, len(v.wrapBreaks(s, nil, false))+1)
			}
		}
		return true
	})
}

// wrapLineNow measures""")
    # Wrapping scans every pair of runes, including in large Diff pastes.
    view = editor / "view.go"
    replace(view, "if closing(r) || opening(prev) {", "if (r >= utf8.RuneSelf || prev >= utf8.RuneSelf) && (closing(r) || opening(prev)) {")
    replace(view, "func isWordRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }",
            """func isWordRune(r rune) bool {
	if r < utf8.RuneSelf {
		return r == '_' || '0' <= r && r <= '9' || 'a' <= r|32 && r|32 <= 'z'
	}
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}""")


def patch_diff_panes(editor):
    view = editor / "diffview.go"
    replace(view, "type DiffState struct {", """// DiffSplitDecoration adds room for the paper between and above the editors.
type DiffSplitDecoration struct {
	Gap, HeaderHeight float32
	FillerBackground  ui.Color
	Pane func(ui.Element)
	Header func(*ui.Context, DiffSide)
}

type DiffState struct {
	SplitDecoration *DiffSplitDecoration""")
    replace(view, """	// The old text on the left, as code reads left to right.
	row := ui.Row(c).Direction(ui.LeftToRight).Clip()
	row.Draw(func(p *ui.Painter, r ui.Rect) {""", """	// The old text on the left, as code reads left to right.
	decoration := d.SplitDecoration
	var header float32
	d.split.gap = 1
	row := ui.Row(c).Direction(ui.LeftToRight)
	if decoration == nil {
		row.Clip()
	} else {
		header = max(0, decoration.HeaderHeight)
		d.split.gap = max(1, decoration.Gap)
	}
	row.Draw(func(p *ui.Painter, r ui.Rect) {""")
    replace(view, "d.eds[i].layout(w[i], r.H, p.Scale())",
        "d.eds[i].layout(w[i], max(0, r.H-header), p.Scale())", count=2)
    replace(view, """			sides[i] = d.eds[i].build(c, b, o).Basis(0).FillHeight()
			if i == 0 {
				div = ui.Box(c).Key("diff divider").Width(1).Shrink(0).FillHeight()
			}""", """			if decoration == nil {
				sides[i] = d.eds[i].build(c, b, o).Basis(0).FillHeight()
			} else {
				pane := ui.Column(c.Key(i)).FillHeight().Basis(0).MinWidth(0)
				if decoration.Pane != nil {
					decoration.Pane(pane)
				}
				sides[i] = pane.Children(func() {
					if header > 0 {
						ui.Column(c).FillWidth().Height(header).Shrink(0).Children(func() {
							if decoration.Header != nil {
								decoration.Header(c, DiffSide(i))
							}
						})
					}
					d.eds[i].build(c, b, o).FillWidth().Grow(1).MinHeight(0)
				})
			}
			if i == 0 {
				div = ui.Box(c).Key("diff divider").Width(d.split.gap).Shrink(0).FillHeight()
			}""")
    replace(view, """		d.buildSeparators(c, ct)
		d.buildBars(c, 0, 1)""", """		if decoration == nil {
			d.buildSeparators(c, ct)
			d.buildBars(c, 0, 1)
		} else {
			ui.Box(c).Absolute().Left(0).Right(0).Top(header).Bottom(0).
				PassThrough().Clip().Children(func() {
					d.buildSeparators(c, ct)
					d.buildBars(c, 0, 1)
				})
		}""")
    replace(view, "row.Height(float32(max(d.eds[0].view.heights.total(), d.eds[1].view.heights.total())))",
        "row.Height(header + float32(max(d.eds[0].view.heights.total(), d.eds[1].view.heights.total())))")
    replace(view, "type diffSplit struct {\n", "type diffSplit struct {\n\tgap float32\n")
    replace(view, "free := w - 1", "free := w - max(1, s.gap)")
    replace(view, "room := max(d.split.width-1, 0)", "room := max(d.split.width-d.split.gap, 0)")
    replace(view, "	handle := ui.Box(c).Key(\"diff divider handle\")",
        "	grip = max(grip, d.split.gap)\n	handle := ui.Box(c).Key(\"diff divider handle\")")
    replace(view, "handle.Left(shown - (grip-1)/2)", "handle.Left(shown - (grip-d.split.gap)/2)")
    replace(view, "	div.Background(line)", """	if d.SplitDecoration == nil {
		div.Background(line)
	} else if held || handle.Hovered() {
		div.Draw(func(p *ui.Painter, r ui.Rect) {
			x := r.X + r.W/2
			p.Line(x, r.Y+4, x, r.Y+r.H-4, 1, t.Accent)
		})
	}""")
    replace(editor / "diffparts.go", "// Font is the viewer's font, and Theme its colors.",
        """// OriginalWidth is the original pane's width in a split diff.
func (s *DiffSeparator) OriginalWidth() float32 { return s.oldWidth }

// Font is the viewer's font, and Theme its colors.""")
    replace(editor / "diffside.go", "\t\t// A filler: hatched at -45°",
        """		if decoration := s.d.SplitDecoration; decoration != nil && decoration.FillerBackground.A > 0 {
			p.Fill(r, decoration.FillerBackground, 0)
			return
		}
		// A filler: hatched at -45°""")


def patch_editor_paint(editor):
    state = editor / "state.go"
    replace(state, "\t// RenderFindBar, RenderGoToLine", """	// GutterActiveLine moves the current-line indicator out of the text.
	GutterActiveLine bool
	// TextInset is the minimum body inset on each side, in DIPs.
	TextInset float32
	// RoundedSelection softens the background of selected text.
	RoundedSelection bool
	// SmoothCaret eases only the painted caret, never its logical position.
	SmoothCaret bool

	// RenderFindBar, RenderGoToLine""")
    replace(state, "\t\tplaceholder: st.Placeholder,",
        """		gutterActiveLine: st.GutterActiveLine, textInset: st.TextInset,
		roundedSelection: st.RoundedSelection, smoothCaret: st.SmoothCaret,
		placeholder: st.Placeholder,""")
    replace(state, "type TextBackground struct {\n\tStart, End int\n\tColor      ui.Color\n}", """type TextBackground struct {
	Start, End int
	Color      ui.Color
	Rounded    bool
}""")
    replace(editor / "editor.go", "\t// The parts' render functions", """	gutterActiveLine bool
	textInset        float32
	roundedSelection bool
	smoothCaret      bool
	// The parts' render functions""")
    replace(editor / "editor.go", "\t// barStyle is how", """	caretMotion caretMotion
	// barStyle is how""")
    paint = editor / "paint.go"
    replace(paint, "\tcaretsOn    bool", """	caretsOn    bool
	glideCaret  bool
	caretTarget ui.Rect""")
    replace(paint, "\ted.textX = ed.gutterW + pad", "\ted.textX = max(ed.gutterW+pad, ed.o.textInset)")
    replace(paint, "ww := w - ed.textX - ed.trackWidth() - 4",
        "ww := w - ed.textX - max(ed.trackWidth()+4, ed.o.textInset)")
    replace(paint, "\ted.paintBlocks(p, r, &f)", """	// A primary press starts a selection gesture before placing its caret.
	// Let that caret glide until the gesture actually extends the selection.
	f.glideCaret = ed.o.smoothCaret && ed.o.cursorShape == CursorBar && ed.focused &&
		len(ed.sels) == 1 && ed.sels[0].empty() && !ed.markedActive && !ed.scrollbar.active &&
		(!ed.gesture.active || ed.gesture.mode == 0 && !ed.gesture.add) &&
		!p.Preferences().ReduceMotion
	ed.paintBlocks(p, r, &f)""")
    replace(paint, "\t\ted.paintLines(p, r, &f)", """		ed.paintLines(p, r, &f)
		ed.paintMovingCaret(p, &f)""")
    replace(paint, """		if active && !lineSelected {
			p.Fill(ui.Rect{X: textRect.X, Y: y, W: textRect.W, H: lh}, ct.ActiveLine, 0)
		}""", """		if active && !lineSelected {
			if !ed.o.gutterActiveLine {
				p.Fill(ui.Rect{X: textRect.X, Y: y, W: textRect.W, H: lh}, ct.ActiveLine, 0)
			} else if !ed.numbersOn() && ed.caretInRow(l, ri) {
				h := min(12, lh-2)
				p.Fill(ui.Rect{X: r.X + max(ed.gutterW, ed.textX - 6), Y: y + (lh-h)/2, W: 2, H: h}, ct.ActiveLineNumber.Alpha(.7), 1)
			}
		}""")
    replace(paint, "if active && ed.o.decor == nil {\n\t\t\t\t\t\tcol = ct.ActiveLineNumber",
        "if active && ed.o.decor == nil && (!ed.o.gutterActiveLine || ed.o.activeLine) {\n\t\t\t\t\t\tcol = ct.ActiveLineNumber")
    replace(paint, "\t\t\ted.fillRange(p, f, l, row, ox, y, l.toDisp(a, false), l.toDisp(z, false), b.Color, 0)", """			da, dz := l.toDisp(a, false), l.toDisp(z, false)
			if b.Rounded {
				ed.paintSoftSelection(p, f, l, row, ox, y, da, dz, b.Color, false)
			} else {
				ed.fillRange(p, f, l, row, ox, y, da, dz, b.Color, 0)
			}""")
    replace(paint, """			ed.fillRange(p, f, l, row, ox, y, da, db, selColor, 0)
			// Past the end of the line, the newline.
			if s.end() > l.start+len(l.text) && ri == len(l.rows)-1 {""", """			newline := s.end() > l.start+len(l.text) && ri == len(l.rows)-1
			if ed.o.roundedSelection {
				ed.paintSoftSelection(p, f, l, row, ox, y, da, db, selColor, newline)
				continue
			}
			ed.fillRange(p, f, l, row, ox, y, da, db, selColor, 0)
			// Past the end of the line, the newline.
			if newline {""")
    replace(paint, "\t\tif f.caretsOn {", "\t\tif f.caretsOn || f.glideCaret {")
    replace(paint, """					p.Fill(ui.Rect{X: x - 1, Y: y, W: 2, H: lh}, ct.Cursor, 0)""",
        """					if ed.o.smoothCaret {
						h := min(lh, l.ascent+l.descent+2)
						r := ui.Rect{X: x - .75, Y: y + (lh-h)/2, W: 1.5, H: h}
						if f.glideCaret {
							f.caretTarget = r
						} else {
							p.Fill(r, ct.Cursor, .75)
						}
					} else {
						p.Fill(ui.Rect{X: x - 1, Y: y, W: 2, H: lh}, ct.Cursor, 0)
					}""")
    replace(paint, "// caretWidth returns", """func (ed *editor) caretInRow(l *lineLayout, ri int) bool {
	for _, s := range ed.sels {
		if s.head >= l.start && s.head <= l.start+len(l.text) &&
			l.rowOf(l.toDisp(s.head-l.start, true), s.head > s.anchor) == ri {
			return true
		}
	}
	return false
}

func (ed *editor) paintSoftSelection(p *ui.Painter, f *frame, l *lineLayout, row *rowLayout, ox, y float32, a, b int, col ui.Color, newline bool) {
	f.rects = f.rects[:0]
	if a < b {
		f.rects = ed.view.rangeRects(l, row, a, b, f.rects)
	}
	if newline {
		f.rects = append(f.rects, ui.Rect{X: row.indent + row.width, W: ed.view.charWidth * .6})
	}
	f.rects = mergeRects(f.rects)
	h := min(l.rowHeight-2, l.ascent+l.descent+2)
	if h <= 0 {
		return
	}
	for _, r := range f.rects {
		p.Fill(ui.Rect{X: ox + r.X, Y: y + (l.rowHeight-h)/2, W: r.W, H: h}, col, min(4, r.W/2))
	}
}

type caretMotion struct {
	view, from, to ui.Rect
	x, y           float64
	textX          float32
	start          time.Time
}

const caretEaseTime = 75 * time.Millisecond

func (g *caretMotion) position(now time.Time) ui.Rect {
	u := min(1, max(0, float32(now.Sub(g.start))/float32(caretEaseTime)))
	u = 1 - (1-u)*(1-u)*(1-u)
	return ui.Rect{X: g.from.X + (g.to.X-g.from.X)*u, Y: g.from.Y + (g.to.Y-g.from.Y)*u,
		W: g.to.W, H: g.from.H + (g.to.H-g.from.H)*u}
}

func (ed *editor) paintMovingCaret(p *ui.Painter, f *frame) {
	g, target := &ed.caretMotion, f.caretTarget
	if !f.glideCaret || target.H == 0 {
		*g = caretMotion{}
		return
	}
	now, r := p.Now(), target
	if g.to.H == 0 || g.view != ed.r || g.x != float64(ed.scrollX) || g.y != ed.scrollY || g.textX != ed.textX {
		*g = caretMotion{view: ed.r, from: target, to: target, x: float64(ed.scrollX), y: ed.scrollY, textX: ed.textX}
	} else {
		if g.to != target {
			g.from, g.to, g.start = g.position(now), target, now
		}
		if now.Sub(g.start) < caretEaseTime {
			r = g.position(now)
			if f.caretsOn {
				p.AnimationFrame()
			}
		}
	}
	if f.caretsOn {
		p.Fill(r, ed.theme.Cursor, .75)
	}
}

// caretWidth returns""")


def patch_color_well(ui):
    replace(ui / "api_gen.go", "func ColorWell(c *Context, color *Color) Element {",
        "func ColorWell(c *Context, color *Color, opaque ...bool) Element {")
    replace(ui / "api_gen.go", "coreColorWell(_ctx, color)", "coreColorWell(_ctx, color, opaque...)")
    picker = ui / "colorpicker.go"
    replace(picker, "func coreColorWell(c *context, color *Color) *node {",
        "func coreColorWell(c *context, color *Color, opaque ...bool) *node {")
    replace(picker, "picker := coreColorPicker(c, color)", "picker := coreColorPicker(c, color, opaque...)")
    replace(picker, "func coreColorPicker(c *context, color *Color) *node {",
        "func coreColorPicker(c *context, color *Color, opaque ...bool) *node {\n\tnoAlpha := len(opaque) > 0 && opaque[0]")
    replace(picker, "\tset := func(x hsva) {", """	set := func(x hsva) {
		if noAlpha {
			x.a = 1
		}""")
    source = picker.read_text()
    start = source.index("\t\topaque := hsva{x.h, x.s, x.v, 1}.color()")
    end = source.index("\t\t// The color, and its hex.", start)
    before = source[start:end]
    replace(picker, before, "\t\tif !noAlpha {\n" + "".join(
        "\t" + line if line.strip() else line for line in before.splitlines(keepends=True)
    ).rstrip() + "\n\t\t}\n")


def patch_paper_find(editor, markdown):
    state = editor / "state.go"
    replace(state, "\tRenderFindBar     func(c *ui.Context, bar ui.Element, f *FindBar)",
        """	// ExternalFindBar leaves placement of the find bar to BuildFindBar.
	ExternalFindBar   bool
	RenderFindBar     func(c *ui.Context, bar ui.Element, f *FindBar)""")
    replace(state, "renderFindBar: st.RenderFindBar,",
        "externalFindBar: st.ExternalFindBar, renderFindBar: st.RenderFindBar,")
    replace(editor / "editor.go", "\trenderFindBar     func(*ui.Context, ui.Element, *FindBar)",
        "\texternalFindBar   bool\n\trenderFindBar     func(*ui.Context, ui.Element, *FindBar)")
    replace(editor / "build.go", "if ed.find.open {\n\t\ted.buildFindBar(c)",
        "if ed.find.open && !ed.o.externalFindBar {\n\t\ted.buildFindBar(c)")
    replace(editor / "paint.go", "if ed.find.open && findBarSize",
        "if ed.find.open && !ed.o.externalFindBar && findBarSize")
    replace(editor / "parts.go", """func (ed *editor) buildFindBar(c *ui.Context) {
	f := &ed.find
	f.update(ed)
	t := c.Theme()""", """func (ed *editor) buildFindBar(c *ui.Context) {
	t := c.Theme()""")
    replace(editor / "parts.go", """	f.builtW = ed.fitWidth()
	render := ed.o.renderFindBar""", """	ed.find.builtW = ed.fitWidth()
	ed.drawFindBar(c, bar, ed.o.renderFindBar)
}

// FindOpen reports whether the editor is currently finding or replacing.
func (st *State) FindOpen() bool { return st.ed.find.open }

// BuildFindBar builds the editor's finder into a toolbar outside View.
func (st *State) BuildFindBar(c *ui.Context, bar ui.Element, render func(*ui.Context, ui.Element, *FindBar)) {
	st.ensure()
	if st.ed.find.open {
		st.ed.drawFindBar(c, bar.Role(ui.RoleToolbar), render)
	}
}

func (ed *editor) drawFindBar(c *ui.Context, bar ui.Element, render func(*ui.Context, ui.Element, *FindBar)) {
	f := &ed.find
	f.update(ed)""")
    replace(editor / "find.go", "// maxMatches bounds", """// CurrentFindMatch is the current source-byte range after the finder was built.
func (st *State) CurrentFindMatch() (Selection, bool) {
	f := &st.ed.find
	if !f.open || f.current >= len(f.matches) {
		return Selection{}, false
	}
	m := f.matches[f.current]
	return Selection{Anchor: m.start, Head: m.end}, true
}

// VisitFindMatches visits the source-byte ranges intersecting [start, end)
// after the finder was built.
func (st *State) VisitFindMatches(start, end int, visit func(match Selection, current bool)) {
	f := &st.ed.find
	if !f.open {
		return
	}
	i := sort.Search(len(f.matches), func(i int) bool { return f.matches[i].end > start })
	for ; i < len(f.matches) && f.matches[i].start < end; i++ {
		m := f.matches[i]
		visit(Selection{Anchor: m.start, Head: m.end}, i == f.current)
	}
}

// maxMatches bounds""")
    view = markdown / "view.go"
    replace(view, "\tDecorateSpans func(*parser.Block, int, []ui.Span) []ui.Span",
        """	DecorateSpans func(*parser.Block, int, []ui.Span) []ui.Span
	// DecorateSourceSpan styles a text span by its original Markdown byte range.
	// Exact means a byte-for-byte mapping. Return nil to retain the span.
	DecorateSourceSpan func(span ui.Span, start, end int, exact bool) []ui.Span""")
    replace(view, "\tvar el ui.Element\n\tswitch {\n\tcase len(ps) == 0:", """	if decorate := st.o.DecorateSourceSpan; decorate != nil {
		// The original spans and their source marks are one-to-one.
		at := 0
		copied := false
		for k := range ps {
			var styled []ui.Span
			for j, span := range ps[k].spans {
				m := p.marks[at]
				at++
				if out := decorate(span, m.src, m.end, m.exact); out != nil {
					if styled == nil {
						styled = append([]ui.Span{}, ps[k].spans[:j]...)
					}
					styled = append(styled, out...)
				} else if styled != nil {
					styled = append(styled, span)
				}
			}
			if styled != nil {
				if !copied {
					ps = append([]piece(nil), ps...)
					copied = true
				}
				ps[k].spans = styled
			}
		}
	}
	var el ui.Element
	switch {
	case len(ps) == 0:""")
    replace(view, "if decorate := st.o.DecorateSpans; decorate != nil {",
        "if decorate := st.o.DecorateSpans; decorate != nil && st.o.DecorateSourceSpan == nil {")
    code = markdown / "code.go"
    replace(code, '\t"time"\n', '\t"strings"\n\t"time"\n')
    replace(code, """				el := ui.RichText(c, spans...)
				if !st.o.WrapCode""", """				if st.o.DecorateSourceSpan != nil && ch.n > 0 {
					spans = st.decorateCodeSource(b.Index, k*chunkLines, ch.spans)
				}
				el := ui.RichText(c, spans...)
				if !st.o.WrapCode""")
    replace(code, "// highlight tokenizes", """func (st *viewState) decorateCodeSource(block, line int, spans []ui.Span) []ui.Span {
	text, start := st.doc.Line(block, line)
	exact := strings.HasPrefix(st.doc.Source()[start:], text)
	var styled []ui.Span
	for i, span := range spans {
		var out []ui.Span
		if span.Text == "\\\\n" {
			line++
			text, start = st.doc.Line(block, line)
			exact = strings.HasPrefix(st.doc.Source()[start:], text)
		} else if exact {
			end := start + len(span.Text)
			out = st.o.DecorateSourceSpan(span, start, end, true)
			start = end
		}
		if out != nil {
			if styled == nil {
				styled = append([]ui.Span{}, spans[:i]...)
			}
			styled = append(styled, out...)
		} else if styled != nil {
			styled = append(styled, span)
		}
	}
	if styled != nil {
		return styled
	}
	return spans
}

// highlight tokenizes""")


def patch_inline_images(markdown):
    image = markdown / "image.go"
    replace(image, """// image returns the image at url once loaded, starting to load it the
// first time.
func (st *viewState) image(c *ui.Context, url string) ui.ImageSource {""", """// imageEntry starts loading the image the first time a view needs it.
func (st *viewState) imageEntry(c *ui.Context, url string) *imageEntry {""")
    replace(image, """	e.mu.Lock()
	defer e.mu.Unlock()
	return e.src
}""", """	return e
}

func (e *imageEntry) result() (ui.ImageSource, bool) {
	if e == nil {
		return nil, true
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.src, e.done
}

func (st *viewState) inlineImageWidth(b *parser.Block, width float32) float32 {
	for p := b.Parent; p > 0; p = st.doc.Block(p).Parent {
		switch st.doc.Block(p).Kind {
		case parser.Quote:
			width -= st.th.QuoteBarWidth + st.th.em(0.85)
		case parser.List:
			width -= st.th.em(st.th.ListIndent)
		}
	}
	if b.Kind == parser.TableCell {
		width = min(width, st.th.em(st.th.TableMaxColumn))
	}
	return max(1, width)
}

func (st *viewState) inlineImage(c *ui.Context, url string, width float32) (InlineObject, *imageEntry) {
	e := st.imageEntry(c, url)
	src, done := e.result()
	if !done {
		return InlineObject{}, e
	}
	w, h := ui.ImageSize(src)
	if w <= 0 || h <= 0 {
		return InlineObject{}, nil
	}
	scale := min(1, width/w)
	return InlineObject{Width: w*scale, Height: h*scale, Draw: func(p *ui.Painter, r ui.Rect) {
		p.Image(src, r, ui.Contain)
	}}, nil
}""")
    replace(image, "src := st.image(c, n.Dest)", "src, _ := st.imageEntry(c, n.Dest).result()")

    spans = markdown / "spans.go"
    replace(spans, "	objects []mathObject", "	objects []inlineObject\n	waitingImages []*imageEntry")
    replace(spans, """// mathObject is math within a paragraph that Options.InlineMath made an
// object of: its rune, the source of the math, delimiters included, and
// how it draws. A link's icon (Options.LinkIcon) is one with no source.
type mathObject struct {""", """// inlineObject maps a drawn object to its rune and range in the source.
// A link's icon has no source.
type inlineObject struct {""")
    replace(spans, """	// objects are its math drawn by the app, in order: a slice of each
	// build's own, which the view's drawing keeps.""", """	// objects holds images, math and link icons in rune order.""")
    replace(spans, "mathObject{rune: p.runes, src: n.Start, end: n.Start", "inlineObject{rune: p.runes, src: n.Start, end: n.Start")
    replace(spans, "	math func(tex string, size float32) (InlineObject, bool)", """	math func(tex string, size float32) (InlineObject, bool)
	image func(url string) (InlineObject, *imageEntry)""")
    replace(spans, """			// Images within text show their description; a paragraph of
			// images alone shows the images (see imagesOnly).""", """			if !n.Pending {
				obj, waiting := sb.image(n.Dest)
				if waiting != nil {
					sb.p.waitingImages = append(sb.p.waitingImages, waiting)
				}
				if sb.addObject(n, obj, sb.th.FontSize, link) {
					continue
				}
			}""")
    replace(spans, """	if !ok || !(o.Width > 0) {
		return false
	}
	p := sb.p
	p.objects = append(p.objects, mathObject{""", """	return ok && sb.addObject(n, o, size, link)
}

func (sb *spanBuilder) addObject(n *parser.Inline, o InlineObject, size float32, link int) bool {
	if !(o.Width > 0) {
		return false
	}
	p := sb.p
	p.objects = append(p.objects, inlineObject{""")

    view = markdown / "view.go"
    replace(view, "\tLoadImage func(url string) (ui.ImageSource, error)", """	LoadImage func(url string) (ui.ImageSource, error)
	// InlineImageWidth limits images within text to the available width.
	// Zero uses the window width.
	InlineImageWidth float32""")
    replace(view, "	p          para\n}", "	p          para\n	imageWidth float32\n}")
    replace(view, "func (st *viewState) para(i int, base spanStyle) *para {", """func (st *viewState) para(c *ui.Context, i int, base spanStyle) *para {""")
    replace(view, """	if pc.ok && pc.start == b.Start && pc.end == b.End && pc.kind == b.Kind && pc.rev == b.Revision() && pc.base == base && !pc.p.fading && !fading && !b.Healed() && st.sameResolved(i, &pc.p) {""", """	width := st.o.InlineImageWidth
	if width <= 0 {
		width, _ = c.Size()
	}
	loaded := slices.ContainsFunc(pc.p.waitingImages, func(e *imageEntry) bool {
		_, done := e.result()
		return done
	})
	if pc.ok && pc.start == b.Start && pc.end == b.End && pc.kind == b.Kind && pc.rev == b.Revision() && pc.base == base && pc.imageWidth == width && !loaded && !pc.p.fading && !fading && !b.Healed() && st.sameResolved(i, &pc.p) {""")
    replace(view, "\tsb.build(&pc.p, base)", """	pc.imageWidth = width
	sb.image = func(url string) (InlineObject, *imageEntry) {
		return st.inlineImage(c, url, st.inlineImageWidth(b, width))
	}
	sb.build(&pc.p, base)
	sb.image = nil""")
    replace(view, "p := st.para(i, base)", "p := st.para(c, i, base)")
    replace(view, "func(o mathObject, at int)", "func(o inlineObject, at int)")
    replace(markdown / "table.go", "p := st.para(cell, s)", "p := st.para(c, cell, s)")
    copy = markdown / "copy.go"
    replace(copy, "// math drawn as objects, as $x_i$, in place of their characters, and", "// inline images and math in place of their replacement characters, and")
    replace(copy, "func(o mathObject, r int)", "func(o inlineObject, r int)", count=2)
