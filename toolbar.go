package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var (
	sourceIcon  = lineIcon(`<path d="M8 7H5v10h3m8-10h3v10h-3M14 5l-4 14"/>`)
	mixedIcon   = lineIcon(`<path d="M4 6h12M4 11h9m-9 5h4m3 4 1-3 5.5-5.5 2 2L14 19z"/>`)
	previewIcon = lineIcon(`<rect x="4" y="5" width="16" height="14" rx="2"/><path d="M8 9h8m-8 4h8m-8 3h5"/>`)
	splitIcon   = lineIcon(`<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M12 5v14"/>`)
	unifiedIcon = lineIcon(`<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M3 12h18"/>`)
	chevronIcon = lineIcon(`<path d="m6 9 6 6 6-6"/>`)
	searchIcon  = lineIcon(`<circle cx="10.5" cy="10.5" r="5.5"/><path d="m15 15 4.5 4.5"/>`)
	openIcon    = lineIcon(`<path d="M3 8a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2zM12 11v5m-2.5-2.5h5"/>`)
	saveIcon    = lineIcon(`<path d="M5 4h12l3 3v12a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1z"/><path d="M8 4v6h8V4m1 16v-6H7v6"/>`)
	plusIcon    = lineIcon(`<path d="M5 12h14M12 5v14"/>`)
	closeIcon   = lineIcon(`<path d="m6 6 12 12M18 6 6 18"/>`)
	diffIcon    = lineIcon(`<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 12h3m4 0h4m-2-2v4"/>`)
	wrapIcon    = lineIcon(`<path d="M4 6h16M4 11h12a3 3 0 1 1 0 6h-5m2.5-2.5L11 17l2.5 2.5M4 17h3"/>`)
	foldIcon    = lineIcon(`<path d="M5 5h14M5 19h14m-10-9 3 3 3-3"/>`)
)

const toolbarGap = 6

func lineIcon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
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
		Radius(controlRadius).Height(30).TextColor(theme.TextMuted)
	switch {
	case disabled:
		b.TextColor(theme.TextMuted.Alpha(.55))
	case b.Pressed():
		b.Background(theme.SurfacePressed).TextColor(theme.Text)
	case b.Hovered():
		b.Background(theme.SurfaceHover).TextColor(theme.Text)
	}
	return b
}

func toolButton(c *ui.Context, label string, icon *ui.SVG, disabled bool) ui.Element {
	b := quietButton(c, label, disabled).Width(34).Tooltip(label)
	b.Children(func() {
		ui.Icon(c, icon).Size(19, 19)
	})
	return b
}

func toolbarOption(c *ui.Context, label, tip string, icon *ui.SVG, compact, selected bool) ui.Element {
	btn := quietButton(c, label, false).Height(26).Gap(4).Checked(selected).Tooltip(tip)
	if selected {
		btn.Background(c.Theme().SurfacePressed).TextColor(c.Theme().Text)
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

func (a *application) toolbar(c *ui.Context, t *tab, style *editorStyle) {
	bar := c.TitleBar()
	w, _ := c.Size()
	compact := w < 760
	left, right := bar.Left+min(18, w*.023), bar.Right+paperMargin
	ui.Row(c.Key("toolbar")).FillWidth().Height(max(titleHeight, bar.Height)).Shrink(0).
		AlignItems(ui.Center).Gap(4).Padding(0, right, 0, left).
		DragWindow().Children(func() {
		// Leave room for Open, Save/Find, and the gaps around the tab group.
		reserve := float32(68)
		if t.doc == nil {
			reserve += optionWidth(c, "Split", compact) + optionWidth(c, "Unified", compact) + 72
		} else if t.doc.isMarkdown() {
			for _, mode := range markdownModes {
				reserve += optionWidth(c, mode.label, compact)
			}
		}
		a.tabStrip(c, style, w-left-right-reserve, compact)
		ui.Box(c).Grow(1).MinWidth(0)
		if t.doc != nil && t.doc.isMarkdown() {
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
			toolButton(c.Key("find"), "Find", searchIcon, false).Width(28).Height(28).
				OnClick(func() { a.command(editor.Find) })
		} else {
			toolButton(c.Key("save"), "Save", saveIcon, a.busy).Width(28).Height(28).
				OnClick(func() { a.requestSave(t, false) })
		}
		toolButton(c.Key("open"), "Open…", openIcon, a.busy).Width(28).Height(28).OnClick(a.pick)
	})
}

func viewOption(c *ui.Context, label, tip string, icon *ui.SVG, compact, active bool) ui.Element {
	btn := quietButton(c, label, false).Role(ui.RoleRadio).Checked(active).Tooltip(tip).
		Height(30).Width(optionWidth(c, label, compact)).Shrink(0).Justify(ui.Center)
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
			ui.Box(c).Absolute().Left(7).Right(7).Bottom(3).Height(1).Background(c.Theme().Text)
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
	actions := float32(65)
	if !compact {
		actions = 92
	}
	widths := make([]float32, len(a.tabs))
	for i, t := range a.tabs {
		text, _ := c.MeasureText(0, ui.Span{Text: t.name(), Size: 12, Weight: 600})
		widths[i] = text + 36
	}
	measure := func(maxWidth float32) float32 {
		used := float32(6 + max(0, len(widths)-1)*4)
		for i := range widths {
			widths[i] = min(widths[i], maxWidth)
			used += widths[i]
		}
		return used
	}
	used := measure(min(214, max(62, room-actions-6)))
	overflow := len(a.tabs) > 1 && used > room-actions
	if overflow {
		actions += 40
		used = measure(min(214, max(62, room-actions-6)))
	}
	viewport := min(used, max(68, room-actions))
	ui.Row(c.Key("tab-strip")).Shrink(0).Height(34).AlignItems(ui.Center).Gap(3).Children(func() {
		ui.ScrollHorizontal(c.Key("tabs")).Width(viewport).FillHeight().TrackScroll(&a.tabScroll).Children(func() {
			ui.Row(c).Role(ui.RoleTabList).FillHeight().Padding(2, 3).AlignItems(ui.Center).Gap(4).Children(func() {
				var dragged, target *tab
				var after bool
				for i, t := range a.tabs {
					tabView, drop, insertAfter := a.tabButton(c.Key(t), t, style, widths[i])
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
		ui.Row(c).Shrink(0).Gap(2).AlignItems(ui.Center).Padding(0, 4, 0, 0).Children(func() {
			toolButton(c.Key("new"), "New Markdown", plusIcon, false).Width(27).Height(28).
				Tooltip("New Markdown (⌘T)").OnClick(func() { a.add(nil, "") })
			diff := quietButton(c.Key("diff"), "New Diff", false).Padding(0, 7).Gap(5).
				Height(28).
				Tooltip("New Diff (⌘⇧T)")
			diff.Children(func() {
				ui.Icon(c, diffIcon).Size(15, 15)
				if !compact {
					ui.Text(c, "Diff").FontSize(12)
				}
			})
			diff.OnClick(a.newDiff)
		})
	})
}

func (a *application) tabButton(c *ui.Context, t *tab, style *editorStyle, width float32) (ui.Element, *tab, bool) {
	active, dirty := t == a.active, t.dirty()
	region := ui.Row(c).AlignItems(ui.Center).Width(width).Shrink(0).
		Height(26).Padding(0, 2, 0, 0).Radius(controlRadius)
	px, _, hovered := region.PointerPosition()
	if active {
		region.Background(style.ui.Surface).
			Shadow(0, 1, 3, 0, style.shadow.Alpha(.19))
	} else if hovered {
		region.Background(style.ui.Surface.Alpha(.65))
	}
	after := px >= width/2
	dragging, over := ui.DragOver[*tab](region)
	dropped, take := ui.Drop[*tab](region)
	region.Children(func() {
		label := t.name()
		if dirty {
			label += ", unsaved changes"
		}
		selectTab := quietButton(c.Key("select"), label, false).Role(ui.RoleTab).Checked(active).Tooltip(t.name()).
			Height(26).MinWidth(0).Grow(1).Padding(0, 3, 0, 10).Drag(t)
		if selectTab.Dragging() {
			selectTab.Background(style.ui.Surface).Shadow(0, 3, 8, 0, style.shadow.Alpha(.35))
		}
		ink, weight := style.ui.TextMuted, 450
		if active {
			ink, weight = style.ui.Text, 600
		}
		selectTab.Children(func() {
			ui.Text(c, t.name()).SingleLine().MinWidth(0).FontSize(12).FontWeight(weight).TextColor(ink)
		})
		selectTab.OnClick(func() {
			if !active {
				a.selectTab(t)
			}
		})
		label = "Close " + t.name()
		close := quietButton(c.Key("close"), label, a.busy).Size(21, 24).Shrink(0).Tooltip(label)
		close.Children(func() {
			if hovered || selectTab.FocusVisible() || close.Focused() {
				ui.Icon(c, closeIcon).Size(11, 11)
			} else if dirty {
				draftDot(c, style.ui.Danger)
			}
		})
		close.OnClick(func() { a.requestClose(t, false) })
		if over && dragging != t {
			marker := ui.Box(c.Key("drop-marker")).Absolute().Top(4).Bottom(4).Width(3).
				Radius(2).Background(style.ui.Text).PassThrough()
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
