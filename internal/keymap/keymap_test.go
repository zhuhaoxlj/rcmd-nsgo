package keymap

import (
	"encoding/json"
	"testing"
)

func TestPayloadEnabled(t *testing.T) {
	var decoded struct {
		UserKeyMapping []Mapping `json:"UserKeyMapping"`
	}
	if err := json.Unmarshal([]byte(Payload(true)), &decoded); err != nil {
		t.Fatalf("payload is not valid JSON: %v", err)
	}
	if len(decoded.UserKeyMapping) != len(WindowsToMac) {
		t.Fatalf("got %d mappings, want %d", len(decoded.UserKeyMapping), len(WindowsToMac))
	}
	want := map[uint64]uint64{}
	for _, m := range WindowsToMac {
		want[m.Src] = m.Dst
	}
	for _, m := range decoded.UserKeyMapping {
		if want[m.Src] != m.Dst {
			t.Errorf("mapping 0x%X -> 0x%X, want 0x%X", m.Src, m.Dst, want[m.Src])
		}
	}
}

func TestPayloadDisabledClearsMapping(t *testing.T) {
	var decoded struct {
		UserKeyMapping []Mapping `json:"UserKeyMapping"`
	}
	if err := json.Unmarshal([]byte(Payload(false)), &decoded); err != nil {
		t.Fatalf("payload is not valid JSON: %v", err)
	}
	if decoded.UserKeyMapping == nil || len(decoded.UserKeyMapping) != 0 {
		t.Fatalf("disabled payload = %v, want an empty array", decoded.UserKeyMapping)
	}
}

func TestWindowsToMacMapping(t *testing.T) {
	pairs := map[uint64]uint64{
		0x7000000E2: 0x7000000E3, // left Alt -> left Command
		0x7000000E3: 0x7000000E2, // left Win -> left Option
		0x7000000E6: 0x7000000E7, // right Alt -> right Command
	}
	if len(WindowsToMac) != len(pairs) {
		t.Fatalf("got %d mappings, want %d", len(WindowsToMac), len(pairs))
	}
	for _, m := range WindowsToMac {
		if pairs[m.Src] != m.Dst {
			t.Errorf("mapping 0x%X -> 0x%X, want 0x%X", m.Src, m.Dst, pairs[m.Src])
		}
	}
}
