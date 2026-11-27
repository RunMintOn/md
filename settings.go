package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const systemMonospace = "System Monospace"

var editorFonts = []string{systemMonospace, "Menlo", "Monaco", "Courier New"}

type preferences struct {
	Appearance    int
	SkipRestore   bool
	FontFamily    string
	FontSize      float64
	LineHeight    int
	NoWrap        bool
	NoLineNumbers bool
	NoActiveLine  bool
	ThemeColor    *themeColor         `json:",omitempty"`
	BrightPaper   bool                `json:",omitempty"`
	HideStats     bool                `json:",omitempty"`
	TokenMode     int                 `json:",omitempty"`
	TokenRate     float64             `json:",omitempty"`
	LastDefault   *associationRestore `json:",omitempty"`
}

func (p preferences) lineHeight() float32 {
	return [...]float32{sourceLineHeight, 1.35, 1.95}[p.LineHeight]
}

func (a *application) loadPreferences() {
	if data, err := os.ReadFile(a.prefsPath); err == nil {
		if err := json.Unmarshal(data, &a.prefs); err != nil {
			a.error(err)
		}
		a.markdownNoWrap = a.prefs.NoWrap
	}
}

func (a *application) preferencesChanged() {
	a.prefs.NoWrap = a.markdownNoWrap
	if a.prefsPath != "" {
		data, _ := json.MarshalIndent(a.prefs, "", "  ")
		err := os.MkdirAll(filepath.Dir(a.prefsPath), 0700)
		if err == nil {
			err = os.WriteFile(a.prefsPath, data, 0600)
		}
		a.error(err)
	}
	a.update()
	if a.settingsWindow != nil {
		a.settingsWindow.Invalidate()
	}
}

func (a *application) style(c *ui.Context) *editorStyle {
	dark := a.prefs.Appearance == 2 || a.prefs.Appearance == 0 && c.Theme().Dark
	key := paperStyleKey{dark, a.prefs.BrightPaper, a.prefs.paperColor()}
	if a.paperStyle == nil || a.paperStyleKey != key {
		a.paperStyle, a.paperStyleKey = newEditorStyle(key.dark, key.bright, key.color), key
	}
	return a.paperStyle
}

const (
	generalPage = iota
	editorPage
	appearancePage
	defaultAppsPage
	shortcutsPage
)

func (a *application) showSettings() {
	if a.settingsWindow != nil {
		a.settingsWindow.Show()
		a.settingsWindow.Focus()
		return
	}
	a.refreshAssociations()
	a.settingsWindow = mygo.NewWindow(mygo.WindowOptions{
		Title: "Settings", Width: 660, Height: 520, MinWidth: 540, MinHeight: 430,
		Content: ui.View(a.settingsView),
	})
	a.settingsWindow.OnClosed(func() { a.settingsWindow = nil })
	a.settingsWindow.OnFocus(a.refreshAssociations)
	a.settingsWindow.Focus()
}

func (a *application) settingsView(c *ui.Context) {
	style := a.style(c)
	c.SetTheme(&style.ui)
	p := &a.prefs
	desktop(c, style).Padding(12, 16, 16).Children(func() {
		paperSheet(c, style, style.ui.Surface).Children(func() {
			ui.Row(c.Key("settings-tabs")).FillWidth().Shrink(0).Gap(5).Padding(8, 16).
				Role(ui.RoleTabList).Label("Settings page").FocusGroup(ui.Horizontal).Children(func() {
				for i, name := range []string{"General", "Editor", "Appearance", "Default Apps", "Shortcuts"} {
					viewOption(c.Key(i), name, name, nil, false, i == a.settingsPage).
						Role(ui.RoleTab).OnClick(func() { a.settingsPage = i })
				}
			})
			ui.Box(c).FillWidth().Height(1).Shrink(0).Background(style.divider)
			page := c.Key(a.settingsPage)
			if a.settingsPage == defaultAppsPage {
				a.associations.view(page, &a.prefs, a.applyAssociation, a.restoreAssociation)
				return
			}
			ui.Scroll(page).Fill().MinHeight(0).Children(func() {
				ui.Column(page).FillWidth().Gap(18).Padding(22, 28).Children(func() {
					switch a.settingsPage {
					case generalPage:
						a.generalSettings(page, p)
					case editorPage:
						a.editorSettings(page, p)
					case appearancePage:
						a.appearanceSettings(page, p)
					case shortcutsPage:
						a.shortcutsSettings(page)
					}
				})
			})
		})
	})
}

func settingsRow(c *ui.Context, label string, content func()) {
	ui.Row(c.Key(label)).MinHeight(28).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).Width(112).FontSize(12).TextColor(c.Theme().TextMuted)
		content()
	})
}

func (a *application) generalSettings(c *ui.Context, p *preferences) {
	settingsRow(c, "On launch", func() {
		restore := !p.SkipRestore
		if ui.Checkbox(c, &restore, "Restore open documents").Changed() {
			p.SkipRestore = !restore
			a.preferencesChanged()
		}
	})
}

func (a *application) appearanceSettings(c *ui.Context, p *preferences) {
	settingsRow(c, "Theme color", func() {
		current := p.paperColor()
		color := current.rgb()
		if ui.ColorWell(c.Key("custom"), &color, true).Label("Custom theme color").Changed() {
			value := colorFromRGB(color, current.H)
			p.ThemeColor = &value
			a.preferencesChanged()
		}
		ui.Text(c, colorHex(color)).Font("monospace").FontSize(11).TextColor(c.Theme().TextMuted)
	})
	settingsRow(c, "Presets", func() {
		current := p.paperColor()
		ui.Row(c.Key("presets")).Gap(3).AlignItems(ui.Center).Children(func() {
			for _, preset := range themePresets {
				pick := quietButton(c.Key(preset.name), preset.name, false).Size(28, 28).
					Role(ui.RoleRadio).Checked(current == preset.color).Tooltip(preset.name)
				pick.Children(func() {
					swatch := ui.Box(c).Size(16, 16).Radius(8).Background(preset.color.rgb())
					if current == preset.color {
						swatch.Border(1, c.Theme().Text).Shadow(0, 0, 0, 2, c.Theme().Surface).
							Shadow(0, 0, 0, 3, c.Theme().Text)
					}
				})
				pick.OnClick(func() {
					p.ThemeColor = &preset.color
					a.preferencesChanged()
				})
			}
		})
	})
	settingsRow(c, "Appearance", func() {
		if ui.Segmented(c, &p.Appearance, "System", "Light", "Dark").Label("Appearance").Changed() {
			a.applyAppearance()
			a.preferencesChanged()
		}
	})
	settingsRow(c, "Dark mode paper", func() {
		choice := 0
		if p.BrightPaper {
			choice = 1
		}
		if ui.Segmented(c, &choice, "Dark paper", "Light paper").Label("Paper in dark mode").Changed() {
			p.BrightPaper = choice == 1
			a.preferencesChanged()
		}
	})
}

func (a *application) editorSettings(c *ui.Context, p *preferences) {
	settingsRow(c, "Font", func() {
		family := p.FontFamily
		if !slices.Contains(editorFonts, family) {
			family = systemMonospace
		}
		if ui.Select(c, &family, editorFonts).Width(184).Label("Editor font").Changed() {
			p.FontFamily = family
			a.preferencesChanged()
		}
	})
	settingsRow(c, "Font size", func() {
		size := p.FontSize
		if size == 0 {
			size = float64(sourceFont.Size)
		}
		step := func(label, sign string, delta float64) {
			quietButton(c.Key(label), label, size+delta < 9 || size+delta > 36).
				Size(26, 26).Border(1, c.Theme().Border).Children(func() {
				ui.Text(c, sign).FontSize(14)
			}).OnClick(func() {
				p.FontSize = size + delta
				a.preferencesChanged()
			})
		}
		step("Decrease editor font size", "−", -1)
		ui.Text(c, fmt.Sprintf("%.0f pt", size)).Width(35).FontFeatures("tnum")
		step("Increase editor font size", "+", 1)
	})
	settingsRow(c, "Line height", func() {
		options := []string{"Tight", "Normal", "Loose"}
		size := [...]int{1, 0, 2}[p.LineHeight]
		if ui.Segmented(c, &size, options...).Label("Line height").Changed() {
			p.LineHeight = [...]int{1, 0, 2}[size]
			a.preferencesChanged()
		}
	})
	settingsRow(c, "Line wrapping", func() {
		wrap := !a.markdownNoWrap
		if ui.Checkbox(c, &wrap, "Wrap lines").Changed() {
			a.toggleMarkdownWrap()
		}
	})
	settingsRow(c, "Line numbering", func() {
		lineNumbers := !p.NoLineNumbers
		if ui.Checkbox(c, &lineNumbers, "Line numbers").Changed() {
			p.NoLineNumbers = !lineNumbers
			a.preferencesChanged()
		}
	})
	settingsRow(c, "Current line", func() {
		activeLine := !p.NoActiveLine
		if ui.Checkbox(c, &activeLine, "Highlight current line").Changed() {
			p.NoActiveLine = !activeLine
			a.preferencesChanged()
		}
	})
	settingsRow(c, "Text statistics", func() {
		show := !p.HideStats
		if ui.Checkbox(c, &show, "Show counts and estimated tokens").Changed() {
			p.HideStats = !show
			a.preferencesChanged()
		}
	})
	if !p.HideStats {
		settingsRow(c, "Token estimate", func() {
			mode := tokenModes[p.tokenMode()]
			if ui.Select(c, &mode, tokenModes[:]).
				Width(142).Label("Token estimate").Changed() {
				p.TokenMode = slices.Index(tokenModes[:], mode)
				a.preferencesChanged()
			}
			if p.TokenMode == customTokens {
				rate := p.tokenRate()
				if ui.Stepper(c, &rate, .5, 3, .1).Label("Tokens per character").Changed() {
					p.TokenRate = rate
					a.preferencesChanged()
				}
				ui.Text(c, fmt.Sprintf("%.1f / char", rate)).FontSize(12).SingleLine()
			}
		})
	}
}
