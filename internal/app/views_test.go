package app

import (
	"fmt"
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

func TestAppNameIncludesBuildVersion(t *testing.T) {
	label := "rcmd-nsgo"
	if version := core.App().Version; version != "" {
		label += " " + version
	}
	if got := appName(); got != label {
		t.Fatalf("app name = %q, want %q", got, label)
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
				return s.SettingsView(cx)
			}, nsgotest.Size(680, 760))

			for _, id := range []string{"assign-search", "ignored-bundle"} {
				if id == "ignored-bundle" {
					app.Press("id:board-filter-ignored")
				}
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

func TestShortcutBoardUsesWindowAppearanceAndEqualTiles(t *testing.T) {
	for _, appearance := range []core.Appearance{core.AppearanceLight, core.AppearanceDark} {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			cx.SetSubtreeAppearance(appearance)
			return New(cx).SettingsView(cx)
		}, nsgotest.Size(1040, 640))
		first := app.Find("id:shortcut-key-a")
		last := app.Find("id:shortcut-key-z")
		if diff := first.Frame.Size.Width - last.Frame.Size.Width; diff < -1 || diff > 1 {
			t.Fatalf("last row tile width = %v, first row width = %v", last.Frame.Size.Width, first.Frame.Size.Width)
		}
		for _, tile := range []*nsgotest.View{first, last} {
			for _, child := range []*nsgotest.View{tile.Children[0].Children[0], tile.Children[1].Children[0]} {
				if ratio := textContrast(child.TextStyle.Color, tile.Style.Background); ratio < 4.5 {
					t.Errorf("tile text contrast = %.2f:1 in %v", ratio, appearance)
				}
			}
		}
		red, _, _, _ := app.Find("id:shortcut-board").Style.Background.Components()
		if (red > 0.5) != (appearance == core.AppearanceLight) {
			t.Errorf("board background does not follow appearance %v", appearance)
		}
	}
}

func TestShortcutBoardDisplaysAvailableIcons(t *testing.T) {
	const png = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aN1sAAAAASUVORK5CYII="
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s := New(cx)
		s.settings.Assign("w", "wechat", "微信")
		s.settings.Assign("e", "editor", "Editor")
		s.settings.Assign("b", "browser", "Browser")
		s.known.Set([]helper.App{{BundleID: "wechat", Name: "微信", Icon: png}})
		s.settingsIcons.Set(map[string]string{"editor": png})
		return s.SettingsView(cx)
	}, nsgotest.Size(1040, 640))
	app.Find("id:shortcut-icon-w")
	app.Find("id:shortcut-icon-e")
	app.Find("id:shortcut-icon-b-fallback")
	app.Find("id:settings-app-logo")
	for _, id := range []string{"settings-app-logo", "shortcut-icon-w"} {
		if radius := app.Find("id:" + id).Style.CornerRadius; radius <= 0 {
			t.Errorf("%s has no rounded corners", id)
		}
	}
	if len(app.QueryMounted("id:shortcut-icon-a")) != 0 {
		t.Fatal("empty keys should not show an application icon")
	}
	app.Press("id:board-filter-bound")
	app.Find("id:shortcut-list-icon-wechat")
	app.Find("id:shortcut-list-icon-editor")
	app.Press("id:shortcut-app-editor")
	app.Find("id:shortcut-detail-icon")
}

func TestShortcutBoardAssignsAndProtectsExistingKeys(t *testing.T) {
	var state *State
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = New(cx)
		state.settings.Assign("w", "wechat", "WeChat")
		state.known.Set([]helper.App{
			{Name: "WeChat", BundleID: "wechat"},
			{Name: "Browser", BundleID: "browser"},
		})
		return state.SettingsView(cx)
	}, nsgotest.Size(680, 760))

	app.Press("id:shortcut-key-x")
	app.Press("id:shortcut-app-browser")
	if got := state.settings.Assignments["x"]; got != "browser" {
		t.Fatalf("pickable app binding = %q, want browser", got)
	}
	app.Press("id:shortcut-key-w")
	app.Press("id:shortcut-edit")
	if field := app.Find("id:shortcut-letter-editor"); !field.Focused {
		t.Fatal("changing a key should focus the editor")
	}
	app.KeyPress("id:shortcut-letter-editor", "x")
	if state.settings.Assignments["x"] != "browser" || state.settings.Assignments["w"] != "wechat" {
		t.Fatal("an occupied key should not overwrite either binding")
	}
	app.Press("id:shortcut-remove")
	if got := state.settings.Assignments["w"]; got != "" {
		t.Fatalf("Remove left a binding for w: %q", got)
	}
}

func TestShortcutPickerScrollsToLastApp(t *testing.T) {
	var state *State
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = New(cx)
		var apps []helper.App
		for i := range 30 {
			name := fmt.Sprintf("App %02d", i)
			apps = append(apps, helper.App{Name: name, BundleID: fmt.Sprintf("app-%02d", i)})
		}
		state.known.Set(apps)
		return state.SettingsView(cx)
	}, nsgotest.Size(1040, 640))

	app.Press("id:shortcut-key-m")
	const last = "id:shortcut-app-app-29"
	const scrollToEnd = 2400
	app.Scroll("id:shortcut-board", scrollToEnd)
	app.Find(last)
	app.Scroll("id:shortcut-board", -scrollToEnd)
	app.Find("id:shortcut-key-m")
	app.Resize(820, 500)
	app.Scroll("id:shortcut-board", scrollToEnd)
	app.Press(last)
	if got := state.settings.Assignments["m"]; got != "app-29" {
		t.Fatalf("binding for m = %q, want app-29", got)
	}
}

func TestShortcutBoardUnifiesRunningAndSavedApps(t *testing.T) {
	var state *State
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = New(cx)
		state.settings.Assign("w", "wechat", "微信")
		state.settings.Assign("0", "archive", "Archive")
		state.known.Set([]helper.App{{Name: "微信", BundleID: "wechat"}, {Name: "微信", BundleID: "wechat"}})
		return state.SettingsView(cx)
	}, nsgotest.Size(680, 760))
	app.Press("id:board-filter-bound")
	if got := len(app.QueryMounted("id:shortcut-app-wechat")); got != 1 {
		t.Fatalf("running and assigned app appears %d times, want once", got)
	}
	app.Find("id:shortcut-app-archive")
	app.Press("id:board-filter-all")
	app.Press("id:board-key-group")
	app.Press("id:shortcut-key-0")
	app.Press("id:shortcut-ignore")
	app.Press("id:shortcut-key-0")
	app.Press("id:shortcut-restore")
	if state.settings.IsIgnored("archive") || state.settings.Assignments["0"] != "archive" {
		t.Fatal("restoring an ignored app should preserve its saved binding")
	}
	app.Press("id:settings-general")
	app.Find("role:switch 快捷分配字母")
}

func TestSettingsTextFieldsPreserveDraftsWhileUnmounted(t *testing.T) {
	var state *State
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = New(cx)
		state.known.Set([]helper.App{{Name: "Browser", BundleID: "browser"}, {Name: "Chat", BundleID: "chat"}})
		return state.SettingsView(cx)
	}, nsgotest.Size(680, 760))

	if len(app.QueryMounted("id:ignored-bundle")) != 0 || len(app.QueryMounted("id:assign-search")) != 0 {
		t.Fatal("idle settings fields should not mount native editors")
	}
	app.Press("id:assign-search-display")
	app.Type("id:assign-search", "Browser")
	app.Find("id:shortcut-app-browser")
	if len(app.QueryMounted("id:shortcut-app-chat")) != 0 {
		t.Fatal("typing should filter the app list")
	}
	app.Press("id:board-filter-ignored")
	app.Find("text:com.example.app")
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
