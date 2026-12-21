package app

import (
	"fmt"
	"sort"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/mark/rcmd-nsgo/internal/helper"
	"github.com/mark/rcmd-nsgo/internal/keymap"
)

// keyUsageNames names the HID keyboard/keypad page (0x07) usages the
// capture list shows. Anything else is printed as its hex usage.
var keyUsageNames = func() map[int]string {
	m := map[int]string{
		0x28: "Enter", 0x29: "Esc", 0x2A: "Backspace", 0x2B: "Tab", 0x2C: "Space",
		0x2D: "-", 0x2E: "=", 0x2F: "[", 0x30: "]", 0x31: "\\", 0x32: "NonUS #",
		0x33: ";", 0x34: "'", 0x35: "`", 0x36: ",", 0x37: ".", 0x38: "/", 0x39: "CapsLock",
		0x46: "PrintScreen", 0x47: "ScrollLock", 0x48: "Pause", 0x49: "Insert", 0x4A: "Home",
		0x4B: "PageUp", 0x4C: "Delete", 0x4D: "End", 0x4E: "PageDown",
		0x4F: "Right", 0x50: "Left", 0x51: "Down", 0x52: "Up",
		0x53: "NumLock", 0x54: "KP /", 0x55: "KP *", 0x56: "KP -", 0x57: "KP +", 0x58: "KP Enter",
		0x63: "KP .", 0x64: "ISO \\|", 0x65: "Menu", 0x66: "Power", 0x67: "KP =",
		0xE0: "LCtrl", 0xE1: "LShift", 0xE2: "LAlt", 0xE3: "LGui",
		0xE4: "RCtrl", 0xE5: "RShift", 0xE6: "RAlt", 0xE7: "RGui",
	}
	for i := 0; i < 26; i++ {
		m[0x04+i] = string(rune('A' + i))
	}
	for i := 0; i < 9; i++ {
		m[0x1E+i] = string(rune('1' + i))
	}
	m[0x27] = "0"
	for i := 0; i < 12; i++ {
		m[0x3A+i] = fmt.Sprintf("F%d", i+1)
		m[0x68+i] = fmt.Sprintf("F%d", i+13)
	}
	for i := 0; i < 10; i++ {
		m[0x59+i] = fmt.Sprintf("KP %d", i+1)
	}
	m[0x62] = "KP 0"
	for i := 0; i < 9; i++ {
		m[0x87+i] = fmt.Sprintf("Intl%d", i+1)
	}
	for i := 0; i < 10; i++ {
		m[0x90+i] = fmt.Sprintf("Lang%d", i+1)
	}
	return m
}()

// keyUsageName is the label of one HID usage in the capture list.
func keyUsageName(usage int) string {
	if name, ok := keyUsageNames[usage]; ok {
		return name
	}
	return fmt.Sprintf("0x%02X", usage)
}

// keyUsageLabel is a list entry: name and the usage the remap talks about.
func keyUsageLabel(usage int) string {
	return fmt.Sprintf("%s (0x%02X)", keyUsageName(usage), usage)
}

// keyLayout is what the captured usages say about the keyboard's shape.
type keyLayout struct {
	Standard  string // "ANSI", "ISO", "JIS", or "" when nothing was captured
	Form      string // "full", "tkl", "compact", or ""
	HasNumpad bool
	HasNav    bool
	HasArrows bool
	HasFKeys  bool
	HasISO    bool
	HasJIS    bool
}

// inferKeyLayout reads the captured usages for the layout family hints a
// keyboard physically has: the ISO extra \| key (0x64), the JIS
// international/language keys (0x87..0x99), the numeric keypad
// (0x53..0x63, 0x67), the navigation block (0x49..0x4E) and the arrows
// (0x4F..0x52). It is a heuristic over what was actually pressed.
func inferKeyLayout(usages []int) keyLayout {
	set := make(map[int]bool, len(usages))
	for _, u := range usages {
		set[u] = true
	}
	var l keyLayout
	l.HasISO = set[0x64]
	for u := 0x87; u <= 0x99; u++ {
		if set[u] {
			l.HasJIS = true
			break
		}
	}
	for u := 0x53; u <= 0x63; u++ {
		if set[u] {
			l.HasNumpad = true
			break
		}
	}
	if set[0x67] {
		l.HasNumpad = true
	}
	for u := 0x4F; u <= 0x52; u++ {
		if set[u] {
			l.HasArrows = true
			break
		}
	}
	for u := 0x49; u <= 0x4E; u++ {
		if set[u] {
			l.HasNav = true
			break
		}
	}
	for u := 0x3A; u <= 0x45; u++ {
		if set[u] {
			l.HasFKeys = true
			break
		}
	}
	if len(usages) > 0 {
		switch {
		case l.HasJIS:
			l.Standard = "JIS"
		case l.HasISO:
			l.Standard = "ISO"
		default:
			l.Standard = "ANSI"
		}
		switch {
		case l.HasNumpad:
			l.Form = "full"
		case l.HasNav || l.HasArrows:
			l.Form = "tkl"
		default:
			l.Form = "compact"
		}
	}
	return l
}

// onKeyCapture records one HID key press while capture is running.
func (s *State) onKeyCapture(ev helper.Event) {
	if ev.UsagePage != 7 || ev.Usage < 0x04 || ev.Usage > 0xE7 {
		return
	}
	keys := s.captureKeys.GetUntracked()
	for _, u := range keys {
		if u == ev.Usage {
			return
		}
	}
	next := append(append([]int(nil), keys...), ev.Usage)
	sort.Ints(next)
	s.captureKeys.Set(next)
}

// toggleKeyCapture starts or stops the helper's HID key capture.
func (s *State) toggleKeyCapture() {
	if s.bridge == nil {
		s.captureNote.Set(s.tr("capture.noHelper"))
		return
	}
	if s.captureOn.GetUntracked() {
		s.captureOn.Set(false)
		s.captureNote.Set("")
		go func() { _ = s.bridge.KeyCaptureStop() }()
		return
	}
	s.captureKeys.Set([]int{})
	s.captureNote.Set("")
	bridge := s.bridge
	go func() {
		err := bridge.KeyCaptureStart()
		s.cx.Post(func() {
			if err != nil {
				s.captureNote.Set(s.trf("capture.failed", err))
				return
			}
			s.captureOn.Set(true)
		})
	}()
}

// clearKeyCapture empties the captured key list.
func (s *State) clearKeyCapture() {
	s.captureKeys.Set([]int{})
	s.captureNote.Set("")
}

// selectKeyLabel picks a key in the diagram for manual labelling.
func (s *State) selectKeyLabel(usage int) {
	s.labelDraft.Set(s.settings.KeyLabel(usage))
	s.labelTarget.Set(usage)
}

// applyKeyLabel saves the drafted name for the selected key.
func (s *State) applyKeyLabel() {
	usage := s.labelTarget.GetUntracked()
	if usage == 0 {
		return
	}
	s.settings.SetKeyLabel(usage, s.labelDraft.GetUntracked())
	s.save()
}

// clearKeyLabel removes the manual name of the selected key.
func (s *State) clearKeyLabel() {
	usage := s.labelTarget.GetUntracked()
	if usage == 0 {
		return
	}
	s.settings.SetKeyLabel(usage, "")
	s.labelDraft.Set("")
	s.save()
}

// keyCaptureCard is the "measure this keyboard" card: start/stop a HID
// capture, list the usages that actually fired, and infer the layout.
func (s *State) keyCaptureCard(cx *core.Scope, secondary func() core.Color) core.Node {
	c := ui.ColorsOf(cx)
	return core.View{Style: core.Style{
		Direction: core.Column, AlignItems: core.AlignStretch, Gap: 10, Padding: core.All(16), CornerRadius: 12,
		Background: c.Surface(), BorderWidth: 1, BorderColor: c.Border(),
	}, Children: []core.Node{
		core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
			ui.Icon(lucide.Radar, 17, c.Text), ui.Text(s.tr("capture.title"), 15, ui.Semibold, c.Text),
		}},
		wrapped(ui.Text(s.tr("capture.detail"), 12, ui.Regular, secondary)),
		core.Dynamic(func(cx *core.Scope) core.Node {
			_ = s.version.Get()
			on := s.captureOn.Get()
			keys := s.captureKeys.Get()
			note := s.captureNote.Get()
			toggleText := s.tr("capture.start")
			if on {
				toggleText = s.tr("capture.stop")
			}
			children := []core.Node{core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: []core.Node{
				ui.Button{Text: toggleText, TestID: "capture-toggle", Variant: ui.ButtonPrimary, OnPress: func() { s.toggleKeyCapture() }},
				ui.Button{Text: s.tr("capture.clear"), TestID: "capture-clear", Variant: ui.ButtonSecondary, OnPress: func() { s.clearKeyCapture() }},
			}}}
			status := s.tr("capture.idle")
			if on {
				status = s.tr("capture.capturing")
			}
			if note != "" {
				status = note
			}
			children = append(children, wrapped(ui.Text(status, 12, ui.Regular, secondary)))
			if len(keys) > 0 {
				children = append(children, wrapped(ui.Text(s.trf("capture.count", len(keys)), 13, ui.Medium, c.Text)))
				layout := inferKeyLayout(keys)
				standard := s.tr("capture.standard." + layout.Standard)
				form := s.tr("capture.form." + layout.Form)
				children = append(children, wrapped(ui.Text(s.trf("capture.inference", standard, form), 12, ui.Regular, c.Text)))
				seen, total, annotated, missing := s.layoutCaptureStats(keys)
				if annotated > 0 {
					children = append(children, wrapped(ui.Text(s.trf("capture.layoutAnnotated", seen, total, annotated), 12, ui.Regular, secondary)))
				} else {
					children = append(children, wrapped(ui.Text(s.trf("capture.layout", seen, total), 12, ui.Regular, secondary)))
				}
				if s.settings.KeyboardRemap {
					children = append(children, wrapped(ui.Text(s.tr("capture.remapActive"), 11, ui.Regular, secondary)))
				}
				children = append(children, s.keyboardDiagram(cx, keys))
				if len(missing) > 0 {
					names := make([]string, len(missing))
					for i, u := range missing {
						names[i] = keyUsageLabel(u)
					}
					children = append(children, wrapped(ui.Text(s.trf("capture.missing", strings.Join(names, ", ")), 11, ui.Regular, secondary)))
				} else {
					children = append(children, wrapped(ui.Text(s.tr("capture.noneMissing"), 11, ui.Regular, secondary)))
				}
				children = append(children, wrapped(ui.Text(s.tr("capture.fnHint"), 11, ui.Regular, secondary)))
				if target := s.labelTarget.Get(); target != 0 {
					children = append(children, core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, Gap: 8}, Children: []core.Node{
						ui.Text(s.trf("capture.annotateTarget", keyUsageLabel(target)), 12, ui.Regular, c.Text),
						settingsInput(c, core.Input{
							Value:       s.labelDraft.Get,
							OnChange:    func(v string) { s.labelDraft.Set(v) },
							Placeholder: s.tr("capture.labelField"),
							Label:       s.tr("capture.labelField"),
							TestID:      "capture-label-input",
							Style:       core.Style{Width: core.Pt(150)},
						}),
						ui.Button{Text: s.tr("capture.applyLabel"), TestID: "capture-label-apply", Variant: ui.ButtonPrimary, OnPress: func() { s.applyKeyLabel() }},
						ui.Button{Text: s.tr("capture.clearLabel"), TestID: "capture-label-clear", Variant: ui.ButtonSecondary, OnPress: func() { s.clearKeyLabel() }},
					}})
				} else {
					children = append(children, wrapped(ui.Text(s.tr("capture.annotateHint"), 11, ui.Regular, secondary)))
				}
				labels := make([]string, len(keys))
				for i, u := range keys {
					labels[i] = keyUsageLabel(u)
				}
				children = append(children, wrapped(ui.Text(strings.Join(labels, "  ·  "), 12, ui.Regular, c.Text)))
			}
			return core.View{Style: core.Style{Gap: 8}, Children: children}
		}),
		wrapped(ui.Text(s.tr("capture.note"), 11, ui.Regular, secondary)),
	}}
}

// keyboardKeySpec is one cell of the drawn ANSI layout; usage 0 is a spacer.
type keyboardKeySpec struct {
	usage int
	units float32
}

// keyboardBlockSpec is a flexed group of keys: the main block, the
// navigation cluster, or the numeric keypad.
type keyboardBlockSpec struct {
	units float32
	keys  []keyboardKeySpec
}

func kbKey(usage int, units float32) keyboardKeySpec {
	return keyboardKeySpec{usage: usage, units: units}
}
func kbGap(units float32) keyboardKeySpec { return keyboardKeySpec{units: units} }
func kbBlock(units float32, keys ...keyboardKeySpec) keyboardBlockSpec {
	return keyboardBlockSpec{units: units, keys: keys}
}

// ansiKeyboardRows lays out a 104-key ANSI board: function row, number
// row, QWERTY row, home row, Shift row and modifier row, each with the
// navigation cluster and numeric keypad. Key units drive the flex widths
// (1u is an ordinary key; Backspace, Tab, Enter, Shift, Space and the
// keypad 0 are wider).
func ansiKeyboardRows() [][]keyboardBlockSpec {
	return [][]keyboardBlockSpec{
		{
			kbBlock(15,
				kbKey(0x29, 1), kbGap(0.5),
				kbKey(0x3A, 1), kbKey(0x3B, 1), kbKey(0x3C, 1), kbKey(0x3D, 1), kbGap(0.5),
				kbKey(0x3E, 1), kbKey(0x3F, 1), kbKey(0x40, 1), kbKey(0x41, 1), kbGap(0.5),
				kbKey(0x42, 1), kbKey(0x43, 1), kbKey(0x44, 1), kbKey(0x45, 1), kbGap(0.5)),
			kbBlock(3, kbKey(0x46, 1), kbKey(0x47, 1), kbKey(0x48, 1)),
			kbBlock(4),
		},
		{
			kbBlock(15,
				kbKey(0x35, 1), kbKey(0x1E, 1), kbKey(0x1F, 1), kbKey(0x20, 1), kbKey(0x21, 1), kbKey(0x22, 1),
				kbKey(0x23, 1), kbKey(0x24, 1), kbKey(0x25, 1), kbKey(0x26, 1), kbKey(0x27, 1), kbKey(0x2D, 1),
				kbKey(0x2E, 1), kbKey(0x2A, 2)),
			kbBlock(3, kbKey(0x49, 1), kbKey(0x4A, 1), kbKey(0x4B, 1)),
			kbBlock(4, kbKey(0x53, 1), kbKey(0x54, 1), kbKey(0x55, 1), kbKey(0x56, 1)),
		},
		{
			kbBlock(15,
				kbKey(0x2B, 1.5),
				kbKey(0x14, 1), kbKey(0x1A, 1), kbKey(0x08, 1), kbKey(0x15, 1), kbKey(0x17, 1), kbKey(0x1C, 1),
				kbKey(0x18, 1), kbKey(0x0C, 1), kbKey(0x12, 1), kbKey(0x13, 1), kbKey(0x2F, 1), kbKey(0x30, 1),
				kbKey(0x31, 1.5)),
			kbBlock(3, kbKey(0x4C, 1), kbKey(0x4D, 1), kbKey(0x4E, 1)),
			kbBlock(4, kbKey(0x5F, 1), kbKey(0x60, 1), kbKey(0x61, 1), kbKey(0x57, 1)),
		},
		{
			kbBlock(15,
				kbKey(0x39, 1.75),
				kbKey(0x04, 1), kbKey(0x16, 1), kbKey(0x07, 1), kbKey(0x09, 1), kbKey(0x0A, 1), kbKey(0x0B, 1),
				kbKey(0x0D, 1), kbKey(0x0E, 1), kbKey(0x0F, 1), kbKey(0x33, 1), kbKey(0x34, 1),
				kbKey(0x28, 2.25)),
			kbBlock(3),
			kbBlock(4, kbKey(0x5C, 1), kbKey(0x5D, 1), kbKey(0x5E, 1), kbGap(1)),
		},
		{
			kbBlock(15,
				kbKey(0xE1, 2.25),
				kbKey(0x1D, 1), kbKey(0x1B, 1), kbKey(0x06, 1), kbKey(0x19, 1), kbKey(0x05, 1), kbKey(0x11, 1),
				kbKey(0x10, 1), kbKey(0x36, 1), kbKey(0x37, 1), kbKey(0x38, 1),
				kbKey(0xE5, 2.75)),
			kbBlock(3, kbGap(1), kbKey(0x52, 1), kbGap(1)),
			kbBlock(4, kbKey(0x59, 1), kbKey(0x5A, 1), kbKey(0x5B, 1), kbKey(0x58, 1)),
		},
		{
			kbBlock(15,
				kbKey(0xE0, 1.25), kbKey(0xE3, 1.25), kbKey(0xE2, 1.25), kbKey(0x2C, 6.25),
				kbKey(0xE6, 1.25), kbKey(0xE7, 1.25), kbKey(0x65, 1.25), kbKey(0xE4, 1.25)),
			kbBlock(3, kbKey(0x50, 1), kbKey(0x51, 1), kbKey(0x4F, 1)),
			kbBlock(4, kbKey(0x62, 2), kbKey(0x63, 1), kbGap(1)),
		},
	}
}

// keyCapLabels shortens the names that would not fit on a drawn keycap.
var keyCapLabels = map[int]string{
	0x28: "Enter", 0x29: "Esc", 0x2A: "Bksp", 0x2B: "Tab", 0x2C: "Space", 0x39: "Caps",
	0x46: "PrtSc", 0x47: "ScrLk", 0x48: "Pause", 0x49: "Ins", 0x4A: "Home", 0x4B: "PgUp",
	0x4C: "Del", 0x4D: "End", 0x4E: "PgDn",
	0x4F: "→", 0x50: "←", 0x51: "↓", 0x52: "↑",
	0x53: "Num", 0x54: "/", 0x55: "*", 0x56: "-", 0x57: "+", 0x58: "Ent",
	0x63: ".", 0x64: "\\|", 0x65: "Menu", 0x67: "=",
	0xE0: "Ctrl", 0xE1: "Shift", 0xE2: "Alt", 0xE3: "Win",
	0xE4: "Ctrl", 0xE5: "Shift", 0xE6: "Alt", 0xE7: "Win",
}

// keyCapLabel is the text drawn on one keycap.
func keyCapLabel(usage int) string {
	switch {
	case usage >= 0x59 && usage <= 0x61:
		return fmt.Sprintf("%d", usage-0x58) // keypad 1..9
	case usage == 0x62:
		return "0"
	}
	if label, ok := keyCapLabels[usage]; ok {
		return label
	}
	return keyUsageName(usage)
}

// layoutCaptureStats counts how many of the layout's keys are known —
// captured, or labelled by hand — and returns the usages still missing.
func (s *State) layoutCaptureStats(captured []int) (seen, total, annotated int, missing []int) {
	set := make(map[int]bool, len(captured))
	for _, u := range captured {
		set[u] = true
	}
	for _, row := range ansiKeyboardRows() {
		for _, block := range row {
			for _, key := range block.keys {
				if key.usage == 0 {
					continue
				}
				total++
				switch {
				case set[key.usage]:
					seen++
				case s.settings.KeyLabel(key.usage) != "":
					seen++
					annotated++
				default:
					missing = append(missing, key.usage)
				}
			}
		}
	}
	return seen, total, annotated, missing
}

// keyCap draws one key: captured or manually labelled keys sit on an
// accent tint, keys neither captured nor labelled stay dimmed. Clicking a
// key selects it for manual labelling. When the Windows-to-Mac remap is
// on, a remapped key shows its physical name above the symbol it now
// produces (for example "Alt" over "⌘").
func keyCap(c ui.Colors, key keyboardKeySpec, known bool, custom, mapped string, onPress func()) core.Node {
	color := c.Text
	style := core.Style{
		Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
		FlexGrow: key.units, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), Height: core.Pt(30),
		Padding: core.Symmetric(0, 2), CornerRadius: 5, BorderWidth: 1,
		Background: ui.Mix(c.Surface(), c.Accent(), 0.22), BorderColor: c.Accent(),
	}
	if !known {
		style.Background = c.Inset()
		style.BorderColor = c.Border()
		color = func() core.Color { return ui.Mix(c.Inset(), c.Text(), 0.45) }
	}
	text := custom
	if text == "" {
		text = keyCapLabel(key.usage)
	}
	var children []core.Node
	if mapped != "" {
		style.BorderColor = c.Accent()
		physical := ui.Text(text, 7, ui.Regular, color)
		physical.MaxLines, physical.EllipsizeMode = 1, core.EllipsizeTail
		output := ui.Text(mapped, 10, ui.Semibold, c.Accent)
		output.MaxLines = 1
		outputView := core.View{TestID: fmt.Sprintf("kbd-out-%02X", key.usage), Children: []core.Node{output}}
		children = []core.Node{core.View{Style: core.Style{
			Direction: core.Column, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 0,
		}, Children: []core.Node{physical, outputView}}}
	} else {
		label := ui.Text(text, 9, ui.Medium, color)
		label.MaxLines, label.EllipsizeMode = 1, core.EllipsizeTail
		children = []core.Node{label}
	}
	return core.View{Style: style, TestID: fmt.Sprintf("kbd-key-%02X", key.usage),
		OnPress: func(core.PressEvent) { onPress() }, Children: children}
}

// modifierSymbol is the Mac modifier glyph a usage produces.
func modifierSymbol(usage int) string {
	switch usage {
	case 0xE3, 0xE7:
		return "⌘"
	case 0xE2, 0xE6:
		return "⌥"
	case 0xE0, 0xE4:
		return "⌃"
	case 0xE1, 0xE5:
		return "⇧"
	}
	return ""
}

// remapDiagramLabels maps the physical usages the Windows-to-Mac remap
// touches to the modifier symbol they now produce. Empty when disabled.
func remapDiagramLabels(enabled bool) map[int]string {
	out := map[int]string{}
	if !enabled {
		return out
	}
	for _, m := range keymap.WindowsToMac {
		if symbol := modifierSymbol(int(m.Dst & 0xFF)); symbol != "" {
			out[int(m.Src&0xFF)] = symbol
		}
	}
	return out
}

// keyboardDiagram draws the captured keyboard on a 104-key ANSI template.
func (s *State) keyboardDiagram(cx *core.Scope, captured []int) core.Node {
	c := ui.ColorsOf(cx)
	set := make(map[int]bool, len(captured))
	for _, u := range captured {
		set[u] = true
	}
	remapped := remapDiagramLabels(s.settings.KeyboardRemap)
	var rows []core.Node
	for _, row := range ansiKeyboardRows() {
		var blocks []core.Node
		for _, b := range row {
			var cells []core.Node
			for _, key := range b.keys {
				if key.usage == 0 {
					cells = append(cells, core.View{Style: core.Style{FlexGrow: key.units, FlexBasis: core.Pt(0)}})
					continue
				}
				custom := s.settings.KeyLabel(key.usage)
				usage := key.usage
				cells = append(cells, keyCap(c, key, set[usage] || custom != "", custom, remapped[usage], func() { s.selectKeyLabel(usage) }))
			}
			blocks = append(blocks, core.View{Style: core.Style{Direction: core.Row, Gap: 3, FlexGrow: b.units, FlexBasis: core.Pt(0), MinWidth: core.Pt(0)}, Children: cells})
		}
		rows = append(rows, core.View{Style: core.Style{Direction: core.Row, Gap: 12, AlignItems: core.AlignStretch}, Children: blocks})
	}
	return core.View{Style: core.Style{Direction: core.Column, Gap: 4, Padding: core.All(8), CornerRadius: 10, Background: c.Surface(), BorderWidth: 1, BorderColor: c.Border()}, Children: rows}
}
