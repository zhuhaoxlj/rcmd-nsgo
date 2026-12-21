package app

import (
	"runtime"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/mark/rcmd-nsgo/internal/model"
)

func TestInferKeyLayoutANSICompact(t *testing.T) {
	// Letters, space and modifiers only: ANSI, no keypad or navigation block.
	usages := []int{0x04, 0x05, 0x06, 0x2C, 0xE1, 0xE2, 0xE3}
	l := inferKeyLayout(usages)
	if l.Standard != "ANSI" || l.Form != "compact" {
		t.Fatalf("got %s/%s, want ANSI/compact", l.Standard, l.Form)
	}
	if l.HasNumpad || l.HasNav || l.HasArrows || l.HasISO || l.HasJIS {
		t.Fatalf("unexpected flags: %+v", l)
	}
}

func TestInferKeyLayoutFullSize(t *testing.T) {
	// A 104-key ANSI board: navigation cluster, arrows, keypad, F row.
	usages := []int{0x04, 0x3A, 0x45, 0x49, 0x4A, 0x4E, 0x4F, 0x52, 0x53, 0x59, 0x62, 0x63, 0x67, 0xE0, 0xE7}
	l := inferKeyLayout(usages)
	if l.Standard != "ANSI" || l.Form != "full" {
		t.Fatalf("got %s/%s, want ANSI/full", l.Standard, l.Form)
	}
	if !l.HasNumpad || !l.HasNav || !l.HasArrows || !l.HasFKeys {
		t.Fatalf("missing flags: %+v", l)
	}
}

func TestInferKeyLayoutTKL(t *testing.T) {
	// No keypad, but arrows and the navigation block.
	l := inferKeyLayout([]int{0x04, 0x3A, 0x49, 0x4A, 0x4B, 0x4C, 0x4D, 0x4E, 0x4F, 0x50, 0x51, 0x52})
	if l.Standard != "ANSI" || l.Form != "tkl" {
		t.Fatalf("got %s/%s, want ANSI/tkl", l.Standard, l.Form)
	}
	if l.HasNumpad {
		t.Fatalf("unexpected numpad flag: %+v", l)
	}
}

func TestInferKeyLayoutISO(t *testing.T) {
	l := inferKeyLayout([]int{0x04, 0x64, 0xE1})
	if l.Standard != "ISO" || !l.HasISO {
		t.Fatalf("got %+v, want ISO", l)
	}
}

func TestInferKeyLayoutJIS(t *testing.T) {
	// JIS boards also report the ISO extra key on some models; JIS wins.
	l := inferKeyLayout([]int{0x04, 0x64, 0x87, 0x8A, 0x90})
	if l.Standard != "JIS" || !l.HasJIS {
		t.Fatalf("got %+v, want JIS", l)
	}
}

func TestInferKeyLayoutEmpty(t *testing.T) {
	l := inferKeyLayout(nil)
	if l.Standard != "" || l.Form != "" {
		t.Fatalf("got %s/%s, want empty", l.Standard, l.Form)
	}
}

func TestKeyUsageName(t *testing.T) {
	for usage, want := range map[int]string{
		0x04: "A", 0x1D: "Z", 0x1E: "1", 0x27: "0", 0x3A: "F1", 0x45: "F12",
		0x64: "ISO \\|", 0xE2: "LAlt", 0xE6: "RAlt", 0xE7: "RGui", 0x87: "Intl1", 0x90: "Lang1",
	} {
		if got := keyUsageName(usage); got != want {
			t.Errorf("keyUsageName(0x%02X) = %q, want %q", usage, got, want)
		}
	}
	if got := keyUsageName(0x7F); got != "0x7F" {
		t.Errorf("unknown usage = %q, want hex fallback", got)
	}
}

func TestANSIKeyboardLayoutHas104UniqueKeys(t *testing.T) {
	seen := map[int]bool{}
	total := 0
	for _, row := range ansiKeyboardRows() {
		for _, block := range row {
			for _, key := range block.keys {
				if key.usage == 0 {
					continue
				}
				if seen[key.usage] {
					t.Fatalf("usage 0x%02X appears twice in the layout", key.usage)
				}
				seen[key.usage] = true
				total++
			}
		}
	}
	if total != 104 {
		t.Fatalf("layout has %d keys, want 104", total)
	}
	for _, required := range []int{0x04, 0x1D, 0x27, 0x2A, 0x2C, 0x31, 0x39, 0x3A, 0x45, 0x49, 0x4C, 0x4F, 0x52, 0x53, 0x57, 0x58, 0x59, 0x62, 0x63, 0x65, 0xE0, 0xE1, 0xE2, 0xE3, 0xE4, 0xE5, 0xE6, 0xE7} {
		if !seen[required] {
			t.Errorf("layout is missing usage 0x%02X", required)
		}
	}
}

func TestLayoutCaptureStatsMissingRightWin(t *testing.T) {
	s := &State{settings: model.Default()}
	// The 103 keys from the capture list: every 104-key ANSI usage except
	// the right Win/Gui key (0xE7), which is physically Fn on this board.
	var captured []int
	for _, row := range ansiKeyboardRows() {
		for _, block := range row {
			for _, key := range block.keys {
				if key.usage != 0 && key.usage != 0xE7 {
					captured = append(captured, key.usage)
				}
			}
		}
	}
	seen, total, annotated, missing := s.layoutCaptureStats(captured)
	if seen != 103 || total != 104 || annotated != 0 {
		t.Fatalf("seen=%d total=%d annotated=%d, want 103/104/0", seen, total, annotated)
	}
	if len(missing) != 1 || missing[0] != 0xE7 {
		t.Fatalf("missing = %v, want [0xE7]", missing)
	}

	// Manually labelling the missing slot as Fn counts it as known.
	s.settings.SetKeyLabel(0xE7, "Fn")
	seen, total, annotated, missing = s.layoutCaptureStats(captured)
	if seen != 104 || total != 104 || annotated != 1 || len(missing) != 0 {
		t.Fatalf("after label: seen=%d total=%d annotated=%d missing=%v", seen, total, annotated, missing)
	}
}

func TestManualKeyLabelPersists(t *testing.T) {
	s := model.Default()
	s.SetKeyLabel(0xE7, "  Fn  ")
	if got := s.KeyLabel(0xE7); got != "Fn" {
		t.Fatalf("KeyLabel = %q, want Fn", got)
	}
	loaded := model.Load(s.Encode())
	if got := loaded.KeyLabel(0xE7); got != "Fn" {
		t.Fatalf("loaded KeyLabel = %q, want Fn", got)
	}
	loaded.SetKeyLabel(0xE7, "   ")
	if got := loaded.KeyLabel(0xE7); got != "" {
		t.Fatalf("cleared KeyLabel = %q, want empty", got)
	}
}

func TestKeyCapLabel(t *testing.T) {
	for usage, want := range map[int]string{
		0x04: "A", 0x1E: "1", 0x2A: "Bksp", 0x35: "`", 0x31: "\\", 0x39: "Caps", 0x3A: "F1",
		0x46: "PrtSc", 0x49: "Ins", 0x4A: "Home", 0x4F: "→", 0x52: "↑", 0x53: "Num",
		0x59: "1", 0x61: "9", 0x62: "0", 0x63: ".", 0xE0: "Ctrl", 0xE3: "Win", 0xE7: "Win",
	} {
		if got := keyCapLabel(usage); got != want {
			t.Errorf("keyCapLabel(0x%02X) = %q, want %q", usage, got, want)
		}
	}
}

func TestKeyboardPageRendersCapturedDiagram(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("keyboard settings page is only available on macOS")
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s := New(cx)
		s.captureKeys.Set([]int{0x04, 0x05, 0x2C, 0xE0, 0xE1, 0xE2, 0xE3, 0xE4, 0xE5, 0xE6})
		return s.SettingsView(cx)
	}, nsgotest.Size(1040, 640))
	app.Press("id:settings-keyboard")
	app.Find("text:键盘渲染：10 / 104 键已采集")
	app.Find("text:未采集到的键：")
}

func TestRemapDiagramLabels(t *testing.T) {
	if got := remapDiagramLabels(false); len(got) != 0 {
		t.Fatalf("disabled labels = %v, want empty", got)
	}
	got := remapDiagramLabels(true)
	want := map[int]string{0xE2: "⌘", 0xE3: "⌥", 0xE6: "⌘"}
	if len(got) != len(want) {
		t.Fatalf("labels = %v, want %v", got, want)
	}
	for usage, symbol := range want {
		if got[usage] != symbol {
			t.Errorf("label 0x%02X = %q, want %q", usage, got[usage], symbol)
		}
	}
}

func TestKeyboardDiagramShowsRemapWhenEnabled(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("keyboard settings page is only available on macOS")
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s := New(cx)
		s.settings.KeyboardRemap = true
		s.captureKeys.Set([]int{0x04, 0x2C, 0xE0, 0xE1, 0xE2, 0xE3, 0xE4, 0xE5, 0xE6, 0xE7})
		return s.SettingsView(cx)
	}, nsgotest.Size(1040, 640))
	app.Press("id:settings-keyboard")
	app.Find("text:映射生效中")
	app.Find("id:kbd-out-E2")
	app.Find("id:kbd-out-E3")
	app.Find("id:kbd-out-E6")
}
