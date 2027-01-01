package vt

import (
	"strings"
	"testing"
	"time"
)

// Whatever a program writes, and however it is cut and the window resized
// meanwhile, must neither panic nor leave the cursor off the screen.
func FuzzWrite(f *testing.F) {
	for _, s := range []string{
		"hello\r\n世界👍🏽\x1b[31mred\x1b[0m", "\x1b[?1049h\x1b[2;5r\x1bM\x1b[3L\x1b[2P\x1b[?1049l",
		"\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\", "\x1b]133;A;redraw=1\a$ \x1b]133;C\a",
		"\x1bP+q544e\x1b\\\x1bP$qm\x1b\\", "\x1b_Ga=T,f=24,s=1,v=1;AAAA\x1b\\", "\x1b[?69h\x1b[3;9s\x1b[4h世\x1b[20X",
		"\x1b[99999999999;99999999999H\x1b[;;;;;;;;;m\xff\xc0\xaf", "a\x1b[65535b\x1b[65535S\x1b[65535T\x1b[65535L",
	} {
		f.Add([]byte(s), uint8(7), uint16(0x1234))
	}
	f.Fuzz(func(t *testing.T, data []byte, cut uint8, size uint16) {
		if len(data) > 1<<14 {
			return
		}
		start := time.Now()
		defer func() {
			if d := time.Since(start); d > time.Second {
				t.Errorf("%d bytes took %v", len(data), d)
			}
		}()
		term, err := NewTerminal(20, 6, Effects{})
		if err != nil {
			t.Fatal(err)
		}
		defer term.Free()
		term.SetModeDefault(ModeGraphemes, cut%2 == 0)
		rs, _ := NewRenderState()
		defer rs.Free()
		n := min(int(cut), len(data))
		check := func() {
			cols, rows := term.Size()
			if x, y := term.Cursor(); x < 0 || y < 0 || x >= cols || y >= rows {
				t.Fatalf("cursor at (%d,%d) of %dx%d", x, y, cols, rows)
			}
			if err := rs.Update(term); err != nil {
				t.Fatal(err)
			}
			rs.Rows()
			for rs.NextRow() {
				rs.RowCells()
			}
			_ = term.Text()
		}
		term.Write(data[:n])
		check()
		if err := term.Resize(1+int(size&63), 1+int(size>>8&31), 10, 20); err != nil {
			t.Fatal(err)
		}
		check()
		term.Write(data[n:])
		check()
		if err := term.Resize(1+int(size>>6&63), 1+int(size>>3&31), 10, 20); err != nil {
			t.Fatal(err)
		}
		check()
	})
}

// Counts are whatever a program sends: none may take a time of its own.
func TestHostileCountsAreCheap(t *testing.T) {
	for _, final := range "@ABCDEFGHIJKLMPSTXZ`abde" {
		term, err := NewTerminal(200, 50, Effects{})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		term.Write([]byte(strings.Repeat("a\x1b[99999999999"+string(final), 200)))
		if d := time.Since(start); d > 2*time.Second {
			t.Errorf("200 times CSI 99999999999 %c took %v", final, d)
		}
		term.Free()
	}
}
