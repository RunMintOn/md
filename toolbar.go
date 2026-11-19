package main

import (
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
	editIcon    = lineIcon(`<path d="m5 15-1 5 5-1L20 8l-4-4zM14 6l4 4"/>`)
	diffIcon    = lineIcon(`<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 12h3m4 0h4m-2-2v4"/>`)
	outlineIcon = lineIcon(`<path d="M4 6h3m3 0h10M4 12h3m3 0h10M4 18h3m3 0h10"/>`)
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
	compact := w < 800
	ui.Row(c.Key("toolbar")).FillWidth().Height(max(titleHeight, bar.Height)).Shrink(0).
		Background(style.chrome).AlignItems(ui.Center).Gap(toolbarGap).Padding(0, bar.Right+12, 0, bar.Left+14).
		DragWindow().Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Center).Padding(0, 16, 0, 0).Children(func() {
			ui.Text(c, t.name()).FontSize(14).FontWeight(640).SingleLine().MinWidth(0).Tooltip(t.name())
		})
		if t.doc != nil {
			toolbarOption(c.Key("outline"), "Outline", "Outline", outlineIcon, true, a.outline).
				Role(ui.RoleToggleButton).OnClick(a.toggleOutline)
			ui.Row(c.Key("modes")).Role(ui.RoleRadioGroup).Label("Markdown view").
				AlignItems(ui.Center).Shrink(0).Gap(4).Children(func() {
				for i, option := range markdownModes {
					toolbarOption(c.Key(i), option.label, option.label+" (⌘"+string(rune('1'+i))+")", option.icon, compact, t.mode == i).
						Role(ui.RoleRadio).OnClick(func() { t.setMode(i) })
				}
			})
			toolbarOption(c.Key("wrap"), "Wrap lines", "Wrap source lines", wrapIcon, true, !a.markdownNoWrap).
				Role(ui.RoleToggleButton).OnClick(a.toggleMarkdownWrap)
		} else {
			a.diffToolbar(c, t.diff, compact)
		}
		toolButton(c.Key("find"), "Find", searchIcon, false).Height(26).
			OnClick(func() { a.command(editor.Find) })
		ui.Box(c).Size(1, 16).Shrink(0).Background(style.ui.Border)
		if t.doc != nil {
			toolButton(c.Key("save"), "Save", saveIcon, a.busy).Height(26).
				OnClick(func() { a.requestSave(t, false) })
		}
		toolButton(c.Key("open"), "Open…", openIcon, a.busy).Height(26).OnClick(a.pick)
	})
	ui.Box(c).FillWidth().Height(1).Shrink(0).Background(style.ui.Border)
}

func (a *application) diffToolbar(c *ui.Context, d *editor.DiffState, compact bool) {
	ui.Row(c.Key("diff-layout")).Role(ui.RoleRadioGroup).Label("Diff layout").
		AlignItems(ui.Center).Shrink(0).Gap(4).Children(func() {
		toolbarOption(c.Key("split"), "Split", "Split diff", splitIcon, compact, d.Layout == editor.DiffSplit).
			Role(ui.RoleRadio).OnClick(func() { d.Layout = editor.DiffSplit })
		toolbarOption(c.Key("unified"), "Unified", "Unified diff", unifiedIcon, compact, d.Layout == editor.DiffUnified).
			Role(ui.RoleRadio).OnClick(func() { d.Layout = editor.DiffUnified })
	})
	toolbarOption(c.Key("fold"), "Fold unchanged", "Fold unchanged", foldIcon, true, !d.ExpandUnchanged).
		Role(ui.RoleToggleButton).OnClick(func() { d.ExpandUnchanged = !d.ExpandUnchanged })
	toolbarOption(c.Key("diff-wrap"), "Wrap lines", "Wrap diff lines", wrapIcon, true, d.Wrap).
		Role(ui.RoleToggleButton).OnClick(func() { d.Wrap = !d.Wrap })
}

func draftDot(c *ui.Context, style *editorStyle) {
	ui.Box(c).Size(6, 6).Shrink(0).Radius(3).Background(style.ui.TextMuted).Label("Unsaved changes")
}

func (a *application) tabStrip(c *ui.Context, style *editorStyle) {
	const maxTabWidth = 214
	ui.Row(c.Key("tab-strip")).FillWidth().Height(36).Shrink(0).AlignItems(ui.Center).Background(style.strip).Children(func() {
		ui.ScrollHorizontal(c.Key("tabs")).Grow(1).MinWidth(0).FillHeight().Children(func() {
			ui.Row(c).Role(ui.RoleTabList).FillHeight().Padding(4, 10).AlignItems(ui.Center).Gap(3).Children(func() {
				for _, t := range a.tabs {
					tabView := a.tabButton(c.Key(t), t, style, maxTabWidth)
					if a.revealTab == t {
						tabView.ScrollIntoView()
						a.revealTab = nil
					}
				}
			})
		})
		w, _ := c.Size()
		if float32(len(a.tabs))*(maxTabWidth+3)+115 > w {
			toolButton(c.Key("tab-list"), "Open tabs", chevronIcon, false).Width(28).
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
		ui.Row(c).Shrink(0).Gap(toolbarGap).AlignItems(ui.Center).Padding(0, 8, 0, 3).Children(func() {
			ui.Box(c).Size(1, 16).Shrink(0).Background(style.ui.Border)
			toolButton(c.Key("new"), "New Markdown", plusIcon, false).Width(30).
				Tooltip("New Markdown (⌘T)").OnClick(func() { a.add(nil, "") })
			diff := quietButton(c.Key("diff"), "New Diff", false).Padding(0, 7).Gap(5).
				Tooltip("New Diff (⌘⇧T)")
			diff.Children(func() {
				ui.Icon(c, diffIcon).Size(17, 17)
				ui.Text(c, "Diff").FontSize(12)
			})
			diff.OnClick(a.newDiff)
		})
	})
	ui.Box(c).FillWidth().Height(1).Shrink(0).Background(style.ui.Border)
}

func (a *application) tabButton(c *ui.Context, t *tab, style *editorStyle, maxWidth float32) ui.Element {
	active, dirty := t == a.active, t.dirty()
	region := ui.Row(c).AlignItems(ui.Center).MaxWidth(maxWidth).Shrink(0).
		Height(28).Padding(0, 2, 0, 0).Radius(controlRadius)
	if active {
		region.Background(style.current)
	}
	if dragged, over := ui.DragOver[*tab](region); over && dragged != t {
		region.Background(style.ui.SurfacePressed)
	}
	if dragged, dropped := ui.Drop[*tab](region); dropped && dragged != t {
		from, to := slices.Index(a.tabs, dragged), slices.Index(a.tabs, t)
		a.tabs = slices.Insert(slices.Delete(a.tabs, from, from+1), to, dragged)
		a.revealTab = a.active
		c.Invalidate()
	}
	region.Children(func() {
		label := t.name()
		if dirty {
			label += ", unsaved changes"
		}
		selectTab := quietButton(c.Key("select"), label, false).Role(ui.RoleTab).Checked(active).Tooltip(t.name()).
			Height(26).MinWidth(0).Shrink(1).Padding(0, 7, 0, 10).Gap(7).Drag(t)
		ink, weight := style.ui.TextMuted, 450
		if active {
			ink, weight = style.ui.Text, 600
		}
		selectTab.Children(func() {
			ui.Text(c, t.name()).SingleLine().MinWidth(0).FontSize(12).FontWeight(weight).TextColor(ink)
			if dirty {
				draftDot(c, style)
			}
		})
		selectTab.OnClick(func() {
			if !active {
				a.selectTab(t)
			}
		})
		label = "Close " + t.name()
		close := quietButton(c.Key("close"), label, a.busy).Size(24, 24).Tooltip(label)
		close.Children(func() { ui.Icon(c, closeIcon).Size(12, 12) })
		close.OnClick(func() { a.requestClose(t, false) })
	})
	return region
}
