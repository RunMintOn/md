import os
import pathlib
import shutil
import stat
import subprocess

from mygo_views import patch_editor_paint, patch_color_well, patch_diff, patch_diff_panes, patch_inline_images, patch_line_images, patch_line_number_width, patch_paper_find, patch_scroll_end, replace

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
    "			out.add(i+run+end+run, kind)",
    """			out.add(i+run, TokenPunctuation)
			out.add(i+run+end, kind)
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
    "punct(#)heading(Title) / text(Some)punct(*)em(em)punct(*)text(and)punct(**)strong(strong)punct(**)punct(`)code(code)punct(`)punct([)link(link)punct(]()link(url)punct())",
)
target = local / "ui/markdown/view.go"
replace(local / "ui/markdown/theme.go",
    "type HeadingStyle struct {\n",
    "type HeadingStyle struct {\n\t// Font is the heading's font family; empty inherits the body font.\n\tFont string\n",
)
replace(local / "ui/markdown/theme.go",
    "\tTableMaxColumn                        float32",
    """	TableMaxColumn                        float32
	// TableRulesOnly draws horizontal separators across the reading column.
	TableRulesOnly bool""",
)
table = local / "ui/markdown/table.go"
replace(table,
    "\tscroll := ui.ScrollHorizontal(c).AlignSelf(ui.Stretch)",
    """	scroll := ui.ScrollHorizontal(c).AlignSelf(ui.Stretch)
	viewport := scroll.Bounds().W
	scale := float32(1)
	if th.TableRulesOnly {
		var content float32
		for _, width := range widths {
			content += width
		}
		if content > 0 {
			scale = max(1, viewport/content)
		}
		scroll.Draw(func(_ *ui.Painter, r ui.Rect) {
			if viewport-r.W > .25 || r.W-viewport > .25 {
				c.Invalidate()
			}
		})
	}""",
)
replace(table,
    "\t\tgrid := ui.Column(c).Border(1, th.TableBorder).Radius(th.em(0.3)).Clip().Shrink(0).Role(ui.RoleTable)",
    """		grid := ui.Column(c).Clip().Shrink(0).Role(ui.RoleTable)
		if !th.TableRulesOnly {
			grid.Border(1, th.TableBorder).Radius(th.em(0.3))
		}""",
)
replace(table, """				if n > 0 {
					rowEl.BorderWidth(1, 0, 0, 0).BorderColor(th.TableBorder)
				}""", """				if th.TableRulesOnly {
					rowEl.BorderWidth(0, 0, 1, 0).BorderColor(th.TableBorder)
				} else if n > 0 {
					rowEl.BorderWidth(1, 0, 0, 0).BorderColor(th.TableBorder)
				}""")
replace(table,
    """						box := ui.Column(c).Width(widths[k]).Padding(padY, padX).Role(role)
						if k > 0 {
							box.BorderWidth(0, 0, 0, 1).BorderColor(th.TableBorder)
						}""",
    """						box := ui.Column(c).Width(widths[k]*scale).Padding(padY, padX).Role(role)
						if th.TableRulesOnly {
							if k == 0 {
								box.PaddingStart(0)
							}
						} else if k > 0 {
							box.BorderWidth(0, 0, 0, 1).BorderColor(th.TableBorder)
						}""",
)
replace(target,
    "\t\ts.weight, s.size, s.color = h.Weight, th.em(h.Size), h.Color",
    """		s.weight, s.size, s.color = h.Weight, th.em(h.Size), h.Color
		if h.Font != "" {
			s.font = h.Font
		}""",
)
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
patch_diff_panes(local / "ui/editor")
patch_inline_images(local / "ui/markdown")
patch_paper_find(local / "ui/editor", local / "ui/markdown")
patch_editor_paint(local / "ui/editor")
patch_line_images(local / "ui/editor", local / "ui/markdown")
patch_line_number_width(local / "ui/editor")
patch_scroll_end(local / "ui/editor")
editor_dir = local / "ui/editor"
editor_dir.chmod(editor_dir.stat().st_mode | stat.S_IWUSR)
shutil.copyfile(pathlib.Path(__file__).with_name("mygo_line_images.go.txt"), editor_dir / "line_images.go")
patch_color_well(local / "ui")
shutil.copyfile("go.mod", build / "editor.mod")
shutil.copyfile("go.sum", build / "editor.sum")
subprocess.run([
    "go", "mod", "edit", "-modfile=.build/editor.mod",
    f"-replace=github.com/egoist/mygo={local}",
], check=True)
