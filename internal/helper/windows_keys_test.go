//go:build windows

package helper

import "testing"

func TestWindowsRightAltSwitch(t *testing.T) {
	for _, trigger := range []keyboardHookData{{vk: winRightAlt}, {vk: winAlt, flags: winExtended}} {
		var events []Event
		keyboard := windowsKeyboard{hold: triggerHold{emit: func(event Event) { events = append(events, event) }}}
		if !keyboard.handle(trigger) || !keyboard.handle(keyboardHookData{vk: 'W'}) || !keyboard.handle(keyboardHookData{vk: 'W'}) {
			t.Fatal("right Alt, the shortcut, and its repeat should be consumed")
		}
		trigger.flags |= winKeyUp
		if !keyboard.handle(trigger) || !keyboard.handle(keyboardHookData{vk: 'W', flags: winKeyUp}) {
			t.Fatal("right Alt and the captured letter should both consume key-up")
		}
		if len(events) != 3 || events[0].Event != "hold" || !events[0].On ||
			events[1].Event != "letter" || events[1].Letter != "w" || events[1].Option ||
			events[2].Event != "hold" || events[2].On || events[2].HoldID != events[0].HoldID {
			t.Fatalf("unexpected switch events: %+v", events)
		}
	}
}

func TestWindowsOnlyRightAltTriggers(t *testing.T) {
	const altGrCompanion = 0x21d
	var events []Event
	keyboard := windowsKeyboard{hold: triggerHold{emit: func(event Event) { events = append(events, event) }}}
	if keyboard.handle(keyboardHookData{vk: winLeftAlt}) || keyboard.handle(keyboardHookData{vk: 'X'}) || len(events) != 0 {
		t.Fatal("left Alt alone should reach the active application")
	}
	const rightWindows = 0x5c
	if keyboard.handle(keyboardHookData{vk: rightWindows}) || keyboard.handle(keyboardHookData{vk: rightWindows, flags: winKeyUp}) || len(events) != 0 {
		t.Fatal("right Windows should pass through without triggering a hold")
	}
	keyboard.handle(keyboardHookData{vk: winRightAlt})
	if keyboard.handle(keyboardHookData{vk: 0xa2, scan: altGrCompanion}) {
		t.Fatal("AltGr's companion Ctrl press should pass through")
	}
	keyboard.handle(keyboardHookData{vk: 'R'})
	if len(events) != 2 || !events[1].Option {
		t.Fatalf("left Alt should remain available for assignments: %+v", events)
	}
	keyboard.handle(keyboardHookData{vk: winRightAlt, flags: winKeyUp})
	if keyboard.handle(keyboardHookData{vk: 0xa2, scan: altGrCompanion, flags: winKeyUp}) || keyboard.hold.active {
		t.Fatal("the final trigger should end the hold and preserve the companion Ctrl release")
	}
}
