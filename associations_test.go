package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDefaultAppsPage(t *testing.T) {
	a := &application{associations: associationSettings{current: map[string]defaultHandler{
		"net.daringfireball.markdown":    {name: "md", isMD: true},
		"public.python-script":           {name: "Xcode"},
		"com.netscape.javascript-source": {name: "Quark"},
	}}}
	view := ui.NewTester(a.settingsView, 660, 520)
	if err := view.Click("Default Apps"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"Filter file types", ".md, .markdown", ".py", "Xcode", "Set .py to md"} {
		bounds, ok := view.Find(label)
		if !ok || bounds.Y < 0 || bounds.Y+bounds.H > 520 {
			t.Fatalf("%q isn't visible in the settings window", label)
		}
	}
	if out := os.Getenv("MD_EDITOR_SCREENSHOTS"); out != "" {
		saveTestImage(t, filepath.Join(out, "settings-default-apps.png"), view.Image())
	}
}

func TestDefaultAppsFiltersAndAppliesOnlyClickedType(t *testing.T) {
	var state associationSettings
	var applied string
	view := ui.NewTester(func(c *ui.Context) {
		state.view(c, &preferences{}, func(id string) { applied = id }, func() {})
	}, 660, 520)
	if err := view.Click("Filter file types"); err != nil {
		t.Fatal(err)
	}
	view.Type(".py")
	if _, ok := view.Find(".md, .markdown"); ok {
		t.Fatal("filter left an unrelated type visible")
	}
	if err := view.Click("Set .py to md"); err != nil {
		t.Fatal(err)
	}
	if applied != "public.python-script" {
		t.Fatalf("applied type = %q, want Python", applied)
	}
}

func TestRestoresMostRecentSuccessfulDefaultAppAcrossRestart(t *testing.T) {
	a := &application{prefsPath: filepath.Join(t.TempDir(), "settings.json")}
	current := map[string]defaultHandler{
		"text":     {name: "TextEdit", path: "/TextEdit.app"},
		"markdown": {name: "Other", path: "/Other.app"},
	}
	lookup := func(id string) defaultHandler { return current[id] }
	var requested, destination string
	var reply func(string, bool)
	set := func(id, target string, done func(string, bool)) {
		requested, destination, reply = id, target, done
	}
	a.changeAssociation("text", "", lookup, set)
	a.changeAssociation("markdown", "", lookup, set)
	if requested != "text" || a.prefs.LastDefault != nil {
		t.Fatalf("in-flight request = %q, undo = %+v", requested, a.prefs.LastDefault)
	}
	current["text"] = defaultHandler{name: "md", isMD: true, path: "/md.app"}
	reply("", false)
	a.changeAssociation("markdown", "", lookup, set)
	reply("", true)

	restarted := &application{prefsPath: a.prefsPath}
	restarted.loadPreferences()
	last := restarted.prefs.LastDefault
	if last == nil || last.Type != "text" || last.Path != "/TextEdit.app" {
		t.Fatalf("undo after restarting = %+v, want TextEdit for text", last)
	}
	restarted.changeAssociation(last.Type, last.Path, lookup, set)
	if requested != "text" || destination != "/TextEdit.app" {
		t.Fatalf("restore request = %q %q", requested, destination)
	}
	current["text"] = defaultHandler{name: "TextEdit", path: "/TextEdit.app"}
	reply("", false)
	if restarted.prefs.LastDefault != nil {
		t.Fatal("successful restoration left a stale undo")
	}
}
