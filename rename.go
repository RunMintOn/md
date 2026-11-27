package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// requestRename starts an inline rename on a tab: its name becomes an
// editable field until Enter, Escape or a click elsewhere.
func (a *application) requestRename(t *tab) {
	if t == nil || t.doc == nil {
		return
	}
	if t.doc.path == "" {
		a.error(errors.New("Save this document before renaming it."))
		return
	}
	a.renaming, a.renameText, a.renameFocused = t, filepath.Base(t.doc.path), false
	a.update()
}

// commitRename moves the file when the name changed. An empty name or the
// name it already has leaves everything as it is.
func (a *application) commitRename() {
	t := a.renaming
	a.renaming, a.renameFocused = nil, false
	if t == nil || t.doc == nil {
		a.update()
		return
	}
	name := strings.TrimSpace(a.renameText)
	old := t.doc.path
	if name == "" || name == filepath.Base(old) {
		a.update()
		return
	}
	if strings.ContainsAny(name, "/\\:") || name == "." || name == ".." {
		a.error(errors.New("A file name cannot contain a slash or a colon."))
		return
	}
	if filepath.Ext(name) == "" {
		name += filepath.Ext(old)
	}
	path := filepath.Join(filepath.Dir(old), name)
	if _, err := os.Stat(path); err == nil {
		a.error(errors.New(name + " already exists."))
		return
	}
	if err := t.doc.rename(path); err != nil {
		a.error(err)
		return
	}
	a.noteRecent(path)
	a.status = ""
	a.update()
}

func (a *application) cancelRename() {
	a.renaming, a.renameFocused = nil, false
	a.update()
}
