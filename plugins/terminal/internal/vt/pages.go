package vt

// packedCell packs a terminal cell into 64 bits with zero GC pointers:
//
//	bits  0..1:  content tag (0=codepoint, 1=grapheme, 2=bgPalette, 3=bgRGB)
//	bits  2..25: payload (21-bit codepoint for 0/1, 8-bit palette idx for 2, 24-bit RGB for 3)
//	bits 26..41: styleID (uint16)
//	bits 42..43: wide (Wide)
//	bit  44:     hyperlink
//	bit  45:     protected (DECSCA)
type packedCell uint64

const (
	cellTagCodepoint = 0
	cellTagGrapheme  = 1
	cellTagBgPalette = 2
	cellTagBgRGB     = 3

	cellStyleShift = 26
	cellWideShift  = 42
	cellLinkBit    = 1 << 44
	cellProtBit    = 1 << 45
)

func (c packedCell) tag() uint8        { return uint8(c & 3) }
func (c packedCell) codepoint() rune   { return rune((c >> 2) & 0x1FFFFF) }
func (c packedCell) paletteIdx() uint8 { return uint8((c >> 2) & 0xFF) }
func (c packedCell) bgRGB() RGB {
	return RGB{uint8((c >> 2) & 0xFF), uint8((c >> 10) & 0xFF), uint8((c >> 18) & 0xFF)}
}
func (c packedCell) styleID() uint16 { return uint16((c >> cellStyleShift) & 0xFFFF) }
func (c packedCell) wide() Wide      { return Wide((c >> cellWideShift) & 3) }
func (c packedCell) hyperlink() bool { return c&cellLinkBit != 0 }
func (c packedCell) protected() bool { return c&cellProtBit != 0 }

func (c packedCell) isEmpty() bool {
	return c == 0
}

func (c packedCell) hasContent() bool {
	return c.tag() <= cellTagGrapheme && c.codepoint() != 0
}

func makeCodepointCell(cp rune, styleID uint16, w Wide, link, prot bool) packedCell {
	v := packedCell(cellTagCodepoint) |
		packedCell(uint64(cp&0x1FFFFF)<<2) |
		packedCell(uint64(styleID)<<cellStyleShift) |
		packedCell(uint64(w&3)<<cellWideShift)
	if link {
		v |= cellLinkBit
	}
	if prot {
		v |= cellProtBit
	}
	return v
}

func makeBgPaletteCell(idx uint8, prot bool) packedCell {
	v := packedCell(cellTagBgPalette) | packedCell(uint64(idx)<<2)
	if prot {
		v |= cellProtBit
	}
	return v
}

func makeBgRGBCell(c RGB, prot bool) packedCell {
	v := packedCell(cellTagBgRGB) |
		packedCell(uint64(c.R)<<2) |
		packedCell(uint64(c.G)<<10) |
		packedCell(uint64(c.B)<<18)
	if prot {
		v |= cellProtBit
	}
	return v
}

func (c packedCell) withGrapheme() packedCell {
	return (c &^ 3) | cellTagGrapheme
}

func (c packedCell) withWide(w Wide) packedCell {
	return (c &^ (3 << cellWideShift)) | packedCell(uint64(w&3)<<cellWideShift)
}

func (c packedCell) toCell() Cell {
	var out Cell
	switch c.tag() {
	case cellTagCodepoint:
		out.Codepoint = c.codepoint()
	case cellTagGrapheme:
		out.Codepoint = c.codepoint()
		out.Grapheme = true
	case cellTagBgPalette:
		out.HasBackground = true
		out.Palette = true
		out.Background.R = c.paletteIdx()
	case cellTagBgRGB:
		out.HasBackground = true
		out.Background = c.bgRGB()
	}
	out.Style = c.styleID()
	out.Wide = c.wide()
	out.Hyperlink = c.hyperlink()
	return out
}

// gridRow is one row of cells in the screen or scrollback.
type gridRow struct {
	id        uint64
	absIdx    uint64
	cells     []packedCell
	graphemes map[uint16][]rune // extra runes AFTER first codepoint, or full cluster
	links     map[uint16]uint32 // col -> hyperlink ID
	wrap      bool              // soft-wrapped into the next row
	wrapCont  bool              // continuation of the previous row
	prompt    RowPrompt
	dirtyGen  uint64
	screenID  uint8
	pruned    bool
}

func (r *gridRow) approxBytes() int {
	n := 96 + cap(r.cells)*8
	if r.graphemes != nil {
		n += 48 + len(r.graphemes)*32
	}
	if r.links != nil {
		n += 48 + len(r.links)*16
	}
	return n
}

func (r *gridRow) clearAll(fill packedCell, cols int, dirty uint64) {
	if cap(r.cells) < cols {
		r.cells = make([]packedCell, cols)
	} else {
		r.cells = r.cells[:cols]
	}
	if fill == 0 {
		clear(r.cells)
	} else {
		for i := range r.cells {
			r.cells[i] = fill
		}
	}
	if r.graphemes != nil {
		clear(r.graphemes)
	}
	if r.links != nil {
		clear(r.links)
	}
	r.wrap = false
	r.wrapCont = false
	r.dirtyGen = dirty
}

func (r *gridRow) clearWrap() {
	if len(r.cells) > 0 && r.cells[len(r.cells)-1].wide() == SpacerHead {
		r.cells[len(r.cells)-1] = r.cells[len(r.cells)-1].withWide(Narrow)
	}
	r.wrap = false
}

func (r *gridRow) clearRange(from, to int, fill packedCell, dirty uint64) {
	if from < 0 {
		from = 0
	}
	if to > len(r.cells) {
		to = len(r.cells)
	}
	if from >= to {
		return
	}
	if fill == 0 {
		clear(r.cells[from:to])
	} else {
		for i := from; i < to; i++ {
			r.cells[i] = fill
		}
	}
	if len(r.graphemes) > 0 {
		for x := from; x < to; x++ {
			delete(r.graphemes, uint16(x))
		}
	}
	if len(r.links) > 0 {
		for x := from; x < to; x++ {
			delete(r.links, uint16(x))
		}
	}
	r.dirtyGen = dirty
}

func (r *gridRow) setCell(x int, c packedCell, linkID uint32, dirty uint64) {
	if x < 0 || x >= len(r.cells) {
		return
	}
	r.cells[x] = c
	if len(r.graphemes) > 0 {
		delete(r.graphemes, uint16(x))
	}
	if linkID != 0 {
		if r.links == nil {
			r.links = make(map[uint16]uint32, 4)
		}
		r.links[uint16(x)] = linkID
	} else if len(r.links) > 0 {
		delete(r.links, uint16(x))
	}
	r.dirtyGen = dirty
}

func (r *gridRow) addGrapheme(x int, cp rune, dirty uint64) {
	if x < 0 || x >= len(r.cells) {
		return
	}
	c := r.cells[x]
	if r.graphemes == nil {
		r.graphemes = make(map[uint16][]rune, 2)
	}
	key := uint16(x)
	cur := r.graphemes[key]
	if len(cur) == 0 {
		cur = append(cur, c.codepoint(), cp)
	} else if len(cur) < 32 { // bound grapheme cluster length against hostile input
		cur = append(cur, cp)
	}
	r.graphemes[key] = cur
	r.cells[x] = c.withGrapheme()
	r.dirtyGen = dirty
}

// rowRing is an O(1) circular buffer of *gridRow with recycled row storage.
type rowRing struct {
	buf         []*gridRow
	head        int
	count       int
	base        uint64 // absIdx of buf[head]
	nextID      uint64
	scrollBytes int
	maxBytes    int
	maxLines    int // 0 = use maxBytes; >0 = keep at most maxLines scrollback rows; <0 = no scrollback
	pool        []*gridRow
	screenID    uint8
}

func newRowRing(screenID uint8, maxBytes int) rowRing {
	return rowRing{
		buf:      make([]*gridRow, 64),
		nextID:   1,
		maxBytes: maxBytes,
		screenID: screenID,
	}
}

func (rr *rowRing) len() int { return rr.count }

func (rr *rowRing) at(i int) *gridRow {
	return rr.buf[(rr.head+i)&(len(rr.buf)-1)]
}

func (rr *rowRing) setAt(i int, r *gridRow) {
	rr.buf[(rr.head+i)&(len(rr.buf)-1)] = r
	r.absIdx = rr.base + uint64(i)
}

func (rr *rowRing) allocRow(cols int, fill packedCell, dirty uint64) *gridRow {
	var r *gridRow
	if n := len(rr.pool); n > 0 {
		r = rr.pool[n-1]
		rr.pool[n-1] = nil
		rr.pool = rr.pool[:n-1]
	} else {
		r = &gridRow{}
	}
	r.id = rr.nextID
	rr.nextID++
	r.screenID = rr.screenID
	r.pruned = false
	r.prompt = NoPrompt
	r.clearAll(fill, cols, dirty)
	return r
}

func (rr *rowRing) recycle(r *gridRow) {
	r.pruned = true
	if len(rr.pool) < 128 {
		r.graphemes = nil
		r.links = nil
		rr.pool = append(rr.pool, r)
	}
}

func (rr *rowRing) grow() {
	oldCap := len(rr.buf)
	newCap := oldCap * 2
	if newCap < 64 {
		newCap = 64
	}
	nb := make([]*gridRow, newCap)
	mask := oldCap - 1
	for i := range rr.count {
		nb[i] = rr.buf[(rr.head+i)&mask]
	}
	rr.buf = nb
	rr.head = 0
}

func (rr *rowRing) pushBack(r *gridRow) {
	if rr.count == len(rr.buf) {
		rr.grow()
	}
	idx := (rr.head + rr.count) & (len(rr.buf) - 1)
	r.absIdx = rr.base + uint64(rr.count)
	rr.buf[idx] = r
	rr.count++
}

func (rr *rowRing) popFront() *gridRow {
	if rr.count == 0 {
		return nil
	}
	r := rr.buf[rr.head]
	rr.buf[rr.head] = nil
	rr.head = (rr.head + 1) & (len(rr.buf) - 1)
	rr.count--
	rr.base++
	return r
}

func (rr *rowRing) popBack() *gridRow {
	if rr.count == 0 {
		return nil
	}
	rr.count--
	idx := (rr.head + rr.count) & (len(rr.buf) - 1)
	r := rr.buf[idx]
	rr.buf[idx] = nil
	return r
}

// indexOf returns the 0-based index of row in rr, or -1 if not present.
func (rr *rowRing) indexOf(row *gridRow, id uint64) (int, bool) {
	if row == nil || row.pruned || row.id != id || row.screenID != rr.screenID {
		return -1, false
	}
	if row.absIdx < rr.base {
		return -1, false
	}
	idx := int(row.absIdx - rr.base)
	if idx < 0 || idx >= rr.count {
		return -1, false
	}
	if rr.at(idx) != row {
		return -1, false
	}
	return idx, true
}

// pruneScrollback drops oldest scrollback rows while scrollback exceeds
// maxLines (when non-zero) or maxBytes, keeping at least activeRows.
// Returns how many rows were dropped.
func (rr *rowRing) pruneScrollback(activeRows int) int {
	if rr.count <= activeRows {
		rr.scrollBytes = 0
		return 0
	}
	if rr.maxLines != 0 {
		limit := max(rr.maxLines, 0)
		excess := (rr.count - activeRows) - limit
		if excess <= 0 {
			return 0
		}
		for range excess {
			r := rr.popFront()
			rr.scrollBytes -= r.approxBytes()
			if rr.scrollBytes < 0 {
				rr.scrollBytes = 0
			}
			rr.recycle(r)
		}
		return excess
	}
	if rr.maxBytes <= 0 {
		dropped := rr.count - activeRows
		for range dropped {
			r := rr.popFront()
			rr.recycle(r)
		}
		rr.scrollBytes = 0
		return dropped
	}
	// Prune in page-sized chunks (~512 KB) once scrollBytes exceeds maxBytes,
	// matching Ghostty's page-at-a-time eviction.
	if rr.scrollBytes <= rr.maxBytes {
		return 0
	}
	target := rr.maxBytes - (512 << 10)
	if target < rr.maxBytes/2 {
		target = rr.maxBytes / 2
	}
	dropped := 0
	for rr.count > activeRows && rr.scrollBytes > target {
		r := rr.popFront()
		rr.scrollBytes -= r.approxBytes()
		if rr.scrollBytes < 0 {
			rr.scrollBytes = 0
		}
		rr.recycle(r)
		dropped++
	}
	return dropped
}

func (rr *rowRing) recomputeScrollBytes(activeRows int) {
	sb := rr.count - activeRows
	if sb <= 0 {
		rr.scrollBytes = 0
		return
	}
	total := 0
	for i := range sb {
		total += rr.at(i).approxBytes()
	}
	rr.scrollBytes = total
}

// styleTable maps Style <-> uint16 ID (0 is always the default Style{}).
// Bounded to 65534 unique styles; if full, compacts/reuses unused slots.
type styleTable struct {
	styles []Style
	index  map[Style]uint16
}

func newStyleTable() styleTable {
	return styleTable{
		styles: []Style{{}},
		index:  map[Style]uint16{{}: 0},
	}
}

func (st *styleTable) reset() {
	st.styles = st.styles[:1]
	st.styles[0] = Style{}
	clear(st.index)
	st.index[Style{}] = 0
}

func (st *styleTable) intern(s Style, activeScreen *screen) uint16 {
	if id, ok := st.index[s]; ok {
		return id
	}
	if len(st.styles) >= 65535 {
		st.gc(activeScreen)
		if id, ok := st.index[s]; ok {
			return id
		}
		if len(st.styles) >= 65535 {
			return 0
		}
	}
	id := uint16(len(st.styles))
	st.styles = append(st.styles, s)
	st.index[s] = id
	return id
}

func (st *styleTable) get(id uint16) Style {
	if int(id) < len(st.styles) {
		return st.styles[id]
	}
	return Style{}
}

// gc compacts unused styles when the 16-bit style table fills up (e.g.
// TestHyperlinkOntoFullPage).
func (st *styleTable) gc(sc *screen) {
	if sc == nil {
		return
	}
	used := make([]bool, len(st.styles))
	used[0] = true
	if sc.cursor.styleID < uint16(len(used)) {
		used[sc.cursor.styleID] = true
	}
	if sc.saved.styleID < uint16(len(used)) {
		used[sc.saved.styleID] = true
	}
	for i := range sc.rows.len() {
		r := sc.rows.at(i)
		for _, c := range r.cells {
			if sid := c.styleID(); int(sid) < len(used) {
				used[sid] = true
			}
		}
	}
	remap := make([]uint16, len(st.styles))
	newStyles := make([]Style, 0, len(st.styles))
	newIndex := make(map[Style]uint16, len(st.styles))
	for oldID, u := range used {
		if !u {
			continue
		}
		nid := uint16(len(newStyles))
		remap[oldID] = nid
		newStyles = append(newStyles, st.styles[oldID])
		newIndex[st.styles[oldID]] = nid
	}
	for i := range sc.rows.len() {
		r := sc.rows.at(i)
		for x, c := range r.cells {
			if sid := c.styleID(); sid != 0 {
				nid := remap[sid]
				r.cells[x] = (c &^ (0xFFFF << cellStyleShift)) | (packedCell(nid) << cellStyleShift)
			}
		}
	}
	sc.cursor.styleID = remap[sc.cursor.styleID]
	sc.saved.styleID = remap[sc.saved.styleID]
	st.styles = newStyles
	st.index = newIndex
}

// hyperlinkTable stores OSC 8 hyperlinks (ID 0 = none).
type hyperlinkEntry struct {
	id  string
	uri string
}

type hyperlinkTable struct {
	entries []hyperlinkEntry
	byKey   map[hyperlinkEntry]uint32
}

func newHyperlinkTable() hyperlinkTable {
	return hyperlinkTable{
		entries: []hyperlinkEntry{{}},
		byKey:   map[hyperlinkEntry]uint32{},
	}
}

func (ht *hyperlinkTable) reset() {
	ht.entries = ht.entries[:1]
	clear(ht.byKey)
}

func (ht *hyperlinkTable) intern(id, uri string) uint32 {
	if uri == "" {
		return 0
	}
	key := hyperlinkEntry{id: id, uri: uri}
	if idx, ok := ht.byKey[key]; ok {
		return idx
	}
	// Bound total unique hyperlinks to prevent unbounded growth from hostile input.
	if len(ht.entries) >= 65535 {
		ht.entries = ht.entries[:1]
		clear(ht.byKey)
	}
	idx := uint32(len(ht.entries))
	ht.entries = append(ht.entries, key)
	ht.byKey[key] = idx
	return idx
}

func (ht *hyperlinkTable) uri(idx uint32) string {
	if idx > 0 && int(idx) < len(ht.entries) {
		return ht.entries[idx].uri
	}
	return ""
}
