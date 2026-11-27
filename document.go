package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

const markdownExtensions = parser.Default | parser.ExtDollarMath
const attachmentScheme = "attachment:"

var errChanged = errors.New("the file changed on disk")
var imagesHTTP = &http.Client{Timeout: 15 * time.Second}
var imageTarget = regexp.MustCompile(`^(!\[(?:\\.|[^\]\\])*\]\(\s*)(<[^>\n]*>|[^\s)]+)`)
var referenceTarget = regexp.MustCompile(`(?m)(^ {0,3}\[[^]\n]+\]:[ \t]*)(<[^>\n]*>|[^\s]+)`)

type document struct {
	mu       sync.RWMutex // The preview's image loader runs independently of the UI.
	path     string
	pending  map[string][]byte
	saved    []byte
	source   editor.State
	opts     markdown.Options
	conflict bool
	text     string
	version  uint64
	stats    statisticsCache
}

func newDocument(path string, data []byte) *document {
	d := &document{path: path, saved: data, pending: make(map[string][]byte)}
	d.source = newEditor(string(data))
	d.source.Buffer.SetLanguage(documentLanguage(path))
	d.text = d.source.Buffer.String()
	d.version = d.source.Buffer.Version()
	d.opts = markdown.Options{Extensions: markdownExtensions, LoadImage: d.loadImage}
	return d
}

var (
	htmlLanguage     = editor.LanguageFor("file.html")
	markdownLanguage = editor.LanguageFor("file.md")
)

func documentLanguage(path string) *editor.Language {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdx":
		return markdownLanguage
	}
	if path == "" {
		return markdownLanguage
	}
	return editor.LanguageFor(path)
}

func (d *document) isMarkdown() bool { return d.source.Buffer.Language() == markdownLanguage }

func readTextFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err == nil && (!utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0) {
		return nil, fmt.Errorf("%s is not a UTF-8 text file", filepath.Base(path))
	}
	return data, err
}

func newEditor(text string) editor.State {
	return editor.State{
		Buffer: editor.NewBuffer(text), SoftWrap: true, ScrollEndViewportFraction: .5,
		Font: sourceFont, LineHeight: sourceLineHeight,
	}
}

func (d *document) name() string {
	if d.path == "" {
		return "Untitled"
	}
	return filepath.Base(d.path)
}

func (d *document) markdown() string {
	if version := d.source.Buffer.Version(); version != d.version {
		d.text = d.source.Buffer.String()
		d.version = version
	}
	return d.text
}

func (d *document) recheck() error {
	if d.path == "" {
		return nil
	}
	data, err := readTextFile(d.path)
	if err != nil {
		d.conflict = true
		return err
	}
	d.conflict = false
	if bytes.Equal(d.saved, data) {
		return nil
	}
	if d.source.Buffer.Modified() {
		d.conflict = true
		return nil
	}
	d.reset(data)
	return nil
}

func (d *document) reset(data []byte) {
	d.saved = data
	d.conflict = false
	d.source.Buffer.Reset(string(data))
}

func (d *document) save(path string, overwrite bool) error {
	if path == d.path && !overwrite {
		disk, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) || err == nil && !bytes.Equal(disk, d.saved) {
			return errChanged
		}
		if err != nil {
			return err
		}
	}
	src := d.source.Buffer.String()
	if d.isMarkdown() && d.path != "" && filepath.Dir(d.path) != filepath.Dir(path) {
		src = rebaseImages(src, d.path, path)
	}
	assetDir := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)) + ".assets"
	for name, data := range d.pending {
		target := attachmentScheme + name
		if !strings.Contains(src, target) {
			continue
		}
		dir := filepath.Join(filepath.Dir(path), assetDir)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0644); err != nil {
			return err
		}
		src = strings.ReplaceAll(src, target, markdownPath(filepath.Join(assetDir, name)))
	}
	var out bytes.Buffer
	if src == d.source.Buffer.String() {
		d.source.Buffer.WriteTo(&out)
	} else {
		if d.source.Buffer.LineEnding() == "\r\n" {
			out.WriteString(strings.ReplaceAll(src, "\n", "\r\n"))
		} else {
			out.WriteString(src)
		}
	}
	if err := os.WriteFile(path, out.Bytes(), 0644); err != nil {
		return err
	}
	d.mu.Lock()
	d.path = path
	d.mu.Unlock()
	d.source.Buffer.SetLanguage(documentLanguage(path))
	if src != d.source.Buffer.String() {
		d.source.Buffer.Set(src)
	}
	d.source.Buffer.MarkSaved()
	d.saved, d.conflict = out.Bytes(), false
	return nil
}

// markdownPath is a link for a relative path, as written: UTF-8 stays
// readable, and only what Markdown would split gets out of the way.
func markdownPath(path string) string {
	link := strings.NewReplacer("#", "%23", "?", "%3F", "<", "%3C", ">", "%3E").
		Replace(filepath.ToSlash(path))
	if strings.ContainsAny(link, " ()[]") {
		return "<" + link + ">"
	}
	return link
}

// rewriteImageTargets gives every image destination to rewrite, and takes
// its new link, or false to leave it. Code spans and code blocks keep their
// examples: only parsed images and reference definitions pass through.
func rewriteImageTargets(src string, rewrite func(dest string) (string, bool)) string {
	change := func(match string, pattern *regexp.Regexp) string {
		m := pattern.FindStringSubmatch(match)
		link, ok := rewrite(strings.Trim(m[2], "<>"))
		if !ok {
			return match
		}
		return m[1] + link
	}
	doc := parser.Parse(src)
	var out strings.Builder
	at := 0
	for i := range doc.Children(0) {
		block := doc.Block(i)
		out.WriteString(referenceTarget.ReplaceAllStringFunc(src[at:block.Start], func(match string) string {
			return change(match, referenceTarget)
		}))
		at = block.Start
		for j := i; j < block.Next; j++ {
			for _, in := range doc.Inlines(j) {
				if in.Kind != parser.Image || in.Start < at || in.End > block.End {
					continue
				}
				out.WriteString(src[at:in.Start])
				out.WriteString(imageTarget.ReplaceAllStringFunc(src[in.Start:in.End], func(match string) string {
					return change(match, imageTarget)
				}))
				at = in.End
			}
		}
		out.WriteString(src[at:block.End])
		at = block.End
	}
	out.WriteString(referenceTarget.ReplaceAllStringFunc(src[at:], func(match string) string {
		return change(match, referenceTarget)
	}))
	return out.String()
}

// rename moves the document to path, taking its asset folder and the
// links to it along. The text is saved as part of the move, because a file
// whose links point at a folder that no longer exists is worse off.
func (d *document) rename(path string) error {
	old := d.path
	if old == "" {
		return errors.New("the document has no file yet")
	}
	if path == old {
		return nil
	}
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists", filepath.Base(path))
	}
	oldBase := strings.TrimSuffix(filepath.Base(old), filepath.Ext(old))
	newBase := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	oldAssets := filepath.Join(filepath.Dir(old), oldBase+".assets")
	newAssets := filepath.Join(filepath.Dir(path), newBase+".assets")
	assetsMoved := false
	if oldAssets != newAssets {
		if _, err := os.Stat(newAssets); err == nil {
			return fmt.Errorf("%s already exists", filepath.Base(newAssets))
		}
	}
	src := d.source.Buffer.String()
	text := src
	if oldBase != newBase {
		text = rewriteImageTargets(src, func(dest string) (string, bool) {
			if dest == oldBase+".assets" {
				return markdownPath(newBase + ".assets"), true
			}
			if rest, ok := strings.CutPrefix(dest, oldBase+".assets/"); ok {
				return markdownPath(newBase + ".assets/" + rest), true
			}
			return "", false
		})
	}
	data := []byte(text)
	if d.source.Buffer.LineEnding() == "\r\n" {
		data = []byte(strings.ReplaceAll(text, "\n", "\r\n"))
	}
	if oldAssets != newAssets {
		if _, err := os.Stat(oldAssets); err == nil {
			if err := os.Rename(oldAssets, newAssets); err != nil {
				return err
			}
			assetsMoved = true
		}
	}
	if text == src {
		if err := os.Rename(old, path); err != nil {
			if assetsMoved {
				os.Rename(newAssets, oldAssets)
			}
			return err
		}
	} else {
		if err := os.WriteFile(path, data, 0644); err != nil {
			if assetsMoved {
				os.Rename(newAssets, oldAssets)
			}
			return err
		}
		// The new file holds the text; a leftover of the old name is a
		// duplicate the file browser can show, not a broken document.
		os.Remove(old)
	}
	d.mu.Lock()
	d.path = path
	d.mu.Unlock()
	d.source.Buffer.SetLanguage(documentLanguage(path))
	if text != src {
		d.source.Buffer.Set(text)
	}
	d.source.Buffer.MarkSaved()
	d.mu.Lock()
	d.saved, d.conflict = data, false
	d.mu.Unlock()
	return nil
}

func rebaseImages(src, oldPath, newPath string) string {
	return rewriteImageTargets(src, func(target string) (string, bool) {
		u, err := url.Parse(target)
		if err != nil || u.IsAbs() || u.Path == "" || filepath.IsAbs(u.Path) {
			return "", false
		}
		rel, err := filepath.Rel(filepath.Dir(newPath), filepath.Join(filepath.Dir(oldPath), u.Path))
		if err != nil {
			return "", false
		}
		return markdownPath(rel), true
	})
}

func (d *document) loadImage(target string) (ui.ImageSource, error) {
	if name, ok := strings.CutPrefix(target, attachmentScheme); ok {
		d.mu.RLock()
		data := d.pending[name]
		d.mu.RUnlock()
		return ui.DecodeBitmap(data)
	}
	u, err := url.Parse(target)
	if err != nil {
		return nil, err
	}
	if u.Scheme == "http" || u.Scheme == "https" {
		response, err := imagesHTTP.Get(target)
		if err != nil {
			return nil, err
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("image request: %s", response.Status)
		}
		data, err := io.ReadAll(response.Body)
		if err != nil {
			return nil, err
		}
		return ui.DecodeImage(data)
	}
	d.mu.RLock()
	path := d.path
	d.mu.RUnlock()
	if !filepath.IsAbs(u.Path) {
		if path == "" {
			return nil, os.ErrNotExist
		}
		u.Path = filepath.Join(filepath.Dir(path), u.Path)
	}
	data, err := os.ReadFile(u.Path)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(filepath.Ext(u.Path), ".svg") {
		return ui.ParseSVG(data)
	}
	return ui.DecodeBitmap(data)
}
