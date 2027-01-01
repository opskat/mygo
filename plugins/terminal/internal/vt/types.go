// Package vt implements a pure Go terminal emulator (VT500/xterm/Kitty).
//
// Nothing here is safe for concurrent use: callers serialize the calls on a
// Terminal and on what is made from it.
package vt

import (
	"fmt"
	"strconv"
	"strings"
)

// RGB is an 8-bit sRGB color.
type RGB struct{ R, G, B uint8 }

// Scrollbar is the rows of the screen and its scrollback, the first row of
// the viewport and how many rows it shows.
type Scrollbar struct {
	Total, Offset, Len uint64
}

// RowID identifies a row across render state updates.
type RowID struct{ bits [2]uint64 }

// CursorStyle is the shape of the cursor.
type CursorStyle int32

const (
	CursorBar CursorStyle = iota
	CursorBlock
	CursorUnderline
	CursorBlockHollow
)

// Mode is a terminal mode: a DEC private mode, or an ANSI one with bit 15.
type Mode uint16

// Modes.
const (
	ModeCursorKeys     Mode = 1
	ModeAutowrap       Mode = 7
	ModeCursorVisible  Mode = 25
	ModeFocusEvent     Mode = 1004
	ModeAltScroll      Mode = 1007
	ModeBracketedPaste Mode = 2004
	// ModePasteEvents has a paste tell the program what the clipboard
	// holds, which it reads itself (the Kitty clipboard protocol).
	ModePasteEvents Mode = 5522
	ModeSyncOutput  Mode = 2026
	ModeGraphemes   Mode = 2027
	// ModeColorScheme has the terminal tell the program when its colors
	// go from light to dark or back (CSI ? 997 ; 1 n for dark, 2 light).
	ModeColorScheme Mode = 2031
)

// TermColors are a terminal's colors; a color neither a program set nor a
// default gave is not Has.
type TermColors struct {
	Foreground, Background, Cursor          RGB
	HasForeground, HasBackground, HasCursor bool
	Palette                                 [256]RGB
}

// RowPrompt is how a row belongs to a shell's prompt, which the shell
// marks with OSC 133 (shell integration).
type RowPrompt int32

const (
	NoPrompt RowPrompt = iota
	// PromptStart is the row a prompt starts on (OSC 133;A).
	PromptStart
	// PromptContinuation is a row the prompt or its input goes on over:
	// one a long command wraps onto, or a prompt's next line.
	PromptContinuation
)

// Dirty is how much of a frame changed.
type Dirty int32

const (
	Clean Dirty = iota
	Partial
	Full
)

// Colors are the colors of a frame: those programs set, else the defaults.
type Colors struct {
	Background, Foreground RGB
	// Cursor is the cursor's color when HasCursor is set; it takes the
	// text's otherwise.
	Cursor    RGB
	HasCursor bool
	Palette   [256]RGB
}

// Cursor is the cursor of a frame.
type Cursor struct {
	// InView reports that the cursor is in the viewport, at column X of
	// row Y; WideTail that it is on the second half of a wide character.
	InView   bool
	X, Y     int
	WideTail bool
	// Visible reports that programs show the cursor, Blinking that it
	// blinks, Password that the program reads a password.
	Visible, Blinking, Password bool
	Style                       CursorStyle
}

// Wide is how wide a cell's character is.
type Wide uint8

const (
	Narrow Wide = iota
	// WideChar takes this cell and the next, a SpacerTail.
	WideChar
	SpacerTail
	// SpacerHead ends a soft-wrapped row before a wide character that did
	// not fit.
	SpacerHead
)

// Cell is a cell of a row.
type Cell struct {
	// Codepoint is the character, 0 for none; Grapheme reports more
	// codepoints after it (CellGraphemes).
	Codepoint rune
	Grapheme  bool
	// Style identifies the cell's style (CellStyle) among the row's
	// cells: 0 is the default.
	Style     uint16
	Wide      Wide
	Hyperlink bool
	// Background is the color of a cell without text whose background
	// a program filled, when HasBackground; Palette tells that it is
	// the palette's color of index Background.R.
	Background    RGB
	HasBackground bool
	Palette       bool
}

// Color is the color of a style: none (the default), an index of the
// palette, or an RGB color.
type Color struct {
	Kind  uint8 // 0 none, 1 palette, 2 RGB
	Index uint8
	RGB   RGB
}

// Underline styles.
const (
	UnderlineNone = iota
	UnderlineSingle
	UnderlineDouble
	UnderlineCurly
	UnderlineDotted
	UnderlineDashed
)

// Style is how a cell's text shows.
type Style struct {
	FG, BG, UnderlineColor                                                  Color
	Bold, Italic, Faint, Blink, Inverse, Invisible, Strikethrough, Overline bool
	Underline                                                               int
}

// SGR returns the SGR sequence that sets the style from none.
func (s Style) SGR() string {
	p := []string{"0"}
	add := func(on bool, code string) {
		if on {
			p = append(p, code)
		}
	}
	add(s.Bold, "1")
	add(s.Faint, "2")
	add(s.Italic, "3")
	switch s.Underline {
	case UnderlineNone:
	case UnderlineSingle:
		p = append(p, "4")
	default:
		p = append(p, "4:"+strconv.Itoa(s.Underline))
	}
	add(s.Blink, "5")
	add(s.Inverse, "7")
	add(s.Invisible, "8")
	add(s.Strikethrough, "9")
	add(s.Overline, "53")
	for _, c := range []struct {
		c    Color
		base string
	}{{s.FG, "38"}, {s.BG, "48"}, {s.UnderlineColor, "58"}} {
		switch c.c.Kind {
		case 1:
			p = append(p, c.base+":5:"+strconv.Itoa(int(c.c.Index)))
		case 2:
			p = append(p, fmt.Sprintf("%s:2::%d:%d:%d", c.base, c.c.RGB.R, c.c.RGB.G, c.c.RGB.B))
		}
	}
	return "\x1b[" + strings.Join(p, ";") + "m"
}

// ClipboardRead is a program's request to read the clipboard.
type ClipboardRead struct {
	Mimes       []string
	List        bool
	Primary     bool
	Granted     bool
	CanRemember bool
}

// ClipboardReply answers a ClipboardRead.
type ClipboardReply struct {
	Contents  map[string][]byte
	Available []string
	Deferred  *DeferredClipboardRead
}

// Effects are what a terminal asks of its embedder while it processes
// output, all optional. They run during Terminal.Write, which they must
// not call.
type Effects struct {
	WritePTY      func(p []byte)
	Bell          func()
	TitleChanged  func()
	PwdChanged    func()
	RenderHold    func(held bool)
	Clipboard     func(text string, primary bool) bool
	ClipboardRead func(req ClipboardRead) (reply ClipboardReply, answer ClipboardAnswer)
	Size          func() (cols, rows, cellWidth, cellHeight int)
	Dark          func() bool
	Notify        func(title, body string)
	Progress      func(state, progress int)
}

// GridRef identifies a cell of the terminal, valid until the terminal next
// changes.
type GridRef struct {
	row      *gridRow
	id       uint64
	x        uint16
	screenID uint8
}

// Selection is two cells of the terminal, inclusive, valid until the
// terminal next changes.
type Selection struct {
	start, end GridRef
	rectangle  bool
}

// Ends returns the cells a selection starts and ends at.
func (s *Selection) Ends() (start, end *GridRef) { return &s.start, &s.end }

// Result is an error code kept for API compatibility.
type Result int32

const (
	OutOfMemory Result = -1
	Invalid     Result = -2
	OutOfSpace  Result = -3
	NoValue     Result = -4
	IOError     Result = -5
	Exceeded    Result = -6
	Rejected    Result = -7
)

func (r Result) Error() string {
	switch r {
	case OutOfMemory:
		return "vt: out of memory"
	case Invalid:
		return "vt: invalid value"
	case OutOfSpace:
		return "vt: out of space"
	case NoValue:
		return "vt: no value"
	case IOError:
		return "vt: I/O error"
	case Exceeded:
		return "vt: limit exceeded"
	case Rejected:
		return "vt: rejected"
	}
	return fmt.Sprintf("vt: error %d", int32(r))
}

// defaultPalette is Ghostty's default 256-color palette.
var defaultPalette = func() (p [256]RGB) {
	ansi := [16]RGB{
		{29, 31, 33}, {204, 102, 102}, {181, 189, 104}, {240, 198, 116},
		{129, 162, 190}, {178, 148, 187}, {138, 190, 183}, {197, 200, 198},
		{102, 102, 102}, {213, 78, 83}, {185, 202, 74}, {231, 197, 71},
		{122, 166, 218}, {195, 151, 216}, {112, 192, 177}, {234, 234, 234},
	}
	copy(p[:16], ansi[:])
	levels := [6]uint8{0, 0x5f, 0x87, 0xaf, 0xd7, 0xff}
	for i := range 216 {
		p[16+i] = RGB{levels[i/36], levels[(i/6)%6], levels[i%6]}
	}
	for i := range 24 {
		v := uint8(8 + 10*i)
		p[232+i] = RGB{v, v, v}
	}
	return p
}()

func clamp16(v int) int { return max(1, min(v, 0xFFFF)) }
