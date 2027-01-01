package vt

// Character sets for G0..G3.
type charset uint8

const (
	charsetASCII charset = iota
	charsetDECGraphics
	charsetUK
)

type cursorState struct {
	x, y        int
	styleID     uint16
	hyperlinkID uint32
	protected   bool
	pendingWrap bool
	originMode  bool
	g           [4]charset
	gl, gr      uint8
	singleShift uint8 // 0=none, 2=G2, 3=G3
}

type screen struct {
	rows        rowRing
	cols, rowsN int

	cursor   cursorState
	saved    cursorState
	hasSaved bool // false: restoring the cursor sends it home
	curStyle Style

	marginTop    int
	marginBottom int
	marginLeft   int
	marginRight  int

	tabstops []bool

	// Viewport offset from top of scrollback (0 = oldest scrollback row).
	// When viewportFollow is true, viewport tracks activeTop().
	viewportOffset int
	viewportFollow bool

	// pendingWrap is kept on cursor.pendingWrap (mirrored for clarity).
	pendingWrap bool

	// Grapheme cluster tracking (mode 2027) and last printed rune (for REP).
	lastPrinted rune

	// Semantic prompt state (OSC 133).
	promptRedraw bool // redraw=1 set on OSC 133;A

	// Kitty keyboard protocol stack (max 8 entries, matching Ghostty/Kitty).
	kittyStack [8]uint8
	kittyLen   int

	// Kitty graphics storage per screen.
	gfx *kittyGfx
}

func newScreen(screenID uint8, cols, rows, maxScrollbackBytes int) screen {
	s := screen{
		rows:           newRowRing(screenID, maxScrollbackBytes),
		cols:           cols,
		rowsN:          rows,
		viewportFollow: true,
	}
	s.resetMargins(cols, rows)
	s.resetTabstops(cols)
	for range rows {
		s.rows.pushBack(s.rows.allocRow(cols, 0, 1))
	}
	s.cursor.g = [4]charset{charsetASCII, charsetASCII, charsetASCII, charsetASCII}
	s.cursor.gl = 0
	s.cursor.gr = 2
	return s
}

func (s *screen) resetGrid(cols, rows int, dirty uint64) {
	for s.rows.len() > 0 {
		s.rows.recycle(s.rows.popFront())
	}
	s.rows.scrollBytes = 0
	s.cols = cols
	s.rowsN = rows
	s.viewportFollow = true
	s.viewportOffset = 0
	for range rows {
		s.rows.pushBack(s.rows.allocRow(cols, 0, dirty))
	}
	s.resetMargins(cols, rows)
	s.resetTabstops(cols)
}

func (s *screen) resetMargins(cols, rows int) {
	s.marginTop = 0
	s.marginBottom = rows - 1
	s.marginLeft = 0
	s.marginRight = cols - 1
}

func (s *screen) resetTabstops(cols int) {
	s.tabstops = make([]bool, cols)
	for x := 8; x < cols; x += 8 {
		s.tabstops[x] = true
	}
}

func (s *screen) activeTop() int {
	top := s.rows.len() - s.rowsN
	if top < 0 {
		return 0
	}
	return top
}

func (s *screen) scrollbackRows() int {
	return s.activeTop()
}

func (s *screen) activeRow(y int) *gridRow {
	return s.rows.at(s.activeTop() + y)
}

func (s *screen) viewportTop() int {
	top := s.activeTop()
	if s.viewportFollow {
		return top
	}
	if s.viewportOffset < 0 {
		s.viewportOffset = 0
	}
	if s.viewportOffset > top {
		s.viewportOffset = top
		s.viewportFollow = true
	}
	return s.viewportOffset
}

func (s *screen) setStyle(st Style, table *styleTable) {
	s.curStyle = st
	s.cursor.styleID = table.intern(st, s)
}

// eraseCell returns the packedCell to fill erased positions with (BCE).
func (s *screen) eraseCell() packedCell {
	if s.curStyle.BG.Kind == 0 {
		return 0
	}
	if s.curStyle.BG.Kind == 1 {
		return makeBgPaletteCell(s.curStyle.BG.Index, false)
	}
	return makeBgRGBCell(s.curStyle.BG.RGB, false)
}

func (s *screen) clearAll(fill packedCell, dirty uint64) {
	top := s.activeTop()
	for y := range s.rowsN {
		r := s.rows.at(top + y)
		r.clearAll(fill, s.cols, dirty)
		r.prompt = NoPrompt
	}
}

func (s *screen) saveCursor() {
	s.saved = s.cursor
	s.saved.pendingWrap = s.pendingWrap
	s.hasSaved = true
}

func (s *screen) restoreCursor(t *Terminal) {
	if !s.hasSaved { // resizing moved it along
		s.saved.x, s.saved.y, s.saved.pendingWrap = 0, 0, false
	}
	s.cursor = s.saved
	if s.cursor.x >= s.cols {
		s.cursor.x = s.cols - 1
	}
	if s.cursor.y >= s.rowsN {
		s.cursor.y = s.rowsN - 1
	}
	s.pendingWrap = s.saved.pendingWrap
	s.curStyle = t.styles.get(s.cursor.styleID)
}

func (s *screen) mapCharset(r rune) rune {
	cs := s.cursor.g[s.cursor.gl]
	if s.cursor.singleShift == 2 {
		cs = s.cursor.g[2]
		s.cursor.singleShift = 0
	} else if s.cursor.singleShift == 3 {
		cs = s.cursor.g[3]
		s.cursor.singleShift = 0
	}
	switch cs {
	case charsetDECGraphics:
		if r >= 0x5F && r <= 0x7E {
			return decSpecialGraphics[r-0x5F]
		}
		if r > 0xFF {
			return ' '
		}
	case charsetUK:
		if r == '#' {
			return '£'
		}
	}
	return r
}

var decSpecialGraphics = [32]rune{
	' ', '◆', '▒', '␉', '␌', '␍', '␊', '°',
	'±', '␤', '␋', '┘', '┐', '┌', '└', '┼',
	'⎺', '⎻', '─', '⎼', '⎽', '├', '┤', '┴',
	'┬', '│', '≤', '≥', 'π', '≠', '£', '·',
}

func (s *screen) isFullWidthMargins() bool {
	return s.marginLeft == 0 && s.marginRight == s.cols-1
}

// scrollUp scrolls rows [top..bottom] up by n lines within [left..right].
// When top == 0 && bottom == rowsN-1 && full width and pushScrollback is true
// (main screen), evicted rows move into scrollback in O(1).
func (s *screen) scrollUp(t *Terminal, n int, top, bottom int, pushScrollback, clearWrap bool) {
	if n <= 0 || top > bottom || top < 0 || bottom >= s.rowsN {
		return
	}
	dirty := t.nextDirty()
	fill := s.eraseCell()

	if pushScrollback && top == 0 && s.isFullWidthMargins() {
		// O(1) scroll into scrollback (full screen, or top-anchored region with
		// stationary rows below bottom).
		wasFollowing := s.viewportFollow
		steps := n
		if bottom < s.rowsN-1 && steps > bottom+1 {
			steps = bottom + 1
		}
		for range steps {
			evicted := s.rows.at(s.activeTop())
			s.rows.scrollBytes += evicted.approxBytes()
			blank := s.rows.allocRow(s.cols, fill, dirty)
			s.rows.pushBack(blank)
			if bottom < s.rowsN-1 {
				// Shift stationary rows [bottom+1..rowsN-1] back to their fixed
				// screen positions and place blank at active row `bottom`.
				at := s.activeTop()
				for y := s.rowsN - 1; y > bottom; y-- {
					s.rows.setAt(at+y, s.rows.at(at+y-1))
				}
				s.rows.setAt(at+bottom, blank)
			}
		}
		dropped := s.rows.pruneScrollback(s.rowsN)
		if !wasFollowing {
			s.viewportOffset -= dropped
			if s.viewportOffset < 0 {
				s.viewportOffset = 0
			}
		} else {
			s.viewportOffset = s.activeTop()
		}
		t.activity++
		t.fullDirty = true
		return
	}

	height := bottom - top + 1
	if n >= height {
		for y := top; y <= bottom; y++ {
			r := s.activeRow(y)
			if s.isFullWidthMargins() {
				r.clearAll(fill, s.cols, dirty)
				r.prompt = NoPrompt
			} else {
				r.clearRange(s.marginLeft, s.marginRight+1, fill, dirty)
			}
		}
		return
	}

	if s.isFullWidthMargins() {
		// Move row contents so each screen row keeps its own RowID
		// (DL/sub-region scroll is not a scrollback shift for Mirror).
		for y := top; y <= bottom-n; y++ {
			dst := s.activeRow(y)
			moveRow(dst, s.activeRow(y+n), dirty)
			if clearWrap {
				dst.clearWrap()
				dst.wrapCont = false
			}
		}
		if clearWrap && bottom+1 < s.rowsN {
			s.activeRow(bottom + 1).wrapCont = false
		}
		for y := bottom - n + 1; y <= bottom; y++ {
			r := s.activeRow(y)
			r.clearAll(fill, s.cols, dirty)
			r.prompt = NoPrompt
		}
		t.fullDirty = true
	} else {
		// Horizontal margin scroll: copy slice within [marginLeft..marginRight].
		l, r := s.marginLeft, s.marginRight+1
		for y := top; y <= bottom-n; y++ {
			dst := s.activeRow(y)
			src := s.activeRow(y + n)
			copyRowRange(dst, src, l, r, dirty)
		}
		for y := bottom - n + 1; y <= bottom; y++ {
			s.activeRow(y).clearRange(l, r, fill, dirty)
		}
	}
}

// scrollDown scrolls rows [top..bottom] down by n lines within [left..right].
func (s *screen) scrollDown(t *Terminal, n int, top, bottom int) {
	if n <= 0 || top > bottom || top < 0 || bottom >= s.rowsN {
		return
	}
	dirty := t.nextDirty()
	fill := s.eraseCell()
	height := bottom - top + 1
	if n >= height {
		for y := top; y <= bottom; y++ {
			r := s.activeRow(y)
			if s.isFullWidthMargins() {
				r.clearAll(fill, s.cols, dirty)
				r.prompt = NoPrompt
			} else {
				r.clearRange(s.marginLeft, s.marginRight+1, fill, dirty)
			}
		}
		return
	}
	if s.isFullWidthMargins() {
		for y := bottom; y >= top+n; y-- {
			dst := s.activeRow(y)
			moveRow(dst, s.activeRow(y-n), dirty)
			dst.clearWrap()
			dst.wrapCont = false
		}
		if bottom+1 < s.rowsN {
			s.activeRow(bottom + 1).wrapCont = false
		}
		for y := top; y < top+n; y++ {
			r := s.activeRow(y)
			r.clearAll(fill, s.cols, dirty)
			r.prompt = NoPrompt
		}
		t.fullDirty = true
	} else {
		l, r := s.marginLeft, s.marginRight+1
		for y := bottom; y >= top+n; y-- {
			dst := s.activeRow(y)
			src := s.activeRow(y - n)
			copyRowRange(dst, src, l, r, dirty)
		}
		for y := top; y < top+n; y++ {
			s.activeRow(y).clearRange(l, r, fill, dirty)
		}
	}
}

// moveRow gives dst what src shows, in constant time. src is left with what
// dst had, for the caller to replace.
func moveRow(dst, src *gridRow, dirty uint64) {
	dst.cells, src.cells = src.cells, dst.cells
	dst.graphemes, src.graphemes = src.graphemes, dst.graphemes
	dst.links, src.links = src.links, dst.links
	dst.wrap = src.wrap
	dst.wrapCont = src.wrapCont
	dst.prompt = src.prompt
	dst.dirtyGen = dirty
}

func copyRowRange(dst, src *gridRow, l, r int, dirty uint64) {
	copy(dst.cells[l:r], src.cells[l:r])
	for x := l; x < r; x++ {
		if len(dst.graphemes) > 0 {
			delete(dst.graphemes, uint16(x))
		}
		if g, ok := src.graphemes[uint16(x)]; ok {
			if dst.graphemes == nil {
				dst.graphemes = make(map[uint16][]rune, 2)
			}
			dst.graphemes[uint16(x)] = append([]rune(nil), g...)
		}
		if len(dst.links) > 0 {
			delete(dst.links, uint16(x))
		}
		if lid, ok := src.links[uint16(x)]; ok {
			if dst.links == nil {
				dst.links = make(map[uint16]uint32, 2)
			}
			dst.links[uint16(x)] = lid
		}
	}
	dst.dirtyGen = dirty
}

// clearWideOverlap clears the partner cell if writing at col x overwrites
// one half of an existing wide character, filling with fill (typically s.eraseCell()).
func (r *gridRow) clearWideOverlap(x int, fill packedCell, dirty uint64) {
	if x < 0 || x >= len(r.cells) {
		return
	}
	switch r.cells[x].wide() {
	case WideChar:
		if x+1 < len(r.cells) && r.cells[x+1].wide() == SpacerTail {
			r.setCell(x+1, fill, 0, dirty)
		}
	case SpacerTail:
		if x-1 >= 0 && r.cells[x-1].wide() == WideChar {
			r.setCell(x-1, fill, 0, dirty)
		}
	}
}

// clearWideRangeOverlap clears any wide character halves left orphaned just
// outside the erased range [from, to), filling with fill.
func (r *gridRow) clearWideRangeOverlap(from, to int, fill packedCell, dirty uint64) {
	if from > 0 && from < len(r.cells) && r.cells[from].wide() == SpacerTail {
		r.setCell(from-1, fill, 0, dirty)
	}
	if to > 0 && to < len(r.cells) && r.cells[to].wide() == SpacerTail {
		r.setCell(to, fill, 0, dirty)
	}
}

// insertBlanks inserts n blank cells at cursor.x within [marginLeft..marginRight].
func (s *screen) insertBlanks(t *Terminal, n int) {
	if n <= 0 || s.cursor.x < s.marginLeft || s.cursor.x > s.marginRight {
		return
	}
	dirty := t.nextDirty()
	s.pendingWrap = false
	r := s.activeRow(s.cursor.y)
	right := s.marginRight + 1
	x := s.cursor.x
	if n > right-x {
		n = right - x
	}
	erase := s.eraseCell()
	// If cursor is on the second half of a wide char, split/clear that wide char.
	if r.cells[x].wide() == SpacerTail {
		r.clearWideOverlap(x, erase, dirty)
		r.setCell(x, erase, 0, dirty)
	}
	// Clear wide char split at the right margin (whose tail falls off).
	if right-n > x && r.cells[right-n-1].wide() == WideChar {
		r.setCell(right-n-1, erase, 0, dirty)
	}
	copy(r.cells[x+n:right], r.cells[x:right-n])
	shiftRowMaps(r, x, right, n)
	r.clearRange(x, x+n, erase, dirty)
}

// clearSpacerAbove clears the spacer at the end of the row above for a cursor
// at the start of its row, where the wide character is that it stood for.
func (s *screen) clearSpacerAbove(erase packedCell, dirty uint64) {
	if s.cursor.x != 0 || s.cursor.y == 0 || !s.activeRow(s.cursor.y).wrapCont {
		return
	}
	above := s.activeRow(s.cursor.y - 1)
	if last := len(above.cells) - 1; above.cells[last].wide() == SpacerHead {
		above.setCell(last, erase, 0, dirty)
	}
}

// deleteChars deletes n cells at cursor.x within [marginLeft..marginRight].
func (s *screen) deleteChars(t *Terminal, n int) {
	if n <= 0 || s.cursor.x < s.marginLeft || s.cursor.x > s.marginRight {
		return
	}
	dirty := t.nextDirty()
	s.pendingWrap = false
	r := s.activeRow(s.cursor.y)
	right := s.marginRight + 1
	x := s.cursor.x
	if n > right-x {
		n = right - x
	}
	erase := s.eraseCell()
	if last := len(r.cells) - 1; r.cells[last].wide() == SpacerHead {
		r.setCell(last, erase, 0, dirty) // the wrap it stood for ends here
	}
	r.clearWrap()
	s.clearSpacerAbove(erase, dirty)
	r.clearWideRangeOverlap(x, x+n, erase, dirty)
	copy(r.cells[x:right-n], r.cells[x+n:right])
	shiftRowMaps(r, x, right, -n)
	r.clearRange(right-n, right, erase, dirty)
	if s.cursor.y+1 < s.rowsN {
		s.activeRow(s.cursor.y + 1).wrapCont = false
	}
}

func shiftRowMaps(r *gridRow, from, to, delta int) {
	if len(r.graphemes) > 0 {
		ng := make(map[uint16][]rune, len(r.graphemes))
		for k, v := range r.graphemes {
			x := int(k)
			if x < from || x >= to {
				ng[k] = v
				continue
			}
			nx := x + delta
			if nx >= from && nx < to {
				ng[uint16(nx)] = v
			}
		}
		r.graphemes = ng
	}
	if len(r.links) > 0 {
		nl := make(map[uint16]uint32, len(r.links))
		for k, v := range r.links {
			x := int(k)
			if x < from || x >= to {
				nl[k] = v
				continue
			}
			nx := x + delta
			if nx >= from && nx < to {
				nl[uint16(nx)] = v
			}
		}
		r.links = nl
	}
}

// linefeed moves cursor down one line, scrolling if at bottom margin.
func (s *screen) linefeed(t *Terminal, isWrap bool) {
	if isWrap && s.isFullWidthMargins() {
		s.activeRow(s.cursor.y).wrap = true
	}
	if s.cursor.y == s.marginBottom {
		s.scrollUp(t, 1, s.marginTop, s.marginBottom, !t.inAlt, false)
	} else if s.cursor.y < s.rowsN-1 {
		s.cursor.y++
	}
	if isWrap && s.isFullWidthMargins() {
		r := s.activeRow(s.cursor.y)
		r.wrapCont = true
		if t.inPrompt {
			r.prompt = PromptContinuation
		}
	} else if t.inPrompt {
		r := s.activeRow(s.cursor.y)
		r.prompt = PromptContinuation
	}
}

// printASCII is the hot path for pure printable ASCII bytes (0x20..0x7E).
func (t *Terminal) printASCII(data []byte) {
	s := t.active
	if s.cursor.g[s.cursor.gl] != charsetASCII || s.cursor.singleShift != 0 || t.modes.get(modeInsertMode) {
		for _, b := range data {
			t.printRune(rune(b))
		}
		return
	}
	dirty := t.nextDirty()
	autowrap := t.modes.get(ModeAutowrap)
	sid := s.cursor.styleID
	lid := s.cursor.hyperlinkID
	hasLink := lid != 0
	prot := s.cursor.protected
	right := s.marginRight
	left := s.marginLeft
	row := s.activeRow(s.cursor.y)

	for _, b := range data {
		if s.pendingWrap {
			if autowrap {
				s.pendingWrap = false
				s.cursor.x = left
				s.linefeed(t, true)
				row = s.activeRow(s.cursor.y)
			} else {
				s.pendingWrap = false
			}
		}
		x := s.cursor.x
		if row.cells[x].wide() != Narrow {
			s.clearOverwritten(row, x, Narrow, s.eraseCell(), dirty)
		}
		row.setCell(x, makeCodepointCell(rune(b), sid, Narrow, hasLink, prot), lid, dirty)
		if x >= right {
			s.pendingWrap = true
		} else {
			s.cursor.x = x + 1
		}
	}
	if len(data) > 0 {
		last := rune(data[len(data)-1])
		s.lastPrinted = last
	}
	t.touch()
}

// clearOverwritten clears the other half of the wide character that what is
// printed at column x of the cursor's row takes the place of. One that
// wrapped to the start of the row left a spacer at the end of the row above,
// which is an ordinary blank then.
// A cell that stays the same half of a wide character is left alone.
func (s *screen) clearOverwritten(row *gridRow, x int, becomes Wide, erase packedCell, dirty uint64) {
	w := row.cells[x].wide()
	if w == becomes || w != WideChar && w != SpacerTail {
		return
	}
	row.clearWideOverlap(x, erase, dirty)
	if x > 1 || s.cursor.y == 0 {
		return
	}
	above := s.activeRow(s.cursor.y - 1)
	if last := len(above.cells) - 1; above.cells[last].wide() == SpacerHead {
		above.cells[last] = above.cells[last].withWide(Narrow)
		above.dirtyGen = dirty
	}
}

// printRune prints a single Unicode scalar value to the active screen.
func (t *Terminal) printRune(r rune) {
	s := t.active
	dirty := t.nextDirty()
	w := charWidth(r)
	if w > 0 && (s.cursor.g[s.cursor.gl] != charsetASCII || s.cursor.singleShift != 0) {
		r = s.mapCharset(r)
	}
	mode2027 := t.modes.get(ModeGraphemes)

	// Check if r attaches to the previous cell (combining mark or mode 2027 grapheme).
	attach := false
	if w == 0 {
		attach = true
	} else if mode2027 && s.joinsPrevCell(t, r) {
		attach = true
	}
	if attach {
		if s.attachToPrevCell(t, r, mode2027, dirty) {
			t.touch()
			return
		}
		if w == 0 {
			return
		}
	}
	if w == 0 {
		return
	}

	// Starting a new cell.
	s.lastPrinted = r

	autowrap := t.modes.get(ModeAutowrap)
	insertMode := t.modes.get(modeInsertMode)

	// Handle wide char that cannot fit in remaining column(s).
	if w == 2 && s.cols < 2 {
		w = 1
	}

	if w == 2 && s.cursor.x == s.marginRight && !autowrap {
		// Without autowrap, a wide character cannot fit in the final column;
		// preserve any existing pendingWrap state (matching Ghostty).
		return
	}

	if s.pendingWrap {
		if autowrap {
			s.pendingWrap = false
			s.cursor.x = s.marginLeft
			s.linefeed(t, true)
		} else {
			s.pendingWrap = false
		}
	}

	row := s.activeRow(s.cursor.y)
	if w == 2 && s.cursor.x == s.marginRight {
		// Put SpacerHead at last column (with current cursor style), wrap to next line.
		erase := s.eraseCell()
		row.clearWideOverlap(s.cursor.x, erase, dirty)
		row.setCell(s.cursor.x, makeCodepointCell(0, s.cursor.styleID, SpacerHead, false, s.cursor.protected), 0, dirty)
		s.cursor.x = s.marginLeft
		s.linefeed(t, true)
		row = s.activeRow(s.cursor.y)
	} else if insertMode {
		s.insertBlanks(t, w)
	}

	x := s.cursor.x
	lid := s.cursor.hyperlinkID
	hasLink := lid != 0
	sid := s.cursor.styleID
	prot := s.cursor.protected

	erase := s.eraseCell()
	if w == 2 {
		s.clearOverwritten(row, x, WideChar, erase, dirty)
		s.clearOverwritten(row, x+1, SpacerTail, erase, dirty)
		row.setCell(x, makeCodepointCell(r, sid, WideChar, hasLink, prot), lid, dirty)
		row.setCell(x+1, makeCodepointCell(0, sid, SpacerTail, hasLink, prot), lid, dirty)
		if x+1 >= s.marginRight {
			s.pendingWrap = true
			s.cursor.x = s.marginRight
		} else {
			s.cursor.x = x + 2
		}
	} else {
		s.clearOverwritten(row, x, Narrow, erase, dirty)
		row.setCell(x, makeCodepointCell(r, sid, Narrow, hasLink, prot), lid, dirty)
		if x >= s.marginRight {
			s.pendingWrap = true
		} else {
			s.cursor.x = x + 1
		}
	}
	t.touch()
}

// prevCell returns the column of the character before the cursor, which a
// combining character joins, and whether there is one.
func (s *screen) prevCell(t *Terminal) (int, bool) {
	row := s.activeRow(s.cursor.y)
	var px int
	if s.pendingWrap ||
		(!t.modes.get(ModeAutowrap) && s.cursor.x == s.marginRight && row.cells[s.cursor.x].hasContent()) {
		px = s.cursor.x
	} else if s.cursor.x > s.marginLeft {
		px = s.cursor.x - 1
	} else {
		return 0, false
	}
	if row.cells[px].wide() == SpacerTail && px > 0 {
		px--
	}
	return px, row.cells[px].hasContent()
}

// joinsPrevCell reports whether r continues the grapheme cluster of the
// character before the cursor, whichever write put it there.
func (s *screen) joinsPrevCell(t *Terminal, r rune) bool {
	p := graphemeProp(r)
	if p == gbControl {
		return false
	}
	px, ok := s.prevCell(t)
	if !ok {
		return false
	}
	row := s.activeRow(s.cursor.y)
	base := row.cells[px].codepoint()
	if p == gbOther && row.cells[px].tag() != cellTagGrapheme && graphemeProp(base) != gbPrepend {
		return false
	}
	var g graphemeState
	g.start(base)
	if cluster := row.graphemes[uint16(px)]; len(cluster) > 0 {
		for _, c := range cluster[1:] { // it starts with base
			g.shouldJoin(c)
		}
	}
	return g.shouldJoin(r)
}

// attachToPrevCell appends rune r to the cell immediately preceding the cursor.
func (s *screen) attachToPrevCell(t *Terminal, r rune, mode2027 bool, dirty uint64) bool {
	px, ok := s.prevCell(t)
	if !ok {
		return false
	}
	row := s.activeRow(s.cursor.y)
	prev := row.cells[px]
	row.addGrapheme(px, r, dirty)

	// VS16 (U+FE0F) widens an eligible narrow character to width 2 in mode 2027.
	if mode2027 && r == 0xFE0F && prev.wide() == Narrow && canWidenWithVS16(prev.codepoint()) {
		if px+1 <= s.marginRight {
			row.clearWideOverlap(px+1, s.eraseCell(), dirty)
			row.cells[px] = row.cells[px].withWide(WideChar)
			row.setCell(px+1, makeCodepointCell(0, prev.styleID(), SpacerTail, prev.hyperlink(), prev.protected()), row.links[uint16(px)], dirty)
			if px+1 >= s.marginRight {
				if t.modes.get(ModeAutowrap) {
					s.pendingWrap = true
				}
				s.cursor.x = s.marginRight
			} else {
				s.cursor.x = px + 2
			}
		} else if t.modes.get(ModeAutowrap) && s.marginRight-s.marginLeft >= 1 {
			// Wide grapheme no longer fits in the last column: move it to next row.
			gs := append([]rune(nil), row.graphemes[uint16(px)]...)
			lid := row.links[uint16(px)]
			cellCopy := row.cells[px].withWide(WideChar)
			row.setCell(px, makeCodepointCell(0, s.cursor.styleID, SpacerHead, false, s.cursor.protected), 0, dirty)
			s.pendingWrap = false
			s.cursor.x = s.marginLeft
			s.linefeed(t, true)
			nr := s.activeRow(s.cursor.y)
			nx := s.cursor.x
			nr.setCell(nx, cellCopy, lid, dirty)
			if len(gs) > 0 {
				if nr.graphemes == nil {
					nr.graphemes = make(map[uint16][]rune, 2)
				}
				nr.graphemes[uint16(nx)] = gs
			}
			nr.setCell(nx+1, makeCodepointCell(0, prev.styleID(), SpacerTail, prev.hyperlink(), prev.protected()), lid, dirty)
			if nx+1 >= s.marginRight {
				s.pendingWrap = true
				s.cursor.x = s.marginRight
			} else {
				s.cursor.x = nx + 2
			}
		}
	}
	return true
}

func (t *Terminal) executeC0(b byte) {
	s := t.active
	switch b {
	case 0x07: // BEL
		if t.effects.Bell != nil {
			t.effects.Bell()
		}
	case 0x08: // BS
		if s.pendingWrap {
			s.pendingWrap = false
			if s.cursor.x > s.marginLeft {
				s.cursor.x--
			}
		} else if s.cursor.x > s.marginLeft {
			s.cursor.x--
		} else if t.modes.get(modeReverseWrap) && t.modes.get(ModeAutowrap) && s.cursor.y > 0 {
			prev := s.activeRow(s.cursor.y - 1)
			if prev.wrap {
				s.cursor.y--
				s.cursor.x = s.marginRight
			}
		}
		t.touch()
	case 0x09: // HT (tab)
		limit := s.cols - 1
		if t.modes.get(modeLeftRight) && s.cursor.x <= s.marginRight {
			limit = s.marginRight
		}
		if s.cursor.x < limit {
			s.pendingWrap = false
			x := s.cursor.x + 1
			for x < limit && x < len(s.tabstops) && !s.tabstops[x] {
				x++
			}
			s.cursor.x = x
		}
		t.touch()
	case 0x0A, 0x0B, 0x0C: // LF, VT, FF
		s.pendingWrap = false
		s.linefeed(t, false)
		if t.modes.get(modeLinefeed) {
			s.cursor.x = s.marginLeft
		}
		t.touch()
	case 0x0D: // CR
		s.pendingWrap = false
		if s.cursor.x >= s.marginLeft {
			s.cursor.x = s.marginLeft
		} else {
			s.cursor.x = 0
		}
		t.touch()
	case 0x0E: // SO (shift out -> G1)
		s.cursor.gl = 1
	case 0x0F: // SI (shift in -> G0)
		s.cursor.gl = 0
	}
}
