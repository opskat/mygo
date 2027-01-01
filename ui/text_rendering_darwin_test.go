//go:build darwin

package ui

import (
	"bytes"
	"image"
	"testing"

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/style"
)

func webTheme(dark bool) *Theme {
	var th *Theme
	if dark {
		th = DarkTheme()
	} else {
		th = LightTheme()
	}
	th.TextRendering = WebText
	return th
}

// glyphCenterY returns the vertical midpoint of g, canceling Core Text's
// symmetric rasterization padding (pad=2 smoothed vs pad=1 flat) so it
// reflects the snapped baseline directly.
func glyphCenterY(g scene.Glyph) float32 { return g.Y + g.H/2 }

// inkSum returns total contrast against bg across img, to compare glyph weight.
func inkSum(img *image.RGBA, bg style.Color) int64 {
	var sum int64
	p := img.Pix
	for i := 0; i < len(p); i += 4 {
		dr := int64(p[i]) - int64(bg.R)
		dg := int64(p[i+1]) - int64(bg.G)
		db := int64(p[i+2]) - int64(bg.B)
		if dr < 0 {
			dr = -dr
		}
		if dg < 0 {
			dg = -dg
		}
		if db < 0 {
			db = -db
		}
		sum += dr + dg + db
	}
	return sum
}

func TestWebTextFlatShadeAndNearestBaseline(t *testing.T) {
	l := ShapeText("Hello", style.Of(style.FontSize(12), style.FixedLineHeight(16)), 0)
	b := l.Lines[0].Baseline
	const scale = 2
	// frac=0.2: Ceil snaps up to N+1, Nearest snaps down to N (diff = 1).
	// frac=0.8: both Ceil and Nearest snap to N+1 (diff = 0).
	for _, tc := range []struct {
		name     string
		frac     float32
		wantDiff float32
	}{
		{"below_half", 0.2, 1},
		{"above_half", 0.8, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			top := (float32(int(b*scale)+10) + tc.frac - b*scale) / scale
			build := func(tr TextRendering) *Tester {
				th := LightTheme()
				th.TextRendering = tr
				tt := NewTester(func() {
					Current().SetTheme(th)
					Column().Style(style.PaddingTop(top), style.PaddingLeft(8)).Children(func() {
						Text("Hello").Style(style.FontSize(12), style.FixedLineHeight(16), style.TextColor(style.RGB(24, 24, 27)))
					})
				}, 120, 48)
				tt.SetScale(scale)
				return tt
			}

			sysTT := build(SystemText)
			webTT := build(WebText)

			sysImg := sysTT.Image()
			webImg := webTT.Image()
			if bytes.Equal(sysImg.Pix, webImg.Pix) {
				t.Fatal("WebText rendered identically to SystemText")
			}

			sysGs := sysTT.scene().Glyphs
			webGs := webTT.scene().Glyphs
			if len(sysGs) == 0 || len(sysGs) != len(webGs) {
				t.Fatalf("glyph counts: sys=%d web=%d", len(sysGs), len(webGs))
			}
			for i := range sysGs {
				if got := glyphCenterY(sysGs[i]) - glyphCenterY(webGs[i]); got != tc.wantDiff {
					t.Errorf("glyph %d: sys center=%v, web center=%v, diff=%v, want %v",
						i, glyphCenterY(sysGs[i]), glyphCenterY(webGs[i]), got, tc.wantDiff)
				}
			}

			// Unsmoothed Flat glyphs have less ink than Core Text smoothed glyphs.
			bg := LightTheme().Background
			sysInk := inkSum(sysImg, bg)
			webInk := inkSum(webImg, bg)
			if webInk >= sysInk {
				t.Errorf("WebText ink (%d) not thinner than SystemText ink (%d)", webInk, sysInk)
			}
		})
	}
}

func TestWebTextPathsAndThemedScope(t *testing.T) {
	l := ShapeText("Hello", style.Of(style.FontSize(12), style.FixedLineHeight(16)), 0)
	b := l.Lines[0].Baseline
	const scale = 2
	top := (float32(int(b*scale)+10) + 0.2 - b*scale) / scale

	// 1. RichText (colored spans, colorAt != nil path).
	rich := func(tr TextRendering) []float32 {
		th := LightTheme()
		th.TextRendering = tr
		tt := NewTester(func() {
			Current().SetTheme(th)
			Column().Style(style.PaddingTop(top), style.PaddingLeft(8)).Children(func() {
				RichText(func() {
					Text("He").Style(style.FontSize(12), style.FixedLineHeight(16), style.TextColor(style.RGB(200, 30, 30)))
					Text("llo").Style(style.FontSize(12), style.FixedLineHeight(16), style.TextColor(style.RGB(20, 40, 200)))
				})
			})
		}, 120, 48)
		tt.SetScale(scale)
		tt.Image()
		ys := make([]float32, len(tt.scene().Glyphs))
		for i, g := range tt.scene().Glyphs {
			ys[i] = glyphCenterY(g)
		}
		return ys
	}
	sysRich, webRich := rich(SystemText), rich(WebText)
	if len(sysRich) == 0 || len(sysRich) != len(webRich) {
		t.Fatalf("rich glyph counts: sys=%d web=%d", len(sysRich), len(webRich))
	}
	for i := range sysRich {
		if got := sysRich[i] - webRich[i]; got != 1 {
			t.Errorf("rich glyph %d: sys center=%v, web center=%v, diff=%v, want 1", i, sysRich[i], webRich[i], got)
		}
	}

	// 2. Painter.Text and Painter.TextColored (also used by ui/editor and ui/richtext).
	drawn := func(tr TextRendering) []float32 {
		th := LightTheme()
		th.TextRendering = tr
		tt := NewTester(func() {
			Current().SetTheme(th)
			Box().Draw(func(p *Painter, _ Rect) {
				lay := p.ShapeText("Hi", style.Of(style.FontSize(12), style.FixedLineHeight(16)), 0)
				p.Text(lay, 4, top, style.RGB(0, 0, 0))
				p.TextColored(lay, 40, top, style.RGB(0, 0, 0), func(int) (style.Color, bool) {
					return style.RGB(0, 0, 180), true
				})
			}).Style(style.Width(120), style.Height(48))
		}, 120, 48)
		tt.SetScale(scale)
		tt.Image()
		ys := make([]float32, len(tt.scene().Glyphs))
		for i, g := range tt.scene().Glyphs {
			ys[i] = glyphCenterY(g)
		}
		return ys
	}
	sysDraw, webDraw := drawn(SystemText), drawn(WebText)
	if len(sysDraw) == 0 || len(sysDraw) != len(webDraw) {
		t.Fatalf("draw glyph counts: sys=%d web=%d", len(sysDraw), len(webDraw))
	}
	for i := range sysDraw {
		if got := sysDraw[i] - webDraw[i]; got != 1 {
			t.Errorf("draw glyph %d: sys center=%v, web center=%v, diff=%v, want 1", i, sysDraw[i], webDraw[i], got)
		}
	}

	// 3. TextInput.
	input := func(tr TextRendering) []byte {
		th := LightTheme()
		th.TextRendering = tr
		val := NewSignal("Hello")
		tt := NewTester(func() {
			Current().SetTheme(th)
			TextInput(val).Style(style.Width(120), style.FontSize(12))
		}, 140, 48)
		tt.SetScale(scale)
		return append([]byte(nil), tt.Image().Pix...)
	}
	if bytes.Equal(input(SystemText), input(WebText)) {
		t.Error("TextInput rendered identically with SystemText and WebText")
	}

	// 4. Themed scope isolates WebText from its sibling.
	webTh := webTheme(false)
	tt := NewTester(func() {
		Row().Children(func() {
			Column().Style(style.PaddingTop(top), style.PaddingLeft(4)).Children(func() {
				Text("A").Style(style.FontSize(12), style.FixedLineHeight(16))
			})
			Themed(webTh).Style(style.PaddingTop(top), style.PaddingLeft(4)).Children(func() {
				Text("A").Style(style.FontSize(12), style.FixedLineHeight(16))
			})
		})
	}, 120, 48)
	tt.SetScale(scale)
	tt.Image()
	if len(tt.scene().Glyphs) != 2 {
		t.Fatalf("themed scope glyphs = %d, want 2", len(tt.scene().Glyphs))
	}
	if diff := glyphCenterY(tt.scene().Glyphs[0]) - glyphCenterY(tt.scene().Glyphs[1]); diff != 1 {
		t.Errorf("outside center=%v, inside Themed(WebText) center=%v, diff=%v, want 1",
			glyphCenterY(tt.scene().Glyphs[0]), glyphCenterY(tt.scene().Glyphs[1]), diff)
	}
}

func TestTextRenderingThemeSwitchRepaints(t *testing.T) {
	sysTh := LightTheme()
	webTh := webTheme(false)
	sig := NewSignal(sysTh)

	var ctx *Context
	tt := NewTester(func() {
		ctx = Current()
		Column().Style(style.Padding(8), style.Gap(4)).Children(func() {
			Text("Window").Style(style.FontSize(12), style.FixedLineHeight(16))
			Themed(sig).Children(func() {
				Text("Scoped").Style(style.FontSize(12), style.FixedLineHeight(16))
			})
		})
	}, 140, 64)
	tt.SetScale(2)

	base := append([]byte(nil), tt.Image().Pix...)

	// Switch window theme to WebText.
	ctx.SetTheme(webTh)
	tt.Frame()
	afterWin := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(base, afterWin) {
		t.Fatal("SetTheme(WebText) did not repaint")
	}

	// Switch window theme back to SystemText.
	ctx.SetTheme(sysTh)
	tt.Frame()
	backWin := append([]byte(nil), tt.Image().Pix...)
	if !bytes.Equal(base, backWin) {
		t.Fatal("SetTheme(SystemText) did not restore original pixels")
	}

	// Switch Themed signal to WebText.
	sig.Set(webTh)
	tt.Frame()
	afterScope := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(base, afterScope) {
		t.Fatal("Themed signal switch to WebText did not repaint")
	}

	// Switch Themed signal back to SystemText.
	sig.Set(sysTh)
	tt.Frame()
	backScope := append([]byte(nil), tt.Image().Pix...)
	if !bytes.Equal(base, backScope) {
		t.Fatal("Themed signal switch back to SystemText did not restore original pixels")
	}
}
