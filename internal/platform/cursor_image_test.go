package platform

import (
	"image"
	"testing"
)

func cursorOf(n int) *CursorImage {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Pix[0], img.Pix[1], img.Pix[3] = byte(n), byte(n>>8), 255
	return &CursorImage{Img: img, Hot: image.Pt(1, 2), Scale: 1}
}

func TestCursorImages(t *testing.T) {
	first := cursorOf(0)
	a := AddCursorImage(first)
	if CursorImageOf(a) != first || CursorImageOf(CursorPointer) != nil {
		t.Fatal("CursorImageOf does not tell images from shapes")
	}
	if b := AddCursorImage(cursorOf(0)); b != a {
		t.Fatalf("the same image = %d, want %d", b, a)
	}
	makes, frees := 0, 0
	make := func() (uintptr, func()) { makes++; return 7, func() { frees++ } }
	first.Native(96, make)
	first.Native(96, make)
	first.Native(192, make)
	if makes != 2 {
		t.Fatalf("made %d natives for two keys", makes)
	}
	var last Cursor
	for n := 1; n <= cursorImageMax; n++ {
		last = AddCursorImage(cursorOf(n))
	}
	if last != a || CursorImageOf(a) == first {
		t.Fatalf("the oldest image was not replaced: %d at %d", last, a)
	}
	if int(last)+1 > 255 || int(firstCursorImage)+cursorImageMax > 255 {
		t.Fatal("cursors exceed a byte")
	}
	CursorImageOf(last).Native(96, make)
	if frees != 2 {
		t.Fatalf("freed %d natives of the image replaced, want 2", frees)
	}
}

func TestCursorImageAt(t *testing.T) {
	c := cursorOf(3)
	if img, hot := c.At(1); img != c.Img || hot != c.Hot {
		t.Fatal("At(1) is not the image itself")
	}
	if img, hot := c.At(2); img.Rect.Dx() != 8 || hot != image.Pt(2, 4) {
		t.Fatalf("At(2) = %v, hot %v", img.Rect, hot)
	}
}
