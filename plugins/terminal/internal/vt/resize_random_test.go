package vt

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

// Where the screen starts in the scrollback after a resize is each
// terminal's own choice. What is not: the text stays, and the cursor stays
// after the character it was after.
func TestResizeKeepsTextAndCursor(t *testing.T) {
	words := []string{"a", "bc", "hello ", "世界", "👍🏽", "e\u0301", "  ", "\r\n", "\r\n\r\n", "0123456789abcdef", "\x1b[32m", "\x1b[1;44m", "\x1b[0m"}
	rng := rand.New(rand.NewPCG(7, 11))
	for i := range 3000 {
		cols, rows := 5+rng.IntN(30), 3+rng.IntN(8)
		term, err := NewTerminal(cols, rows, Effects{})
		if err != nil {
			t.Fatal(err)
		}
		term.SetModeDefault(ModeGraphemes, true)
		var in strings.Builder
		for range rng.IntN(60) {
			in.WriteString(words[rng.IntN(len(words))])
		}
		in.WriteString("$") // what the cursor is after
		term.Write([]byte(in.String()))
		want := strings.TrimRight(term.Text(), "\n")
		sizes := fmt.Sprintf("%dx%d", cols, rows)
		for range 4 {
			cols, rows := 5+rng.IntN(40), 2+rng.IntN(10)
			sizes += fmt.Sprintf(" %dx%d", cols, rows)
			if err := term.Resize(cols, rows, 10, 20); err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimRight(term.Text(), "\n"); got != want {
				t.Fatalf("case %d, %q, sizes %s:\n got %q\nwant %q", i, in.String(), sizes, got, want)
			}
			s := term.active
			x, y := s.cursor.x, s.cursor.y
			if !s.pendingWrap {
				if x--; x < 0 {
					y--
					x = s.cols - 1
				}
			}
			if y < 0 { // the $ is the last of the scrollback
				y = 0
				continue
			}
			if c := s.activeRow(y).cells[x].codepoint(); c != '$' {
				t.Fatalf("case %d, %q, sizes %s: cursor is after %q at (%d,%d)", i, in.String(), sizes, c, x, y)
			}
		}
		term.Free()
	}
}
