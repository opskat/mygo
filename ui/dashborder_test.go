package ui

import (
	"testing"

	sty "github.com/egoist/mygo/style"
)

// With Theme.OutlineDashes, the dashes of a rounded box follow its
// outline from the middle of its right side, where WebKit puts them: a
// box of 28 with corners of 8 shows dashes of 3 with gaps of 3.18.
func TestOutlineDashes(t *testing.T) {
	red := sty.RGB(220, 0, 0)
	tt := NewTester(func() {
		th := LightTheme()
		th.CornerCurve, th.OutlineDashes = CircularCorners, true
		Current().SetTheme(th)
		Box().Style(sty.Size(28), sty.Radius(8), sty.BorderWidth(1), sty.BorderColor(red), sty.BorderStyle(sty.Dashed))
	}, 40, 40)
	tt.SetScale(4)
	img := tt.Image()
	isRed := func(x, y float32) bool {
		c := img.RGBAAt(int(x*4), int(y*4))
		return c.R > 200 && c.G < 60
	}
	for _, p := range []struct {
		x, y float32
		red  bool
	}{
		// Down the right side: a gap of 3.18 from 14, then a dash of 3.
		{27.5, 15.5, false}, {27.5, 18.5, true},
		// The last dash, 95.93 along the outline's 98.27, after a gap.
		{27.5, 12.8, true}, {27.5, 10.2, false},
		// Nothing inside the border.
		{14, 14, false}, {25.5, 18.5, false},
	} {
		if isRed(p.x, p.y) != p.red {
			t.Errorf("at (%g, %g) red: %v", p.x, p.y, !p.red)
		}
	}
}
