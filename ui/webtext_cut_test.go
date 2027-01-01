package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// In CSS text-overflow leaves the box of a cut text as wide as it was: what
// follows it stays at the end of the row.
func TestWebTextCutTextKeepsItsWidth(t *testing.T) {
	tt := NewTester(func() {
		Current().SetTheme(&Theme{TextRendering: WebText})
		Row().Style(style.Width(200)).Children(func() {
			Text("a name much too long for the row it is in, which is cut").Label("name").Style(style.SingleLine(true))
			Box().Label("tag").Style(style.Width(30), style.Height(10), style.NoShrink(true))
		})
	}, 400, 100)
	defer tt.Close()
	r, ok := tt.Find("tag")
	if !ok {
		t.Fatal("no tag")
	}
	if got := r.X + r.W; got != 200 {
		t.Errorf("the tag ends at %v, want 200", got)
	}
}
