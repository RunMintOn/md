package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"
)

var markdownFilter = []mygo.FileFilter{{Name: "Markdown", Extensions: []string{"md", "markdown", "mdx"}}}

func (a *application) pick() {
	a.window()
	a.dialog(func(win *mygo.Window) {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: win, Title: "Open Text Files", Multiple: true,
		})
		mygo.RunOnMain(func() {
			a.error(err)
			a.openFiles(paths)
		})
	})
}

func (a *application) dialog(run func(*mygo.Window)) {
	if a.busy || a.win == nil {
		return
	}
	a.busy = true
	win := a.win
	go func() {
		run(win)
		mygo.RunOnMain(func() {
			a.busy = false
			a.update()
		})
	}()
}

func (a *application) requestSave(t *tab, as bool) {
	if t == nil || t.doc == nil {
		return
	}
	a.dialog(func(win *mygo.Window) { a.save(win, t, as) })
}

// Runs the modal panels off the UI thread; changes to live documents stay
// on the UI thread.
func (a *application) save(win *mygo.Window, t *tab, as bool) bool {
	d := t.doc
	path := d.path
	if as || path == "" {
		suggested := saveSuggestion(d)
		var filters []mygo.FileFilter
		if d.isMarkdown() {
			filters = markdownFilter
		}
		var err error
		path, err = mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent: win, Title: "Save As", DefaultPath: suggested, Filters: filters,
			CreateDirectories: true,
		})
		if err != nil || path == "" {
			mygo.RunOnMain(func() { a.error(err) })
			return false
		}
	}
	write := func(overwrite bool) (err error) {
		mygo.RunOnMain(func() {
			if i := a.indexPath(path); i >= 0 && a.tabs[i] != t {
				err = errors.New("the file is already open in another tab")
				return
			}
			err = d.save(path, overwrite)
			if err == nil {
				if !d.isMarkdown() {
					t.setMode(sourceMode)
				}
				a.status = ""
				a.noteRecent(path)
			}
			a.update()
		})
		return
	}
	err := write(false)
	if errors.Is(err, errChanged) {
		result, dialogErr := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: win, Type: mygo.MessageWarning, Title: "File changed on disk",
			Message: "Replace the disk copy with this draft?",
			Buttons: []string{"Overwrite", "Cancel"}, DefaultButton: 1, CancelButton: 1,
		})
		if dialogErr != nil || result.Button != 0 {
			mygo.RunOnMain(func() { d.conflict = true; a.error(dialogErr) })
			return false
		}
		err = write(true)
	}
	mygo.RunOnMain(func() { a.error(err) })
	return err == nil
}

// saveSuggestion is where the panel starts: a document that has a file
// starts at it, and a new one starts in Documents rather than wherever the
// panel was left last.
func saveSuggestion(d *document) string {
	if d.path != "" {
		return d.path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "Untitled.md"
	}
	return filepath.Join(home, "Documents", "Untitled.md")
}

func (a *application) revert(t *tab) {
	if t == nil || t.doc == nil || t.doc.path == "" {
		return
	}
	a.dialog(func(win *mygo.Window) {
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: win, Type: mygo.MessageQuestion, Title: "Revert to Saved",
			Message: "Discard the draft and reload this file?",
			Buttons: []string{"Revert", "Cancel"}, DefaultButton: 1, CancelButton: 1,
		})
		if err != nil || result.Button != 0 {
			mygo.RunOnMain(func() { a.error(err) })
			return
		}
		data, err := readTextFile(t.doc.path)
		mygo.RunOnMain(func() {
			if err == nil {
				t.doc.reset(data)
				a.status = ""
			}
			a.error(err)
		})
	})
}

func (a *application) requestClose(t *tab, quit bool) {
	list := []*tab{t}
	if t == nil {
		list = slices.Clone(a.tabs)
	}
	a.dialog(func(win *mygo.Window) {
		discarded := map[*tab]bool{}
		for _, t := range list {
			dirty := false
			mygo.RunOnMain(func() {
				dirty = t.dirty()
			})
			if !dirty {
				continue
			}
			if t.doc == nil {
				result, err := mygo.Dialog.Message(mygo.MessageOptions{
					Parent: win, Type: mygo.MessageQuestion, Title: "Close Text Diff",
					Message: "Discard this temporary comparison?",
					Buttons: []string{"Discard", "Cancel"}, DefaultButton: 1, CancelButton: 1,
				})
				if err != nil || result.Button != 0 {
					mygo.RunOnMain(func() { a.error(err) })
					return
				}
				discarded[t] = true
				continue
			}
			result, err := mygo.Dialog.Message(mygo.MessageOptions{
				Parent: win, Type: mygo.MessageQuestion, Title: "Save Changes",
				Message: "Save changes to " + t.name() + "?",
				Buttons: []string{"Save", "Don't Save", "Cancel"}, CancelButton: 2,
			})
			if err != nil || result.Button == 2 {
				mygo.RunOnMain(func() { a.error(err) })
				return
			}
			if result.Button == 1 {
				discarded[t] = true
			}
			if result.Button == 0 && !a.save(win, t, false) {
				return
			}
		}
		mygo.RunOnMain(func() {
			if t == nil {
				a.saveSession()
				a.closing = true
				if quit {
					mygo.App.Quit()
				} else {
					win.Close()
				}
				return
			}
			if !discarded[t] {
				a.rememberClosed(t)
			}
			i := slices.Index(a.tabs, t)
			a.tabs = slices.Delete(a.tabs, i, i+1)
			if a.active == t {
				if len(a.tabs) == 0 {
					a.active = nil
					a.add(nil, "")
				} else {
					a.selectTab(a.tabs[min(i, len(a.tabs)-1)])
				}
			}
			a.update()
		})
	})
}
