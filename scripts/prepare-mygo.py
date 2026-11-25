import os
import pathlib
import shutil
import stat
import subprocess

from mygo_views import patch_diff, patch_inline_images, replace

subprocess.run(["go", "mod", "download", "github.com/egoist/mygo"], check=True)
module = pathlib.Path(subprocess.check_output(
    ["go", "list", "-m", "-f", "{{.Dir}}", "github.com/egoist/mygo"],
    text=True,
).strip())
build = pathlib.Path(".build").resolve()
local = build / "mygo"
if local.is_dir():
    # A module copy has read-only directories. Clear it before copying so
    # new files can be added and removed upstream files cannot linger.
    for root, _, _ in os.walk(local):
        directory = pathlib.Path(root)
        directory.chmod(directory.stat().st_mode | stat.S_IWUSR)
    shutil.rmtree(local)
shutil.copytree(module, local, copy_function=shutil.copyfile)
target = local / "ui/editor/diffview.go"
replace(target, "readOnly: old || !d.Editable", "readOnly: !d.Editable")
target = local / "ui/editor/lexers.go"
replace(target,
    """		if h <= 6 && (h == len(trimmed) || trimmed[h] == ' ' || trimmed[h] == '\\t') {
			out.add(n, TokenHeading)""",
    """		if h <= 6 && (h == len(trimmed) || trimmed[h] == ' ' || trimmed[h] == '\\t') {
			if indent > 0 {
				out.add(indent, TokenText)
			}
			out.add(indent+h, TokenPunctuation)
			out.add(n, TokenHeading)""",
)
replace(target,
    "			out.add(i+run+end+run, TokenCode)",
    """			out.add(i+run, TokenPunctuation)
			out.add(i+run+end, TokenCode)
			out.add(i+run+end+run, TokenPunctuation)""",
)
replace(target,
    """			out.add(start, TokenText)
			out.add(close+1, TokenLink)""",
    """			out.add(start, TokenText)
			out.add(i+1, TokenPunctuation)
			out.add(close, TokenLink)
			out.add(close+1, TokenPunctuation)""",
)
replace(target,
    """				if end := strings.IndexByte(line[i:], q); end >= 0 {
					out.add(i+end+1, TokenString)""",
    """				if end := strings.IndexByte(line[i:], q); end >= 0 {
					out.add(i+1, TokenPunctuation)
					out.add(i+end, TokenLink)
					out.add(i+end+1, TokenPunctuation)""",
)
# The tokenizer test describes both upstream and our deliberate token split.
replace(local / "ui/editor/syntax_test.go",
    "heading(# Title) / text(Some)em(*em*)text(and)strong(**strong**)code(`code`)link([link])str((url))",
    "punct(#)heading(Title) / text(Some)em(*em*)text(and)strong(**strong**)punct(`)code(code)punct(`)punct([)link(link)punct(]()link(url)punct())",
)
target = local / "ui/markdown/view.go"
replace(target,
    "\tBlock func(c *ui.Context, d *parser.Document, i int) bool",
    """\tBlock func(c *ui.Context, d *parser.Document, i int) bool
	// ObserveBlock receives each laid out block for app navigation.
	ObserveBlock func(*parser.Block, ui.Element)
	// DecorateSpans styles rendered text at its byte offset within a block.
	// Return nil to keep the original spans.
	DecorateSpans func(*parser.Block, int, []ui.Span) []ui.Span""",
)
replace(target,
    "\t\tst.fadeIn(el, b)",
    """		if st.o.ObserveBlock != nil {
			st.o.ObserveBlock(b, el)
		}
		st.fadeIn(el, b)""",
)
replace(target,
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
target = local / "ui/markdown/code.go"
replace(target,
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
patch_diff(local / "ui/editor")
patch_inline_images(local / "ui/markdown")
shutil.copyfile("go.mod", build / "editor.mod")
shutil.copyfile("go.sum", build / "editor.sum")
subprocess.run([
    "go", "mod", "edit", "-modfile=.build/editor.mod",
    f"-replace=github.com/egoist/mygo={local}",
], check=True)
