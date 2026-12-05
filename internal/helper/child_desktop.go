//go:build linux || windows

package helper

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

type nativeWindow struct {
	id  uintptr
	app App
}

type desktopBackend interface {
	listen(func(Event)) error
	windows() ([]nativeWindow, error)
	focus(uintptr) error
	appIcon(nativeWindow) string
}

func encodeAppIcon(img image.Image) string {
	var pngBytes bytes.Buffer
	if png.Encode(&pngBytes, img) != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(pngBytes.Bytes())
}

// queueKeyboardEvents decouples native input dispatch from stdout. Only
// the producer closes the queue, after its last call to enqueue.
func queueKeyboardEvents(emit func(Event)) (enqueue func(Event), closeQueue func()) {
	wake := make(chan struct{}, 1)
	var mu sync.Mutex
	var queue []Event
	go func() {
		for range wake {
			mu.Lock()
			events := queue
			queue = nil
			mu.Unlock()
			for _, event := range events {
				emit(event)
			}
		}
	}()
	return func(event Event) {
		mu.Lock()
		queue = append(queue, event)
		mu.Unlock()
		select {
		case wake <- struct{}{}:
		default:
		}
	}, func() { close(wake) }
}

// RunChild runs the native keyboard backend in a separate process so the
// keyboard loop can answer even when the UI is busy.
func RunChild() bool {
	if len(os.Args) != 2 || os.Args[1] != childFlag {
		return false
	}
	backend, setupErr := newDesktopBackend()
	encoder := json.NewEncoder(os.Stdout)
	var output sync.Mutex
	emit := func(value any) {
		output.Lock()
		defer output.Unlock()
		_ = encoder.Encode(value)
	}
	if setupErr == nil {
		setupErr = backend.listen(func(event Event) { emit(event) })
	}
	decoder := json.NewDecoder(os.Stdin)
	for {
		var request struct {
			ID      uint64
			Action  string
			Payload struct {
				Bundle  string
				Index   int
				Icons   bool
				HoldID  uint64
				Bundles []string
			}
		}
		if decoder.Decode(&request) != nil {
			return true
		}
		var result any
		err := setupErr
		if err == nil && request.Action == "savedAppIcons" {
			icons := map[string]string{}
			if runtime.GOOS == "windows" {
				for _, id := range request.Payload.Bundles {
					if icon := backend.appIcon(nativeWindow{app: App{BundleID: id}}); icon != "" {
						icons[id] = icon
					}
				}
			}
			result = icons
		} else if err == nil {
			// Settings needs icons, but shortcut holds stay on the fast path.
			result, err = desktopRequest(backend, request.Action, request.Payload.Bundle, request.Payload.Index, request.Payload.Icons && request.Payload.HoldID == 0)
		}
		if err != nil {
			emit(map[string]any{"id": request.ID, "ok": false, "error": err.Error()})
		} else {
			emit(map[string]any{"id": request.ID, "ok": true, "result": result})
		}
	}
}

func desktopRequest(backend desktopBackend, action, bundle string, index int, icons bool) (any, error) {
	switch action {
	case "permissions":
		return Permission{Accessibility: true, InputMonitoring: true}, nil
	case "requestPermissions", "shortcutDiagnostic":
		return nil, nil
	case "apps", "frontmost", "activate", "focusWindow":
	default:
		return nil, errors.New("action unavailable on this platform: " + action)
	}
	windows, err := backend.windows()
	if err != nil {
		return nil, err
	}
	switch action {
	case "frontmost":
		for _, window := range windows {
			if window.app.Active {
				return window.app, nil
			}
		}
		return App{}, nil
	case "activate", "focusWindow":
		var matches []nativeWindow
		for _, window := range windows {
			if window.app.BundleID == bundle {
				matches = append(matches, window)
			}
		}
		if len(matches) == 0 {
			return nil, errors.New("no open window for this application")
		}
		return nil, backend.focus(matches[min(max(index, 0), len(matches)-1)].id)
	}
	apps := make([]App, 0)
	positions := make(map[string]int)
	for _, window := range windows {
		app := window.app
		if position, seen := positions[app.BundleID]; seen {
			apps[position].Windows++
			apps[position].Active = apps[position].Active || app.Active
			if icons && apps[position].Icon == "" {
				apps[position].Icon = backend.appIcon(window)
			}
			continue
		}
		positions[app.BundleID] = len(apps)
		app.Windows, app.WindowsKnown = 1, true
		if icons {
			app.Icon = backend.appIcon(window)
		}
		apps = append(apps, app)
	}
	return apps, nil
}

func imageName(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}
