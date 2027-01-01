package terminal

import (
	"fmt"
	"strings"
	"testing"
)

// The cursor moves with a hyperlink and a new style onto a page whose styles
// are full. Ensure the emulator handles many unique styles and hyperlinks
// without crashing or losing state.
func TestHyperlinkOntoFullPage(t *testing.T) {
	term, err := New(Options{Conn: newPipe()})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Resize(80, 24)
	color := 0
	for trial := range 1500 {
		var b strings.Builder
		b.WriteString("\x1b[0m\x1b[2J")
		for i := range 1 + trial%960 {
			if i%80 == 0 {
				fmt.Fprintf(&b, "\x1b[%d;1H", 13+i/80)
			}
			color++
			fmt.Fprintf(&b, "\x1b[48;2;%d;%d;%dmx", color>>16&255, color>>8&255, color&255)
		}
		color++
		fmt.Fprintf(&b, "\x1b[0m\x1b[1;1H\x1b[1;38;2;%d;%d;%dm\x1b]8;id=k%d;https://example.com/%d\x1b\\", color>>16&255, color>>8&255, color&255, color, color)
		b.WriteString("\x1b[24;1H\x1b]8;;\x1b\\\x1b[0m\x1b[24;1H" + strings.Repeat("\n", 1+trial%11))
		term.Feed([]byte(b.String()))
	}
	term.Feed([]byte("\x1b[2J\x1b[Hafter"))
	if got := strings.TrimSpace(term.RowText(0)); got != "after" {
		t.Errorf("the first row shows %q", got)
	}
}
