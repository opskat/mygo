// The drawing rules in this file and in xterm_box_defs.go are ported from
// CustomGlyphs.ts of xterm.js's addon-webgl, under this license:
//
// Copyright (c) 2018, The xterm.js authors (https://github.com/xtermjs/xterm.js)
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package terminal

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// xtermDrawn reports whether r is drawn by xterm.js addon-webgl CustomGlyphs
// when Font.XtermMetrics is enabled.
func xtermDrawn(r rune) bool {
	if drawn(r) {
		return true
	}
	switch {
	case 0x2500 <= r && r <= 0x257f:
		return true
	case 0xe0b0 <= r && r <= 0xe0be:
		return true
	}
	return false
}

// xtermSnap translates a normalized coordinate f in [0, 1] into device pixels
// inside a cell of dimension size, matching CustomGlyphs.ts translateArgs
// (with doClamp=true): clamp(round(f*size + 0.5) - 0.5, size, 0), leaving 0 at 0.
func xtermSnap(f, size float32) float32 {
	v := f * size
	if v == 0 {
		return 0
	}
	snapped := float32(math.Round(float64(v+0.5))) - 0.5
	if snapped < 0 {
		return 0
	}
	if snapped > size {
		return size
	}
	return snapped
}

// xtermStrokePoint evaluates an affine coordinate a + bx*xp + by*yp, scales by
// the cell dimension, snaps it as CustomGlyphs.ts translateArgs does, and
// returns DIPs relative to the view origin.
func xtermStrokePoint(pt [6]float32, off int, xp, yp, dim, origin, scale float32) float32 {
	v := (pt[off] + pt[off+1]*xp + pt[off+2]*yp) * dim
	if v != 0 {
		v = float32(math.Round(float64(v+0.5))) - 0.5
		if v < 0 {
			v = 0
		}
		if v > dim {
			v = dim
		}
	}
	return (origin + v) / scale
}

// drawXtermBox draws box-drawing, block, shade and Powerline glyphs using
// xterm.js addon-webgl CustomGlyphs.ts geometry and stroke weights.
func drawXtermBox(p *ui.Painter, r rune, c ui.Rect, col style.Color, fontSize float32) {
	s := p.Scale()
	x0, y0 := float32(math.Round(float64(c.X*s))), float32(math.Round(float64(c.Y*s)))
	x1, y1 := float32(math.Round(float64((c.X+c.W)*s))), float32(math.Round(float64((c.Y+c.H)*s)))
	w, h := x1-x0, y1-y0
	if w <= 0 || h <= 0 {
		return
	}

	// Block elements & shades (U+2580..U+259F).
	if 0x2580 <= r && r <= 0x259f {
		if r >= 0x2591 && r <= 0x2593 {
			drawXtermShade(p, r, x0, y0, w, h, col, s)
			return
		}
		drawXtermBlock(r, x0, y0, w, h, p, col, s)
		return
	}

	// Sextants (U+1FB00..U+1FB3B).
	if 0x1fb00 <= r && r <= 0x1fb3b {
		fill := func(ax, ay, bx, by float32) {
			if bx > ax && by > ay {
				var path ui.Path
				path.MoveTo(ax/s, ay/s).LineTo(bx/s, ay/s).LineTo(bx/s, by/s).LineTo(ax/s, by/s).Close()
				p.FillPath(&path, col)
			}
		}
		drawSextant(r, x0, y0, w, h, fill)
		return
	}

	// Powerline separators (U+E0B0..U+E0BE).
	if 0xe0b0 <= r && r <= 0xe0be {
		drawXtermPowerline(p, r, c, x0, y0, w, h, col, fontSize, s)
		return
	}

	// Box drawing (U+2500..U+257F) from the generated CustomGlyphs.ts table.
	strokes, ok := xtermBoxStrokes[r]
	if !ok {
		return
	}
	xp := float32(0.15)
	yp := float32(0.15) * w / h
	for _, st := range strokes {
		var path ui.Path
		path.Cap(ui.ButtCap).Join(ui.MiterJoin)
		for _, cmd := range st.cmds {
			switch cmd.op {
			case 'M', 'L':
				px := xtermStrokePoint(cmd.pts[0], 0, xp, yp, w, x0, s)
				py := xtermStrokePoint(cmd.pts[0], 3, xp, yp, h, y0, s)
				if cmd.op == 'M' {
					path.MoveTo(px, py)
				} else {
					path.LineTo(px, py)
				}
			case 'C':
				c1x := xtermStrokePoint(cmd.pts[0], 0, xp, yp, w, x0, s)
				c1y := xtermStrokePoint(cmd.pts[0], 3, xp, yp, h, y0, s)
				c2x := xtermStrokePoint(cmd.pts[1], 0, xp, yp, w, x0, s)
				c2y := xtermStrokePoint(cmd.pts[1], 3, xp, yp, h, y0, s)
				ex := xtermStrokePoint(cmd.pts[2], 0, xp, yp, w, x0, s)
				ey := xtermStrokePoint(cmd.pts[2], 3, xp, yp, h, y0, s)
				path.CubeTo(c1x, c1y, c2x, c2y, ex, ey)
			}
		}
		p.StrokePath(&path, st.weight, col)
	}
}

// drawXtermBlock draws U+2580..U+2590 and U+2594..U+259F blocks as
// fractional rects (eighth-cell geometry from CustomGlyphs.ts).
func drawXtermBlock(r rune, x0, y0, w, h float32, p *ui.Painter, col style.Color, s float32) {
	fill := func(ax, ay, bx, by float32) {
		if bx <= ax || by <= ay {
			return
		}
		var path ui.Path
		path.MoveTo(ax/s, ay/s).LineTo(bx/s, ay/s).LineTo(bx/s, by/s).LineTo(ax/s, by/s).Close()
		p.FillPath(&path, col)
	}
	xe, ye := w/8, h/8
	x := func(i float32) float32 { return x0 + i*xe }
	y := func(i float32) float32 { return y0 + i*ye }
	type vec struct{ x, y, w, h float32 }
	var rects []vec
	switch r {
	case 0x2580:
		rects = []vec{{0, 0, 8, 4}}
	case 0x2581:
		rects = []vec{{0, 7, 8, 1}}
	case 0x2582:
		rects = []vec{{0, 6, 8, 2}}
	case 0x2583:
		rects = []vec{{0, 5, 8, 3}}
	case 0x2584:
		rects = []vec{{0, 4, 8, 4}}
	case 0x2585:
		rects = []vec{{0, 3, 8, 5}}
	case 0x2586:
		rects = []vec{{0, 2, 8, 6}}
	case 0x2587:
		rects = []vec{{0, 1, 8, 7}}
	case 0x2588:
		rects = []vec{{0, 0, 8, 8}}
	case 0x2589:
		rects = []vec{{0, 0, 7, 8}}
	case 0x258a:
		rects = []vec{{0, 0, 6, 8}}
	case 0x258b:
		rects = []vec{{0, 0, 5, 8}}
	case 0x258c:
		rects = []vec{{0, 0, 4, 8}}
	case 0x258d:
		rects = []vec{{0, 0, 3, 8}}
	case 0x258e:
		rects = []vec{{0, 0, 2, 8}}
	case 0x258f:
		rects = []vec{{0, 0, 1, 8}}
	case 0x2590:
		rects = []vec{{4, 0, 4, 8}}
	case 0x2594:
		rects = []vec{{0, 0, 8, 1}}
	case 0x2595:
		rects = []vec{{7, 0, 1, 8}}
	case 0x2596:
		rects = []vec{{0, 4, 4, 4}}
	case 0x2597:
		rects = []vec{{4, 4, 4, 4}}
	case 0x2598:
		rects = []vec{{0, 0, 4, 4}}
	case 0x2599:
		rects = []vec{{0, 0, 4, 8}, {0, 4, 8, 4}}
	case 0x259a:
		rects = []vec{{0, 0, 4, 4}, {4, 4, 4, 4}}
	case 0x259b:
		rects = []vec{{0, 0, 4, 8}, {4, 0, 4, 4}}
	case 0x259c:
		rects = []vec{{0, 0, 8, 4}, {4, 0, 4, 8}}
	case 0x259d:
		rects = []vec{{4, 0, 4, 4}}
	case 0x259e:
		rects = []vec{{4, 0, 4, 4}, {0, 4, 4, 4}}
	case 0x259f:
		rects = []vec{{4, 0, 4, 8}, {0, 4, 8, 4}}
	default:
		return
	}
	for _, v := range rects {
		fill(x(v.x), y(v.y), x(v.x+v.w), y(v.y+v.h))
	}
}

// drawXtermShade draws U+2591..U+2593 using CustomGlyphs.ts repeating pixel patterns.
func drawXtermShade(p *ui.Painter, r rune, x0, y0, w, h float32, col style.Color, s float32) {
	var pat [][]uint8
	switch r {
	case 0x2591: // ░ 25%
		pat = [][]uint8{{1, 0, 0, 0}, {0, 0, 0, 0}, {0, 0, 1, 0}, {0, 0, 0, 0}}
	case 0x2592: // ▒ 50%
		pat = [][]uint8{{1, 0}, {0, 0}, {0, 1}, {0, 0}}
	case 0x2593: // ▓ 75%
		pat = [][]uint8{{0, 1}, {1, 1}, {1, 0}, {1, 1}}
	default:
		return
	}
	ph, pw := len(pat), len(pat[0])
	iw, ih := int(w), int(h)
	px := 1 / s
	for dy := range ih {
		row := pat[dy%ph]
		for dx := range iw {
			if row[dx%pw] != 0 {
				p.Fill(ui.Rect{X: (x0 + float32(dx)) / s, Y: (y0 + float32(dy)) / s, W: px, H: px}, col, 0)
			}
		}
	}
}

// drawXtermPowerline draws U+E0B0..U+E0BE matching CustomGlyphs.ts powerlineDefinitions.
func drawXtermPowerline(p *ui.Painter, r rune, c ui.Rect, x0, y0, w, h float32, col style.Color, fontSize, s float32) {
	cssLW := fontSize / 12
	if cssLW <= 0 {
		cssLW = 1
	}
	p.Clip(c, 0, func() {
		mapPt := func(fx, fy, leftPad, rightPad float32) (float32, float32) {
			lp := leftPad * (cssLW / 2) * s
			rp := rightPad * (cssLW / 2) * s
			x := x0 + lp + fx*(w-lp-rp)
			y := y0 + fy*h
			return x / s, y / s
		}
		var path ui.Path
		stroke := false
		switch r {
		case 0xe0b0: // right triangle solid
			x1, y1 := mapPt(0, 0, 0, 2)
			x2, y2 := mapPt(1, 0.5, 0, 2)
			x3, y3 := mapPt(0, 1, 0, 2)
			path.MoveTo(x1, y1).LineTo(x2, y2).LineTo(x3, y3).Close()
		case 0xe0b1: // right triangle line
			stroke = true
			x1, y1 := mapPt(-1, -0.5, 1, 1)
			x2, y2 := mapPt(1, 0.5, 1, 1)
			x3, y3 := mapPt(-1, 1.5, 1, 1)
			path.MoveTo(x1, y1).LineTo(x2, y2).LineTo(x3, y3)
		case 0xe0b2: // left triangle solid
			x1, y1 := mapPt(1, 0, 2, 0)
			x2, y2 := mapPt(0, 0.5, 2, 0)
			x3, y3 := mapPt(1, 1, 2, 0)
			path.MoveTo(x1, y1).LineTo(x2, y2).LineTo(x3, y3).Close()
		case 0xe0b3: // left triangle line
			stroke = true
			x1, y1 := mapPt(2, -0.5, 1, 1)
			x2, y2 := mapPt(0, 0.5, 1, 1)
			x3, y3 := mapPt(2, 1.5, 1, 1)
			path.MoveTo(x1, y1).LineTo(x2, y2).LineTo(x3, y3)
		case 0xe0b4: // right semi-circle solid
			x0p, y0p := mapPt(0, 0, 0, 1)
			x1p, y1p := mapPt(0, 1, 0, 1)
			c1x, c1y := mapPt(0.552, 1, 0, 1)
			c2x, c2y := mapPt(1, 0.776, 0, 1)
			mx, my := mapPt(1, 0.5, 0, 1)
			c3x, c3y := mapPt(1, 0.224, 0, 1)
			c4x, c4y := mapPt(0.552, 0, 0, 1)
			path.MoveTo(x0p, y0p).LineTo(x1p, y1p).CubeTo(c1x, c1y, c2x, c2y, mx, my).CubeTo(c3x, c3y, c4x, c4y, x0p, y0p).Close()
		case 0xe0b5: // right semi-circle line
			stroke = true
			x0p, y0p := mapPt(0.2, 1, 0, 1)
			c1x, c1y := mapPt(0.422, 1, 0, 1)
			c2x, c2y := mapPt(0.8, 0.826, 0, 1)
			mx, my := mapPt(0.78, 0.5, 0, 1)
			c3x, c3y := mapPt(0.8, 0.174, 0, 1)
			c4x, c4y := mapPt(0.422, 0, 0, 1)
			ex, ey := mapPt(0.2, 0, 0, 1)
			path.MoveTo(x0p, y0p).CubeTo(c1x, c1y, c2x, c2y, mx, my).CubeTo(c3x, c3y, c4x, c4y, ex, ey)
		case 0xe0b6: // left semi-circle solid
			x0p, y0p := mapPt(1, 0, 1, 0)
			x1p, y1p := mapPt(1, 1, 1, 0)
			c1x, c1y := mapPt(0.448, 1, 1, 0)
			c2x, c2y := mapPt(0, 0.776, 1, 0)
			mx, my := mapPt(0, 0.5, 1, 0)
			c3x, c3y := mapPt(0, 0.224, 1, 0)
			c4x, c4y := mapPt(0.448, 0, 1, 0)
			path.MoveTo(x0p, y0p).LineTo(x1p, y1p).CubeTo(c1x, c1y, c2x, c2y, mx, my).CubeTo(c3x, c3y, c4x, c4y, x0p, y0p).Close()
		case 0xe0b7: // left semi-circle line
			stroke = true
			x0p, y0p := mapPt(0.8, 1, 1, 0)
			c1x, c1y := mapPt(0.578, 1, 1, 0)
			c2x, c2y := mapPt(0.2, 0.826, 1, 0)
			mx, my := mapPt(0.22, 0.5, 1, 0)
			c3x, c3y := mapPt(0.2, 0.174, 1, 0)
			c4x, c4y := mapPt(0.578, 0, 1, 0)
			ex, ey := mapPt(0.8, 0, 1, 0)
			path.MoveTo(x0p, y0p).CubeTo(c1x, c1y, c2x, c2y, mx, my).CubeTo(c3x, c3y, c4x, c4y, ex, ey)
		case 0xe0b8: // lower left triangle
			x1, y1 := mapPt(-0.5, -0.5, 0, 0)
			x2, y2 := mapPt(1.5, 1.5, 0, 0)
			x3, y3 := mapPt(-0.5, 1.5, 0, 0)
			path.MoveTo(x1, y1).LineTo(x2, y2).LineTo(x3, y3).Close()
		case 0xe0b9: // backslash separator
			stroke = true
			x1, y1 := mapPt(-0.5, -0.5, 1, 1)
			x2, y2 := mapPt(1.5, 1.5, 1, 1)
			path.MoveTo(x1, y1).LineTo(x2, y2)
		case 0xe0ba: // lower right triangle
			x1, y1 := mapPt(1.5, -0.5, 0, 0)
			x2, y2 := mapPt(-0.5, 1.5, 0, 0)
			x3, y3 := mapPt(1.5, 1.5, 0, 0)
			path.MoveTo(x1, y1).LineTo(x2, y2).LineTo(x3, y3).Close()
		case 0xe0bb, 0xe0bd: // forward slash separator
			stroke = true
			x1, y1 := mapPt(1.5, -0.5, 1, 1)
			x2, y2 := mapPt(-0.5, 1.5, 1, 1)
			path.MoveTo(x1, y1).LineTo(x2, y2)
		case 0xe0bc: // upper left triangle
			x1, y1 := mapPt(1.5, -0.5, 0, 0)
			x2, y2 := mapPt(-0.5, 1.5, 0, 0)
			x3, y3 := mapPt(-0.5, -0.5, 0, 0)
			path.MoveTo(x1, y1).LineTo(x2, y2).LineTo(x3, y3).Close()
		case 0xe0be: // upper right triangle
			x1, y1 := mapPt(-0.5, -0.5, 0, 0)
			x2, y2 := mapPt(1.5, 1.5, 0, 0)
			x3, y3 := mapPt(1.5, -0.5, 0, 0)
			path.MoveTo(x1, y1).LineTo(x2, y2).LineTo(x3, y3).Close()
		default:
			return
		}
		if stroke {
			path.Cap(ui.ButtCap).Join(ui.MiterJoin)
			p.StrokePath(&path, cssLW, col)
		} else {
			p.FillPath(&path, col)
		}
	})
}
