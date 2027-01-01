package ui

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
)

func TestImageCursor(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	img.Set(1, 1, color.NRGBA{R: 255, A: 128})
	a := ImageCursor(img, image.Pt(1, 1), 1)
	if a != ImageCursor(img, image.Pt(1, 1), 1) {
		t.Error("the same image has two shapes")
	}
	if a == ImageCursor(img, image.Pt(2, 1), 1) {
		t.Error("another hot spot has the same shape")
	}
	if ImageCursor(image.NewNRGBA(image.Rectangle{}), image.Point{}, 1) != style.CursorNone {
		t.Error("an empty image does not hide the pointer")
	}

	shape := NewSignal(style.CursorDefault)
	tt := NewTester(func() {
		Box().Style(style.Width(100), style.Height(100), style.Background(style.RGB(0, 0, 0)), style.Cursor(shape))
	}, 100, 100)
	defer tt.Close()
	tt.MoveTo(Point{X: 50, Y: 50})
	shape.Set(a)
	tt.Frame()
	if tt.Cursor() != a {
		t.Errorf("cursor = %v, want %v", tt.Cursor(), a)
	}
}
