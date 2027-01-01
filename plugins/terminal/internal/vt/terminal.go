package vt

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
)

// Terminal is a pure Go VT500/xterm/Kitty terminal emulator: the screen,
// its scrollback, the cursor and the modes, which the output of programs
// changes.
type Terminal struct {
	cols, rows            int
	cellWidth, cellHeight int
	effects               Effects

	parser     parser
	modes      modeSet
	styles     styleTable
	hyperlinks hyperlinkTable

	main   screen
	alt    screen
	active *screen
	inAlt  bool

	// Colors: defaults (from SetColors) and dynamic overrides (from OSC 4/10/11/12).
	defFg, defBg, defCursor       RGB
	hasDefFg, hasDefBg, hasDefCur bool
	defPalette                    [256]RGB

	dynFg, dynBg, dynCursor          RGB
	hasDynFg, hasDynBg, hasDynCursor bool
	dynPalette                       [256]RGB
	hasDynPal                        [256]bool

	// Cursor appearance.
	defaultCursorStyle  CursorStyle
	defaultCursorBlink  bool
	cursorStyle         CursorStyle
	cursorBlinking      bool
	cursorStyleOverride bool
	cursorBlinkOverride bool

	// Terminal metadata & state.
	title           string
	pwd             string
	terminfoName    string
	mouseShape      int
	modifyOtherKeys uint8
	resizePullBack  bool
	imageLimit      uint64
	inPrompt        bool
	savedInPrompt   bool

	// Active selection (pinned across scroll/reflow).
	sel    Selection
	hasSel bool

	// Kitty clipboard protocol state.
	pastePassword    string
	kittyWriteActive bool
	kittyWriteLoc    bool
	kittyWriteMime   string
	kittyWriteBuf    []byte

	// Dirty / change tracking for RenderState and compression activity.
	dirtySeq  uint64
	renderGen uint64
	fullDirty bool
	activity  uint64
}

// NewTerminal makes a terminal of cols columns and rows rows.
func NewTerminal(cols, rows int, effects Effects) (*Terminal, error) {
	c, r := clamp16(cols), clamp16(rows)
	t := &Terminal{
		cols:               c,
		rows:               r,
		cellWidth:          8,
		cellHeight:         16,
		effects:            effects,
		modes:              newModeSet(),
		styles:             newStyleTable(),
		hyperlinks:         newHyperlinkTable(),
		defPalette:         defaultPalette,
		defaultCursorStyle: CursorBlock,
		defaultCursorBlink: false,
		cursorStyle:        CursorBlock,
		cursorBlinking:     false,
		mouseShape:         8, // text (I-beam)
		resizePullBack:     true,
		dirtySeq:           1,
		renderGen:          1,
		fullDirty:          true,
	}
	t.parser.contMax = maxUnfinished
	t.main = newScreen(0, c, r, 10<<20)
	t.alt = newScreen(1, c, r, 0)
	t.active = &t.main
	return t, nil
}

// Free releases the terminal's resources.
func (t *Terminal) Free() {
	t.hasSel = false
	t.main.gfx = nil
	t.alt.gfx = nil
}

func (t *Terminal) nextDirty() uint64 {
	t.dirtySeq++
	return t.dirtySeq
}

func (t *Terminal) touch() {
	t.renderGen++
	t.activity++
}

func (t *Terminal) writePTY(p []byte) {
	if len(p) > 0 && t.effects.WritePTY != nil {
		t.effects.WritePTY(p)
	}
}

// Write processes output of the program.
func (t *Terminal) Write(p []byte) {
	if len(p) == 0 {
		return
	}
	t.parser.feed(t, p)
}

// Unfinished returns what Write last took of an escape sequence, or of a
// character, whose rest is still to come.
func (t *Terminal) Unfinished() []byte {
	return t.parser.unfinished()
}

// Resize sets the size of the screen in cells, and of a cell in pixels.
func (t *Terminal) Resize(cols, rows, cellWidth, cellHeight int) error {
	c, r := clamp16(cols), clamp16(rows)
	t.cellWidth = max(cellWidth, 1)
	t.cellHeight = max(cellHeight, 1)
	if c == t.cols && r == t.rows {
		return nil
	}
	t.cols, t.rows = c, r
	t.main.resize(t, c, r, false)
	t.alt.resize(t, c, r, true)
	t.touch()
	return nil
}

// Size returns the size of the screen in cells.
func (t *Terminal) Size() (cols, rows int) { return t.cols, t.rows }

// Cursor returns the cursor's column and row in the active screen.
func (t *Terminal) Cursor() (x, y int) {
	return t.active.cursor.x, t.active.cursor.y
}

// Reset resets the terminal fully (RIS).
func (t *Terminal) Reset() {
	t.parser.reset()
	t.modes.reset()
	t.styles.reset()
	t.hyperlinks.reset()
	t.inAlt = false
	t.active = &t.main
	dirty := t.nextDirty()
	t.main.resetGrid(t.cols, t.rows, dirty)
	t.alt.resetGrid(t.cols, t.rows, dirty)
	t.main.cursor = cursorState{g: [4]charset{charsetASCII, charsetASCII, charsetASCII, charsetASCII}, gl: 0, gr: 2}
	t.main.saved, t.main.hasSaved = t.main.cursor, false
	t.main.curStyle = Style{}
	t.main.pendingWrap = false
	t.main.lastPrinted = 0
	t.main.promptRedraw = false
	t.main.kittyLen = 0
	t.alt.cursor = t.main.cursor
	t.alt.saved, t.alt.hasSaved = t.main.cursor, false
	t.alt.curStyle = Style{}
	t.alt.pendingWrap = false
	t.alt.lastPrinted = 0
	t.alt.kittyLen = 0
	t.inPrompt = false
	t.savedInPrompt = false
	if t.main.gfx != nil {
		t.main.gfx.clearAll()
	}
	if t.alt.gfx != nil {
		t.alt.gfx.clearAll()
	}
	t.hasDynFg = false
	t.hasDynBg = false
	t.hasDynCursor = false
	clear(t.hasDynPal[:])
	t.cursorStyleOverride = false
	t.cursorBlinkOverride = false
	t.cursorStyle = t.defaultCursorStyle
	t.cursorBlinking = t.defaultCursorBlink
	t.modifyOtherKeys = 0
	t.mouseShape = 8 // text (I-beam)
	t.hasSel = false
	t.pastePassword = ""
	t.kittyWriteActive = false
	t.kittyWriteBuf = t.kittyWriteBuf[:0]
	if t.title != "" {
		t.title = ""
		if t.effects.TitleChanged != nil {
			t.effects.TitleChanged()
		}
	}
	if t.pwd != "" {
		t.pwd = ""
		if t.effects.PwdChanged != nil {
			t.effects.PwdChanged()
		}
	}
	t.fullDirty = true
	t.touch()
}

// SetColors sets the default colors, which programs may change.
func (t *Terminal) SetColors(fg, bg RGB, cursor *RGB, palette *[256]RGB) {
	t.defFg, t.hasDefFg = fg, true
	t.defBg, t.hasDefBg = bg, true
	if cursor != nil {
		t.defCursor, t.hasDefCur = *cursor, true
	} else {
		t.defCursor, t.hasDefCur = RGB{}, false
	}
	if palette != nil {
		t.defPalette = *palette
	} else {
		t.defPalette = defaultPalette
	}
	t.fullDirty = true
	t.touch()
}

// SetScrollback limits the scrollback to about n bytes. Any positive limit
// keeps at least two pages (~1 MB) of scrollback, matching Ghostty's page
// allocator behavior.
func (t *Terminal) SetScrollback(n int) {
	const minScrollbackBytes = 1 << 20
	if n > 0 && n < minScrollbackBytes {
		n = minScrollbackBytes
	}
	t.main.rows.maxBytes = max(n, 0)
	t.main.rows.recomputeScrollBytes(t.main.rowsN)
	dropped := t.main.rows.pruneScrollback(t.main.rowsN)
	if dropped > 0 {
		if !t.main.viewportFollow {
			t.main.viewportOffset = max(0, t.main.viewportOffset-dropped)
		} else {
			t.main.viewportOffset = t.main.activeTop()
		}
		t.fullDirty = true
		t.touch()
	}
}

// SetScrollbackLines limits the scrollback to at most n lines (n > 0),
// disables scrollback (n < 0), or reverts to the byte-based limit (n == 0).
func (t *Terminal) SetScrollbackLines(n int) {
	t.main.rows.maxLines = n
	dropped := t.main.rows.pruneScrollback(t.main.rowsN)
	if dropped > 0 {
		if !t.main.viewportFollow {
			t.main.viewportOffset = max(0, t.main.viewportOffset-dropped)
		} else {
			t.main.viewportOffset = t.main.activeTop()
		}
		t.fullDirty = true
		t.touch()
	}
}

// SetTerminfoName sets the name of the terminfo entry the terminal reports
// (XTGETTCAP TN).
func (t *Terminal) SetTerminfoName(name string) { t.terminfoName = name }

// SetDefaultCursor sets the cursor that programs reset to (DECSCUSR 0).
func (t *Terminal) SetDefaultCursor(s CursorStyle, blink bool) {
	t.defaultCursorStyle = s
	t.defaultCursorBlink = blink
	if !t.cursorStyleOverride {
		t.cursorStyle = s
	}
	if !t.cursorBlinkOverride {
		t.cursorBlinking = blink
	}
	t.touch()
}

// Title returns the title programs set (OSC 0, OSC 2).
func (t *Terminal) Title() string { return t.title }

// Pwd returns the working directory the shell reported (OSC 7).
func (t *Terminal) Pwd() string { return t.pwd }

// Mode reports whether a mode is set.
func (t *Terminal) Mode(m Mode) bool { return t.modes.get(m) }

// SetMode sets a mode.
func (t *Terminal) SetMode(m Mode, v bool) {
	if m&ansiModeBit != 0 {
		t.modes.set(m, v)
		return
	}
	t.setDECMode(m, v, false)
}

// SetModeDefault sets a mode, and the value a reset restores.
func (t *Terminal) SetModeDefault(m Mode, v bool) {
	t.modes.setDefault(m, v)
	if m&ansiModeBit == 0 {
		t.setDECMode(m, v, false)
	}
}

// MouseTracking reports whether a program asked for mouse events.
func (t *Terminal) MouseTracking() bool {
	return t.modes.mouseEvent != mouseEventNone
}

// MouseShape returns the pointer shape a program asked for (OSC 22).
func (t *Terminal) MouseShape() int { return t.mouseShape }

func (t *Terminal) effectiveFg() (RGB, bool) {
	if t.hasDynFg {
		return t.dynFg, true
	}
	return t.defFg, t.hasDefFg
}

func (t *Terminal) effectiveBg() (RGB, bool) {
	if t.hasDynBg {
		return t.dynBg, true
	}
	return t.defBg, t.hasDefBg
}

func (t *Terminal) effectiveCursorColor() (RGB, bool) {
	if t.hasDynCursor {
		return t.dynCursor, true
	}
	return t.defCursor, t.hasDefCur
}

func (t *Terminal) effectivePalette(idx int) RGB {
	if t.hasDynPal[idx] {
		return t.dynPalette[idx]
	}
	return t.defPalette[idx]
}

// Colors returns the colors programs see: those they set (OSC 4, 10, 11,
// 12) over the defaults, or with defaults the defaults alone.
func (t *Terminal) Colors(defaults bool) TermColors {
	if defaults {
		return TermColors{
			Foreground:    t.defFg,
			Background:    t.defBg,
			Cursor:        t.defCursor,
			HasForeground: t.hasDefFg,
			HasBackground: t.hasDefBg,
			HasCursor:     t.hasDefCur,
			Palette:       t.defPalette,
		}
	}
	var c TermColors
	c.Foreground, c.HasForeground = t.effectiveFg()
	c.Background, c.HasBackground = t.effectiveBg()
	c.Cursor, c.HasCursor = t.effectiveCursorColor()
	for i := range 256 {
		c.Palette[i] = t.effectivePalette(i)
	}
	return c
}

// AltScreen reports whether the alternate screen shows.
func (t *Terminal) AltScreen() bool { return t.inAlt }

// ScrollbackRows returns how many rows the scrollback holds.
func (t *Terminal) ScrollbackRows() int {
	if t.inAlt {
		return 0
	}
	return t.main.scrollbackRows()
}

// KittyKeyboardFlags returns the flags of the kitty keyboard protocol.
func (t *Terminal) KittyKeyboardFlags() int {
	s := t.active
	if s.kittyLen == 0 {
		return 0
	}
	return int(s.kittyStack[s.kittyLen-1])
}

// ModifyOtherKeys reports whether xterm's modifyOtherKeys mode 2 is on.
func (t *Terminal) ModifyOtherKeys() bool { return t.modifyOtherKeys == 2 }

// Scrollbar returns where the viewport is in the scrollback.
func (t *Terminal) Scrollbar() Scrollbar {
	s := t.active
	return Scrollbar{
		Total:  uint64(s.rows.len()),
		Offset: uint64(s.viewportTop()),
		Len:    uint64(s.rowsN),
	}
}

// AtBottom reports whether the viewport follows the active screen.
func (t *Terminal) AtBottom() bool {
	if t.inAlt {
		return true
	}
	return t.main.viewportFollow || t.main.viewportTop() >= t.main.activeTop()
}

func (t *Terminal) ScrollToTop() {
	if t.inAlt {
		return
	}
	if t.main.activeTop() == 0 {
		t.main.viewportOffset = 0
		t.main.viewportFollow = true
		return
	}
	if t.main.viewportFollow || t.main.viewportOffset != 0 {
		t.main.viewportOffset = 0
		t.main.viewportFollow = false
		t.fullDirty = true
		t.touch()
	}
}

func (t *Terminal) ScrollToBottom() {
	if t.inAlt {
		return
	}
	top := t.main.activeTop()
	if !t.main.viewportFollow || t.main.viewportOffset != top {
		t.main.viewportOffset = top
		t.main.viewportFollow = true
		t.fullDirty = true
		t.touch()
	}
}

func (t *Terminal) ScrollBy(rows int) {
	if t.inAlt || rows == 0 {
		return
	}
	top := t.main.activeTop()
	cur := t.main.viewportTop()
	next := cur + rows
	if next <= 0 {
		next = 0
	}
	if next >= top {
		t.ScrollToBottom()
		return
	}
	t.main.viewportOffset = next
	t.main.viewportFollow = false
	t.fullDirty = true
	t.touch()
}

func (t *Terminal) ScrollToRow(row int) {
	if t.inAlt {
		return
	}
	top := t.main.activeTop()
	if row < 0 {
		row = 0
	}
	if row >= top {
		t.ScrollToBottom()
		return
	}
	if t.main.viewportFollow || t.main.viewportOffset != row {
		t.main.viewportOffset = row
		t.main.viewportFollow = false
		t.fullDirty = true
		t.touch()
	}
}

// CellAt returns the cell at column x of row y of the viewport.
func (t *Terminal) CellAt(x, y int) (GridRef, bool) {
	s := t.active
	if x < 0 || x >= s.cols || y < 0 || y >= s.rowsN {
		return GridRef{}, false
	}
	idx := s.viewportTop() + y
	if idx < 0 || idx >= s.rows.len() {
		return GridRef{}, false
	}
	r := s.rows.at(idx)
	return GridRef{row: r, id: r.id, x: uint16(x), screenID: s.rows.screenID}, true
}

// SetResizePullBack sets whether growing the screen pulls rows back from
// the scrollback.
func (t *Terminal) SetResizePullBack(v bool) { t.resizePullBack = v }

// RowText returns the text of row y of the viewport, and the column of
// each of its runes.
func (t *Terminal) RowText(y int) (text []rune, cols []int) {
	if y < 0 || y >= t.active.rowsN {
		return nil, nil
	}
	text, cols, _, _ = t.LineText(y)
	return text, cols
}

// LineText is RowText for any row the screen holds, the scrollback's too:
// y counts from the first row of the viewport and may be negative. wrap
// reports whether the row soft-wraps into the next, ok whether it exists.
func (t *Terminal) LineText(y int) (text []rune, cols []int, wrap, ok bool) {
	s := t.active
	idx := s.viewportTop() + y
	if idx < 0 || idx >= s.rows.len() {
		return nil, nil, false, false
	}
	r := s.rows.at(idx)
	for x := range s.cols {
		c := r.cells[x]
		w := c.wide()
		if w == SpacerTail || w == SpacerHead {
			continue
		}
		if c.tag() == cellTagGrapheme {
			if gs := r.graphemes[uint16(x)]; len(gs) > 0 {
				for _, ru := range gs {
					text = append(text, ru)
					cols = append(cols, x)
				}
				continue
			}
		}
		cp := rune(0)
		if c.tag() <= cellTagGrapheme {
			cp = c.codepoint()
		}
		if cp == 0 {
			cp = ' '
		}
		text = append(text, cp)
		cols = append(cols, x)
	}
	return text, cols, r.wrap, true
}

// Row returns how row y of the viewport belongs to a shell's prompt, and
// whether it soft-wraps into the next.
func (t *Terminal) Row(y int) (prompt RowPrompt, wrap bool) {
	s := t.active
	if y < 0 || y >= s.rowsN {
		return NoPrompt, false
	}
	idx := s.viewportTop() + y
	if idx < 0 || idx >= s.rows.len() {
		return NoPrompt, false
	}
	r := s.rows.at(idx)
	return r.prompt, r.wrap
}

// Hyperlink returns the URI of the hyperlink (OSC 8) of a cell, or "".
func (t *Terminal) Hyperlink(ref GridRef) string {
	s := t.screenByID(ref.screenID)
	if s == nil {
		return ""
	}
	if _, ok := s.rows.indexOf(ref.row, ref.id); !ok {
		return ""
	}
	if ref.row.links == nil {
		return ""
	}
	return t.hyperlinks.uri(ref.row.links[ref.x])
}

func (t *Terminal) screenByID(id uint8) *screen {
	if id == 0 {
		return &t.main
	}
	if id == 1 {
		return &t.alt
	}
	return nil
}

// ViewportPoint returns the column and the row of the viewport of a cell,
// and reports whether the viewport shows it.
func (t *Terminal) ViewportPoint(ref *GridRef) (x, y int, shown bool) {
	if ref == nil || ref.screenID != t.active.rows.screenID {
		return 0, 0, false
	}
	s := t.active
	idx, ok := s.rows.indexOf(ref.row, ref.id)
	if !ok {
		return 0, 0, false
	}
	vy := idx - s.viewportTop()
	if vy < 0 || vy >= s.rowsN {
		return 0, 0, false
	}
	return int(ref.x), vy, true
}

// ScreenRow returns the row of a cell among those of the screen and its
// scrollback, 0 the oldest, as ScrollToRow takes it.
func (t *Terminal) ScreenRow(ref *GridRef) (int, bool) {
	if ref == nil || ref.screenID != t.active.rows.screenID {
		return 0, false
	}
	idx, ok := t.active.rows.indexOf(ref.row, ref.id)
	return idx, ok
}

// Compress is a no-op in the pure Go implementation since packed 64-bit
// cells keep scrollback compact within memory limits.
func (t *Terminal) Compress() bool { return false }

// Activity returns a token that changes when the terminal's output changes.
func (t *Terminal) Activity() uint64 { return t.activity }

// PasteEvent tells the program what the clipboard offers a paste (mode 5522).
func (t *Terminal) PasteEvent(mimes []string) bool {
	if !t.Mode(ModePasteEvents) || t.effects.ClipboardRead == nil || len(mimes) == 0 {
		return false
	}
	var rnd [24]byte
	_, _ = rand.Read(rnd[:])
	pw := base64.StdEncoding.EncodeToString(rnd[:])
	t.pastePassword = pw

	var listing strings.Builder
	for i, m := range mimes {
		if i > 0 {
			listing.WriteByte(' ')
		}
		listing.WriteString(m)
	}
	listing.WriteByte('\n')

	out := make([]byte, 0, 256)
	out = append(out, "\x1b]5522;type=read:status=OK:pw="...)
	out = append(out, pw...)
	out = append(out, "\x1b\\"...)
	out = append(out, "\x1b]5522;type=read:status=DATA:mime=Lg==:pw="...)
	out = append(out, pw...)
	out = append(out, ';')
	out = base64.StdEncoding.AppendEncode(out, []byte(listing.String()))
	out = append(out, "\x1b\\"...)
	out = append(out, "\x1b]5522;type=read:status=DONE:pw="...)
	out = append(out, pw...)
	out = append(out, "\x1b\\"...)
	t.writePTY(out)
	return true
}
