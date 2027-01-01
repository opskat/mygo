package vt

import (
	"encoding/hex"
	"fmt"
	"strings"
)

func (t *Terminal) dcsDispatch(priv byte, params []csiParam, interm []byte, final byte, payload []byte) {
	if priv != 0 {
		return
	}
	if len(interm) == 1 && interm[0] == '$' && final == 'q' {
		t.handleDECRQSS(string(payload))
		return
	}
	if len(interm) == 1 && interm[0] == '+' && final == 'q' {
		t.handleXTGETTCAP(string(payload))
		return
	}
}

func (t *Terminal) handleDECRQSS(req string) {
	s := t.active
	switch req {
	case "m":
		t.writePTY(fmt.Appendf(nil, "\x1bP1$r%sm\x1b\\", sgrForDECRQSS(s.curStyle)))
	case "r":
		t.writePTY(fmt.Appendf(nil, "\x1bP1$r%d;%dr\x1b\\", s.marginTop+1, s.marginBottom+1))
	case "s":
		if t.modes.get(modeLeftRight) {
			t.writePTY(fmt.Appendf(nil, "\x1bP1$r%d;%ds\x1b\\", s.marginLeft+1, s.marginRight+1))
		} else {
			t.writePTY([]byte("\x1bP0$r\x1b\\"))
		}
	case " q":
		shape := t.effectiveCursorShapeCode()
		t.writePTY(fmt.Appendf(nil, "\x1bP1$r%d q\x1b\\", shape))
	default:
		t.writePTY([]byte("\x1bP0$r\x1b\\"))
	}
}

func (t *Terminal) effectiveCursorShapeCode() int {
	style := t.defaultCursorStyle
	blink := t.defaultCursorBlink
	if t.cursorStyleOverride {
		style = t.cursorStyle
	}
	if t.cursorBlinkOverride {
		blink = t.cursorBlinking
	}
	code := 2
	switch style {
	case CursorBlock:
		code = 2
	case CursorUnderline:
		code = 4
	case CursorBar:
		code = 6
	}
	if blink {
		code--
	}
	return code
}

func (t *Terminal) handleXTGETTCAP(req string) {
	for item := range strings.SplitSeq(req, ";") {
		if item == "" {
			continue
		}
		rawName, err := hex.DecodeString(item)
		if err != nil {
			t.writePTY(fmt.Appendf(nil, "\x1bP0+r%s\x1b\\", strings.ToUpper(item)))
			continue
		}
		name := string(rawName)
		keyHex := strings.ToUpper(hex.EncodeToString(rawName))
		if val, hasVal, ok := t.lookupTermcap(name); ok {
			if hasVal {
				valHex := strings.ToUpper(hex.EncodeToString([]byte(val)))
				t.writePTY(fmt.Appendf(nil, "\x1bP1+r%s=%s\x1b\\", keyHex, valHex))
			} else {
				t.writePTY(fmt.Appendf(nil, "\x1bP1+r%s\x1b\\", keyHex))
			}
		} else {
			t.writePTY(fmt.Appendf(nil, "\x1bP0+r%s\x1b\\", keyHex))
		}
	}
}

func (t *Terminal) lookupTermcap(name string) (val string, hasVal bool, ok bool) {
	switch name {
	case "TN", "name":
		tn := t.terminfoName
		if tn == "" {
			tn = "xterm-ghostty"
		}
		return tn, true, true
	case "RGB":
		return "8", true, true
	case "Tc", "Su", "Sync":
		return "", false, true
	case "colors", "Co":
		return "256", true, true
	case "Smulx":
		return `\E[4:%p1%dm`, true, true
	case "Setulc":
		return `\E[58:2::%p1%{65536}%/%d:%p1%{256}%/%{255}%&%d:%p1%{255}%&%d%;m`, true, true
	}
	return "", false, false
}

func (t *Terminal) apcDispatch(payload []byte) {
	if len(payload) > 0 && payload[0] == 'G' {
		t.handleKittyGraphics(payload[1:])
	}
}
