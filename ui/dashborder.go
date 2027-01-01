package ui

import (
	"math"

	"github.com/egoist/mygo/internal/scene"
)

// outlineDashes returns the dashes of the border of widths w, in pixels,
// of a rounded box r, as WebKit paints one of CSS's border-style: dashed:
// of a border of one width around corners of one radius, or else nil. The
// path holds until the next one.
//
// The dashes follow the box's outer edge, clockwise from the middle of
// its right side: each is three widths long, and a gap a little longer,
// so that few boxes end on a dash cut short. The outline starts with a
// gap.
func (p *Painter) outlineDashes(r scene.Rect, radii, w [4]float32) *Path {
	b, rad := w[0], min(radii[0], r.W/2, r.H/2)
	if rad <= 0 || radii != [4]float32{radii[0], radii[0], radii[0], radii[0]} || w != [4]float32{b, b, b, b} {
		return nil
	}
	o := boxOutline{r: r, rad: rad, inset: b}
	length, dash := o.length(), 3*b
	if length < 4*dash {
		return nil
	}
	gap := dash + 2*dash*dash/length
	path := &p.e.pathState().border
	path.Reset()
	for at := gap; at < length; at += dash + gap {
		o.dash(path, at, min(at+dash, length), 1/p.scale)
	}
	return path
}

// boxOutline is the outer edge of a box r with corners of radius rad, and
// the inner edge of its border, inset from it, in pixels.
type boxOutline struct {
	r          scene.Rect
	rad, inset float32
}

// outlinePart is a side of an outline, or the corner after it: a line
// from (x, y) toward (dx, dy), or an arc around (x, y) from angle from.
type outlinePart struct {
	corner       bool
	x, y, dx, dy float32
	from, length float32
}

// parts returns the outline clockwise from the middle of its right side.
func (o boxOutline) parts() [9]outlinePart {
	r, q := o.r, o.rad
	x0, y0, x1, y1 := r.X, r.Y, r.X+r.W, r.Y+r.H
	w, h, arc := r.W-2*q, r.H-2*q, q*math.Pi/2
	return [9]outlinePart{
		{x: x1, y: y0 + r.H/2, dy: 1, length: h / 2},
		{corner: true, x: x1 - q, y: y1 - q, from: 0, length: arc},
		{x: x1 - q, y: y1, dx: -1, length: w},
		{corner: true, x: x0 + q, y: y1 - q, from: math.Pi / 2, length: arc},
		{x: x0, y: y1 - q, dy: -1, length: h},
		{corner: true, x: x0 + q, y: y0 + q, from: math.Pi, length: arc},
		{x: x0 + q, y: y0, dx: 1, length: w},
		{corner: true, x: x1 - q, y: y0 + q, from: 3 * math.Pi / 2, length: arc},
		{x: x1, y: y0 + q, dy: 1, length: h / 2},
	}
}

func (o boxOutline) length() float32 {
	return 2*(o.r.W-2*o.rad) + 2*(o.r.H-2*o.rad) + 2*math.Pi*o.rad
}

// dash adds to path, in DIPs of unit pixels each, the band of the border
// between from and to along the outline.
func (o boxOutline) dash(path *Path, from, to, unit float32) {
	var outer, inner [64][2]float32
	n := 0
	point := func(pt outlinePart, d float32) {
		if n == len(outer) {
			return
		}
		if pt.corner {
			sin, cos := math.Sincos(float64(pt.from + d/o.rad))
			in := max(o.rad-o.inset, 0)
			outer[n] = [2]float32{pt.x + o.rad*float32(cos), pt.y + o.rad*float32(sin)}
			inner[n] = [2]float32{pt.x + in*float32(cos), pt.y + in*float32(sin)}
		} else {
			x, y := pt.x+pt.dx*d, pt.y+pt.dy*d
			// Clockwise, the inside is to the right.
			outer[n] = [2]float32{x, y}
			inner[n] = [2]float32{x - pt.dy*o.inset, y + pt.dx*o.inset}
		}
		n++
	}
	start := float32(0)
	for _, pt := range o.parts() {
		a, b := max(from-start, 0), min(to-start, pt.length)
		start += pt.length
		if b <= a {
			continue
		}
		point(pt, a)
		if pt.corner {
			// Chords short enough to lie within a fraction of a pixel.
			steps := min(int((b-a)/o.rad/0.15), 12)
			for i := 1; i <= steps; i++ {
				point(pt, a+(b-a)*float32(i)/float32(steps+1))
			}
		}
		point(pt, b)
	}
	if n < 2 {
		return
	}
	path.MoveTo(outer[0][0]*unit, outer[0][1]*unit)
	for _, q := range outer[1:n] {
		path.LineTo(q[0]*unit, q[1]*unit)
	}
	for i := n - 1; i >= 0; i-- {
		path.LineTo(inner[i][0]*unit, inner[i][1]*unit)
	}
	path.Close()
}
