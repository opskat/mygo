package ui

import (
	"image"
	"image/draw"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// ImageCursor returns a pointer shape for style.Cursor that shows img, its
// pixel hot pointing, such as the pointer of a remote desktop. scale is how
// many of its pixels a DIP is, 1 for an image to show at its size in DIPs.
//
//	shape.Set(ui.ImageCursor(img, image.Pt(4, 4), 1))
//
// MyGo keeps the last 128 images: the shape of an older one may show
// another, so call ImageCursor again for an image that comes back, which
// costs nothing while it is kept. An empty image is style.CursorNone.
// Mobile systems show their own pointer for it.
func ImageCursor(img image.Image, hot image.Point, scale float32) style.CursorShape {
	b := img.Bounds()
	if b.Empty() {
		return style.CursorNone
	}
	if scale <= 0 {
		scale = 1
	}
	px := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(px, px.Rect, img, b.Min, draw.Src)
	hot = hot.Sub(b.Min)
	hot.X, hot.Y = min(max(hot.X, 0), b.Dx()-1), min(max(hot.Y, 0), b.Dy()-1)
	return style.CursorShape(platform.AddCursorImage(&platform.CursorImage{Img: px, Hot: hot, Scale: scale}) + 1)
}
