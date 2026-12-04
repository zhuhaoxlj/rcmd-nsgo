//go:build windows

package helper

const (
	winAlt      = 0x12 // VK_MENU, when a driver reports generic Alt
	winLeftAlt  = 0xa4
	winRightAlt = 0xa5
	winEscape   = 0x1b
	winExtended = 0x01
	winInjected = 0x10
	winKeyUp    = 0x80
)

type keyboardHookData struct{ vk, scan, flags uint32 }

type windowsKeyboard struct {
	hold     triggerHold
	captured [256]bool
	leftAlt  bool
}

// handle returns whether the event is consumed by the switcher.
func (k *windowsKeyboard) handle(key keyboardHookData) bool {
	// AltGr layouts can send a synthetic left Ctrl with scan code 0x21d.
	// Preserve the down/up pair even if it straddles the switcher's hold.
	if key.flags&winInjected != 0 || key.scan == 0x21d || key.vk >= uint32(len(k.captured)) {
		return false
	}
	vk := key.vk
	if vk == winAlt {
		vk = winLeftAlt
		if key.flags&winExtended != 0 {
			vk = winRightAlt
		}
	}
	down := key.flags&winKeyUp == 0
	switch vk {
	case winRightAlt:
		k.hold.trigger(down)
		return true
	case winLeftAlt:
		k.leftAlt = down
	}
	if k.captured[vk] {
		k.captured[vk] = down
		return true
	}
	if !down || !k.hold.active {
		return false
	}
	k.captured[vk] = true
	k.hold.selectKey(vk, vk == winEscape, k.leftAlt)
	return true
}
