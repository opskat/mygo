//go:build darwin

package ui

import (
	"bytes"
	"image"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/platform"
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

func TestWebTextCJKPunctuation(t *testing.T) {
	const sentence = "添加 SSH、数据库、Redis 等资产后开始连接。"
	measure := func(tr TextRendering) (float32, float32) {
		th := LightTheme()
		th.TextRendering = tr
		var el Element
		tt := NewTester(func() {
			Current().SetTheme(th)
			el = Text(sentence).Style(style.FontSize(12), style.Width(150), style.TextAlign(style.Center))
		}, 200, 80)
		tt.Frame()
		l := tt.e.shape(el.id, 150)
		if len(l.Lines) != 2 {
			t.Fatalf("tr=%v: lines = %d, want 2", tr, len(l.Lines))
		}
		return l.Lines[0].Width, l.Lines[1].Width
	}

	_, sysW1 := measure(SystemText)
	if sysW1 > 103 {
		t.Fatalf("SystemText line 1 width = %.2f, expected compressed (< 103)", sysW1)
	}
	webW0, webW1 := measure(WebText)
	if math.Abs(float64(webW0)-142.14) > 0.02 || math.Abs(float64(webW1)-107.26) > 0.02 {
		t.Errorf("WebText line widths = (%.2f, %.2f), want (142.14, 107.26)", webW0, webW1)
	}
}

func TestWebTextPassword(t *testing.T) {
	build := func(tr TextRendering, fam string) (*Tester, *textEdit) {
		th := LightTheme()
		th.TextRendering = tr
		secret := NewSignal("hunter2")
		tt := NewTester(func() {
			Current().SetTheme(th)
			attrs := style.Of(style.FontSize(14), style.Width(200))
			if fam != "" {
				attrs = style.Of(attrs, style.Font(fam))
			}
			TextInput(secret).Password(true).Label("Password").Style(attrs)
		}, 240, 80)
		tt.Focus("Password")
		return tt, editOf(t, tt, "Password")
	}

	_, sysEd := build(SystemText, "")
	sysAdv := sysEd.paras[0].l.Lines[0].Glyphs[0].Advance
	if math.Abs(float64(sysAdv)-6.453) > 0.05 {
		t.Fatalf("SystemText password bullet advance = %.4f, want ~6.453", sysAdv)
	}

	webTT, webEd := build(WebText, "")
	webLay := webEd.paras[0].l
	if got := len(webLay.Lines[0].Glyphs); got != 7 {
		t.Fatalf("WebText password glyph count = %d, want 7", got)
	}
	webAdv := webLay.Lines[0].Glyphs[0].Advance
	if math.Abs(float64(webAdv)-8.668) > 0.01 {
		t.Errorf("WebText password bullet advance = %.4f, want ~8.668", webAdv)
	}

	// Caret navigation, click hit testing, selection, Texts(), and accessibility.
	if got := webTT.Texts(); !slices.Equal(got, []string{"Password", "•••••••"}) {
		t.Errorf("Texts() = %q, want [Password •••••••]", got)
	}
	n := accessNode(t, webTT.accessTree(), platform.RoleTextField, "Password")
	if n.Value != "" || n.States&platform.AccessPassword == 0 {
		t.Errorf("accessibility = %+v, want empty value with AccessPassword", n)
	}
	webTT.Key(0, KeyHome)
	for want := 1; want <= 7; want++ {
		webTT.Key(0, KeyRight)
		if webEd.caret != want {
			t.Fatalf("after %d KeyRight: caret = %d, want %d", want, webEd.caret, want)
		}
	}
	r := box(t, webTT, "Password")
	padL, _, _, _ := webTT.e.style(webEd.id).edges()
	// Click near the left of bullet 3 -> caret at 3; near the right of bullet 3 -> caret at 4.
	g3 := webLay.Lines[0].Glyphs[3]
	webTT.ClickAt(Point{r.X + padL + g3.X + g3.Advance*0.2, r.Y + r.H/2})
	if webEd.caret != 3 {
		t.Errorf("click left of bullet 3: caret = %d, want 3", webEd.caret)
	}
	webTT.ClickAt(Point{r.X + padL + g3.X + g3.Advance*0.8, r.Y + r.H/2})
	if webEd.caret != 4 {
		t.Errorf("click right of bullet 3: caret = %d, want 4", webEd.caret)
	}

	// Font without U+F79A (Helvetica) keeps U+2022 bullet.
	_, helvEd := build(WebText, "Helvetica")
	helvAdv := helvEd.paras[0].l.Lines[0].Glyphs[0].Advance
	if math.Abs(float64(helvAdv)-4.901) > 0.05 {
		t.Errorf("WebText Helvetica password bullet advance = %.4f, want ~4.901", helvAdv)
	}
}

func TestWebTextWidthRounding(t *testing.T) {
	ceil64 := func(w float32) float32 { return float32(math.Ceil(float64(w)*64) / 64) }

	for _, size := range []float32{12, 14} {
		var sysEl, webEl Element
		var sysRow, webRow Element
		build := func(tr TextRendering, elOut, rowOut *Element) *Tester {
			th := LightTheme()
			th.TextRendering = tr
			tt := NewTester(func() {
				Current().SetTheme(th)
				Column().Style(style.Align(style.Start)).Children(func() {
					*rowOut = Row().Children(func() {
						for i := range 6 {
							e := Text("保存").Style(style.FontSize(size), style.NoWrap(true))
							if i == 0 {
								*elOut = e
							}
						}
					})
				})
			}, 300, 60)
			tt.Frame()
			return tt
		}

		sysTT := build(SystemText, &sysEl, &sysRow)
		_ = build(WebText, &webEl, &webRow)
		rawW := sysTT.e.shape(sysEl.id, inf).Width
		wantWebW := ceil64(rawW)
		if rawW == wantWebW {
			t.Fatalf("size=%v: test string width %v is already a 1/64 multiple", size, rawW)
		}
		if got := sysEl.LayoutBounds().W; math.Abs(float64(got-rawW)) > 1e-4 {
			t.Errorf("size=%v SystemText width = %v, want raw %v", size, got, rawW)
		}
		if got := webEl.LayoutBounds().W; got != wantWebW {
			t.Errorf("size=%v WebText width = %v, want ceil64 %v", size, got, wantWebW)
		}
		if got := webRow.LayoutBounds().W; math.Abs(float64(got-6*wantWebW)) > 1e-3 {
			t.Errorf("size=%v WebText 6-item row width = %v, want %v", size, got, 6*wantWebW)
		}
	}
}
