package vt

// resize resizes screen s to newCols × newRows, reflowing soft-wrapped lines
// on the main screen when autowrap is enabled.
func (s *screen) resize(t *Terminal, newCols, newRows int, isAlt bool) {
	if newCols == s.cols && newRows == s.rowsN {
		return
	}
	dirty := t.nextDirty()

	// Prompt redraw on resize (OSC 133;A;redraw=1): clear the active prompt
	// lines on the main screen before reflow so the shell redraws cleanly.
	if !isAlt && t.inPrompt && s.promptRedraw {
		s.clearPromptForRedraw(dirty)
	}

	if isAlt || !t.modes.get(ModeAutowrap) {
		s.resizeNoReflow(t, newCols, newRows, isAlt, dirty)
		return
	}
	s.resizeReflow(t, newCols, newRows, dirty)
}

// clearPromptForRedraw erases the active prompt (from its PromptStart row to
// the cursor/end of prompt) while keeping cursor.y in place so the shell's
// relative cursor-up redraw lands on the prompt's first line.
func (s *screen) clearPromptForRedraw(dirty uint64) {
	top := s.activeTop()
	curAbs := top + s.cursor.y
	startAbs := curAbs
	for startAbs > 0 && s.rows.at(startAbs).prompt == PromptContinuation {
		startAbs--
	}
	if s.rows.at(startAbs).prompt != PromptStart {
		return
	}
	endAbs := curAbs
	for endAbs+1 < s.rows.len() && s.rows.at(endAbs+1).prompt == PromptContinuation {
		endAbs++
	}
	for i := startAbs; i <= endAbs; i++ {
		r := s.rows.at(i)
		r.clearAll(0, s.cols, dirty)
		r.prompt = NoPrompt
	}
	s.pendingWrap = false
}

// resizeNoReflow resizes without reflowing wrapped lines (alt screen, or
// main screen with autowrap disabled). Preserves patch 0001: if shrinking
// columns splits a wide character, clear its orphaned head too.
func (s *screen) resizeNoReflow(t *Terminal, newCols, newRows int, isAlt bool, dirty uint64) {
	oldCols := s.cols
	oldRows := s.rowsN

	// Adjust row count first (matching Ghostty's resize order).
	if newRows > oldRows {
		grow := newRows - oldRows
		if isAlt || !t.resizePullBack || s.activeTop() == 0 || s.cursor.y < oldRows-1 {
			for range grow {
				s.rows.pushBack(s.rows.allocRow(oldCols, 0, dirty))
			}
		} else {
			pull := min(grow, s.activeTop())
			s.cursor.y += pull
			s.saved.y = min(s.saved.y+pull, newRows-1)
			rem := grow - pull
			for range rem {
				s.rows.pushBack(s.rows.allocRow(oldCols, 0, dirty))
			}
		}
	} else if newRows < oldRows {
		shrink := oldRows - newRows
		// Pop trailing rows without text below cursor first (on both main and alt screens).
		for shrink > 0 && s.rows.len() > newRows {
			lastY := s.rowsN - 1
			if lastY > s.cursor.y && rowHasNoTextPrefix(s.activeRow(lastY), min(newCols, oldCols)) {
				s.rows.recycle(s.rows.popBack())
				s.rowsN--
				shrink--
			} else {
				break
			}
		}
		if shrink > 0 {
			if isAlt {
				for range shrink {
					if s.rows.len() > newRows {
						s.rows.recycle(s.rows.popFront())
					}
				}
			}
			if s.cursor.y < shrink {
				s.cursor.x = 0
				s.cursor.y = 0
				if s.pendingWrap && newCols > 1 {
					s.cursor.x = 1
					s.pendingWrap = false
				}
			} else {
				s.cursor.y -= shrink
			}
			if s.saved.y < shrink {
				s.saved.x = 0
				s.saved.y = 0
				if s.saved.pendingWrap && newCols > 1 {
					s.saved.x = 1
					s.saved.pendingWrap = false
				}
			} else {
				s.saved.y -= shrink
			}
		}
	}

	// Adjust column count of every existing row.
	if newCols != oldCols {
		for i := range s.rows.len() {
			r := s.rows.at(i)
			if newCols < oldCols {
				// Patch 0001: clear orphaned wide char head at newCols-1.
				if newCols > 0 && r.cells[newCols-1].wide() == WideChar {
					r.setCell(newCols-1, 0, 0, dirty)
				}
				r.clearRange(newCols, oldCols, 0, dirty)
				r.cells = r.cells[:newCols]
			} else {
				r.clearWrap()
				r.wrapCont = false
				nc := make([]packedCell, newCols)
				copy(nc, r.cells)
				r.cells = nc
			}
			r.dirtyGen = dirty
		}
		if newCols > oldCols && s.pendingWrap {
			s.cursor.x++
			s.pendingWrap = false
		}
		if newCols > oldCols && s.saved.pendingWrap {
			s.saved.x++
			s.saved.pendingWrap = false
		}
	}

	s.cols = newCols
	s.rowsN = newRows
	if s.cursor.x >= newCols {
		s.cursor.x = newCols - 1
	}
	if s.cursor.y >= newRows {
		s.cursor.y = newRows - 1
	}
	if s.saved.x >= newCols {
		s.saved.x = newCols - 1
	}
	if s.saved.y >= newRows {
		s.saved.y = newRows - 1
	}
	if newCols != oldCols {
		s.pendingWrap = false
	}
	s.resetMargins(newCols, newRows)
	s.resetTabstops(newCols)
	s.rows.recomputeScrollBytes(s.rowsN)
	s.rows.pruneScrollback(s.rowsN)
	if s.viewportFollow {
		s.viewportOffset = s.activeTop()
	} else if s.viewportOffset > s.activeTop() {
		s.viewportOffset = s.activeTop()
		s.viewportFollow = true
	}
	t.fullDirty = true
}

func rowHasNoTextPrefix(r *gridRow, n int) bool {
	if n > len(r.cells) {
		n = len(r.cells)
	}
	for i := range n {
		c := r.cells[i]
		if c.hasContent() || c.wide() != Narrow {
			return false
		}
	}
	return true
}

func rowIsEmpty(r *gridRow) bool {
	for _, c := range r.cells {
		if !c.isEmpty() {
			return false
		}
	}
	return true
}

func rowHasNoText(r *gridRow) bool {
	for _, c := range r.cells {
		if c.hasContent() || c.wide() != Narrow {
			return false
		}
	}
	return true
}

// reflowCell holds a single logical cell during reflow.
type reflowCell struct {
	cell      packedCell
	grapheme  []rune
	linkID    uint32
	srcPrompt RowPrompt
	isCursor  bool
}

// resizeReflow reflows all rows of the main screen to newCols × newRows.
// When height grows we grow rows first (so wrapping consumes added blank rows);
// when height shrinks we reflow columns first and then shrink rows so cursors
// pushed into scrollback reset cleanly (matching Ghostty).
func (s *screen) resizeReflow(t *Terminal, newCols, newRows int, dirty uint64) {
	finalRows := newRows
	shrinkAfter := false
	if newRows > s.rowsN {
		s.resizeHeightOnly(t, newRows, newCols >= s.cols, dirty)
	} else if newRows < s.rowsN {
		if newCols == s.cols {
			s.resizeHeightOnly(t, newRows, false, dirty)
			return
		}
		shrinkAfter = true
		newRows = s.rowsN // reflow at current height first, then shrink below
	}
	if newCols == s.cols {
		return
	}

	oldTop := s.activeTop()
	oldTotal := s.rows.len()
	oldCurY := s.cursor.y
	curAbsY := oldTop + s.cursor.y
	curX := s.cursor.x
	curPending := s.pendingWrap
	savedAbsY := oldTop + s.saved.y
	savedX := s.saved.x
	savedPending := s.saved.pendingWrap

	// Capture selection coordinates to remap after reflow.
	hasSel := t.hasSel && t.sel.start.screenID == s.rows.screenID
	var selStartAbs, selEndAbs int
	var selStartX, selEndX int
	var selStartOK, selEndOK bool
	if hasSel {
		selStartAbs, selStartOK = s.rows.indexOf(t.sel.start.row, t.sel.start.id)
		selStartX = int(t.sel.start.x)
		selEndAbs, selEndOK = s.rows.indexOf(t.sel.end.row, t.sel.end.id)
		selEndX = int(t.sel.end.x)
	}

	// Remember viewport top row if scrolled into history.
	oldVP := s.viewportTop()
	newVP := -1

	totalOld := s.rows.len()
	var newRowsList []*gridRow
	newCurAbsY := -1
	newCurX := 0
	newPending := false
	newSavedAbsY := -1
	newSavedX := 0
	newSavedPending := false

	var newSelStartRow, newSelEndRow *gridRow
	var newSelStartX, newSelEndX uint16

	var logical []reflowCell

	i := 0
	for i < totalOld {
		// Group a logical line: rows[i .. endIdx] connected by wrap.
		endIdx := i
		for endIdx+1 < totalOld && s.rows.at(endIdx).wrap {
			endIdx++
		}
		firstPrompt := s.rows.at(i).prompt
		lineStartNew := len(newRowsList)

		// Extract all cells from this logical line up to last non-empty cell
		// (or cursor position if cursor is on this line).
		logical = logical[:0]
		curPosInLine := -1
		savedPosInLine := -1
		selStartPos := -1
		selEndPos := -1

		// Find rightmost meaningful cell across the logical line.
		lastNonEmpty := -1
		for ri := i; ri <= endIdx; ri++ {
			r := s.rows.at(ri)
			for x := range len(r.cells) {
				c := r.cells[x]
				if c.wide() == SpacerHead {
					continue
				}
				if ri == curAbsY && x == curX {
					curPosInLine = len(logical)
				}
				if ri == savedAbsY && x == savedX {
					savedPosInLine = len(logical)
				}
				if selStartOK && ri == selStartAbs && x == selStartX {
					selStartPos = len(logical)
				}
				if selEndOK && ri == selEndAbs && x == selEndX {
					selEndPos = len(logical)
				}
				var gr []rune
				if c.tag() == cellTagGrapheme && r.graphemes != nil {
					gr = r.graphemes[uint16(x)]
				}
				var lid uint32
				if c.hyperlink() && r.links != nil {
					lid = r.links[uint16(x)]
				}
				logical = append(logical, reflowCell{cell: c, grapheme: gr, linkID: lid, srcPrompt: r.prompt})
				if !c.isEmpty() {
					lastNonEmpty = len(logical) - 1
				}
			}
			if ri == oldVP && newVP < 0 {
				newVP = lineStartNew
			}
		}

		// Trailing empty cells do not wrap onto new rows, but for those up to
		// the cursor: it goes on where it was in the line.
		trimLen := max(lastNonEmpty, curPosInLine) + 1
		if s.hasSaved {
			trimLen = max(trimLen, savedPosInLine+1)
		}
		if trimLen < len(logical) {
			logical = logical[:trimLen]
		}
		// Never split a WideChar from its SpacerTail at the trim boundary.
		if len(logical) > 0 && logical[len(logical)-1].cell.wide() == WideChar {
			logical = logical[:len(logical)-1]
		}

		// Re-wrap logical cells into newCols-wide rows.
		row := s.rows.allocRow(newCols, 0, dirty)
		row.prompt = firstPrompt
		col := 0
		rowIdxInLine := 0

		flushRow := func(wrapped bool, prompt RowPrompt) {
			if wrapped {
				row.wrap = true
			}
			newRowsList = append(newRowsList, row)
			rowIdxInLine++
			row = s.rows.allocRow(newCols, 0, dirty)
			if wrapped {
				row.wrapCont = true
				row.prompt = prompt
			}
			col = 0
		}

		setNewCur := func(rowIdx, x int) {
			newCurAbsY = rowIdx
			if curPending {
				if x < newCols-1 {
					newCurX = x + 1
					newPending = false
				} else {
					newCurX = newCols - 1
					newPending = true
				}
			} else {
				newCurX = x
				newPending = false
			}
		}

		setNewSaved := func(rowIdx, x int) {
			newSavedAbsY = rowIdx
			if savedPending {
				if x < newCols-1 {
					newSavedX = x + 1
					newSavedPending = false
				} else {
					newSavedX = newCols - 1
					newSavedPending = true
				}
			} else {
				newSavedX = x
				newSavedPending = false
			}
		}

		for idx := 0; idx < len(logical); {
			lc := logical[idx]
			w := 1
			if lc.cell.wide() == WideChar && idx+1 < len(logical) && logical[idx+1].cell.wide() == SpacerTail {
				w = 2
			}
			if w == 2 && newCols < 2 {
				w = 1
			}
			row.prompt = lc.srcPrompt
			if w == 2 && col == newCols-1 {
				// Put SpacerHead at end of current row and wrap.
				row.setCell(col, makeCodepointCell(0, 0, SpacerHead, false, false), 0, dirty)
				flushRow(true, lc.srcPrompt)
			}
			if col >= newCols {
				flushRow(true, lc.srcPrompt)
			}

			// Record mapped positions.
			if idx == curPosInLine {
				setNewCur(len(newRowsList), col)
			}
			if idx == savedPosInLine {
				setNewSaved(len(newRowsList), col)
			}
			if idx == selStartPos {
				newSelStartRow = row
				newSelStartX = uint16(col)
			}
			if idx == selEndPos {
				newSelEndRow = row
				newSelEndX = uint16(col)
			}

			if w == 2 {
				row.setCell(col, lc.cell, lc.linkID, dirty)
				if len(lc.grapheme) > 0 {
					if row.graphemes == nil {
						row.graphemes = make(map[uint16][]rune, 2)
					}
					row.graphemes[uint16(col)] = append([]rune(nil), lc.grapheme...)
				}
				tail := logical[idx+1]
				row.setCell(col+1, tail.cell, tail.linkID, dirty)
				if idx+1 == curPosInLine {
					setNewCur(len(newRowsList), col+1)
				}
				if idx+1 == savedPosInLine {
					setNewSaved(len(newRowsList), col+1)
				}
				if idx+1 == selStartPos {
					newSelStartRow = row
					newSelStartX = uint16(col + 1)
				}
				if idx+1 == selEndPos {
					newSelEndRow = row
					newSelEndX = uint16(col + 1)
				}
				col += 2
				idx += 2
			} else {
				cell := lc.cell
				if cell.wide() == WideChar || cell.wide() == SpacerTail {
					cell = cell.withWide(Narrow)
				}
				row.setCell(col, cell, lc.linkID, dirty)
				if len(lc.grapheme) > 0 {
					if row.graphemes == nil {
						row.graphemes = make(map[uint16][]rune, 2)
					}
					row.graphemes[uint16(col)] = append([]rune(nil), lc.grapheme...)
				}
				col++
				idx++
			}
		}

		// If cursor was past the trimmed content on this logical line:
		if curPosInLine < 0 && curAbsY >= i && curAbsY <= endIdx {
			newCurAbsY = len(newRowsList)
			newCurX = min(curX, newCols-1)
		} else if curPosInLine >= len(logical) && curAbsY >= i && curAbsY <= endIdx {
			newCurAbsY = len(newRowsList)
			// Cursor was in trailing blank space on this line.
			extra := curPosInLine - len(logical)
			newCurX = min(col+extra, newCols-1)
		}
		if savedPosInLine < 0 && savedAbsY >= i && savedAbsY <= endIdx {
			newSavedAbsY = len(newRowsList)
			newSavedX = min(savedX, newCols-1)
		} else if savedPosInLine >= len(logical) && savedAbsY >= i && savedAbsY <= endIdx {
			newSavedAbsY = len(newRowsList)
			extra := savedPosInLine - len(logical)
			newSavedX = min(col+extra, newCols-1)
		}
		if selStartOK && newSelStartRow == nil && selStartAbs >= i && selStartAbs <= endIdx {
			newSelStartRow = row
			newSelStartX = uint16(min(selStartX, newCols-1))
		}
		if selEndOK && newSelEndRow == nil && selEndAbs >= i && selEndAbs <= endIdx {
			newSelEndRow = row
			newSelEndX = uint16(min(selEndX, newCols-1))
		}
		newRowsList = append(newRowsList, row)
		i = endIdx + 1
	}

	// Anchor activeTop to preserve the cursor's screen row (oldCurY) where
	// possible, consuming or padding trailing blank rows up to targetTotal.
	if newCurAbsY < 0 {
		newCurAbsY = max(0, len(newRowsList)-1)
	}
	desiredTop := max(0, newCurAbsY-oldCurY)
	targetTotal := max(newRows, min(oldTotal, desiredTop+newRows))
	for len(newRowsList) > targetTotal && len(newRowsList)-1 > newCurAbsY {
		last := newRowsList[len(newRowsList)-1]
		// Blanks that are colored go too where they would push the cursor
		// off the screen.
		if !rowIsEmpty(last) && (len(newRowsList)-newRows <= newCurAbsY || !rowHasNoText(last)) {
			break
		}
		if last == newSelStartRow || last == newSelEndRow {
			break
		}
		s.rows.recycle(last)
		newRowsList = newRowsList[:len(newRowsList)-1]
	}
	for len(newRowsList) < targetTotal {
		newRowsList = append(newRowsList, s.rows.allocRow(newCols, 0, dirty))
	}

	// Recycle all old rows and install newRowsList into ring.
	for s.rows.len() > 0 {
		s.rows.recycle(s.rows.popFront())
	}
	for _, r := range newRowsList {
		s.rows.pushBack(r)
	}

	s.cols = newCols
	s.rowsN = newRows
	s.rows.recomputeScrollBytes(newRows)
	dropped := s.rows.pruneScrollback(newRows)
	newCurAbsY -= dropped
	if newVP >= 0 {
		newVP -= dropped
		if newVP < 0 {
			newVP = 0
		}
	}

	newTop := s.activeTop()
	s.cursor.y = newCurAbsY - newTop
	if s.cursor.y < 0 {
		s.cursor.y = 0
		s.cursor.x = 0
	} else {
		if s.cursor.y >= newRows {
			s.cursor.y = newRows - 1
		}
		s.cursor.x = min(max(newCurX, 0), newCols-1)
	}
	s.pendingWrap = newPending

	if newSavedAbsY >= 0 {
		newSavedAbsY -= dropped
		sy := newSavedAbsY - newTop
		if sy < 0 {
			s.saved.y = 0
			s.saved.x = 0
			s.saved.pendingWrap = false
		} else {
			s.saved.y = min(sy, newRows-1)
			s.saved.x = min(max(newSavedX, 0), newCols-1)
			s.saved.pendingWrap = newSavedPending
		}
	}

	// Remap selection.
	if hasSel {
		if newSelStartRow != nil && !newSelStartRow.pruned && newSelEndRow != nil && !newSelEndRow.pruned {
			t.sel.start = GridRef{row: newSelStartRow, id: newSelStartRow.id, x: newSelStartX, screenID: s.rows.screenID}
			t.sel.end = GridRef{row: newSelEndRow, id: newSelEndRow.id, x: newSelEndX, screenID: s.rows.screenID}
		} else {
			t.hasSel = false
		}
	}

	s.resetMargins(newCols, newRows)
	s.resetTabstops(newCols)
	if s.viewportFollow {
		s.viewportOffset = s.activeTop()
	} else if newVP >= 0 {
		s.viewportOffset = min(newVP, s.activeTop())
	} else {
		s.viewportOffset = min(s.viewportOffset, s.activeTop())
	}
	if shrinkAfter {
		s.resizeHeightOnly(t, finalRows, false, dirty)
	}
	t.fullDirty = true
}

func (s *screen) resizeHeightOnly(t *Terminal, newRows int, allowPull bool, dirty uint64) {
	oldRows := s.rowsN
	if newRows > oldRows {
		grow := newRows - oldRows
		if !t.resizePullBack || !allowPull || s.activeTop() == 0 || s.cursor.y < oldRows-1 {
			for range grow {
				s.rows.pushBack(s.rows.allocRow(s.cols, 0, dirty))
			}
		} else {
			pull := min(grow, s.activeTop())
			s.cursor.y += pull
			s.saved.y = min(s.saved.y+pull, newRows-1)
			rem := grow - pull
			for range rem {
				s.rows.pushBack(s.rows.allocRow(s.cols, 0, dirty))
			}
		}
	} else if newRows < oldRows {
		shrink := oldRows - newRows
		// Pop trailing text-free rows below cursor first.
		for shrink > 0 && s.rows.len() > newRows {
			lastY := s.rowsN - 1
			if lastY > s.cursor.y && rowHasNoText(s.activeRow(lastY)) {
				s.rows.recycle(s.rows.popBack())
				s.rowsN--
				shrink--
			} else {
				break
			}
		}
		if shrink > 0 {
			if s.cursor.y < shrink {
				s.cursor.x = 0
				s.cursor.y = 0
				if s.pendingWrap && s.cols > 1 {
					s.cursor.x = 1
					s.pendingWrap = false
				}
			} else {
				s.cursor.y -= shrink
			}
			if s.saved.y < shrink {
				s.saved.x = 0
				s.saved.y = 0
				if s.saved.pendingWrap && s.cols > 1 {
					s.saved.x = 1
					s.saved.pendingWrap = false
				}
			} else {
				s.saved.y -= shrink
			}
		}
		if s.saved.y >= newRows {
			s.saved.y = newRows - 1
		}
	}
	s.rowsN = newRows
	s.resetMargins(s.cols, newRows)
	s.rows.recomputeScrollBytes(newRows)
	s.rows.pruneScrollback(newRows)
	if s.viewportFollow {
		s.viewportOffset = s.activeTop()
	} else if s.viewportOffset > s.activeTop() {
		s.viewportOffset = s.activeTop()
		s.viewportFollow = true
	}
	t.fullDirty = true
}
