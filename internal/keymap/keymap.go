// Package keymap applies the macOS modifier remap that makes a keyboard
// with a Windows layout behave like a Mac keyboard.
//
// The mapping is written through hidutil, which applies it to every
// keyboard in the session until the machine reboots or a keyboard is
// re-enumerated. Clearing it resets the whole UserKeyMapping property.
package keymap

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

const hidutilPath = "/usr/bin/hidutil"

// Mapping is one physical HID usage remapped to another.
type Mapping struct {
	Src uint64 `json:"HIDKeyboardModifierMappingSrc"`
	Dst uint64 `json:"HIDKeyboardModifierMappingDst"`
}

// WindowsToMac is the remap the preferences window offers:
//
//	left Alt  (0xE2) -> left Command  (0xE3)
//	left Win  (0xE3) -> left Option   (0xE2)
//	right Alt (0xE6) -> right Command (0xE7)
//
// On a PC keyboard macOS reports the physical Alt as Option and the
// physical Win key as Command. Swapping them puts Command next to the
// space bar, where a Mac keyboard has it; the right Alt (AltGr) becomes
// the right Command the switcher uses as its trigger.
var WindowsToMac = []Mapping{
	{Src: 0x7000000E2, Dst: 0x7000000E3},
	{Src: 0x7000000E3, Dst: 0x7000000E2},
	{Src: 0x7000000E6, Dst: 0x7000000E7},
}

// Payload returns the JSON value hidutil's --set expects for enabled.
// Disabling sends an empty mapping, which clears UserKeyMapping.
func Payload(enabled bool) string {
	mappings := []Mapping{}
	if enabled {
		mappings = WindowsToMac
	}
	data, err := json.Marshal(map[string]any{"UserKeyMapping": mappings})
	if err != nil {
		return `{"UserKeyMapping":[]}`
	}
	return string(data)
}

// Apply writes the remap through hidutil. It is a no-op off macOS.
func Apply(enabled bool) error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	cmd := exec.Command(hidutilPath, "property", "--set", Payload(enabled))
	out, err := cmd.CombinedOutput()
	if err != nil {
		text := strings.TrimSpace(string(out))
		if text == "" {
			return fmt.Errorf("hidutil: %w", err)
		}
		return fmt.Errorf("hidutil: %w: %s", err, text)
	}
	return nil
}
