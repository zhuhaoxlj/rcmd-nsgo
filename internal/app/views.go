package app

import (
	"encoding/base64"
	"fmt"
	"runtime"
	"sort"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/mark/rcmd-nsgo/internal/helper"
	"github.com/mark/rcmd-nsgo/internal/i18n"
	"github.com/mark/rcmd-nsgo/internal/model"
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
	input.StyleFunc = func() core.Style {
		return core.Style{
			Height: core.Pt(ui.ButtonHeight), Padding: core.Symmetric(0, 8), CornerRadius: ui.RadiusControl,
			FontSize: 13, Color: c.Text(), PlaceholderColor: ui.Mix(c.Field(), c.Text(), 0.75),
			Background: c.Field(), BorderWidth: 1, BorderColor: c.FieldBorder(),
			CaretColor: c.Text(), SelectionColor: c.Now().Selection,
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
	return core.Dynamic(func(cx *core.Scope) core.Node {
		_ = s.lang.Get()
		return s.settingsBody(cx)
	})
}

func (s *State) keyboardLabels() (trigger, assignment string) {
	if runtime.GOOS == "windows" || runtime.GOOS == "linux" {
		return s.tr("key.rightAlt"), s.tr("key.leftAlt")
	}
	return s.tr("key.rightCommand"), "Option"
}

func (s *State) settingsBody(cx *core.Scope) core.Node {
	c := ui.ColorsOf(cx)
	secondary := func() core.Color { return ui.Mix(c.Surface(), c.Text(), 0.78) }
	// draftIgnore is the bundle field of the ignored-apps card; the
	// assignment picker keeps its own state internally.
	draftIgnore := core.NewSignal(cx, "")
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

	permRow := func(name string, ok func() bool) core.Node {
		return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween}, Children: []core.Node{
			ui.Text(name, 13, ui.Regular, c.Text),
			ui.Textf(func() string {
				if ok() {
					return s.tr("permissions.granted")
				}
				return s.tr("permissions.needed")
			}, 12, ui.Medium, func() core.Color {
				if ok() {
					return c.Accent()
				}
				return c.Danger()
			}),
		}}
	}

	behaviorRow := func(label, detail string, checked func() bool, onChange func(bool)) core.Node {
		// A switch animates the value its Checked returns, and only
		// recomputes that when what Checked read changes. Reading a plain
		// settings field subscribes to nothing, so the knob stayed where it
		// was after a press — the setting changed, the switch did not.
		// Reading version makes the saved state part of what it follows.
		live := func() bool {
			_ = s.version.Get()
			return checked()
		}
		// The label sits beside the switch; the explanation gets the whole
		// card width on its own line, where Chinese text can break.
		return core.View{Style: core.Style{Direction: core.Column, Gap: 6}, Children: []core.Node{
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12}, Children: []core.Node{
				core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0)}, Children: []core.Node{
					wrapped(ui.Text(label, 13, ui.Regular, c.Text)),
				}},
				core.View{Style: core.Style{FlexShrink: 0}, Children: []core.Node{
					ui.Switch{Label: label, Checked: live, OnChange: onChange},
				}},
			}},
			wrapped(ui.Text(detail, 12, ui.Regular, secondary)),
		}}
	}

	trigger, assignment := s.keyboardLabels()
	subtitle := "settings.subtitle"
	if runtime.GOOS == "linux" {
		subtitle = "settings.subtitleLinux"
	}
	children := []core.Node{
		core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
			ui.Text("rcmd-nsgo", 26, ui.Bold, c.Text),
			wrapped(ui.Text(s.trf(subtitle, trigger), 13, ui.Regular, secondary)),
		}},
	}
	if runtime.GOOS == "darwin" {
		children = append(children, card(
			ui.Text(s.tr("permissions.title"), 13, ui.Semibold, c.Text),
			wrapped(ui.Text(s.tr("permissions.detail"), 12, ui.Regular, secondary)),
			permRow(s.tr("permissions.accessibility"), func() bool { return s.permission.Get().Accessibility }),
			permRow(s.tr("permissions.inputMonitoring"), func() bool { return s.permission.Get().InputMonitoring }),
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
		children = append(children, wrapped(ui.Textf(func() string { return s.status.Get() }, 12, ui.Regular, secondary)))
	}
	behaviors := []core.Node{
		ui.Text(s.tr("settings.behaviour.title"), 13, ui.Semibold, c.Text),
		behaviorRow(s.tr("behaviour.assignWithOption"), s.trf("behaviour.assignWithOptionDetail", trigger, assignment),
			func() bool { return s.settings.AssignWithOption }, func(on bool) {
				s.settings.AssignWithOption = on
				s.save()
			}),
	}
	if runtime.GOOS == "darwin" {
		behaviors = append(behaviors, behaviorRow(s.tr("behaviour.cycleWindows"), s.tr("behaviour.cycleWindowsDetail"),
			func() bool { return s.settings.CycleWindows }, func(on bool) {
				s.settings.CycleWindows = on
				s.save()
			}))
	}
	behaviors = append(behaviors, behaviorRow(s.tr("behaviour.hidePanel"), s.tr("behaviour.hidePanelDetail"),
		func() bool { return s.settings.HidePanel }, func(on bool) {
			s.settings.HidePanel = on
			s.save()
		}))
	if runtime.GOOS == "darwin" {
		behaviors = append(behaviors, behaviorRow(s.tr("behaviour.launchAtLogin"), s.tr("behaviour.launchAtLoginDetail"),
			func() bool { return loginOn.Get() }, func(on bool) {
				desktop.SetLaunchAtLogin(cx, on)
				loginOn.Set(on)
			}))
	}
	children = append(children, card(behaviors...))

	languageButton := func(lang i18n.Lang, label string) ui.Button {
		button := ui.Button{Text: label, Variant: ui.ButtonSecondary, OnPress: func() { s.setLanguage(string(lang)) }}
		if s.language() == lang {
			button.Color = func() core.Color { return ui.Mix(c.Accent(), core.RGB(0x000000), 0.28) }
		}
		return button
	}
	children = append(children, card(
		ui.Text(s.tr("settings.language.title"), 13, ui.Semibold, c.Text),
		ui.Text(s.tr("settings.language.detail"), 12, ui.Regular, secondary),
		core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: []core.Node{
			languageButton(i18n.Chinese, s.tr("settings.language.chinese")),
			languageButton(i18n.English, s.tr("settings.language.english")),
		}},
	))

	assignCard := card(
		ui.Text(s.tr("assign.title"), 13, ui.Semibold, c.Text),
		core.Dynamic(func(cx *core.Scope) core.Node {
			_ = s.version.Get() // rebuild rows after assign/remove
			assignments := s.SortedAssignments()
			rows := []core.Node{}
			if len(assignments) == 0 {
				rows = append(rows, wrapped(ui.Text(s.tr("assign.empty"), 12, ui.Regular, secondary)))
			}
			for _, pair := range assignments {
				letter, bundle := pair[0], pair[1]
				name := s.settings.Name(bundle)
				if name == "" {
					name = bundle
				}
				// The letter field is editable in place, as rcmd's
				// assignments list is: type a new key to move the app to
				// it, and whichever app held that key gives it up.
				//
				// The key typed is read from OnKeyPress rather than from
				// the text: the caret lands wherever the click put it, so
				// reading the edited text meant a new key could end up
				// next to the old one.
				keyField := editableSettingsField(cx, c, core.Input{
					Value: func() string { return strings.ToUpper(letter) },
					OnKeyPress: func(key string) {
						if key == "Backspace" {
							s.settings.RemoveAssignment(letter)
							s.save()
							return
						}
						next := lastLetter(key)
						if next == "" || next == letter {
							return
						}
						s.settings.Assign(next, bundle, name)
						s.save()
					},
					Label:  s.trf("assign.editKey", name),
					TestID: "assign-key-" + bundle,
					Style:  core.Style{Width: core.Pt(38), TextAlign: core.TextAlignCenter},
				})
				rows = append(rows, core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.Symmetric(4, 0)}, Children: []core.Node{
					keyField,
					core.View{Style: core.Style{FlexGrow: 1, Gap: 1}, Children: []core.Node{
						ui.Text(name, 13, ui.Medium, c.Text),
						ui.Text(bundle, 11, ui.Regular, secondary),
					}},
					ui.Button{Text: s.tr("common.remove"), Variant: ui.ButtonGhost, OnPress: func() {
						s.settings.RemoveAssignment(letter)
						s.save()
					}},
				}})
			}
			return core.View{Style: core.Style{Gap: 4}, Children: rows}
		}),
		s.assignPicker(cx, c, secondary),
	)
	children = append(children, assignCard)

	ignoredCard := card(
		ui.Text(s.tr("ignored.title"), 13, ui.Semibold, c.Text),
		wrapped(ui.Text(s.tr("ignored.detail"), 12, ui.Regular, secondary)),
		core.Dynamic(func(cx *core.Scope) core.Node {
			_ = s.version.Get()
			rows := []core.Node{}
			if len(s.settings.Ignored) == 0 {
				rows = append(rows, ui.Text(s.tr("ignored.empty"), 12, ui.Regular, secondary))
			}
			_ = s.known.Get() // rebuild with the icons a new listing brings
			for _, bundle := range s.settings.Ignored {
				b := bundle
				name := s.settings.Name(b)
				// Show the app as the picker does: its icon and name, with
				// the bundle id under them, and the id alone only when the
				// app has not been seen running.
				var icon core.Node
				if a, ok := s.knownApp(b); ok {
					if name == "" {
						name = a.Name
					}
					if a.Icon != "" {
						if data, err := base64.StdEncoding.DecodeString(a.Icon); err == nil {
							icon = core.Image{Source: core.ImageSource{Data: data}, Style: core.Style{Width: core.Pt(22), Height: core.Pt(22)}}
						}
					}
				}
				if name == "" {
					name = b
				}
				rows = append(rows, core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.Symmetric(4, 0)}, Children: []core.Node{
					icon,
					core.View{Style: core.Style{FlexGrow: 1, Gap: 1, MinWidth: core.Pt(0)}, Children: []core.Node{
						ui.Text(name, 13, ui.Regular, c.Text),
						ui.Text(b, 11, ui.Regular, secondary),
					}},
					ui.Button{Text: s.tr("common.remove"), Label: s.tr("common.remove") + " " + b, Variant: ui.ButtonGhost, OnPress: func() {
						s.settings.Unignore(b)
						s.save()
						// Bring the app back into the picker at once.
						s.refreshPickableApps()
					}},
				}})
			}
			return core.View{Style: core.Style{Gap: 4}, Children: rows}
		}),
		core.View{Style: core.Style{Direction: core.Row, Gap: 8, AlignItems: core.AlignCenter}, Children: []core.Node{
			editableSettingsField(cx, c, core.Input{Value: draftIgnore.Get, OnChange: draftIgnore.Set, Placeholder: "com.example.app", Label: s.tr("ignored.bundleID"), TestID: "ignored-bundle", Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0)}}),
			ui.Button{Text: s.tr("common.ignore"), Variant: ui.ButtonSecondary, TestID: "ignore-bundle", OnPress: func() {
				bundle := strings.TrimSpace(draftIgnore.Get())
				if bundle == "" {
					return
				}
				s.settings.Ignore(bundle)
				s.save()
				s.refreshPickableApps()
				draftIgnore.Set("")
			}},
		}},
	)
	children = append(children, ignoredCard)

	appLabel := "rcmd-nsgo"
	if version := core.App().Version; version != "" {
		appLabel += " " + version
	}
	children = append(children, ui.Text(s.trf("footer", appLabel), 10, ui.Regular, c.Muted))

	return core.Scroll{Style: core.Style{FlexGrow: 1, Background: c.Background()}, Children: []core.Node{
		core.View{Style: core.Style{Padding: core.All(24), Gap: 14}, Children: children},
	}}
}

// pickRow is one running app the assign picker offers.
type pickRow struct {
	name     string
	bundle   string
	icon     string // base64 PNG, as the helper sends it
	windows  int
	assigned bool
	letter   string // the assigned letter, or the next free one for the name
}

// assignPicker is the "add an assignment" part of the Letter
// assignments card: a search field over the running apps and one row
// per match. Each row's key slot is editable, so typing a key there sets
// that app's key, and pressing the rest of the row gives it the next
// free letter (or removes it when it already has one). The whole picker
// reacts to saves, so it never needs the window rebuilt.
func (s *State) assignPicker(cx *core.Scope, c ui.Colors, secondary func() core.Color) core.Node {
	query := core.NewSignal(cx, "")
	note := core.NewSignal(cx, "")
	rows := core.NewMemoFunc(cx, func() []pickRow {
		_ = s.version.Get() // re-run when an assignment saves
		return suggestRows(s.PickableApps(), s.settings, query.Get())
	}, func(x, y []pickRow) bool {
		if len(x) != len(y) {
			return false
		}
		for i := range x {
			if x[i] != y[i] {
				return false
			}
		}
		return true
	})

	help := wrapped(ui.Text(s.tr("assign.help"), 12, ui.Regular, secondary))
	searchLabel := s.tr("assign.search")
	fieldRow := core.View{Style: core.Style{Direction: core.Row, Gap: 8, AlignItems: core.AlignCenter}, Children: []core.Node{
		editableSettingsField(cx, c, core.Input{Value: query.Get, OnChange: query.Set, Placeholder: searchLabel, Label: searchLabel, TestID: "assign-search", Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0)}}),
		ui.Button{Text: s.tr("common.refresh"), Variant: ui.ButtonGhost, OnPress: s.refreshPickableApps},
	}}
	empty := core.Dynamic(func(*core.Scope) core.Node {
		if len(rows.Get()) == 0 {
			return ui.Text(s.tr("assign.noMatch"), 12, ui.Regular, secondary)
		}
		return core.Group(nil)
	})

	return core.View{Style: core.Style{Gap: 8}, Children: []core.Node{
		help,
		fieldRow,
		empty,
		// A plain column, not a scroll of its own: the window already
		// scrolls, and a nested one kept its rows from taking clicks, so
		// neither the key slots nor their buttons worked.
		core.View{Style: core.Style{Gap: 2}, Children: []core.Node{
			core.Each(rows.Get, func(r pickRow) string { return r.bundle }, func(cx *core.Scope, item func() pickRow, index func() int) core.Node {
				return core.Dynamic(func(cx *core.Scope) core.Node { return s.pickableRow(cx, c, item, note) })
			}),
		}},
		noteView(note, c),
	}}
}

// noteView shows what the picker last did, beside it rather than in the
// permissions card the shared status lands in.
func noteView(note *core.Signal[string], c ui.Colors) core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		if v := note.Get(); v != "" {
			return ui.Text(v, 11, ui.Medium, c.Accent)
		}
		return core.Group(nil)
	})
}

// pickableRow is one app in the assign picker. Its key slot edits that
// app's key directly; pressing the rest of the row assigns the next
// free letter, or removes a key the app already has.
func (s *State) pickableRow(cx *core.Scope, c ui.Colors, item func() pickRow, note *core.Signal[string]) core.Node {
	r := item()
	press := func() {
		r := item()
		// Pressing a row that has a key removes it; an unassigned row gets
		// the next free letter of its name.
		if r.assigned {
			s.settings.RemoveAssignment(r.letter)
			s.save()
			note.Set(s.trf("assign.removed", strings.ToUpper(r.letter), r.name))
			return
		}
		used := s.AssignNext("", r.bundle, r.name)
		if used == "" {
			note.Set(s.tr("assign.noKeysLeft"))
			return
		}
		note.Set(s.trf("assign.set", strings.ToUpper(used), r.name))
	}

	var icon core.Node
	if r.icon != "" {
		if data, err := base64.StdEncoding.DecodeString(r.icon); err == nil {
			icon = core.Image{Source: core.ImageSource{Data: data}, Style: core.Style{Width: core.Pt(22), Height: core.Pt(22)}}
		}
	}

	// The key slot shows the assigned letter, or the one the app would
	// get; typing into it sets that key, and Backspace removes it.
	keySlot := editableSettingsField(cx, c, core.Input{
		Value: func() string {
			if r.assigned {
				return strings.ToUpper(r.letter)
			}
			return ""
		},
		Placeholder: strings.ToUpper(r.letter),
		OnKeyPress: func(key string) {
			r := item()
			if key == "Backspace" {
				if r.assigned {
					s.settings.RemoveAssignment(r.letter)
					s.save()
					note.Set(s.trf("assign.removed", strings.ToUpper(r.letter), r.name))
				}
				return
			}
			next := lastLetter(key)
			if next == "" {
				return
			}
			if r.assigned && next == r.letter {
				return
			}
			s.settings.Assign(next, r.bundle, r.name)
			s.save()
			note.Set(s.trf("assign.set", strings.ToUpper(next), r.name))
		},
		Label:  s.trf("assign.editKey", r.name),
		TestID: "pick-key-" + r.bundle,
		Style:  core.Style{Width: core.Pt(40), TextAlign: core.TextAlignCenter, FontWeight: core.FontWeightMedium},
	})

	// The row is not pressable itself: a press over the key slot has to
	// reach it, or the slot can never take a key. The action is a button
	// of its own, which also says which way the press will go.
	actionText := s.tr("assign.assign")
	if r.assigned {
		actionText = s.tr("assign.removeHint")
	}
	// The label names the app too, so assistive technology (and an agent
	// driving the window) can tell the rows' buttons apart.
	action := ui.Button{Text: actionText, Label: actionText + " " + r.name, Variant: ui.ButtonGhost, OnPress: press}
	// Ignoring takes the app out of the switcher and puts it in the list
	// below, where it can be brought back.
	ignore := ui.Button{Text: s.tr("common.ignore"), Label: s.tr("common.ignore") + " " + r.name, Variant: ui.ButtonGhost, OnPress: func() {
		r := item()
		s.settings.Ignore(r.bundle)
		s.save()
		s.refreshPickableApps()
		note.Set(s.trf("assign.ignored", r.name))
	}}
	tail := core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4}, Children: []core.Node{
		keySlot,
		action,
		ignore,
	}}
	path := ui.Textf(func() string {
		if r.windows > 1 {
			return fmt.Sprintf("%s · %s", r.bundle, s.trf("switcher.windows", r.windows))
		}
		return r.bundle
	}, 11, ui.Regular, func() core.Color { return ui.Mix(c.Inset(), c.Text(), 0.78) })
	path.MaxLines = 1
	path.EllipsizeMode = core.EllipsizeTail
	return core.View{
		StyleFunc: func() core.Style {
			base := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.Symmetric(6, 8), CornerRadius: 8,
				Background: c.Inset(), BorderWidth: 1, BorderColor: c.Border()}
			if r.assigned {
				// Having a key is a lasting state, not a selection: a wash
				// and a rim say so, where the accent fill used to shout it
				// and made the row's own text hard to read.
				base.Background = ui.Mix(c.Inset(), c.Accent(), 0.08)
				base.BorderColor = ui.Alpha(c.Accent(), 0.45)
			}
			return base
		},
		Children: []core.Node{
			icon,
			core.View{Style: core.Style{FlexGrow: 1, Gap: 1, MinWidth: core.Pt(0)}, Children: []core.Node{
				ui.Text(r.name, 13, ui.Regular, c.Text),
				path,
			}},
			tail,
		},
	}
}

// SwitcherView is the overlay the trigger key shows. Switching the
// language builds it again, so its text follows at once.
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
		r := pickRow{name: a.Name, bundle: a.BundleID, icon: a.Icon, windows: a.Windows}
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
