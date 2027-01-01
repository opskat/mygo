package vt

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

func (t *Terminal) oscDispatch(raw []byte, st bool) {
	term := "\x07"
	if st {
		term = "\x1b\\"
	}
	// Parse numeric command before first ';'.
	cmdStr, rest, hasSemi := strings.Cut(string(raw), ";")
	cmd, err := strconv.Atoi(cmdStr)
	if err != nil {
		return
	}

	switch cmd {
	case 0, 2: // Window title (0 = icon + title, 2 = title)
		if !hasSemi {
			rest = ""
		}
		if t.title != rest {
			t.title = rest
			if t.effects.TitleChanged != nil {
				t.effects.TitleChanged()
			}
		}

	case 1: // Icon name (ignored for title)

	case 4: // Palette color set / query
		if !hasSemi {
			return
		}
		t.oscPalette(rest, term)

	case 7: // Working directory
		if !hasSemi {
			rest = ""
		}
		if t.pwd != rest {
			t.pwd = rest
			if t.effects.PwdChanged != nil {
				t.effects.PwdChanged()
			}
		}

	case 8: // Hyperlink: 8;params;uri
		if !hasSemi {
			t.active.cursor.hyperlinkID = 0
			return
		}
		paramPart, uri, ok := strings.Cut(rest, ";")
		if !ok || uri == "" {
			t.active.cursor.hyperlinkID = 0
			return
		}
		id := ""
		for kv := range strings.SplitSeq(paramPart, ":") {
			if k, v, found := strings.Cut(kv, "="); found && k == "id" {
				id = v
			}
		}
		t.active.cursor.hyperlinkID = t.hyperlinks.intern(id, uri)

	case 9: // Desktop notification or ConEmu progress (9;4;state;progress)
		if !hasSemi {
			return
		}
		if strings.HasPrefix(rest, "4;") || rest == "4" {
			t.oscProgress(rest)
		} else if t.effects.Notify != nil {
			t.effects.Notify("", rest)
		}

	case 10, 11, 12: // Dynamic foreground / background / cursor color
		if !hasSemi {
			return
		}
		t.oscDynamicColor(cmd, rest, term)

	case 22: // Mouse pointer shape
		if !hasSemi {
			return
		}
		t.oscMouseShape(rest)

	case 52: // Clipboard write / read
		if !hasSemi {
			return
		}
		t.oscClipboard52(rest, term)

	case 104: // Reset palette color(s)
		t.oscResetPalette(rest, hasSemi)

	case 110:
		t.hasDynFg = false
		t.fullDirty = true
		t.touch()
	case 111:
		t.hasDynBg = false
		t.fullDirty = true
		t.touch()
	case 112:
		t.hasDynCursor = false
		t.fullDirty = true
		t.touch()

	case 133: // Semantic prompt (FinalTerm / Ghostty shell integration)
		if !hasSemi {
			return
		}
		t.oscSemanticPrompt(rest)

	case 777: // rxvt notification: 777;notify;title;body
		if !hasSemi {
			return
		}
		sub, after, ok := strings.Cut(rest, ";")
		if ok && sub == "notify" && t.effects.Notify != nil {
			title, body, _ := strings.Cut(after, ";")
			t.effects.Notify(title, body)
		}

	case 5522: // Kitty clipboard protocol
		if !hasSemi {
			return
		}
		t.oscKittyClipboard(rest, term)
	}
}

func (t *Terminal) oscProgress(rest string) {
	if t.effects.Progress == nil {
		return
	}
	parts := strings.Split(rest, ";")
	// parts[0] == "4"
	state := 0
	if len(parts) >= 2 && parts[1] != "" {
		if v, err := strconv.Atoi(parts[1]); err == nil {
			state = v
		}
	}
	prog := -1
	if len(parts) >= 3 && parts[2] != "" {
		if v, err := strconv.Atoi(parts[2]); err == nil {
			prog = max(0, min(v, 100))
		}
	}
	if state >= 0 && state <= 4 {
		t.effects.Progress(state, prog)
	}
}

func (t *Terminal) oscPalette(rest, term string) {
	parts := strings.Split(rest, ";")
	for i := 0; i+1 < len(parts); i += 2 {
		idx, err := strconv.Atoi(parts[i])
		if err != nil || idx < 0 || idx > 255 {
			continue
		}
		spec := parts[i+1]
		if spec == "?" {
			c := t.effectivePalette(idx)
			t.writePTY(fmt.Appendf(nil, "\x1b]4;%d;rgb:%02x%02x/%02x%02x/%02x%02x%s",
				idx, c.R, c.R, c.G, c.G, c.B, c.B, term))
			continue
		}
		if c, ok := parseXColor(spec); ok {
			t.dynPalette[idx] = c
			t.hasDynPal[idx] = true
			t.fullDirty = true
			t.touch()
		}
	}
}

func (t *Terminal) oscResetPalette(rest string, hasSemi bool) {
	if !hasSemi || rest == "" {
		clear(t.hasDynPal[:])
		t.fullDirty = true
		t.touch()
		return
	}
	for p := range strings.SplitSeq(rest, ";") {
		if idx, err := strconv.Atoi(p); err == nil && idx >= 0 && idx <= 255 {
			t.hasDynPal[idx] = false
		}
	}
	t.fullDirty = true
	t.touch()
}

func (t *Terminal) oscDynamicColor(startCmd int, rest, term string) {
	parts := strings.Split(rest, ";")
	for i, spec := range parts {
		cmd := startCmd + i
		if cmd > 12 {
			break
		}
		if spec == "?" {
			var c RGB
			var has bool
			switch cmd {
			case 10:
				c, has = t.effectiveFg()
			case 11:
				c, has = t.effectiveBg()
			case 12:
				c, has = t.effectiveCursorColor()
			}
			if has {
				t.writePTY(fmt.Appendf(nil, "\x1b]%d;rgb:%02x%02x/%02x%02x/%02x%02x%s",
					cmd, c.R, c.R, c.G, c.G, c.B, c.B, term))
			}
			continue
		}
		if c, ok := parseXColor(spec); ok {
			switch cmd {
			case 10:
				t.dynFg = c
				t.hasDynFg = true
			case 11:
				t.dynBg = c
				t.hasDynBg = true
			case 12:
				t.dynCursor = c
				t.hasDynCursor = true
			}
			t.fullDirty = true
			t.touch()
		}
	}
}

// parseXColor parses X11 color specs: "rgb:rr/gg/bb", "rgb:rrrr/gggg/bbbb",
// "#rrggbb", "#rgb", "#rrrrggggbbbb".
func parseXColor(spec string) (RGB, bool) {
	if strings.HasPrefix(spec, "rgb:") {
		parts := strings.Split(spec[4:], "/")
		if len(parts) != 3 {
			return RGB{}, false
		}
		r, ok1 := parseHexComp(parts[0])
		g, ok2 := parseHexComp(parts[1])
		b, ok3 := parseHexComp(parts[2])
		if ok1 && ok2 && ok3 {
			return RGB{r, g, b}, true
		}
		return RGB{}, false
	}
	if strings.HasPrefix(spec, "#") {
		h := spec[1:]
		switch len(h) {
		case 3:
			r, ok1 := parseHexComp(h[0:1])
			g, ok2 := parseHexComp(h[1:2])
			b, ok3 := parseHexComp(h[2:3])
			if ok1 && ok2 && ok3 {
				return RGB{r, g, b}, true
			}
		case 6:
			r, ok1 := parseHexComp(h[0:2])
			g, ok2 := parseHexComp(h[2:4])
			b, ok3 := parseHexComp(h[4:6])
			if ok1 && ok2 && ok3 {
				return RGB{r, g, b}, true
			}
		case 12:
			r, ok1 := parseHexComp(h[0:4])
			g, ok2 := parseHexComp(h[4:8])
			b, ok3 := parseHexComp(h[8:12])
			if ok1 && ok2 && ok3 {
				return RGB{r, g, b}, true
			}
		}
	}
	return RGB{}, false
}

func parseHexComp(s string) (uint8, bool) {
	if len(s) < 1 || len(s) > 4 {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, false
	}
	switch len(s) {
	case 1:
		return uint8(v * 0x11), true
	case 2:
		return uint8(v), true
	case 3:
		return uint8(v >> 4), true
	case 4:
		return uint8(v >> 8), true
	}
	return 0, false
}

var mouseShapeNames = map[string]int{
	"default": 0, "context-menu": 1, "help": 2, "pointer": 3, "progress": 4,
	"wait": 5, "cell": 6, "crosshair": 7, "text": 8, "vertical-text": 9,
	"alias": 10, "copy": 11, "move": 12, "no-drop": 13, "not-allowed": 14,
	"grab": 15, "grabbing": 16, "all-scroll": 17, "col-resize": 18, "row-resize": 19,
	"n-resize": 20, "e-resize": 21, "s-resize": 22, "w-resize": 23,
	"ne-resize": 24, "nw-resize": 25, "se-resize": 26, "sw-resize": 27,
	"ew-resize": 28, "ns-resize": 29, "nesw-resize": 30, "nwse-resize": 31,
	"zoom-in": 32, "zoom-out": 33,
	// Common X11 aliases
	"left_ptr": 0, "hand2": 3, "xterm": 8, "watch": 5, "cross": 7,
}

func (t *Terminal) oscMouseShape(spec string) {
	if spec == "" {
		t.mouseShape = 8 // text (I-beam)
		return
	}
	if idx, ok := mouseShapeNames[spec]; ok {
		t.mouseShape = idx
	}
}

func (t *Terminal) oscSemanticPrompt(rest string) {
	s := t.active
	parts := strings.Split(rest, ";")
	if len(parts) == 0 || parts[0] == "" {
		return
	}
	kind := parts[0]
	opts := parts[1:]

	switch kind {
	case "A", "P":
		isCont := false
		redraw := false
		for _, o := range opts {
			if k, v, ok := strings.Cut(o, "="); ok {
				switch k {
				case "k":
					if v == "c" || v == "s" {
						isCont = true
					}
				case "redraw":
					if v == "1" || v == "true" {
						redraw = true
					} else if v == "0" || v == "false" {
						redraw = false
					}
				}
			}
		}
		if kind == "A" {
			// Fresh line if cursor is not at column 0 and this is A (unless k=c).
			if !isCont && s.cursor.x > 0 {
				s.pendingWrap = false
				s.cursor.x = s.marginLeft
				s.linefeed(t, false)
			}
			s.promptRedraw = redraw || s.promptRedraw
			for _, o := range opts {
				if o == "redraw=0" {
					s.promptRedraw = false
				} else if o == "redraw=1" {
					s.promptRedraw = true
				}
			}
		}
		t.inPrompt = true
		r := s.activeRow(s.cursor.y)
		if isCont {
			r.prompt = PromptContinuation
		} else {
			r.prompt = PromptStart
		}
		r.dirtyGen = t.nextDirty()
		t.touch()

	case "B":
		// End of prompt, start of user input (still inside prompt for clicking/wrapping).
		t.inPrompt = true

	case "C":
		// Start of command output.
		t.inPrompt = false
		if s.cursor.x == 0 {
			r := s.activeRow(s.cursor.y)
			if r.prompt != NoPrompt {
				r.prompt = NoPrompt
				r.dirtyGen = t.nextDirty()
				t.touch()
			}
		}

	case "D":
		// Command finished (exits prompt state without clearing existing row mark).
		t.inPrompt = false
	}
}

func (t *Terminal) oscClipboard52(rest, term string) {
	sel, payload, ok := strings.Cut(rest, ";")
	if !ok {
		return
	}
	primary := strings.ContainsAny(sel, "ps") && !strings.Contains(sel, "c")
	if sel == "" {
		sel = "c"
	}

	if payload == "?" {
		prefix := "\x1b]52;" + sel + ";"
		refusal := []byte(prefix + term)
		if t.effects.ClipboardRead == nil {
			t.writePTY(refusal)
			return
		}
		req := ClipboardRead{
			Mimes:   []string{"text/plain"},
			Primary: primary,
		}
		reply, ans := t.effects.ClipboardRead(req)
		switch ans {
		case ClipboardAnswered:
			out := make([]byte, 0, len(prefix)+len(term)+32)
			out = append(out, prefix...)
			if data := reply.Contents["text/plain"]; len(data) > 0 {
				out = base64.StdEncoding.AppendEncode(out, data)
			}
			out = append(out, term...)
			t.writePTY(out)
		case ClipboardDeferred:
			if d := reply.Deferred; d != nil {
				d.kitty = false
				d.prefix = []byte(prefix)
				d.terminator = []byte(term)
				d.refusal = refusal
				d.mimes = req.Mimes
				d.primary = primary
				return
			}
			t.writePTY(refusal)
		default: // ClipboardRefused
			t.writePTY(refusal)
		}
		return
	}

	// Write clipboard.
	if t.effects.Clipboard == nil {
		return
	}
	if payload == "" {
		t.effects.Clipboard("", primary)
		return
	}
	decoded, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		// Try raw std encoding without padding.
		decoded, err = base64.RawStdEncoding.DecodeString(payload)
		if err != nil {
			return
		}
	}
	t.effects.Clipboard(string(decoded), primary)
}

func (t *Terminal) oscKittyClipboard(rest, term string) {
	meta, payload, _ := strings.Cut(rest, ";")
	var typ, id, loc, pw, name, mime string
	for kv := range strings.SplitSeq(meta, ":") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		switch k {
		case "type":
			typ = v
		case "id":
			id = v
		case "loc":
			loc = v
		case "pw":
			pw = v
		case "name":
			name = v
		case "mime":
			mime = v
		}
	}
	primary := loc == "primary"

	switch typ {
	case "read":
		// Decode requested MIME types from base64 payload (space-separated).
		var rawMimes []byte
		if payload != "" {
			if b, err := base64.StdEncoding.DecodeString(payload); err == nil {
				rawMimes = b
			} else if b, err := base64.RawStdEncoding.DecodeString(payload); err == nil {
				rawMimes = b
			}
		}
		var mimes []string
		list := false
		for tok := range strings.FieldsSeq(string(rawMimes)) {
			if tok == "." {
				list = true
			} else {
				mimes = append(mimes, tok)
			}
		}
		granted := false
		canRemember := pw != "" && name != ""
		if pw != "" && t.pastePassword != "" && pw == t.pastePassword {
			granted = true
			t.pastePassword = "" // one-time use
		}

		d := &DeferredClipboardRead{
			kitty:      true,
			terminator: []byte(term),
			mimes:      mimes,
			list:       list,
			primary:    primary,
			id:         id,
		}
		// Build EPERM refusal packet.
		var ref bytes.Buffer
		ref.WriteString("\x1b]5522;type=read:status=EPERM")
		if primary {
			ref.WriteString(":loc=primary")
		}
		if id != "" {
			ref.WriteString(":id=")
			ref.WriteString(id)
		}
		ref.WriteString(term)
		d.refusal = ref.Bytes()

		if t.effects.ClipboardRead == nil {
			return // refused silently
		}
		req := ClipboardRead{
			Mimes:       mimes,
			List:        list,
			Primary:     primary,
			Granted:     granted,
			CanRemember: canRemember,
		}
		reply, ans := t.effects.ClipboardRead(req)
		switch ans {
		case ClipboardAnswered:
			if len(reply.Contents) > 0 || (list && len(reply.Available) > 0) {
				t.writePTY(d.kittyAnswer(reply.Contents, reply.Available))
			} else {
				t.writePTY(d.refusal)
			}
		case ClipboardDeferred:
			if reply.Deferred != nil {
				*reply.Deferred = *d
				return
			}
		default: // ClipboardRefused: stay silent for OSC 5522 (matching native wrapper).
		}

	case "write":
		t.kittyWriteLoc = primary
		t.kittyWriteMime = ""
		t.kittyWriteBuf = t.kittyWriteBuf[:0]
		t.kittyWriteActive = true
		if payload == "" && mime == "" {
			// Wait for wdata or empty write.
		}

	case "wdata":
		if !t.kittyWriteActive {
			return
		}
		m := mime
		if m != "" {
			if b, err := base64.StdEncoding.DecodeString(m); err == nil {
				m = string(b)
			}
		}
		if payload == "" {
			// End of write transmission.
			t.kittyWriteActive = false
			if t.effects.Clipboard != nil {
				if t.kittyWriteMime == "" || strings.HasPrefix(t.kittyWriteMime, "text/") {
					t.effects.Clipboard(string(t.kittyWriteBuf), t.kittyWriteLoc)
				}
			}
			t.kittyWriteBuf = t.kittyWriteBuf[:0]
			return
		}
		if m != "" {
			t.kittyWriteMime = m
		}
		if b, err := base64.StdEncoding.DecodeString(payload); err == nil && len(t.kittyWriteBuf)+len(b) <= maxOSCBytes {
			t.kittyWriteBuf = append(t.kittyWriteBuf, b...)
		}
	}
}
