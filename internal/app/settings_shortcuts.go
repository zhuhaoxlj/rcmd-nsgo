package app

import (
	"encoding/base64"
	"sort"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/mark/rcmd-nsgo/internal/helper"
	"github.com/mark/rcmd-nsgo/internal/model"
)

type shortcutApp struct {
	bundle, name, key, suggested, icon string
	running, ignored                   bool
}

func shortcutApps(running []helper.App, settings model.Settings) []shortcutApp {
	byID := map[string]shortcutApp{}
	for _, a := range running {
		if a.BundleID != "" {
			icon := a.Icon
			if icon == "" {
				icon = byID[a.BundleID].icon
			}
			byID[a.BundleID] = shortcutApp{bundle: a.BundleID, name: a.Name, icon: icon, running: true}
		}
	}
	for key, id := range settings.Assignments {
		a := byID[id]
		a.bundle, a.key = id, key
		byID[id] = a
	}
	for _, id := range settings.Ignored {
		a := byID[id]
		a.bundle, a.ignored = id, true
		byID[id] = a
	}
	for _, row := range suggestRows(running, settings, "") {
		a := byID[row.bundle]
		a.suggested = row.letter
		byID[row.bundle] = a
	}
	apps := make([]shortcutApp, 0, len(byID))
	for _, a := range byID {
		if a.name == "" {
			a.name = settings.Name(a.bundle)
		}
		if a.name == "" {
			a.name = a.bundle
		}
		apps = append(apps, a)
	}
	sort.Slice(apps, func(i, j int) bool {
		x, y := strings.ToLower(apps[i].name), strings.ToLower(apps[j].name)
		if x == y {
			return apps[i].bundle < apps[j].bundle
		}
		return x < y
	})
	return apps
}

func shortcutText(text string, size core.Points, weight core.FontWeight, color func() core.Color) core.Text {
	v := ui.Text(text, size, weight, color)
	v.MaxLines, v.EllipsizeMode = 1, core.EllipsizeTail
	return v
}

func shortcutAppIcon(c ui.Colors, encoded string, size core.Points, id string) core.Node {
	// The icon's corner follows the platform's rounded shape, including
	// square icons from Windows and Linux.
	style := core.Style{Width: core.Pt(size), Height: core.Pt(size), FlexShrink: 0,
		CornerRadius: size * 0.225, BorderCurve: core.BorderCurveContinuous}
	if data, err := base64.StdEncoding.DecodeString(encoded); err == nil && len(data) > 0 {
		return core.Image{Source: core.ImageSource{Data: data}, Style: style, TestID: id}
	}
	style.Background = c.Surface()
	style.AlignItems, style.JustifyContent = core.AlignCenter, core.JustifyCenter
	return core.View{Style: style, TestID: id + "-fallback", Children: []core.Node{ui.Icon(lucide.AppWindow, size*0.65, c.Text)}}
}

func shortcutAppIdentity(c ui.Colors, a shortcutApp, size core.Points, id string) core.Node {
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, FlexGrow: 1, MinWidth: core.Pt(0)}, Children: []core.Node{
		shortcutAppIcon(c, a.icon, size, id),
		core.View{Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0), Gap: 2}, Children: []core.Node{
			shortcutText(a.name, 14, ui.Semibold, c.Text),
			shortcutText(a.bundle, 11, ui.Regular, func() core.Color { return ui.Mix(c.Inset(), c.Text(), 0.76) }),
		}},
	}}
}

func (s *State) shortcutBoard(cx *core.Scope) core.Node {
	c := ui.ColorsOf(cx)
	finish := ui.FinOf(cx)
	filter, query := core.NewSignal(cx, "all"), core.NewSignal(cx, "")
	selectedKey, selectedApp := core.NewSignal(cx, ""), core.NewSignal(cx, "")
	numbers, changing := core.NewSignal(cx, false), core.NewSignal(cx, false)
	draftIgnore, note := core.NewSignal(cx, ""), core.NewSignal(cx, "")
	clearSelection := func() {
		selectedKey.Set("")
		selectedApp.Set("")
		changing.Set(false)
		note.Set("")
	}
	bind := func(key string, a shortcutApp) {
		if owner := s.settings.Assignments[key]; owner != "" && owner != a.bundle {
			note.Set(s.trf("board.occupied", strings.ToUpper(key)))
			return
		}
		s.settings.Assign(key, a.bundle, a.name)
		s.save()
		if selectedKey.GetUntracked() != "" {
			selectedKey.Set(key)
		}
		selectedApp.Set(a.bundle)
		changing.Set(false)
		note.Set(s.trf("assign.set", strings.ToUpper(key), a.name))
	}
	filters := []ui.Option[string]{}
	for _, mode := range []string{"all", "bound", "running", "ignored"} {
		filters = append(filters, ui.Option[string]{Value: mode, Label: s.tr("board." + mode), TestID: "board-filter-" + mode})
	}
	search := s.tr("board.search")
	controls := core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6, AlignItems: core.AlignCenter}, Children: []core.Node{
		ui.Tabs[string]{Variant: ui.TabsSegmented, Options: filters, Size: ui.SizeSmall, Value: filter.Get, OnChange: func(mode string) {
			filter.Set(mode)
			clearSelection()
			s.refreshPickableApps()
		}},
		editableSettingsField(cx, c, core.Input{Value: query.Get, OnChange: func(value string) {
			query.Set(value)
			// Keep the chosen empty key while searching for its application.
			selectedApp.Set("")
			changing.Set(false)
		}, Placeholder: search, Label: search, TestID: "assign-search", Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(130)}}),
		ui.Button{Text: s.tr("common.refresh"), Icon: lucide.RefreshCw, Size: ui.SizeSmall, Variant: ui.ButtonGhost, OnPress: s.refreshPickableApps},
	}}
	board := core.Dynamic(func(cx *core.Scope) core.Node {
		_ = s.version.Get()
		apps := shortcutApps(s.known.Get(), s.settings)
		icons := s.settingsIcons.Get()
		mode, q := filter.Get(), strings.ToLower(strings.TrimSpace(query.Get()))
		key, id := selectedKey.Get(), selectedApp.Get()
		byKey := map[string]shortcutApp{}
		var visible []shortcutApp
		var selected shortcutApp
		for _, a := range apps {
			if a.icon == "" {
				a.icon = icons[a.bundle]
			}
			if a.key != "" {
				byKey[a.key] = a
			}
			if (mode == "ignored") != a.ignored || mode == "bound" && a.key == "" || mode == "running" && !a.running {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(a.name), q) && !strings.Contains(strings.ToLower(a.bundle), q) && a.key != q {
				continue
			}
			visible = append(visible, a)
			if a.bundle == id {
				selected = a
			}
		}
		panel := func(children []core.Node) core.Node {
			return core.View{StyleFunc: func() core.Style {
				return finish.Inset().Over(core.Style{Gap: 7, Padding: core.All(10), CornerRadius: ui.RadiusControl, Background: c.Inset()})
			}, Children: children}
		}
		appList := func(candidates []shortcutApp, detail core.Node, choose func(shortcutApp)) core.Node {
			if len(candidates) == 0 {
				return core.View{Style: core.Style{AlignItems: core.AlignCenter, Padding: core.All(16), Gap: 8}, Children: []core.Node{
					ui.Icon(lucide.Search, 20, c.Muted), wrapped(ui.Text(s.tr("board.noApps"), 13, ui.Regular, c.Text)),
				}}
			}
			var rows []core.Node
			for _, a := range candidates {
				content := []core.Node{shortcutAppIdentity(c, a, 30, "shortcut-list-icon-"+a.bundle)}
				if a.key != "" && !a.ignored {
					content = append(content, ui.Badge{Text: strings.ToUpper(a.key), Variant: ui.BadgeAccent})
				}
				content = append(content, ui.Icon(lucide.ChevronRight, 14, c.Muted))
				rows = append(rows, base.Button{Label: a.name, TestID: "shortcut-app-" + a.bundle,
					Selected: func() bool { return a.bundle == id }, OnPress: func(core.PressEvent) { choose(a) },
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, Padding: core.Symmetric(7, 10), CornerRadius: ui.RadiusControl},
					StyleFunc: func() core.Style {
						return core.Style{Background: c.Surface(), BorderWidth: 1, BorderColor: c.Border(),
							Hover: &core.Style{Background: c.Hover()}, FocusVisible: ui.FocusRing(cx, 2),
							Selected: &core.Style{Background: ui.Mix(c.Surface(), c.Accent(), 0.12), BorderColor: c.Accent()}}
					}, Children: content})
				if a.bundle == id && detail != nil {
					rows = append(rows, detail)
				}
			}
			return core.View{Style: core.Style{Gap: 3}, Children: rows}
		}
		var children []core.Node
		showGrid := mode == "all" && q == ""
		if showGrid {
			keys := "abcdefghijklmnopqrstuvwxyz"
			group := s.tr("board.numbers")
			if numbers.Get() {
				keys, group = "0123456789", s.tr("board.letters")
			}
			children = append(children, ui.Button{Text: group, Size: ui.SizeSmall, Variant: ui.ButtonGhost, TestID: "board-key-group", OnPress: func() {
				numbers.Set(!numbers.GetUntracked())
				clearSelection()
			}})
			var tiles []core.Node
			for _, char := range keys {
				k := string(char)
				a := byKey[k]
				name := a.name
				tiles = append(tiles, s.shortcutTile(cx, k, name, a.icon, a.ignored, key == k, func() {
					if a.ignored {
						filter.Set("ignored")
					}
					selectedKey.Set(k)
					selectedApp.Set(a.bundle)
					changing.Set(false)
					note.Set("")
				}))
			}
			children = append(children, core.View{Style: core.Style{Display: core.DisplayGrid,
				GridTemplateColumns: core.GridTracks("repeat(5, minmax(0, 1fr))"), Gap: 6}, Children: tiles})
		}
		if key != "" && byKey[key].bundle == "" && mode == "all" {
			var candidates []shortcutApp
			for _, a := range visible {
				if a.running || a.key != "" {
					candidates = append(candidates, a)
				}
			}
			children = append(children, panel([]core.Node{ui.Text(s.trf("board.choose", strings.ToUpper(key)), 14, ui.Semibold, c.Text), appList(candidates, nil, func(a shortcutApp) { bind(key, a) })}))
		} else {
			var detail core.Node
			if selected.bundle != "" {
				detail = panel(s.shortcutDetails(cx, selected, changing, bind, clearSelection))
			}
			if !showGrid {
				children = append(children, appList(visible, detail, func(a shortcutApp) {
					selectedApp.Set(a.bundle)
					selectedKey.Set("")
					changing.Set(false)
					note.Set("")
				}))
			} else if detail != nil {
				children = append(children, detail)
			} else {
				children = append(children, wrapped(ui.Text(s.tr("board.hint"), 12, ui.Regular, c.Muted)))
			}
		}
		return core.View{Style: core.Style{Gap: 10}, Children: children}
	})
	manualIgnore := core.Show{When: func() bool { return filter.Get() == "ignored" }, Then: func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: []core.Node{
			editableSettingsField(cx, c, core.Input{Value: draftIgnore.Get, OnChange: draftIgnore.Set, Placeholder: "com.example.app", Label: s.tr("ignored.bundleID"), TestID: "ignored-bundle", Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0)}}),
			ui.Button{Text: s.tr("common.ignore"), TestID: "ignore-bundle", Variant: ui.ButtonSecondary, OnPress: func() {
				if id := strings.TrimSpace(draftIgnore.GetUntracked()); id != "" {
					s.settings.Ignore(id)
					s.save()
					draftIgnore.Set("")
				}
			}},
		}}
	}}
	return core.View{TestID: "shortcut-board", StyleFunc: func() core.Style {
		return finish.Card().Over(core.Style{Background: c.Surface(), BorderWidth: 1, BorderColor: c.Border(), CornerRadius: ui.RadiusCard, Padding: core.All(12), Gap: 8})
	}, Children: []core.Node{
		controls, board, manualIgnore, core.Show{When: func() bool { return note.Get() != "" }, Then: func(*core.Scope) core.Node {
			return wrapped(ui.Textf(note.Get, 12, ui.Regular, c.Text))
		}},
	}}
}

func (s *State) shortcutTile(cx *core.Scope, key, name, icon string, ignored, active bool, press func()) core.Node {
	c := ui.ColorsOf(cx)
	finish := ui.FinOf(cx)
	labelColor := c.Text
	var appIcon core.Node
	background := c.Surface
	if name == "" {
		name = s.tr("board.free")
		background = c.Inset
		labelColor = func() core.Color { return ui.Mix(c.Inset(), c.Text(), 0.72) }
	} else {
		appIcon = shortcutAppIcon(c, icon, 20, "shortcut-icon-"+key)
	}
	letter := strings.ToUpper(key)
	label := shortcutText(name, 12, ui.Medium, labelColor)
	label.Style.MinWidth, label.Style.FlexShrink = core.Pt(0), 1
	heading := []core.Node{ui.Text(letter, 13, ui.Semibold, c.Text)}
	accessibilityLabel := letter + " · " + name
	if ignored {
		heading = append(heading, ui.Icon(lucide.EyeOff, 13, c.Muted))
		accessibilityLabel += " · " + s.tr("board.ignored")
	}
	return base.Button{
		Label: accessibilityLabel, TestID: "shortcut-key-" + key,
		Selected: func() bool { return active }, OnPress: func(core.PressEvent) { press() },
		Style: core.Style{MinWidth: core.Pt(0), Height: core.Pt(52), Padding: core.Symmetric(5, 9), Gap: 2, CornerRadius: ui.RadiusControl},
		StyleFunc: func() core.Style {
			return finish.Inset().Over(core.Style{Background: background(), BorderWidth: 1, BorderColor: c.Border(),
				Hover: &core.Style{Background: ui.Mix(background(), c.Text(), 0.06)}, FocusVisible: ui.FocusRing(cx, 2),
				Selected: &core.Style{Background: ui.Mix(c.Inset(), c.Accent(), 0.14), BorderColor: c.Accent()}})
		},
		Children: []core.Node{core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween}, Children: heading},
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, MinHeight: core.Pt(20)}, Children: []core.Node{appIcon, label}}},
	}
}

func (s *State) shortcutDetails(cx *core.Scope, a shortcutApp, changing *core.Signal[bool], bind func(string, shortcutApp), clear func()) []core.Node {
	c := ui.ColorsOf(cx)
	heading := []core.Node{shortcutAppIdentity(c, a, 36, "shortcut-detail-icon")}
	if a.key != "" {
		heading = append(heading, ui.Badge{Text: strings.ToUpper(a.key), Variant: ui.BadgeAccent})
	}
	if a.ignored {
		heading = append(heading, ui.Badge{Text: s.tr("board.ignored"), Variant: ui.BadgeNeutral})
	}
	children := []core.Node{core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: heading}}
	if a.ignored {
		return append(children, ui.Button{Text: s.tr("board.restore"), TestID: "shortcut-restore", Variant: ui.ButtonSecondary, OnPress: func() {
			s.settings.Unignore(a.bundle)
			s.save()
			clear()
			s.refreshPickableApps()
		}})
	}
	edit := s.tr("assign.edit")
	if a.key == "" {
		edit = s.tr("assign.assign")
	}
	actions := []core.Node{ui.Button{Text: edit, TestID: "shortcut-edit", Variant: ui.ButtonPrimary, OnPress: func() { changing.Set(true) }}}
	if a.key != "" {
		actions = append(actions, ui.Button{Text: s.tr("board.remove"), TestID: "shortcut-remove", Variant: ui.ButtonSecondary, OnPress: func() {
			s.settings.RemoveAssignment(a.key)
			s.save()
			clear()
		}})
	}
	actions = append(actions, ui.Button{Text: s.tr("common.ignore"), TestID: "shortcut-ignore", Variant: ui.ButtonSecondary, OnPress: func() {
		s.settings.Ignore(a.bundle)
		s.save()
		clear()
	}})
	children = append(children, core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6}, Children: actions})
	if changing.Get() {
		children = append(children, core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: []core.Node{
			wrapped(ui.Text(s.tr("board.pressKey"), 12, ui.Regular, c.Text)),
			ui.Input{AutoFocus: true, Label: s.tr("board.pressKey"), TestID: "shortcut-letter-editor",
				Value: func() string { return "" }, Placeholder: strings.ToUpper(a.suggested),
				Style: core.Style{Width: core.Pt(40), TextAlign: core.TextAlignCenter}, OnKeyPress: func(value string) {
					if key := lastLetter(value); key != "" {
						bind(key, a)
					}
				}, OnBlur: func() { changing.Set(false) }},
		}})
	}
	return children
}
