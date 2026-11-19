package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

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
	want := "# Draft\n\n![Square](My%20Notes.assets/paste.png)\n"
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

func TestSaveAsRebasesImagesOutsideCode(t *testing.T) {
	src := "![Photo](photo.png \"caption\")\n\n![Reference][img]\n\n[img]: <two words.jpg>\n\n" +
		"`![example](local.png)`\n\n```md\n![example](local.png)\n```\n"
	want := "![Photo](../docs/photo.png \"caption\")\n\n![Reference][img]\n\n[img]: <../docs/two%20words.jpg>\n\n" +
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
	click("Edit Markdown block")
	view.Type("!")
	click("Done")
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
	diff.New.Set("new line\n")
	view.Frame()
	box, ok := view.Find("Text comparison")
	if !ok {
		t.Fatal("comparison view is missing")
	}
	view.ClickAt(box.X+135, box.Y+22)
	view.Type("A")
	view.ClickAt(box.X+box.W/2+110, box.Y+22)
	view.Type("B")
	if !strings.Contains(diff.Old.String(), "A") || !strings.Contains(diff.New.String(), "B") {
		t.Fatalf("both sides should be editable: %q vs %q", diff.Old.String(), diff.New.String())
	}
	if len(diff.Hunks()) == 0 {
		t.Fatal("live diff is empty")
	}
	if out := os.Getenv("MD_EDITOR_SCREENSHOTS"); out != "" {
		saveTestImage(t, filepath.Join(out, "diff.png"), view.Image())
	}
	click("Unified")
	if diff.Layout != editor.DiffUnified {
		t.Fatal("unified view did not open")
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
	if f := r.formula(`\frac{x^2}{2}`, false); f.svg == nil || f.width <= 0 || f.depth <= 0 {
		t.Fatalf("formula is missing its SVG or baseline: %+v", f)
	}
	if out := os.Getenv("MD_EDITOR_SCREENSHOTS"); out != "" {
		saveTestImage(t, filepath.Join(out, "diagram.png"), img)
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
