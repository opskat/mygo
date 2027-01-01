package vt

import "unicode/utf8"

// VT500 / Paul Williams DEC ANSI parser state machine.
type parserState uint8

const (
	stGround parserState = iota
	stEscape
	stEscapeIntermediate
	stCSIEntry
	stCSIParam
	stCSIIntermediate
	stCSIIgnore
	stDCSEntry
	stDCSParam
	stDCSIntermediate
	stDCSPassthrough
	stDCSIgnore
	stOSCString
	stSOSPMAPC
	stSTEscape // saw ESC while inside OSC/DCS/APC string
)

const (
	maxCSIParams     = 32
	maxIntermediates = 4
	maxOSCBytes      = 4 << 20
	maxDCSBytes      = 1 << 20
	maxAPCBytes      = 16 << 20
	maxUnfinished    = 4 << 10
	maxParamVal      = 65535
)

type csiParam struct {
	val int
	has bool // explicitly present (distinguishes omitted from 0)
	sub bool // preceded by ':' rather than ';'
}

type parser struct {
	state     parserState
	prevState parserState // state before stSTEscape
	stringCmd byte        // 'P'=DCS, ']'=OSC, '_'=APC, '^'=PM, 'X'=SOS

	// CSI / DCS parameters and intermediates.
	params        [maxCSIParams]csiParam
	numParams     int
	paramOverflow bool
	intermediates [maxIntermediates]byte
	numInterm     int
	privateMarker byte // '<', '=', '>', '?' if first byte in CSI/DCS entry

	// String accumulator (OSC, DCS passthrough, APC).
	strBuf      []byte
	strOverflow bool

	// Streaming UTF-8 decoder across Write boundaries.
	utf8Buf [4]byte
	utf8Len uint8
	utf8Exp uint8

	// Unfinished sequence capture (for Terminal.Unfinished).
	contBuf      []byte
	contOverflow bool
	contMax      int
}

func (p *parser) reset() {
	p.state = stGround
	p.prevState = stGround
	p.numParams = 0
	p.paramOverflow = false
	p.numInterm = 0
	p.privateMarker = 0
	p.strBuf = p.strBuf[:0]
	p.strOverflow = false
	p.utf8Len = 0
	p.utf8Exp = 0
	p.contBuf = p.contBuf[:0]
	p.contOverflow = false
}

func (p *parser) clearParams() {
	p.numParams = 0
	p.paramOverflow = false
	p.numInterm = 0
	p.privateMarker = 0
}

func (p *parser) contStart(b byte) {
	p.contOverflow = false
	if p.contMax <= 0 {
		p.contBuf = p.contBuf[:0]
		return
	}
	p.contBuf = append(p.contBuf[:0], b)
}

func (p *parser) contAppend(b byte) {
	if p.contOverflow || p.contMax <= 0 {
		return
	}
	if len(p.contBuf) >= p.contMax {
		p.contOverflow = true
		p.contBuf = p.contBuf[:0]
		return
	}
	p.contBuf = append(p.contBuf, b)
}

func (p *parser) contClear() {
	p.contBuf = p.contBuf[:0]
	p.contOverflow = false
}

func (p *parser) unfinished() []byte {
	if p.state == stGround {
		if p.utf8Len > 0 {
			out := make([]byte, p.utf8Len)
			copy(out, p.utf8Buf[:p.utf8Len])
			return out
		}
		return nil
	}
	if p.contOverflow || len(p.contBuf) == 0 {
		return nil
	}
	out := make([]byte, len(p.contBuf))
	copy(out, p.contBuf)
	return out
}

func (p *parser) addInterm(b byte) {
	if p.numInterm < maxIntermediates {
		p.intermediates[p.numInterm] = b
		p.numInterm++
	}
}

func (p *parser) addParamDigit(b byte) {
	if p.numParams == 0 {
		p.numParams = 1
		p.params[0] = csiParam{val: int(b - '0'), has: true}
		return
	}
	if p.paramOverflow {
		return
	}
	cur := &p.params[p.numParams-1]
	if !cur.has {
		cur.val = int(b - '0')
		cur.has = true
		return
	}
	v := cur.val*10 + int(b-'0')
	if v > maxParamVal {
		v = maxParamVal
	}
	cur.val = v
}

func (p *parser) addParamSep(sub bool) {
	if p.numParams == 0 {
		p.numParams = 1
		p.params[0] = csiParam{}
	}
	if p.numParams >= maxCSIParams {
		p.paramOverflow = true
		return
	}
	p.params[p.numParams] = csiParam{sub: sub}
	p.numParams++
}

func (p *parser) appendString(b byte, limit int) {
	if p.strOverflow {
		return
	}
	if len(p.strBuf) >= limit {
		p.strOverflow = true
		p.strBuf = p.strBuf[:0]
		return
	}
	p.strBuf = append(p.strBuf, b)
}

// feed processes bytes through the VT500 state machine, invoking actions on t.
func (p *parser) feed(t *Terminal, data []byte) {
	i := 0
	n := len(data)
	for i < n {
		// Fast path: pure printable ASCII in ground state with no pending UTF-8.
		if p.state == stGround && p.utf8Len == 0 {
			b := data[i]
			if b >= 0x20 && b < 0x7F {
				start := i
				i++
				for i < n && data[i] >= 0x20 && data[i] < 0x7F {
					i++
				}
				t.printASCII(data[start:i])
				continue
			}
		}

		b := data[i]
		i++

		// If we are inside an ESC-terminated string (OSC/DCS/APC) and saw ESC:
		if p.state == stSTEscape {
			if b == '\\' {
				// Valid ST terminator!
				p.contClear()
				prev := p.prevState
				p.state = stGround
				p.dispatchString(t, prev, true)
				continue
			}
			// Not ST: terminate the string abnormally, then re-process b in stEscape!
			p.prevState = stGround
			p.state = stEscape
			p.clearParams()
			p.contStart(0x1B)
			// Fall through to handle b in stEscape below.
		}

		// If we have an active UTF-8 sequence in ground state:
		if p.state == stGround && p.utf8Len > 0 {
			if b >= 0x80 && b <= 0xBF {
				p.utf8Buf[p.utf8Len] = b
				p.utf8Len++
				if p.utf8Len == p.utf8Exp {
					r, sz := utf8.DecodeRune(p.utf8Buf[:p.utf8Len])
					p.utf8Len = 0
					p.utf8Exp = 0
					if r == utf8.RuneError && sz == 1 {
						t.printRune(utf8.RuneError)
					} else {
						t.printRune(r)
					}
				}
				continue
			}
			// Broken UTF-8 sequence: emit replacement and reprocess b.
			p.utf8Len = 0
			p.utf8Exp = 0
			t.printRune(utf8.RuneError)
		}

		// Anywhere transitions (CAN=0x18, SUB=0x1A, ESC=0x1B).
		if b == 0x18 || b == 0x1A {
			p.state = stGround
			p.contClear()
			t.executeC0(b)
			continue
		}
		if b == 0x1B {
			switch p.state {
			case stOSCString, stDCSPassthrough, stDCSIgnore, stSOSPMAPC:
				p.prevState = p.state
				p.state = stSTEscape
				p.contAppend(b)
				continue
			default:
				p.state = stEscape
				p.clearParams()
				p.contStart(b)
				continue
			}
		}

		switch p.state {
		case stGround:
			if b < 0x20 {
				t.executeC0(b)
			} else if b == 0x7F {
				// DEL is ignored in ground state.
			} else if b < 0x7F {
				t.printRune(rune(b))
			} else {
				// UTF-8 lead byte?
				if b >= 0xC2 && b <= 0xDF {
					p.utf8Buf[0] = b
					p.utf8Len = 1
					p.utf8Exp = 2
				} else if b >= 0xE0 && b <= 0xEF {
					p.utf8Buf[0] = b
					p.utf8Len = 1
					p.utf8Exp = 3
				} else if b >= 0xF0 && b <= 0xF4 {
					p.utf8Buf[0] = b
					p.utf8Len = 1
					p.utf8Exp = 4
				} else {
					t.printRune(utf8.RuneError)
				}
			}

		case stEscape:
			if b < 0x20 {
				t.executeC0(b)
			} else if b == 0x7F {
				// ignore
			} else if b >= 0x20 && b <= 0x2F {
				p.addInterm(b)
				p.state = stEscapeIntermediate
				p.contAppend(b)
			} else if b == '[' {
				p.clearParams()
				p.state = stCSIEntry
				p.contAppend(b)
			} else if b == ']' {
				p.strBuf = p.strBuf[:0]
				p.strOverflow = false
				p.stringCmd = ']'
				p.state = stOSCString
				p.contAppend(b)
			} else if b == 'P' {
				p.clearParams()
				p.strBuf = p.strBuf[:0]
				p.strOverflow = false
				p.stringCmd = 'P'
				p.state = stDCSEntry
				p.contAppend(b)
			} else if b == '_' || b == '^' || b == 'X' {
				p.strBuf = p.strBuf[:0]
				p.strOverflow = false
				p.stringCmd = b
				p.state = stSOSPMAPC
				p.contAppend(b)
			} else if b >= 0x30 && b <= 0x7E {
				p.state = stGround
				p.contClear()
				t.escDispatch(p.intermediates[:p.numInterm], b)
			} else {
				p.state = stGround
				p.contClear()
			}

		case stEscapeIntermediate:
			if b < 0x20 {
				t.executeC0(b)
			} else if b == 0x7F {
				// ignore
			} else if b >= 0x20 && b <= 0x2F {
				p.addInterm(b)
				p.contAppend(b)
			} else if b >= 0x30 && b <= 0x7E {
				p.state = stGround
				p.contClear()
				t.escDispatch(p.intermediates[:p.numInterm], b)
			} else {
				p.state = stGround
				p.contClear()
			}

		case stCSIEntry:
			if b < 0x20 {
				t.executeC0(b)
			} else if b == 0x7F {
				// ignore
			} else if b >= '0' && b <= '9' {
				p.addParamDigit(b)
				p.state = stCSIParam
				p.contAppend(b)
			} else if b == ';' {
				p.addParamSep(false)
				p.state = stCSIParam
				p.contAppend(b)
			} else if b == ':' {
				p.addParamSep(true)
				p.state = stCSIParam
				p.contAppend(b)
			} else if b >= 0x3C && b <= 0x3F { // < = > ?
				p.privateMarker = b
				p.state = stCSIParam
				p.contAppend(b)
			} else if b >= 0x20 && b <= 0x2F {
				p.addInterm(b)
				p.state = stCSIIntermediate
				p.contAppend(b)
			} else if b >= 0x40 && b <= 0x7E {
				p.state = stGround
				p.contClear()
				t.csiDispatch(p.privateMarker, p.params[:p.numParams], p.intermediates[:p.numInterm], b)
			} else {
				p.state = stCSIIgnore
				p.contAppend(b)
			}

		case stCSIParam:
			if b < 0x20 {
				t.executeC0(b)
			} else if b == 0x7F {
				// ignore
			} else if b >= '0' && b <= '9' {
				p.addParamDigit(b)
				p.contAppend(b)
			} else if b == ';' {
				p.addParamSep(false)
				p.contAppend(b)
			} else if b == ':' {
				p.addParamSep(true)
				p.contAppend(b)
			} else if b >= 0x20 && b <= 0x2F {
				p.addInterm(b)
				p.state = stCSIIntermediate
				p.contAppend(b)
			} else if b >= 0x40 && b <= 0x7E {
				p.state = stGround
				p.contClear()
				t.csiDispatch(p.privateMarker, p.params[:p.numParams], p.intermediates[:p.numInterm], b)
			} else {
				p.state = stCSIIgnore
				p.contAppend(b)
			}

		case stCSIIntermediate:
			if b < 0x20 {
				t.executeC0(b)
			} else if b == 0x7F {
				// ignore
			} else if b >= 0x20 && b <= 0x2F {
				p.addInterm(b)
				p.contAppend(b)
			} else if b >= 0x40 && b <= 0x7E {
				p.state = stGround
				p.contClear()
				t.csiDispatch(p.privateMarker, p.params[:p.numParams], p.intermediates[:p.numInterm], b)
			} else {
				p.state = stCSIIgnore
				p.contAppend(b)
			}

		case stCSIIgnore:
			if b < 0x20 {
				t.executeC0(b)
			} else if b >= 0x40 && b <= 0x7E {
				p.state = stGround
				p.contClear()
			} else {
				p.contAppend(b)
			}

		case stDCSEntry:
			if b < 0x20 || b == 0x7F {
				// ignore
			} else if b >= '0' && b <= '9' {
				p.addParamDigit(b)
				p.state = stDCSParam
				p.contAppend(b)
			} else if b == ';' {
				p.addParamSep(false)
				p.state = stDCSParam
				p.contAppend(b)
			} else if b >= 0x3C && b <= 0x3F {
				p.privateMarker = b
				p.state = stDCSParam
				p.contAppend(b)
			} else if b >= 0x20 && b <= 0x2F {
				p.addInterm(b)
				p.state = stDCSIntermediate
				p.contAppend(b)
			} else if b >= 0x40 && b <= 0x7E {
				p.strBuf = append(p.strBuf[:0], b) // store final byte as first byte
				p.state = stDCSPassthrough
				p.contAppend(b)
			} else {
				p.state = stDCSIgnore
				p.contAppend(b)
			}

		case stDCSParam:
			if b < 0x20 || b == 0x7F {
				// ignore
			} else if b >= '0' && b <= '9' {
				p.addParamDigit(b)
				p.contAppend(b)
			} else if b == ';' {
				p.addParamSep(false)
				p.contAppend(b)
			} else if b >= 0x20 && b <= 0x2F {
				p.addInterm(b)
				p.state = stDCSIntermediate
				p.contAppend(b)
			} else if b >= 0x40 && b <= 0x7E {
				p.strBuf = append(p.strBuf[:0], b)
				p.state = stDCSPassthrough
				p.contAppend(b)
			} else {
				p.state = stDCSIgnore
				p.contAppend(b)
			}

		case stDCSIntermediate:
			if b < 0x20 || b == 0x7F {
				// ignore
			} else if b >= 0x20 && b <= 0x2F {
				p.addInterm(b)
				p.contAppend(b)
			} else if b >= 0x40 && b <= 0x7E {
				p.strBuf = append(p.strBuf[:0], b)
				p.state = stDCSPassthrough
				p.contAppend(b)
			} else {
				p.state = stDCSIgnore
				p.contAppend(b)
			}

		case stDCSPassthrough:
			if b == 0x07 {
				// Some programs terminate DCS with BEL; Ghostty only terminates DCS on ST (or BEL? ignore BEL in DCS).
				p.contAppend(b)
			} else if b != 0x7F {
				p.appendString(b, maxDCSBytes)
				p.contAppend(b)
			}

		case stDCSIgnore:
			p.contAppend(b)

		case stOSCString:
			if b == 0x07 {
				p.state = stGround
				p.contClear()
				if !p.strOverflow {
					t.oscDispatch(p.strBuf, false)
				}
			} else if b >= 0x20 || b == 0x09 {
				p.appendString(b, maxOSCBytes)
				p.contAppend(b)
			} else {
				p.contAppend(b)
			}

		case stSOSPMAPC:
			if p.stringCmd == '_' {
				p.appendString(b, maxAPCBytes)
			}
			p.contAppend(b)
		}
	}
}

func (p *parser) dispatchString(t *Terminal, prev parserState, st bool) {
	if p.strOverflow {
		return
	}
	switch prev {
	case stOSCString:
		t.oscDispatch(p.strBuf, st)
	case stDCSPassthrough:
		if len(p.strBuf) > 0 {
			final := p.strBuf[0]
			payload := p.strBuf[1:]
			t.dcsDispatch(p.privateMarker, p.params[:p.numParams], p.intermediates[:p.numInterm], final, payload)
		}
	case stSOSPMAPC:
		if p.stringCmd == '_' {
			t.apcDispatch(p.strBuf)
		}
	}
}
