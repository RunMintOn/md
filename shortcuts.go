package main

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Accelerators are shared by the menu and the Shortcuts page, so the key a
// menu shows is the key the page lists.
const (
	keyNewMarkdown  = "CmdOrCtrl+N"
	keyNewTab       = "CmdOrCtrl+T"
	keyNewDiff      = "CmdOrCtrl+Shift+D"
	keyReopenClosed = "CmdOrCtrl+Shift+T"
	keyOpen         = "CmdOrCtrl+O"
	keySave         = "CmdOrCtrl+S"
	keySaveAs       = "CmdOrCtrl+Shift+S"
	keyRename       = "CmdOrCtrl+Shift+R"
	keyCloseTab     = "CmdOrCtrl+W"
	keyCloseWindow  = "CmdOrCtrl+Shift+W"

	keyBold       = "CmdOrCtrl+B"
	keyItalic     = "CmdOrCtrl+I"
	keyStrike     = "CmdOrCtrl+Shift+X"
	keyCode       = "CmdOrCtrl+Shift+C"
	keyLink       = "CmdOrCtrl+K"
	keyParagraph  = "CmdOrCtrl+Alt+0"
	keyBulletList = "CmdOrCtrl+Shift+8"
	keyNumberList = "CmdOrCtrl+Shift+7"
	keyTaskList   = "CmdOrCtrl+Shift+9"
	keyQuote      = "CmdOrCtrl+Shift+."

	keySource        = "CmdOrCtrl+1"
	keyMixed         = "CmdOrCtrl+2"
	keyPreview       = "CmdOrCtrl+3"
	keySplit         = "CmdOrCtrl+4"
	keyTogglePreview = "CmdOrCtrl+Shift+V"
	keyOutline       = "CmdOrCtrl+Shift+O"
	keyWrap          = "CmdOrCtrl+Alt+W"
	keyZoomIn        = "CmdOrCtrl+="
	keyZoomOut       = "CmdOrCtrl+-"
	keyActualSize    = "CmdOrCtrl+0"
	keyFind          = "CmdOrCtrl+F"
	keyFindNext      = "CmdOrCtrl+G"
	keyFindPrevious  = "CmdOrCtrl+Shift+G"
	keyReplace       = "CmdOrCtrl+Alt+F"

	keyPreviousTab  = "CmdOrCtrl+Shift+["
	keyNextTab      = "CmdOrCtrl+Shift+]"
	keyMoveTabLeft  = "CmdOrCtrl+Ctrl+Left"
	keyMoveTabRight = "CmdOrCtrl+Ctrl+Right"
)

func keyHeading(level int) string {
	return "CmdOrCtrl+Alt+" + strconv.Itoa(level)
}

type shortcutEntry struct{ label, key string }

type shortcutGroup struct {
	name    string
	entries []shortcutEntry
}

// shortcutGroups is what the Shortcuts page reads. The accelerators are the
// same constants the menu uses; the editing group is MyGo's own key map,
// which the editor has always had and nothing showed.
var shortcutGroups = []shortcutGroup{
	{"File", []shortcutEntry{
		{"New Markdown", keyNewMarkdown},
		{"New Tab", keyNewTab},
		{"New Text Diff", keyNewDiff},
		{"Reopen Closed Tab", keyReopenClosed},
		{"Open…", keyOpen},
		{"Save", keySave},
		{"Save As…", keySaveAs},
		{"Rename…", keyRename},
		{"Close Tab", keyCloseTab},
		{"Close Window", keyCloseWindow},
	}},
	{"Format", []shortcutEntry{
		{"Bold", keyBold},
		{"Italic", keyItalic},
		{"Strikethrough", keyStrike},
		{"Inline code", keyCode},
		{"Link", keyLink},
		{"Heading 1–6", keyHeading(1) + " … " + keyHeading(6)},
		{"Paragraph", keyParagraph},
		{"Bullet list", keyBulletList},
		{"Numbered list", keyNumberList},
		{"Task list", keyTaskList},
		{"Quote", keyQuote},
	}},
	{"View", []shortcutEntry{
		{"Source", keySource},
		{"Mixed", keyMixed},
		{"Preview", keyPreview},
		{"Split", keySplit},
		{"Toggle preview", keyTogglePreview},
		{"Toggle outline", keyOutline},
		{"Wrap lines", keyWrap},
		{"Find", keyFind},
		{"Find next", keyFindNext},
		{"Find previous", keyFindPrevious},
		{"Find and replace", keyReplace},
		{"Zoom in / out", keyZoomIn + " " + keyZoomOut},
		{"Actual size", keyActualSize},
	}},
	{"Tabs", []shortcutEntry{
		{"Previous tab", keyPreviousTab},
		{"Next tab", keyNextTab},
		{"Cycle tabs", "Ctrl+Tab"},
		{"Move tab left / right", keyMoveTabLeft + " " + keyMoveTabRight},
	}},
	{"Editing", []shortcutEntry{
		{"Move line up / down", "Alt+Up Alt+Down"},
		{"Duplicate line", "Alt+Shift+Up Alt+Shift+Down"},
		{"Delete line", "CmdOrCtrl+Shift+K"},
		{"Select next occurrence", "CmdOrCtrl+D"},
		{"Select all occurrences", "CmdOrCtrl+Shift+L"},
		{"Select line", "CmdOrCtrl+L"},
		{"Use selection for find", "CmdOrCtrl+E"},
		{"Indent / outdent", "CmdOrCtrl+] CmdOrCtrl+["},
		{"Add cursor above / below", "Alt+CmdOrCtrl+Up Alt+CmdOrCtrl+Down"},
		{"Go to line", "Ctrl+G"},
		{"Move by paragraph", "Ctrl+Up Ctrl+Down"},
	}},
}

var keycapModifiers = []struct{ name, glyph string }{
	{"Ctrl", "⌃"}, {"Alt", "⌥"}, {"Shift", "⇧"},
	{"CmdOrCtrl", "⌘"}, {"CommandOrControl", "⌘"}, {"Super", "⌘"}, {"Cmd", "⌘"},
}

var keycapNames = map[string]string{
	"Left": "←", "Right": "→", "Up": "↑", "Down": "↓",
	"Enter": "↩", "Return": "↩", "Tab": "⇥", "Escape": "⎋", "Esc": "⎋",
	"Space": "Space", "Backspace": "⌫", "Delete": "⌦",
	"PageUp": "⇞", "PageDown": "⇟", "Home": "↖", "End": "↘",
}

// keycaps writes an accelerator the way macOS shows it, one entry at a
// time: "CmdOrCtrl+Shift+T" is ⇧⌘T, and a run of entries keeps its spaces.
func keycaps(acc string) string {
	var b strings.Builder
	for i, chord := range strings.Split(acc, " ") {
		if i > 0 {
			b.WriteString("  ")
		}
		b.WriteString(oneKeycap(chord))
	}
	return b.String()
}

func oneKeycap(chord string) string {
	parts := strings.Split(chord, "+")
	if len(parts) == 0 {
		return chord
	}
	var b strings.Builder
	for _, mod := range keycapModifiers {
		for _, part := range parts[:len(parts)-1] {
			if part == mod.name {
				b.WriteString(mod.glyph)
				break
			}
		}
	}
	key := parts[len(parts)-1]
	if name, ok := keycapNames[key]; ok {
		b.WriteString(name)
	} else {
		b.WriteString(strings.ToUpper(key))
	}
	return b.String()
}

// shortcutsSettings lists the keys on a page of their own, one row per
// action, with the keys at the trailing edge.
func (a *application) shortcutsSettings(c *ui.Context) {
	theme := c.Theme()
	for _, group := range shortcutGroups {
		ui.Column(c.Key(group.name)).FillWidth().Gap(1).Children(func() {
			ui.Text(c, group.name).FontSize(10.5).FontWeight(600).LetterSpacing(.6).
				TextColor(theme.TextMuted).Padding(0, 0, 6, 1)
			for _, entry := range group.entries {
				ui.Row(c.Key(entry.label)).FillWidth().Height(25).Gap(12).
					AlignItems(ui.Center).Children(func() {
					ui.Text(c, entry.label).FontSize(12).Grow(1).MinWidth(0).SingleLine()
					ui.Text(c, keycaps(entry.key)).Font("monospace").FontSize(11).
						TextColor(theme.TextMuted).Padding(2, 6).Radius(4).
						Background(theme.Text.Alpha(.05)).SingleLine().Shrink(0)
				})
			}
		})
	}
}
