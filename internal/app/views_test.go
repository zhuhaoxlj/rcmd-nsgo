package app

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/mark/rcmd-nsgo/internal/helper"
	"github.com/mark/rcmd-nsgo/internal/model"
)

func TestMissingPermissionSettings(t *testing.T) {
	for _, tc := range []struct {
		name        string
		permissions helper.Permission
		want        string
	}{
		{"both missing", helper.Permission{}, accessibilitySettings},
		{"only accessibility missing", helper.Permission{InputMonitoring: true}, accessibilitySettings},
		{"only input monitoring missing", helper.Permission{Accessibility: true}, inputMonitoringSettings},
		{"both granted", helper.Permission{Accessibility: true, InputMonitoring: true}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := missingPermissionSettings(tc.permissions); got != tc.want {
				t.Fatalf("settings URL = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSettingsFooterShowsBuildVersion(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return New(cx).SettingsView(cx)
	}, nsgotest.Size(680, 760))
	label := "rcmd-nsgo"
	if version := core.App().Version; version != "" {
		label += " " + version
	}
	app.Find("text:" + label + " · 用 NSGo 复刻的 rcmd。")
}

func TestSettingsInputContrast(t *testing.T) {
	for _, test := range []struct {
		name       string
		appearance core.Appearance
	}{{"light", core.AppearanceLight}, {"dark", core.AppearanceDark}} {
		t.Run(test.name, func(t *testing.T) {
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				cx.SetSubtreeAppearance(test.appearance)
				s := New(cx)
				s.pickable.Set([]helper.App{{Name: "Chrome", BundleID: "chrome", Windows: 1}})
				return s.SettingsView(cx)
			}, nsgotest.Size(680, 760))

			for _, id := range []string{"assign-search", "pick-key-chrome", "ignored-bundle"} {
				app.Press("id:" + id + "-display")
				selector := "id:" + id
				field := app.Find(selector)
				for _, color := range []core.Color{field.Input.Style.Color, field.Input.PlaceholderColor} {
					if ratio := textContrast(color, field.Style.Background); ratio < 4.5 {
						t.Errorf("%s: contrast %.2f:1, want at least 4.5:1", selector, ratio)
					}
				}
			}
		})
	}
}

func TestAssignmentKeyEditorsMountOnlyWhileEditing(t *testing.T) {
	var state *State
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = New(cx)
		state.settings.Assign("w", "wechat", "WeChat")
		state.pickable.Set([]helper.App{
			{Name: "WeChat", BundleID: "wechat"},
			{Name: "Browser", BundleID: "browser"},
		})
		return state.SettingsView(cx)
	}, nsgotest.Size(680, 760))

	for _, id := range []string{"assign-key-wechat", "pick-key-wechat", "pick-key-browser"} {
		app.Find("id:" + id + "-display")
		if len(app.QueryMounted("id:"+id)) != 0 {
			t.Fatalf("%s mounted a text editor before editing", id)
		}
	}
	app.Press("id:pick-key-browser-display")
	if field := app.Find("id:pick-key-browser"); !field.Focused {
		t.Fatal("the slot should focus its editor when pressed")
	}
	app.Press("id:assign-search-display")
	if len(app.QueryMounted("id:pick-key-browser")) != 0 {
		t.Fatal("the editor should unmount on blur")
	}
	app.Press("id:pick-key-browser-display")
	app.KeyPress("id:pick-key-browser", "x")
	if got := state.settings.Assignments["x"]; got != "browser" {
		t.Fatalf("pickable app binding = %q, want browser", got)
	}
	app.Press("id:assign-key-wechat-display")
	app.KeyPress("id:assign-key-wechat", "Backspace")
	if got := state.settings.Assignments["w"]; got != "" {
		t.Fatalf("Backspace left a binding for w: %q", got)
	}
}

func TestSettingsTextFieldsPreserveDraftsWhileUnmounted(t *testing.T) {
	var state *State
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = New(cx)
		state.pickable.Set([]helper.App{{Name: "Browser", BundleID: "browser"}, {Name: "Chat", BundleID: "chat"}})
		return state.SettingsView(cx)
	}, nsgotest.Size(680, 760))

	app.Find("text:com.example.app")
	if len(app.QueryMounted("id:ignored-bundle")) != 0 || len(app.QueryMounted("id:assign-search")) != 0 {
		t.Fatal("idle settings fields should not mount native editors")
	}
	app.Press("id:assign-search-display")
	app.Type("id:assign-search", "Browser")
	if len(app.QueryMounted("id:pick-key-chat-display")) != 0 {
		t.Fatal("typing should filter the app list")
	}
	app.Press("id:ignored-bundle-display")
	app.Type("id:ignored-bundle", "com.example.test")
	app.Press("id:assign-search-display")
	app.Find("text:com.example.test")
	app.Press("id:ignore-bundle")
	if !state.settings.IsIgnored("com.example.test") {
		t.Fatal("Ignore should save the draft even after the editor unmounts")
	}
	app.Find("text:com.example.app")
}

func textContrast(foreground, background core.Color) float64 {
	linear := func(value float64) float64 {
		if value <= 0.04045 {
			return value / 12.92
		}
		return math.Pow((value+0.055)/1.055, 2.4)
	}
	luminance := func(r, g, b float64) float64 {
		return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
	}
	r, g, b, alpha := foreground.Components()
	br, bg, bb, _ := background.Components()
	a := luminance(r*alpha+br*(1-alpha), g*alpha+bg*(1-alpha), b*alpha+bb*(1-alpha))
	z := luminance(br, bg, bb)
	return (max(a, z) + 0.05) / (min(a, z) + 0.05)
}

func TestSwitcherCardsKeepEqualHeights(t *testing.T) {
	entries := []Entry{
		{Letter: "a", Bundle: "single", Name: "Clash Verge", Running: true, Windows: 1},
		{Letter: "f", Bundle: "multiple", Name: "访达", Running: true, Windows: 2},
		{Letter: "v", Bundle: "stopped", Name: "Cursor"},
		{Letter: "w", Bundle: "long", Name: "A very long application name that exceeds the card width", Running: true},
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s := New(cx)
		s.entries.Set(entries)
		s.selected.Set("f")
		return s.SwitcherView(cx)
	}, nsgotest.Size(760, 500))

	var first core.Bounds
	for i, entry := range entries {
		card := app.Find("text:" + entry.Name).Parent
		if i == 0 {
			first = card.Frame
		}
		if card.Frame.Size.Height != switcherCardHeight || card.Frame.Size != first.Size || card.Frame.Origin.Y != first.Origin.Y {
			t.Errorf("card %q has frame %+v, first card %+v", entry.Name, card.Frame, first)
		}
	}
}

func TestSettingsWindowBindsCommandW(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s := New(cx)
		return s.SettingsView(cx)
	}, nsgotest.Size(680, 760))

	for _, k := range app.Keymap {
		if k == "mod+w" {
			return
		}
	}
	t.Fatalf("settings window keymap = %v, want mod+w", app.Keymap)
}

func app(name, bundle string, windows int) helper.App {
	return helper.App{BundleID: bundle, Name: name, Windows: windows, WindowsKnown: true}
}

func TestSuggestRowsKeepsAssignedLetters(t *testing.T) {
	s := model.Default()
	s.Assign("t", "com.apple.Terminal", "Terminal")
	rows := suggestRows([]helper.App{
		app("Safari", "com.apple.Safari", 2),
		app("Terminal", "com.apple.Terminal", 1),
	}, s, "")
	if len(rows) != 2 {
		t.Fatalf("rows: %+v", rows)
	}
	for _, r := range rows {
		if r.bundle == "com.apple.Terminal" && (!r.assigned || r.letter != "t") {
			t.Fatalf("terminal: %+v", r)
		}
	}
}

func TestSuggestRowsLettersDoNotCollide(t *testing.T) {
	s := model.Default()
	rows := suggestRows([]helper.App{
		app("Cindy", "com.xd.cindycn", 1),
		app("Clash Verge", "io.github.clash-verge", 1),
		app("Chat", "com.example.chat", 1),
	}, s, "")
	seen := map[string]bool{}
	for _, r := range rows {
		if r.letter == "" {
			continue
		}
		if seen[r.letter] {
			t.Fatalf("duplicate letter %q in %+v", r.letter, rows)
		}
		seen[r.letter] = true
	}
}

func TestSuggestRowsPrefersWindows(t *testing.T) {
	s := model.Default()
	rows := suggestRows([]helper.App{
		app("Hidden", "com.example.hidden", 0),
		app("Shown", "com.example.shown", 3),
	}, s, "")
	if len(rows) != 1 || rows[0].name != "Shown" {
		t.Fatalf("rows: %+v", rows)
	}
}

func TestSuggestRowsFallsBackWithoutWindows(t *testing.T) {
	// With no windows reported, every running app is still offered, so
	// the picker works before Accessibility is granted.
	s := model.Default()
	rows := suggestRows([]helper.App{
		app("A", "com.example.a", 0),
		app("B", "com.example.b", 0),
	}, s, "")
	if len(rows) != 2 {
		t.Fatalf("rows: %+v", rows)
	}
}

func TestSuggestRowsKeepsAppWithUnknownWindowCount(t *testing.T) {
	s := model.Default()
	rows := suggestRows([]helper.App{
		{BundleID: "com.example.slow", Name: "Slow"},
		app("Shown", "com.example.shown", 3),
	}, s, "")
	if len(rows) != 2 {
		t.Fatalf("rows: %+v", rows)
	}
}

func TestBuildEntriesUsesWindowCountsForCurrentPID(t *testing.T) {
	const bundle = "com.example.app"
	s := &State{
		settings:     model.Default(),
		windowCounts: map[windowCountKey]int{{bundle, 42}: 3},
	}
	for pid, want := range map[int]int{42: 3, 43: 0} {
		entries := s.buildEntries([]helper.App{{BundleID: bundle, Name: "App", PID: pid}})
		if len(entries) != 1 || entries[0].Windows != want {
			t.Fatalf("PID %d: got %+v, want %d windows", pid, entries, want)
		}
	}
}

func TestSuggestRowsSearchKeepsLetters(t *testing.T) {
	s := model.Default()
	apps := []helper.App{
		app("alpha", "com.example.alpha", 1),
		app("bravo", "com.example.bravo", 1),
	}
	all := suggestRows(apps, s, "")
	filtered := suggestRows(apps, s, "bravo")
	if len(filtered) != 1 {
		t.Fatalf("filtered: %+v", filtered)
	}
	for _, r := range all {
		if r.name == "bravo" && r.letter != filtered[0].letter {
			t.Fatalf("search changed the suggested letter: %q vs %q", r.letter, filtered[0].letter)
		}
	}
}

func TestLastLetter(t *testing.T) {
	for in, want := range map[string]string{
		"w":   "w",
		"Aw":  "w", // typing over the letter already there
		"A":   "a", // the letter there now
		"w!":  "w", // punctuation after the key
		"":    "",  // cleared
		"  ":  "",  // no key at all
		"微信W": "w", // non-latin before the key
	} {
		if got := lastLetter(in); got != want {
			t.Fatalf("lastLetter(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBuildEntriesSkipsIgnoredEvenWhenAssigned(t *testing.T) {
	s := &State{settings: model.Default()}
	s.settings.Assign("s", "com.apple.Safari", "Safari")
	s.settings.Ignore("com.apple.Safari")
	entries := s.buildEntries([]helper.App{app("Safari", "com.apple.Safari", 1)})
	for _, e := range entries {
		if e.Bundle == "com.apple.Safari" {
			t.Fatalf("ignored app still listed: %+v", entries)
		}
	}
	// Its letter stays reserved, so another app cannot quietly take it.
	if entries = s.buildEntries([]helper.App{app("Slack", "com.tinyspeck.slackmacgap", 1)}); entries[0].Letter == "s" {
		t.Fatalf("ignored app's letter was handed out: %+v", entries)
	}
}
