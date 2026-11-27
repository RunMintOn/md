package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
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

func TestOutlineToggleKeepsPaperEdges(t *testing.T) {
	a := &application{drawing: newDrawing()}
	a.add([]byte("# Introduction\n\n## Details\n"), "outline.md")
	a.active.setMode(splitMode)
	view := ui.NewTester(a.view, 1440, 900)
	toggle, ok := view.Find("Outline")
	closed, _ := view.Find("Markdown source")
	if !ok || toggle.Y+toggle.H > 36 || toggle.X < 70 {
		t.Fatalf("the outline toggle should sit in the title row: %+v", toggle)
	}
	left, _ := splitWidths(1440-2*paperMargin, a.active.width)
	if want := paperMargin + 1 + sourceInset(left); closed.X != want {
		t.Fatalf("the paper should sit %d pt from the window edge, editor at %.0f, want %.0f",
			paperMargin, closed.X, want)
	}
	if err := view.Click("Outline"); err != nil {
		t.Fatal(err)
	}
	opened, _ := view.Find("Markdown source")
	moved, _ := view.Find("Outline")
	gap := min(float32(12), (1440-2*paperMargin)*.021)
	if !a.outline || moved != toggle || opened.X-closed.X != outlineWidth(1440-2*paperMargin)+gap {
		t.Fatalf("the outline did not open the %0.f pt column in place: %+v → %+v", outlineWidth(1440-2*paperMargin), closed, opened)
	}
	if err := view.Click("Outline"); err != nil {
		t.Fatal(err)
	}
	back, _ := view.Find("Markdown source")
	if a.outline || back != closed {
		t.Fatalf("the paper did not return to the collapsed layout: %+v", back)
	}
}

func TestOutlineFollowsReadingPositionAfterJump(t *testing.T) {
	a := &application{drawing: newDrawing(), outline: true}
	prose := strings.Repeat("正文和 code paths stay here.\n\n", 16)
	src := "# Opening\n\n" + prose + "## Second\n\n" + prose + "## Third\n\n" + prose
	a.add([]byte(src), "outline.md")
	tab := a.active
	view := ui.NewTester(a.view, 900, 480)
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
		view.Frame()
	}
	click("Second")
	if tab.activeHeading() != strings.Index(src, "## Second") || !view.Focused("Markdown source") {
		t.Fatal("the outline jump should mark the target and keep source focus")
	}
	click("Preview")
	view.Frame()
	click("Third")
	atThird := tab.scroll.Y
	if atThird < 300 || tab.activeHeading() != strings.Index(src, "## Third") {
		t.Fatalf("the preview did not settle on the selected heading (Y=%.0f)", atThird)
	}
	view.Wheel(480, 175, 0, -atThird)
	view.Advance(time.Second)
	view.Frame()
	if tab.scroll.Y > 50 || tab.activeHeading() != 0 {
		t.Fatalf("the outline is still pinned to the clicked heading (Y=%.0f, heading=%d)", tab.scroll.Y, tab.activeHeading())
	}
}

func TestPreviewRoundTripRestoresMultipleSelections(t *testing.T) {
	a := &application{drawing: newDrawing()}
	src := "# Intro\n\n" + strings.Repeat("One two three.\n\n", 28)
	a.add([]byte(src), "notes.md")
	tab := a.active
	tab.setMode(mixedMode)
	view := ui.NewTester(a.view, 880, 440)
	e := &tab.doc.source
	from := strings.LastIndex(src, "One")
	want := []editor.Selection{{Anchor: from, Head: from + 3}, {Anchor: from + 7, Head: from + 4}}
	e.SetSelections(want...)
	view.Frame()
	y := e.ScrollY()
	if y < 100 {
		t.Fatalf("test did not scroll into the document: %.0f", y)
	}
	view.Key(ui.Cmd|ui.Shift, ui.KeyV)
	view.Frame()
	if tab.mode != previewMode || tab.scroll.Y < 100 {
		t.Fatalf("preview did not enter at the reading location: mode=%d, y=%.0f", tab.mode, tab.scroll.Y)
	}
	view.Key(ui.Cmd|ui.Shift, ui.KeyV)
	view.Frame()
	if tab.mode != mixedMode || !slices.Equal(e.Selections(), want) || e.ScrollY() != y {
		t.Fatalf("round trip restored mode=%d y=%.0f selections=%+v, want y=%.0f selections=%+v", tab.mode, e.ScrollY(), e.Selections(), y, want)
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
	if after.Y-before.Y < 30 || !view.HasText("1 / 4") || doc.reading.splitFind.count != 3 {
		t.Fatalf("find should occupy a row and mark only the rendered matches: count=%d", doc.reading.splitFind.count)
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

func TestDocumentCanScrollPastEndWhileEditing(t *testing.T) {
	text := strings.Repeat("A line of text.\n", 48) + "Last line with room to keep writing"
	for _, tc := range []struct {
		name  string
		mode  int
		label string
	}{
		{"Source", sourceMode, "Markdown source"},
		{"Mixed", mixedMode, "Live Markdown editor"},
		{"Split", splitMode, "Markdown source"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &application{drawing: newDrawing()}
			a.add([]byte(text), "notes.md")
			tab := a.active
			tab.setMode(tc.mode)
			view := ui.NewTester(a.view, 1080, 600)
			source := &tab.doc.source
			for _, height := range []int{600, 800} {
				view.SetSize(1080, height)
				bounds, ok := view.Find(tc.label)
				if !ok {
					t.Fatalf("missing editor %q", tc.label)
				}
				view.Scroll(bounds.X+bounds.W/2, bounds.Y+bounds.H/2, 0, 5000)
				last := source.LineTop(source.Buffer.LineCount()-1) - source.ScrollY()
				if ratio := last / source.ViewportHeight(); ratio < .4 || ratio > .6 {
					t.Fatalf("last line is at %.0f%% of the editor at the scroll limit", ratio*100)
				}
			}
			y := source.ScrollY()
			bounds, _ := view.Find(tc.label)
			view.ClickAt(bounds.X+72, bounds.Y+bounds.H*.75)
			view.Type(" continued")
			if got := source.Buffer.String(); got != text+" continued" {
				t.Fatal("clicking the space below the last line did not place the caret at the document end")
			}
			if got := source.ScrollY(); got != y {
				t.Fatalf("typing jumped the editor from %.0f to %.0f", y, got)
			}
		})
	}
}

func TestSaveSuggestionStartsInDocuments(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	if got := saveSuggestion(newDocument("", nil)); got != filepath.Join(home, "Documents", "Untitled.md") {
		t.Fatalf("new document suggests %q", got)
	}
	if got := saveSuggestion(newDocument("/tmp/notes.md", nil)); got != "/tmp/notes.md" {
		t.Fatalf("named document suggests %q", got)
	}
}

func TestRenameMovesFileAndAssets(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "草稿.md")
	if err := os.MkdirAll(filepath.Join(dir, "草稿.assets"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "草稿.assets", "a.png"), []byte("png"), 0644); err != nil {
		t.Fatal(err)
	}
	const src = "# 标题\n\n![Image](草稿.assets/a.png)\n"
	if err := os.WriteFile(old, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	d := newDocument(old, []byte(src))
	target := filepath.Join(dir, "定稿.md")
	if err := d.rename(target); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("the old file is still on disk")
	}
	if disk, err := os.ReadFile(target); err != nil || string(disk) != "# 标题\n\n![Image](定稿.assets/a.png)\n" {
		t.Fatalf("renamed file holds %q, %v", disk, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "定稿.assets", "a.png")); err != nil {
		t.Fatalf("the asset folder did not move: %v", err)
	}
	if d.path != target || d.source.Buffer.Modified() || d.source.Buffer.String() != "# 标题\n\n![Image](定稿.assets/a.png)\n" {
		t.Fatalf("document after rename: path %q, modified %v, text %q", d.path, d.source.Buffer.Modified(), d.source.Buffer.String())
	}
}

func TestRenameRefusesToClobber(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "a.md")
	other := filepath.Join(dir, "b.md")
	os.WriteFile(old, []byte("a"), 0644)
	os.WriteFile(other, []byte("b"), 0644)
	d := newDocument(old, []byte("a"))
	if err := d.rename(other); err == nil {
		t.Fatal("renaming onto an existing file succeeded")
	}
	if disk, _ := os.ReadFile(other); string(disk) != "b" {
		t.Fatalf("the other file was overwritten with %q", disk)
	}
	if disk, _ := os.ReadFile(old); string(disk) != "a" {
		t.Fatalf("the original file changed to %q", disk)
	}
}

func TestCommitRenameValidatesTheName(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.md")
	os.WriteFile(path, []byte("text"), 0644)
	a := &application{drawing: newDrawing()}
	a.add([]byte("text"), path)
	a.requestRename(a.active)
	a.renameText = "draft/notes.md"
	a.commitRename()
	if a.active.doc.path != path {
		t.Fatalf("an invalid name moved the file to %q", a.active.doc.path)
	}
	if a.status == "" {
		t.Fatal("an invalid name did not explain itself")
	}
	a.requestRename(a.active)
	a.renameText = "draft"
	a.commitRename()
	if got := filepath.Base(a.active.doc.path); got != "draft.md" {
		t.Fatalf("a name without an extension became %q", got)
	}
}

func TestDoubleClickTabRenamesAndEnterCommits(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(path, []byte("text"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &application{drawing: newDrawing()}
	a.add([]byte("text"), path)
	view := ui.NewTester(a.view, 900, 560)
	box, ok := view.Find("notes.md")
	if !ok {
		t.Fatal("the tab is missing")
	}
	view.ClickAt(box.X+box.W/2, box.Y+box.H/2)
	view.ClickAt(box.X+box.W/2, box.Y+box.H/2)
	view.Frame()
	if a.renaming != a.active {
		t.Fatal("double clicking the tab did not start a rename")
	}
	a.renameText = "draft.md"
	view.Key(0, ui.KeyEnter)
	view.Frame()
	if a.renaming != nil {
		t.Fatal("Enter left the rename open")
	}
	if _, err := os.Stat(filepath.Join(dir, "draft.md")); err != nil {
		t.Fatalf("Enter did not rename the file: %v", err)
	}
}

func TestEscapeCancelsRename(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.md")
	os.WriteFile(path, []byte("text"), 0644)
	a := &application{drawing: newDrawing()}
	a.add([]byte("text"), path)
	view := ui.NewTester(a.view, 900, 560)
	a.requestRename(a.active)
	view.Frame()
	a.renameText = "draft.md"
	view.Key(0, ui.KeyEscape)
	view.Frame()
	if a.renaming != nil || a.active.doc.path != path {
		t.Fatalf("Escape kept the rename: %v, %q", a.renaming, a.active.doc.path)
	}
}

func TestClickingAwayCommitsRename(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.md")
	os.WriteFile(path, []byte("text"), 0644)
	a := &application{drawing: newDrawing()}
	a.add([]byte("text"), path)
	view := ui.NewTester(a.view, 900, 560)
	a.requestRename(a.active)
	view.Frame()
	view.Frame()
	a.renameText = "draft.md"
	view.ClickAt(450, 300)
	view.Frame()
	view.Frame()
	if a.renaming != nil {
		t.Fatal("clicking the editor left the rename open")
	}
	if _, err := os.Stat(filepath.Join(dir, "draft.md")); err != nil {
		t.Fatalf("clicking away did not rename the file: %v", err)
	}
}
