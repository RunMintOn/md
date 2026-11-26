package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestThemePickerAndLightPaperSurviveRestart(t *testing.T) {
	a := &application{prefsPath: filepath.Join(t.TempDir(), "settings.json"), settingsPage: appearancePage}
	a.prefs.Appearance = 2
	view := ui.NewTester(a.settingsView, 660, 520)
	view.SetDark(true)
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Indigo")
	if a.prefs.paperColor() != themePresets[2].color {
		t.Fatalf("did not apply Indigo: %+v", a.prefs.ThemeColor)
	}
	click("Light paper")
	click("Custom theme color")
	if out := os.Getenv("MD_EDITOR_SCREENSHOTS"); out != "" {
		saveTestImage(t, filepath.Join(out, "settings-theme-picker.png"), view.Image())
	}
	click("Green")
	restarted := &application{prefsPath: a.prefsPath}
	restarted.loadPreferences()
	style := newEditorStyle(true, restarted.prefs.BrightPaper, restarted.prefs.paperColor())
	if style.source.Background != ui.Hex("#FDFCF9") || !style.ui.Dark {
		t.Fatal("light paper did not survive in dark mode")
	}
	if got := restarted.prefs.paperColor().rgb(); got != ui.Hex("#22C55E") {
		t.Fatalf("saved custom color = %v, want green", got)
	}
}

func TestPaperColorsAcrossThemes(t *testing.T) {
	themes := []themeColor{{H: 60, S: 100, B: 100}, {H: 0, S: 0, B: 0}}
	for _, preset := range themePresets {
		themes = append(themes, preset.color)
	}
	for _, theme := range themes {
		for _, test := range []struct {
			dark, bright    bool
			source, preview string
		}{
			{false, false, "#FDFCF9", "#FFFEFB"},
			{true, false, "#17181B", "#191A1D"},
			{true, true, "#FDFCF9", "#FFFEFB"},
		} {
			s := newEditorStyle(test.dark, test.bright, theme)
			if s.source.Background != ui.Hex(test.source) || s.paper != ui.Hex(test.preview) {
				t.Fatalf("theme %+v tinted the paper", theme)
			}
			for _, pair := range []struct {
				ink, surface ui.Color
				min          float64
			}{
				{s.reading[0][normalZoom].Link, s.paper, 4.5},
				{s.source.LineNumber, s.source.Background, 4.5},
				{s.ui.TextMuted, s.deskBottom, 4.5},
				{s.ui.Border, s.ui.Surface, 3},
			} {
				if ratio := contrast(pair.ink, pair.surface); ratio < pair.min {
					t.Errorf("theme %+v: %v on %v has %.2f contrast, want %.1f", theme, pair.ink, pair.surface, ratio, pair.min)
				}
			}
		}
	}
}

func TestSelectedTextStatisticsUseOnlySelection(t *testing.T) {
	a := &application{}
	a.add([]byte("甲乙\nhello world!\n尾"), "/tmp/stats.md")
	d := a.active.doc
	full, selected := d.statistics()
	if selected || full.han != 3 || full.words != 2 || full.chars != 17 || full.tokens(preferences{}) != 8 {
		t.Fatalf("full document statistics = %+v (selected %v)", full, selected)
	}
	d.source.Select(0, len("甲乙"))
	got, selected := d.statistics()
	if !selected || got.han != 2 || got.words != 0 || got.chars != 2 || got.tokens(preferences{}) != 3 {
		t.Fatalf("selected statistics = %+v (selected %v)", got, selected)
	}
}
