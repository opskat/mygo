package vt

import (
	"math"
	"strings"
)

// SetSelection selects s, or nothing when s is nil.
func (t *Terminal) SetSelection(s *Selection) {
	if s == nil {
		if t.hasSel {
			t.hasSel = false
			t.touch()
		}
		return
	}
	t.sel = *s
	t.hasSel = true
	t.touch()
}

// Selection returns the selection's anchor and moving end.
func (t *Terminal) Selection() (Selection, bool) {
	if !t.hasSel {
		return Selection{}, false
	}
	s := t.active
	if t.sel.start.screenID != s.rows.screenID || t.sel.end.screenID != s.rows.screenID {
		return Selection{}, false
	}
	if _, ok := s.rows.indexOf(t.sel.start.row, t.sel.start.id); !ok {
		return Selection{}, false
	}
	if _, ok := s.rows.indexOf(t.sel.end.row, t.sel.end.id); !ok {
		return Selection{}, false
	}
	return t.sel, true
}

// ExtendSelection moves the selection's logical end to ref, keeping its
// original anchor even for a reversed selection.
func (t *Terminal) ExtendSelection(ref GridRef) bool {
	s, ok := t.Selection()
	if !ok {
		return false
	}
	s.end = ref
	s.rectangle = false
	t.SetSelection(&s)
	return true
}

// SelectAll returns a selection of everything, scrollback included.
func (t *Terminal) SelectAll() (Selection, bool) {
	s := t.active
	if s.rows.len() == 0 || s.cols == 0 {
		return Selection{}, false
	}
	first := s.rows.at(0)
	last := s.rows.at(s.rows.len() - 1)
	return Selection{
		start: GridRef{row: first, id: first.id, x: 0, screenID: s.rows.screenID},
		end:   GridRef{row: last, id: last.id, x: uint16(s.cols - 1), screenID: s.rows.screenID},
	}, true
}

// Geometry is the grid in pixels, for drags.
type Geometry struct {
	Columns, CellWidth, PadLeft, Height int
}

// Gesture turns presses and drags of the pointer into selections as Ghostty
// does: click-drag selects cells, double-click selects words, triple-click
// selects lines, and dragging past top/bottom requests autoscroll.
type Gesture struct {
	repeatInterval uint64
	repeatDistance float64

	active       bool
	dragged      bool
	clicks       int
	lastTime     uint64
	lastX, lastY float64
	pressX       float64
	anchor       GridRef
	wordStart    GridRef
	wordEnd      GridRef
	autoscroll   int
}

// NewGesture makes a gesture: repeated clicks count within interval
// nanoseconds of each other and distance pixels.
func NewGesture(interval uint64, distance float64) (*Gesture, error) {
	return &Gesture{
		repeatInterval: interval,
		repeatDistance: distance,
	}, nil
}

// Free frees the gesture.
func (g *Gesture) Free(t *Terminal) {
	*g = Gesture{}
}

// Reset forgets the gesture's clicks.
func (g *Gesture) Reset(t *Terminal) {
	g.active = false
	g.dragged = false
	g.clicks = 0
	g.lastTime = 0
	g.autoscroll = 0
}

// Press presses the pointer on cell ref at x, y pixels, at monotonic time ns.
func (g *Gesture) Press(t *Terminal, ref GridRef, x, y float64, ns uint64) (Selection, bool) {
	dist := math.Hypot(x-g.lastX, y-g.lastY)
	if g.clicks > 0 && ns >= g.lastTime && (ns-g.lastTime) <= g.repeatInterval && dist <= g.repeatDistance {
		g.clicks++
		if g.clicks > 3 {
			g.clicks = 1
		}
	} else {
		g.clicks = 1
	}
	g.lastTime = ns
	g.lastX, g.lastY = x, y
	g.pressX = x
	g.active = true
	g.dragged = false
	g.anchor = ref
	g.autoscroll = 0

	switch g.clicks {
	case 2:
		sel, ok := selectWord(t, ref)
		if ok {
			g.wordStart, g.wordEnd = sel.start, sel.end
		}
		return sel, ok
	case 3:
		sel, ok := selectLine(t, ref)
		if ok {
			g.wordStart, g.wordEnd = sel.start, sel.end
		}
		return sel, ok
	}
	return Selection{}, false
}

// Drag moves the pressed pointer to cell ref at x, y pixels.
func (g *Gesture) Drag(t *Terminal, ref GridRef, x, y float64, geo Geometry, rect bool) (Selection, bool) {
	if !g.active {
		return Selection{}, false
	}
	g.updateAutoscroll(y, geo)

	if !g.dragged && ref == g.anchor && g.clicks == 1 {
		return Selection{}, false
	}
	g.dragged = true

	if rect {
		return Selection{start: g.anchor, end: ref, rectangle: true}, true
	}

	switch g.clicks {
	case 2:
		cur, ok := selectWord(t, ref)
		if !ok {
			return Selection{start: g.anchor, end: ref}, true
		}
		return mergeSelection(t, g.wordStart, g.wordEnd, cur.start, cur.end), true
	case 3:
		cur, ok := selectLine(t, ref)
		if !ok {
			return Selection{start: g.anchor, end: ref}, true
		}
		return mergeSelection(t, g.wordStart, g.wordEnd, cur.start, cur.end), true
	}
	return g.cellDragSelection(t, ref, x, geo), true
}

// cellDragSelection applies half-cell midpoint rounding matching Ghostty's
// SelectionGesture: dragging into the left half (<= midpoint) of the right-hand
// endpoint cell stops at the preceding cell; starting in the right half (>
// midpoint) of the left-hand endpoint cell starts at the next cell.
func (g *Gesture) cellDragSelection(t *Terminal, ref GridRef, x float64, geo Geometry) Selection {
	start, end := g.anchor, ref
	cw := float64(max(geo.CellWidth, 1))
	pad := float64(max(geo.PadLeft, 0))
	half := cw / 2

	inCell := func(px float64, col uint16) float64 {
		return px - pad - float64(col)*cw
	}

	cmp := compareRef(t, start, end)
	if cmp == 0 {
		return Selection{start: start, end: end}
	}

	// Work on ordered (left, right) while preserving anchor/moving direction.
	reversed := cmp > 0
	left, right := start, end
	leftX, rightX := g.pressX, x
	if reversed {
		left, right = end, start
		leftX, rightX = x, g.pressX
	}

	// If left endpoint is in the right half (> midpoint) of its cell, advance by 1.
	if inCell(leftX, left.x) > half {
		if next, ok := stepRef(t, left, +1); ok && compareRef(t, next, right) <= 0 {
			left = next
		}
	}
	// If right endpoint is in the left half (<= midpoint) of its cell, step back by 1.
	if inCell(rightX, right.x) <= half {
		if prev, ok := stepRef(t, right, -1); ok && compareRef(t, left, prev) <= 0 {
			right = prev
		}
	}

	if reversed {
		return Selection{start: right, end: left}
	}
	return Selection{start: left, end: right}
}

func stepRef(t *Terminal, ref GridRef, delta int) (GridRef, bool) {
	s := t.active
	y, ok := s.rows.indexOf(ref.row, ref.id)
	if !ok {
		return GridRef{}, false
	}
	x := int(ref.x) + delta
	if x < 0 {
		if y == 0 {
			return GridRef{}, false
		}
		y--
		x = s.cols - 1
	} else if x >= s.cols {
		if y+1 >= s.rows.len() {
			return GridRef{}, false
		}
		y++
		x = 0
	}
	r := s.rows.at(y)
	return GridRef{row: r, id: r.id, x: uint16(x), screenID: s.rows.screenID}, true
}

// Tick scrolls the viewport one row for a drag past an edge and extends the selection.
func (g *Gesture) Tick(t *Terminal, col, row int, x, y float64, geo Geometry, rect bool) (Selection, bool) {
	if !g.active {
		return Selection{}, false
	}
	g.updateAutoscroll(y, geo)
	if g.autoscroll == 0 {
		return Selection{}, false
	}
	t.ScrollBy(g.autoscroll)
	c := max(0, min(col, t.cols-1))
	r := 0
	if g.autoscroll > 0 {
		r = t.rows - 1
	}
	ref, ok := t.CellAt(c, r)
	if !ok {
		return Selection{}, false
	}
	g.dragged = true
	if rect {
		return Selection{start: g.anchor, end: ref, rectangle: true}, true
	}
	return Selection{start: g.anchor, end: ref}, true
}

// Release releases the pointer over cell ref, or outside the grid when nil.
func (g *Gesture) Release(t *Terminal, ref *GridRef) {
	g.active = false
	g.autoscroll = 0
}

// Dragged reports whether the pointer moved to another cell since it was pressed.
func (g *Gesture) Dragged(t *Terminal) bool { return g.dragged }

// Autoscroll reports whether a drag past an edge asks to scroll up (-1) or down (1).
func (g *Gesture) Autoscroll(t *Terminal) int { return g.autoscroll }

func (g *Gesture) updateAutoscroll(y float64, geo Geometry) {
	if y < 0 {
		g.autoscroll = -1
	} else if y >= float64(geo.Height) {
		g.autoscroll = 1
	} else {
		g.autoscroll = 0
	}
}

func compareRef(t *Terminal, a, b GridRef) int {
	ya, oka := t.active.rows.indexOf(a.row, a.id)
	yb, okb := t.active.rows.indexOf(b.row, b.id)
	if !oka || !okb {
		return 0
	}
	if ya != yb {
		if ya < yb {
			return -1
		}
		return 1
	}
	if a.x < b.x {
		return -1
	}
	if a.x > b.x {
		return 1
	}
	return 0
}

func mergeSelection(t *Terminal, a0, a1, b0, b1 GridRef) Selection {
	if compareRef(t, b0, a0) < 0 {
		return Selection{start: a1, end: b0}
	}
	return Selection{start: a0, end: b1}
}

// Ghostty's default word boundary delimiters.
const wordDelimiters = " \t'\"│`|:,()[]{}<>=$"

func isWordBoundary(cp rune) bool {
	if cp == 0 || cp == ' ' || cp == '\t' {
		return true
	}
	return strings.ContainsRune(wordDelimiters, cp)
}

func cellRune(r *gridRow, x int) rune {
	c := r.cells[x]
	if c.wide() == SpacerTail && x > 0 {
		c = r.cells[x-1]
	}
	if c.tag() <= cellTagGrapheme {
		return c.codepoint()
	}
	return 0
}

func selectWord(t *Terminal, ref GridRef) (Selection, bool) {
	s := t.active
	idx, ok := s.rows.indexOf(ref.row, ref.id)
	if !ok {
		return Selection{}, false
	}
	r := ref.row
	x := int(ref.x)
	if x >= s.cols {
		x = s.cols - 1
	}
	if r.cells[x].wide() == SpacerTail && x > 0 {
		x--
	}
	cp := cellRune(r, x)
	if cp == 0 || cp == ' ' {
		// Select contiguous spaces on this row.
		x0, x1 := x, x
		for x0 > 0 && (cellRune(r, x0-1) == 0 || cellRune(r, x0-1) == ' ') {
			x0--
		}
		for x1+1 < s.cols && (cellRune(r, x1+1) == 0 || cellRune(r, x1+1) == ' ') {
			x1++
		}
		return Selection{
			start: GridRef{row: r, id: r.id, x: uint16(x0), screenID: s.rows.screenID},
			end:   GridRef{row: r, id: r.id, x: uint16(x1), screenID: s.rows.screenID},
		}, true
	}
	if isWordBoundary(cp) {
		endX := x
		if r.cells[x].wide() == WideChar && x+1 < s.cols {
			endX = x + 1
		}
		return Selection{
			start: GridRef{row: r, id: r.id, x: uint16(x), screenID: s.rows.screenID},
			end:   GridRef{row: r, id: r.id, x: uint16(endX), screenID: s.rows.screenID},
		}, true
	}

	// Expand left across soft wraps.
	y0, x0 := idx, x
	for {
		if x0 > 0 {
			nx := x0 - 1
			if s.rows.at(y0).cells[nx].wide() == SpacerTail && nx > 0 {
				nx--
			}
			if !isWordBoundary(cellRune(s.rows.at(y0), nx)) {
				x0 = nx
				continue
			}
		} else if y0 > 0 && s.rows.at(y0-1).wrap {
			prev := s.rows.at(y0 - 1)
			nx := s.cols - 1
			if prev.cells[nx].wide() == SpacerHead && nx > 0 {
				nx--
			}
			if prev.cells[nx].wide() == SpacerTail && nx > 0 {
				nx--
			}
			if !isWordBoundary(cellRune(prev, nx)) {
				y0--
				x0 = nx
				continue
			}
		}
		break
	}

	// Expand right across soft wraps.
	y1, x1 := idx, x
	for {
		cur := s.rows.at(y1)
		step := 1
		if cur.cells[x1].wide() == WideChar {
			step = 2
		}
		if x1+step < s.cols {
			nx := x1 + step
			if cur.cells[nx].wide() == SpacerHead && cur.wrap && y1+1 < s.rows.len() {
				if !isWordBoundary(cellRune(s.rows.at(y1+1), 0)) {
					y1++
					x1 = 0
					continue
				}
			} else if !isWordBoundary(cellRune(cur, nx)) {
				x1 = nx
				continue
			}
		} else if cur.wrap && y1+1 < s.rows.len() {
			if !isWordBoundary(cellRune(s.rows.at(y1+1), 0)) {
				y1++
				x1 = 0
				continue
			}
		}
		if cur.cells[x1].wide() == WideChar && x1+1 < s.cols {
			x1++
		}
		break
	}

	r0 := s.rows.at(y0)
	r1 := s.rows.at(y1)
	return Selection{
		start: GridRef{row: r0, id: r0.id, x: uint16(x0), screenID: s.rows.screenID},
		end:   GridRef{row: r1, id: r1.id, x: uint16(x1), screenID: s.rows.screenID},
	}, true
}

func selectLine(t *Terminal, ref GridRef) (Selection, bool) {
	s := t.active
	idx, ok := s.rows.indexOf(ref.row, ref.id)
	if !ok {
		return Selection{}, false
	}
	y0, y1 := idx, idx
	for y0 > 0 && s.rows.at(y0-1).wrap {
		y0--
	}
	for y1+1 < s.rows.len() && s.rows.at(y1).wrap {
		y1++
	}
	r0 := s.rows.at(y0)
	r1 := s.rows.at(y1)
	return Selection{
		start: GridRef{row: r0, id: r0.id, x: 0, screenID: s.rows.screenID},
		end:   GridRef{row: r1, id: r1.id, x: uint16(s.cols - 1), screenID: s.rows.screenID},
	}, true
}
