package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

type documentType struct {
	Extensions  []string `json:"CFBundleTypeExtensions"`
	Identifiers []string `json:"LSItemContentTypes"`
}

// Each document declaration has one content type and its filename extensions.
func (t documentType) identifier() string { return t.Identifiers[0] }

type defaultHandler struct {
	name string
	isMD bool
}

type associationSettings struct {
	current  map[string]defaultHandler
	selected map[string]bool
	changing bool
	message  string
}

func (a *application) refreshAssociations() {
	state := &a.associations
	state.current = make(map[string]defaultHandler)
	for _, file := range documentTypes() {
		id := file.identifier()
		handler := currentDefaultApp(id)
		state.current[id] = handler
		if handler.isMD {
			delete(state.selected, id)
		}
	}
	if a.settingsWindow != nil {
		a.settingsWindow.Invalidate()
	}
}

func (state *associationSettings) view(c *ui.Context, apply func([]string)) {
	if state.selected == nil {
		state.selected = make(map[string]bool)
	}
	available := 0
	for _, file := range documentTypes() {
		if !state.current[file.identifier()].isMD {
			available++
		}
	}
	allSelected := available > 0 && len(state.selected) == available
	muted := c.Theme().TextMuted
	ui.Column(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
		ui.Row(c.Key("header")).FillWidth().Shrink(0).Padding(10, 28, 6).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			label := "Select All"
			if allSelected {
				label = "Clear Selection"
			}
			ui.Button(c, label).Disabled(state.changing || available == 0).OnClick(func() {
				clear(state.selected)
				if !allSelected {
					for _, file := range documentTypes() {
						id := file.identifier()
						if !state.current[id].isMD {
							state.selected[id] = true
						}
					}
				}
			})
			ui.Text(c, "Current default").FontSize(12).FontWeight(550).TextColor(muted)
		})
		var selected []string
		ui.Scroll(c.Key("types")).FillWidth().Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).Padding(0, 28, 6).FillWidth().Children(func() {
				for _, file := range documentTypes() {
					id := file.identifier()
					handler := state.current[id]
					ui.Row(c.Key(id)).FillWidth().Height(30).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						checked := state.selected[id]
						label := "." + strings.Join(file.Extensions, ", .")
						if ui.Checkbox(c, &checked, label).Disabled(state.changing || handler.isMD).Changed() {
							if checked {
								state.selected[id] = true
							} else {
								delete(state.selected, id)
							}
						}
						if checked {
							selected = append(selected, id)
						}
						name := handler.name
						if name == "" {
							name = "—"
						}
						ui.Text(c, name).MaxWidth(220).SingleLine().TextColor(muted).Tooltip(name)
					})
				}
			})
		})
		ui.Box(c).FillWidth().Height(1).Shrink(0).Background(c.Theme().Border)
		ui.Column(c.Key("apply")).FillWidth().Shrink(0).Gap(6).Padding(10, 28).Children(func() {
			ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				label := "Make md the Default"
				if state.changing {
					label = "Applying…"
				}
				ui.Button(c, label).Disabled(state.changing || len(selected) == 0).OnClick(func() { apply(selected) })
				ui.Text(c, fmt.Sprintf("%d selected", len(selected))).FontSize(12).TextColor(muted)
			})
			if state.message != "" {
				ui.Text(c, state.message).Wrap().FillWidth().FontSize(12).TextColor(muted)
			}
		})
	})
}

func (a *application) applyAssociations(ids []string) {
	state := &a.associations
	state.changing, state.message = true, ""
	changeAssociations(ids, setDefaultApp, func(message string) {
		state.changing, state.message = false, message
		a.refreshAssociations()
	})
}

// Request one type at a time so macOS can finish its confirmation before the next.
func changeAssociations(ids []string, set func(string, func(string, bool)), done func(string)) {
	var next func(string, bool)
	firstError := ""
	next = func(message string, cancelled bool) {
		if cancelled {
			done("Stopped after a change was cancelled.")
			return
		}
		if firstError == "" {
			firstError = message
		}
		if len(ids) == 0 {
			done(firstError)
			return
		}
		id := ids[0]
		ids = ids[1:]
		set(id, next)
	}
	next("", false)
}
