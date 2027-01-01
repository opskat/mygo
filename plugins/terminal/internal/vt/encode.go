package vt

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Key is a key by its place on the keyboard (W3C KeyboardEvent.code order).
type Key int32

const (
	KeyUnidentified Key = iota
	KeyBackquote
	KeyBackslash
	KeyBracketLeft
	KeyBracketRight
	KeyComma
	KeyDigit0
	KeyDigit1
	KeyDigit2
	KeyDigit3
	KeyDigit4
	KeyDigit5
	KeyDigit6
	KeyDigit7
	KeyDigit8
	KeyDigit9
	KeyEqual
	KeyIntlBackslash
	KeyIntlRo
	KeyIntlYen
	KeyA
	KeyB
	KeyC
	KeyD
	KeyE
	KeyF
	KeyG
	KeyH
	KeyI
	KeyJ
	KeyK
	KeyL
	KeyM
	KeyN
	KeyO
	KeyP
	KeyQ
	KeyR
	KeyS
	KeyT
	KeyU
	KeyV
	KeyW
	KeyX
	KeyY
	KeyZ
	KeyMinus
	KeyPeriod
	KeyQuote
	KeySemicolon
	KeySlash
	KeyAltLeft
	KeyAltRight
	KeyBackspace
	KeyCapsLock
	KeyContextMenu
	KeyControlLeft
	KeyControlRight
	KeyEnter
	KeyMetaLeft
	KeyMetaRight
	KeyShiftLeft
	KeyShiftRight
	KeySpace
	KeyTab
	KeyConvert
	KeyKanaMode
	KeyNonConvert
	KeyDelete
	KeyEnd
	KeyHelp
	KeyHome
	KeyInsert
	KeyPageDown
	KeyPageUp
	KeyArrowDown
	KeyArrowLeft
	KeyArrowRight
	KeyArrowUp
)

// KeyEscape and the function keys follow the 41 keys of the numpad.
const (
	KeyEscape Key = KeyArrowUp + 1 + 41 + iota
	KeyF1
)

// Mods are modifier keys: Shift, Ctrl, Alt and Super.
type Mods uint16

const (
	ModShift Mods = 1 << iota
	ModCtrl
	ModAlt
	ModSuper
)

// KeyAction is what happened to a key.
type KeyAction int32

const (
	KeyRelease KeyAction = iota
	KeyPress
	KeyRepeat
)

// KeyEvent is a key to encode for the program.
type KeyEvent struct {
	Action    KeyAction
	Key       Key
	Mods      Mods
	Consumed  Mods
	Text      string
	Unshifted rune
	Composing bool
}

// Kitty keyboard protocol flag bits.
const (
	kittyDisambiguate = 1 << 0
	kittyReportEvents = 1 << 1
	kittyReportAlt    = 1 << 2
	kittyReportAll    = 1 << 3
	kittyReportText   = 1 << 4
)

// KeyEncoder encodes keys as the terminal's modes ask: legacy sequences,
// xterm's modifyOtherKeys or the Kitty keyboard protocol.
type KeyEncoder struct {
	cursorApp       bool
	keypadApp       bool
	backspaceBS     bool
	altEscPrefix    bool
	optionAsAlt     bool
	modifyOtherKeys uint8
	kittyFlags      uint8
	buf             []byte
}

// NewKeyEncoder makes a key encoder.
func NewKeyEncoder() (*KeyEncoder, error) {
	return &KeyEncoder{altEscPrefix: true}, nil
}

// Free frees the encoder.
func (e *KeyEncoder) Free() { *e = KeyEncoder{} }

// Sync takes the terminal's modes, and whether Option is Alt on macOS.
func (e *KeyEncoder) Sync(t *Terminal, optionAsAlt bool) {
	e.cursorApp = t.Mode(ModeCursorKeys)
	e.keypadApp = t.Mode(modeKeypadApp)
	e.backspaceBS = t.Mode(modeBackspaceBS)
	e.altEscPrefix = t.Mode(modeAltEscPrefix) || t.Mode(modeAltSendsEsc)
	e.optionAsAlt = optionAsAlt
	e.modifyOtherKeys = t.modifyOtherKeys
	e.kittyFlags = uint8(t.KittyKeyboardFlags())
}

// Encode returns the bytes the program reads for k, valid until the next
// call; nil for keys that send nothing.
func (e *KeyEncoder) Encode(k KeyEvent) []byte {
	if k.Composing {
		return nil
	}
	// Modifier-only keys emit nothing unless Kitty report_all_keys is active.
	if isModifierKey(k.Key) {
		if e.kittyFlags&kittyReportAll == 0 {
			return nil
		}
		if k.Action == KeyRelease && e.kittyFlags&kittyReportEvents == 0 {
			return nil
		}
		return e.encodeKitty(k)
	}

	if e.kittyFlags != 0 {
		if k.Action == KeyRelease && e.kittyFlags&kittyReportEvents == 0 {
			return nil
		}
		return e.encodeKitty(k)
	}

	// Legacy & modifyOtherKeys only encode press and repeat.
	if k.Action == KeyRelease {
		return nil
	}
	return e.encodeLegacy(k)
}

func isModifierKey(k Key) bool {
	switch k {
	case KeyShiftLeft, KeyShiftRight, KeyControlLeft, KeyControlRight,
		KeyAltLeft, KeyAltRight, KeyMetaLeft, KeyMetaRight, KeyCapsLock:
		return true
	}
	return false
}

func modParam(m Mods) int {
	v := 0
	if m&ModShift != 0 {
		v |= 1
	}
	if m&ModAlt != 0 {
		v |= 2
	}
	if m&ModCtrl != 0 {
		v |= 4
	}
	if m&ModSuper != 0 {
		v |= 8
	}
	return v + 1
}

type funcKeySpec struct {
	code      int  // tilde number or CSI/SS3 number
	final     byte // 'A','B','C','D','H','F','P','Q','R','S','~'
	ss3       bool // uses SS3 (ESC O) when unmodified (or in cursorApp mode)
	cursorKey bool // uses SS3 when cursorApp && unmodified
	kittyNum  int  // kitty functional key codepoint when using CSI u
}

func funcKey(k Key) (funcKeySpec, bool) {
	switch k {
	case KeyArrowUp:
		return funcKeySpec{1, 'A', false, true, 0}, true
	case KeyArrowDown:
		return funcKeySpec{1, 'B', false, true, 0}, true
	case KeyArrowRight:
		return funcKeySpec{1, 'C', false, true, 0}, true
	case KeyArrowLeft:
		return funcKeySpec{1, 'D', false, true, 0}, true
	case KeyHome:
		return funcKeySpec{1, 'H', false, true, 0}, true
	case KeyEnd:
		return funcKeySpec{1, 'F', false, true, 0}, true
	case KeyInsert:
		return funcKeySpec{2, '~', false, false, 0}, true
	case KeyDelete:
		return funcKeySpec{3, '~', false, false, 0}, true
	case KeyPageUp:
		return funcKeySpec{5, '~', false, false, 0}, true
	case KeyPageDown:
		return funcKeySpec{6, '~', false, false, 0}, true
	case KeyF1:
		return funcKeySpec{1, 'P', true, false, 0}, true
	case KeyF1 + 1:
		return funcKeySpec{1, 'Q', true, false, 0}, true
	case KeyF1 + 2:
		return funcKeySpec{1, 'R', true, false, 0}, true
	case KeyF1 + 3:
		return funcKeySpec{1, 'S', true, false, 0}, true
	case KeyF1 + 4:
		return funcKeySpec{15, '~', false, false, 0}, true
	case KeyF1 + 5:
		return funcKeySpec{17, '~', false, false, 0}, true
	case KeyF1 + 6:
		return funcKeySpec{18, '~', false, false, 0}, true
	case KeyF1 + 7:
		return funcKeySpec{19, '~', false, false, 0}, true
	case KeyF1 + 8:
		return funcKeySpec{20, '~', false, false, 0}, true
	case KeyF1 + 9:
		return funcKeySpec{21, '~', false, false, 0}, true
	case KeyF1 + 10:
		return funcKeySpec{23, '~', false, false, 0}, true
	case KeyF1 + 11:
		return funcKeySpec{24, '~', false, false, 0}, true
	}
	return funcKeySpec{}, false
}

func (e *KeyEncoder) encodeLegacy(k KeyEvent) []byte {
	e.buf = e.buf[:0]
	mods := k.Mods

	// Functional keys (arrows, home/end, insert/delete, page up/down, F1-F12).
	if spec, ok := funcKey(k.Key); ok {
		if mods == 0 {
			if spec.ss3 || (spec.cursorKey && e.cursorApp) {
				e.buf = append(e.buf, 0x1B, 'O', spec.final)
				return e.buf
			}
			if spec.final == '~' {
				e.buf = fmt.Appendf(e.buf, "\x1b[%d~", spec.code)
				return e.buf
			}
			e.buf = append(e.buf, 0x1B, '[', spec.final)
			return e.buf
		}
		mp := modParam(mods)
		e.buf = fmt.Appendf(e.buf, "\x1b[%d;%d%c", spec.code, mp, spec.final)
		return e.buf
	}

	// Special keys: Enter, Tab, Backspace, Escape.
	switch k.Key {
	case KeyEscape:
		if mods&ModAlt != 0 && e.altEscPrefix {
			e.buf = append(e.buf, 0x1B, 0x1B)
			return e.buf
		}
		e.buf = append(e.buf, 0x1B)
		return e.buf

	case KeyEnter:
		if mods == ModShift {
			// Ghostty encodes Shift+Enter as CSI 27;2;13~ even in legacy mode.
			e.buf = append(e.buf, "\x1b[27;2;13~"...)
			return e.buf
		}
		if e.modifyOtherKeys == 2 && mods != 0 {
			e.buf = fmt.Appendf(e.buf, "\x1b[27;%d;13~", modParam(mods))
			return e.buf
		}
		if mods&ModAlt != 0 && e.altEscPrefix {
			e.buf = append(e.buf, 0x1B, '\r')
			return e.buf
		}
		e.buf = append(e.buf, '\r')
		return e.buf

	case KeyTab:
		if e.modifyOtherKeys == 2 && mods != 0 {
			e.buf = fmt.Appendf(e.buf, "\x1b[27;%d;9~", modParam(mods))
			return e.buf
		}
		if mods == ModShift {
			e.buf = append(e.buf, "\x1b[Z"...)
			return e.buf
		}
		if mods&ModAlt != 0 && e.altEscPrefix {
			e.buf = append(e.buf, 0x1B, '\t')
			return e.buf
		}
		e.buf = append(e.buf, '\t')
		return e.buf

	case KeyBackspace:
		bs := byte(0x7F)
		if e.backspaceBS {
			bs = 0x08
		}
		if mods&ModCtrl != 0 {
			if bs == 0x7F {
				bs = 0x08
			} else {
				bs = 0x7F
			}
		}
		if mods&ModAlt != 0 && e.altEscPrefix {
			e.buf = append(e.buf, 0x1B, bs)
			return e.buf
		}
		e.buf = append(e.buf, bs)
		return e.buf
	}

	// modifyOtherKeys mode 2 for modified keys carrying text (unless Alt is
	// left to type characters when optionAsAlt is false).
	if e.modifyOtherKeys == 2 && mods != 0 && k.Text != "" {
		if mods == ModAlt && !e.optionAsAlt {
			// Option types its character rather than acting as Alt.
		} else if r, _ := utf8.DecodeRuneInString(k.Text); r != utf8.RuneError && r > 0 {
			e.buf = fmt.Appendf(e.buf, "\x1b[27;%d;%d~", modParam(mods), r)
			return e.buf
		}
	}

	// Ctrl combinations.
	if mods&ModCtrl != 0 {
		base := k.Unshifted
		if base == 0 && k.Key >= KeyA && k.Key <= KeyZ {
			base = 'a' + rune(k.Key-KeyA)
		}
		if base == 0 && k.Key == KeySpace {
			base = ' '
		}
		if ctrl, ok := ctrlByte(base); ok {
			if mods&ModAlt != 0 && e.altEscPrefix {
				e.buf = append(e.buf, 0x1B, ctrl)
				return e.buf
			}
			e.buf = append(e.buf, ctrl)
			return e.buf
		}
	}

	// Alt + printable character.
	if mods&ModAlt != 0 && mods&ModCtrl == 0 {
		if e.optionAsAlt && e.altEscPrefix {
			if k.Text != "" && (k.Consumed&ModAlt == 0) {
				e.buf = append(e.buf, 0x1B)
				e.buf = append(e.buf, k.Text...)
				return e.buf
			}
			if k.Unshifted > 0 {
				e.buf = append(e.buf, 0x1B)
				e.buf = utf8.AppendRune(e.buf, k.Unshifted)
				return e.buf
			}
		}
		// When optionAsAlt is false, send the text directly if present.
		if k.Text != "" {
			e.buf = append(e.buf, k.Text...)
			return e.buf
		}
		if e.altEscPrefix && k.Unshifted > 0 {
			e.buf = append(e.buf, 0x1B)
			e.buf = utf8.AppendRune(e.buf, k.Unshifted)
			return e.buf
		}
		return nil
	}

	// Plain text.
	if k.Text != "" {
		e.buf = append(e.buf, k.Text...)
		return e.buf
	}
	return nil
}

func ctrlByte(r rune) (byte, bool) {
	switch {
	case r >= 'a' && r <= 'z':
		return byte(r-'a') + 1, true
	case r >= 'A' && r <= 'Z':
		return byte(r-'A') + 1, true
	case r == ' ' || r == '@' || r == '2':
		return 0x00, true
	case r == '[' || r == '3':
		return 0x1B, true
	case r == '\\' || r == '4':
		return 0x1C, true
	case r == ']' || r == '5':
		return 0x1D, true
	case r == '^' || r == '6':
		return 0x1E, true
	case r == '_' || r == '/' || r == '7':
		return 0x1F, true
	case r == '?' || r == '8':
		return 0x7F, true
	}
	return 0, false
}

func kittyModKeyCode(k Key) int {
	switch k {
	case KeyShiftLeft:
		return 57441
	case KeyControlLeft:
		return 57442
	case KeyAltLeft:
		return 57443
	case KeyMetaLeft:
		return 57444
	case KeyShiftRight:
		return 57447
	case KeyControlRight:
		return 57448
	case KeyAltRight:
		return 57449
	case KeyMetaRight:
		return 57450
	case KeyCapsLock:
		return 57358
	}
	return 0
}

func (e *KeyEncoder) encodeKitty(k KeyEvent) []byte {
	e.buf = e.buf[:0]
	flags := e.kittyFlags
	reportEvents := flags&kittyReportEvents != 0
	reportAlt := flags&kittyReportAlt != 0
	reportAll := flags&kittyReportAll != 0
	reportText := flags&kittyReportText != 0

	eventType := 1
	if k.Action == KeyRepeat {
		eventType = 2
	} else if k.Action == KeyRelease {
		eventType = 3
	}
	needEvent := reportEvents && eventType != 1

	// Functional keys (arrows, home, end, insert, delete, pgup, pgdn, F1-F12).
	if spec, ok := funcKey(k.Key); ok {
		if reportEvents && spec.final != '~' {
			mp := modParam(k.Mods)
			e.buf = fmt.Appendf(e.buf, "\x1b[%d;%d:%d%c", spec.code, mp, eventType, spec.final)
			return e.buf
		}
		if k.Mods == 0 && !needEvent {
			if spec.ss3 {
				// Kitty disambiguate uses CSI P/Q/R/S for F1-F4 instead of SS3.
				e.buf = append(e.buf, 0x1B, '[', spec.final)
				return e.buf
			}
			if spec.cursorKey && e.cursorApp {
				e.buf = append(e.buf, 0x1B, 'O', spec.final)
				return e.buf
			}
			if spec.final == '~' {
				e.buf = fmt.Appendf(e.buf, "\x1b[%d~", spec.code)
				return e.buf
			}
			e.buf = append(e.buf, 0x1B, '[', spec.final)
			return e.buf
		}
		mp := modParam(k.Mods)
		if needEvent {
			e.buf = fmt.Appendf(e.buf, "\x1b[%d;%d:%d%c", spec.code, mp, eventType, spec.final)
		} else {
			e.buf = fmt.Appendf(e.buf, "\x1b[%d;%d%c", spec.code, mp, spec.final)
		}
		return e.buf
	}

	// Determine Unicode key codepoint for CSI u.
	cp := int(k.Unshifted)
	isSpecial := false
	switch k.Key {
	case KeyEscape:
		cp = 27
		isSpecial = true
	case KeyEnter:
		cp = 13
		isSpecial = true
	case KeyTab:
		cp = 9
		isSpecial = true
	case KeyBackspace:
		cp = 127
		isSpecial = true
	default:
		if mc := kittyModKeyCode(k.Key); mc != 0 {
			cp = mc
			isSpecial = true
		} else if cp == 0 {
			if k.Key >= KeyA && k.Key <= KeyZ {
				cp = int('a' + rune(k.Key-KeyA))
			} else if k.Key >= KeyDigit0 && k.Key <= KeyDigit9 {
				cp = int('0' + rune(k.Key-KeyDigit0))
			} else if k.Key == KeySpace {
				cp = ' '
			}
		}
	}

	// When only disambiguate (not reportAll) is enabled:
	if !reportAll && k.Action != KeyRelease {
		switch k.Key {
		case KeyEnter:
			if k.Mods == 0 && !needEvent {
				e.buf = append(e.buf, '\r')
				return e.buf
			}
		case KeyTab:
			if k.Mods == 0 && !needEvent {
				e.buf = append(e.buf, '\t')
				return e.buf
			}
		case KeyBackspace:
			if k.Mods == 0 && !needEvent {
				if e.backspaceBS {
					e.buf = append(e.buf, 0x08)
				} else {
					e.buf = append(e.buf, 0x7F)
				}
				return e.buf
			}
		case KeyEscape:
			// Disambiguate encodes Escape as CSI 27 u.
		default:
			// Printable text without Ctrl/Alt/Super goes as plain UTF-8 (including repeat).
			effMods := k.Mods &^ k.Consumed
			if effMods == 0 && k.Text != "" {
				e.buf = append(e.buf, k.Text...)
				return e.buf
			}
		}
	}

	if cp == 0 {
		if k.Text != "" && k.Action != KeyRelease {
			e.buf = append(e.buf, k.Text...)
			return e.buf
		}
		return nil
	}

	// Format CSI key[:shifted] [; mod[:event]] [; text_cps] u
	e.buf = append(e.buf, "\x1b["...)
	e.buf = strconv.AppendInt(e.buf, int64(cp), 10)

	// Alternate shifted key (report_alternates).
	if reportAlt && !isSpecial && k.Mods&ModShift != 0 && k.Text != "" {
		if r, sz := utf8.DecodeRuneInString(k.Text); r != utf8.RuneError && sz == len(k.Text) && int(r) != cp {
			e.buf = append(e.buf, ':')
			e.buf = strconv.AppendInt(e.buf, int64(r), 10)
		}
	}

	// Associated text codepoints (report_text, only on press/repeat, not special
	// keys, and not when Alt acts as Alt via optionAsAlt).
	var textCPs []rune
	suppressAltText := e.optionAsAlt && k.Mods&ModAlt != 0 && k.Consumed&ModAlt == 0
	if reportText && !isSpecial && !suppressAltText && k.Action != KeyRelease && k.Text != "" {
		for _, r := range k.Text {
			if r >= 0x20 && r != 0x7F {
				textCPs = append(textCPs, r)
			}
		}
	}

	mp := modParam(k.Mods)
	hasMod := mp > 1 || needEvent
	if hasMod || len(textCPs) > 0 {
		e.buf = append(e.buf, ';')
		if hasMod {
			e.buf = strconv.AppendInt(e.buf, int64(mp), 10)
			if needEvent {
				e.buf = append(e.buf, ':')
				e.buf = strconv.AppendInt(e.buf, int64(eventType), 10)
			}
		}
	}
	if len(textCPs) > 0 {
		e.buf = append(e.buf, ';')
		for i, r := range textCPs {
			if i > 0 {
				e.buf = append(e.buf, ':')
			}
			e.buf = strconv.AppendInt(e.buf, int64(r), 10)
		}
	}
	e.buf = append(e.buf, 'u')
	return e.buf
}

// MouseAction is what the pointer did.
type MouseAction int32

const (
	MousePress MouseAction = iota
	MouseRelease
	MouseMotion
)

// Mouse buttons.
const (
	ButtonNone   = 0
	ButtonLeft   = 1
	ButtonRight  = 2
	ButtonMiddle = 3
	WheelUp      = 4
	WheelDown    = 5
	WheelLeft    = 6
	WheelRight   = 7
)

// MouseEncoder encodes pointer events in the format and for the events the
// program asked for.
type MouseEncoder struct {
	eventMode  mouseEventMode
	formatMode mouseFormatMode
	width      int
	height     int
	cellWidth  int
	cellHeight int
	padLeft    int
	padTop     int
	pressed    bool

	hasLast   bool
	lastCellX int
	lastCellY int
	buf       []byte
}

// NewMouseEncoder makes a mouse encoder.
func NewMouseEncoder() (*MouseEncoder, error) {
	return &MouseEncoder{cellWidth: 1, cellHeight: 1}, nil
}

// Free frees the encoder.
func (m *MouseEncoder) Free() { *m = MouseEncoder{} }

// Sync takes the terminal's mouse modes, the geometry of the screen in
// pixels, and whether a button is held.
func (m *MouseEncoder) Sync(t *Terminal, width, height, cellWidth, cellHeight, padLeft, padTop int, pressed bool) {
	m.eventMode = t.modes.mouseEvent
	m.formatMode = t.modes.mouseFormat
	m.width = max(width, 1)
	m.height = max(height, 1)
	m.cellWidth = max(cellWidth, 1)
	m.cellHeight = max(cellHeight, 1)
	m.padLeft = max(padLeft, 0)
	m.padTop = max(padTop, 0)
	m.pressed = pressed
}

// Encode returns the bytes the program reads for a pointer event at x, y pixels.
func (m *MouseEncoder) Encode(action MouseAction, button int, mods Mods, x, y float32) []byte {
	if m.eventMode == mouseEventNone {
		return nil
	}
	switch m.eventMode {
	case mouseEventX10:
		if action != MousePress || button < ButtonLeft || button > ButtonMiddle {
			return nil
		}
		mods = 0
	case mouseEventNormal:
		if action == MouseMotion {
			return nil
		}
	case mouseEventButton:
		if action == MouseMotion && !m.pressed && button == ButtonNone {
			return nil
		}
	case mouseEventAny:
		// All events reported.
	}

	// Compute coordinates (pixels relative to grid padding, and 0-based cell).
	px := int(math.Floor(float64(x))) - m.padLeft
	py := int(math.Floor(float64(y))) - m.padTop
	if px < 0 {
		px = 0
	}
	if py < 0 {
		py = 0
	}
	cellX := px / m.cellWidth
	cellY := py / m.cellHeight

	// Deduplicate motion events within the same cell (except pixel mode).
	if action == MouseMotion {
		if m.formatMode == mouseFormatSGRPixels {
			if m.hasLast && m.lastCellX == px && m.lastCellY == py {
				return nil
			}
			m.hasLast, m.lastCellX, m.lastCellY = true, px, py
		} else {
			if m.hasLast && m.lastCellX == cellX && m.lastCellY == cellY {
				return nil
			}
			m.hasLast, m.lastCellX, m.lastCellY = true, cellX, cellY
		}
	} else {
		m.hasLast = false
	}

	cb := mouseButtonCode(action, button, m.formatMode == mouseFormatSGR || m.formatMode == mouseFormatSGRPixels)
	if cb < 0 {
		return nil
	}
	if action == MouseMotion {
		cb |= 32
	}
	if mods&ModShift != 0 {
		cb |= 4
	}
	if mods&ModAlt != 0 {
		cb |= 8
	}
	if mods&ModCtrl != 0 {
		cb |= 16
	}

	m.buf = m.buf[:0]
	switch m.formatMode {
	case mouseFormatX10:
		cx := cellX + 1
		cy := cellY + 1
		if cx > 223 || cy > 223 {
			return nil
		}
		m.buf = append(m.buf, 0x1B, '[', 'M', byte(cb+32), byte(cx+32), byte(cy+32))

	case mouseFormatUTF8:
		cx := cellX + 1
		cy := cellY + 1
		if cx > 2015 || cy > 2015 {
			return nil
		}
		m.buf = append(m.buf, 0x1B, '[', 'M')
		m.buf = utf8.AppendRune(m.buf, rune(cb+32))
		m.buf = utf8.AppendRune(m.buf, rune(cx+32))
		m.buf = utf8.AppendRune(m.buf, rune(cy+32))

	case mouseFormatSGR:
		final := byte('M')
		if action == MouseRelease {
			final = 'm'
		}
		m.buf = fmt.Appendf(m.buf, "\x1b[<%d;%d;%d%c", cb, cellX+1, cellY+1, final)

	case mouseFormatURxvt:
		m.buf = fmt.Appendf(m.buf, "\x1b[%d;%d;%dM", cb+32, cellX+1, cellY+1)

	case mouseFormatSGRPixels:
		final := byte('M')
		if action == MouseRelease {
			final = 'm'
		}
		m.buf = fmt.Appendf(m.buf, "\x1b[<%d;%d;%d%c", cb, px, py, final)
	}
	return m.buf
}

func mouseButtonCode(action MouseAction, button int, sgr bool) int {
	if action == MouseRelease && !sgr {
		return 3
	}
	switch button {
	case ButtonNone:
		if action == MouseMotion {
			return 3
		}
		return -1
	case ButtonLeft:
		return 0
	case ButtonMiddle:
		return 1
	case ButtonRight:
		return 2
	case WheelUp:
		return 64
	case WheelDown:
		return 65
	case WheelLeft:
		return 66
	case WheelRight:
		return 67
	}
	return -1
}

// EncodeFocus returns the report of the terminal gaining or losing focus (mode 1004).
func EncodeFocus(gained bool) []byte {
	if gained {
		return []byte("\x1b[I")
	}
	return []byte("\x1b[O")
}

// EncodePaste returns text as the program reads a paste: bracketed (mode
// 2004), or with newlines as carriage returns, and without control
// characters that could break out of bracketed paste or inject escapes.
func EncodePaste(text string, bracketed bool) []byte {
	if len(text) == 0 {
		return nil
	}
	out := make([]byte, 0, len(text)+16)
	if bracketed {
		out = append(out, "\x1b[200~"...)
	}
	for i := 0; i < len(text); i++ {
		b := text[i]
		switch b {
		case 0x1B, 0x00, 0x08:
			// Strip ESC, NUL, BS by replacing with space (matching libghostty-vt).
			out = append(out, ' ')
		case '\n':
			if bracketed {
				out = append(out, '\n')
			} else {
				out = append(out, '\r')
			}
		default:
			out = append(out, b)
		}
	}
	if bracketed {
		out = append(out, "\x1b[201~"...)
	}
	return out
}

// PasteIsSafe reports whether pasting text cannot run a command by itself.
func PasteIsSafe(text string) bool {
	return !strings.ContainsAny(text, "\n\r") && !strings.Contains(text, "\x1b[201~")
}
