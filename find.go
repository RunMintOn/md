package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var moreFindIcon = lineIcon(`<circle cx="5" cy="12" r=".8"/><circle cx="12" cy="12" r=".8"/><circle cx="19" cy="12" r=".8"/>`)

func findPanel(c *ui.Context, width float32, children func()) {
	ui.Column(c.Key("find")).FillWidth().Shrink(0).Gap(4).Padding(0, min(18, max(0, width-80)*.1), 8).Children(children)
}

func findRow(row ui.Element, style *editorStyle, children func()) {
	row.FillWidth().MinWidth(0).Height(30).Shrink(0).Padding(0, 5, 0, 10).Gap(3).
		AlignItems(ui.Center).Radius(8).Background(style.source.ActiveLine.Mix(style.source.Background, .24)).
		Children(children)
}

func findInput(c *ui.Context, query *string, label string) ui.Element {
	return ui.TextInputBase(c, query).Label(label).Placeholder("Find").Grow(1).MinWidth(0).
		Height(24).Padding(0, 2).Radius(4).FontSize(12)
}

func findStatus(c *ui.Context, value string) {
	ui.Text(c, value).FontSize(11).TextColor(c.Theme().TextMuted).SingleLine().FontFeatures("tnum").
		Role(ui.RoleStatus)
}

func findCount(current, total int) string {
	if total == 0 {
		return "No results"
	}
	return fmt.Sprintf("%d / %d", current+1, total)
}

func findControl(c *ui.Context, label string, icon *ui.SVG, disabled bool) ui.Element {
	b := quietButton(c, label, disabled).Size(24, 24).Shrink(0).KeepFocus().Tooltip(label)
	b.Children(func() { ui.Icon(c, icon).Size(14, 14) })
	return b
}

func (t *tab) sourceFindBar(c *ui.Context, style *editorStyle, width float32) {
	findPanel(c, width, func() {
		t.doc.source.BuildFindBar(c, ui.Column(c).FillWidth().Gap(4).Label("Find in source"),
			func(c *ui.Context, bar ui.Element, f *editor.FindBar) {
				bar.Children(func() {
					findRow(ui.Row(c.Key("query-row")), style, func() {
						f.QueryInput(findInput(c, f.Query(), "Find in document").Invalid(f.Err() != nil))
						n, current := f.Matches()
						if width >= 220 && *f.Query() != "" {
							status := findCount(current, n)
							if f.Err() != nil {
								status = "Invalid pattern"
							}
							findStatus(c, status)
						}
						if width >= 175 {
							findControl(c.Key("prev"), "Find Previous", upIcon, n == 0).OnClick(f.Previous)
							findControl(c.Key("next"), "Find Next", downIcon, n == 0).OnClick(f.Next)
						}
						if width >= 112 {
							findControl(c.Key("options"), "Find Options", moreFindIcon, false).Expanded(t.findOptions).
								OnClick(func() { t.findOptions = !t.findOptions })
						}
						findControl(c.Key("close"), "Close Find", closeIcon, false).OnClick(f.Close)
					})
					if t.findOptions {
						ui.Row(c.Key("options-row")).FillWidth().Gap(2).AlignItems(ui.Center).Children(func() {
							for _, option := range []struct {
								value       *bool
								short, name string
							}{
								{f.CaseSensitive(), "Aa", "Match case"}, {f.WholeWord(), "ab", "Match whole word"},
								{f.Regexp(), ".*", "Use regular expression"}, {f.InSelection(), "[ ]", "Find in selection"},
							} {
								b := ui.ToggleBase(c.Key(option.name), option.value).Label(option.name).Tooltip(option.name).
									Size(26, 24).MinWidth(0).Shrink(1).Radius(6).KeepFocus()
								if *option.value {
									b.Background(style.pageUI.SurfacePressed)
								}
								b.Children(func() { ui.Text(c, option.short).FontSize(11) })
							}
							quietButton(c.Key("replace-toggle"), "Show Replace", false).KeepFocus().Size(26, 24).MinWidth(0).Shrink(1).
								Expanded(f.Replacing()).Children(func() { ui.Text(c, "⇄").FontSize(13) }).
								OnClick(func() { f.SetReplacing(!f.Replacing()) })
						})
					}
					if f.Replacing() {
						findRow(ui.Row(c.Key("replace-row")), style, func() {
							in := findInput(c, f.Replacement(), "Replace in document").Placeholder("Replace")
							f.ReplacementInput(in)
							if width >= 200 {
								quietButton(c.Key("replace"), "Replace", false).KeepFocus().Height(24).Padding(0, 4).
									Children(func() { ui.Text(c, "Replace").FontSize(11) }).OnClick(f.Replace)
								quietButton(c.Key("replace-all"), "Replace All", false).KeepFocus().Height(24).Padding(0, 4).
									Children(func() { ui.Text(c, "All").FontSize(11) }).OnClick(f.ReplaceAll)
							}
						})
					}
				})
			})
	})
}

func (t *tab) readingFindBar(c *ui.Context, style *editorStyle, width float32) {
	f := &t.reading.find
	t.reading.matchColor = style.source.CurrentMatch
	findPanel(c, width, func() {
		findRow(ui.Row(c).Role(ui.RoleToolbar).Label("Find in preview"), style, func() {
			input := findInput(c, &f.query, "Find in document").OnTextKey(func(k ui.TextKey) bool {
				switch {
				case k.Key == ui.KeyEnter && (k.Mods == 0 || k.Mods == ui.Shift):
					f.query = k.Text()
					t.stepReadingFind(k.Mods == ui.Shift)
					return true
				case k.Key == ui.KeyEscape:
					t.closeReadingFind()
					return true
				}
				return false
			})
			if f.focus {
				input.Focus()
				f.focus = false
			}
			t.refreshReadingFind()
			if width >= 200 && f.query != "" {
				findStatus(c, findCount(f.current, len(f.matches)))
			}
			if width >= 130 {
				findControl(c.Key("prev"), "Find Previous", upIcon, len(f.matches) == 0).
					OnClick(func() { t.stepReadingFind(true) })
				findControl(c.Key("next"), "Find Next", downIcon, len(f.matches) == 0).
					OnClick(func() { t.stepReadingFind(false) })
			}
			findControl(c.Key("close"), "Close Find", closeIcon, false).OnClick(t.closeReadingFind)
		})
	})
}

type splitFind struct {
	active, reveal, hitCurrent bool
	current                    editor.Selection
	version                    uint64
	count                      int
	visible                    map[int]struct{}
}

func (t *tab) prepareSplitFind() {
	f, d := &t.reading.splitFind, t.doc
	d.opts.DecorateSourceSpan = nil
	if t.mode != splitMode || !d.source.FindOpen() {
		f.active, f.reveal, f.hitCurrent, f.count = false, false, false, 0
		return
	}
	match, ok := d.source.CurrentFindMatch()
	version := d.source.Buffer.Version()
	f.reveal = ok && (!f.active || match != f.current || version != f.version)
	f.active, f.hitCurrent, f.current, f.version = true, false, match, version
	clear(f.visible)
	if ok {
		if f.visible == nil {
			f.visible = make(map[int]struct{})
		}
		d.opts.DecorateSourceSpan = t.decorateSplitFind
	}
}

func (t *tab) decorateSplitFind(span ui.Span, start, end int, exact bool) []ui.Span {
	if span.ObjectWidth != 0 || start >= end {
		return nil
	}
	f, source := &t.reading.splitFind, &t.doc.source
	var out []ui.Span
	at := 0
	source.VisitFindMatches(start, end, func(match editor.Selection, current bool) {
		lo, hi := 0, len(span.Text)
		if exact && end-start == hi {
			lo, hi = max(start, match.Anchor)-start, min(end, match.Head)-start
		} else if match.Anchor > start || match.Head < end {
			// An entity, escaped character or synthetic run maps as a whole.
			return
		}
		if lo < at || lo >= hi {
			return
		}
		f.visible[match.Anchor] = struct{}{}
		color := source.Theme.Match
		if current {
			color = source.Theme.CurrentMatch
			f.hitCurrent = true
		}
		if lo > at {
			left := span
			left.Text = span.Text[at:lo]
			out = append(out, left)
		}
		hit := span
		hit.Text, hit.Background, hit.Radius = span.Text[lo:hi], color, 3
		out = append(out, hit)
		at = hi
	})
	if at > 0 && at < len(span.Text) {
		span.Text = span.Text[at:]
		out = append(out, span)
	}
	return out
}
