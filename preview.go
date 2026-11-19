package main

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

type drawing struct {
	diagramJS javascript
	mathJS    javascript
	diagrams  map[string]diagramResult
	formulas  map[string]formula
}

type diagramResult struct {
	image *ui.Bitmap
	width float32
	err   error
}

type formula struct {
	svg                  *ui.SVG
	width, height, depth float32
}

func newDrawing() drawing {
	return drawing{
		diagramJS: javascript{asset: "pele.js"},
		mathJS:    javascript{asset: "math.js"},
		diagrams:  make(map[string]diagramResult),
		formulas:  make(map[string]formula),
	}
}

func (r *drawing) diagram(src string, dark bool) diagramResult {
	key := strconv.FormatBool(dark) + src
	res, ok := r.diagrams[key]
	if ok {
		return res
	}
	svg, err := r.diagramJS.render("renderDiagram", src, dark)
	res.err = err
	if err == nil {
		res.image, res.width, res.err = rasterDiagram(svg)
	}
	if len(r.diagrams) >= 48 {
		clear(r.diagrams)
	}
	r.diagrams[key] = res
	return res
}

func (r *drawing) formula(tex string, display bool) formula {
	key := strconv.FormatBool(display) + tex
	if f, ok := r.formulas[key]; ok {
		return f
	}
	var f formula
	encoded, err := r.mathJS.render("renderMath", tex, display)
	if err == nil {
		var parts []json.RawMessage
		if json.Unmarshal([]byte(encoded), &parts) == nil && len(parts) == 4 {
			var svg string
			json.Unmarshal(parts[0], &svg)
			json.Unmarshal(parts[1], &f.width)
			json.Unmarshal(parts[2], &f.height)
			json.Unmarshal(parts[3], &f.depth)
			f.svg, _ = ui.ParseSVG([]byte(svg))
		}
	}
	if len(r.formulas) >= 256 {
		clear(r.formulas)
	}
	r.formulas[key] = f
	return f
}

func (r *drawing) configure(d *document) {
	d.opts.Code = map[string]func(*ui.Context, *markdown.CodeBlockView){
		"mermaid": func(c *ui.Context, b *markdown.CodeBlockView) {
			if b.Open {
				markdown.DefaultCodeBlock(c, b)
				return
			}
			res := r.diagram(b.Code(), c.Theme().Dark)
			if res.err != nil {
				ui.Text(c, fmt.Sprintf("Mermaid: %v", res.err)).Wrap().TextColor(c.Theme().Danger)
				markdown.DefaultCodeBlock(c, b)
				return
			}
			ui.Image(c, res.image).Width(res.width).MaxWidthPercent(100).Label("Mermaid diagram")
		},
	}
	d.opts.Math = func(c *ui.Context, tex string) {
		f := r.formula(tex, true)
		if f.svg == nil {
			ui.Text(c, tex).Wrap()
			return
		}
		ui.Image(c, f.svg).Width(f.width * 9).MaxWidthPercent(100).Label(tex)
	}
	d.opts.InlineMath = func(tex string, size float32) (markdown.InlineObject, bool) {
		f := r.formula(tex, false)
		if f.svg == nil {
			return markdown.InlineObject{}, false
		}
		ex := size / 2
		return markdown.InlineObject{
			Width: f.width * ex, Height: (f.height - f.depth) * ex, Depth: f.depth * ex,
			Draw: func(p *ui.Painter, box ui.Rect) {
				p.Image(f.svg, box, ui.Contain)
			},
		}, true
	}
}
