def replace(path, old, new, *, count=1):
    source = path.read_text()
    if source.count(old) != count:
        raise SystemExit(f"MyGo's {path.name} changed near {old.splitlines()[0]!r}.")
    path.write_text(source.replace(old, new))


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
