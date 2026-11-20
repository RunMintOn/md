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
}

func (p preferences) lineHeight() float32 {
	return [...]float32{sourceLineHeight, 1.35, 1.8}[p.LineHeight]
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
	if a.prefs.Appearance == 2 || a.prefs.Appearance == 0 && c.Theme().Dark {
		return darkEditorStyle
	}
	return lightEditorStyle
}

func (a *application) showSettings() {
	if a.settingsWindow != nil {
		a.settingsWindow.Show()
		a.settingsWindow.Focus()
		return
	}
	a.defaultApp = defaultMarkdownApp()
	a.settingsWindow = mygo.NewWindow(mygo.WindowOptions{
		Title: "Settings", Width: 510, Height: 360, MinWidth: 510, MinHeight: 360,
		Content: ui.View(a.settingsView),
	})
	a.settingsWindow.OnClosed(func() { a.settingsWindow = nil })
	a.settingsWindow.OnFocus(func() {
		a.defaultApp = defaultMarkdownApp()
		a.settingsWindow.Invalidate()
	})
	a.settingsWindow.Focus()
}

func (a *application) settingsView(c *ui.Context) {
	style := a.style(c)
	c.SetTheme(&style.ui)
	p := &a.prefs
	ui.Column(c).Fill().Background(style.ui.Background).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.Center).Padding(14).Background(style.chrome).Children(func() {
			ui.Segmented(c, &a.settingsPage, "General", "Editor").Label("Settings page")
		})
		ui.Box(c).FillWidth().Height(1).Background(style.ui.Border)
		ui.Column(c.Key(a.settingsPage)).FillWidth().Gap(14).Padding(22, 28).Children(func() {
			if a.settingsPage == 0 {
				a.generalSettings(c, p)
			} else {
				a.editorSettings(c, p)
			}
		})
	})
}

func settingsRow(c *ui.Context, label string, content func()) {
	ui.Row(c.Key(label)).MinHeight(28).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).Width(112).FontWeight(550)
		content()
	})
}

func (a *application) generalSettings(c *ui.Context, p *preferences) {
	settingsRow(c, "Appearance", func() {
		if ui.Segmented(c, &p.Appearance, "System", "Light", "Dark").Label("Appearance").Changed() {
			a.applyAppearance()
			a.preferencesChanged()
		}
	})
	settingsRow(c, "On launch", func() {
		restore := !p.SkipRestore
		if ui.Checkbox(c, &restore, "Restore open documents").Changed() {
			p.SkipRestore = !restore
			a.preferencesChanged()
		}
	})
	settingsRow(c, "Markdown", func() {
		ui.Column(c).AlignItems(ui.Start).Gap(6).Children(func() {
			if a.defaultApp != "" {
				ui.Text(c, "Default app: "+a.defaultApp).FontSize(12).TextColor(c.Theme().TextMuted)
			}
			ui.Button(c, "Make md the Default").Disabled(a.changingDefault).OnClick(func() {
				a.changingDefault = true
				setDefaultMarkdownApp(func(err string) {
					a.changingDefault = false
					a.defaultApp = defaultMarkdownApp()
					if a.settingsWindow != nil {
						a.settingsWindow.Invalidate()
						if err != "" {
							reportAssociationError(a.settingsWindow, err)
						}
					}
				})
			})
		})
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
		size := p.FontSize
		if size == 0 {
			size = float64(sourceFont.Size)
		}
		ui.Text(c, fmt.Sprintf("%.0f pt", size)).Width(35)
		if ui.Stepper(c, &size, 9, 36, 1).Label("Editor font size").Changed() {
			p.FontSize = size
			a.preferencesChanged()
		}
	})
	settingsRow(c, "Line height", func() {
		options := []string{"Tight", "Normal", "Loose"}
		size := [...]int{1, 0, 2}[p.LineHeight]
		if ui.Segmented(c, &size, options...).Label("Line height").Changed() {
			p.LineHeight = [...]int{1, 0, 2}[size]
			a.preferencesChanged()
		}
	})
	settingsRow(c, "Editing", func() {
		wrap := !a.markdownNoWrap
		if ui.Checkbox(c, &wrap, "Wrap lines").Changed() {
			a.toggleMarkdownWrap()
		}
	})
	settingsRow(c, "Display", func() {
		ui.Column(c).Gap(8).Children(func() {
			lineNumbers, activeLine := !p.NoLineNumbers, !p.NoActiveLine
			if ui.Checkbox(c, &lineNumbers, "Line numbers").Changed() {
				p.NoLineNumbers = !lineNumbers
				a.preferencesChanged()
			}
			if ui.Checkbox(c, &activeLine, "Highlight current line").Changed() {
				p.NoActiveLine = !activeLine
				a.preferencesChanged()
			}
		})
	})
}

func reportAssociationError(win *mygo.Window, message string) {
	go func() {
		_, _ = mygo.Dialog.Message(mygo.MessageOptions{
			Parent: win, Type: mygo.MessageWarning, Title: "Could not change the default app",
			Message: message, Buttons: []string{"OK"},
		})
	}()
}
