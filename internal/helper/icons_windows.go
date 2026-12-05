package helper

import (
	"image"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	extractIconEx      = windows.NewLazySystemDLL("shell32.dll").NewProc("ExtractIconExW")
	destroyIcon        = user32.NewProc("DestroyIcon")
	drawIconEx         = user32.NewProc("DrawIconEx")
	gdi32              = windows.NewLazySystemDLL("gdi32.dll")
	createCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	createDIBSection   = gdi32.NewProc("CreateDIBSection")
	selectGDIObject    = gdi32.NewProc("SelectObject")
	deleteGDIObject    = gdi32.NewProc("DeleteObject")
	deleteDC           = gdi32.NewProc("DeleteDC")
	flushGDI           = gdi32.NewProc("GdiFlush")
)

type iconBitmapHeader struct {
	size                                                          uint32
	width, height                                                 int32
	planes, bits                                                  uint16
	compression, imageSize, xDensity, yDensity, colors, important uint32
}

func (winDesktop) appIcon(w nativeWindow) string {
	if !filepath.IsAbs(w.app.BundleID) || !strings.EqualFold(filepath.Ext(w.app.BundleID), ".exe") {
		return ""
	}
	path, err := windows.UTF16PtrFromString(w.app.BundleID)
	if err != nil {
		return ""
	}
	var icon uintptr
	if count, _, _ := extractIconEx.Call(uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&icon)), 0, 1); count != 1 || icon == 0 {
		return ""
	}
	defer destroyIcon.Call(icon)
	if img := renderWindowsIcon(icon); img != nil {
		return encodeAppIcon(img)
	}
	return ""
}

func renderWindowsIcon(icon uintptr) *image.NRGBA {
	const side = 48
	// A memory DC created without a source DC belongs to the creating thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dc, _, _ := createCompatibleDC.Call(0)
	if dc == 0 {
		return nil
	}
	defer deleteDC.Call(dc)
	header := iconBitmapHeader{size: 40, width: side, height: -side, planes: 1, bits: 32}
	var bits *byte
	bitmap, _, _ := createDIBSection.Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 {
		return nil
	}
	defer deleteGDIObject.Call(bitmap)
	if bits == nil {
		return nil
	}
	previous, _, _ := selectGDIObject.Call(dc, bitmap)
	if previous == 0 || previous == ^uintptr(0) {
		return nil
	}
	defer selectGDIObject.Call(dc, previous)
	pixels := unsafe.Slice(bits, side*side*4)
	// Draw on two opaque backgrounds to recover opacity for both alpha
	// icons and older icons with a transparency mask.
	clear(pixels)
	for i := 3; i < len(pixels); i += 4 {
		pixels[i] = 255
	}
	if ok, _, _ := drawIconEx.Call(dc, 0, 0, icon, side, side, 0, 0, 3); ok == 0 {
		return nil
	}
	flushGDI.Call()
	black := append([]byte(nil), pixels...)
	for i := range pixels {
		pixels[i] = 255
	}
	if ok, _, _ := drawIconEx.Call(dc, 0, 0, icon, side, side, 0, 0, 3); ok == 0 {
		return nil
	}
	flushGDI.Call()
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	for i := 0; i < len(pixels); i += 4 {
		alpha := 255 - max(0, int(pixels[i])-int(black[i]))
		if alpha == 0 {
			continue
		}
		for channel := 0; channel < 3; channel++ {
			img.Pix[i+channel] = byte(min(255, (int(black[i+2-channel])*255+alpha/2)/alpha))
		}
		img.Pix[i+3] = byte(alpha)
	}
	return img
}
