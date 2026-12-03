package helper

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32         = windows.NewLazySystemDLL("user32.dll")
	setWindowsHook = user32.NewProc("SetWindowsHookExW")
	callNextHook   = user32.NewProc("CallNextHookEx")
	unhook         = user32.NewProc("UnhookWindowsHookEx")
	getMessage     = user32.NewProc("GetMessageW")
	peekMessage    = user32.NewProc("PeekMessageW")
	getKeyState    = user32.NewProc("GetAsyncKeyState")
	enumWindows    = user32.NewProc("EnumWindows")
	isVisible      = user32.NewProc("IsWindowVisible")
	isIconic       = user32.NewProc("IsIconic")
	getWindow      = user32.NewProc("GetWindow")
	getTitleLength = user32.NewProc("GetWindowTextLengthW")
	getWindowPID   = user32.NewProc("GetWindowThreadProcessId")
	getForeground  = user32.NewProc("GetForegroundWindow")
	setForeground  = user32.NewProc("SetForegroundWindow")
	showWindow     = user32.NewProc("ShowWindowAsync")
	attachInput    = user32.NewProc("AttachThreadInput")
	getModule      = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW")
)

type winDesktop struct{}

type keyboardHookData struct{ vk, scan, flags uint32 }

func newDesktopBackend() (desktopBackend, error) { return winDesktop{}, nil }

func (winDesktop) listen(emit func(Event)) error {
	const (
		rightWin         = 0x5c
		leftAlt          = 0xa4
		rightAlt         = 0xa5
		escape           = 0x1b
		lowLevelKeyboard = 13
		keyReleased      = 0x80
		injected         = 0x10
	)
	started := make(chan error, 1)
	// Keep pipe I/O off the Windows hook thread, including when the UI stalls.
	wake := make(chan struct{}, 1)
	var queueMu sync.Mutex
	var queue []Event
	go func() {
		for range wake {
			queueMu.Lock()
			events := queue
			queue = nil
			queueMu.Unlock()
			for _, event := range events {
				emit(event)
			}
		}
	}()
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(wake)
		hold := triggerHold{emit: func(event Event) {
			queueMu.Lock()
			queue = append(queue, event)
			queueMu.Unlock()
			select {
			case wake <- struct{}{}:
			default:
			}
		}}
		var captured [256]bool
		var altDown [2]bool
		callback := windows.NewCallback(func(code int32, message uintptr, key *keyboardHookData) uintptr {
			if code == 0 {
				if key.flags&injected == 0 && key.vk < uint32(len(captured)) {
					down := key.flags&keyReleased == 0
					if key.vk == leftAlt || key.vk == rightAlt {
						altDown[key.vk-leftAlt] = down
					}
					switch {
					case key.vk == rightWin:
						if down && !hold.active {
							for i, key := range []uintptr{leftAlt, rightAlt} {
								state, _, _ := getKeyState.Call(key)
								altDown[i] = state&0x8000 != 0
							}
						}
						hold.trigger(down)
						return 1
					case captured[key.vk]:
						captured[key.vk] = down
						return 1
					case down && hold.active:
						captured[key.vk] = true
						hold.selectKey(key.vk, key.vk == escape, altDown[0] || altDown[1])
						return 1
					}
				}
			}
			result, _, _ := callNextHook.Call(0, uintptr(code), message, uintptr(unsafe.Pointer(key)))
			return result
		})
		module, _, _ := getModule.Call(0)
		hook, _, err := setWindowsHook.Call(lowLevelKeyboard, callback, module, 0)
		if hook == 0 {
			started <- fmt.Errorf("install Windows keyboard hook: %w", err)
			return
		}
		defer unhook.Call(hook)
		started <- nil
		var message [6]uintptr // MSG on Windows amd64/arm64
		for {
			result, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
			if int32(result) <= 0 {
				return
			}
		}
	}()
	return <-started
}

type winEnumeration struct {
	windows    []nativeWindow
	foreground uintptr
}

var enumerateWindow = windows.NewCallback(func(window uintptr, out *winEnumeration) uintptr {
	visible, _, _ := isVisible.Call(window)
	owner, _, _ := getWindow.Call(window, 4) // GW_OWNER
	title, _, _ := getTitleLength.Call(window)
	if visible == 0 || owner != 0 || title == 0 {
		return 1
	}
	var pid uint32
	getWindowPID.Call(window, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 || pid == uint32(os.Getppid()) {
		return 1
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return 1
	}
	defer windows.CloseHandle(process)
	path := make([]uint16, 32768)
	length := uint32(len(path))
	if windows.QueryFullProcessImageName(process, 0, &path[0], &length) == nil {
		name := windows.UTF16ToString(path[:length])
		out.windows = append(out.windows, nativeWindow{id: window, app: App{
			BundleID: strings.ToLower(name), Name: imageName(name), PID: int(pid), Active: window == out.foreground,
		}})
	}
	return 1
})

func (winDesktop) windows() ([]nativeWindow, error) {
	foreground, _, _ := getForeground.Call()
	result := winEnumeration{foreground: foreground}
	var pin runtime.Pinner
	pin.Pin(&result)
	defer pin.Unpin()
	ok, _, err := enumWindows.Call(enumerateWindow, uintptr(unsafe.Pointer(&result)))
	if ok == 0 {
		return nil, err
	}
	return result.windows, nil
}

func (winDesktop) focus(id uintptr) error {
	minimized, _, _ := isIconic.Call(id)
	if minimized != 0 {
		showWindow.Call(id, 9) // SW_RESTORE
	}
	if ok, _, _ := setForeground.Call(id); ok != 0 {
		return nil
	}
	// A low-level hook receives the shortcut before it reaches an app's input
	// queue. If Windows denies the initial focus request, share the current
	// foreground thread's input queue for the duration of the focus request.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	foreground, _, _ := getForeground.Call()
	thread, _, _ := getWindowPID.Call(foreground, 0)
	self := uintptr(windows.GetCurrentThreadId())
	if thread != 0 && thread != self {
		var message [6]uintptr
		peekMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0, 0)
		if ok, _, _ := attachInput.Call(self, thread, 1); ok != 0 {
			defer attachInput.Call(self, thread, 0)
			if focused, _, _ := setForeground.Call(id); focused != 0 {
				return nil
			}
		}
	}
	return errors.New("Windows did not allow the application to come to the foreground")
}
