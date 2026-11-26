package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestReadingShortcutsAndOutline(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add([]byte("# Start\n\n"+strings.Repeat("A quiet line.\n\n", 48)+"## Final heading\n\nA **quiet** line.\n"), "notes.md")
	doc := a.active
	doc.setMode(splitMode)
	view := ui.NewTester(a.view, 800, 420)
	view.Key(ui.Cmd|ui.Shift, ui.KeyV)
	if doc.mode != previewMode {
		t.Fatal("preview shortcut did not switch from Split")
	}
	view.Key(ui.Cmd, ui.KeyF)
	if !view.Focused("Find in document") || doc.mode != previewMode {
		t.Fatal("find did not open in the preview")
	}
	view.Type("quiet")
	if !view.HasText("1 / 49") {
		t.Fatalf("find result count is missing: %v", view.Texts())
	}
	view.Key(ui.Cmd, ui.KeyG)
	if !view.HasText("2 / 49") {
		t.Fatalf("Cmd+G did not advance: %d", doc.reading.find.current)
	}
	view.Key(ui.Shift, ui.KeyEnter)
	if !view.HasText("1 / 49") {
		t.Fatalf("Shift+Enter did not return to the first result: %d", doc.reading.find.current)
	}
	view.Key(ui.Cmd|ui.Shift, ui.KeyG)
	if !view.HasText("49 / 49") || doc.scroll.Y == 0 {
		t.Fatal("previous result did not wrap and reveal the last match")
	}
	view.Key(0, ui.KeyEscape)
	if doc.reading.find.open {
		t.Fatal("Escape did not close find")
	}
	doc.scroll.Y = 0
	if err := view.Click("Outline"); err != nil {
		t.Fatal(err)
	}
	row, ok := view.Find("Final heading")
	if !ok {
		t.Fatal("outline is missing the final heading")
	}
	view.Move(row.X+row.W/2, row.Y+row.H/2)
	texts := len(view.Texts())
	view.Advance(time.Second)
	if len(view.Texts()) != texts {
		t.Fatal("hovering an outline entry displayed a duplicate title")
	}
	if err := view.Click("Final heading"); err != nil {
		t.Fatal(err)
	}
	if doc.scroll.Y < 100 {
		t.Fatal("heading did not scroll the preview")
	}
	view.Key(ui.Cmd|ui.Shift, ui.KeyV)
	if doc.mode != splitMode {
		t.Fatal("preview toggle did not return to the original editor mode")
	}
}

func TestOutlineToggleStaysInPlace(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add([]byte("# Introduction\n\n## Details\n"), "outline.md")
	a.active.setMode(splitMode)
	view := ui.NewTester(a.view, 1440, 900)
	toggle, ok := view.Find("Outline")
	closed, _ := view.Find("Markdown source")
	if !ok || toggle.X > 40 || toggle.Y < 44 {
		t.Fatalf("collapsed outline toggle is outside the left rail: %+v", toggle)
	}
	if err := view.Click("Outline"); err != nil {
		t.Fatal(err)
	}
	openToggle, _ := view.Find("Outline")
	opened, _ := view.Find("Markdown source")
	if !a.outline || openToggle != toggle || opened.X-closed.X < 150 {
		t.Fatalf("the outline did not expand in place: %+v → %+v", closed, opened)
	}
	if err := view.Click("Outline"); err != nil {
		t.Fatal(err)
	}
	back, _ := view.Find("Markdown source")
	if a.outline || back != closed {
		t.Fatalf("the paper did not return to the collapsed layout: %+v", back)
	}
}

func TestSplitFindLeavesRoomForTextAndTracksSourceMatches(t *testing.T) {
	a := &application{drawing: newDrawing()}
	const source = "# Overview\n\n[A link](https://example.com/target).\n\n**target** and `target`.\n\n```\ntarget\n```\n"
	a.add([]byte(source), "notes.md")
	doc := a.active
	doc.setMode(splitMode)
	view := ui.NewTester(a.view, 1000, 600)
	before, _ := view.Find("Markdown source")
	if err := view.Click("Find"); err != nil {
		t.Fatal(err)
	}
	view.Type("target")
	view.Frame()
	after, _ := view.Find("Markdown source")
	if after.Y-before.Y < 30 || !view.HasText("1 / 4") || !view.HasText("3 matches") {
		t.Fatalf("find should occupy a row and include the link destination: %v", view.Texts())
	}
	if value := view.Focused("Find in document"); !value {
		t.Fatal("the query field did not take focus")
	}
	view.Key(0, ui.KeyEnter)
	if !view.HasText("2 / 4") || doc.doc.source.Selection().Anchor != strings.Index(source, "**target")+2 {
		t.Fatal("next did not select the second source match")
	}
	view.Key(0, ui.KeyEscape)
	view.Frame()
	closed, _ := view.Find("Markdown source")
	if !view.Focused("Markdown source") || closed.Y != before.Y {
		t.Fatal("closing find did not restore the paper and editor focus")
	}
}

func TestTabsAndWorkspaceRestore(t *testing.T) {
	dir := t.TempDir()
	a := &application{drawing: newDrawing()}
	for _, name := range []string{"first.md", "second.md"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("# Notes\n\n"+strings.Repeat("A quiet line.\n\n", 58)), 0600); err != nil {
			t.Fatal(err)
		}
		a.openFiles([]string{path})
	}
	view := ui.NewTester(a.view, 800, 420)
	first, _ := view.Find("first.md")
	second, _ := view.Find("Close second.md")
	view.Press(first.X+8, first.Y+8)
	view.Move(first.X+20, first.Y+8)
	view.Move(second.X-10, second.Y+8)
	view.Release(second.X-10, second.Y+8)
	if a.tabs[0].name() != "second.md" {
		t.Fatal("dragging did not reorder the tabs")
	}
	view.Key(ui.Ctrl, ui.KeyTab)
	if a.active.name() != "first.md" {
		t.Fatal("next tab shortcut did not follow the tab order")
	}
	view.Key(ui.Cmd, ui.KeyEqual)
	doc := a.active
	doc.doc.source.ScrollTo(26)
	view.Frame()
	if doc.doc.source.ScrollY() < 100 || a.zoom != 1 {
		t.Fatal("source zoom or scroll was not applied")
	}
	view.Key(ui.Cmd|ui.Shift, ui.KeyV)
	a.session = filepath.Join(dir, "workspace.json")
	a.saveSession()
	restored := &application{drawing: newDrawing(), session: a.session}
	restored.restoreSession()
	if restored.tabs[0].name() != "second.md" || restored.active.name() != "first.md" ||
		restored.active.mode != previewMode || restored.zoom != 1 {
		t.Fatal("session did not restore the tabs, active view and zoom")
	}
	view = ui.NewTester(restored.view, 800, 420)
	view.Key(ui.Cmd|ui.Shift, ui.KeyV)
	if restored.active.doc.source.ScrollY() < 100 {
		t.Fatal("the editor did not restore its previous reading position")
	}
}

func TestDropMarkdownOpensTab(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dropped.md")
	if err := os.WriteFile(path, []byte("# Dropped"), 0600); err != nil {
		t.Fatal(err)
	}
	a := &application{drawing: newDrawing()}
	a.add(nil, "")
	view := ui.NewTester(a.view, 800, 420)
	if !view.DropFiles(340, 170, path) || a.active.name() != "dropped.md" {
		t.Fatal("the document workspace did not accept the dropped file")
	}
}

func TestMarkdownWrapAndDiffAreIndependent(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add([]byte(strings.Repeat("long line ", 32)), "notes.md")
	doc := a.active
	view := ui.NewTester(a.view, 520, 360)
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	source := &doc.doc.source
	wrapped := source.LineTop(1)
	click("Wrap lines")
	if got := source.LineTop(1); got >= wrapped {
		t.Fatalf("long line still wraps: %v vs %v", got, wrapped)
	}
	click("Mixed")
	if _, ok := view.Find("Live Markdown editor"); !ok || source.SoftWrap {
		t.Fatal("live editor did not inherit wrap preference")
	}
	click("New Diff")
	if a.active.diff == nil || !a.active.diff.Wrap {
		t.Fatal("Markdown wrap changed Diff")
	}
	click("Wrap lines")
	if a.active.diff.Wrap {
		t.Fatal("Diff wrap button did not toggle wrapping")
	}
	click("notes.md")
	click("Split")
	click("Wrap lines")
	if !source.SoftWrap {
		t.Fatal("Markdown wrap did not turn back on in Split")
	}
}
