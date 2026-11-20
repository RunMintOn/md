package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

const (
	titleHeight      = 36
	controlRadius    = 6
	previewMeasure   = 940
	previewTopInset  = 25
	sourceLineHeight = 1.55
)

var sourceFont = ui.Font{Family: "monospace", Size: 14}

type editorStyle struct {
	ui                             ui.Theme
	chrome, strip, paper, current  ui.Color
	source, htmlSource, liveSource editor.Theme
	markdown, compactMarkdown      markdown.Theme
	reading                        [2][len(zoomLevels)]markdown.Theme
}

var (
	lightEditorStyle = newEditorStyle(false)
	darkEditorStyle  = newEditorStyle(true)
)

func newEditorStyle(dark bool) *editorStyle {
	s := &editorStyle{}
	if dark {
		s.ui = *ui.DarkTheme()
		s.ui.Background, s.paper = ui.Hex("#1e1e1e"), ui.Hex("#0d1117")
		s.chrome, s.strip, s.current = ui.Hex("#28292b"), ui.Hex("#222325"), ui.Hex("#34363a")
		s.ui.Surface, s.ui.SurfaceHover, s.ui.SurfacePressed = s.chrome, ui.Hex("#37393c"), ui.Hex("#45484d")
		s.ui.Border, s.ui.Text, s.ui.TextMuted = ui.Hex("#373a3e"), ui.Hex("#e6e8ec"), ui.Hex("#a4a8b0")
		s.ui.Accent = ui.Hex("#8ebaf3")
	} else {
		s.ui = *ui.LightTheme()
		s.ui.Background, s.paper = ui.Hex("#f7f7f8"), ui.Hex("#ffffff")
		s.chrome, s.strip, s.current = ui.Hex("#eeeff1"), ui.Hex("#e9eaed"), ui.Hex("#f8f8fa")
		s.ui.Surface, s.ui.SurfaceHover, s.ui.SurfacePressed = s.chrome, ui.Hex("#e0e2e6"), ui.Hex("#d4d7de")
		s.ui.Border, s.ui.Text, s.ui.TextMuted = ui.Hex("#d6d9df"), ui.Hex("#24282e"), ui.Hex("#616774")
		s.ui.Accent = ui.Hex("#175ea9")
	}
	s.ui.Spacing, s.ui.Radius = 3.5, controlRadius
	s.source = *editor.DefaultTheme(&s.ui)
	s.source.LineNumber = s.ui.TextMuted
	s.source.ActiveLine = s.ui.Text.Alpha(.045)
	if dark {
		// Use the source colors sampled from the MarkEdit reference.
		s.source.Text = ui.Hex("#d4d4d4")
		s.source.LineNumber = ui.Hex("#838383")
		s.source.ActiveLine = ui.Hex("#282828")
		s.source.Tokens[editor.TokenHeading].Color = ui.Hex("#9ddcfe")
		s.source.Tokens[editor.TokenLink].Color = ui.Hex("#6a9956")
		s.source.Tokens[editor.TokenCode].Color = ui.Hex("#2aa198")
		s.source.Tokens[editor.TokenPunctuation].Color = ui.Hex("#ce9178")
	} else {
		s.source.Tokens[editor.TokenHeading].Color = ui.Hex("#214e7a")
		s.source.Tokens[editor.TokenLink].Color = ui.Hex("#40683c")
		s.source.Tokens[editor.TokenCode].Color = ui.Hex("#266c63")
	}
	s.htmlSource = s.source
	if dark {
		s.htmlSource.Tokens[editor.TokenTag].Color = ui.Hex("#4ec9b0")
		s.htmlSource.Tokens[editor.TokenAttribute].Color = ui.Hex("#9ddcfe")
		s.htmlSource.Tokens[editor.TokenString].Color = ui.Hex("#ce9178")
		s.htmlSource.Tokens[editor.TokenPunctuation].Color = ui.Hex("#808080")
		s.htmlSource.Tokens[editor.TokenOperator].Color = s.htmlSource.Text
		s.htmlSource.Tokens[editor.TokenMeta] = editor.TokenStyle{Color: ui.Hex("#6a9956"), Italic: true}
		s.htmlSource.Tokens[editor.TokenComment] = s.htmlSource.Tokens[editor.TokenMeta]
	}
	s.markdown = *markdown.DefaultTheme(&s.ui)
	s.liveSource = s.source
	s.liveSource.Background = s.paper
	for _, k := range []editor.TokenKind{editor.TokenHeading, editor.TokenStrong, editor.TokenEmphasis} {
		s.liveSource.Tokens[k] = editor.TokenStyle{
			Color: s.source.Text, Bold: k != editor.TokenEmphasis, Italic: k == editor.TokenEmphasis,
		}
	}
	s.markdown.FontSize = 16
	s.markdown.LineHeight = 1.5
	s.markdown.BlockSpacing = 1
	s.markdown.Headings[0] = markdown.HeadingStyle{Size: 1.95, Weight: 720, Top: 1.35, Bottom: .66, Rule: true}
	s.markdown.Headings[1] = markdown.HeadingStyle{Size: 1.47, Weight: 650, Top: 1.25, Bottom: .56, Rule: true}
	s.markdown.CodeBlockRadius = controlRadius
	s.markdown.CodeColors = &s.source
	s.markdown.QuoteBarWidth = 1
	s.markdown.TableCellPadding = [2]float32{.60, .36}
	s.markdown.TableMaxColumn = 18
	s.compactMarkdown = s.markdown
	s.compactMarkdown.TableCellPadding[0] = .36
	s.compactMarkdown.TableMaxColumn = 4.25
	for i, scale := range zoomLevels {
		s.reading[0][i], s.reading[1][i] = s.markdown, s.compactMarkdown
		s.reading[0][i].FontSize *= scale
		s.reading[1][i].FontSize *= scale
		s.reading[1][i].TableMaxColumn /= scale
	}
	return s
}

func (s *editorStyle) sourceTheme(lang *editor.Language) *editor.Theme {
	if lang == htmlLanguage {
		return &s.htmlSource
	}
	return &s.source
}

func (s *editorStyle) readingTheme(zoom int, width float32) *markdown.Theme {
	compact := 0
	if width < 305 {
		compact = 1
	}
	return &s.reading[compact][zoom+normalZoom]
}

func readingWidth(w float32, t *tab) float32 {
	if t.mode == splitMode {
		w = max(35, (w-1)*(100-t.width)/100)
	}
	return w
}

func previewInset(width float32) float32 {
	return min(25, max(12, width*.05))
}
