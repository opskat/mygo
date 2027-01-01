package vt

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

// SelectionText returns the text of the selection, with soft-wrapped lines
// joined and trailing spaces trimmed, as Ghostty copies it.
func (t *Terminal) SelectionText() (string, bool) {
	return t.formatSelection(false)
}

// VisibleSelectionText formats just the selected cells, including scrollback,
// omitting concealed (SGR 8) text.
func (t *Terminal) VisibleSelectionText() (string, bool) {
	return t.formatSelection(true)
}

func (t *Terminal) formatSelection(visibleOnly bool) (string, bool) {
	sel, ok := t.Selection()
	if !ok {
		return "", false
	}
	s := t.active
	y0, ok0 := s.rows.indexOf(sel.start.row, sel.start.id)
	y1, ok1 := s.rows.indexOf(sel.end.row, sel.end.id)
	if !ok0 || !ok1 {
		return "", false
	}
	x0, x1 := int(sel.start.x), int(sel.end.x)
	if sel.rectangle {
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

	var out strings.Builder
	var line strings.Builder

	flushLine := func(addNewline bool) {
		str := strings.TrimRight(line.String(), " ")
		out.WriteString(str)
		if addNewline {
			out.WriteByte('\n')
		}
		line.Reset()
	}

	for y := y0; y <= y1; y++ {
		r := s.rows.at(y)
		c0, c1 := 0, s.cols-1
		if sel.rectangle {
			c0, c1 = x0, x1
		} else {
			if y == y0 {
				c0 = x0
			}
			if y == y1 {
				c1 = x1
			}
		}
		c0 = max(0, min(c0, s.cols-1))
		c1 = max(0, min(c1, s.cols-1))

		// Include wide char head if selection starts on its SpacerTail.
		if c0 > 0 && r.cells[c0].wide() == SpacerTail {
			c0--
		}

		for x := c0; x <= c1; x++ {
			c := r.cells[x]
			w := c.wide()
			if w == SpacerTail || w == SpacerHead {
				continue
			}
			if visibleOnly && c.styleID() != 0 && t.styles.get(c.styleID()).Invisible {
				continue
			}
			if c.tag() == cellTagGrapheme {
				if gs := r.graphemes[uint16(x)]; len(gs) > 0 {
					for _, ru := range gs {
						line.WriteRune(ru)
					}
					continue
				}
			}
			cp := rune(0)
			if c.tag() <= cellTagGrapheme {
				cp = c.codepoint()
			}
			if cp == 0 {
				line.WriteByte(' ')
			} else {
				line.WriteRune(cp)
			}
		}

		if y < y1 {
			if sel.rectangle || !r.wrap {
				flushLine(true)
			}
		} else {
			flushLine(false)
		}
	}
	res := out.String()
	// Trim trailing newlines only when SelectAll spans blank trailing rows
	// (matching Ghostty's formatter trim behavior).
	if !sel.rectangle && y0 == 0 && x0 == 0 && y1 == s.rows.len()-1 && x1 == s.cols-1 {
		res = strings.TrimRight(res, "\n")
	}
	return res, true
}

// Text returns the text of the screen and its scrollback, with soft-wrapped
// lines joined and trailing spaces trimmed.
func (t *Terminal) Text() string {
	s := t.active
	if s.rows.len() == 0 {
		return ""
	}
	var out strings.Builder
	var line strings.Builder
	total := s.rows.len()
	// Trim trailing rows that have no codepoint content (preserving rows that
	// had explicit characters, including spaces, written to them).
	lastRow := total - 1
	for lastRow >= 0 && !rowHasContent(s.rows.at(lastRow)) {
		lastRow--
	}
	if lastRow < 0 {
		return ""
	}

	for y := 0; y <= lastRow; y++ {
		r := s.rows.at(y)
		for x := range s.cols {
			c := r.cells[x]
			w := c.wide()
			if w == SpacerTail || w == SpacerHead {
				continue
			}
			if c.tag() == cellTagGrapheme {
				if gs := r.graphemes[uint16(x)]; len(gs) > 0 {
					for _, ru := range gs {
						line.WriteRune(ru)
					}
					continue
				}
			}
			cp := rune(0)
			if c.tag() <= cellTagGrapheme {
				cp = c.codepoint()
			}
			if cp == 0 {
				line.WriteByte(' ')
			} else {
				line.WriteRune(cp)
			}
		}
		if !r.wrap || y == lastRow {
			out.WriteString(strings.TrimRight(line.String(), " "))
			if y < lastRow {
				out.WriteByte('\n')
			}
			line.Reset()
		} else if !s.rows.at(y + 1).wrapCont {
			// When the next row is no longer a wrap continuation (e.g. cleared
			// by ED 2), Ghostty trims trailing spaces of this row before joining.
			trimmed := strings.TrimRight(line.String(), " ")
			line.Reset()
			line.WriteString(trimmed)
		}
	}
	return out.String()
}

func rowHasContent(r *gridRow) bool {
	for _, c := range r.cells {
		if c.hasContent() {
			return true
		}
	}
	return false
}

// State returns the terminal's state besides its rows as escape sequences,
// which restore it in a terminal of the same size: before are those for
// before the rows (modes, screen, tab stops); after are those for after
// them (scrolling region, pwd, cursor, style, hyperlink, kitty keyboard,
// charsets).
func (t *Terminal) State() (before, after []byte) {
	s := t.active
	var b, a bytes.Buffer

	// Modes to restore before rows.
	decModes := []Mode{
		ModeCursorKeys, modeOrigin, ModeAutowrap, modeReverseVideo,
		ModeCursorVisible, modeReverseWrap, modeKeypadApp, modeBackspaceBS,
		modeLeftRight, ModeFocusEvent, ModeAltScroll, modeNumlockKeypad,
		modeAltEscPrefix, modeAltSendsEsc, ModeBracketedPaste, ModeGraphemes,
		ModeColorScheme, ModePasteEvents,
	}
	for _, md := range decModes {
		def := t.modes.defaults[md]
		cur := t.modes.get(md)
		if cur != def {
			if cur {
				fmt.Fprintf(&b, "\x1b[?%dh", md)
			} else {
				fmt.Fprintf(&b, "\x1b[?%dl", md)
			}
		}
	}
	if t.modes.get(modeInsertMode) {
		b.WriteString("\x1b[4h")
	}
	if t.modes.get(modeLinefeed) {
		b.WriteString("\x1b[20h")
	}
	if t.inAlt {
		b.WriteString("\x1b[?1049h")
	}

	// Tab stops.
	b.WriteString("\x1b[3g")
	for x, stop := range s.tabstops {
		if stop {
			fmt.Fprintf(&b, "\x1b[%dG\x1bH", x+1)
		}
	}

	// After rows: scroll region, left/right margins, pwd, cursor, style, hyperlink, keyboard, charsets.
	if s.marginTop != 0 || s.marginBottom != s.rowsN-1 {
		fmt.Fprintf(&a, "\x1b[%d;%dr", s.marginTop+1, s.marginBottom+1)
	}
	if t.modes.get(modeLeftRight) && (s.marginLeft != 0 || s.marginRight != s.cols-1) {
		fmt.Fprintf(&a, "\x1b[%d;%ds", s.marginLeft+1, s.marginRight+1)
	}
	if t.pwd != "" {
		fmt.Fprintf(&a, "\x1b]7;%s\x1b\\", t.pwd)
	}
	// Cursor position (1-based). If pendingWrap is set, re-emit the last cell
	// on the line so the restored terminal also enters pendingWrap state.
	cx, cy := s.cursor.x+1, s.cursor.y+1
	if t.modes.get(modeOrigin) {
		cx = s.cursor.x - s.marginLeft + 1
		cy = s.cursor.y - s.marginTop + 1
	}
	if s.pendingWrap && s.cursor.x == s.marginRight && t.modes.get(ModeAutowrap) {
		r := s.activeRow(s.cursor.y)
		x := s.cursor.x
		if r.cells[x].wide() == SpacerTail && x > 0 {
			x--
			cx--
		}
		c := r.cells[x]
		a.WriteString(t.styles.get(c.styleID()).SGR())
		fmt.Fprintf(&a, "\x1b[%d;%dH", cy, cx)
		if c.tag() == cellTagGrapheme {
			if gs := r.graphemes[uint16(x)]; len(gs) > 0 {
				for _, ru := range gs {
					a.WriteRune(ru)
				}
			} else {
				a.WriteByte(' ')
			}
		} else if c.tag() <= cellTagGrapheme && c.codepoint() != 0 {
			a.WriteRune(c.codepoint())
		} else {
			a.WriteByte(' ')
		}
	} else {
		fmt.Fprintf(&a, "\x1b[%d;%dH", cy, cx)
	}
	// Active style.
	a.WriteString(s.curStyle.SGR())
	// Active hyperlink.
	if s.cursor.hyperlinkID != 0 {
		if uri := t.hyperlinks.uri(s.cursor.hyperlinkID); uri != "" {
			fmt.Fprintf(&a, "\x1b]8;;%s\x1b\\", uri)
		}
	}
	// Character sets if non-ASCII.
	desig := [4]byte{'(', ')', '*', '+'}
	for i := range 4 {
		switch s.cursor.g[i] {
		case charsetDECGraphics:
			fmt.Fprintf(&a, "\x1b%c0", desig[i])
		case charsetUK:
			fmt.Fprintf(&a, "\x1b%cA", desig[i])
		}
	}
	if s.cursor.gl == 1 {
		a.WriteByte(0x0E)
	}
	if s.cursor.protected {
		a.WriteString("\x1b[1\"q")
	}
	// Kitty keyboard flags.
	if flags := t.KittyKeyboardFlags(); flags != 0 {
		fmt.Fprintf(&a, "\x1b[=%d;1u", flags)
	}
	// modifyOtherKeys.
	if t.modifyOtherKeys != 0 {
		fmt.Fprintf(&a, "\x1b[>4;%dm", t.modifyOtherKeys)
	}
	return b.Bytes(), a.Bytes()
}

// visibleFormattedText strips terminal escape sequences and concealed (SGR 8)
// spans from VT-formatted text.
func visibleFormattedText(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	concealed := false
	for i := 0; i < len(text); {
		b := text[i]
		if b != '\x1b' {
			if b == '\n' || !concealed && (b >= ' ' || b == '\t') {
				out.WriteByte(b)
			}
			i++
			continue
		}
		i++
		if i == len(text) {
			break
		}
		switch text[i] {
		case '[':
			i++
			start := i
			for i < len(text) && (text[i] < 0x40 || text[i] > 0x7e) {
				i++
			}
			if i < len(text) {
				if text[i] == 'm' {
					concealed = sgrConcealed(text[start:i], concealed)
				}
				i++
			}
		case ']', 'P', '^', '_':
			i++
			for i < len(text) {
				if text[i] == '\a' {
					i++
					break
				}
				if text[i] == '\x1b' && i+1 < len(text) && text[i+1] == '\\' {
					i += 2
					break
				}
				i++
			}
		default:
			for i < len(text) && text[i] >= 0x20 && text[i] <= 0x2f {
				i++
			}
			if i < len(text) {
				i++
			}
		}
	}
	return out.String()
}

func sgrConcealed(params string, concealed bool) bool {
	parts := strings.Split(params, ";")
	for i := 0; i < len(parts); i++ {
		code := 0
		if parts[i] != "" {
			var err error
			code, err = strconv.Atoi(parts[i])
			if err != nil {
				continue
			}
		}
		switch code {
		case 0, 28:
			concealed = false
		case 8:
			concealed = true
		case 38, 48, 58:
			if i+1 < len(parts) {
				switch parts[i+1] {
				case "2":
					i += 4
				case "5":
					i += 2
				}
			}
		}
	}
	return concealed
}
