import pathlib
import shutil
import subprocess

from mygo_views import patch_diff, patch_inline_images

subprocess.run(["go", "mod", "download", "github.com/egoist/mygo"], check=True)
module = pathlib.Path(subprocess.check_output(
    ["go", "list", "-m", "-f", "{{.Dir}}", "github.com/egoist/mygo"],
    text=True,
).strip())
build = pathlib.Path(".build").resolve()
local = build / "mygo"
shutil.copytree(module, local, dirs_exist_ok=True, copy_function=shutil.copyfile)
target = local / "ui/editor/diffview.go"
source = target.read_text()
before = "readOnly: old || !d.Editable"
if source.count(before) != 1:
    raise SystemExit("MyGo's Diff editor changed; review the two-sided editing patch.")
target.write_text(source.replace(before, "readOnly: !d.Editable"))
target = local / "ui/editor/lexers.go"
source = target.read_text().replace(
    """		if h <= 6 && (h == len(trimmed) || trimmed[h] == ' ' || trimmed[h] == '\\t') {
			out.add(n, TokenHeading)""",
    """		if h <= 6 && (h == len(trimmed) || trimmed[h] == ' ' || trimmed[h] == '\\t') {
			out.add(indent, TokenText)
			out.add(indent+h, TokenPunctuation)
			out.add(n, TokenHeading)""",
).replace(
    "			out.add(i+run+end+run, TokenCode)",
    """			out.add(i+run, TokenPunctuation)
			out.add(i+run+end, TokenCode)
			out.add(i+run+end+run, TokenPunctuation)""",
).replace(
    """			out.add(start, TokenText)
			out.add(close+1, TokenLink)""",
    """			out.add(start, TokenText)
			out.add(i+1, TokenPunctuation)
			out.add(close, TokenLink)
			out.add(close+1, TokenPunctuation)""",
).replace(
    """				if end := strings.IndexByte(line[i:], q); end >= 0 {
					out.add(i+end+1, TokenString)""",
    """				if end := strings.IndexByte(line[i:], q); end >= 0 {
					out.add(i+1, TokenPunctuation)
					out.add(i+end, TokenLink)
					out.add(i+end+1, TokenPunctuation)""",
)
target.write_text(source)
target = local / "ui/editor/view.go"
source = target.read_text().replace(
    "\tinlays []inlay",
    "\tinlays []inlay\n\tsyntaxMasks []SyntaxMask",
).replace(
    "\tsegInlay\n",
    "\tsegInlay\n\tsegMask\n",
).replace(
    """	inl := v.inlaysIn(l.start, l.start+len(s))
	if strings.IndexByte(s, '\\t') < 0 && len(inl) == 0 {""",
    """	inl := v.inlaysIn(l.start, l.start+len(s))
	masks := v.syntaxMasksIn(l.start, l.start+len(s))
	if strings.IndexByte(s, '\\t') < 0 && len(inl) == 0 && len(masks) == 0 {""",
).replace(
    """	for i, r := range s {
		emitInlays(i)
		if r == '\\t' {""",
    """	for i, r := range s {
		if i < textFrom {
			continue
		}
		emitInlays(i)
		if len(masks) != 0 && masks[0].Start == l.start+i {
			m := masks[0]
			masks = masks[1:]
			flush(i)
			textFrom = m.End - l.start
			l.segs = append(l.segs, dispSeg{disp: b.Len(), from: i, to: textFrom, kind: segMask})
			b.WriteString(m.Display)
			col += utf8.RuneCountInString(m.Display)
			continue
		}
		if r == '\\t' {""",
).replace(
    """		case segTab:
			if col == s.from {""",
    """		case segMask:
			if s.from <= col && col < s.to {
				return s.disp
			}
			if col == s.to {
				return s.disp + segLen(l, i)
			}
		case segTab:
			if col == s.from {""",
).replace(
    "\tcase segTab:\n\t\tif d-s.disp",
    "\tcase segTab, segMask:\n\t\tif d-s.disp",
).replace(
    "|| len(v.inlaysIn(at, at+len(s))) > 0 {",
    "|| len(v.inlaysIn(at, at+len(s))) > 0 || len(v.syntaxMasksIn(at, at+len(s))) > 0 {",
)
target.write_text(source + "\n" + pathlib.Path("scripts/mygo-syntax-masks.go.txt").read_text())
target = local / "ui/markdown/view.go"
source = target.read_text()
source = source.replace(
    "\tBlock func(c *ui.Context, d *parser.Document, i int) bool",
    """\tBlock func(c *ui.Context, d *parser.Document, i int) bool
	// ObserveBlock receives each laid out block for app navigation.
	ObserveBlock func(*parser.Block, ui.Element)
	// DecorateSpans styles rendered text at its byte offset within a block.
	// Return nil to keep the original spans.
	DecorateSpans func(*parser.Block, int, []ui.Span) []ui.Span""",
)
source = source.replace(
    "\t\tst.fadeIn(el, b)",
    """		if st.o.ObserveBlock != nil {
			st.o.ObserveBlock(b, el)
		}
		st.fadeIn(el, b)""",
)
source = source.replace(
    "\tps := p.pieces\n\tvar el ui.Element",
    """	ps := p.pieces
	if decorate := st.o.DecorateSpans; decorate != nil {
		at := 0
		copied := false
		for k := range ps {
			spans := ps[k].spans
			if styled := decorate(st.doc.Block(i), at, spans); styled != nil {
				if !copied {
					ps = append([]piece(nil), ps...)
					copied = true
				}
				ps[k].spans = styled
			}
			for _, span := range spans {
				at += len(span.Text)
			}
		}
	}
	var el ui.Element""",
)
target.write_text(source)
target = local / "ui/markdown/code.go"
source = target.read_text().replace(
    """			for k := range cs.chunks {
				ch := &cs.chunks[k]
				el := ui.RichText(c, ch.spans...)""",
    """			at := 0
			for k := range cs.chunks {
				ch := &cs.chunks[k]
				spans := ch.spans
				if decorate := st.o.DecorateSpans; decorate != nil {
					if styled := decorate(st.doc.Block(b.Index), at, spans); styled != nil {
						spans = styled
					}
					for _, span := range ch.spans {
						at += len(span.Text)
					}
					at++ // newline between chunks
				}
				el := ui.RichText(c, spans...)""",
)
target.write_text(source)
patch_diff(local / "ui/editor")
patch_inline_images(local / "ui/markdown")
shutil.copyfile("go.mod", build / "editor.mod")
shutil.copyfile("go.sum", build / "editor.sum")
subprocess.run([
    "go", "mod", "edit", "-modfile=.build/editor.mod",
    f"-replace=github.com/egoist/mygo={local}",
], check=True)
