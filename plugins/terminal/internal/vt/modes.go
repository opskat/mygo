package vt

// Mouse event tracking level.
type mouseEventMode uint8

const (
	mouseEventNone   mouseEventMode = iota
	mouseEventX10                   // mode 9
	mouseEventNormal                // mode 1000
	mouseEventButton                // mode 1002
	mouseEventAny                   // mode 1003
)

// Mouse coordinate encoding format.
type mouseFormatMode uint8

const (
	mouseFormatX10       mouseFormatMode = iota
	mouseFormatUTF8                      // mode 1005
	mouseFormatSGR                       // mode 1006
	mouseFormatURxvt                     // mode 1015
	mouseFormatSGRPixels                 // mode 1016
)

const ansiModeBit Mode = 0x8000

// Known ANSI modes (with ansiModeBit).
const (
	modeInsertMode Mode = ansiModeBit | 4  // IRM
	modeLinefeed   Mode = ansiModeBit | 20 // LNM
)

// Additional DEC private modes.
const (
	modeDECCOLM        Mode = 3
	modeSmoothScroll   Mode = 4
	modeReverseVideo   Mode = 5
	modeOrigin         Mode = 6
	modeMouseX10       Mode = 9
	modeCursorBlink    Mode = 12
	modeReverseWrap    Mode = 45
	modeAltScreen47    Mode = 47
	modeKeypadApp      Mode = 66
	modeBackspaceBS    Mode = 67
	modeLeftRight      Mode = 69
	modeMouseNormal    Mode = 1000
	modeMouseButton    Mode = 1002
	modeMouseAny       Mode = 1003
	modeMouseUTF8      Mode = 1005
	modeMouseSGR       Mode = 1006
	modeMouseURxvt     Mode = 1015
	modeMouseSGRPixels Mode = 1016
	modeNumlockKeypad  Mode = 1035
	modeAltEscPrefix   Mode = 1036
	modeAltSendsEsc    Mode = 1039
	modeAltScreen1047  Mode = 1047
	modeSaveCursor1048 Mode = 1048
	modeAltScreen1049  Mode = 1049
)

type modeSet struct {
	vals     modeBits
	defaults map[Mode]bool
	saved    map[Mode]bool

	mouseEvent  mouseEventMode
	mouseFormat mouseFormatMode
}

func newModeSet() modeSet {
	m := modeSet{
		defaults: make(map[Mode]bool, 32),
		saved:    make(map[Mode]bool, 16),
	}
	m.initDefaults()
	m.reset()
	return m
}

func (m *modeSet) initDefaults() {
	m.defaults[ModeAutowrap] = true
	m.defaults[ModeCursorVisible] = true
	m.defaults[ModeAltScroll] = true
	m.defaults[modeNumlockKeypad] = true
	m.defaults[modeAltEscPrefix] = true
}

func (m *modeSet) reset() {
	m.vals = modeBits{}
	for k, v := range m.defaults {
		m.set(k, v)
	}
	clear(m.saved)
	m.mouseEvent = mouseEventNone
	m.mouseFormat = mouseFormatX10
}

// modeBits holds a bit for every mode: printing asks for some of them for
// each character.
type modeBits struct {
	dec  [128]uint64
	ansi uint64
}

func (b *modeBits) word(md Mode) (*uint64, uint64) {
	if md&ansiModeBit != 0 {
		return &b.ansi, 1 << (md & 63)
	}
	return &b.dec[md>>6&127], 1 << (md & 63)
}

func (m *modeSet) get(md Mode) bool {
	w, bit := m.vals.word(md)
	return *w&bit != 0
}

func (m *modeSet) set(md Mode, v bool) {
	w, bit := m.vals.word(md)
	if v {
		*w |= bit
	} else {
		*w &^= bit
	}
}

func (m *modeSet) setDefault(md Mode, v bool) {
	m.defaults[md] = v
	m.set(md, v)
}

func isRecognizedDECMode(n int) bool {
	switch Mode(n) {
	case ModeCursorKeys, modeDECCOLM, modeSmoothScroll, modeReverseVideo,
		modeOrigin, ModeAutowrap, modeMouseX10, modeCursorBlink,
		ModeCursorVisible, modeReverseWrap, modeAltScreen47, modeKeypadApp,
		modeBackspaceBS, modeLeftRight, modeMouseNormal, modeMouseButton,
		modeMouseAny, ModeFocusEvent, modeMouseUTF8, modeMouseSGR,
		ModeAltScroll, modeMouseURxvt, modeMouseSGRPixels, modeNumlockKeypad,
		modeAltEscPrefix, modeAltSendsEsc, modeAltScreen1047,
		modeSaveCursor1048, modeAltScreen1049, ModeBracketedPaste,
		ModeSyncOutput, ModeGraphemes, ModeColorScheme, ModePasteEvents:
		return true
	}
	return false
}

func isRecognizedANSIMode(n int) bool {
	switch Mode(n) | ansiModeBit {
	case modeInsertMode, modeLinefeed:
		return true
	}
	return false
}

func (t *Terminal) setDECMode(md Mode, val bool, fromVT bool) {
	prev := t.modes.get(md)
	t.modes.set(md, val)

	switch md {
	case modeOrigin:
		t.active.pendingWrap = false
		if val {
			t.active.cursor.x = t.active.marginLeft
			t.active.cursor.y = t.active.marginTop
		} else {
			t.active.cursor.x = 0
			t.active.cursor.y = 0
		}
		t.touch()
	case modeReverseVideo:
		t.fullDirty = true
		t.touch()
	case ModeCursorVisible:
		t.touch()
	case modeCursorBlink:
		t.cursorBlinkOverride = true
		t.cursorBlinking = val
		t.touch()
	case modeLeftRight:
		if !val {
			t.active.marginLeft = 0
			t.active.marginRight = t.cols - 1
		}
	case modeMouseX10:
		if val {
			t.modes.mouseEvent = mouseEventX10
		} else {
			t.modes.mouseEvent = mouseEventNone
		}
	case modeMouseNormal:
		if val {
			t.modes.mouseEvent = mouseEventNormal
		} else {
			t.modes.mouseEvent = mouseEventNone
		}
	case modeMouseButton:
		if val {
			t.modes.mouseEvent = mouseEventButton
		} else {
			t.modes.mouseEvent = mouseEventNone
		}
	case modeMouseAny:
		if val {
			t.modes.mouseEvent = mouseEventAny
		} else {
			t.modes.mouseEvent = mouseEventNone
		}
	case modeMouseUTF8:
		if val {
			t.modes.mouseFormat = mouseFormatUTF8
		} else {
			t.modes.mouseFormat = mouseFormatX10
		}
	case modeMouseSGR:
		if val {
			t.modes.mouseFormat = mouseFormatSGR
		} else {
			t.modes.mouseFormat = mouseFormatX10
		}
	case modeMouseURxvt:
		if val {
			t.modes.mouseFormat = mouseFormatURxvt
		} else {
			t.modes.mouseFormat = mouseFormatX10
		}
	case modeMouseSGRPixels:
		if val {
			t.modes.mouseFormat = mouseFormatSGRPixels
		} else {
			t.modes.mouseFormat = mouseFormatX10
		}
	case modeSaveCursor1048:
		if val {
			t.active.saveCursor()
		} else {
			t.active.restoreCursor(t)
		}
	case modeAltScreen47:
		t.switchAltScreen(val, false, false)
	case modeAltScreen1047:
		t.switchAltScreen(val, false, true)
	case modeAltScreen1049:
		t.switchAltScreen(val, true, true)
	case ModeSyncOutput:
		if fromVT && prev != val && t.effects.RenderHold != nil {
			t.effects.RenderHold(val)
		}
	case ModeColorScheme:
		// Mode 2031: notifications are sent on theme change by embedder.
	}
}

func (t *Terminal) switchAltScreen(enter, saveCursor, clearScreen bool) {
	if enter {
		if t.inAlt {
			if saveCursor {
				t.alt.saveCursor()
			}
			if clearScreen {
				t.alt.clearAll(t.alt.eraseCell(), t.nextDirty())
				t.fullDirty = true
				t.alt.pendingWrap = false
				t.touch()
			}
			return
		}
		if saveCursor {
			t.main.saveCursor()
			t.savedInPrompt = t.inPrompt
		}
		t.inAlt = true
		t.active = &t.alt
		// Clear alt screen to match dimensions and clean cells.
		t.alt.resetGrid(t.cols, t.rows, t.nextDirty())
		if clearScreen {
			t.alt.clearAll(t.alt.eraseCell(), t.nextDirty())
		}
		t.alt.cursor = t.main.cursor
		t.alt.curStyle = t.main.curStyle
		if t.alt.cursor.x >= t.cols {
			t.alt.cursor.x = t.cols - 1
		}
		if t.alt.cursor.y >= t.rows {
			t.alt.cursor.y = t.rows - 1
		}
		t.alt.marginTop = t.main.marginTop
		t.alt.marginBottom = t.main.marginBottom
		t.alt.marginLeft = t.main.marginLeft
		t.alt.marginRight = t.main.marginRight
		t.alt.pendingWrap = t.main.pendingWrap
		t.fullDirty = true
		t.touch()
	} else {
		if !t.inAlt {
			if saveCursor {
				t.main.restoreCursor(t)
				t.touch()
			}
			return
		}
		if clearScreen {
			t.alt.clearAll(t.alt.eraseCell(), t.nextDirty())
		}
		t.main.marginTop = t.alt.marginTop
		t.main.marginBottom = t.alt.marginBottom
		t.main.marginLeft = t.alt.marginLeft
		t.main.marginRight = t.alt.marginRight
		t.inAlt = false
		t.active = &t.main
		if saveCursor {
			t.main.restoreCursor(t)
			t.inPrompt = t.savedInPrompt
		}
		t.fullDirty = true
		t.touch()
	}
}
