package ui

import (
	"slices"

	"github.com/egoist/mygo/internal/tablelayout"
	"github.com/egoist/mygo/style"
)

// AutoTable returns a table container that sizes its columns automatically
// from the cells of its AutoTableRow descendants, matching CSS
// table-layout: auto (WebKit's AutoTableLayout).
//
// Rows may sit directly inside the table or inside any nesting of groups
// (Column for thead/tbody, For, Show, Dynamic); a header group with
// style.Position(style.Sticky) and style.Top(0) sticks at the top of an
// enclosing scroll region. Column widths come from every cell's content
// and ordinary style attributes (Width, MinWidth, MaxWidth, Padding,
// NoWrap, BreakAll, ColumnSpan).
func AutoTable() Element {
	el := here().add(kindBox)
	if id := el.node(); id != 0 {
		e := el.c.e
		e.x(id).widget = &autoTable{e: e, id: id}
	}
	return el
}

// AutoTableRow returns a row belonging to the nearest AutoTable above it.
// Its children (groups flattened) are its cells, placed in the table's
// computed columns; a cell with style.ColumnSpan spans that many columns
// (negative spans to the end of the table).
//
// The row's height is its tallest cell's, with cells aligned to the
// vertical middle by default; style.Align on the row and style.AlignSelf
// on a cell choose Start, Center, End, Baseline or Stretch. Backgrounds
// and borders on the row cover its full width and height.
func AutoTableRow() Element {
	el := here().add(kindBox)
	if id := el.node(); id != 0 {
		e := el.c.e
		e.x(id).widget = &autoTableRow{e: e, id: id}
	}
	return el
}

type autoTable struct {
	e        *engine
	id       nodeID
	scratch  tablelayout.Scratch
	rows     []*autoTableRow
	cells    []tablelayout.Cell
	colAt    []float32
	colW     []float32
	tableW   float32
	minW     float32
	maxW     float32
	numCols  int
	spacing  float32
	hasLaid  bool
	pass     uint32
	solvedCW float32
	ipass    uint32
}

type autoTableRow struct {
	e     *engine
	id    nodeID
	t     *autoTable
	tID   nodeID
	tGen  uint32
	cells []tablelayout.Cell
	kids  []nodeID
	valid bool
	// Scratch per-cell heights and baselines for layoutBox.
	ch []float32
	cb []float32
}

// collectRows gathers all live AutoTableRow descendants of t.id in tree order,
// skipping hidden/exiting subtrees and stopping at nested AutoTable containers.
func (t *autoTable) collectRows() {
	e := t.e
	t.rows = t.rows[:0]
	var walk func(p nodeID)
	walk = func(p nodeID) {
		for c := e.nodes[p].first; c != 0; c = e.nodes[c].next {
			cn := &e.nodes[c]
			if cn.flags&flagHidden != 0 || (cn.kind != kindGroup && cn.flags&(flagExiting|flagCollapsing) == flagExiting) {
				continue
			}
			if x := e.ext[c]; x != nil && x.widget != nil {
				switch w := x.widget.(type) {
				case *autoTable:
					continue
				case *autoTableRow:
					w.t = t
					w.tID = t.id
					w.tGen = e.nodes[t.id].gen
					t.rows = append(t.rows, w)
					continue
				}
			}
			if cn.first != 0 {
				walk(c)
			}
		}
	}
	walk(t.id)
}

// gatherCells updates dirty rows and assembles the flat tablelayout.Cell slice.
func (t *autoTable) gatherCells() int {
	e := t.e
	t.collectRows()
	t.cells = t.cells[:0]
	numCols := 0
	for _, r := range t.rows {
		rn := &e.nodes[r.id]
		if !r.valid || rn.dirty&(dirtyLayout|dirtyLayout<<16) != 0 {
			r.syncCells()
		}
		for _, c := range r.cells {
			if c.ColSpan > 0 {
				if end := c.Col + c.ColSpan; end > numCols {
					numCols = end
				}
			} else if c.Col+1 > numCols {
				numCols = c.Col + 1
			}
		}
	}
	for _, r := range t.rows {
		for _, c := range r.cells {
			if c.ColSpan < 0 {
				c.ColSpan = max(numCols-c.Col, 1)
			}
			t.cells = append(t.cells, c)
		}
	}
	t.numCols = numCols
	return numCols
}

func (t *autoTable) tableSpec(cw float32) tablelayout.Spec {
	e := t.e
	s := e.style(t.id)
	gx, _ := s.gaps()
	t.spacing = gx
	l, _, r, _ := s.edges()
	padX := l + r
	var minW float32
	if v, ok := s.MinWidth.Resolve(cw); ok {
		minW = max(v-padX, 0)
	}
	spec := tablelayout.Spec{
		NumCols:       t.numCols,
		TableMinWidth: minW,
		BorderSpacing: gx,
	}
	if cw < inf {
		spec.ContainerW = cw
		spec.TableWidth = tablelayout.FixedLength(cw)
	} else {
		spec.ContainerW = tablelayout.Unbounded
		if v, ok := s.Width.Resolve(inf); ok {
			spec.TableWidth = tablelayout.FixedLength(max(v-padX, 0))
		}
	}
	return spec
}

func (t *autoTable) measureBoxWidths() (most, least float32) {
	if t.ipass == t.e.pass && t.e.pass != 0 {
		return t.maxW, t.minW
	}
	numCols := t.gatherCells()
	if numCols == 0 {
		t.minW, t.maxW, t.ipass = 0, 0, t.e.pass
		return 0, 0
	}
	spec := t.tableSpec(inf)
	spec.TableWidth = tablelayout.Length{Kind: tablelayout.Auto}
	spec.ContainerW = tablelayout.Unbounded
	minW, maxW := tablelayout.IntrinsicWidths(spec, t.cells, &t.scratch)
	t.minW, t.maxW, t.ipass = minW, maxW, t.e.pass
	return maxW, minW
}

func (t *autoTable) prepareBox(cw float32) float32 {
	e := t.e
	if t.pass == e.pass && t.solvedCW == cw && e.pass != 0 {
		return t.tableW
	}
	numCols := t.gatherCells()
	if numCols == 0 {
		t.colAt = t.colAt[:0]
		t.colW = t.colW[:0]
		t.tableW = 0
		t.pass = e.pass
		t.solvedCW = cw
		return 0
	}
	spec := t.tableSpec(cw)
	res := tablelayout.Layout(spec, t.cells, &t.scratch)
	changed := !slices.Equal(t.colW, res.ColW)
	t.colAt = append(t.colAt[:0], res.ColAt...)
	t.colW = append(t.colW[:0], res.ColW...)
	t.tableW = res.TableW
	t.minW = res.MinW
	t.maxW = res.MaxW
	t.pass = e.pass
	t.solvedCW = cw

	if changed && t.hasLaid {
		t.invalidateRows()
	}
	t.hasLaid = true
	return t.tableW
}

// invalidateRows marks laid-out rows dirty up to (but not including) t.id
// when computed column widths change, so all rows re-arrange in the same frame.
func (t *autoTable) invalidateRows() {
	e := t.e
	for _, r := range t.rows {
		rn := &e.nodes[r.id]
		if !rn.laid {
			continue
		}
		rn.dirty |= dirtyLayout
		rn.hpass, rn.hConst = 0, false
		if e.altHeight != nil {
			delete(e.altHeight, r.id)
		}
		for p := rn.parent; p != 0 && p != t.id; p = e.nodes[p].parent {
			pn := &e.nodes[p]
			if pn.dirty&(dirtyLayout<<16) != 0 && pn.dirtyKid == dirtyKidMany && pn.hpass == 0 {
				break
			}
			pn.dirty |= dirtyLayout << 16
			if pn.dirtyKid == dirtyKidSome {
				e.dropDirtyKids(p)
			}
			pn.dirtyKid = dirtyKidMany
			pn.hpass, pn.hConst = 0, false
			if e.altHeight != nil {
				delete(e.altHeight, p)
			}
		}
	}
}

// owner returns the nearest AutoTable above r, caching the lookup by node generation.
func (r *autoTableRow) owner() *autoTable {
	e := r.e
	if r.t != nil && int(r.tID) < len(e.nodes) && e.nodes[r.tID].gen == r.tGen && e.nodes[r.tID].flags&flagRemoved == 0 {
		return r.t
	}
	r.t, r.tID, r.tGen = nil, 0, 0
	for p := e.nodes[r.id].parent; p != 0; p = e.nodes[p].parent {
		if x := e.ext[p]; x != nil {
			if t, ok := x.widget.(*autoTable); ok {
				r.t, r.tID, r.tGen = t, p, e.nodes[p].gen
				return t
			}
		}
	}
	return nil
}

// syncCells measures each in-flow child cell of r and caches its tablelayout.Cell.
func (r *autoTableRow) syncCells() {
	e := r.e
	r.cells = r.cells[:0]
	r.kids = r.kids[:0]
	col := 0
	for c := e.firstKid(r.id); c != 0; c = e.nextKid(c, r.id) {
		cs := e.style(c)
		if cs.outOfFlow() {
			continue
		}
		sp := int(cs.ColumnSpan)
		if sp == 0 {
			sp = 1
		}
		most, least := e.contentWidths(c)
		// Text that does not wrap has one width in CSS, cut by an ellipsis
		// or not: only the cell's own bounds take less.
		if ts := e.textStyleOf(c); ts.noWrap || ts.single {
			least = most
		}
		most = e.clampWFor(c, cs, most, inf)
		least = e.clampWFor(c, cs, least, inf)
		if most < least {
			most = least
		}
		var w tablelayout.Length
		if p, ok := cs.Width.Percent(); ok {
			w = tablelayout.PercentLength(p)
		} else if v, ok := cs.Width.Resolve(inf); ok {
			w = tablelayout.FixedLength(v)
		}
		empty := most == 0 && least == 0 && w.Kind == tablelayout.Auto
		r.kids = append(r.kids, c)
		r.cells = append(r.cells, tablelayout.Cell{
			Col:     col,
			ColSpan: sp,
			Width:   w,
			MinW:    least,
			MaxW:    most,
			Empty:   empty,
		})
		if sp > 0 {
			col += sp
		} else {
			col++
		}
	}
	r.valid = true
}

func (r *autoTableRow) cellSpanWidth(t *autoTable, col, sp int) (x, w float32) {
	n := len(t.colW)
	if col < 0 || col >= n {
		return 0, 0
	}
	if sp < 0 {
		sp = n - col
	} else if sp == 0 {
		sp = 1
	}
	end := min(col+sp, n)
	x = t.colAt[col]
	for i := col; i < end; i++ {
		w += t.colW[i]
	}
	if end-col > 1 {
		w += t.spacing * float32(end-col-1)
	}
	return x, w
}

func (r *autoTableRow) measureBoxWidths() (most, least float32) {
	if t := r.owner(); t != nil {
		return t.measureBoxWidths()
	}
	r.syncCells()
	for _, c := range r.cells {
		most += c.MaxW
		least += c.MinW
	}
	return most, least
}

func (r *autoTableRow) measureBoxHeight(cw float32) float32 {
	e := r.e
	t := r.owner()
	if t == nil {
		return 0
	}
	if t.pass != e.pass || (cw < inf && len(t.colW) == 0) {
		t.prepareBox(cw)
	}
	if !r.valid || e.nodes[r.id].dirty&(dirtyLayout|dirtyLayout<<16) != 0 {
		r.syncCells()
	}
	rs := e.style(r.id)
	rowAlign := rs.Align
	if rowAlign == 0 {
		rowAlign = style.Center
	}
	var maxH, maxAbove, maxBelow float32
	hasBase := false
	for i, c := range r.kids {
		cell := r.cells[i]
		_, w := r.cellSpanWidth(t, cell.Col, cell.ColSpan)
		ch := e.heightAt(c, w, inf)
		cs := e.style(c)
		ca := cs.AlignSelf
		if ca == 0 {
			ca = rowAlign
		}
		if ca == style.Baseline {
			hasBase = true
			b := e.cellBaselineAt(c, w, ch)
			maxAbove = max(maxAbove, b)
			maxBelow = max(maxBelow, ch-b)
		} else {
			maxH = max(maxH, ch)
		}
	}
	if hasBase {
		maxH = max(maxH, maxAbove+maxBelow)
	}
	return maxH
}

func (e *engine) cellBaselineAt(c nodeID, w, h float32) float32 {
	n := &e.nodes[c]
	if n.kind == kindText {
		s := e.style(c)
		l, t, r, _ := s.edges()
		tl := e.shape(c, max(w-l-r, 0))
		if tl != nil && len(tl.Lines) > 0 {
			return t + tl.Lines[0].Baseline
		}
		return h
	}
	if n.laid && n.w == w && n.h == h {
		if b, ok := e.baselineOf(c); ok {
			return b
		}
	}
	return h
}

func (r *autoTableRow) layoutBox(iw, ih, l, t float32) (extentW, extentH float32) {
	e := r.e
	// Walk through kindGroups to clear their dirty bits on commit.
	for c := e.firstKidCommit(r.id); c != 0; c = e.nextKidCommit(c, r.id) {
	}
	tbl := r.owner()
	if tbl == nil {
		return 0, 0
	}
	if tbl.pass != e.pass || len(tbl.colW) == 0 {
		tbl.prepareBox(iw)
	}
	if !r.valid {
		r.syncCells()
	}
	n := len(r.kids)
	if n == 0 {
		return tbl.tableW, 0
	}
	rs := e.style(r.id)
	rowAlign := rs.Align
	if rowAlign == 0 {
		rowAlign = style.Center
	}
	rtl := e.dirs != 0 && e.rtlAt(r.id)

	r.ch = slices.Grow(r.ch[:0], n)[:n]
	r.cb = slices.Grow(r.cb[:0], n)[:n]

	var maxH, maxAbove, maxBelow float32
	hasBase := false
	for i, c := range r.kids {
		cell := r.cells[i]
		_, w := r.cellSpanWidth(tbl, cell.Col, cell.ColSpan)
		ch := e.heightAt(c, w, inf)
		r.ch[i] = ch
		cs := e.style(c)
		ca := cs.AlignSelf
		if ca == 0 {
			ca = rowAlign
		}
		if ca == style.Baseline {
			hasBase = true
			// Arrange first so baselineOf can read laid-out descendants.
			e.arrange(c, w, ch)
			b, ok := e.baselineOf(c)
			if !ok {
				b = ch
			}
			r.cb[i] = b
			maxAbove = max(maxAbove, b)
			maxBelow = max(maxBelow, ch-b)
		} else {
			maxH = max(maxH, ch)
		}
	}
	if hasBase {
		maxH = max(maxH, maxAbove+maxBelow)
	}
	rowH := maxH
	if ih < inf && ih > rowH {
		rowH = ih
	}

	rowW := max(tbl.tableW, iw)
	for i, c := range r.kids {
		cell := r.cells[i]
		cx, cw := r.cellSpanWidth(tbl, cell.Col, cell.ColSpan)
		if rtl {
			cx = rowW - cx - cw
		}
		cs := e.style(c)
		ca := cs.AlignSelf
		if ca == 0 {
			ca = rowAlign
		}
		ch := r.ch[i]
		var cy float32
		switch ca {
		case style.Start:
			cy = 0
		case style.End:
			cy = max(rowH-ch, 0)
		case style.Stretch:
			cy = 0
			ch = rowH
		case style.Baseline:
			cy = maxAbove - r.cb[i]
		default: // style.Center (HTML td/th default: vertical-align: middle)
			cy = max((rowH-ch)/2, 0)
		}
		e.place(c, l+cx, t+cy)
		e.arrange(c, cw, ch)
	}
	return tbl.tableW, rowH
}
