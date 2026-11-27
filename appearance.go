package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

const (
	titleRowHeight   = 36
	tabRowHeight     = 36
	controlRadius    = 7
	paperRadius      = 9
	paperMargin      = 8
	paperGap         = 18
	paperHeadHeight  = 34 // Diff papers only
	previewMeasure   = 680
	previewTopInset  = 14
	sourceLineHeight = 1.57
	proseSize        = 16
	proseLineHeight  = 1.58
)

var sourceFont = ui.Font{Family: "monospace", Size: 14}

var proseHeadings = [6]markdown.HeadingStyle{
	{Size: 1.82, Weight: 650, Top: 1.36, Bottom: .56},
	{Size: 1.36, Weight: 650, Top: 1.32, Bottom: .46},
	{Size: 1.14, Weight: 650, Top: 1.1, Bottom: .44},
	{Size: 1, Weight: 650, Top: 1.05, Bottom: .40},
	{Size: .94, Weight: 650, Top: 1, Bottom: .38},
	{Size: .94, Weight: 600, Top: 1, Bottom: .38},
}

type paperStyleKey struct {
	dark, bright bool
	color        themeColor
}

type editorStyle struct {
	ui, pageUI, splitUI            ui.Theme
	deskTop, deskBottom, shadow    ui.Color
	paper, paperEdge, divider      ui.Color
	source, htmlSource, liveSource editor.Theme
	reading                        [3][len(zoomLevels)]markdown.Theme
}

func newEditorStyle(dark, brightPaper bool, color themeColor) *editorStyle {
	const (
		lightPaper = "#FDFCF9"
		darkPaper  = "#17181B"
	)
	a, b := color.H, color.S
	sat, light := min(b*.45, 40), 81+color.B*.11
	main, muted := ui.Hex("#2B241B"), ui.Hex("#6E6353")
	outline := ui.Hex("#94856C")
	paper := ui.Hex(lightPaper)
	s := &editorStyle{ui: *ui.LightTheme()}
	if dark {
		s.ui = *ui.DarkTheme()
		sat, light = min(b*.24, 18), 14+color.B*.13
		main, muted = ui.Hex("#E9E7E2"), ui.Hex("#B0AEB0")
		outline = ui.Hex("#8A85A0")
		paper = ui.Hex(darkPaper)
	}
	s.deskTop, s.ui.Background, s.deskBottom = deskColors(color, dark, sat, light)
	s.shadow = hsl(a, min(22, sat), 10)
	s.ui.Surface = paper
	s.ui.SurfaceHover, s.ui.SurfacePressed = paper.Mix(main, .06), paper.Mix(main, .11)
	s.ui.Text = main
	leastDesk := s.deskBottom
	if dark {
		leastDesk = s.deskTop
	}
	s.ui.TextMuted = legible(muted, main, leastDesk, 4.5)
	s.ui.Border = legible(outline, main, s.ui.SurfacePressed, 3)
	s.ui.Accent = paperAccent(color, dark, paper, main)
	s.ui.AccentHover, s.ui.AccentPressed = s.ui.Accent.Mix(main, .12), s.ui.Accent.Mix(main, .22)
	s.ui.AccentText = paper
	s.ui.Focus = legible(s.ui.Accent, main, leastDesk, 3)
	s.ui.Selection = s.ui.Accent.Alpha(.24)
	s.ui.Spacing, s.ui.Radius = 3.5, controlRadius
	s.splitUI = s.ui
	s.splitUI.Border = ui.Color{}

	pageDark := dark && !brightPaper
	s.pageUI = *ui.LightTheme()
	paper, s.paper = ui.Hex(lightPaper), ui.Hex("#FFFEFB")
	main, muted = ui.Hex("#2B241B"), ui.Hex("#78694F")
	punct, comment, code, link := ui.Hex("#94683C"), ui.Hex("#7B6A4E"), ui.Hex("#6A5A41"), ui.Hex("#3F6B58")
	current, codeBlock := hsl(a, min(sat*1.8, 45), 93), hsl(a, min(38, 13+sat), 94)
	if pageDark {
		s.pageUI = *ui.DarkTheme()
		paper, s.paper = ui.Hex(darkPaper), ui.Hex("#191A1D")
		main, muted = ui.Hex("#E9E7E2"), ui.Hex("#9A9899")
		punct, comment, code, link = ui.Hex("#C7A584"), ui.Hex("#9A9384"), ui.Hex("#C9BFA8"), ui.Hex("#8EB4A2")
		// Keep the tinted current line dark enough for all syntax colors.
		current, codeBlock = hsl(a, sat*1.2, 23), hsl(a, min(18, 7+sat), 16)
	}
	inlineCode := codeBlock
	if color == themePresets[0].color {
		if pageDark {
			current, codeBlock, inlineCode = ui.Hex("#393447"), ui.Hex("#2B2833"), ui.Hex("#322F3C")
		} else {
			current, codeBlock, inlineCode = ui.Hex("#F2EBDC"), ui.Hex("#F5EFE2"), ui.Hex("#F3ECDD")
		}
	}
	s.pageUI.Background, s.pageUI.Text, s.pageUI.TextMuted = paper, main, muted
	s.pageUI.Accent = paperAccent(color, pageDark, s.paper, main)
	s.pageUI.Focus = s.pageUI.Accent
	s.pageUI.Surface = paper
	s.pageUI.SurfaceHover, s.pageUI.SurfacePressed = paper.Mix(main, .06), paper.Mix(main, .11)
	s.pageUI.AccentHover, s.pageUI.AccentPressed = s.pageUI.Accent.Mix(main, .12), s.pageUI.Accent.Mix(main, .22)
	s.pageUI.AccentText = paper
	s.pageUI.Selection = s.pageUI.Accent.Alpha(.24)
	s.pageUI.Spacing, s.pageUI.Radius = s.ui.Spacing, s.ui.Radius
	s.pageUI.ScrollbarStyle = ui.ScrollbarStyle{
		TrackWidth: 12, ThumbWidth: 4, Thumb: main.Alpha(.25), Hover: main.Alpha(.46), Active: main.Alpha(.58),
	}
	s.divider = main.Alpha(.14)
	s.pageUI.Border = legible(outline, main, s.pageUI.SurfacePressed, 3)
	if dark && brightPaper {
		s.pageUI.Border = legible(ui.Hex("#94856C"), main, s.pageUI.SurfacePressed, 3)
	}
	s.source = *editor.DefaultTheme(&s.pageUI)
	s.source.LineNumber = muted
	s.source.ActiveLineNumber = s.pageUI.Accent
	s.source.ActiveLine = current
	if !pageDark {
		s.source.Match, s.source.CurrentMatch = ui.Hex("#F6E7C9"), ui.Hex("#E9CF9A")
		s.source.Added, s.source.Deleted = ui.Hex("#47724B"), ui.Hex("#A1523E")
	}
	s.source.Tokens[editor.TokenHeading].Color = main
	s.source.Tokens[editor.TokenLink].Color = link
	s.source.Tokens[editor.TokenCode].Color = code
	s.source.Tokens[editor.TokenPunctuation].Color = punct
	s.source.Tokens[editor.TokenComment].Color = comment
	s.source.Tokens[editor.TokenFunction].Color = link
	s.source.Tokens[editor.TokenKeyword].Color = punct
	s.htmlSource = s.source
	if pageDark {
		s.htmlSource.Tokens[editor.TokenTag].Color = ui.Hex("#4ec9b0")
		s.htmlSource.Tokens[editor.TokenAttribute].Color = ui.Hex("#9ddcfe")
		s.htmlSource.Tokens[editor.TokenString].Color = ui.Hex("#ce9178")
		s.htmlSource.Tokens[editor.TokenOperator].Color = s.htmlSource.Text
		s.htmlSource.Tokens[editor.TokenMeta] = editor.TokenStyle{Color: ui.Hex("#6a9956"), Italic: true}
		s.htmlSource.Tokens[editor.TokenComment] = s.htmlSource.Tokens[editor.TokenMeta]
	}
	s.paperEdge = s.ui.Text.Alpha(.06)
	s.liveSource = s.source
	s.liveSource.Background = s.paper
	heading, marker := ui.Hex("#245D78"), ui.Hex("#925337")
	if pageDark {
		heading, marker = ui.Hex("#9CDAFA"), ui.Hex("#D7977F")
	}
	s.liveSource.Tokens[editor.TokenHeading].Color = heading
	s.liveSource.Tokens[editor.TokenPunctuation].Color = marker
	prose := *markdown.DefaultTheme(&s.pageUI)
	prose.FontSize, prose.LineHeight, prose.BlockSpacing = proseSize, proseLineHeight, .86
	prose.Headings = proseHeadings
	prose.Code, prose.CodeBackground = code, inlineCode
	if color == themePresets[0].color {
		prose.Link = link
	}
	prose.CodeBlockBackground, prose.CodeBlockBorder = codeBlock, codeBlock
	prose.CodeBlockRadius, prose.CodeColors = controlRadius, &s.source
	prose.QuoteBarWidth, prose.QuoteBar, prose.Rule = 1, s.divider, s.divider
	prose.TableBorder, prose.TableHeader = s.divider, s.paper
	prose.TableRulesOnly = true
	prose.TableCellPadding, prose.TableMaxColumn = [2]float32{.60, .48}, 18
	compact := prose
	compact.Headings[0].Size = 1.56
	compact.TableCellPadding, compact.TableMaxColumn = [2]float32{.30, .36}, 4.15
	find := prose
	find.FontSize, find.LineHeight, find.BlockSpacing = 14.5, 1.75, .96
	find.Headings[0].Size, find.Headings[0].Bottom = 29/14.5, 16.0/14.5
	find.Headings[1].Size, find.Headings[1].Top, find.Headings[1].Bottom = 19.0/14.5, 24.0/14.5, 10.0/14.5
	find.TableCellPadding = [2]float32{.60, .36}
	for i, scale := range zoomLevels {
		for j, theme := range [...]markdown.Theme{prose, compact, find} {
			theme.FontSize *= scale
			s.reading[j][i] = theme
		}
		s.reading[1][i].TableMaxColumn /= scale
	}
	return s
}

func paperAccent(c themeColor, dark bool, paper, ink ui.Color) ui.Color {
	s, l := max(28, c.S*.55), 32.0
	if dark {
		s, l = max(36, c.S*.7), 73
	}
	return legible(hsl(c.H, s, l), ink, paper, 4.5)
}

func (s *editorStyle) sourceTheme(lang *editor.Language) *editor.Theme {
	if lang == htmlLanguage {
		return &s.htmlSource
	}
	return &s.source
}

func (s *editorStyle) readingTheme(zoom int, width float32, finding bool) *markdown.Theme {
	var variant int
	switch {
	case width < 305:
		variant = 1
	case finding:
		variant = 2
	}
	return &s.reading[variant][zoom+normalZoom]
}

func splitWidths(w, share float32) (left, right float32) {
	const minPane = 35 // SplitPercent uses 10 times the theme spacing.
	left = min(max((w-1)*share/100, minPane), w-1-minPane)
	return left - paperGap/2, w - 1 - left - paperGap/2
}

func previewInset(width float32) float32 {
	return min(30, max(14, width*.045))
}

// sourceInset is the room the body keeps from the paper's left edge.
func sourceInset(width float32) float32 { return min(12, width*.032) }

func outlineWidth(window float32) float32 { return min(168, max(120, window*.205)) }

func desktop(c *ui.Context, style *editorStyle) ui.Element {
	return ui.Column(c).Fill().Background(style.ui.Background).
		RadialGradient(ui.RadialGradient{
			Center: ui.Point{X: .22, Y: .04},
			Stops: []ui.GradientStop{
				{Color: style.deskTop, At: 0}, {Color: style.ui.Background, At: .66}, {Color: style.deskBottom, At: 1},
			},
		})
}

func paperSheet(c *ui.Context, style *editorStyle, color ui.Color) ui.Element {
	return stylePaper(ui.Column(c).Fill().MinWidth(0).MinHeight(0), style, color)
}

func stylePaper(e ui.Element, style *editorStyle, color ui.Color) ui.Element {
	return e.Background(color).Radius(paperRadius).Clip().Border(1, style.paperEdge).
		Shadow(0, 1, 3, 0, style.shadow.Alpha(.22))
}

func paintPaperShadow(p *ui.Painter, r ui.Rect, shadow ui.Color) {
	p.Shadow(r, paperRadius, 0, 1, 3, 0, shadow.Alpha(.22))
}
