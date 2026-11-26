//go:build windows

package screenshot

import (
	"encoding/binary"
	"image"
	"image/color"
	"testing"
)

func TestBuildClipboardDIB(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	// top-left pixel (0,0) = Red, bottom-left pixel (0,1) = Blue
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
	img.SetNRGBA(0, 1, color.NRGBA{R: 0, G: 0, B: 255, A: 255})

	dib, err := buildClipboardDIB(img)
	if err != nil {
		t.Fatalf("buildClipboardDIB failed: %v", err)
	}
	if len(dib) != 40+2*2*4 {
		t.Fatalf("unexpected DIB size: %d", len(dib))
	}
	if binary.LittleEndian.Uint32(dib[0:4]) != 40 {
		t.Fatal("invalid BITMAPINFOHEADER size")
	}
	if int32(binary.LittleEndian.Uint32(dib[8:12])) != 2 {
		t.Fatal("expected bottom-up height 2")
	}
	// bottom-up row 0 corresponds to y=1 (Blue in BGRA: B=255, G=0, R=0)
	if dib[40] != 255 || dib[42] != 0 {
		t.Fatalf("unexpected bottom row pixel BGRA: %v", dib[40:44])
	}
}
