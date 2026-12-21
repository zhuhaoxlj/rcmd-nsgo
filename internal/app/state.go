// Package app wires the NSGo views to the native helper: it owns the
// settings, the app switcher's state machine and the menu bar item.
package app

import (
	"encoding/base64"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"

	"github.com/mark/rcmd-nsgo/internal/helper"
	"github.com/mark/rcmd-nsgo/internal/i18n"
	"github.com/mark/rcmd-nsgo/internal/keymap"
	"github.com/mark/rcmd-nsgo/internal/model"
)

// Entry is one app the switcher shows, with the letter that opens it.
type Entry struct {
	Letter  string
	Bundle  string
	Name    string
	Active  bool
	Windows int
	Icon    []byte
	Running bool
	pid     int
}

func entriesEqual(a, b []Entry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Letter != b[i].Letter || a[i].Bundle != b[i].Bundle || a[i].Active != b[i].Active ||
			a[i].Windows != b[i].Windows || a[i].Running != b[i].Running || a[i].pid != b[i].pid ||
			(a[i].Icon == nil) != (b[i].Icon == nil) {
			return false
		}
	}
	return true
}

type windowCountKey struct {
	bundle string
	pid    int
}

// State is the app's shared state. Signals are created in the app scope
// so the settings window, the panel and the tray all read the same values.
type State struct {
	cx       *core.Scope
	store    core.Storage
	settings model.Settings

	version    *core.Signal[int]
	entries    *core.Signal[[]Entry]
	selected   *core.Signal[string]
	status     *core.Signal[string]
	permission *core.Signal[helper.Permission]
	// known is every running app, including ignored apps.
	known         *core.Signal[[]helper.App]
	settingsIcons *core.Signal[map[string]string]
	// lang follows settings.Language, so views rebuild when it changes.
	lang *core.Signal[string]
	// remapNote reports the result of the last keyboard remap toggle.
	remapNote *core.Signal[string]
	// captureOn, captureKeys and captureNote drive the key capture card.
	captureOn   *core.Signal[bool]
	captureKeys *core.Signal[[]int]
	captureNote *core.Signal[string]
	// labelTarget is the usage picked in the diagram for manual labelling.
	labelTarget *core.Signal[int]
	labelDraft  *core.Signal[string]

	bridge         *helper.Bridge
	panel          *desktop.Window
	settingsWindow *desktop.Window

	holding bool
	holdID  uint64
	paused  bool

	switcherApps     []helper.App
	windowCounts     map[windowCountKey]int
	refreshingApps   bool
	countingWindows  bool
	refreshingPicker bool
	pendingSelection func()
}

// appName is the app with the running build's version, shown in the
// settings title bar and footer.
func appName() string {
	name := "rcmd-nsgo"
	if version := core.App().Version; version != "" {
		name += " " + version
	}
	return name
}

// New builds the app's state and starts the helper.
func New(cx *core.Scope) *State {
	s := &State{
		cx:    cx,
		store: cx.Storage(),
	}
	if raw, ok := s.store.GetItem("settings"); ok {
		s.settings = model.Load(raw)
	} else {
		s.settings = model.Default()
	}
	s.version = core.NewSignal(cx, 0)
	s.entries = core.NewSignalFunc(cx, []Entry{}, entriesEqual)
	s.selected = core.NewSignal(cx, "")
	s.status = core.NewSignal(cx, "")
	s.permission = core.NewSignal(cx, helper.Permission{})
	s.known = core.NewSignalFunc(cx, []helper.App{}, nil)
	s.settingsIcons = core.NewSignalFunc(cx, map[string]string{}, nil)
	s.lang = core.NewSignal(cx, string(i18n.Normalize(s.settings.Language)))
	s.remapNote = core.NewSignal(cx, "")
	s.captureOn = core.NewSignal(cx, false)
	s.captureKeys = core.NewSignalFunc(cx, []int{}, slices.Equal)
	s.captureNote = core.NewSignal(cx, "")
	s.labelTarget = core.NewSignal(cx, 0)
	s.labelDraft = core.NewSignal(cx, "")
	return s
}

// tr is the text of key in the current language.
func (s *State) tr(key string) string { return i18n.T(s.language(), key) }

// trf is tr with fmt's verbs filled in.
func (s *State) trf(key string, args ...any) string { return i18n.TF(s.language(), key, args...) }

// language is the language the UI shows.
func (s *State) language() i18n.Lang { return i18n.Normalize(s.settings.Language) }

// setLanguage switches the UI language and saves it.
func (s *State) setLanguage(v string) {
	next := i18n.Normalize(v)
	if s.language() == next {
		return
	}
	s.settings.Language = string(next)
	s.save()
	s.lang.Set(string(next))
}

// remapFailure is the message shown when applying or clearing the
// keyboard remap fails.
func (s *State) remapFailure(err error) string {
	if errors.Is(err, keymap.ErrNoExternalKeyboard) {
		return s.tr("keymap.noKeyboard")
	}
	return s.trf("keymap.failed", err)
}

// setKeyboardRemap turns the hidutil modifier remap on or off and keeps
// the saved setting in step with what hidutil actually accepted.
func (s *State) setKeyboardRemap(on bool) {
	if s.settings.KeyboardRemap == on {
		return
	}
	s.settings.KeyboardRemap = on
	s.save()
	s.remapNote.Set("")
	go func() {
		err := keymap.Apply(on)
		s.cx.Post(func() {
			if err != nil {
				s.settings.KeyboardRemap = !on
				s.save()
				s.remapNote.Set(s.remapFailure(err))
				return
			}
			if on {
				s.remapNote.Set(s.tr("keymap.applied"))
			} else {
				s.remapNote.Set(s.tr("keymap.cleared"))
			}
		})
	}()
}

// Start opens the app's surfaces and begins listening to the helper.
func (s *State) Start() {
	cx := s.cx
	if runtime.GOOS == "darwin" && s.settings.KeyboardRemap {
		go func() {
			err := keymap.Apply(true)
			s.cx.Post(func() {
				if err != nil {
					s.remapNote.Set(s.remapFailure(err))
					return
				}
				s.remapNote.Set(s.tr("keymap.applied"))
			})
		}()
	}
	s.panel = desktop.OpenPanel(cx, desktop.PanelOptions{
		Width: 760, Height: 500, NoActivate: true,
	}, func(cx *core.Scope) core.Node { return s.SwitcherView(cx) })

	if runtime.GOOS == "linux" {
		nsgo.SetMainView(cx, s.SettingsView)
		s.startHelper()
		return
	}
	desktop.SetShutdownMode(cx, desktop.ShutdownOnExplicit)

	s.settingsWindow = s.openSettingsWindow(true)

	desktop.NewTray(cx, desktop.TrayOptions{
		Title:   "\u2318",
		Tooltip: s.tr("tray.tooltip"),
		Menu: func() []desktop.MenuItem {
			items := []desktop.MenuItem{
				{Label: s.tr("tray.settings"), OnSelect: func() {
					s.showSettings()
				}},
				{Label: s.tr("tray.pause"), Checkable: true, Checked: s.paused, OnSelect: func() {
					s.paused = !s.paused
				}},
			}
			if runtime.GOOS == "darwin" {
				items = append(items, desktop.MenuItem{Separator: true}, desktop.MenuItem{Label: s.tr("tray.accessibility"), OnSelect: func() {
					cx.OpenURL("x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility", nil)
				}})
			}
			return append(items, desktop.MenuItem{Separator: true}, desktop.MenuItem{Label: s.tr("tray.quit"), Role: desktop.MenuQuit, OnSelect: func() { cx.Quit() }})
		},
	})

	// Opening the app while it is already running — a second launch from
	// the Dock or the Finder — brings the settings window back up too.
	desktop.OnReopen(cx, s.showSettings)

	s.startHelper()
}

// openSettingsWindow opens the settings window and returns it. Closing it
// hides it instead of closing it: a menu bar app has no other window to
// come back to, and Show on a closed window does nothing.
func (s *State) openSettingsWindow(hidden bool) *desktop.Window {
	options := desktop.WindowOptions{Title: appName(), Key: "settings", Width: 1040, Height: 640, Hidden: hidden}
	w := desktop.OpenWindow(s.cx, options, s.SettingsView)
	if w != nil {
		w.OnClosing(s.cx, func(closing *desktop.WindowClosing) {
			closing.Cancel()
			w.Hide()
		})
	}
	return w
}

// showSettings brings the settings window up, reopening it when it was
// closed outright.
func (s *State) showSettings() {
	if runtime.GOOS == "linux" {
		return
	}
	if s.settingsWindow == nil || s.settingsWindow.Closed() {
		s.settingsWindow = s.openSettingsWindow(false)
	}
	s.refreshPickableApps()
	if s.settingsWindow != nil {
		s.settingsWindow.Show()
		s.settingsWindow.Focus()
	}
}

func (s *State) startHelper() {
	path, err := helper.Find()
	if err != nil {
		s.status.Set(s.trf("status.helperNotBuilt", err))
		s.showSettings()
		return
	}
	bridge, err := helper.Start(path)
	if err != nil {
		s.status.Set(s.trf("status.helperFailed", err))
		s.showSettings()
		return
	}
	s.bridge = bridge

	go func() {
		for ev := range bridge.Events() {
			e := ev
			s.cx.Post(func() { s.onEvent(e) })
		}
	}()

	// Ask once at launch; the system only shows a prompt the first time.
	go func() { _ = bridge.RequestPermissions() }()
	s.refreshPermissions()
	s.refreshApps()
	// The settings window was built before the helper answered, so its
	// app picker starts empty: fill it as soon as the helper is up.
	s.refreshPickableApps()

	// Every launch brings the settings window up. Opened from the Finder a
	// menu bar app otherwise shows no Dock icon or window, so it looks as
	// though nothing happened at all.
	s.showSettings()
}

func (s *State) onEvent(ev helper.Event) {
	switch ev.Event {
	case "hold":
		if ev.On {
			s.beginHold(ev.HoldID)
		} else {
			s.endHold(ev)
		}
	case "letter":
		outcome := s.onLetter(ev)
		if s.bridge != nil {
			go s.bridge.ReportShortcut(ev.HoldID, "letter", outcome)
		}
	case "esc":
		s.cancel()
	case "keyCapture":
		s.onKeyCapture(ev)
	case "status":
		s.permission.Set(helper.Permission{Accessibility: ev.Access, InputMonitoring: ev.Input})
	}
}

func (s *State) beginHold(holdID uint64) {
	if s.paused || s.holding {
		if s.bridge != nil {
			go s.bridge.ReportShortcut(holdID, "hold", "ignored")
		}
		return
	}
	s.holding = true
	s.holdID = holdID
	s.pendingSelection = nil
	s.selected.Set("")
	s.status.Set("")
	s.entries.Set(s.buildEntries(s.switcherApps))
	// Show cached rows immediately and fill in new window counts separately.
	if s.panel != nil && !s.settings.HidePanel {
		s.panel.Show()
		s.refreshWindowCounts()
	}
	s.refreshApps()
}

func (s *State) endHold(release helper.Event) {
	handledAt := time.Now()
	// Hide first and unconditionally: a panel that is up must come down even
	// when this side and the helper disagree about whether a hold is on
	// (the helper can miss a release, a paused session can skip the start),
	// or it stays on screen until the app is quit.
	if s.panel != nil {
		s.panel.Hide()
	}
	if !s.holding {
		if s.bridge != nil {
			go s.bridge.ReportShortcut(release.HoldID, "release", "inactiveHold")
		}
		return
	}
	s.holding = false
	s.holdID = 0
	letter := s.selected.Get()
	s.selected.Set("")
	if letter == "" {
		go s.bridge.ReportShortcut(release.HoldID, "release", "noSelection")
		return
	}
	chosen := s.entryForLetter(letter)
	if chosen.Bundle == "" && s.refreshingApps {
		go s.bridge.ReportShortcut(release.HoldID, "release", "waitingForApps")
		// A newly opened app may first appear in the outstanding metadata reply.
		s.pendingSelection = func() {
			s.activateSelection(s.entryForLetter(letter), release, handledAt)
		}
		return
	}
	s.activateSelection(chosen, release, handledAt)
}

func (s *State) activateSelection(chosen Entry, release helper.Event, handledAt time.Time) {
	if chosen.Bundle == "" {
		go s.bridge.ReportShortcut(release.HoldID, "release", "noTarget")
		return
	}
	go func() {
		if err := s.bridge.ActivateSwitch(chosen.Bundle, release, handledAt); err != nil {
			s.cx.Post(func() { s.status.Set(s.trf("status.couldNotOpen", chosen.Name, err)) })
		}
	}()
}

func (s *State) entryForLetter(letter string) Entry {
	for _, entry := range s.entries.GetUntracked() {
		if entry.Letter == letter {
			return entry
		}
	}
	return Entry{}
}

func (s *State) cancel() {
	s.holding = false
	s.holdID = 0
	s.pendingSelection = nil
	s.selected.Set("")
	if s.panel != nil {
		s.panel.Hide()
	}
}

func (s *State) onLetter(ev helper.Event) string {
	if !s.holding || s.bridge == nil {
		return "inactiveHold"
	}
	if ev.HoldID != 0 && ev.HoldID != s.holdID {
		return "staleHold"
	}
	letter := model.NormalizeLetter(ev.Letter)
	if letter == "" {
		return "invalidLetter"
	}
	if ev.Option && s.settings.AssignWithOption {
		if s.settings.Assignments[letter] != "" {
			s.status.Set(s.tr("status.assignmentProtected"))
			return "assignmentProtected"
		}
		holdID := s.holdID
		go func() {
			app, err := s.bridge.Frontmost()
			s.cx.Post(func() {
				if err != nil || app.BundleID == "" {
					if s.holdID == holdID {
						s.status.Set(s.tr("status.noAppInFront"))
					}
					return
				}
				if !s.settings.AssignShortcut(letter, app.BundleID, app.Name) {
					if s.holdID == holdID {
						s.status.Set(s.tr("status.assignmentProtected"))
					}
					return
				}
				s.save()
				if !s.holding || s.holdID != holdID {
					return
				}
				s.status.Set(fmt.Sprintf("%s → %s", strings.ToUpper(letter), app.Name))
				s.entries.Set(s.buildEntries(s.switcherApps))
				s.selected.Set(letter)
				s.refreshApps()
			})
		}()
		return "assign"
	}
	if ev.Shift == "right" && s.settings.CycleWindows {
		// Force cycle among apps that share the letter: pick the next one.
		s.cycle(letter)
		return "cycle"
	}
	s.selected.Set(letter)
	if s.entryForLetter(letter).Bundle == "" {
		return "selectedWithoutTarget"
	}
	return "selected"
}

func (s *State) cycle(letter string) {
	list := s.entries.Get()
	var matches []Entry
	for _, e := range list {
		if e.Letter == letter {
			matches = append(matches, e)
		}
	}
	if len(matches) == 0 {
		return
	}
	current := s.selected.Get()
	index := 0
	for i, e := range matches {
		if e.Letter == current {
			index = (i + 1) % len(matches)
			break
		}
	}
	s.selected.Set(matches[index].Letter)
}

func (s *State) refreshApps() {
	if s.bridge == nil || s.refreshingApps {
		return
	}
	s.refreshingApps = true
	light := s.settings.HidePanel
	holdID := s.holdID
	go func() {
		apps, err := s.bridge.SwitcherApps(light, holdID)
		s.cx.Post(func() {
			s.refreshingApps = false
			pending := s.pendingSelection
			s.pendingSelection = nil
			if err != nil {
				s.status.Set(s.trf("status.couldNotList", err))
				return
			}
			s.switcherApps = apps
			// Keep an already selected letter bound to the row the user saw.
			if s.entryForLetter(s.selected.GetUntracked()).Bundle == "" {
				s.entries.Set(s.buildEntries(apps))
			}
			if pending != nil {
				pending()
			}
		})
	}()
}

func (s *State) refreshWindowCounts() {
	if s.bridge == nil || s.countingWindows {
		return
	}
	s.countingWindows = true
	holdID := s.holdID
	go func() {
		apps, err := s.bridge.WindowCounts(holdID)
		s.cx.Post(func() {
			s.countingWindows = false
			if err != nil {
				return
			}
			counts := make(map[windowCountKey]int, len(apps))
			for _, app := range apps {
				key := windowCountKey{app.BundleID, app.PID}
				if app.WindowsKnown {
					counts[key] = app.Windows
				} else if previous, ok := s.windowCounts[key]; ok {
					counts[key] = previous
				}
			}
			s.windowCounts = counts
			entries := append([]Entry(nil), s.entries.GetUntracked()...)
			for i := range entries {
				entries[i].Windows = counts[windowCountKey{entries[i].Bundle, entries[i].pid}]
			}
			s.entries.Set(entries)
		})
	}()
}

func (s *State) buildEntries(apps []helper.App) []Entry {
	used := map[string]bool{}
	byBundle := map[string]Entry{}

	// Static assignments come first: they keep their letters. An ignored
	// app keeps its letter reserved but gets no row, so ignoring it takes
	// it out of the switcher even when it was assigned one.
	for letter, bundle := range s.settings.Assignments {
		used[letter] = true
		if s.settings.IsIgnored(bundle) {
			continue
		}
		byBundle[bundle] = Entry{Letter: letter, Bundle: bundle, Name: s.settings.Name(bundle)}
	}

	var running []helper.App
	for _, a := range apps {
		if a.BundleID == "" || s.settings.IsIgnored(a.BundleID) {
			continue
		}
		running = append(running, a)
	}
	sort.SliceStable(running, func(i, j int) bool {
		if running[i].Active != running[j].Active {
			return running[i].Active
		}
		return strings.ToLower(running[i].Name) < strings.ToLower(running[j].Name)
	})

	order := []string{}
	for _, a := range running {
		e, has := byBundle[a.BundleID]
		if !has {
			e = Entry{Letter: nextLetter(a.Name, used), Bundle: a.BundleID, Name: a.Name}
			if e.Letter != "" {
				used[e.Letter] = true
			}
		}
		e.Name = a.Name
		e.Active = a.Active
		e.pid = a.PID
		e.Windows = s.windowCounts[windowCountKey{a.BundleID, a.PID}]
		e.Running = true
		if a.Icon != "" {
			if data, err := base64.StdEncoding.DecodeString(a.Icon); err == nil {
				e.Icon = data
			}
		}
		byBundle[a.BundleID] = e
		order = append(order, a.BundleID)
	}

	seen := map[string]bool{}
	for _, bundle := range order {
		seen[bundle] = true
	}
	for bundle, e := range byBundle {
		if !seen[bundle] {
			e.Running = false
			byBundle[bundle] = e
			order = append(order, bundle)
		}
	}

	entries := make([]Entry, 0, len(order))
	for _, bundle := range order {
		e := byBundle[bundle]
		if e.Letter == "" {
			continue
		}
		entries = append(entries, e)
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return letterRank(entries[i].Letter) < letterRank(entries[j].Letter)
	})
	return entries
}

func nextLetter(name string, used map[string]bool) string {
	lower := strings.ToLower(name)
	for _, r := range lower {
		if r >= 'a' && r <= 'z' && !used[string(r)] {
			return string(r)
		}
	}
	for r := 'a'; r <= 'z'; r++ {
		if !used[string(r)] && !strings.ContainsRune(lower, r) {
			return string(r)
		}
	}
	for r := '0'; r <= '9'; r++ {
		if !used[string(r)] {
			return string(r)
		}
	}
	return ""
}

func letterRank(letter string) int {
	if len(letter) == 0 {
		return 100
	}
	c := letter[0]
	if c >= 'a' && c <= 'z' {
		return int(c - 'a')
	}
	if c >= '0' && c <= '9' {
		return 26 + int(c-'0')
	}
	return 100
}

func (s *State) save() {
	_ = s.store.SetItem("settings", s.settings.Encode())
	s.version.Update(func(v int) int { return v + 1 })
}

func (s *State) refreshPermissions() {
	s.checkPermissions(nil)
}

// checkPermissions updates the displayed state before acting on the same result.
func (s *State) checkPermissions(onChecked func(helper.Permission)) {
	if s.bridge == nil {
		return
	}
	bridge := s.bridge
	go func() {
		p, err := bridge.Permissions()
		s.cx.Post(func() {
			if err != nil {
				if onChecked != nil {
					s.status.Set(s.trf("permissions.checkFailed", err))
				}
				return
			}
			s.permission.Set(p)
			if onChecked != nil {
				s.status.Set("")
				onChecked(p)
			}
		})
	}()
}

// refreshPickableApps refreshes the running applications shown in settings.
func (s *State) refreshPickableApps() {
	if s.bridge == nil || s.refreshingPicker {
		return
	}
	s.refreshingPicker = true
	var saved []string
	if runtime.GOOS != "linux" {
		cached := s.settingsIcons.GetUntracked()
		for _, id := range s.settings.Assignments {
			if cached[id] == "" {
				saved = append(saved, id)
			}
		}
	}
	go func() {
		apps, err := s.bridge.Apps()
		var installedIcons map[string]string
		if err == nil && len(saved) > 0 {
			for _, a := range apps {
				if a.Icon != "" {
					saved = slices.DeleteFunc(saved, func(id string) bool { return id == a.BundleID })
				}
			}
			if len(saved) > 0 {
				installedIcons, _ = s.bridge.SavedAppIcons(saved)
			}
		}
		s.cx.Post(func() {
			s.refreshingPicker = false
			if err != nil {
				return
			}
			known := make([]helper.App, 0, len(apps))
			for _, a := range apps {
				if a.BundleID == "" {
					continue
				}
				known = append(known, a)
			}
			sort.SliceStable(known, func(i, j int) bool {
				if known[i].Active != known[j].Active {
					return known[i].Active
				}
				// Same order buildEntries uses, so a suggested letter here
				// matches the letter the switcher shows for that app.
				return strings.ToLower(known[i].Name) < strings.ToLower(known[j].Name)
			})
			// Keep the icon for bound apps after they close, without keeping
			// their running state or growing the cache across unrelated apps.
			icons := make(map[string]string, len(known)+len(s.settings.Assignments))
			previous := s.settingsIcons.GetUntracked()
			for _, id := range s.settings.Assignments {
				if icon := installedIcons[id]; icon != "" {
					icons[id] = icon
				} else if icon := previous[id]; icon != "" {
					icons[id] = icon
				}
			}
			for _, a := range known {
				if a.Icon != "" {
					icons[a.BundleID] = a.Icon
				}
			}
			s.settingsIcons.Set(icons)
			s.known.Set(known)
		})
	}()
}
