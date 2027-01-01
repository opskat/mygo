package platform

import (
	"bytes"
	"image"
	"math"
	"sync"

	"golang.org/x/image/draw"
)

// The cursors from firstCursorImage on are images an app gave
// (AddCursorImage). Cursor + 1 must fit a byte, as style.CursorShape.
const (
	firstCursorImage Cursor = 64
	cursorImageMax          = 128
)

// CursorImage is a pointer shape drawn from an image.
type CursorImage struct {
	// Img is the image, premultiplied, with its origin at 0, 0.
	Img *image.RGBA
	// Hot is the pixel that points.
	Hot image.Point
	// Scale is how many of its pixels a DIP is.
	Scale float32

	native map[int]cursorNative
}

type cursorNative struct {
	handle uintptr
	free   func()
}

// cursorImages holds the last cursorImageMax images, each at its index
// from firstCursorImage; next takes the place of the oldest.
var cursorImages struct {
	sync.Mutex
	all   []*CursorImage
	next  int
	freed []func()
}

// AddCursorImage returns the cursor showing c, the one it returned for the
// same image before if that is among the last 128.
func AddCursorImage(c *CursorImage) Cursor {
	cs := &cursorImages
	cs.Lock()
	defer cs.Unlock()
	for i, old := range cs.all {
		if old.Hot == c.Hot && old.Scale == c.Scale && old.Img.Rect == c.Img.Rect && bytes.Equal(old.Img.Pix, c.Img.Pix) {
			return firstCursorImage + Cursor(i)
		}
	}
	if len(cs.all) < cursorImageMax {
		cs.all = append(cs.all, c)
		return firstCursorImage + Cursor(len(cs.all)-1)
	}
	i := cs.next
	cs.next = (i + 1) % cursorImageMax
	for _, n := range cs.all[i].native {
		cs.freed = append(cs.freed, n.free)
	}
	cs.all[i] = c
	return firstCursorImage + Cursor(i)
}

// CursorImageOf returns the image of a cursor of AddCursorImage, or nil
// for the others.
func CursorImageOf(c Cursor) *CursorImage {
	cs := &cursorImages
	cs.Lock()
	defer cs.Unlock()
	if i := int(c) - int(firstCursorImage); i >= 0 && i < len(cs.all) {
		return cs.all[i]
	}
	return nil
}

// Native returns the system's cursor for c, which make makes once for each
// key, such as the display's DPI, and free frees after c left the last
// images. It runs on the main thread.
func (c *CursorImage) Native(key int, make func() (handle uintptr, free func())) uintptr {
	cs := &cursorImages
	cs.Lock()
	freed := cs.freed
	cs.freed = nil
	n, ok := c.native[key]
	cs.Unlock()
	for _, f := range freed {
		f()
	}
	if ok {
		return n.handle
	}
	h, free := make()
	if h == 0 {
		return 0
	}
	cs.Lock()
	if c.native == nil {
		c.native = map[int]cursorNative{}
	}
	c.native[key] = cursorNative{h, free}
	cs.Unlock()
	return h
}

// At returns the image and its hot spot for a display of scale pixels a
// DIP.
func (c *CursorImage) At(scale float64) (*image.RGBA, image.Point) {
	f := scale / float64(c.Scale)
	b := c.Img.Rect
	w, h := max(int(math.Round(float64(b.Dx())*f)), 1), max(int(math.Round(float64(b.Dy())*f)), 1)
	if w == b.Dx() && h == b.Dy() {
		return c.Img, c.Hot
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.BiLinear.Scale(out, out.Rect, c.Img, b, draw.Src, nil)
	return out, image.Pt(min(int(float64(c.Hot.X)*f), w-1), min(int(float64(c.Hot.Y)*f), h-1))
}
