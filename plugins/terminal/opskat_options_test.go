package terminal

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal/internal/vt"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSearchWithOptions(t *testing.T) {
	term, err := New(Options{Conn: newPipe(), NoExitMessage: true})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	term.Feed([]byte("foo Foo fooBar bar\r\n123 abc 456\r\n"))

	tt := newTester(func() { show(term) }, 640, 240)
	defer tt.Close()

	// Case-insensitive default finds all 3 occurrences of "foo".
	term.SearchWith("foo", SearchOptions{})
	tt.Advance(20 * time.Millisecond)
	if st := term.SearchStatus(); st.Total != 3 {
		t.Fatalf("case-insensitive total = %d, want 3", st.Total)
	}

	// Case-sensitive finds 2 ("foo" and "fooBar").
	term.SearchWith("foo", SearchOptions{CaseSensitive: true})
	tt.Advance(20 * time.Millisecond)
	if st := term.SearchStatus(); st.Total != 2 {
		t.Fatalf("case-sensitive total = %d, want 2", st.Total)
	}

	// Whole-word case-sensitive finds 1 ("foo").
	term.SearchWith("foo", SearchOptions{CaseSensitive: true, WholeWord: true})
	tt.Advance(20 * time.Millisecond)
	if st := term.SearchStatus(); st.Total != 1 {
		t.Fatalf("whole-word case-sensitive total = %d, want 1", st.Total)
	}

	// Regex finds 2 numeric tokens ("123" and "456").
	term.SearchWith(`\d+`, SearchOptions{Regex: true})
	tt.Advance(20 * time.Millisecond)
	if st := term.SearchStatus(); st.Total != 2 {
		t.Fatalf("regex total = %d, want 2", st.Total)
	}

	// Invalid regex produces 0 matches cleanly without panicking.
	term.SearchWith(`[unclosed`, SearchOptions{Regex: true})
	tt.Advance(20 * time.Millisecond)
	if st := term.SearchStatus(); st.Total != 0 {
		t.Fatalf("invalid regex total = %d, want 0", st.Total)
	}
}

func TestOnKeyEventAndPointerAndSetters(t *testing.T) {
	var gotKey ui.KeyEvent
	var gotPtr ui.PointerEvent
	term, err := New(Options{
		Conn:              newPipe(),
		NoExitMessage:     true,
		NoDefaultKeybinds: true,
		NoContextMenu:     true,
		OnKeyEvent: func(ev ui.KeyEvent) bool {
			gotKey = ev
			return ev.Key == ui.KeyF && ev.Mods == ui.Super
		},
		OnPointer: func(ev ui.PointerEvent) bool {
			gotPtr = ev
			return ev.Button == 1
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	term.SetNoClipboardWrite(true)
	term.SetScrollback(2 << 20)
	term.SetLinkColor(style.Hex("#61afef"))
	if term.MouseTracking() {
		t.Fatal("MouseTracking should be false initially")
	}
	term.Feed([]byte("\x1b[?1000hhttps://example.com/test.\r\n"))
	if !term.MouseTracking() {
		t.Fatal("MouseTracking should be true after DECSET 1000")
	}

	tt := newTester(func() { show(term) }, 640, 240)
	defer tt.Close()

	tt.Key(ui.Super, ui.KeyF)
	if gotKey.Key != ui.KeyF || gotKey.Mods != ui.Super {
		t.Fatalf("OnKeyEvent got %+v, want KeyF+Super", gotKey)
	}
	tt.PressButton(pt(20, 20), 1, 1)
	if gotPtr.Button != 1 {
		t.Fatalf("OnPointer got %+v, want button 1", gotPtr)
	}
}

func TestScrollbackLinesNarrowWideAndReflow(t *testing.T) {
	// Narrow output: exact N=10 scrollback lines retained.
	term, err := New(Options{Conn: newPipe(), NoExitMessage: true, ScrollbackLines: 10})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Resize(40, 5)
	for i := range 50 {
		term.Feed([]byte(fmt.Sprintf("line-%03d\r\n", i)))
	}
	vp := term.Viewport()
	if sb := vp.Total - vp.Rows; sb != 10 {
		t.Fatalf("narrow scrollback lines = %d, want 10 (total=%d rows=%d)", sb, vp.Total, vp.Rows)
	}

	// Wide 200-column colored output: exact N=15 scrollback lines retained (byte cap would have evicted early).
	term.SetScrollbackLines(15)
	term.Resize(200, 5)
	wideLine := "\x1b[38;2;255;100;50m" + strings.Repeat("W", 190) + "\x1b[0m\r\n"
	for range 60 {
		term.Feed([]byte(wideLine))
	}
	vp = term.Viewport()
	if sb := vp.Total - vp.Rows; sb != 15 {
		t.Fatalf("wide colored scrollback lines = %d, want 15 (total=%d rows=%d)", sb, vp.Total, vp.Rows)
	}

	// After reflow to narrower width (causes lines to wrap into more rows), scrollback still stays <= 15 lines.
	term.Resize(50, 5)
	vp = term.Viewport()
	if sb := vp.Total - vp.Rows; sb != 15 {
		t.Fatalf("after reflow scrollback lines = %d, want 15 (total=%d rows=%d)", sb, vp.Total, vp.Rows)
	}
}

func TestDrawBoldInBrightColors(t *testing.T) {
	th := &Theme{
		Foreground: style.Hex("#e7ecf0"),
		Background: style.Hex("#09121c"),
		Palette: [16]style.Color{
			style.Hex("#000000"), style.Hex("#aa0000"), style.Hex("#00aa00"), style.Hex("#aaaa00"),
			style.Hex("#0000aa"), style.Hex("#aa00aa"), style.Hex("#00aaaa"), style.Hex("#aaaaaa"),
			style.Hex("#555555"), style.Hex("#ff5555"), style.Hex("#55ff55"), style.Hex("#ffff55"),
			style.Hex("#5555ff"), style.Hex("#ff55ff"), style.Hex("#55ffff"), style.Hex("#ffffff"),
		},
	}
	term, err := New(Options{Conn: newPipe(), NoExitMessage: true, Theme: th, DrawBoldInBrightColors: true})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	tt := newTester(func() { show(term) }, 320, 120)
	defer tt.Close()

	// Palette index 2 (green) with bold -> bright green (index 10 = #55ff55).
	r := term.v.resolve(vt.Style{Bold: true, FG: vt.Color{Kind: 1, Index: 2}})
	if r.fg != style.Hex("#55ff55") {
		t.Fatalf("bold palette 2 fg = %v, want #55ff55", r.fg)
	}
	// Palette index 10 (>= 8) stays index 10.
	r = term.v.resolve(vt.Style{Bold: true, FG: vt.Color{Kind: 1, Index: 10}})
	if r.fg != style.Hex("#55ff55") {
		t.Fatalf("bold palette 10 fg = %v, want #55ff55", r.fg)
	}
	// RGB color stays unchanged.
	r = term.v.resolve(vt.Style{Bold: true, FG: vt.Color{Kind: 2, RGB: vt.RGB{R: 12, G: 34, B: 56}}})
	if r.fg != style.RGB(12, 34, 56) {
		t.Fatalf("bold RGB fg = %v, want RGB(12,34,56)", r.fg)
	}
	// Non-bold palette 2 stays #00aa00.
	r = term.v.resolve(vt.Style{Bold: false, FG: vt.Color{Kind: 1, Index: 2}})
	if r.fg != style.Hex("#00aa00") {
		t.Fatalf("normal palette 2 fg = %v, want #00aa00", r.fg)
	}
}

func TestXtermMetricsAndCustomGlyphs(t *testing.T) {
	for _, r := range []rune{'─', '━', '═', '╭', '╮', '╯', '╰', '╌', '┄', '┈', '╎', '┆', '┊', '░', '▒', '▓', '\ue0b0', '\ue0b1', '\ue0b2', '\ue0b3', '\ue0b4', '\ue0b6'} {
		if !xtermDrawn(r) {
			t.Fatalf("xtermDrawn(%q U+%04X) = false, want true", r, r)
		}
	}
	term, err := New(Options{
		Conn:                  newPipe(),
		NoExitMessage:         true,
		CursorInactiveOutline: true,
		Font:                  Font{Family: "Menlo, monospace", Size: 14, XtermMetrics: true},
		Padding:               Padding{X: -1, Y: -1},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Feed([]byte("╭─╌┄┈─╮ ╔═╗ ░▒▓ \ue0b0\ue0b2\r\n"))
	tt := ui.NewTester(func() {
		View(term).Style(style.Width(616), style.Height(576))
	}, 616, 576)
	defer tt.Close()
	tt.SetScale(2)
	tt.Frame()
	tt.Frame()
	vp := term.Viewport()
	if vp.Cols != 77 || vp.Rows != 36 {
		t.Fatalf("14px Menlo @2x in 616x576: cols=%d rows=%d, want 77x36", vp.Cols, vp.Rows)
	}
}

func TestXtermBoxStrokeAntialiasing(t *testing.T) {
	term, err := New(Options{
		Conn:          newPipe(),
		NoExitMessage: true,
		Font:          Font{Family: "Menlo, monospace", Size: 14, XtermMetrics: true},
		Padding:       Padding{X: -1, Y: -1},
		Theme:         &Theme{Foreground: style.Hex("#ffffff"), Background: style.Hex("#000000")},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Feed([]byte("─\r\n"))
	tt := ui.NewTester(func() {
		View(term).Style(style.Width(80), style.Height(32))
	}, 80, 32)
	defer tt.Close()
	tt.SetScale(2)
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	// xterm.js addon-webgl strokes ─ at device y = 15.5..17.5 of a 32px cell:
	// rows 15 and 17 are 50% covered and row 16 is fully covered.
	want := map[int]uint32{15: 128, 16: 255, 17: 128}
	for y := range 32 {
		r, _, _, _ := img.At(8, y).RGBA()
		got := r >> 8
		if exp, ok := want[y]; ok {
			if got != exp {
				t.Fatalf("row %d coverage = %d, want %d", y, got, exp)
			}
		} else if got != 0 {
			t.Fatalf("row %d coverage = %d, want 0", y, got)
		}
	}
}
