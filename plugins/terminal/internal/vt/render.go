package vt

// renderRowSnapshot holds a copied row inside RenderState, reusing slice
// backing memory across updates so steady-state frames allocate nothing.
type renderRowSnapshot struct {
	id        uint64
	dirtyGen  uint64
	dirty     bool
	wrap      bool
	prompt    RowPrompt
	cells     []packedCell
	graphemes map[uint16][]rune
	hasSel    bool
	selStart  int
	selEnd    int
}

// RenderState is a snapshot of what a frame draws of a terminal, copied from
// it by BeginUpdate/Update, with changed rows marked dirty.
type RenderState struct {
	cols, rows int
	dirty      Dirty
	colors     Colors
	cursor     Cursor

	snapRows []renderRowSnapshot
	styles   []Style
	cellBuf  []Cell

	// Iterator state.
	iterIdx int

	// Change detection against the last update of the same terminal.
	lastTerm   *Terminal
	lastGen    uint64
	lastScreen uint8
	lastVP     int
	lastRevVid bool
}

// NewRenderState makes an empty render state.
func NewRenderState() (*RenderState, error) {
	return &RenderState{iterIdx: -1}, nil
}

// Free releases the render state.
func (r *RenderState) Free() {
	*r = RenderState{iterIdx: -1}
}

// BeginUpdate copies the terminal's state, the only step that needs the
// terminal; EndUpdate finishes the update without it.
func (r *RenderState) BeginUpdate(t *Terminal) error {
	s := t.active
	vpTop := s.viewportTop()
	revVid := t.modes.get(modeReverseVideo)

	// Fast path: nothing in the terminal changed since our last update.
	if r.lastTerm == t && r.lastGen == t.renderGen && r.lastScreen == s.rows.screenID &&
		r.lastVP == vpTop && r.lastRevVid == revVid && r.cols == s.cols && r.rows == s.rowsN && !t.fullDirty {
		return nil
	}

	full := r.lastTerm != t || r.cols != s.cols || r.rows != s.rowsN ||
		r.lastScreen != s.rows.screenID || r.lastVP != vpTop || r.lastRevVid != revVid || t.fullDirty

	r.cols = s.cols
	r.rows = s.rowsN
	r.lastTerm = t
	r.lastGen = t.renderGen
	r.lastScreen = s.rows.screenID
	r.lastVP = vpTop
	r.lastRevVid = revVid
	t.fullDirty = false

	// Colors.
	fg, hasFg := t.effectiveFg()
	if !hasFg {
		fg = RGB{255, 255, 255}
	}
	bg, hasBg := t.effectiveBg()
	if !hasBg {
		bg = RGB{0, 0, 0}
	}
	if revVid {
		fg, bg = bg, fg
	}
	curC, hasCurC := t.effectiveCursorColor()
	r.colors.Foreground = fg
	r.colors.Background = bg
	r.colors.Cursor = curC
	r.colors.HasCursor = hasCurC
	for i := range 256 {
		r.colors.Palette[i] = t.effectivePalette(i)
	}

	// Cursor.
	curAbsY := s.activeTop() + s.cursor.y
	curVP := curAbsY - vpTop
	inView := curVP >= 0 && curVP < s.rowsN
	wideTail := false
	if inView && s.cursor.x < s.cols {
		if row := s.rows.at(curAbsY); row.cells[s.cursor.x].wide() == SpacerTail {
			wideTail = true
		}
	}
	cStyle := t.defaultCursorStyle
	cBlink := t.defaultCursorBlink
	if t.cursorStyleOverride {
		cStyle = t.cursorStyle
	}
	if t.cursorBlinkOverride {
		cBlink = t.cursorBlinking
	}
	newCursor := Cursor{
		InView:   inView,
		X:        s.cursor.x,
		Y:        curVP,
		WideTail: wideTail,
		Visible:  t.modes.get(ModeCursorVisible),
		Blinking: cBlink,
		Style:    cStyle,
	}
	cursorChanged := newCursor != r.cursor
	r.cursor = newCursor

	// Copy style table (reusing backing array).
	if cap(r.styles) < len(t.styles.styles) {
		r.styles = make([]Style, len(t.styles.styles))
	} else {
		r.styles = r.styles[:len(t.styles.styles)]
	}
	copy(r.styles, t.styles.styles)

	// Prepare selection bounds in screen-absolute coordinates.
	selValid := false
	var selY0, selX0, selY1, selX1 int
	var selRect bool
	if t.hasSel && t.sel.start.screenID == s.rows.screenID && t.sel.end.screenID == s.rows.screenID {
		y0, ok0 := s.rows.indexOf(t.sel.start.row, t.sel.start.id)
		y1, ok1 := s.rows.indexOf(t.sel.end.row, t.sel.end.id)
		if ok0 && ok1 {
			selValid = true
			selRect = t.sel.rectangle
			x0, x1 := int(t.sel.start.x), int(t.sel.end.x)
			if selRect {
				if y0 > y1 {
					y0, y1 = y1, y0
				}
				if x0 > x1 {
					x0, x1 = x1, x0
				}
			} else if y0 > y1 || (y0 == y1 && x0 > x1) {
				y0, y1 = y1, y0
				x0, x1 = x1, x0
			}
			selY0, selX0, selY1, selX1 = y0, x0, y1, x1
		}
	}

	// Ensure snapshot rows slice has enough slots.
	if cap(r.snapRows) < s.rowsN {
		ns := make([]renderRowSnapshot, s.rowsN)
		copy(ns, r.snapRows)
		r.snapRows = ns
	} else {
		r.snapRows = r.snapRows[:s.rowsN]
	}

	anyDirty := full || cursorChanged
	for y := range s.rowsN {
		absY := vpTop + y
		src := s.rows.at(absY)
		dst := &r.snapRows[y]

		// Compute row selection range.
		var rowHasSel bool
		var rowSelA, rowSelB int
		if selValid && absY >= selY0 && absY <= selY1 {
			rowHasSel = true
			if selRect {
				rowSelA, rowSelB = selX0, selX1
			} else {
				rowSelA = 0
				rowSelB = s.cols - 1
				if absY == selY0 {
					rowSelA = selX0
				}
				if absY == selY1 {
					rowSelB = selX1
				}
			}
			rowSelA = max(0, min(rowSelA, s.cols-1))
			rowSelB = max(0, min(rowSelB, s.cols-1))
		}

		sameRow := !full && dst.id == src.id && dst.dirtyGen == src.dirtyGen &&
			dst.wrap == src.wrap && dst.prompt == src.prompt &&
			dst.hasSel == rowHasSel && (!rowHasSel || (dst.selStart == rowSelA && dst.selEnd == rowSelB)) &&
			len(dst.cells) == s.cols

		if sameRow {
			continue
		}

		dst.id = src.id
		dst.dirtyGen = src.dirtyGen
		dst.dirty = true
		dst.wrap = src.wrap
		dst.prompt = src.prompt
		dst.hasSel = rowHasSel
		dst.selStart = rowSelA
		dst.selEnd = rowSelB
		if cap(dst.cells) < s.cols {
			dst.cells = make([]packedCell, s.cols)
		} else {
			dst.cells = dst.cells[:s.cols]
		}
		copy(dst.cells, src.cells[:s.cols])
		if len(src.graphemes) == 0 {
			if dst.graphemes != nil {
				clear(dst.graphemes)
			}
		} else {
			if dst.graphemes == nil {
				dst.graphemes = make(map[uint16][]rune, len(src.graphemes))
			} else {
				clear(dst.graphemes)
			}
			for k, v := range src.graphemes {
				dst.graphemes[k] = append([]rune(nil), v...)
			}
		}
		anyDirty = true
	}

	if full {
		r.dirty = Full
	} else if anyDirty && r.dirty == Clean {
		r.dirty = Partial
	}
	return nil
}

// EndUpdate finishes the update BeginUpdate started.
func (r *RenderState) EndUpdate() {}

// Update updates the render state from the terminal in one step.
func (r *RenderState) Update(t *Terminal) error {
	if err := r.BeginUpdate(t); err != nil {
		return err
	}
	r.EndUpdate()
	return nil
}

// Clean marks everything drawn.
func (r *RenderState) Clean() {
	r.dirty = Clean
	for i := range r.snapRows {
		r.snapRows[i].dirty = false
	}
}

// Dirty reports how much changed since the last Clean.
func (r *RenderState) Dirty() Dirty { return r.dirty }

// Size returns the size of the viewport in cells.
func (r *RenderState) Size() (cols, rows int) { return r.cols, r.rows }

// Colors returns the colors of the frame.
func (r *RenderState) Colors() Colors { return r.colors }

// Cursor returns the cursor of the frame.
func (r *RenderState) Cursor() Cursor { return r.cursor }

// Rows starts going through the rows of the frame, top to bottom.
func (r *RenderState) Rows() { r.iterIdx = -1 }

// NextRow moves to the next row, and reports whether there is one.
func (r *RenderState) NextRow() bool {
	r.iterIdx++
	return r.iterIdx < len(r.snapRows)
}

func (r *RenderState) curRow() *renderRowSnapshot {
	if r.iterIdx < 0 || r.iterIdx >= len(r.snapRows) {
		return nil
	}
	return &r.snapRows[r.iterIdx]
}

// RowDirty reports whether the row changed since the last Clean.
func (r *RenderState) RowDirty() bool {
	if row := r.curRow(); row != nil {
		return row.dirty
	}
	return false
}

// RowWrapped reports whether the row soft-wraps into the next.
func (r *RenderState) RowWrapped() bool {
	if row := r.curRow(); row != nil {
		return row.wrap
	}
	return false
}

// RowPrompt returns how the row belongs to a shell's prompt.
func (r *RenderState) RowPrompt() RowPrompt {
	if row := r.curRow(); row != nil {
		return row.prompt
	}
	return NoPrompt
}

// RowID returns the identity of the row, which it keeps as it scrolls.
func (r *RenderState) RowID() RowID {
	if row := r.curRow(); row != nil {
		return RowID{bits: [2]uint64{row.id, 0}}
	}
	return RowID{}
}

// RowSelection returns the selected columns of the row, inclusive.
func (r *RenderState) RowSelection() (start, end int, ok bool) {
	if row := r.curRow(); row != nil && row.hasSel {
		return row.selStart, row.selEnd, true
	}
	return 0, 0, false
}

// RowCells returns the cells of the row, valid until the next update.
func (r *RenderState) RowCells() []Cell {
	row := r.curRow()
	if row == nil {
		return nil
	}
	n := len(row.cells)
	if cap(r.cellBuf) < n {
		r.cellBuf = make([]Cell, n)
	} else {
		r.cellBuf = r.cellBuf[:n]
	}
	for i, c := range row.cells {
		r.cellBuf[i] = c.toCell()
	}
	return r.cellBuf
}

// CellStyle returns the style of cell x of the current row.
func (r *RenderState) CellStyle(x int) Style {
	row := r.curRow()
	if row == nil || x < 0 || x >= len(row.cells) {
		return Style{}
	}
	sid := int(row.cells[x].styleID())
	if sid > 0 && sid < len(r.styles) {
		return r.styles[sid]
	}
	return Style{}
}

// CellGraphemes appends the codepoints of cell x of the current row to buf.
func (r *RenderState) CellGraphemes(x int, buf []rune) []rune {
	row := r.curRow()
	if row == nil || x < 0 || x >= len(row.cells) {
		return buf
	}
	if gs := row.graphemes[uint16(x)]; len(gs) > 0 {
		return append(buf, gs...)
	}
	c := row.cells[x]
	if c.tag() <= cellTagGrapheme && c.codepoint() != 0 {
		return append(buf, c.codepoint())
	}
	return buf
}
