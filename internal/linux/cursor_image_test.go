//go:build linux && !android && (amd64 || arm64 || loong64)

package linux

import (
	"image"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// TestImageCursor makes GDK's cursor of an app's image, which needs a
// display.
func TestImageCursor(t *testing.T) {
	if err := load(); err != nil {
		t.Skip("GTK4 unavailable:", err)
	}
	if !gtkInitCheck() {
		t.Skip("no display for GTK4")
	}
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	img.Pix[0], img.Pix[3] = 255, 255
	c := platform.AddCursorImage(&platform.CursorImage{Img: img, Hot: image.Pt(8, 6), Scale: 2})
	cur := gdkCursor(c)
	if cur == 0 || cur == gdkCursor(platform.CursorDefault) || cur != gdkCursor(c) {
		t.Fatal("an image has no cursor of its own that lasts")
	}
}
