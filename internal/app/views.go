package app

import (
	"runtime"
	"sort"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/mark/rcmd-nsgo/internal/helper"
	"github.com/mark/rcmd-nsgo/internal/i18n"
	"github.com/mark/rcmd-nsgo/internal/model"
	"github.com/mark/rcmd-nsgo/packaging/icon"
)

const (
	accessibilitySettings   = "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"
	inputMonitoringSettings = "x-apple.systempreferences:com.apple.preference.security?Privacy_ListenEvent"
)

func missingPermissionSettings(p helper.Permission) string {
	if !p.Accessibility {
		return accessibilitySettings
	}
	if !p.InputMonitoring {
		return inputMonitoringSettings
	}
	return ""
}

// wrapped lets a line break inside its column instead of running past it.
func wrapped(t core.Text) core.Text {
	t.Style.WhiteSpace = core.WhiteSpaceNormal
	// A percentage width makes the line definite, which is what the text
	// layout needs before it will break a long CJK run.
	t.Style.Width = core.Pct(100)
	return t
}

func settingsInput(c ui.Colors, input core.Input) core.Input {
	// Match ui.Input's geometry, with a higher-contrast placeholder.
	input.StyleFunc = func() core.Style {
		return core.Style{
			Height: core.Pt(ui.ButtonHeight), Padding: core.Symmetric(0, 10), CornerRadius: ui.RadiusControl,
			FontSize: 13, Color: c.Text(), PlaceholderColor: ui.Mix(c.Field(), c.Text(), 0.75),
			Background: c.Field(), BorderWidth: 1, BorderColor: c.FieldBorder(),
			CaretColor: c.Accent(), SelectionColor: c.Now().Selection,
			Hover: &core.Style{BorderColor: ui.Mix(c.FieldBorder(), c.Text(), 0.25)},
			Focus: &core.Style{BorderColor: c.Accent()},
		}
	}
	return input
}

// Draw idle text with the scroll content. On macOS an Input hosts a separate
// NSTextField, so only mount that editor while the field is being edited.
func editableSettingsField(cx *core.Scope, c ui.Colors, input core.Input) core.Node {
	editing := core.NewSignal(cx, false)
	input.AutoFocus = true
	input.OnBlur = func() { editing.Set(false) }
	field := settingsInput(c, input)
	return core.Dynamic(func(*core.Scope) core.Node {
		if editing.Get() {
			return field
		}
		text := input.Value()
		color := c.Text
		if text == "" {
			text = input.Placeholder
			color = func() core.Color { return ui.Mix(c.Field(), c.Text(), 0.75) }
		}
		label := input.Label
		if text != "" {
			label += " · " + text
		}
		weight := ui.Regular
		centered := input.Style.TextAlign == core.TextAlignCenter
		if centered {
			weight = ui.Medium
		}
		caption := ui.Text(text, 13, weight, color)
		caption.MaxLines = 1
		caption.EllipsizeMode = core.EllipsizeTail
		return core.View{
			Style: input.Style,
			StyleFunc: func() core.Style {
				style := field.StyleFunc()
				style.JustifyContent = core.JustifyCenter
				if centered {
					style.AlignItems = core.AlignCenter
					style.Padding = core.Edges{}
				}
				style.FocusVisible = ui.FocusRing(cx, 2)
				return style
			},
			Role: core.RoleButton, Label: label, TestID: input.TestID + "-display",
			OnPress:  func(core.PressEvent) { editing.Set(true) },
			Children: []core.Node{caption},
		}
	})
}

func letterBadge(cx *core.Scope, letter string, filled bool) core.Node {
	c := ui.ColorsOf(cx)
	// On the filled badge the letter sits on the accent, so it takes the
	// accent's own text color; the card's text color would be unreadable
	// there.
	badgeColor := func() core.Color {
		if filled {
			return c.OnAccent()
		}
		return c.Text()
	}
	return core.View{
		Style: core.Style{
			Width: core.Pt(26), Height: core.Pt(26), CornerRadius: 7,
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Background: c.Inset(), BorderWidth: 1, BorderColor: c.Border(),
		},
		StyleFunc: func() core.Style {
			if filled {
				return core.Style{Width: core.Pt(26), Height: core.Pt(26), CornerRadius: 7,
					AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
					Background: c.AccentFill(), BorderWidth: 1, BorderColor: c.Accent()}
			}
			return core.Style{Width: core.Pt(26), Height: core.Pt(26), CornerRadius: 7,
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				Background: c.Inset(), BorderWidth: 1, BorderColor: c.Border()}
		},
		Children: []core.Node{core.Text{Content: strings.ToUpper(letter), Style: core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold, Color: badgeColor()}}},
	}
}

// SettingsView is the window the menu bar item opens. Switching the
// language builds it again, so its text follows at once.
func (s *State) SettingsView(cx *core.Scope) core.Node {
	// A menu bar app has no main menu, so the standard ⌘W "Close" item is
	// missing and the window would not respond to it. Bind the shortcut
	// here and hide the window as its close button does.
	cx.OnKeyWith("mod+w", core.KeyOptions{When: core.KeyAlways}, func() {
		if s.settingsWindow != nil {
			s.settingsWindow.Hide()
		}
	})
	page := core.NewSignal(cx, "shortcuts")
	return core.Dynamic(func(cx *core.Scope) core.Node {
		_ = s.lang.Get()
		return s.settingsBody(cx, page)
	})
}

func (s *State) keyboardLabels() (trigger, assignment string) {
	if runtime.GOOS == "windows" || runtime.GOOS == "linux" {
		return s.tr("key.rightAlt"), s.tr("key.leftAlt")
	}
	return s.tr("key.rightCommand"), "Option"
}

func (s *State) settingsBody(cx *core.Scope, page *core.Signal[string]) core.Node {
	c := ui.ColorsOf(cx)
	secondary := func() core.Color { return ui.Mix(c.Surface(), c.Text(), 0.78) }
	loginOn := core.NewSignal(cx, false)
	if runtime.GOOS == "darwin" {
		desktop.LaunchAtLogin(cx, func(on bool) { cx.Post(func() { loginOn.Set(on) }) })
		s.refreshPermissions()
	}
	s.refreshPickableApps()

	card := func(children ...core.Node) core.Node {
		return core.View{Style: core.Style{
			Direction: core.Column, AlignItems: core.AlignStretch, Gap: 10, Padding: core.All(16), CornerRadius: 12,
			Background: c.Surface(), BorderWidth: 1, BorderColor: c.Border(),
		}, Children: children}
	}

	permRow := func(glyph func() *core.SVG, name string, ok func() bool) core.Node {
		return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.Symmetric(9, 10), CornerRadius: ui.RadiusControl, Background: c.Inset()}, Children: []core.Node{
			ui.Icon(glyph, 17, c.Text),
			core.View{Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0)}, Children: []core.Node{wrapped(ui.Text(name, 13, ui.Medium, c.Text))}},
			ui.Badge{TextFunc: func() string {
				if ok() {
					return s.tr("permissions.granted")
				}
				return s.tr("permissions.needed")
			}, VariantFunc: func() ui.BadgeVariant {
				if ok() {
					return ui.BadgeUp
				}
				return ui.BadgeWarn
			}},
		}}
	}

	behaviorRow := func(glyph func() *core.SVG, label, detail string, checked func() bool, onChange func(bool)) core.Node {
		// A switch animates the value its Checked returns, and only
		// recomputes that when what Checked read changes. Reading a plain
		// settings field subscribes to nothing, so the knob stayed where it
		// was after a press — the setting changed, the switch did not.
		// Reading version makes the saved state part of what it follows.
		live := func() bool {
			_ = s.version.Get()
			return checked()
		}
		return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, Padding: core.Symmetric(9, 10), CornerRadius: ui.RadiusControl, Background: c.Inset()}, Children: []core.Node{
			ui.Icon(glyph, 18, c.Text),
			core.View{Style: core.Style{Gap: 3, FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0)}, Children: []core.Node{
				wrapped(ui.Text(label, 13, ui.Medium, c.Text)), wrapped(ui.Text(detail, 12, ui.Regular, secondary)),
			}},
			core.View{Style: core.Style{FlexShrink: 0}, Children: []core.Node{ui.Switch{Label: label, Checked: live, OnChange: onChange}}},
		}}
	}

	trigger, assignment := s.keyboardLabels()
	subtitle := "settings.subtitle"
	if runtime.GOOS == "linux" {
		subtitle = "settings.subtitleLinux"
	}
	var permissions []core.Node
	if runtime.GOOS == "darwin" {
		permissions = append(permissions, card(
			ui.Text(s.tr("permissions.title"), 15, ui.Semibold, c.Text),
			wrapped(ui.Text(s.tr("permissions.detail"), 12, ui.Regular, secondary)),
			permRow(lucide.Accessibility, s.tr("permissions.accessibility"), func() bool { return s.permission.Get().Accessibility }),
			permRow(lucide.Keyboard, s.tr("permissions.inputMonitoring"), func() bool { return s.permission.Get().InputMonitoring }),
			core.View{Style: core.Style{Direction: core.Row, Gap: 8, Wrap: core.Wrap}, Children: []core.Node{
				ui.Button{Text: s.tr("permissions.request"), Variant: ui.ButtonPrimary, OnPress: func() {
					s.checkPermissions(func(p helper.Permission) {
						if url := missingPermissionSettings(p); url != "" {
							cx.OpenURL(url, nil)
						}
					})
				}},
				ui.Button{Text: s.tr("permissions.open"), Variant: ui.ButtonSecondary, OnPress: func() {
					cx.OpenURL(accessibilitySettings, nil)
				}},
				ui.Button{Text: s.tr("permissions.recheck"), Variant: ui.ButtonGhost, OnPress: s.refreshPermissions},
			}},
			ui.Textf(func() string { return s.status.Get() }, 12, ui.Regular, secondary),
			core.Dynamic(func(*core.Scope) core.Node {
				p := s.permission.Get()
				if p.Accessibility && p.InputMonitoring {
					return core.Group(nil)
				}
				return ui.Text(s.tr("permissions.stale"), 10, ui.Regular, c.Danger)
			}),
		))
	} else {
		permissions = append(permissions, wrapped(ui.Textf(func() string { return s.status.Get() }, 12, ui.Regular, secondary)))
	}
	behaviors := []core.Node{
		ui.Text(s.tr("settings.behaviour.title"), 15, ui.Semibold, c.Text),
		behaviorRow(lucide.Keyboard, s.tr("behaviour.assignWithOption"), s.trf("behaviour.assignWithOptionDetail", trigger, assignment),
			func() bool { return s.settings.AssignWithOption }, func(on bool) {
				s.settings.AssignWithOption = on
				s.save()
			}),
	}
	if runtime.GOOS == "darwin" {
		behaviors = append(behaviors, behaviorRow(lucide.Layers, s.tr("behaviour.cycleWindows"), s.tr("behaviour.cycleWindowsDetail"),
			func() bool { return s.settings.CycleWindows }, func(on bool) {
				s.settings.CycleWindows = on
				s.save()
			}))
	}
	behaviors = append(behaviors, behaviorRow(lucide.EyeOff, s.tr("behaviour.hidePanel"), s.tr("behaviour.hidePanelDetail"),
		func() bool { return s.settings.HidePanel }, func(on bool) {
			s.settings.HidePanel = on
			s.save()
		}))
	if runtime.GOOS == "darwin" {
		behaviors = append(behaviors, behaviorRow(lucide.Power, s.tr("behaviour.launchAtLogin"), s.tr("behaviour.launchAtLoginDetail"),
			func() bool { return loginOn.Get() }, func(on bool) {
				desktop.SetLaunchAtLogin(cx, on)
				loginOn.Set(on)
			}))
	}
	general := []core.Node{card(behaviors...)}

	languageButton := func(lang i18n.Lang, label string) ui.Button {
		button := ui.Button{Text: label, Variant: ui.ButtonSecondary, OnPress: func() { s.setLanguage(string(lang)) }}
		if s.language() == lang {
			button.Variant = ui.ButtonPrimary
		}
		return button
	}
	general = append(general, card(
		core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
			ui.Icon(lucide.Languages, 17, c.Text), ui.Text(s.tr("settings.language.title"), 15, ui.Semibold, c.Text),
		}},
		ui.Text(s.tr("settings.language.detail"), 12, ui.Regular, secondary),
		core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: []core.Node{
			languageButton(i18n.Chinese, s.tr("settings.language.chinese")),
			languageButton(i18n.English, s.tr("settings.language.english")),
		}},
	))

	var keyboard []core.Node
	if runtime.GOOS == "darwin" {
		keyboard = append(keyboard, card(
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				ui.Icon(lucide.Command, 17, c.Text), ui.Text(s.tr("keymap.title"), 15, ui.Semibold, c.Text),
			}},
			wrapped(ui.Text(s.tr("keymap.detail"), 12, ui.Regular, secondary)),
			behaviorRow(lucide.Keyboard, s.tr("keymap.toggle"), s.tr("keymap.toggleDetail"),
				func() bool { return s.settings.KeyboardRemap }, func(on bool) { s.setKeyboardRemap(on) }),
			wrapped(ui.Text(s.tr("keymap.mapping"), 12, ui.Medium, c.Text)),
			wrapped(ui.Text(s.tr("keymap.note"), 12, ui.Regular, secondary)),
			core.Dynamic(func(*core.Scope) core.Node {
				note := s.remapNote.Get()
				if note == "" {
					return core.Group(nil)
				}
				return wrapped(ui.Text(note, 12, ui.Regular, secondary))
			}),
		))
		keyboard = append(keyboard, s.keyCaptureCard(cx, secondary))
	}

	appLabel := appName()
	nav := []core.Node{core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, Padding: core.Symmetric(8, 3), Margin: core.Edges{Bottom: 8}}, Children: []core.Node{
		core.Image{Source: core.ImageSource{Data: icon.PNG}, Style: core.Style{Width: core.Pt(30), Height: core.Pt(30), CornerRadius: 8, BorderCurve: core.BorderCurveContinuous, FlexShrink: 0}, TestID: "settings-app-logo"},
		core.View{Style: core.Style{Gap: 1, MinWidth: core.Pt(0)}, Children: []core.Node{
			shortcutText("rcmd-nsgo", 13, ui.Semibold, c.Text),
			core.Show{When: func() bool { return core.App().Version != "" }, Then: func(*core.Scope) core.Node {
				return shortcutText(core.App().Version, 11, ui.Regular, secondary)
			}},
		}},
	}}}
	for _, entry := range []struct {
		name  string
		glyph func() *core.SVG
	}{{"shortcuts", lucide.Keyboard}, {"general", lucide.Settings2}, {"keyboard", lucide.Command}, {"permissions", lucide.ShieldCheck}} {
		item := entry.name
		if (item == "permissions" || item == "keyboard") && runtime.GOOS != "darwin" {
			continue
		}
		nav = append(nav, ui.SidebarButton{
			Text: s.tr("nav." + item), Icon: entry.glyph, TestID: "settings-" + item,
			Selected: func() bool { return page.Get() == item },
			OnPress:  func() { page.Set(item) },
		})
	}
	nav = append(nav, core.View{Style: core.Style{FlexGrow: 1}}, ui.Badge{Text: trigger, Variant: ui.BadgeNeutral})
	// Let the settings shell shrink to the window so the scroll viewport
	// stays bounded when the shortcut picker grows below the key grid.
	return core.View{Style: core.Style{Direction: core.Row, FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0), Background: c.Background()}, Children: []core.Node{
		core.View{TestID: "settings-sidebar", Style: core.Style{Width: core.Pt(156), FlexShrink: 0, Background: c.Inset(), Padding: core.All(12), Gap: 5}, Children: nav},
		core.Scroll{Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0)}, Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				current := page.Get()
				var sections []core.Node
				switch current {
				case "general":
					sections = general
				case "keyboard":
					sections = keyboard
				case "permissions":
					sections = permissions
				default:
					sections = []core.Node{wrapped(ui.Text(s.trf(subtitle, trigger), 13, ui.Regular, secondary))}
					if runtime.GOOS == "darwin" {
						sections = append(sections, core.Show{When: func() bool {
							p := s.permission.Get()
							return !p.Accessibility || !p.InputMonitoring
						}, Then: func(*core.Scope) core.Node {
							return ui.Button{Text: s.tr("board.checkPermissions"), Variant: ui.ButtonSecondary, OnPress: func() { page.Set("permissions") }}
						}})
					} else {
						sections = append(sections, permissions...)
					}
					sections = append(sections, core.Dynamic(s.shortcutBoard))
				}
				children := []core.Node{ui.Text(s.tr("page."+current), 24, ui.Bold, c.Text)}
				children = append(children, sections...)
				children = append(children, ui.Text(s.trf("footer", appLabel), 10, ui.Regular, c.Muted))
				return core.View{Style: core.Style{Padding: core.All(18), Gap: 10}, Children: children}
			}),
		}},
	}}
}

// pickRow is one running app the assign picker offers.
type pickRow struct {
	name     string
	bundle   string
	windows  int
	assigned bool
	letter   string // the assigned letter, or the next free one for the name
}

// SwitcherView renders the panel shown while the trigger is held.
func (s *State) SwitcherView(cx *core.Scope) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		_ = s.lang.Get()
		return s.switcherBody(cx)
	})
}

const switcherCardHeight = 86

func (s *State) switcherBody(cx *core.Scope) core.Node {
	c := ui.ColorsOf(cx)
	trigger, assignment := s.keyboardLabels()
	return core.View{Style: core.Style{FlexGrow: 1, Padding: core.All(18), Gap: 12, Background: c.Background()}, Children: []core.Node{
		core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignBaseline, JustifyContent: core.JustifySpaceBetween}, Children: []core.Node{
			ui.Text(s.tr("switcher.title"), 20, ui.Semibold, c.Text),
			ui.Textf(func() string {
				if v := s.status.Get(); v != "" {
					return v
				}
				return s.trf("switcher.hint", trigger)
			}, 11, ui.Regular, c.Muted),
		}},
		core.List{
			Count:         func() int { return len(s.entries.Get()) },
			Key:           func(i int) any { return s.entries.Get()[i].Bundle },
			NumColumns:    4,
			Gap:           8,
			ColumnGap:     8,
			EstimatedSize: switcherCardHeight,
			Style:         core.Style{FlexGrow: 1},
			Empty:         ui.Text(s.tr("switcher.empty"), 12, ui.Regular, c.Muted),
			Row: func(cx *core.Scope, row core.ListRow) core.Node {
				// A list builds a cell's content once and then only updates
				// its bindings, so the card has to be built inside a
				// Dynamic: otherwise a letter changed while the app runs
				// stayed as it was on the card, and the panel disagreed
				// with the settings window.
				return core.Dynamic(func(cx *core.Scope) core.Node {
					list := s.entries.Get()
					i := row.Index()
					if i < 0 || i >= len(list) {
						return core.View{}
					}
					return s.entryCard(cx, list[i])
				})
			},
		},
		core.View{Style: core.Style{Direction: core.Row, Gap: 12, Wrap: core.Wrap}, Children: []core.Node{
			ui.Text(s.trf("switcher.optionHint", assignment), 10, ui.Regular, c.Muted),
			ui.Text(s.tr("switcher.shiftHint"), 10, ui.Regular, c.Muted),
		}},
	}}
}

func (s *State) entryCard(cx *core.Scope, e Entry) core.Node {
	c := ui.ColorsOf(cx)
	selected := func() bool { return s.selected.Get() == e.Letter }
	style := func() core.Style {
		card := core.Style{
			Direction: core.Column, Height: core.Pt(switcherCardHeight),
			Gap: 4, Padding: core.All(10), CornerRadius: 10,
			Background: c.Surface(), BorderWidth: 1, BorderColor: c.Border(),
		}
		if selected() {
			card.Background = c.AccentFill()
			card.BorderColor = c.Accent()
		}
		return card
	}
	fg := func() core.Color {
		if selected() {
			return c.OnAccent()
		}
		return c.Text()
	}
	muted := func() core.Color {
		if selected() {
			return c.OnAccent()
		}
		return c.Muted()
	}

	head := []core.Node{letterBadge(cx, e.Letter, selected())}
	if len(e.Icon) > 0 {
		head = append(head, core.Image{Source: core.ImageSource{Data: e.Icon}, Style: core.Style{Width: core.Pt(30), Height: core.Pt(30)}})
	}

	name := ui.Text(e.Name, 13, ui.Medium, fg)
	name.MaxLines = 1
	name.EllipsizeMode = core.EllipsizeTail
	var status []core.Node
	if !e.Running {
		status = append(status, ui.Text(s.tr("switcher.notRunning"), 10, ui.Regular, muted))
	} else if e.Windows > 1 {
		status = append(status, ui.Text(s.trf("switcher.windows", e.Windows), 10, ui.Regular, muted))
	}

	return core.View{
		StyleFunc: style,
		OnPress: func(core.PressEvent) {
			s.activate(e)
		},
		Children: []core.Node{
			core.View{Style: core.Style{Direction: core.Row, Height: core.Pt(30), AlignItems: core.AlignCenter, Gap: 8}, Children: head},
			name,
			core.View{Style: core.Style{Height: core.Pt(14)}, Children: status},
		},
	}
}

func (s *State) activate(e Entry) {
	if s.bridge == nil || e.Bundle == "" {
		return
	}
	s.selected.Set(e.Letter)
	go func() {
		if err := s.bridge.Activate(e.Bundle); err != nil {
			s.cx.Post(func() { s.status.Set("could not open " + e.Name + ": " + err.Error()) })
		}
	}()
}

// lastLetter is the last key in v: what a key field keeps when the user
// types over the letter already there, or appends to it by accident.
// An empty v is "", which the caller reads as clearing the key.
func lastLetter(v string) string {
	runes := []rune(strings.ToLower(v))
	for i := len(runes) - 1; i >= 0; i-- {
		if r := runes[i]; r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return string(r)
		}
	}
	return ""
}

// suggestRows builds the picker's rows: the letters assigned already
// stay, the rest get the next free letter of their name in the
// switcher's order, so the letter a row offers is the letter pressing
// that app's key would use. Apps with windows come first, matching
// rcmd's assignment panel; the frontmost app and assigned apps stay
// even without a window, and when no app reports a window at all the
// list falls back to every running app, as it must while Accessibility
// is still refused. query filters by name and bundle id after the
// letters are settled, so searching never changes them.
func suggestRows(apps []helper.App, settings model.Settings, query string) []pickRow {
	used := map[string]bool{}
	assigned := map[string]string{}
	for l, b := range settings.Assignments {
		used[l] = true
		assigned[b] = l
	}
	hasWindows := false
	for _, a := range apps {
		if a.Windows > 0 {
			hasWindows = true
			break
		}
	}
	q := strings.ToLower(query)
	var out []pickRow
	for _, a := range apps {
		if a.BundleID == "" {
			continue
		}
		r := pickRow{name: a.Name, bundle: a.BundleID, windows: a.Windows}
		if l, ok := assigned[a.BundleID]; ok {
			r.assigned, r.letter = true, l
		} else {
			r.letter = nextLetter(a.Name, used)
			if r.letter != "" {
				used[r.letter] = true // reserve, so suggestions do not collide
			}
		}
		if hasWindows && a.WindowsKnown && a.Windows == 0 && !a.Active && !r.assigned {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(a.Name), q) && !strings.Contains(strings.ToLower(a.BundleID), q) {
			continue
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if (out[i].windows > 0) != (out[j].windows > 0) {
			return out[i].windows > 0
		}
		return strings.ToLower(out[i].name) < strings.ToLower(out[j].name)
	})
	return out
}
