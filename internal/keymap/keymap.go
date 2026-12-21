// Package keymap applies the macOS modifier remap that makes an external
// keyboard with a Windows layout behave like a Mac keyboard.
//
// hidutil's --matching option targets individual HID event services, so
// the mapping is applied only to external keyboards; the built-in
// keyboard and virtual keyboards keep their normal modifiers. Every Apply
// first clears the global UserKeyMapping that older builds wrote to all
// devices.
package keymap

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

const hidutilPath = "/usr/bin/hidutil"

// ErrNoExternalKeyboard is returned when Apply(true) finds no external
// keyboard service to remap.
var ErrNoExternalKeyboard = errors.New("no external keyboard found")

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

// Target identifies one external keyboard event service to remap.
type Target struct {
	VendorID   uint32
	ProductID  uint32
	LocationID uint32
}

// ExternalTargets reads `hidutil list` output and returns the keyboard
// event services that are not built in: usage page 1 / usage 6
// (keyboard), Built-In 0, and a transport other than Virtual or FIFO.
// Built-in keyboards report Built-In 1 and transport FIFO, so they are
// never included.
func ExternalTargets(listOutput string) []Target {
	seen := map[Target]bool{}
	var out []Target
	for _, line := range strings.Split(listOutput, "\n") {
		f := strings.Fields(line)
		if len(f) < 12 || f[3] != "1" || f[4] != "6" {
			continue
		}
		if f[len(f)-1] != "0" { // Built-In column
			continue
		}
		if transport := f[6]; transport == "Virtual" || transport == "FIFO" {
			continue
		}
		vendor, errV := strconv.ParseUint(strings.TrimPrefix(f[0], "0x"), 16, 32)
		product, errP := strconv.ParseUint(strings.TrimPrefix(f[1], "0x"), 16, 32)
		location, errL := strconv.ParseUint(strings.TrimPrefix(f[2], "0x"), 16, 32)
		if errV != nil || errP != nil || errL != nil || vendor == 0 {
			continue
		}
		t := Target{VendorID: uint32(vendor), ProductID: uint32(product), LocationID: uint32(location)}
		if seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

// matchJSON is the --matching selector for this keyboard's event service.
func (t Target) matchJSON() string {
	match := map[string]any{
		"VendorID":         t.VendorID,
		"ProductID":        t.ProductID,
		"PrimaryUsagePage": 1,
		"PrimaryUsage":     6,
	}
	if t.LocationID != 0 {
		match["LocationID"] = t.LocationID
	}
	data, _ := json.Marshal(match)
	return string(data)
}

func runHidutil(args ...string) error {
	cmd := exec.Command(hidutilPath, args...)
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

// Apply writes the remap to external keyboards through hidutil. It is a
// no-op off macOS. Any previous global mapping is cleared first, so a
// built-in keyboard remapped by an older build returns to normal.
func Apply(enabled bool) error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	if err := runHidutil("property", "--set", `{"UserKeyMapping":[]}`); err != nil {
		return err
	}
	if !enabled {
		return nil
	}
	list, err := exec.Command(hidutilPath, "list").Output()
	if err != nil {
		return fmt.Errorf("hidutil list: %w", err)
	}
	targets := ExternalTargets(string(list))
	if len(targets) == 0 {
		return ErrNoExternalKeyboard
	}
	for _, t := range targets {
		if err := runHidutil("property", "--matching", t.matchJSON(), "--set", Payload(true)); err != nil {
			return err
		}
	}
	return nil
}
