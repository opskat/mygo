package vt

import (
	"fmt"
	"strconv"
	"strings"
)

func (t *Terminal) escDispatch(interm []byte, final byte) {
	s := t.active
	if len(interm) == 0 {
		switch final {
		case '7': // DECSC
			s.saveCursor()
		case '8': // DECRC
			s.restoreCursor(t)
			t.touch()
		case 'D': // IND
			s.pendingWrap = false
			s.linefeed(t, false)
			t.touch()
		case 'E': // NEL
			s.pendingWrap = false
			s.cursor.x = s.marginLeft
			s.linefeed(t, false)
			t.touch()
		case 'H': // HTS
			if s.cursor.x >= 0 && s.cursor.x < len(s.tabstops) {
				s.tabstops[s.cursor.x] = true
			}
		case 'M': // RI (reverse index)
			if s.cursor.y == s.marginTop {
				s.scrollDown(t, 1, s.marginTop, s.marginBottom)
			} else {
				s.pendingWrap = false
				s.cursor.y = max(s.cursor.y-1, 0)
			}
			t.touch()
		case 'N': // SS2
			s.cursor.singleShift = 2
		case 'O': // SS3
			s.cursor.singleShift = 3
		case 'c': // RIS
			t.Reset()
		case '=': // DECPAM
			t.modes.set(modeKeypadApp, true)
		case '>': // DECPNM
			t.modes.set(modeKeypadApp, false)
		}
		return
	}

	if len(interm) == 1 {
		switch interm[0] {
		case '#':
			if final == '8' { // DECALN
				dirty := t.nextDirty()
				for y := range s.rowsN {
					r := s.activeRow(y)
					for x := range s.cols {
						r.setCell(x, makeCodepointCell('E', 0, Narrow, false, false), 0, dirty)
					}
					r.wrap = false
					r.wrapCont = false
				}
				s.cursor.x = 0
				s.cursor.y = 0
				s.pendingWrap = false
				s.resetMargins(s.cols, s.rowsN)
				t.fullDirty = true
				t.touch()
			}
		case '(', ')', '*', '+':
			slot := int(interm[0] - '(')
			if slot >= 0 && slot < 4 {
				switch final {
				case '0':
					s.cursor.g[slot] = charsetDECGraphics
				case 'A':
					s.cursor.g[slot] = charsetUK
				default:
					s.cursor.g[slot] = charsetASCII
				}
			}
		}
	}
}

func paramOr(params []csiParam, idx, def int) int {
	if idx < len(params) && params[idx].has && params[idx].val > 0 {
		return params[idx].val
	}
	return def
}

func paramOrExplicitZero(params []csiParam, idx, def int) int {
	if idx < len(params) && params[idx].has {
		return params[idx].val
	}
	return def
}

func paramZero(params []csiParam, idx int) int {
	if idx < len(params) && params[idx].has {
		return params[idx].val
	}
	return 0
}

func (t *Terminal) csiDispatch(priv byte, params []csiParam, interm []byte, final byte) {
	s := t.active

	// Handle sequences with intermediate bytes first.
	if len(interm) > 0 {
		t.csiIntermDispatch(priv, params, interm, final)
		return
	}

	// Handle private-marker sequences (< = > ?).
	if priv != 0 {
		t.csiPrivateDispatch(priv, params, final)
		return
	}

	switch final {
	case '@': // ICH - Insert Blank Characters
		s.insertBlanks(t, paramOr(params, 0, 1))
		t.touch()

	case 'A': // CUU - Cursor Up
		n := paramOr(params, 0, 1)
		s.pendingWrap = false
		top := 0
		if s.cursor.y >= s.marginTop {
			top = s.marginTop
		}
		s.cursor.y = max(top, s.cursor.y-n)
		t.touch()

	case 'B', 'e': // CUD / VPR - Cursor Down
		n := paramOr(params, 0, 1)
		s.pendingWrap = false
		bot := s.rowsN - 1
		if s.cursor.y <= s.marginBottom {
			bot = s.marginBottom
		}
		s.cursor.y = min(bot, s.cursor.y+n)
		t.touch()

	case 'C', 'a': // CUF / HPR - Cursor Forward
		n := paramOr(params, 0, 1)
		s.pendingWrap = false
		right := s.cols - 1
		if s.cursor.x <= s.marginRight {
			right = s.marginRight
		}
		s.cursor.x = min(right, s.cursor.x+n)
		t.touch()

	case 'D': // CUB - Cursor Backward
		n := paramOr(params, 0, 1)
		s.pendingWrap = false
		left := 0
		if s.cursor.x >= s.marginLeft {
			left = s.marginLeft
		}
		s.cursor.x = max(left, s.cursor.x-n)
		t.touch()

	case 'E': // CNL - Cursor Next Line
		n := paramOr(params, 0, 1)
		s.pendingWrap = false
		bot := s.rowsN - 1
		if s.cursor.y <= s.marginBottom {
			bot = s.marginBottom
		}
		s.cursor.y = min(bot, s.cursor.y+n)
		s.cursor.x = s.marginLeft
		t.touch()

	case 'F': // CPL - Cursor Preceding Line
		n := paramOr(params, 0, 1)
		s.pendingWrap = false
		top := 0
		if s.cursor.y >= s.marginTop {
			top = s.marginTop
		}
		s.cursor.y = max(top, s.cursor.y-n)
		s.cursor.x = s.marginLeft
		t.touch()

	case 'G', '`': // CHA / HPA - Cursor Horizontal Absolute
		col := paramOr(params, 0, 1) - 1
		s.pendingWrap = false
		if t.modes.get(modeOrigin) {
			col += s.marginLeft
			s.cursor.x = min(max(col, s.marginLeft), s.marginRight)
		} else {
			s.cursor.x = min(max(col, 0), s.cols-1)
		}
		t.touch()

	case 'H', 'f': // CUP / HVP - Cursor Position
		row := paramOr(params, 0, 1) - 1
		col := paramOr(params, 1, 1) - 1
		s.pendingWrap = false
		if t.modes.get(modeOrigin) {
			row += s.marginTop
			col += s.marginLeft
			s.cursor.y = min(max(row, s.marginTop), s.marginBottom)
			s.cursor.x = min(max(col, s.marginLeft), s.marginRight)
		} else {
			s.cursor.y = min(max(row, 0), s.rowsN-1)
			s.cursor.x = min(max(col, 0), s.cols-1)
		}
		t.touch()

	case 'I': // CHT - Cursor Forward Tabulation
		n := paramOr(params, 0, 1)
		s.pendingWrap = false
		for range min(n, s.cols) {
			x := s.cursor.x + 1
			for x < s.cols-1 && x < len(s.tabstops) && !s.tabstops[x] {
				x++
			}
			s.cursor.x = min(x, s.cols-1)
		}
		t.touch()

	case 'J': // ED - Erase in Display
		mode := paramZero(params, 0)
		t.eraseDisplay(mode)

	case 'K': // EL - Erase in Line
		mode := paramZero(params, 0)
		t.eraseLine(mode)

	case 'L': // IL - Insert Lines
		if n := paramOrExplicitZero(params, 0, 1); n > 0 && s.cursor.y >= s.marginTop && s.cursor.y <= s.marginBottom {
			s.pendingWrap = false
			s.cursor.x = s.marginLeft
			s.scrollDown(t, n, s.cursor.y, s.marginBottom)
			t.touch()
		}

	case 'M': // DL - Delete Lines
		if n := paramOrExplicitZero(params, 0, 1); n > 0 && s.cursor.y >= s.marginTop && s.cursor.y <= s.marginBottom {
			s.pendingWrap = false
			s.cursor.x = s.marginLeft
			s.scrollUp(t, n, s.cursor.y, s.marginBottom, false, true)
			t.touch()
		}

	case 'P': // DCH - Delete Characters
		if n := paramOrExplicitZero(params, 0, 1); n > 0 {
			s.deleteChars(t, n)
			t.touch()
		}

	case 'S': // SU - Scroll Up
		if n := paramOrExplicitZero(params, 0, 1); n > 0 {
			n = min(n, s.marginBottom-s.marginTop+1) // more only adds blank rows to the scrollback
			clearWrap := s.marginTop > 0 || (t.inAlt && s.marginBottom < s.rowsN-1)
			s.scrollUp(t, n, s.marginTop, s.marginBottom, !t.inAlt && s.marginTop == 0, clearWrap)
			t.touch()
		}

	case 'T': // SD - Scroll Down
		if len(params) <= 1 {
			if n := paramOrExplicitZero(params, 0, 1); n > 0 {
				s.scrollDown(t, n, s.marginTop, s.marginBottom)
				t.touch()
			}
		}

	case 'X': // ECH - Erase Characters
		n := paramOr(params, 0, 1)
		dirty := t.nextDirty()
		s.pendingWrap = false
		r := s.activeRow(s.cursor.y)
		end := min(s.cursor.x+n, s.cols)
		erase := s.eraseCell()
		s.clearSpacerAbove(erase, dirty)
		r.clearWideRangeOverlap(s.cursor.x, end, erase, dirty)
		r.clearRange(s.cursor.x, end, erase, dirty)
		if len(r.cells) > 0 && r.cells[len(r.cells)-1].wide() == SpacerHead {
			r.setCell(len(r.cells)-1, erase, 0, dirty)
		}
		r.wrap = false
		if s.cursor.y+1 < s.rowsN {
			s.activeRow(s.cursor.y + 1).wrapCont = false
		}
		t.touch()

	case 'Z': // CBT - Cursor Backward Tabulation
		n := paramOr(params, 0, 1)
		s.pendingWrap = false
		for range n {
			x := s.cursor.x - 1
			for x > 0 && x < len(s.tabstops) && !s.tabstops[x] {
				x--
			}
			s.cursor.x = max(x, 0)
		}
		t.touch()

	case 'b': // REP - Repeat Preceding Graphic Character
		if s.lastPrinted != 0 {
			n := min(paramOr(params, 0, 1), s.cols*s.rowsN)
			ch := s.lastPrinted
			for range n {
				t.printRune(ch)
			}
		}

	case 'c': // DA1 - Primary Device Attributes
		if paramZero(params, 0) == 0 {
			t.writePTY([]byte("\x1b[?62;22c"))
		}

	case 'd': // VPA - Vertical Position Absolute
		row := paramOr(params, 0, 1) - 1
		s.pendingWrap = false
		if t.modes.get(modeOrigin) {
			row += s.marginTop
			s.cursor.y = min(max(row, s.marginTop), s.marginBottom)
		} else {
			s.cursor.y = min(max(row, 0), s.rowsN-1)
		}
		t.touch()

	case 'g': // TBC - Tab Clear
		switch paramZero(params, 0) {
		case 0:
			if s.cursor.x >= 0 && s.cursor.x < len(s.tabstops) {
				s.tabstops[s.cursor.x] = false
			}
		case 3:
			clear(s.tabstops)
		}

	case 'h': // SM - Set ANSI Mode
		for _, p := range params {
			if p.has {
				t.modes.set(Mode(p.val)|ansiModeBit, true)
			}
		}

	case 'l': // RM - Reset ANSI Mode
		for _, p := range params {
			if p.has {
				t.modes.set(Mode(p.val)|ansiModeBit, false)
			}
		}

	case 'm': // SGR
		t.applySGR(params)

	case 'n': // DSR - Device Status Report
		switch paramZero(params, 0) {
		case 5:
			t.writePTY([]byte("\x1b[0n"))
		case 6:
			row := s.cursor.y + 1
			col := s.cursor.x + 1
			if t.modes.get(modeOrigin) {
				row = s.cursor.y - s.marginTop + 1
				col = s.cursor.x - s.marginLeft + 1
			}
			t.writePTY(fmt.Appendf(nil, "\x1b[%d;%dR", row, col))
		}

	case 'r': // DECSTBM - Set Top and Bottom Margins
		top := paramOr(params, 0, 1) - 1
		bot := paramOr(params, 1, s.rowsN) - 1
		if top < 0 {
			top = 0
		}
		if bot >= s.rowsN {
			bot = s.rowsN - 1
		}
		if top < bot {
			s.marginTop = top
			s.marginBottom = bot
			s.pendingWrap = false
			if t.modes.get(modeOrigin) {
				s.cursor.x = s.marginLeft
				s.cursor.y = s.marginTop
			} else {
				s.cursor.x = 0
				s.cursor.y = 0
			}
			t.touch()
		}

	case 's': // DECSLRM (if DECLRMM on) or SCOSC (save cursor)
		if t.modes.get(modeLeftRight) {
			left := paramOr(params, 0, 1) - 1
			right := paramOr(params, 1, s.cols) - 1
			if left < 0 {
				left = 0
			}
			if right >= s.cols {
				right = s.cols - 1
			}
			if left < right {
				s.marginLeft = left
				s.marginRight = right
				s.pendingWrap = false
				if t.modes.get(modeOrigin) {
					s.cursor.x = s.marginLeft
					s.cursor.y = s.marginTop
				} else {
					s.cursor.x = 0
					s.cursor.y = 0
				}
				t.touch()
			}
		} else {
			s.saveCursor()
		}

	case 't': // XTWINOPS - Window Manipulation / Size reports
		t.handleWindowOp(params)

	case 'u': // SCORC - Restore Cursor
		s.restoreCursor(t)
		t.touch()
	}
}

func (t *Terminal) csiPrivateDispatch(priv byte, params []csiParam, final byte) {
	s := t.active
	switch priv {
	case '?':
		switch final {
		case 'h': // DECSET
			for _, p := range params {
				if p.has {
					t.setDECMode(Mode(p.val), true, true)
				}
			}
		case 'l': // DECRST
			for _, p := range params {
				if p.has {
					t.setDECMode(Mode(p.val), false, true)
				}
			}
		case 's': // XTSAVE
			for _, p := range params {
				if p.has {
					md := Mode(p.val)
					t.modes.saved[md] = t.modes.get(md)
				}
			}
		case 'r': // XTRESTORE
			for _, p := range params {
				if p.has {
					md := Mode(p.val)
					if v, ok := t.modes.saved[md]; ok {
						t.setDECMode(md, v, true)
					}
				}
			}
		case 'n': // Private DSR
			if paramZero(params, 0) == 996 {
				// Color scheme query (mode 2031 companion).
				n := 2
				if t.effects.Dark != nil && t.effects.Dark() {
					n = 1
				}
				t.writePTY(fmt.Appendf(nil, "\x1b[?997;%dn", n))
			}
		case 'u': // Kitty keyboard protocol query
			t.writePTY(fmt.Appendf(nil, "\x1b[?%du", t.KittyKeyboardFlags()))
		}

	case '>':
		switch final {
		case 'c': // DA2
			if paramZero(params, 0) == 0 {
				t.writePTY([]byte("\x1b[>1;10;0c"))
			}
		case 'q': // XTVERSION
			if paramZero(params, 0) == 0 {
				t.writePTY([]byte("\x1bP>|libghostty\x1b\\"))
			}
		case 'm': // XTMODKEYS (modifyOtherKeys)
			if len(params) == 0 || !params[0].has {
				t.modifyOtherKeys = 0
			} else if params[0].val == 4 {
				v := 0
				if len(params) >= 2 && params[1].has {
					v = params[1].val
				}
				if v >= 0 && v <= 2 {
					t.modifyOtherKeys = uint8(v)
				}
			}
		case 'n': // Reset XTMODKEYS
			if len(params) == 0 || (params[0].has && params[0].val == 4) {
				t.modifyOtherKeys = 0
			}
		case 'u': // Kitty keyboard push
			flags := uint8(0)
			if len(params) > 0 && params[0].has {
				flags = uint8(params[0].val & 0x1F)
			}
			if s.kittyLen < len(s.kittyStack) {
				s.kittyStack[s.kittyLen] = flags
				s.kittyLen++
			} else {
				// Evict oldest when stack is full.
				copy(s.kittyStack[:], s.kittyStack[1:])
				s.kittyStack[len(s.kittyStack)-1] = flags
			}
		}

	case '<':
		if final == 'u' { // Kitty keyboard pop
			n := paramOr(params, 0, 1)
			if n >= s.kittyLen {
				s.kittyLen = 0
			} else {
				s.kittyLen -= n
			}
		}

	case '=':
		switch final {
		case 'c': // DA3
			if paramZero(params, 0) == 0 {
				t.writePTY([]byte("\x1bP!|00000000\x1b\\"))
			}
		case 'u': // Kitty keyboard set flags
			flags := uint8(0)
			if len(params) > 0 && params[0].has {
				flags = uint8(params[0].val & 0x1F)
			}
			mode := 1
			if len(params) > 1 && params[1].has {
				mode = params[1].val
			}
			cur := uint8(0)
			if s.kittyLen > 0 {
				cur = s.kittyStack[s.kittyLen-1]
			}
			var next uint8
			switch mode {
			case 1:
				next = flags
			case 2:
				next = cur | flags
			case 3:
				next = cur &^ flags
			default:
				return
			}
			if s.kittyLen == 0 {
				s.kittyStack[0] = next
				s.kittyLen = 1
			} else {
				s.kittyStack[s.kittyLen-1] = next
			}
		}
	}
}

func (t *Terminal) csiIntermDispatch(priv byte, params []csiParam, interm []byte, final byte) {
	s := t.active
	if len(interm) != 1 {
		return
	}
	switch interm[0] {
	case ' ':
		if final == 'q' && priv == 0 { // DECSCUSR
			p := paramZero(params, 0)
			switch p {
			case 0:
				t.cursorStyleOverride = false
				t.cursorBlinkOverride = false
				t.cursorStyle = t.defaultCursorStyle
				t.cursorBlinking = t.defaultCursorBlink
			case 1:
				t.cursorStyleOverride = true
				t.cursorBlinkOverride = true
				t.cursorStyle = CursorBlock
				t.cursorBlinking = true
			case 2:
				t.cursorStyleOverride = true
				t.cursorBlinkOverride = true
				t.cursorStyle = CursorBlock
				t.cursorBlinking = false
			case 3:
				t.cursorStyleOverride = true
				t.cursorBlinkOverride = true
				t.cursorStyle = CursorUnderline
				t.cursorBlinking = true
			case 4:
				t.cursorStyleOverride = true
				t.cursorBlinkOverride = true
				t.cursorStyle = CursorUnderline
				t.cursorBlinking = false
			case 5:
				t.cursorStyleOverride = true
				t.cursorBlinkOverride = true
				t.cursorStyle = CursorBar
				t.cursorBlinking = true
			case 6:
				t.cursorStyleOverride = true
				t.cursorBlinkOverride = true
				t.cursorStyle = CursorBar
				t.cursorBlinking = false
			}
			t.touch()
		}

	case '$':
		if final == 'p' { // DECRQM
			num := paramZero(params, 0)
			if priv == '?' {
				status := 0
				if isRecognizedDECMode(num) {
					if t.modes.get(Mode(num)) {
						status = 1
					} else {
						status = 2
					}
				}
				t.writePTY(fmt.Appendf(nil, "\x1b[?%d;%d$y", num, status))
			} else if priv == 0 {
				status := 0
				if isRecognizedANSIMode(num) {
					if t.modes.get(Mode(num) | ansiModeBit) {
						status = 1
					} else {
						status = 2
					}
				}
				t.writePTY(fmt.Appendf(nil, "\x1b[%d;%d$y", num, status))
			}
		}

	case '!':
		// DECSTR (CSI ! p) is ignored by libghostty-vt; leave state intact.

	case '"':
		if final == 'q' && priv == 0 { // DECSCA
			p := paramZero(params, 0)
			s.cursor.protected = p == 1
		}

	case '\'':
		if priv == 0 && (final == '}' || final == '~') {
			// DECIC / DECDC: insert / delete columns within margins.
			n := paramOr(params, 0, 1)
			if s.cursor.x >= s.marginLeft && s.cursor.x <= s.marginRight &&
				s.cursor.y >= s.marginTop && s.cursor.y <= s.marginBottom {
				dirty := t.nextDirty()
				right := s.marginRight + 1
				x := s.cursor.x
				if n > right-x {
					n = right - x
				}
				for y := s.marginTop; y <= s.marginBottom; y++ {
					r := s.activeRow(y)
					if final == '}' {
						copy(r.cells[x+n:right], r.cells[x:right-n])
						shiftRowMaps(r, x, right, n)
						r.clearRange(x, x+n, s.eraseCell(), dirty)
					} else {
						copy(r.cells[x:right-n], r.cells[x+n:right])
						shiftRowMaps(r, x, right, -n)
						r.clearRange(right-n, right, s.eraseCell(), dirty)
					}
				}
				t.touch()
			}
		}
	}
}

func (t *Terminal) eraseDisplay(mode int) {
	s := t.active
	dirty := t.nextDirty()
	fill := s.eraseCell()
	switch mode {
	case 0: // Below (cursor to end of screen)
		s.pendingWrap = false
		r := s.activeRow(s.cursor.y)
		r.clearWideOverlap(s.cursor.x, fill, dirty)
		r.clearRange(s.cursor.x, s.cols, fill, dirty)
		r.wrap = false
		for y := s.cursor.y + 1; y < s.rowsN; y++ {
			row := s.activeRow(y)
			row.clearAll(fill, s.cols, dirty)
			row.prompt = NoPrompt
		}
		t.touch()
	case 1: // Above (start of screen to cursor inclusive)
		s.pendingWrap = false
		for y := range s.cursor.y {
			row := s.activeRow(y)
			row.clearAll(fill, s.cols, dirty)
			row.prompt = NoPrompt
		}
		r := s.activeRow(s.cursor.y)
		end := min(s.cursor.x+1, s.cols)
		r.clearWideRangeOverlap(0, end, fill, dirty)
		r.clearRange(0, end, fill, dirty)
		t.touch()
	case 2: // Entire screen
		s.pendingWrap = false
		if !t.inAlt && s.rowsN > 0 && s.activeRow(s.rowsN-1).prompt != NoPrompt {
			// Ghostty preserves scrollback on CSI 2 J when the bottom active row
			// carries a semantic prompt mark (e.g. shell Ctrl+L).
			lastNonEmpty := -1
			for y := s.rowsN - 1; y >= 0; y-- {
				row := s.activeRow(y)
				for _, c := range row.cells {
					if c != 0 {
						lastNonEmpty = y
						break
					}
				}
				if lastNonEmpty >= 0 {
					break
				}
			}
			if lastNonEmpty >= 0 {
				scrollCount := lastNonEmpty + 1
				s.scrollUp(t, scrollCount, 0, s.rowsN-1, true, false)
				if s.cursor.y < scrollCount {
					s.cursor.x = 0
					s.cursor.y = 0
				} else {
					s.cursor.y -= scrollCount
				}
			}
		}
		for y := range s.rowsN {
			row := s.activeRow(y)
			row.clearAll(fill, s.cols, dirty)
			row.prompt = NoPrompt
		}
		t.fullDirty = true
		t.touch()
	case 3: // Clear scrollback
		if !t.inAlt {
			sb := s.activeTop()
			for range sb {
				s.rows.recycle(s.rows.popFront())
			}
			s.rows.scrollBytes = 0
			s.viewportOffset = 0
			s.viewportFollow = true
			t.activity++
			t.fullDirty = true
			t.touch()
		}
	}
}

func (t *Terminal) eraseLine(mode int) {
	s := t.active
	dirty := t.nextDirty()
	fill := s.eraseCell()
	r := s.activeRow(s.cursor.y)
	switch mode {
	case 0: // Cursor to end of line
		s.pendingWrap = false
		r.clearWideOverlap(s.cursor.x, fill, dirty)
		r.clearRange(s.cursor.x, s.cols, fill, dirty)
		r.wrap = false
	case 1: // Start of line to cursor inclusive
		s.pendingWrap = false
		end := min(s.cursor.x+1, s.cols)
		r.clearWideRangeOverlap(0, end, fill, dirty)
		r.clearRange(0, end, fill, dirty)
	case 2: // Entire line
		s.pendingWrap = false
		r.clearRange(0, s.cols, fill, dirty)
		r.wrap = false
	default:
		return
	}
	t.touch()
}

func (t *Terminal) handleWindowOp(params []csiParam) {
	op := paramZero(params, 0)
	cols, rows, cw, ch := t.cols, t.rows, t.cellWidth, t.cellHeight
	if t.effects.Size != nil {
		sc, sr, scw, sch := t.effects.Size()
		if sc > 0 {
			cols = sc
		}
		if sr > 0 {
			rows = sr
		}
		if scw > 0 {
			cw = scw
		}
		if sch > 0 {
			ch = sch
		}
	}
	switch op {
	case 14:
		t.writePTY(fmt.Appendf(nil, "\x1b[4;%d;%dt", rows*ch, cols*cw))
	case 16:
		t.writePTY(fmt.Appendf(nil, "\x1b[6;%d;%dt", ch, cw))
	case 18:
		t.writePTY(fmt.Appendf(nil, "\x1b[8;%d;%dt", rows, cols))
	}
}

func (t *Terminal) softReset() {
	s := t.active
	t.modes.set(ModeCursorVisible, true)
	t.modes.set(ModeAutowrap, true)
	t.modes.set(modeInsertMode, false)
	t.modes.set(modeLeftRight, false)
	s.resetMargins(s.cols, s.rowsN)
	s.curStyle = Style{}
	s.cursor.styleID = 0
	s.cursor.hyperlinkID = 0
	s.cursor.protected = false
	s.cursor.g = [4]charset{charsetASCII, charsetASCII, charsetASCII, charsetASCII}
	s.cursor.gl = 0
	s.cursor.gr = 2
	s.cursor.singleShift = 0
	s.saved, s.hasSaved = cursorState{g: s.cursor.g, gl: 0, gr: 2}, false
	s.pendingWrap = false
	t.touch()
}

// sgrString formats Style s as a semicolon-separated SGR parameter list for DECRQSS.
func sgrForDECRQSS(s Style) string {
	var parts []string
	parts = append(parts, "0")
	if s.Bold {
		parts = append(parts, "1")
	}
	if s.Faint {
		parts = append(parts, "2")
	}
	if s.Italic {
		parts = append(parts, "3")
	}
	switch s.Underline {
	case UnderlineSingle:
		parts = append(parts, "4")
	case UnderlineDouble, UnderlineCurly, UnderlineDotted, UnderlineDashed:
		parts = append(parts, "4:"+strconv.Itoa(s.Underline))
	}
	if s.Blink {
		parts = append(parts, "5")
	}
	if s.Inverse {
		parts = append(parts, "7")
	}
	if s.Invisible {
		parts = append(parts, "8")
	}
	if s.Strikethrough {
		parts = append(parts, "9")
	}
	if s.Overline {
		parts = append(parts, "53")
	}
	if s.FG.Kind == 1 {
		parts = append(parts, "38:5:"+strconv.Itoa(int(s.FG.Index)))
	} else if s.FG.Kind == 2 {
		parts = append(parts, fmt.Sprintf("38:2::%d:%d:%d", s.FG.RGB.R, s.FG.RGB.G, s.FG.RGB.B))
	}
	if s.BG.Kind == 1 {
		parts = append(parts, "48:5:"+strconv.Itoa(int(s.BG.Index)))
	} else if s.BG.Kind == 2 {
		parts = append(parts, fmt.Sprintf("48:2::%d:%d:%d", s.BG.RGB.R, s.BG.RGB.G, s.BG.RGB.B))
	}
	if s.UnderlineColor.Kind == 1 {
		parts = append(parts, "58:5:"+strconv.Itoa(int(s.UnderlineColor.Index)))
	} else if s.UnderlineColor.Kind == 2 {
		parts = append(parts, fmt.Sprintf("58:2::%d:%d:%d", s.UnderlineColor.RGB.R, s.UnderlineColor.RGB.G, s.UnderlineColor.RGB.B))
	}
	return strings.Join(parts, ";")
}
