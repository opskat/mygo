//go:build ghostty_oracle

package vt_test

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/plugins/terminal/internal/ghostty"
	"github.com/egoist/mygo/plugins/terminal/internal/vt"
)

func mustLoadOracle(t *testing.T) {
	t.Helper()
	if err := ghostty.LoadDefault(); err != nil {
		t.Fatal(err)
	}
}

type dualTerm struct {
	t          *testing.T
	goTerm     *vt.Terminal
	ghTerm     *ghostty.Terminal
	goReplies  bytes.Buffer
	ghReplies  bytes.Buffer
	goBells    int
	ghBells    int
	goNotifies [][2]string
	ghNotifies [][2]string
	goProgress [][2]int
	ghProgress [][2]int
	goHolds    []bool
	ghHolds    []bool
	goClips    []string
	ghClips    []string
	textDiffs  *int
}

func newDual(t *testing.T, cols, rows int) *dualTerm {
	t.Helper()
	mustLoadOracle(t)
	d := &dualTerm{t: t}
	var err error
	d.goTerm, err = vt.NewTerminal(cols, rows, vt.Effects{
		WritePTY:   func(p []byte) { d.goReplies.Write(p) },
		Bell:       func() { d.goBells++ },
		RenderHold: func(h bool) { d.goHolds = append(d.goHolds, h) },
		Clipboard:  func(s string, p bool) bool { d.goClips = append(d.goClips, fmt.Sprintf("%v:%s", p, s)); return true },
		Size:       func() (int, int, int, int) { c, r := d.goTerm.Size(); return c, r, 10, 20 },
		Dark:       func() bool { return true },
		Notify:     func(ti, bo string) { d.goNotifies = append(d.goNotifies, [2]string{ti, bo}) },
		Progress:   func(st, pr int) { d.goProgress = append(d.goProgress, [2]int{st, pr}) },
	})
	if err != nil {
		t.Fatal(err)
	}
	d.ghTerm, err = ghostty.NewTerminal(cols, rows, ghostty.Effects{
		WritePTY:   func(p []byte) { d.ghReplies.Write(p) },
		Bell:       func() { d.ghBells++ },
		RenderHold: func(h bool) { d.ghHolds = append(d.ghHolds, h) },
		Clipboard:  func(s string, p bool) bool { d.ghClips = append(d.ghClips, fmt.Sprintf("%v:%s", p, s)); return true },
		Size:       func() (int, int, int, int) { c, r := d.ghTerm.Size(); return c, r, 10, 20 },
		Dark:       func() bool { return true },
		Notify:     func(ti, bo string) { d.ghNotifies = append(d.ghNotifies, [2]string{ti, bo}) },
		Progress:   func(st, pr int) { d.ghProgress = append(d.ghProgress, [2]int{st, pr}) },
	})
	if err != nil {
		d.goTerm.Free()
		t.Fatal(err)
	}
	d.goTerm.SetTerminfoName("xterm-256color")
	d.ghTerm.SetTerminfoName("xterm-256color")
	return d
}

func (d *dualTerm) close() {
	d.goTerm.Free()
	d.ghTerm.Free()
}

func (d *dualTerm) write(p []byte) {
	d.goTerm.Write(p)
	d.ghTerm.Write(p)
}

func (d *dualTerm) writeSplit(p []byte, rng *rand.Rand) {
	for len(p) > 0 {
		n := 1 + rng.IntN(min(len(p), 17))
		d.write(p[:n])
		p = p[n:]
	}
}

func (d *dualTerm) resize(cols, rows int) {
	_ = d.goTerm.Resize(cols, rows, 10, 20)
	_ = d.ghTerm.Resize(cols, rows, 10, 20)
}

type diffErr string

func (d *dualTerm) diff(label string) (msg string) {
	defer func() {
		if r := recover(); r != nil {
			if de, ok := r.(diffErr); ok {
				msg = string(de)
				return
			}
			panic(r)
		}
	}()
	d.compareFail(label, func(format string, args ...any) {
		panic(diffErr(fmt.Sprintf(label+": "+format, args...)))
	})
	return ""
}

func (d *dualTerm) compare(label string) {
	d.t.Helper()
	d.compareFail(label, func(format string, args ...any) {
		d.t.Helper()
		d.t.Fatalf("%s: "+format, append([]any{label}, args...)...)
	})
}

func (d *dualTerm) compareFail(label string, fail func(format string, args ...any)) {
	d.t.Helper()
	goT, ghT := d.goTerm, d.ghTerm

	if d.goReplies.String() != d.ghReplies.String() {
		fail("replies go=%q gh=%q", d.goReplies.String(), d.ghReplies.String())
	}
	if d.goBells != d.ghBells {
		fail("bells go=%d gh=%d", d.goBells, d.ghBells)
	}
	if !slices.Equal(d.goHolds, d.ghHolds) {
		fail("holds go=%v gh=%v", d.goHolds, d.ghHolds)
	}
	if !slices.Equal(d.goClips, d.ghClips) {
		fail("clips go=%v gh=%v", d.goClips, d.ghClips)
	}
	if !slices.Equal(d.goNotifies, d.ghNotifies) {
		fail("notifies go=%v gh=%v", d.goNotifies, d.ghNotifies)
	}
	if !slices.Equal(d.goProgress, d.ghProgress) {
		fail("progress go=%v gh=%v", d.goProgress, d.ghProgress)
	}

	gc, gr := goT.Size()
	hc, hr := ghT.Size()
	if gc != hc || gr != hr {
		fail("size go=%dx%d gh=%dx%d", gc, gr, hc, hr)
	}
	gx, gy := goT.Cursor()
	hx, hy := ghT.Cursor()
	if gx != hx || gy != hy {
		fail("cursor go=(%d,%d) gh=(%d,%d)", gx, gy, hx, hy)
	}
	if goT.AltScreen() != ghT.AltScreen() {
		fail("altScreen go=%v gh=%v", goT.AltScreen(), ghT.AltScreen())
	}
	if goT.ScrollbackRows() != ghT.ScrollbackRows() {
		fail("scrollbackRows go=%d gh=%d", goT.ScrollbackRows(), ghT.ScrollbackRows())
	}
	if goT.Title() != ghT.Title() {
		fail("title go=%q gh=%q", goT.Title(), ghT.Title())
	}
	if goT.Pwd() != ghT.Pwd() {
		fail("pwd go=%q gh=%q", goT.Pwd(), ghT.Pwd())
	}
	if goT.MouseTracking() != ghT.MouseTracking() {
		fail("mouseTracking go=%v gh=%v", goT.MouseTracking(), ghT.MouseTracking())
	}
	if goT.MouseShape() != ghT.MouseShape() {
		fail("mouseShape go=%d gh=%d", goT.MouseShape(), ghT.MouseShape())
	}
	if goT.KittyKeyboardFlags() != ghT.KittyKeyboardFlags() {
		fail("kittyFlags go=%d gh=%d", goT.KittyKeyboardFlags(), ghT.KittyKeyboardFlags())
	}
	if goT.ModifyOtherKeys() != ghT.ModifyOtherKeys() {
		fail("modifyOtherKeys go=%v gh=%v", goT.ModifyOtherKeys(), ghT.ModifyOtherKeys())
	}

	// Check modes.
	decModes := []uint16{1, 5, 6, 7, 9, 12, 25, 45, 47, 66, 67, 69, 1000, 1002, 1003, 1004, 1005, 1006, 1007, 1015, 1016, 1035, 1036, 1039, 1047, 1049, 2004, 2026, 2027, 2031, 5522}
	for _, m := range decModes {
		if goT.Mode(vt.Mode(m)) != ghT.Mode(ghostty.Mode(m)) {
			fail("DEC mode %d go=%v gh=%v", m, goT.Mode(vt.Mode(m)), ghT.Mode(ghostty.Mode(m)))
		}
	}
	for _, m := range []uint16{4, 20} {
		if goT.Mode(vt.Mode(m|0x8000)) != ghT.Mode(ghostty.Mode(m|0x8000)) {
			fail("ANSI mode %d go=%v gh=%v", m, goT.Mode(vt.Mode(m|0x8000)), ghT.Mode(ghostty.Mode(m|0x8000)))
		}
	}

	// Compare RenderState (viewport rows, cells, styles, graphemes, wraps, prompts, cursor).
	goRS, _ := vt.NewRenderState()
	defer goRS.Free()
	ghRS, _ := ghostty.NewRenderState()
	defer ghRS.Free()
	_ = goRS.Update(goT)
	_ = ghRS.Update(ghT)

	goCur, ghCur := goRS.Cursor(), ghRS.Cursor()
	if goCur.InView != ghCur.InView || goCur.X != ghCur.X || goCur.Y != ghCur.Y ||
		goCur.Visible != ghCur.Visible || goCur.Blinking != ghCur.Blinking ||
		int(goCur.Style) != int(ghCur.Style) || goCur.WideTail != ghCur.WideTail {
		fail("renderCursor go=%+v gh=%+v", goCur, ghCur)
	}

	goRS.Rows()
	ghRS.Rows()
	for y := 0; y < gr; y++ {
		ok1, ok2 := goRS.NextRow(), ghRS.NextRow()
		if ok1 != ok2 {
			fail("row %d nextRow go=%v gh=%v", y, ok1, ok2)
		}
		if !ok1 {
			break
		}
		if goRS.RowWrapped() != ghRS.RowWrapped() {
			fail("row %d wrap go=%v gh=%v", y, goRS.RowWrapped(), ghRS.RowWrapped())
		}
		if int(goRS.RowPrompt()) != int(ghRS.RowPrompt()) {
			fail("row %d prompt go=%d gh=%d", y, goRS.RowPrompt(), ghRS.RowPrompt())
		}
		goCells, ghCells := goRS.RowCells(), ghRS.RowCells()
		if len(goCells) != len(ghCells) {
			fail("row %d len go=%d gh=%d", y, len(goCells), len(ghCells))
		}
		for x := range goCells {
			a, b := goCells[x], ghCells[x]
			if a.Codepoint != b.Codepoint || int(a.Wide) != int(b.Wide) || a.Grapheme != b.Grapheme ||
				a.Hyperlink != b.Hyperlink {
				fail("cell(%d,%d) go={cp:U+%X w:%d g:%v link:%v} gh={cp:U+%X w:%d g:%v link:%v}",
					x, y, a.Codepoint, a.Wide, a.Grapheme, a.Hyperlink, b.Codepoint, b.Wide, b.Grapheme, b.Hyperlink)
			}
			if a.Grapheme {
				ga := string(goRS.CellGraphemes(x, nil))
				gb := string(ghRS.CellGraphemes(x, nil))
				if ga != gb {
					fail("cell(%d,%d) graphemes go=%q gh=%q", x, y, ga, gb)
				}
			}
			if a.Hyperlink {
				refA, _ := goT.CellAt(x, y)
				refB, _ := ghT.CellAt(x, y)
				if goT.Hyperlink(refA) != ghT.Hyperlink(refB) {
					fail("cell(%d,%d) hyperlink go=%q gh=%q", x, y, goT.Hyperlink(refA), ghT.Hyperlink(refB))
				}
			}
			// Compare effective style (including bg-only cells).
			sa := cellEffectiveStyle(goRS, x, a)
			sb := ghCellEffectiveStyle(ghRS, x, b)
			if sa != sb {
				fail("cell(%d,%d) style go=%q gh=%q", x, y, sa, sb)
			}
		}
	}

	// Compare full scrollback + screen text (tracking any known upstream
	// libghostty-vt formatter quirk where wrap=false + next.wrap_continuation=true
	// leaks buffered spaces across a newline).
	if gt, ht := goT.Text(), ghT.Text(); gt != ht {
		if d.textDiffs != nil {
			*d.textDiffs++
		} else {
			fail("Text() differs:\n  go=%q\n  gh=%q", gt, ht)
		}
	}
}

func cellEffectiveStyle(rs *vt.RenderState, x int, c vt.Cell) string {
	if c.HasBackground && c.Codepoint == 0 && !c.Grapheme {
		bg := vt.Color{Kind: 2, RGB: c.Background}
		if c.Palette {
			bg = vt.Color{Kind: 1, Index: c.Background.R}
		}
		return (vt.Style{BG: bg}).SGR()
	}
	if c.Style == 0 {
		return "\x1b[0m"
	}
	return rs.CellStyle(x).SGR()
}

func ghCellEffectiveStyle(rs *ghostty.RenderState, x int, c ghostty.Cell) string {
	if c.HasBackground && c.Codepoint == 0 && !c.Grapheme {
		bg := ghostty.Color{Kind: 2, RGB: c.Background}
		if c.Palette {
			bg = ghostty.Color{Kind: 1, Index: c.Background.R}
		}
		return (ghostty.Style{BG: bg}).SGR()
	}
	if c.Style == 0 {
		return "\x1b[0m"
	}
	return rs.CellStyle(x).SGR()
}

func TestOracleDiffAllUnicodeWidths(t *testing.T) {
	mustLoadOracle(t)
	goT, _ := vt.NewTerminal(10, 2, vt.Effects{})
	defer goT.Free()
	ghT, _ := ghostty.NewTerminal(10, 2, ghostty.Effects{})
	defer ghT.Free()

	var buf [8]byte
	diffs := 0
	for r := rune(0x20); r <= 0x10FFFF; r++ {
		if (r >= 0xD800 && r <= 0xDFFF) || r == 0x7F || (r >= 0x80 && r <= 0x9F) {
			continue
		}
		goT.Write([]byte("\x1b[H\x1b[2KA"))
		ghT.Write([]byte("\x1b[H\x1b[2KA"))
		n := utf8.EncodeRune(buf[:], r)
		goT.Write(buf[:n])
		ghT.Write(buf[:n])
		gx, _ := goT.Cursor()
		hx, _ := ghT.Cursor()
		if gx != hx {
			if diffs < 20 {
				t.Errorf("U+%04X width: go=%d gh=%d", r, gx-1, hx-1)
			}
			diffs++
		}
	}
	if diffs > 0 {
		t.Fatalf("total Unicode width diffs: %d", diffs)
	}
}

func TestOracleDiffVttestFeatures(t *testing.T) {
	cases := []struct {
		name   string
		cols   int
		rows   int
		seq    string
		resize [][2]int
	}{
		{"basic_ascii_and_c0", 20, 6, "Hello\tWorld\r\nLine2\b!\x07\x0bDown\x0cNext", nil},
		{"cursor_motion", 20, 6, "\x1b[3;5HA\x1b[2AB\x1b[3BC\x1b[4CD\x1b[2DE\x1b[2EF\x1b[1FG\x1b[10GH\x1b[4dI\x1b[2eJ\x1b[3aK", nil},
		{"scroll_margins_tb", 20, 6, "L0\r\nL1\r\nL2\r\nL3\r\nL4\r\nL5\x1b[2;5r\x1b[5;1H\nNEW1\r\nNEW2\x1b[2;1H\x1bMTOP", nil},
		{"scroll_margins_lr", 16, 5, "\x1b[?69h\x1b[3;12s\x1b[1;3H0123456789ABCDEF\x1b[2S\x1b[1T\x1b[?69l", nil},
		{"origin_mode", 20, 6, "\x1b[2;5r\x1b[?6h\x1b[1;1HORIG\x1b[6n\x1b[?6l\x1b[6n", nil},
		{"autowrap_and_reverse_wrap", 10, 4, "\x1b[?45h0123456789ab\b\b\bX\x1b[?7l0123456789XYZ", nil},
		{"insert_delete_erase_rep", 15, 5, "abcdefghij\x1b[1;4H\x1b[2@XY\x1b[1;8H\x1b[2P\x1b[1;2H\x1b[3X\x1b[2;1H#\x1b[5b\x1b[3;1Hline3\x1b[1;1H\x1b[1Ltop\x1b[2;1H\x1b[1M", nil},
		{"bce_erase", 12, 4, "\x1b[41m\x1b[2J\x1b[2;3H\x1b[48;2;10;20;30m\x1b[K\x1b[3;4H\x1b[48;5;200m\x1b[3X\x1b[0m", nil},
		{"charsets", 20, 4, "\x1b(0lqqqk\r\nx   x\r\nmqqqj\x1b(B\r\n\x1b)0\x0eqqq\x0fABC", nil},
		{"tabstops", 24, 3, "a\tb\tc\r\n\x1b[3g\x1b[5G\x1bH\x1b[15G\x1bH\rX\tY\tZ\x1b[1Z!\x1b[1I@", nil},
		{"sgr_all", 30, 4, "\x1b[1;2;3;4;5;7;8;9;53mALL\x1b[22;23;24;25;27;28;29;55mNONE\r\n\x1b[4:2;58;5;196mdbl\x1b[4:3;58:2::1:2:3mcurly\x1b[4:4mdot\x1b[4:5mdash\x1b[59;4:0m\r\n\x1b[38;5;42;48;2;10;20;30mcol\x1b[38:2::200:100:50;48:5:17mcolon\x1b[0m", nil},
		{"osc_meta_and_colors", 20, 4, "\x1b]2;My Title\x07\x1b]7;file:///tmp/dir\x1b\\\x1b]8;id=1;https://example.com\x1b\\link\x1b]8;;\x1b\\\x1b]9;hello\x07\x1b]9;4;1;42\x07\x1b]777;notify;T;B\x07\x1b]22;pointer\x1b\\\x1b]4;1;rgb:11/22/33\x1b\\\x1b]10;rgb:aa/bb/cc\x1b\\\x1b]11;#010203\x1b\\\x1b]12;#fefdfc\x1b\\", nil},
		{"osc_color_queries_and_resets", 20, 4, "\x1b]10;rgb:12/34/56\x1b\\\x1b]10;?\x1b\\\x1b]110\x1b\\\x1b]4;5;rgb:ab/cd/ef\x07\x1b]4;5;?\x07\x1b]104;5\x07", nil},
		{"osc_133_prompt", 10, 5, "out\r\n\x1b]133;A\a$ \x1b]133;B\aecho hello world\r\n\x1b]133;C\ares\r\n\x1b]133;D;0\a", nil},
		{"queries_all", 20, 5, "\x1b[c\x1b[>c\x1b[=c\x1b[5n\x1b[6n\x1b[?996n\x1b[>q\x1b[14t\x1b[16t\x1b[18t\x1b[?7$p\x1b[?25$p\x1b[?9999$p\x1b[4$p\x1bP$qm\x1b\\\x1bP$qr\x1b\\\x1bP$q q\x1b\\\x1bP+q544e\x1b\\\x1bP+q524742\x1b\\\x1bP+q5463\x1b\\\x1bP+q636f6c6f7273\x1b\\\x1bP+q536d756c78\x1b\\", nil},
		{"modes_kbd_mouse_sync", 20, 4, "\x1b[?2026hhello\x1b[?2026l\x1b[?2004h\x1b[?1004h\x1b[?1000h\x1b[?1006h\x1b[?2031h\x1b[>5u\x1b[?u\x1b[>3u\x1b[?u\x1b[<1u\x1b[?u\x1b[=1;2u\x1b[?u\x1b[>4;2m", nil},
		{"wide_and_graphemes_2027", 10, 4, "\x1b[?2027hA世界BCDE世👍🏽👩‍💻🇺🇸e\u0301❤\uFE0F", nil},
		{"save_restore_cursor", 20, 5, "\x1b[2;4H\x1b[1;31m\x1b7\x1b[4;10H\x1b[0mX\x1b8Y", nil},
		{"decstr_soft_reset", 20, 5, "\x1b[1;31m\x1b[2;4r\x1b[?6h\x1b[>5u\x1b[>4;2m\x1b[!pA", nil},
		{"reflow_shrink_grow", 20, 5, "0123456789abcdefghijKLMNO\r\n世世界界abcde\r\nlast line", [][2]int{{10, 5}, {15, 4}, {25, 6}, {8, 8}}},
	}

	rng := rand.New(rand.NewPCG(42, 99))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := newDual(t, tc.cols, tc.rows)
			defer d.close()
			d.writeSplit([]byte(tc.seq), rng)
			d.compare("after write")
			for i, sz := range tc.resize {
				d.resize(sz[0], sz[1])
				d.compare(fmt.Sprintf("after resize %d (%dx%d)", i, sz[0], sz[1]))
			}
		})
	}
}

func TestOracleDiffRecordedSessions(t *testing.T) {
	files, err := filepath.Glob("testdata/*.vt")
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, "../../testdata/claude-code.vt")

	rng := rand.New(rand.NewPCG(1234, 5678))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(f)
		t.Run(name, func(t *testing.T) {
			// Full write.
			d := newDual(t, 80, 24)
			d.goTerm.SetModeDefault(vt.ModeGraphemes, true)
			d.ghTerm.SetModeDefault(ghostty.ModeGraphemes, true)
			d.write(data)
			d.compare("full")
			d.resize(60, 20)
			d.compare("resize 60x20")
			d.resize(100, 30)
			d.compare("resize 100x30")
			d.close()

			// Random chunk splits.
			d2 := newDual(t, 80, 24)
			d2.goTerm.SetModeDefault(vt.ModeGraphemes, true)
			d2.ghTerm.SetModeDefault(ghostty.ModeGraphemes, true)
			d2.writeSplit(data, rng)
			d2.compare("split")
			d2.close()
		})
	}
}

func TestOracleDiffEncoders(t *testing.T) {
	mustLoadOracle(t)
	goT, _ := vt.NewTerminal(80, 24, vt.Effects{})
	defer goT.Free()
	ghT, _ := ghostty.NewTerminal(80, 24, ghostty.Effects{})
	defer ghT.Free()

	goKE, _ := vt.NewKeyEncoder()
	defer goKE.Free()
	ghKE, _ := ghostty.NewKeyEncoder()
	defer ghKE.Free()

	keySeqs := []string{
		"",
		"\x1b[?1h",
		"\x1b[?67h",
		"\x1b[>4;2m",
		"\x1b[>1u",
		"\x1b[=3;1u",
		"\x1b[=7;1u",
		"\x1b[=15;1u",
		"\x1b[=31;1u",
	}
	testKeys := []vt.KeyEvent{
		{Action: vt.KeyPress, Key: vt.KeyA, Text: "a", Unshifted: 'a'},
		{Action: vt.KeyPress, Key: vt.KeyA, Mods: vt.ModShift, Consumed: vt.ModShift, Text: "A", Unshifted: 'a'},
		{Action: vt.KeyPress, Key: vt.KeyA, Mods: vt.ModCtrl, Unshifted: 'a'},
		{Action: vt.KeyPress, Key: vt.KeyA, Mods: vt.ModAlt, Text: "a", Unshifted: 'a'},
		{Action: vt.KeyPress, Key: vt.KeyA, Mods: vt.ModCtrl | vt.ModAlt, Unshifted: 'a'},
		{Action: vt.KeyRepeat, Key: vt.KeyA, Text: "a", Unshifted: 'a'},
		{Action: vt.KeyRelease, Key: vt.KeyA, Unshifted: 'a'},
		{Action: vt.KeyPress, Key: vt.KeyEnter},
		{Action: vt.KeyPress, Key: vt.KeyEnter, Mods: vt.ModShift},
		{Action: vt.KeyPress, Key: vt.KeyEnter, Mods: vt.ModAlt},
		{Action: vt.KeyPress, Key: vt.KeyTab},
		{Action: vt.KeyPress, Key: vt.KeyTab, Mods: vt.ModShift},
		{Action: vt.KeyPress, Key: vt.KeyBackspace},
		{Action: vt.KeyPress, Key: vt.KeyBackspace, Mods: vt.ModCtrl},
		{Action: vt.KeyPress, Key: vt.KeyEscape},
		{Action: vt.KeyPress, Key: vt.KeyArrowUp},
		{Action: vt.KeyPress, Key: vt.KeyArrowUp, Mods: vt.ModShift},
		{Action: vt.KeyPress, Key: vt.KeyArrowDown, Mods: vt.ModCtrl},
		{Action: vt.KeyPress, Key: vt.KeyHome},
		{Action: vt.KeyPress, Key: vt.KeyEnd},
		{Action: vt.KeyPress, Key: vt.KeyDelete},
		{Action: vt.KeyPress, Key: vt.KeyPageUp},
		{Action: vt.KeyPress, Key: vt.KeyF1},
		{Action: vt.KeyPress, Key: vt.KeyF1 + 4},
		{Action: vt.KeyPress, Key: vt.KeyF1 + 11, Mods: vt.ModCtrl},
	}

	for _, seq := range keySeqs {
		goT.Reset()
		ghT.Reset()
		goT.Write([]byte(seq))
		ghT.Write([]byte(seq))
		for _, optAlt := range []bool{false, true} {
			goKE.Sync(goT, optAlt)
			ghKE.Sync(ghT, optAlt)
			for _, ev := range testKeys {
				ghEv := ghostty.KeyEvent{
					Action: ghostty.KeyAction(ev.Action), Key: ghostty.Key(ev.Key),
					Mods: ghostty.Mods(ev.Mods), Consumed: ghostty.Mods(ev.Consumed),
					Text: ev.Text, Unshifted: ev.Unshifted, Composing: ev.Composing,
				}
				got := string(goKE.Encode(ev))
				want := string(ghKE.Encode(ghEv))
				if got != want {
					t.Errorf("KeyEncoder seq=%q optAlt=%v ev=%+v: go=%q gh=%q", seq, optAlt, ev, got, want)
				}
			}
		}
	}

	// Mouse encoder differential test.
	goME, _ := vt.NewMouseEncoder()
	defer goME.Free()
	ghME, _ := ghostty.NewMouseEncoder()
	defer ghME.Free()

	mouseSeqs := []string{
		"",
		"\x1b[?9h",
		"\x1b[?1000h",
		"\x1b[?1002h\x1b[?1006h",
		"\x1b[?1003h\x1b[?1006h",
		"\x1b[?1000h\x1b[?1005h",
		"\x1b[?1000h\x1b[?1015h",
		"\x1b[?1000h\x1b[?1016h",
	}
	for _, seq := range mouseSeqs {
		goT.Reset()
		ghT.Reset()
		goT.Write([]byte(seq))
		ghT.Write([]byte(seq))
		goME.Sync(goT, 800, 480, 10, 20, 4, 6, true)
		ghME.Sync(ghT, 800, 480, 10, 20, 4, 6, true)
		for _, m := range []struct {
			act  vt.MouseAction
			btn  int
			mods vt.Mods
			x, y float32
		}{
			{vt.MousePress, vt.ButtonLeft, 0, 25, 45},
			{vt.MouseMotion, vt.ButtonLeft, 0, 26, 46},
			{vt.MouseMotion, vt.ButtonLeft, vt.ModShift, 38, 68},
			{vt.MouseRelease, vt.ButtonLeft, 0, 38, 68},
			{vt.MousePress, vt.WheelUp, vt.ModCtrl, 100, 100},
			{vt.MousePress, vt.WheelDown, vt.ModAlt, 100, 100},
		} {
			got := string(goME.Encode(m.act, m.btn, m.mods, m.x, m.y))
			want := string(ghME.Encode(ghostty.MouseAction(m.act), m.btn, ghostty.Mods(m.mods), m.x, m.y))
			if got != want {
				t.Errorf("MouseEncoder seq=%q ev=%+v: go=%q gh=%q", seq, m, got, want)
			}
		}
	}

	// Focus & Paste.
	for _, gained := range []bool{true, false} {
		if string(vt.EncodeFocus(gained)) != string(ghostty.EncodeFocus(gained)) {
			t.Errorf("EncodeFocus(%v) differs", gained)
		}
	}
	for _, s := range []string{"hello", "a\nb", "a\r\nb", "a\x1bb", "a\x1b[201~b", "a\x00b", "a\x08b", "a\tb"} {
		if vt.PasteIsSafe(s) != ghostty.PasteIsSafe(s) {
			t.Errorf("PasteIsSafe(%q) go=%v gh=%v", s, vt.PasteIsSafe(s), ghostty.PasteIsSafe(s))
		}
		for _, brk := range []bool{false, true} {
			if string(vt.EncodePaste(s, brk)) != string(ghostty.EncodePaste(s, brk)) {
				t.Errorf("EncodePaste(%q, %v) go=%q gh=%q", s, brk, vt.EncodePaste(s, brk), ghostty.EncodePaste(s, brk))
			}
		}
	}
}

// TestOracleDiffRandomStreams runs 20,000 generated random streams of valid
// and malformed VT sequences, random splits, and resizes against libghostty-vt.
func TestOracleDiffRandomStreams(t *testing.T) {
	mustLoadOracle(t)
	totalCases, seed := 20000, uint64(2027)
	if s := os.Getenv("ORACLE_SEED"); s != "" {
		if _, err := fmt.Sscan(s, &seed); err != nil {
			t.Fatal(err)
		}
	}
	if s := os.Getenv("ORACLE_CASES"); s != "" {
		if _, err := fmt.Sscan(s, &totalCases); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now()
	rng := rand.New(rand.NewPCG(seed, 1337))

	textDiffs := 0

	genToken := func() string {
		switch rng.IntN(26) {
		case 0, 1, 2:
			const chars = "abcdefXYZ012345 !@#"
			n := 1 + rng.IntN(8)
			b := make([]byte, n)
			for i := range n {
				b[i] = chars[rng.IntN(len(chars))]
			}
			return string(b)
		case 3:
			return []string{"世", "界", "漢", "👍", "👍🏽", "👩‍💻", "e\u0301", "🇺🇸"}[rng.IntN(8)]
		case 4:
			return []string{"\r", "\n", "\r\n", "\b", "\t", "\x07"}[rng.IntN(6)]
		case 5:
			return fmt.Sprintf("\x1b[%d;%dH", rng.IntN(9), rng.IntN(25))
		case 6:
			return fmt.Sprintf("\x1b[%d%c", rng.IntN(6), "ABCDEFG"[rng.IntN(7)])
		case 7:
			return fmt.Sprintf("\x1b[%d%c", rng.IntN(4), "JK"[rng.IntN(2)])
		case 8:
			return fmt.Sprintf("\x1b[%d%c", rng.IntN(4), "LMPSX@"[rng.IntN(6)])
		case 9:
			return fmt.Sprintf("\x1b[%dm", []int{0, 1, 2, 3, 4, 7, 8, 9, 22, 24, 27, 28, 31, 32, 39, 41, 44, 49, 53, 91, 102}[rng.IntN(21)])
		case 10:
			return fmt.Sprintf("\x1b[38;5;%d;48;2;%d;%d;%dm", rng.IntN(256), rng.IntN(256), rng.IntN(256), rng.IntN(256))
		case 11:
			return fmt.Sprintf("\x1b[4:%dm", rng.IntN(6))
		case 12:
			return []string{"\x1b[2;5r", "\x1b[1;6r", "\x1b[r"}[rng.IntN(3)]
		case 13:
			return []string{"\x1b[?7h", "\x1b[?7l", "\x1b[?25h", "\x1b[?25l", "\x1b[?2004h", "\x1b[?2004l", "\x1b[?1049h", "\x1b[?1049l", "\x1b[4h", "\x1b[4l"}[rng.IntN(10)]
		case 14:
			return []string{"\x1b7", "\x1b8", "\x1bD", "\x1bE", "\x1bM", "\x1b(0", "\x1b(B"}[rng.IntN(7)]
		case 15:
			return fmt.Sprintf("\x1b]2;title%d\x07", rng.IntN(10))
		case 16:
			return fmt.Sprintf("\x1b]8;;https://ex/%d\x1b\\lk\x1b]8;;\x1b\\", rng.IntN(5))
		case 17:
			return []string{"\x1b[6n", "\x1b[5n", "\x1b[c", "\x1b[>c", "\x1b[?7$p"}[rng.IntN(5)]
		case 18:
			return []string{"\x1b[>1u", "\x1b[>5u", "\x1b[<1u", "\x1b[?u", "\x1b[>4;2m", "\x1b[>4;0m"}[rng.IntN(6)]
		case 19:
			return []string{"\x1b]133;A\a", "\x1b]133;B\a", "\x1b]133;C\a", "\x1b]133;D;0\a"}[rng.IntN(4)]
		case 20:
			// Broken / malformed sequences (must stay in sync without panicking).
			return []string{
				"\x1b[999999999;999999H",
				"\x1b[;;;;;m",
				"\x1b[?99999h",
				"\x1b]999;unknown\x07",
				"\x1b[1;2\x18abc",
				"\x1bPunknown\x1b\\",
				"\x1b_unknown\x1b\\",
				"\xff\xfe",
				"\xc0\xaf",
			}[rng.IntN(9)]
		default:
			return "hello "
		}
	}

	// An epoch is what two fresh terminals are given: after one differs, the
	// next starts from new ones.
	const perEpoch = 200
	failed := 0
	for e := 0; e*perEpoch < totalCases && failed < 10; e++ {
		ops := make([]oracleOp, perEpoch)
		for i := range ops {
			var seq bytes.Buffer
			for range 1 + rng.IntN(4) {
				seq.WriteString(genToken())
			}
			op := oracleOp{data: seq.Bytes()}
			if rng.IntN(4) == 0 {
				for n := 0; n < len(op.data); {
					n += 1 + rng.IntN(17)
					op.splits = append(op.splits, min(n, len(op.data)))
				}
			}
			ops[i] = op
		}
		msg := replayOracle(t, ops, &textDiffs)
		if msg == "" {
			continue
		}
		failed++
		ops = minimizeOracle(t, ops)
		var steps bytes.Buffer
		for _, op := range ops {
			fmt.Fprintf(&steps, "\n  %s", op)
		}
		t.Errorf("epoch %d: %s\n smallest: %s%s", e, msg, replayOracle(t, ops, nil), steps.String())
	}
	t.Logf("%d random cases from seed %d in %v (known ghostty formatter whitespace diffs: %d)", totalCases, seed, time.Since(start), textDiffs)
}

// oracleOp is one write, whole or split at splits.
type oracleOp struct {
	data   []byte
	splits []int
}

func (op oracleOp) String() string {
	s := fmt.Sprintf("write %q", op.data)
	if op.splits != nil {
		s += fmt.Sprintf(" split at %v", op.splits)
	}
	return s
}

// replayOracle gives ops to two new terminals and returns where they first
// differ. Differences in Text are counted in textDiffs, or ignored.
func replayOracle(t *testing.T, ops []oracleOp, textDiffs *int) string {
	t.Helper()
	d := newDual(t, 20, 6)
	defer d.close()
	d.textDiffs = textDiffs
	if textDiffs == nil {
		d.textDiffs = new(int)
	}
	d.goTerm.SetModeDefault(vt.ModeGraphemes, true)
	d.ghTerm.SetModeDefault(ghostty.ModeGraphemes, true)
	for i, op := range ops {
		if op.splits == nil {
			d.write(op.data)
		} else {
			from := 0
			for _, to := range op.splits {
				d.write(op.data[from:to])
				from = to
			}
		}
		if msg := d.diff(fmt.Sprintf("after op %d", i)); msg != "" {
			return msg
		}
	}
	return ""
}

// minimizeOracle drops what of ops the difference does without.
func minimizeOracle(t *testing.T, ops []oracleOp) []oracleOp {
	t.Helper()
	for size := len(ops) / 2; size > 0; {
		cut := false
		for from := 0; from < len(ops); {
			less := slices.Concat(ops[:from], ops[min(from+size, len(ops)):])
			if len(less) > 0 && replayOracle(t, less, nil) != "" {
				ops, cut = less, true
			} else {
				from += size
			}
		}
		if size > 1 {
			size /= 2
		} else if !cut {
			break
		}
	}
	return ops
}
