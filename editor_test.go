package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestOpenAndSavePythonAsSource(t *testing.T) {
	dir := t.TempDir()
	src := "path = '![example](relative.png)'\r\n"
	original := filepath.Join(dir, "example.py")
	if err := os.WriteFile(original, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	a := &application{drawing: newDrawing()}
	a.openFiles([]string{original})
	tab := a.active
	if tab == nil || tab.doc.source.Buffer.Language() != editor.LanguageFor("example.py") {
		t.Fatal("opening a Python file did not select its source language")
	}
	tab.setMode(previewMode)
	if tab.mode != sourceMode {
		t.Fatal("Python source opened in Markdown preview")
	}
	dst := filepath.Join(t.TempDir(), "copy.py")
	if err := tab.doc.save(dst, false); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(dst); err != nil || string(got) != src {
		t.Fatalf("saved Python source = %q, %v", got, err)
	}
}

func TestHTMLSourceHighlightsAttributesSeparately(t *testing.T) {
	const line = `<html lang="zh-CN"><head>`
	d := newDocument("example.html", []byte(line))
	tokens, _ := d.source.Buffer.Language().Tokenizer.Tokenize(line, 0, nil)
	var start int
	got := map[string]editor.TokenKind{}
	for _, tok := range tokens {
		got[line[start:tok.End]] = tok.Kind
		start = tok.End
	}
	if got["html"] != editor.TokenTag || got["lang"] != editor.TokenAttribute || got[`"zh-CN"`] != editor.TokenString {
		t.Fatalf("HTML tag and attribute tokens = %v", got)
	}
}

func TestSaveImageAndProtectDraft(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "My Notes.md")
	d := newDocument("", nil)
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 2, 3))); err != nil {
		t.Fatal(err)
	}
	d.pending["paste.png"] = data.Bytes()
	d.source.Buffer.Set("# Draft\n\n![Square](attachment:paste.png)\n")
	if img, err := d.loadImage("attachment:paste.png"); err != nil {
		t.Fatal(err)
	} else if w, h := ui.ImageSize(img); w != 2 || h != 3 {
		t.Fatalf("pending preview size = %v×%v", w, h)
	}
	if err := d.save(path, false); err != nil {
		t.Fatal(err)
	}
	want := "# Draft\n\n![Square](<My Notes.assets/paste.png>)\n"
	if disk, _ := os.ReadFile(path); string(disk) != want || d.source.Buffer.Modified() {
		t.Fatalf("saved document: %q, modified=%v", disk, d.source.Buffer.Modified())
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "My Notes.assets", "paste.png")); !bytes.Equal(got, data.Bytes()) {
		t.Fatal("saved asset differs from the pasted image")
	}
	if err := os.WriteFile(path, []byte("External\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := d.recheck(); err != nil || d.source.Buffer.String() != "External\n" {
		t.Fatalf("clean tab did not reload, error=%v", err)
	}
	d.source.Buffer.Set("Draft\n")
	if err := os.WriteFile(path, []byte("Other editor\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := d.recheck(); err != nil || !d.conflict || d.source.Buffer.String() != "Draft\n" {
		t.Fatalf("external modification replaced the draft, error=%v", err)
	}
	if err := d.save(path, false); err != errChanged {
		t.Fatalf("save should surface the conflict, got %v", err)
	}
	if disk, _ := os.ReadFile(path); string(disk) != "Other editor\n" {
		t.Fatalf("disk overwritten with %q", disk)
	}
}

func TestPreviewRendersImageInText(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 600, 180))
	magenta := color.RGBA{R: 255, B: 255, A: 255}
	cyan := color.RGBA{G: 255, B: 255, A: 255}
	draw.Draw(pixels, image.Rect(0, 0, 500, 180), image.NewUniform(magenta), image.Point{}, draw.Src)
	draw.Draw(pixels, image.Rect(500, 0, 600, 180), image.NewUniform(cyan), image.Point{}, draw.Src)
	var data bytes.Buffer
	if err := png.Encode(&data, pixels); err != nil {
		t.Fatal(err)
	}
	const photo = "![Photo](attachment:paste.png)"
	for _, tc := range []struct{ name, markdown string }{
		{"same line", "Before " + photo},
		{"soft break", "Before\n" + photo},
		{"separate paragraphs", "Before\n\n" + photo},
		{"linked image", "Before [" + photo + "](https://example.com)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := &application{drawing: newDrawing()}
				a.add([]byte(tc.markdown), "")
				a.active.mode = splitMode
				a.active.doc.pending["paste.png"] = data.Bytes()
				view := ui.NewTester(a.view, 600, 350)
				synctest.Wait()
				view.Frame()
				got := view.Image()
				var left, right bool
				for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
					for x := 300; x < got.Bounds().Max.X; x++ {
						switch got.RGBAAt(x, y) {
						case magenta:
							left = true
						case cyan:
							right = true
						}
					}
				}
				if !left || !right {
					t.Fatal("split preview did not draw the full width of the attached image")
				}
				if tc.name == "soft break" {
					if out := os.Getenv("MD_EDITOR_SCREENSHOTS"); out != "" {
						saveTestImage(t, filepath.Join(out, "split-inline-image.png"), got)
					}
				}
			})
		})
	}
}

func TestMixedShowsImageBelowEditableSource(t *testing.T) {
	const (
		reference = "![Photo][asset]"
		source    = "# Notes\n\n" + reference + "\nAfter\n\n[asset]: photo.png\n\n"
	)
	src := source + strings.Repeat("More text\n", 30)
	dir := t.TempDir()
	photo := image.NewRGBA(image.Rect(0, 0, 740, 222))
	left := color.RGBA{R: 255, B: 255, A: 255}
	right := color.RGBA{G: 255, B: 255, A: 255}
	draw.Draw(photo, image.Rect(0, 0, 370, 222), image.NewUniform(left), image.Point{}, draw.Src)
	draw.Draw(photo, image.Rect(370, 0, 740, 222), image.NewUniform(right), image.Point{}, draw.Src)
	var data bytes.Buffer
	if err := png.Encode(&data, photo); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "photo.png"), data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	t.Run("relative reference", func(t *testing.T) {
		a := &application{drawing: newDrawing()}
		a.add([]byte(src), filepath.Join(dir, "notes.md"))
		tab := a.active
		tab.setMode(mixedMode)
		view := ui.NewTester(a.view, 520, 420)
		deadline := time.Now().Add(3 * time.Second)
		for tab.doc.opts.CachedImage("photo.png") == nil && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		view.Frame()
		e := &tab.doc.source
		box, ok := view.Find("Live Markdown editor")
		if !ok {
			t.Fatal("Mixed editor is missing")
		}
		imageBounds := func() image.Rectangle {
			got := view.Image()
			var bounds image.Rectangle
			var foundLeft, foundRight bool
			for y := got.Rect.Min.Y; y < got.Rect.Max.Y; y++ {
				for x := got.Rect.Min.X; x < got.Rect.Max.X; x++ {
					c := got.RGBAAt(x, y)
					foundLeft = foundLeft || c == left
					foundRight = foundRight || c == right
					if c == left || c == right {
						bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
			if !foundLeft || !foundRight {
				return image.Rectangle{}
			}
			return bounds
		}
		before := imageBounds()
		following := box.Y + float32(e.LineTop(3))
		if before.Empty() || before.Min.Y <= int(box.Y+float32(e.LineTop(2))) || before.Max.Y >= int(following) {
			t.Fatalf("image should fit between its Markdown line and the next line, got %v", before)
		}
		view.SetSize(920, 600)
		wide := imageBounds()
		if wide.Dx() <= before.Dx() || wide.Dx() > photo.Rect.Dx() {
			t.Fatalf("image did not grow to fit the wider window: %v → %v", before, wide)
		}
		view.Scroll(box.X+100, box.Y+120, 0, 40)
		if after := imageBounds(); after.Min.Y >= wide.Min.Y || after.Dx() != wide.Dx() {
			t.Fatalf("preview did not scroll with the editor: %v → %v", wide, after)
		}
		e.Select(len("# Notes\n\n"), len("# Notes\n\n")+len(reference))
		view.Frame()
		if got := e.SelectedText(); got != reference {
			t.Fatalf("image source is not selectable: %q", got)
		}
		if imageBounds().Empty() {
			t.Fatal("selecting the Markdown hid the image")
		}
		view.Key(0, ui.KeyDown)
		if pos := e.CursorPos(); pos.Line != 3 {
			t.Fatalf("vertical navigation stopped in the preview: %+v", pos)
		}
		if err := view.Click("Source"); err != nil {
			t.Fatal(err)
		}
		if tab.mode != sourceMode || !imageBounds().Empty() || tab.doc.markdown() != src {
			t.Fatal("switching to Source should remove the picture without changing the text")
		}
	})
}

func TestSaveAsRebasesImagesOutsideCode(t *testing.T) {
	src := "![Photo](photo.png \"caption\")\n\n![Reference][img]\n\n[img]: <two words.jpg>\n\n" +
		"`![example](local.png)`\n\n```md\n![example](local.png)\n```\n"
	want := "![Photo](../docs/photo.png \"caption\")\n\n![Reference][img]\n\n[img]: <../docs/two words.jpg>\n\n" +
		"`![example](local.png)`\n\n```md\n![example](local.png)\n```\n"
	if got := rebaseImages(src, "/workspace/docs/old.md", "/workspace/notes/new.md"); got != want {
		t.Fatalf("save as produced %q", got)
	}
}

func TestNativeViewsAndEditableDiff(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add([]byte("# 中文标题\n\n**Bold** text\n"), "notes.md")
	doc := a.active
	view := ui.NewTester(a.view, 930, 570)
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Mixed")
	doc.doc.source.Select(0, 0)
	view.Type("!")
	if got := doc.doc.source.Buffer.String(); !strings.Contains(got, "!") || !strings.Contains(got, "**Bold** text") {
		t.Fatalf("mixed edit changed another block: %q", got)
	}
	click("Preview")
	if doc.mode != previewMode {
		t.Fatal("preview did not open")
	}
	click("Split")
	if _, ok := view.Find("Markdown source"); !ok {
		t.Fatal("split is missing its editor")
	}
	if out := os.Getenv("MD_EDITOR_SCREENSHOTS"); out != "" {
		saveTestImage(t, filepath.Join(out, "split.png"), view.Image())
	}

	click("New Diff")
	diff := a.active.diff
	diff.Old.Set("old line\n")
	diff.New.Set("new line\nsecond line\n")
	view.Frame()
	box, ok := view.Find("Text comparison")
	if !ok {
		t.Fatal("comparison view is missing")
	}
	original, left := view.Find("ORIGINAL")
	modified, right := view.Find("MODIFIED")
	if !left || !right || original.X >= modified.X {
		t.Fatal("the two comparison papers are missing their headings")
	}
	if !view.HasText("2 lines") || !view.HasText("3 lines") {
		t.Fatal("the two comparison papers did not show their own line counts")
	}
	view.ClickAt(box.X+135, original.Y+original.H+17)
	view.Type("A")
	view.ClickAt(box.X+box.W/2+110, modified.Y+modified.H+17)
	view.Type("B")
	if !strings.Contains(diff.Old.String(), "A") || !strings.Contains(diff.New.String(), "B") {
		t.Fatalf("both sides should be editable: %q vs %q", diff.Old.String(), diff.New.String())
	}
	if len(diff.Hunks()) == 0 {
		t.Fatal("live diff is empty")
	}
	divider, ok := view.Find("Divider")
	if !ok {
		t.Fatal("split diff has no accessible divider")
	}
	x, y := divider.X+divider.W/2, divider.Y+divider.H/2
	view.Press(x, y)
	view.Move(x+70, y)
	view.Release(x+70, y)
	if newHeading, _ := view.Find("MODIFIED"); newHeading.X < modified.X+45 {
		t.Fatalf("paper header did not follow its divider: %.1f → %.1f", modified.X, newHeading.X)
	}
	if out := os.Getenv("MD_EDITOR_SCREENSHOTS"); out != "" {
		saveTestImage(t, filepath.Join(out, "diff.png"), view.Image())
	}
	click("Unified")
	if diff.Layout != editor.DiffUnified {
		t.Fatal("unified view did not open")
	}
}

func BenchmarkDiffPaste(b *testing.B) {
	for _, n := range []int{200, 2000, 20000} {
		for _, both := range []bool{false, true} {
			b.Run(fmt.Sprintf("lines=%d/both=%t", n, both), func(b *testing.B) {
				var before, after strings.Builder
				for i := range n {
					fmt.Fprintf(&before, "line %d before: A local editor with long lines to wrap in a narrow split view.\n", i)
					fmt.Fprintf(&after, "line %d after: A local editor with different long lines to wrap in a narrow split view.\n", i)
				}
				b.ReportAllocs()
				for b.Loop() {
					b.StopTimer()
					a := &application{drawing: newDrawing()}
					a.newDiff()
					diff := a.active.diff
					if both {
						diff.Old.Set(before.String())
					}
					view := ui.NewTester(a.view, 930, 570)
					box, ok := view.Find("Text comparison")
					if !ok {
						b.Fatal("comparison view is missing")
					}
					view.ClickAt(box.X+box.W*0.75, box.Y+paperHeadHeight+22)
					view.SetClipboard(after.String())
					b.StartTimer()
					view.Command("paste")
					b.StopTimer()
					if got := diff.New.String(); got != after.String() {
						b.Fatal("paste did not update the modified text")
					}
					b.StartTimer()
				}
			})
		}
	}
}

func TestNativeRenderers(t *testing.T) {
	r := newDrawing()
	source := "flowchart TD\nA[开始] --> B[结束]"
	svg, err := r.diagramJS.render("renderDiagram", source, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, "开始") || !strings.Contains(svg, "pele-marker") || strings.Contains(svg, "var(") {
		t.Fatalf("diagram is missing text, arrowhead or resolved colors: %s", svg)
	}
	data, _, err := nativePNG([]byte(svg))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	size := img.Bounds().Size()
	ink := func(x1, y1, x2, y2 float64) bool {
		for y := int(y1 * float64(size.Y)); y < int(y2*float64(size.Y)); y++ {
			for x := int(x1 * float64(size.X)); x < int(x2*float64(size.X)); x++ {
				r, g, b, a := img.At(x, y).RGBA()
				if a > 0x8000 && (r+g+b)/3 < 0x5000 {
					return true
				}
			}
		}
		return false
	}
	if !ink(.28, .16, .71, .28) || !ink(.43, .60, .57, .65) {
		t.Fatal("native raster is missing the Chinese label or arrow")
	}
	if f := r.formula(`\frac{x^2}{2}`, false, ui.Hex("#2B241B")); f.svg == nil || f.width <= 0 || f.depth <= 0 {
		t.Fatalf("formula is missing its SVG or baseline: %+v", f)
	}
	if out := os.Getenv("MD_EDITOR_SCREENSHOTS"); out != "" {
		saveTestImage(t, filepath.Join(out, "diagram.png"), img)
	}
}

func TestFormulaAfterRendererIdles(t *testing.T) {
	r := newDrawing()
	const tex = `\frac{x}{2}`
	ink := ui.Hex("#E9E7E2")
	f := r.formula(tex, false, ink)
	if f.svg == nil {
		t.Fatal("initial formula did not render")
	}
	r.mathJS.releaseIfIdle(time.Now())
	if r.mathJS.ctx == nil {
		t.Fatal("active renderer was released")
	}
	r.mathJS.releaseIfIdle(time.Now().Add(time.Minute))
	if r.mathJS.ctx != nil {
		t.Fatal("idle renderer was retained")
	}
	if got := r.formula(tex, false, ink); got.svg != f.svg || r.mathJS.ctx != nil {
		t.Fatal("cached formula required the renderer again")
	}
	if got := r.formula(`\sqrt{x}`, false, ink); got.svg == nil || r.mathJS.ctx == nil {
		t.Fatal("new formula did not render after release")
	}
}

func saveTestImage(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestSaveImageKeepsReadablePath(t *testing.T) {
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, want, link string
	}{
		{"草稿.md", "![Image](草稿.assets/a.png)", "草稿.assets/a.png"},
		{"My Notes.md", "![Image](<My Notes.assets/a.png>)", "My Notes.assets/a.png"},
	} {
		dir := t.TempDir()
		d := newDocument("", nil)
		d.pending["a.png"] = data.Bytes()
		d.source.Buffer.Set("![Image](attachment:a.png)")
		if err := d.save(filepath.Join(dir, tc.name), false); err != nil {
			t.Fatal(err)
		}
		if got := d.source.Buffer.String(); got != tc.want {
			t.Fatalf("%s saved as %q, want %q", tc.name, got, tc.want)
		}
		if _, err := d.loadImage(tc.link); err != nil {
			t.Fatalf("%s link %q does not resolve after saving: %v", tc.name, tc.link, err)
		}
		legacy := strings.ReplaceAll(tc.link, " ", "%20")
		if _, err := d.loadImage(legacy); err != nil {
			t.Fatalf("%s does not resolve the old percent-encoded link %q: %v", tc.name, legacy, err)
		}
	}
}

func TestMarkdownPathKeepsUTF8(t *testing.T) {
	for in, want := range map[string]string{
		"notes/a.png":           "notes/a.png",
		"草稿.assets/a.png":       "草稿.assets/a.png",
		"My Notes.assets/a.png": "<My Notes.assets/a.png>",
		"a(1).png":              "<a(1).png>",
		"a#b.png":               "a%23b.png",
	} {
		if got := markdownPath(in); got != want {
			t.Errorf("markdownPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMermaidWrappedLabelsStayInTheirNodes(t *testing.T) {
	r := newDrawing()
	source := "flowchart LR\nA[这是一个非常长的中文标签用来测试宽度是否会溢出] --> B[另一个同样很长的标签内容]"
	svg, err := r.diagramJS.render("renderDiagram", source, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(svg, "<tspan") {
		t.Fatalf("label lines are still tspans: %s", svg)
	}
	var ys []string
	for _, m := range regexp.MustCompile(`<text[^>]*\by="([^"]+)"`).FindAllStringSubmatch(svg, -1) {
		ys = append(ys, m[1])
	}
	if len(ys) < 2 {
		t.Fatalf("wrapped label kept %d text lines, want two: %s", len(ys), svg)
	}
	data, width, err := nativePNG([]byte(svg))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	size := img.Bounds().Size()
	minX, maxX := size.X, 0
	for y := range size.Y {
		for x := range size.X {
			cr, cg, cb, ca := img.At(x, y).RGBA()
			if ca > 0x8000 && (cr+cg+cb)/3 < 0x6000 {
				minX, maxX = min(minX, x), max(maxX, x)
			}
		}
	}
	if minX < 4 || maxX > size.X-4 {
		t.Fatalf("diagram ink spans x=%d..%d of %d, so a label is clipped", minX, maxX, size.X)
	}
	if out := os.Getenv("MD_EDITOR_SCREENSHOTS"); out != "" {
		saveTestImage(t, filepath.Join(out, "diagram-wrapped.png"), img)
	}
	_ = width
}

func TestMixedRendersMermaidBelowItsFence(t *testing.T) {
	const src = "# Notes\n\n```mermaid\nflowchart LR\nA[开始] --> B[结束]\n```\n\nAfter\n"
	a := &application{drawing: newDrawing()}
	a.add([]byte(src), "/tmp/notes.md")
	tab := a.active
	tab.setMode(mixedMode)
	view := ui.NewTester(a.view, 720, 600)
	view.Frame()
	e := &tab.doc.source
	if len(e.LineImages) != 1 {
		t.Fatalf("Mixed shows %d line images, want the one diagram", len(e.LineImages))
	}
	diagram := e.LineImages[0]
	if diagram.Line != 5 || diagram.Source == nil {
		t.Fatalf("diagram at line %d, source %v, want line 5 below the closing fence", diagram.Line, diagram.Source)
	}
	if out := os.Getenv("MD_EDITOR_SCREENSHOTS"); out != "" {
		view.Frame()
		saveTestImage(t, filepath.Join(out, "mixed-mermaid.png"), view.Image())
	}
}
