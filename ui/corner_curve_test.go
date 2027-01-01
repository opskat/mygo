package ui

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo/style"
)

// cornerTop returns how red the top row of a box is right after the arc of
// its corner ends, at 2x: a circular corner has ended there, Apple's
// continuous one has not.
func cornerTop(t *Tester) uint8 {
	return t.Image().RGBAAt(13, 0).R
}

func TestCornerCurve(t *testing.T) {
	black, red := style.RGB(0, 0, 0), style.RGB(255, 0, 0)
	look := style.Of(style.Width(36), style.Height(36), style.Radius(6.4))
	paints := map[string]func(){
		"fill": func() { Box().Style(look, style.Background(red)) },
		"border": func() {
			Box().Style(look, style.Background(red), style.BorderWidth(1), style.BorderColor(red))
		},
		"gradient": func() {
			Box().Style(look).Draw(func(p *Painter, r Rect) {
				p.FillGradient(r, LinearGradient{From: red, To: red, Angle: 90}, 6.4)
			})
		},
		"clip": func() {
			Box().Style(look, style.Overflow(style.Clip)).Children(func() {
				Box().Style(style.Width(36), style.Height(36), style.Background(red))
			})
		},
	}
	for name, paint := range paints {
		t.Run(name, func(t *testing.T) {
			curve := NewSignal(SystemCorners)
			tt := NewTester(func() {
				Effect(func() {
					th := LightTheme()
					th.Background = black
					th.CornerCurve = curve.Get()
					Current().SetTheme(th)
				})
				paint()
			}, 60, 60)
			defer tt.Close()
			tt.SetScale(2)
			if got := cornerTop(tt); (got < 250) != (runtime.GOOS == "darwin") {
				t.Errorf("SystemCorners: top row past the arc = %d", got)
			}
			curve.Set(CircularCorners)
			tt.Frame()
			if got := cornerTop(tt); got < 250 {
				t.Errorf("CircularCorners: top row past the arc = %d, want the box's color", got)
			}
		})
	}
}
