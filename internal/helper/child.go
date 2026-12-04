package helper

import "time"

const childFlag = "--rcmd-keyboard-helper"

type triggerHold struct {
	id     uint64
	active bool
	emit   func(Event)
}

func (h *triggerHold) trigger(down bool) {
	if h.active == down {
		return
	}
	h.active = down
	if down {
		h.id++
		h.emit(Event{Event: "hold", On: true, HoldID: h.id})
	} else {
		h.emit(Event{Event: "hold", HoldID: h.id, ReleasedAtUS: time.Now().UnixMicro()})
	}
}

func (h *triggerHold) selectKey(key uint32, escape bool, option bool) {
	if escape {
		h.emit(Event{Event: "esc", HoldID: h.id})
		return
	}
	if key >= 'A' && key <= 'Z' {
		key += 'a' - 'A'
	}
	if key >= 'a' && key <= 'z' || key >= '0' && key <= '9' {
		h.emit(Event{Event: "letter", Letter: string(rune(key)), Option: option, HoldID: h.id})
	}
}
