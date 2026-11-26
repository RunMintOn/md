package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/egoist/mygo/ui"
)

type documentType struct {
	Extensions  []string `json:"CFBundleTypeExtensions"`
	Identifiers []string `json:"LSItemContentTypes"`
}

func (t documentType) identifier() string { return t.Identifiers[0] }
func (t documentType) label() string      { return "." + strings.Join(t.Extensions, ", .") }

const (
	writingTypes = iota
	scriptTypes
	webTypes
	dataTypes
	programmingTypes
)

var associationGroups = [...]string{
	"Markdown & text", "Scripts", "Web & markup", "Data", "Programming",
}

func (t documentType) group() int {
	switch t.Extensions[0] {
	case "md", "mdx", "txt":
		return writingTypes
	case "py", "js", "cjs", "sh", "bash", "zsh", "rb", "php":
		return scriptTypes
	case "html", "css", "xml", "jsx", "tsx":
		return webTypes
	case "json", "jsonc", "yaml", "toml":
		return dataTypes
	default:
		return programmingTypes
	}
}

type defaultHandler struct {
	name, path string
	isMD       bool
}

type associationRestore struct {
	Type, App, Path string
}

type associationSettings struct {
	current  map[string]defaultHandler
	query    string
	closed   [len(associationGroups)]bool
	changing string
	message  string
}

func (a *application) refreshAssociations() {
	state := &a.associations
	state.current = make(map[string]defaultHandler)
	for _, file := range documentTypes() {
		id := file.identifier()
		state.current[id] = currentDefaultApp(id)
	}
	a.invalidateSettings()
}

func (a *application) invalidateSettings() {
	if a.settingsWindow != nil {
		a.settingsWindow.Invalidate()
	}
}

func (state *associationSettings) view(c *ui.Context, p *preferences, apply func(string), restore func()) {
	files := documentTypes()
	theme := c.Theme()
	ui.Column(c).Fill().MinHeight(0).Children(func() {
		ui.Row(c.Key("header")).FillWidth().Shrink(0).Padding(12, 22, 8).Gap(12).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			owned := 0
			for _, file := range files {
				if state.current[file.identifier()].isMD {
					owned++
				}
			}
			ui.Text(c, fmt.Sprintf("md opens %d of %d types", owned, len(files))).
				FontSize(13).FontWeight(600)
			ui.TextInput(c.Key("search"), &state.query).Label("Filter file types").
				Placeholder("Filter file types").Width(168).FontSize(12)
		})
		query := strings.ToLower(strings.TrimSpace(state.query))
		var groups [len(associationGroups)][]documentType
		for _, file := range files {
			name := strings.ToLower(state.current[file.identifier()].name)
			if query == "" || strings.Contains(file.label(), query) || strings.Contains(name, query) {
				g := file.group()
				groups[g] = append(groups[g], file)
			}
		}
		ui.Scroll(c.Key("types")).Fill().MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Padding(0, 22, 8).Children(func() {
				visible := false
				for group, files := range groups {
					if len(files) == 0 {
						continue
					}
					visible = true
					state.groupView(c, group, files, query != "", apply)
				}
				if !visible {
					ui.Text(c, "No matching file types").Padding(14, 0).FontSize(12).TextColor(theme.TextMuted)
				}
			})
		})
		if state.message != "" || p.LastDefault != nil {
			ui.Box(c).FillWidth().Height(1).Shrink(0).Background(theme.Text.Alpha(.14))
			ui.Row(c.Key("restore")).FillWidth().Shrink(0).Padding(10, 22).Gap(12).
				AlignItems(ui.Center).Children(func() {
				note := state.message
				if record := p.LastDefault; record != nil {
					available := restorable(record)
					stillMD := state.current[record.Type].isMD
					if note == "" {
						switch {
						case !stillMD:
							note = "The default app has changed since the last update."
						case !available:
							note = "The previous app is unavailable."
						default:
							note = "Previous app: " + record.App
							for _, f := range files {
								if f.identifier() == record.Type {
									note = f.label() + "  ·  " + record.App
									break
								}
							}
						}
					}
					ui.Text(c, note).Grow(1).MinWidth(0).Wrap().FontSize(12).TextColor(theme.TextMuted)
					quietButton(c.Key("restore-button"), "Restore previous app", !available || !stillMD || state.changing != "").
						Height(26).Padding(0, 10).Border(1, theme.Border).Children(func() {
						ui.Text(c, "Restore previous app").FontSize(12)
					}).OnClick(restore)
				} else {
					ui.Text(c, note).Wrap().FontSize(12).TextColor(theme.TextMuted)
				}
			})
		}
	})
}

func (state *associationSettings) groupView(c *ui.Context, group int, files []documentType, filtering bool, apply func(string)) {
	theme := c.Theme()
	open := filtering || !state.closed[group]
	rotation := float32(-90)
	if open {
		rotation = 0
	}
	header := quietButton(c.Key(associationGroups[group]), associationGroups[group], filtering).
		FillWidth().Height(29).Padding(0, 6).AlignItems(ui.Center).Gap(6).Expanded(open)
	header.Children(func() {
		ui.Icon(c, chevronIcon).Size(13, 13).Rotate(rotation)
		ui.Text(c, associationGroups[group]).FontSize(11.5).Grow(1)
		ui.Text(c, fmt.Sprint(len(files))).FontSize(10.5)
	})
	header.OnClick(func() { state.closed[group] = !state.closed[group] })
	if !open {
		return
	}
	for _, file := range files {
		id, name := file.identifier(), file.label()
		handler := state.current[id]
		ui.Box(c).FillWidth().Height(1).Background(theme.Text.Alpha(.10))
		ui.Row(c.Key(id)).FillWidth().Height(35).AlignItems(ui.Center).Padding(0, 6).Gap(12).Children(func() {
			ui.Text(c, name).Font("monospace").FontSize(12).Width(144).SingleLine()
			if handler.isMD {
				ui.Box(c).Grow(1)
				ui.Text(c, "md").Label("Default").Padding(2, 7).Radius(4).
					Background(theme.Text).TextColor(theme.Surface).FontSize(11).FontWeight(600)
				return
			}
			nameOfApp := handler.name
			if nameOfApp == "" {
				nameOfApp = "No default app"
			}
			ui.Text(c, nameOfApp).Grow(1).MinWidth(0).SingleLine().FontSize(12).
				TextColor(theme.TextMuted).Tooltip(nameOfApp)
			label := "Set to md"
			if state.changing == id {
				label = "Waiting…"
			}
			quietButton(c.Key("set"), "Set "+name+" to md", state.changing != "").Height(26).Padding(0, 4).Tooltip(label).
				Children(func() {
					ui.Text(c, label).FontSize(11.5).BorderWidth(0, 0, 1, 0).BorderColor(theme.Border)
				}).OnClick(func() { apply(id) })
		})
	}
}

func restorable(record *associationRestore) bool {
	if record == nil || record.Path == "" {
		return false
	}
	info, err := os.Stat(record.Path)
	return err == nil && info.IsDir()
}

func (a *application) applyAssociation(id string) {
	a.changeAssociation(id, "", currentDefaultApp, setDefaultApp)
}

func (a *application) restoreAssociation() {
	if previous := a.prefs.LastDefault; restorable(previous) {
		a.changeAssociation(previous.Type, previous.Path, currentDefaultApp, setDefaultApp)
	}
}

// An empty target asks macOS to use this app. A nonempty one restores the
// previously recorded bundle. Read back the association before saving undo.
func (a *application) changeAssociation(id, target string, lookup func(string) defaultHandler, set func(string, string, func(string, bool))) {
	state := &a.associations
	if state.changing != "" {
		return
	}
	before := lookup(id)
	restoring := target != ""
	if before.isMD != restoring {
		return
	}
	state.changing, state.message = id, ""
	set(id, target, func(message string, cancelled bool) {
		after := lookup(id)
		if state.current == nil {
			state.current = make(map[string]defaultHandler)
		}
		state.current[id], state.changing = after, ""
		switch {
		case cancelled:
			state.message = "Kept the current default app."
		case message != "":
			state.message = message
		case !restoring && after.isMD:
			a.prefs.LastDefault = &associationRestore{id, before.name, before.path}
			a.preferencesChanged()
		case restoring && after.path == target:
			a.prefs.LastDefault = nil
			state.message = "Restored " + after.name + "."
			a.preferencesChanged()
		default:
			state.message = "macOS did not update the default app."
		}
		a.invalidateSettings()
	})
}
