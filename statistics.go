package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const (
	mixedTokens = iota
	chineseTokens
	codeTokens
	customTokens
)

var tokenModes = [...]string{"Mixed", "Chinese prose", "Code", "Custom"}

type textStatistics struct{ chars, han, words int }

type statisticsCache struct {
	version, selectionVersion uint64
	whole, selection          textStatistics
	ranges                    []editor.Selection
	hasWhole, hasSelection    bool
}

func countText(s string) (n textStatistics) {
	inWord := false
	for _, r := range s {
		n.chars++
		if unicode.Is(unicode.Han, r) {
			n.han++
		}
		latin := unicode.Is(unicode.Latin, r)
		if latin && !inWord {
			n.words++
		}
		inWord = latin || inWord && (r == '\'' || r == '’' || unicode.IsMark(r))
	}
	return n
}

func (d *document) statistics() (textStatistics, bool) {
	version := d.source.Buffer.Version()
	cache := &d.stats
	ranges := d.source.Selections()
	if slices.ContainsFunc(ranges, func(s editor.Selection) bool { return s.Anchor != s.Head }) {
		if !cache.hasSelection || cache.selectionVersion != version || !slices.Equal(cache.ranges, ranges) {
			// Count each selected range, excluding the newline inserted when
			// the editor copies multiple disjoint selections to the clipboard.
			total := textStatistics{}
			for _, r := range ranges {
				n := countText(d.source.Buffer.Slice(min(r.Anchor, r.Head), max(r.Anchor, r.Head)))
				total.chars += n.chars
				total.han += n.han
				total.words += n.words
			}
			cache.selectionVersion, cache.ranges, cache.selection, cache.hasSelection = version, ranges, total, true
		}
		return cache.selection, true
	}
	if !cache.hasWhole || cache.version != version {
		cache.version, cache.whole, cache.hasWhole = version, countText(d.markdown()), true
	}
	return cache.whole, false
}

func (p preferences) tokenMode() int {
	if p.TokenMode < 0 || p.TokenMode >= len(tokenModes) {
		return mixedTokens
	}
	return p.TokenMode
}

func (p preferences) tokenRate() float64 {
	if p.TokenRate == 0 {
		return 1
	}
	return min(max(p.TokenRate, .5), 3)
}

func (n textStatistics) tokens(p preferences) int {
	han, rest := float64(n.han), float64(n.chars-n.han)
	estimate := 1.4*han + rest/4
	switch p.tokenMode() {
	case chineseTokens:
		estimate = 1.5*han + rest/4
	case codeTokens:
		estimate = 1.4*han + rest/3.5
	case customTokens:
		estimate = float64(n.chars) * p.tokenRate()
	}
	return int(math.Round(estimate))
}

func groupedNumber(n int) string {
	s := strconv.Itoa(n)
	var b strings.Builder
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func (a *application) statisticsFooter(c *ui.Context, d *document, style *editorStyle, width float32) {
	if a.prefs.HideStats || d.source.Buffer.Len() == 0 || width < 86 {
		return
	}
	n, selected := d.statistics()
	chars, tokens := groupedNumber(n.chars), groupedNumber(n.tokens(a.prefs))
	summary := fmt.Sprintf("%s chars · %s Han · %s words · ≈ %s tokens",
		chars, groupedNumber(n.han), groupedNumber(n.words), tokens)
	if selected {
		summary += " · Selection"
	}
	middle := fmt.Sprintf(" chars · %s Han · %s words · ≈ ", groupedNumber(n.han), groupedNumber(n.words))
	if width < 380 || selected {
		middle = " chars · ≈ "
	}
	suffix := " tokens"
	if selected {
		suffix += " · Selection"
	}
	emphasis := func(value string) ui.Span {
		return ui.Span{Text: value, Weight: 600, Color: style.pageUI.Text, Size: 11}
	}
	spans := []ui.Span{emphasis(chars), {Text: middle, Size: 11}, emphasis(tokens), {Text: suffix, Size: 11}}
	inset := min(24, width*.06)
	if needed, _ := c.MeasureText(0, spans...); needed > width-2*inset {
		spans = []ui.Span{{Text: "≈ ", Size: 11}, emphasis(tokens), {Text: " tokens", Size: 11}}
	}
	ui.Row(c.Key("statistics")).FillWidth().Height(29).Shrink(0).AlignItems(ui.Center).
		Justify(ui.End).Padding(0, inset, 3).Children(func() {
		ui.RichText(c, spans...).FontSize(11).TextColor(style.pageUI.TextMuted).
			FontFeatures("tnum").SingleLine().Tooltip(summary)
	})
}
