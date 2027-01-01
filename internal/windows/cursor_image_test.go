//go:build windows && (amd64 || arm64)

package windows

import (
	"image"
	"testing"
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
)

func TestImageCursor(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 20, 10))
	for i := range 20 * 5 {
		img.Pix[i*4], img.Pix[i*4+3] = 128, 128
	}
	c := &platform.CursorImage{Img: img, Hot: image.Pt(4, 3), Scale: 1}
	procGetIconInfo := user32.NewProc("GetIconInfo")
	for _, tc := range []struct{ dpi, x, y int }{{96, 4, 3}, {192, 8, 6}} {
		cur := imageCursor(c, tc.dpi)
		if cur == 0 || cur != imageCursor(c, tc.dpi) {
			t.Fatalf("dpi %d: no lasting cursor", tc.dpi)
		}
		var ii iconInfo
		if ok, _, err := procGetIconInfo.Call(cur, uintptr(unsafe.Pointer(&ii))); ok == 0 {
			t.Fatal(err)
		}
		procDeleteObject.Call(ii.Mask)
		procDeleteObject.Call(ii.Color)
		if ii.Icon != 0 || int(ii.X) != tc.x || int(ii.Y) != tc.y {
			t.Errorf("dpi %d: icon %d, hot spot %d, %d, want a cursor at %d, %d", tc.dpi, ii.Icon, ii.X, ii.Y, tc.x, tc.y)
		}
	}
}
