//go:build windows && (amd64 || arm64)

package windows

import (
	"math"
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
)

var (
	procCreateCursor  = user32.NewProc("CreateCursor")
	procDestroyCursor = user32.NewProc("DestroyCursor")
)

const smCxCursor = 13

// drawnCursor creates the cursors Windows has none of, as browsers bring
// their own: a magnifier with a plus or a minus for zooming, and a thick
// plus selecting cells. It returns 0 for the others.
func drawnCursor(c platform.Cursor) uintptr {
	if c != platform.CursorZoomIn && c != platform.CursorZoomOut && c != platform.CursorCell {
		return 0
	}
	n, _, _ := procGetSystemMetrics.Call(smCxCursor)
	size := int(max(32, min(n, 256))) &^ 15 // whole WORDs a row
	and, xor, hx, hy := cursorMasks(c, size)
	h, _, _ := procCreateCursor.Call(instance(), uintptr(hx), uintptr(hy), uintptr(size), uintptr(size),
		uintptr(unsafe.Pointer(&and[0])), uintptr(unsafe.Pointer(&xor[0])))
	return h
}

// cursorMasks draws c on size by size pixels, as CreateCursor takes it: a
// bit a pixel, the most significant first, AND 1 and XOR 0 where the
// screen shows through, both 0 for black and XOR 1 for white. hx, hy is
// the hot spot. The shapes are drawn on a grid of 32 scaled to size.
func cursorMasks(c platform.Cursor, size int) (and, xor []byte, hx, hy int) {
	f := float64(size) / 32
	stride := size / 8
	and, xor = make([]byte, stride*size), make([]byte, stride*size)
	black := make([]bool, size*size)
	white := make([]bool, size*size)
	// A system cursor leaves more of its cell transparent than the
	// magnifier did at full size (#2945).
	scale := 1.0
	if c != platform.CursorCell {
		scale = 0.75
	}
	at := func(i, j int) (x, y float64) {
		x, y = (float64(i)+0.5)/f, (float64(j)+0.5)/f
		return 16 + (x-16)/scale, 16 + (y-16)/scale
	}
	if c == platform.CursorCell {
		// A white plus with a black edge.
		const arm, half = 10.5, 2.5
		plus := func(x, y, grow float64) bool {
			dx, dy := math.Abs(x-16), math.Abs(y-16)
			return dx <= half+grow && dy <= arm+grow || dy <= half+grow && dx <= arm+grow
		}
		for j := range size {
			for i := range size {
				x, y := at(i, j)
				white[j*size+i] = plus(x, y, 0)
				black[j*size+i] = !white[j*size+i] && plus(x, y, 1.25)
			}
		}
		hx, hy = size/2, size/2
	} else {
		// A black ring around a white lens, with a handle down to the
		// right and a plus or a minus in the lens.
		const cx, cy, r, ring = 12, 12, 9.5, 2.25
		for j := range size {
			for i := range size {
				x, y := at(i, j)
				d := math.Hypot(x-cx, y-cy)
				// The handle, along the diagonal from the ring outward.
				t := max(0, min(1, ((x-17.5)+(y-17.5))/2/9.5))
				hdx, hdy := x-(17.5+9.5*t), y-(17.5+9.5*t)
				sign := math.Abs(y-cy) <= 1.25 && math.Abs(x-cx) <= 4.75
				if c == platform.CursorZoomIn {
					sign = sign || math.Abs(x-cx) <= 1.25 && math.Abs(y-cy) <= 4.75
				}
				b := d >= r-ring && (d <= r || math.Hypot(hdx, hdy) <= 2.25) || sign
				black[j*size+i] = b
				white[j*size+i] = !b && d < r-ring
			}
		}
		// A white edge around the black, which shows on dark backgrounds.
		for j := range size {
			for i := range size {
				if black[j*size+i] || white[j*size+i] {
					continue
				}
				for k := range 9 {
					ni, nj := i+k%3-1, j+k/3-1
					if ni >= 0 && nj >= 0 && ni < size && nj < size && black[nj*size+ni] {
						white[j*size+i] = true
						break
					}
				}
			}
		}
		hx = int((16 + (cx-16)*scale) * f)
		hy = int((16 + (cy-16)*scale) * f)
	}
	for j := range size {
		for i := range size {
			bit := byte(0x80) >> (i % 8)
			switch k := j*stride + i/8; {
			case white[j*size+i]:
				xor[k] |= bit
			case !black[j*size+i]:
				and[k] |= bit
			}
		}
	}
	return and, xor, hx, hy
}

// imageCursor returns the cursor of an app's image on a display of dpi, or
// 0.
func imageCursor(c *platform.CursorImage, dpi int) uintptr {
	return c.Native(dpi, func() (uintptr, func()) {
		img, hot := c.At(float64(dpi) / 96)
		w, h := img.Rect.Dx(), img.Rect.Dy()
		hdr := bitmapInfoHeader{Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
		hdr.Size = uint32(unsafe.Sizeof(hdr))
		var bits uintptr
		color, _, _ := procCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&hdr)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
		if color == 0 || bits == 0 {
			return 0, nil
		}
		defer procDeleteObject.Call(color)
		// A cursor's pixels are BGRA of straight alpha, as an icon's.
		px := unsafe.Slice((*uint32)(native(bits)), w*h)
		for i := range px {
			p := img.Pix[i*4 : i*4+4 : i*4+4]
			if a := uint32(p[3]); a != 0 {
				un := func(v byte) uint32 { return min((uint32(v)*255+a/2)/a, 255) }
				px[i] = a<<24 | un(p[0])<<16 | un(p[1])<<8 | un(p[2])
			}
		}
		mask := make([]byte, (w+15)/16*2*h)
		// A cursor without any alpha is drawn by its mask alone: an image
		// that shows nothing hides the pointer.
		for i := range mask {
			mask[i] = 0xff
		}
		for i, v := range px {
			if v>>24 != 0 {
				mask[i/w*((w+15)/16*2)+i%w/8] &^= 0x80 >> (i % w % 8)
			}
		}
		m, _, _ := procCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, uintptr(unsafe.Pointer(&mask[0])))
		if m == 0 {
			return 0, nil
		}
		defer procDeleteObject.Call(m)
		ii := iconInfo{X: uint32(hot.X), Y: uint32(hot.Y), Mask: m, Color: color}
		cur, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
		return cur, func() { procDestroyCursor.Call(cur) }
	})
}
