package helper

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"os"
	"strings"
	"sync/atomic"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

type x11Desktop struct {
	conn                                *xgb.Conn
	root                                xproto.Window
	activeWindow, clientList, windowPID xproto.Atom
	windowIcon                          xproto.Atom
	lastEvent                           atomic.Uint32
}

func newDesktopBackend() (desktopBackend, error) {
	if os.Getenv("XDG_SESSION_TYPE") == "wayland" || os.Getenv("WAYLAND_DISPLAY") != "" {
		return nil, errors.New("rcmd requires an Xorg desktop session on Linux")
	}
	conn, err := xgb.NewConn()
	if err != nil {
		return nil, fmt.Errorf("connect to X11: %w", err)
	}
	x := &x11Desktop{conn: conn, root: xproto.Setup(conn).DefaultScreen(conn).Root}
	for name, atom := range map[string]*xproto.Atom{
		"_NET_ACTIVE_WINDOW":        &x.activeWindow,
		"_NET_CLIENT_LIST_STACKING": &x.clientList,
		"_NET_WM_PID":               &x.windowPID,
		"_NET_WM_ICON":              &x.windowIcon,
	} {
		reply, err := xproto.InternAtom(conn, false, uint16(len(name)), name).Reply()
		if err != nil {
			conn.Close()
			return nil, err
		}
		*atom = reply.Atom
	}
	return x, nil
}

func (x *x11Desktop) listen(emit func(Event)) error {
	const (
		leftAlt       = 0xffe9
		rightAlt      = 0xffea
		altGr         = 0xfe03 // ISO_Level3_Shift
		escape        = 0xff1b
		evdevRightAlt = 108 // Standard Xorg keycode for the physical <RALT> key.
	)
	setup := xproto.Setup(x.conn)
	first := setup.MinKeycode
	mapping, err := xproto.GetKeyboardMapping(x.conn, first, byte(setup.MaxKeycode-first+1)).Reply()
	if err != nil {
		return err
	}
	var trigger, altGrKey, physicalRightAlt xproto.Keycode
	var keys [256]uint32
	var leftAltKeys [256]bool
	stride := int(mapping.KeysymsPerKeycode)
	for offset := 0; stride > 0 && offset < len(mapping.Keysyms); offset += stride {
		code := first + xproto.Keycode(offset/stride)
		for _, symbol := range mapping.Keysyms[offset : offset+stride] {
			switch symbol {
			case rightAlt:
				if trigger == 0 {
					trigger = code
				}
			case altGr:
				if altGrKey == 0 {
					altGrKey = code
				}
			case leftAlt:
				leftAltKeys[code] = true
			}
			if code == evdevRightAlt && (symbol == rightAlt || symbol == altGr) {
				physicalRightAlt = code
			}
			if keys[code] == 0 && (symbol == escape || symbol >= 'a' && symbol <= 'z' || symbol >= 'A' && symbol <= 'Z' || symbol >= '0' && symbol <= '9') {
				keys[code] = uint32(symbol)
			}
		}
	}
	if physicalRightAlt != 0 {
		trigger = physicalRightAlt
	} else if trigger == 0 {
		trigger = altGrKey
	}
	if trigger == 0 {
		return errors.New("no Right Alt key (Alt_R or AltGr) in the X11 keyboard map")
	}
	if err := xproto.GrabKeyChecked(x.conn, false, x.root, xproto.ModMaskAny, trigger, xproto.GrabModeAsync, xproto.GrabModeAsync).Check(); err != nil {
		return fmt.Errorf("grab Right Alt in X11: %w", err)
	}
	go func() {
		enqueue, closeQueue := queueKeyboardEvents(emit)
		defer closeQueue()
		hold := triggerHold{emit: enqueue}
		var pressed [256]bool
		var leftAltDown bool
		for {
			event, err := x.conn.WaitForEvent()
			if event == nil && err == nil {
				return
			}
			switch key := event.(type) {
			case xproto.KeyPressEvent:
				x.lastEvent.Store(uint32(key.Time))
				if key.Detail == trigger {
					if !hold.active {
						// State precedes this key press, so Right Alt itself is absent.
						leftAltDown = key.State&xproto.ModMask1 != 0
					}
					hold.trigger(true)
				} else if leftAltKeys[key.Detail] {
					leftAltDown = true
				} else if hold.active && !pressed[key.Detail] {
					pressed[key.Detail] = true
					symbol := keys[key.Detail]
					hold.selectKey(symbol, symbol == escape, leftAltDown)
				}
			case xproto.KeyReleaseEvent:
				x.lastEvent.Store(uint32(key.Time))
				pressed[key.Detail] = false
				if key.Detail == trigger {
					hold.trigger(false)
					clear(pressed[:])
				} else if leftAltKeys[key.Detail] {
					leftAltDown = false
				}
			}
		}
	}()
	return nil
}

func (x *x11Desktop) property(window xproto.Window, property, kind xproto.Atom, length uint32) []byte {
	reply, err := xproto.GetProperty(x.conn, false, window, property, kind, 0, length).Reply()
	if err != nil || reply == nil {
		return nil
	}
	return reply.Value
}

func (x *x11Desktop) windows() ([]nativeWindow, error) {
	var active xproto.Window
	if data := x.property(x.root, x.activeWindow, xproto.AtomWindow, 1); len(data) >= 4 {
		active = xproto.Window(xgb.Get32(data))
	}
	list := x.property(x.root, x.clientList, xproto.AtomWindow, 4096)
	var windows []nativeWindow
	for end := len(list); end >= 4; end -= 4 {
		id := xproto.Window(xgb.Get32(list[end-4 : end]))
		_, class, _ := bytes.Cut(x.property(id, xproto.AtomWmClass, xproto.AtomString, 256), []byte{0})
		name := string(bytes.TrimRight(class, "\x00"))
		if name == "" {
			continue
		}
		var pid int
		if data := x.property(id, x.windowPID, xproto.AtomCardinal, 1); len(data) >= 4 {
			pid = int(xgb.Get32(data))
		}
		if pid == os.Getppid() {
			continue
		}
		windows = append(windows, nativeWindow{id: uintptr(id), app: App{BundleID: strings.ToLower(name), Name: name, PID: pid, Active: id == active}})
	}
	return windows, nil
}

func (x *x11Desktop) focus(id uintptr) error {
	message := xproto.ClientMessageEvent{
		Format: 32, Window: xproto.Window(id), Type: x.activeWindow,
		Data: xproto.ClientMessageDataUnionData32New([]uint32{2, x.lastEvent.Load(), 0, 0, 0}),
	}
	return xproto.SendEventChecked(x.conn, false, x.root, xproto.EventMaskSubstructureRedirect|xproto.EventMaskSubstructureNotify, string(message.Bytes())).Check()
}

func (x *x11Desktop) appIcon(w nativeWindow) string {
	reply, err := xproto.GetProperty(x.conn, false, xproto.Window(w.id), x.windowIcon, xproto.AtomCardinal, 0, 262144).Reply()
	if err != nil || reply == nil || reply.Format != 32 || reply.Type != xproto.AtomCardinal {
		return ""
	}
	if img := decodeX11Icon(reply.Value); img != nil {
		return encodeAppIcon(img)
	}
	return ""
}

// EWMH stores a series of width, height and row-major ARGB pixels.
func decodeX11Icon(data []byte) *image.NRGBA {
	const target = 48
	var best []byte
	var width, height uint32
	for len(data) >= 8 {
		w, h := xgb.Get32(data), xgb.Get32(data[4:])
		data = data[8:]
		pixels := uint64(w) * uint64(h)
		if w == 0 || h == 0 || pixels > uint64(len(data)/4) {
			break
		}
		size, current := max(w, h), max(width, height)
		if best == nil || current < target && size > current || size >= target && size < current {
			best, width, height = data[:int(pixels)*4], w, h
		}
		data = data[int(pixels)*4:]
	}
	if best == nil {
		return nil
	}
	longest := max(width, height)
	w, h := int(width), int(height)
	if longest > target {
		w = max(1, int(uint64(width)*target/uint64(longest)))
		h = max(1, int(uint64(height)*target/uint64(longest)))
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			source := (y*int(height)/h)*int(width) + x*int(width)/w
			argb := xgb.Get32(best[source*4:])
			copy(img.Pix[y*img.Stride+x*4:], []byte{byte(argb >> 16), byte(argb >> 8), byte(argb), byte(argb >> 24)})
		}
	}
	return img
}
