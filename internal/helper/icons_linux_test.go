package helper

import (
	"image/color"
	"testing"

	"github.com/jezek/xgb"
)

func TestDecodeX11Icon(t *testing.T) {
	data := make([]byte, 3*4)
	xgb.Put32(data, 1)
	xgb.Put32(data[4:], 1)
	xgb.Put32(data[8:], 0x80123456)
	img := decodeX11Icon(data)
	if img == nil || img.NRGBAAt(0, 0) != (color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x80}) {
		t.Fatalf("ARGB pixel decoded incorrectly: %v", img)
	}
	if decodeX11Icon(data[:8]) != nil {
		t.Fatal("truncated pixel data should not produce an icon")
	}
}
