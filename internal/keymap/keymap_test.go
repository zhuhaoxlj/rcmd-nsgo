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

func TestExternalTargetsSkipsBuiltInAndVirtual(t *testing.T) {
	const sample = `Services:
VendorID ProductID LocationID UsagePage Usage RegistryID Transport Class Product UserClass Built-In
0x0      0x0       0x31       1         6     0x100000d1f FIFO   AppleHIDKeyboardEventDriverV2 Apple Internal Keyboard / Trackpad (null) 1
0x0      0x0       0x0        1         6     0x10007a6c2 Virtual AppleUserHIDEventService OpenLogi Virtual Keyboard AppleUserHIDEventDriver 0
0x0      0x0       0x0        1         6     0x10007a6bc Virtual IOHIDUserDevice OpenLogi Virtual Keyboard (null) 0
0x3554   0xfc03    0x2100000  1         6     0x10007853b USB    AppleUserHIDEventService 2.4G Receiver AppleUserHIDEventDriver 0
0x3554   0xfc03    0x2100000  1         2     0x10007853c USB    AppleUserHIDEventService 2.4G Receiver AppleUserHIDEventDriver 0
`
	targets := ExternalTargets(sample)
	if len(targets) != 1 {
		t.Fatalf("got %d targets %+v, want 1", len(targets), targets)
	}
	want := Target{VendorID: 0x3554, ProductID: 0xfc03, LocationID: 0x2100000}
	if targets[0] != want {
		t.Fatalf("target = %+v, want %+v", targets[0], want)
	}
}

func TestMatchJSONOmitsZeroLocation(t *testing.T) {
	var m map[string]any
	if err := json.Unmarshal([]byte((Target{VendorID: 1, ProductID: 2}).matchJSON()), &m); err != nil {
		t.Fatalf("match JSON: %v", err)
	}
	if _, ok := m["LocationID"]; ok {
		t.Fatalf("LocationID should be omitted when zero: %v", m)
	}
	if m["PrimaryUsagePage"] != float64(1) || m["PrimaryUsage"] != float64(6) {
		t.Fatalf("unexpected usage selector: %v", m)
	}
}
