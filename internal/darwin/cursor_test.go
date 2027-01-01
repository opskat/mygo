//go:build darwin && !ios

package darwin

import (
	"image"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// TestCursors gives every cursor an NSCursor: AppKit's own, a private
// one, or the nearest public one where macOS lacks it.
func TestCursors(t *testing.T) {
	load()
	withPool(func() {
		arrow := send(class("NSCursor"), "arrowCursor")
		// Without a window server, as over SSH, AppKit gives no arrow or
		// I-beam, which it draws from the system's cursors: the others
		// must still come, and none may raise (_moveCursor did).
		server := arrow != 0
		if !server {
			t.Log("no window server: the arrow and the I-beam are nil")
		}
		for c := platform.CursorDefault; c <= platform.CursorNoDrop; c++ {
			cur := nsCursor(c)
			// The arrow stands for those a build for the Mac App Store
			// can't take AppKit's private ones of, and comes nil too.
			arrowed := c == platform.CursorDefault || c == platform.CursorText ||
				appStore && (c == platform.CursorProgress || c == platform.CursorWait ||
					c == platform.CursorHelp || c == platform.CursorZoomIn || c == platform.CursorZoomOut)
			if cur == 0 && (server || !arrowed) {
				t.Errorf("cursor %d: no NSCursor", c)
			}
			if c != platform.CursorDefault && cur == arrow {
				t.Logf("cursor %d: the arrow (macOS has none of its own)", c)
			}
		}
		for _, c := range []platform.Cursor{platform.CursorNoDrop, platform.CursorCell, platform.CursorAllScroll} {
			if nsCursor(c) == arrow {
				t.Errorf("cursor %d is the arrow, though its fallback is public", c)
			}
		}
	})
}

func TestImageCursor(t *testing.T) {
	load()
	withPool(func() {
		img := image.NewRGBA(image.Rect(0, 0, 48, 32))
		img.Pix[3] = 255
		c := platform.AddCursorImage(&platform.CursorImage{Img: img, Hot: image.Pt(6, 4), Scale: 2})
		cur := nsCursor(c)
		if cur == 0 || cur != nsCursor(c) {
			t.Fatal("an image cursor has no lasting NSCursor")
		}
		if hot := msgPoint(cur, sel("hotSpot")); hot != (NSPoint{3, 2}) {
			t.Errorf("hot spot = %v, want 3, 2 points", hot)
		}
	})
}
