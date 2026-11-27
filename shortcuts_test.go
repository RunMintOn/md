package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestKeycapsUseMacSymbols(t *testing.T) {
	for acc, want := range map[string]string{
		"CmdOrCtrl+B":         "⌘B",
		"CmdOrCtrl+Shift+T":   "⇧⌘T",
		"CmdOrCtrl+Ctrl+Left": "⌃⌘←",
		"Alt+Shift+Up":        "⌥⇧↑",
		"CmdOrCtrl+,":         "⌘,",
		"CmdOrCtrl+Shift+8":   "⇧⌘8",
		"Ctrl+Tab":            "⌃⇥",
	} {
		if got := keycaps(acc); got != want {
			t.Errorf("keycaps(%q) = %q, want %q", acc, got, want)
		}
	}
	for _, group := range shortcutGroups {
		for _, entry := range group.entries {
			got := keycaps(entry.key)
			for _, raw := range []string{"CmdOrCtrl", "CommandOrControl", "Super", "Alt", "Shift", "Ctrl"} {
				if strings.Contains(got, raw) {
					t.Errorf("%s in %s still shows %q", entry.label, got, raw)
				}
			}
		}
	}
}

func TestMenuCarriesTheShortcutTable(t *testing.T) {
	a := &application{drawing: newDrawing()}
	keys := map[string]string{}
	var walk func([]*mygo.MenuItem)
	walk = func(items []*mygo.MenuItem) {
		for _, item := range items {
			if item.Accelerator != "" {
				keys[item.Label] = item.Accelerator
			}
			walk(item.Submenu)
		}
	}
	walk(a.menu().Items())
	for label, want := range map[string]string{
		"New Text Diff":     keyNewDiff,
		"Reopen Closed Tab": keyReopenClosed,
		"Rename…":           keyRename,
		"Bold":              keyBold,
		"Link…":             keyLink,
		"Heading 1":         keyHeading(1),
		"Paragraph":         keyParagraph,
		"Toggle Outline":    keyOutline,
		"Wrap Lines":        keyWrap,
		"Previous Tab":      keyPreviousTab,
		"Move Tab Right":    keyMoveTabRight,
	} {
		if keys[label] != want {
			t.Errorf("%s is %q, want %q", label, keys[label], want)
		}
	}
}

func TestShortcutsPageListsTheKeys(t *testing.T) {
	a := &application{drawing: newDrawing()}
	view := ui.NewTester(a.settingsView, 660, 560)
	if err := view.Click("Shortcuts"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("Bold") || !view.HasText("⌘B") {
		t.Fatal("the shortcuts page does not show the bold key")
	}
	if !view.HasText("Reopen Closed Tab") || !view.HasText("⇧⌘T") {
		t.Fatal("the shortcuts page does not show the reopen key")
	}
	if out := os.Getenv("MD_EDITOR_SCREENSHOTS"); out != "" {
		saveTestImage(t, filepath.Join(out, "settings-shortcuts.png"), view.Image())
	}
}

func TestReopenClosedTabKeepsItsViewAndDraft(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add([]byte("first"), "/tmp/first.md")
	a.add([]byte("second"), "/tmp/second.md")
	closed := a.active
	closed.setMode(mixedMode)
	closed.doc.source.Insert("draft ")
	a.tabs = slices.Delete(a.tabs, 1, 2)
	a.active = a.tabs[0]
	a.rememberClosed(closed)
	a.reopenClosed()
	if a.active != closed {
		t.Fatal("reopening did not select the closed tab")
	}
	if a.active.mode != mixedMode || !strings.HasPrefix(closed.doc.source.Buffer.String(), "draft ") {
		t.Fatalf("reopened tab lost its view or draft: mode %d, %q", closed.mode, closed.doc.source.Buffer.String())
	}
}

func TestReopenClosedTabPrefersTheOpenCopy(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add([]byte("one"), "/tmp/one.md")
	closed := a.active
	a.tabs = nil
	a.active = nil
	a.rememberClosed(closed)
	a.add([]byte("one"), "/tmp/one.md")
	open := a.active
	a.reopenClosed()
	if a.active != open || len(a.tabs) != 1 {
		t.Fatalf("reopening duplicated a file that is already open: %d tabs", len(a.tabs))
	}
}

func TestClosedStackKeepsTwenty(t *testing.T) {
	a := &application{drawing: newDrawing()}
	for i := range 25 {
		a.rememberClosed(&tab{doc: newDocument("/tmp/"+string(rune('a'+i))+".md", nil)})
	}
	if len(a.closed) != 20 || a.closed[len(a.closed)-1].name() != "y.md" {
		t.Fatalf("closed stack kept %d tabs, last %q", len(a.closed), a.closed[len(a.closed)-1].name())
	}
}

func TestMoveActiveTabSwapsNeighbours(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add(nil, "a.md")
	a.add(nil, "b.md")
	active := a.active
	if !a.moveActiveTab(-1) {
		t.Fatal("moving the last tab left did nothing")
	}
	if a.tabs[0] != active || a.active != active {
		t.Fatal("moving a tab changed which one is in front")
	}
	if a.moveActiveTab(-1) {
		t.Fatal("moving the first tab left should do nothing")
	}
}
