package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var (
	sourceIcon  = lineIcon(`<path d="M5.4 4.4H3.4v7.2h2M10.6 4.4h2v7.2h-2M9.5 3.4 6.5 12.6"/>`)
	mixedIcon   = lineIcon(`<path d="M2.8 4.2h10.4M2.8 7.6h6.4M2.8 11h3.4"/><path d="m10 12.6.4-1.8 2.4-2.4 1.4 1.4-2.4 2.4z"/>`)
	previewIcon = lineIcon(`<rect x="2.6" y="3.4" width="10.8" height="9.2" rx="1.6"/><path d="M5 6.4h6M5 8.8h6M5 11.2h3.4"/>`)
	splitIcon   = lineIcon(`<rect x="2.4" y="3.6" width="11.2" height="8.8" rx="1.6"/><path d="M8 3.6v8.8"/>`)
	unifiedIcon = lineIcon(`<rect x="2.4" y="3.6" width="11.2" height="8.8" rx="1.6"/><path d="M2.4 8h11.2"/>`)
	outlineIcon = lineIcon(`<rect x="2.4" y="3.4" width="11.2" height="9.2" rx="1.8"/><path d="M6.6 3.4v9.2"/>`)
	chevronIcon = lineIcon(`<path d="m5.4 6.6 2.6 2.6 2.6-2.6"/>`)
	searchIcon  = lineIcon(`<circle cx="7.1" cy="7.1" r="4.1"/><path d="m10.2 10.2 2.9 2.9"/>`)
	openIcon    = lineIcon(`<path d="M2.4 4.4h4.1l1.3 1.5h5.8v6.2H2.4z"/>`)
	saveIcon    = lineIcon(`<path d="M3.2 3.2h6.4l3.2 3.2v6.4H3.2z"/><path d="M5.8 3.2v3h4v-3"/><path d="M5.6 12.4V9.4h4.8v3"/>`)
	plusIcon    = lineIcon(`<path d="M3.5 8h9M8 3.5v9"/>`)
	closeIcon   = lineIcon(`<path d="m4.8 4.8 6.4 6.4M11.2 4.8 4.8 11.2"/>`)
	diffIcon    = lineIcon(`<rect x="2.4" y="4" width="11.2" height="8" rx="1.6"/><path d="M5 8h1.6m2.2 0h2.8m-1.4-1.4v2.8"/>`)
	docIcon     = lineIcon(`<path d="M4 2.6h4.6L11.4 5.4v8H4z"/><path d="M8.6 2.6v2.8h2.8"/>`)
	wrapIcon    = lineIcon(`<path d="M3 4.5h10M3 8h7a2.25 2.25 0 0 1 0 4.5H7.4"/><path d="m8.6 11.1-1.5 1.4 1.5 1.4"/>`)
	foldIcon    = lineIcon(`<path d="M3 4h10M3 12h10M6.2 7 8 8.8 9.8 7"/>`)
)

func lineIcon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var markdownModes = [...]struct {
	label string
	icon  *ui.SVG
}{
	{"Source", sourceIcon}, {"Mixed", mixedIcon}, {"Preview", previewIcon}, {"Split", splitIcon},
}

func quietButton(c *ui.Context, label string, disabled bool) ui.Element {
	theme := c.Theme()
	b := ui.ButtonBase(c).Role(ui.RoleButton).Label(label).Disabled(disabled).
		Radius(controlRadius).Height(28).TextColor(theme.TextMuted)
	switch {
	case disabled:
		b.TextColor(theme.TextMuted.Alpha(.55))
	case b.Pressed():
		b.Background(theme.Text.Alpha(.11)).TextColor(theme.Text)
	case b.Hovered():
		b.Background(theme.Text.Alpha(.06)).TextColor(theme.Text)
	}
	return b
}

func iconButton(c *ui.Context, label, tip string, icon *ui.SVG, disabled bool) ui.Element {
	b := quietButton(c, label, disabled).Size(28, 28).Tooltip(tip)
	b.Children(func() {
		ui.Icon(c, icon).Size(16, 16)
	})
	return b
}

// toolbarRule separates the groups of the title row.
func toolbarRule(c *ui.Context) {
	ui.Box(c).Width(1).Height(16).Shrink(0).Margin(0, 8).Background(c.Theme().Text.Alpha(.14))
}

func toolbarOption(c *ui.Context, label, tip string, icon *ui.SVG, compact, selected bool) ui.Element {
	btn := quietButton(c, label, false).Height(26).Gap(4).Checked(selected).Tooltip(tip)
	if selected {
		// A toggle that is on has to look on: Checked alone is only what
		// assistive technology hears, and the hover wash then reads as state.
		btn.TextColor(c.Theme().Text).Background(c.Theme().Text.Alpha(.07))
		if btn.Hovered() {
			btn.Background(c.Theme().Text.Alpha(.10))
		}
	}
	if compact {
		btn.Width(28)
	} else {
		btn.Padding(0, 8)
	}
	btn.Children(func() {
		ui.Icon(c, icon).Size(16, 16)
		if !compact {
			ui.Text(c, label).FontSize(12)
		}
	})
	return btn
}

// titleRow holds the window controls, the outline toggle, the view switch and
// the document-wide actions. The tab row below holds the tabs.
func (a *application) toolbar(c *ui.Context, t *tab, style *editorStyle) {
	bar := c.TitleBar()
	w, _ := c.Size()
	compact := w < 760
	markdown := t.doc != nil && t.doc.isMarkdown()
	ui.Row(c.Key("title-row")).FillWidth().Height(max(titleRowHeight, bar.Height)).Shrink(0).
		AlignItems(ui.Center).Gap(4).Padding(0, paperMargin, 0, bar.Left+2).DragWindow().Children(func() {
		ui.Box(c).Grow(1).MinWidth(0)
		if markdown {
			tip := "Show outline (⌘⇧O)"
			if a.outline {
				tip = "Hide outline (⌘⇧O)"
			}
			outline := iconButton(c.Key("outline"), "Outline", tip, outlineIcon, false).
				Role(ui.RoleToggleButton).Expanded(a.outline).Checked(a.outline).OnClick(a.toggleOutline)
			if a.outline {
				outline.Background(c.Theme().Text.Alpha(.07)).TextColor(c.Theme().Text)
			}
			toolbarRule(c)
			ui.Row(c.Key("modes")).Role(ui.RoleRadioGroup).Label("Markdown view").
				AlignItems(ui.Center).Shrink(0).Gap(2).Children(func() {
				for i, option := range markdownModes {
					viewOption(c.Key(i), option.label, option.label+" (⌘"+string(rune('1'+i))+")", option.icon, compact, t.mode == i).
						OnClick(func() { t.setMode(i) })
				}
			})
		}
		if t.doc == nil {
			a.diffToolbar(c, t.diff, compact)
		} else if t.mode != previewMode {
			toolbarOption(c.Key("wrap"), "Wrap lines", "Wrap source lines (⌥⌘W)", wrapIcon, true, !a.markdownNoWrap).
				Role(ui.RoleToggleButton).OnClick(a.toggleMarkdownWrap)
		}
		finding := t.doc != nil && (t.doc.source.FindOpen() || t.isReading() && t.reading.find.open)
		find := iconButton(c.Key("find"), "Find", "Find (⌘F)", searchIcon, false).
			OnClick(func() { a.command(editor.Find) })
		if finding {
			find.Background(c.Theme().Text.Alpha(.07)).TextColor(c.Theme().Text)
		}
		toolbarRule(c)
		if t.doc != nil {
			iconButton(c.Key("save"), "Save", "Save (⌘S)", saveIcon, a.busy).OnClick(func() { a.requestSave(t, false) })
		}
		iconButton(c.Key("open"), "Open…", "Open… (⌘O)", openIcon, a.busy).OnClick(a.pick)
	})
}

// tabRow holds the tabs, the free drag room and the two creation actions.
func (a *application) tabRow(c *ui.Context, style *editorStyle, width float32) {
	compact := width < 760
	ui.Row(c.Key("tab-row")).FillWidth().Height(tabRowHeight).Shrink(0).AlignItems(ui.Center).
		Gap(4).Padding(0, paperMargin, 0, paperMargin).DragWindow().Children(func() {
		a.tabStrip(c, style, width-2*paperMargin-64, compact)
		ui.Box(c).Grow(1).MinWidth(0)
		iconButton(c.Key("new"), "New Markdown", "New Markdown (⌘T)", plusIcon, false).OnClick(func() { a.add(nil, "") })
		iconButton(c.Key("diff"), "New Diff", "New Text Diff (⌘⇧D)", diffIcon, false).OnClick(a.newDiff)
	})
}

func viewOption(c *ui.Context, label, tip string, icon *ui.SVG, compact, active bool) ui.Element {
	btn := quietButton(c, label, false).Role(ui.RoleRadio).Checked(active).Tooltip(tip).
		Height(28).Width(optionWidth(c, label, compact)).Shrink(0).Justify(ui.Center)
	if active {
		btn.TextColor(c.Theme().Text)
	}
	btn.Children(func() {
		if compact {
			ui.Icon(c, icon).Size(16, 16)
		} else {
			weight := 450
			if active {
				weight = 650
			}
			ui.Text(c, label).FontSize(12).FontWeight(weight)
		}
		if active {
			ui.Box(c).Absolute().Left(7).Right(7).Bottom(2).Height(1).Background(c.Theme().Text)
		}
	})
	return btn
}

func optionWidth(c *ui.Context, label string, compact bool) float32 {
	if compact {
		return 30
	}
	w, _ := c.MeasureText(0, ui.Span{Text: label, Size: 12, Weight: 650})
	return w + 17
}

func (a *application) diffToolbar(c *ui.Context, d *editor.DiffState, compact bool) {
	ui.Row(c.Key("diff-layout")).Role(ui.RoleRadioGroup).Label("Diff layout").
		AlignItems(ui.Center).Shrink(0).Gap(4).Children(func() {
		viewOption(c.Key("split"), "Split", "Split diff", splitIcon, compact, d.Layout == editor.DiffSplit).
			OnClick(func() { d.Layout = editor.DiffSplit })
		viewOption(c.Key("unified"), "Unified", "Unified diff", unifiedIcon, compact, d.Layout == editor.DiffUnified).
			OnClick(func() { d.Layout = editor.DiffUnified })
	})
	toolbarOption(c.Key("fold"), "Fold unchanged", "Fold unchanged", foldIcon, true, !d.ExpandUnchanged).
		Role(ui.RoleToggleButton).OnClick(func() { d.ExpandUnchanged = !d.ExpandUnchanged })
	toolbarOption(c.Key("diff-wrap"), "Wrap lines", "Wrap diff lines", wrapIcon, true, d.Wrap).
		Role(ui.RoleToggleButton).OnClick(func() { d.Wrap = !d.Wrap })
}

func draftDot(c *ui.Context, ink ui.Color) {
	ui.Box(c).Size(5, 5).Shrink(0).Radius(3).Background(ink).Label("Unsaved changes")
}

func (a *application) tabStrip(c *ui.Context, style *editorStyle, room float32, compact bool) {
	const overflowButton = 40
	widths := make([]float32, len(a.tabs))
	need := make([]float32, len(a.tabs))
	for i, t := range a.tabs {
		text, _ := c.MeasureText(0, ui.Span{Text: t.name(), Size: 12, Weight: 600})
		// icon, gap, padding, the close slot and the border of the tab in
		// front add up to 53 points around the name.
		need[i] = text + 56
		widths[i] = need[i]
	}
	measure := func(maxWidth float32) float32 {
		used := float32(6 + max(0, len(widths)-1)*4)
		for i := range widths {
			widths[i] = min(widths[i], maxWidth)
			used += widths[i]
		}
		return used
	}
	used := measure(min(214, max(62, room-6)))
	overflow := len(a.tabs) > 1 && used > room
	if overflow {
		room -= overflowButton
		used = measure(min(214, max(62, room-6)))
	}
	viewport := min(used, max(68, room))
	ui.Row(c.Key("tab-strip")).Shrink(0).Height(34).AlignItems(ui.Center).Gap(3).Children(func() {
		ui.ScrollHorizontal(c.Key("tabs")).Width(viewport).FillHeight().TrackScroll(&a.tabScroll).Children(func() {
			ui.Row(c).Role(ui.RoleTabList).FillHeight().Padding(2, 3).AlignItems(ui.Center).Gap(4).Children(func() {
				var dragged, target *tab
				var after bool
				for i, t := range a.tabs {
					tabView, drop, insertAfter := a.tabButton(c.Key(t), t, style, widths[i], widths[i] < need[i])
					if a.revealTab == t {
						tabView.ScrollIntoView()
						a.revealTab = nil
					}
					if drop != nil {
						dragged, target, after = drop, t, insertAfter
					}
				}
				if dragged != nil && a.moveTab(dragged, target, after) {
					a.revealTab = a.active
					c.Invalidate()
				}
			})
		})
		if overflow {
			hidden := 0
			x := float32(3)
			for _, width := range widths {
				if x < a.tabScroll.X-.5 || x+width > a.tabScroll.X+viewport+.5 {
					hidden++
				}
				x += width + 4
			}
			quietButton(c.Key("tab-list"), "Open tabs", false).Width(37).Height(26).Tooltip("Open tabs").
				Children(func() { ui.Text(c, fmt.Sprintf("⋯ %d", max(1, hidden))).FontSize(11).SingleLine() }).
				Menu(func(m *ui.Menu) {
					for _, t := range a.tabs {
						label := t.name()
						if t.dirty() {
							label += " •"
						}
						if m.Item(label).Radio(t == a.active).Chosen() {
							a.selectTab(t)
						}
					}
				})
		}
	})
}

func (a *application) tabButton(c *ui.Context, t *tab, style *editorStyle, width float32, truncated bool) (ui.Element, *tab, bool) {
	active, dirty := t == a.active, t.dirty()
	theme := c.Theme()
	region := ui.Row(c).AlignItems(ui.Center).Width(width).Shrink(0).
		Height(26).Padding(0, 3, 0, 4).Radius(controlRadius)
	px, _, hovered := region.PointerPosition()
	switch {
	case active:
		// The tab of the document in front is a sheet of paper of its own.
		region.Background(style.paper).Border(1, style.paperEdge)
	case hovered:
		region.Background(theme.Text.Alpha(.05))
	}
	after := px >= width/2
	dragging, over := ui.DragOver[*tab](region)
	dropped, take := ui.Drop[*tab](region)

	if a.renaming == t {
		region.Children(func() {
			rename := ui.TextInput(c, &a.renameText).FillWidth().Height(24).FontSize(12)
			rename.AutoFocus()
			if rename.Focused() {
				a.renameFocused = true
			} else if a.renameFocused {
				a.commitRename()
			}
			rename.OnTextKey(func(k ui.TextKey) bool {
				switch k.Key {
				case ui.KeyEnter:
					a.commitRename()
					return true
				case ui.KeyEscape:
					a.cancelRename()
					return true
				}
				return false
			})
		})
		return region, nil, false
	}

	region.Children(func() {
		label := t.name()
		if dirty {
			label += ", unsaved changes"
		}
		show := active || hovered
		ink, weight := theme.TextMuted, 450
		iconInk := theme.TextMuted.Alpha(.8)
		if show {
			ink, iconInk = theme.Text, theme.Text.Alpha(.8)
		}
		if active {
			weight = 600
		}
		// The region paints the hover wash, so the label button stays flat:
		// two washes inside a 26 point strip read as a broken state.
		selectTab := ui.ButtonBase(c).Role(ui.RoleTab).Label(label).
			Height(26).MinWidth(0).Grow(1).Gap(6).Padding(0, 0, 0, 2).Drag(t)
		if truncated {
			// Only a cut-off name needs the tip: the tab sits under it.
			selectTab.Tooltip(t.name())
		}
		selectTab.Children(func() {
			ui.Icon(c, docIcon).Size(12, 12).TextColor(iconInk)
			ui.Text(c, t.name()).SingleLine().MinWidth(0).FontSize(12).FontWeight(weight).TextColor(ink)
		})
		selectTab.OnClick(func() {
			if !active {
				a.selectTab(t)
			}
		})
		if selectTab.DoubleClicked() && a.renaming == nil {
			a.requestRename(t)
		}
		label = "Close " + t.name()
		close := ui.ButtonBase(c).Role(ui.RoleButton).Label(label).Disabled(a.busy).
			Size(24, 24).Shrink(0).Radius(controlRadius)
		// A clean tab keeps its close button out of the way until the pointer
		// or the keyboard arrives. A dirty one shows the dot in that slot
		// until then, so the unsaved state never disappears.
		revealed := hovered || close.Focused() || selectTab.FocusVisible()
		if !dirty {
			revealed = revealed || active
		}
		close.Disabled(a.busy || !revealed)
		closeInk := theme.TextMuted
		if close.Hovered() {
			closeInk = theme.Text
			close.Background(theme.Text.Alpha(.04))
		}
		close.Children(func() {
			if !revealed {
				if dirty {
					draftDot(c, theme.Warning)
				}
				return
			}
			ui.Icon(c, closeIcon).Size(10, 10).TextColor(closeInk)
		})
		close.OnClick(func() { a.requestClose(t, false) })
		if over && dragging != t {
			marker := ui.Box(c.Key("drop-marker")).Absolute().Top(4).Bottom(4).Width(3).
				Radius(2).Background(theme.Text).PassThrough()
			if after {
				marker.Right(0)
			} else {
				marker.Left(0)
			}
		}
	})
	if !take || dropped == t {
		dropped = nil
	}
	return region, dropped, after
}

func (a *application) moveTab(dragged, target *tab, after bool) bool {
	from, to := slices.Index(a.tabs, dragged), slices.Index(a.tabs, target)
	if from < 0 || to < 0 {
		return false
	}
	if after {
		to++
	}
	if from < to {
		to--
	}
	if to == from {
		return false
	}
	a.tabs = slices.Insert(slices.Delete(a.tabs, from, from+1), to, dragged)
	return true
}
