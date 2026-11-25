package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDefaultAppsPage(t *testing.T) {
	a := &application{associations: associationSettings{current: map[string]defaultHandler{
		"net.daringfireball.markdown":    {name: "md", isMD: true},
		"public.python-script":           {name: "Xcode"},
		"com.netscape.javascript-source": {name: "Quark"},
	}}}
	view := ui.NewTester(a.settingsView, 510, 360)
	if err := view.Click("Default Apps"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"Select All", ".md, .markdown", ".py", "Xcode", "Make md the Default"} {
		bounds, ok := view.Find(label)
		if !ok || bounds.Y < 0 || bounds.Y+bounds.H > 360 {
			t.Fatalf("%q isn't visible in the settings window", label)
		}
	}
	if out := os.Getenv("MD_EDITOR_SCREENSHOTS"); out != "" {
		saveTestImage(t, filepath.Join(out, "settings-default-apps.png"), view.Image())
	}
}

func TestDefaultAppsAppliesOnlySelectedType(t *testing.T) {
	var state associationSettings
	var applied []string
	view := ui.NewTester(func(c *ui.Context) {
		state.view(c, func(ids []string) { applied = ids })
	}, 510, 300)
	for _, label := range []string{".py", "Make md the Default"} {
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(applied, []string{"public.python-script"}) {
		t.Fatalf("applied content types = %v, want only Python", applied)
	}
}

func TestDefaultAppRequestsWaitForConfirmation(t *testing.T) {
	var requests []string
	var reply func(string, bool)
	var finished bool
	changeAssociations([]string{"public.python-script", "com.netscape.javascript-source", "public.json"}, func(id string, next func(string, bool)) {
		requests = append(requests, id)
		reply = next
	}, func(string) {
		finished = true
	})
	if !slices.Equal(requests, []string{"public.python-script"}) || finished {
		t.Fatalf("requests before the first confirmation: %v", requests)
	}
	reply("", false)
	if !slices.Equal(requests, []string{"public.python-script", "com.netscape.javascript-source"}) || finished {
		t.Fatalf("requests after the first confirmation: %v", requests)
	}
	reply("cancelled", true)
	if len(requests) != 2 || !finished {
		t.Fatalf("batch did not stop after cancellation: %v", requests)
	}
}
