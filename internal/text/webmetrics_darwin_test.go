//go:build darwin && !ios

package text

import (
	"math"
	"testing"
)

func TestWebMetricsCJKPunctuation(t *testing.T) {
	s := newSystem()
	const sentence = "添加 SSH、数据库、Redis 等资产后开始连接。"

	// Under SystemText (default), Core Text compresses CJK punctuation.
	sys := s.Layout(Params{
		Text:  sentence,
		Style: Style{Family: "system-ui", Size: 12},
		Width: 150,
		Align: Center,
	})
	if len(sys.Lines) != 2 {
		t.Fatalf("SystemText lines = %d, want 2", len(sys.Lines))
	}
	lastSys := sys.Lines[1].Glyphs[len(sys.Lines[1].Glyphs)-1]
	if lastSys.Advance > 7 {
		t.Fatalf("SystemText trailing '。' advance = %.2f, expected compressed (< 7)", lastSys.Advance)
	}

	// Under WebMetrics, CJK punctuation uses full nominal advances and glyphs.
	web := s.Layout(Params{
		Text:  sentence,
		Style: Style{Family: "system-ui", Size: 12, WebMetrics: true},
		Width: 150,
		Align: Center,
	})
	if len(web.Lines) != 2 {
		t.Fatalf("WebMetrics lines = %d, want 2", len(web.Lines))
	}
	if math.Abs(float64(web.Lines[0].Width)-142.14) > 0.02 {
		t.Errorf("line 0 width = %.4f, want 142.14", web.Lines[0].Width)
	}
	if math.Abs(float64(web.Lines[1].Width)-107.26) > 0.02 {
		t.Errorf("line 1 width = %.4f, want 107.26", web.Lines[1].Width)
	}
	hanAdv := web.Lines[0].Glyphs[0].Advance
	for li, ln := range web.Lines {
		for _, g := range ln.Glyphs {
			r := web.Runes[g.Cluster]
			if r == '、' || r == '。' {
				if math.Abs(float64(g.Advance-hanAdv)) > 0.01 {
					t.Errorf("line %d rune %q advance = %.4f, want %.4f", li, r, g.Advance, hanAdv)
				}
			}
		}
	}

	// Uncompressed punctuation must also participate in line breaking:
	// "等资产后开始连接。" is 101.43 compressed vs 107.26 uncompressed.
	const tail = "等资产后开始连接。"
	sysTail := s.Layout(Params{Text: tail, Style: Style{Family: "system-ui", Size: 12}, Width: 104})
	webTail := s.Layout(Params{Text: tail, Style: Style{Family: "system-ui", Size: 12, WebMetrics: true}, Width: 104})
	if len(sysTail.Lines) != 1 {
		t.Errorf("SystemText tail at width 104: %d lines, want 1", len(sysTail.Lines))
	}
	if len(webTail.Lines) < 2 {
		t.Errorf("WebMetrics tail at width 104: %d lines (width %.2f), want >= 2", len(webTail.Lines), webTail.Width)
	}
	for i, ln := range webTail.Lines {
		if ln.Width > 104.01 {
			t.Errorf("WebMetrics wrapped line %d width = %.4f exceeds 104", i, ln.Width)
		}
	}

	// All common fullwidth CJK punctuation marks expand to fullwidth.
	const allPunct = "你好，世界。（测试）「中文」《书名》；：！？"
	punctLay := s.Layout(Params{Text: allPunct, Style: Style{Family: "system-ui", Size: 12, WebMetrics: true}})
	wantW := float64(len([]rune(allPunct))) * float64(hanAdv)
	if math.Abs(float64(punctLay.Width)-wantW) > 0.05 {
		t.Errorf("allPunct width = %.4f, want %.4f", punctLay.Width, wantW)
	}

	// LetterSpacing is preserved on uncompressed CJK punctuation.
	spaced := s.Layout(Params{Text: "连接。", Style: Style{Family: "system-ui", Size: 12, LetterSpacing: 1, WebMetrics: true}})
	if got := spaced.Lines[0].Glyphs[2].Advance; math.Abs(float64(got-(hanAdv+1))) > 0.02 {
		t.Errorf("spaced '。' advance = %.4f, want %.4f", got, hanAdv+1)
	}
}

func TestWebMetricsPreservesShaping(t *testing.T) {
	s := newSystem()
	s.UseJustify()

	// Latin kerning and ligatures unchanged.
	latSys := s.Layout(Params{Text: "AV fi fl Redis", Style: Style{Family: "system-ui", Size: 12}})
	latWeb := s.Layout(Params{Text: "AV fi fl Redis", Style: Style{Family: "system-ui", Size: 12, WebMetrics: true}})
	if math.Abs(float64(latSys.Width-latWeb.Width)) > 1e-4 || len(latSys.Lines[0].Glyphs) != len(latWeb.Lines[0].Glyphs) {
		t.Errorf("Latin shaping changed: sys=(w=%.4f, g=%d) web=(w=%.4f, g=%d)",
			latSys.Width, len(latSys.Lines[0].Glyphs), latWeb.Width, len(latWeb.Lines[0].Glyphs))
	}

	// Emoji sequence preserved alongside CJK punctuation.
	const emojiText = "Hello 👨‍👩‍👧‍👦👍🏽 世界。"
	emSys := s.Layout(Params{Text: emojiText, Style: Style{Family: "system-ui", Size: 14}})
	emWeb := s.Layout(Params{Text: emojiText, Style: Style{Family: "system-ui", Size: 14, WebMetrics: true}})
	if len(emSys.Lines[0].Glyphs) != len(emWeb.Lines[0].Glyphs) {
		t.Fatalf("emoji glyph count changed: sys=%d web=%d", len(emSys.Lines[0].Glyphs), len(emWeb.Lines[0].Glyphs))
	}
	for i := range emSys.Lines[0].Glyphs[:len(emSys.Lines[0].Glyphs)-1] {
		a, b := emSys.Lines[0].Glyphs[i], emWeb.Lines[0].Glyphs[i]
		if a.ID != b.ID || math.Abs(float64(a.Advance-b.Advance)) > 1e-4 {
			t.Errorf("emoji/prefix glyph %d changed: sys=(%d,%.4f) web=(%d,%.4f)", i, a.ID, a.Advance, b.ID, b.Advance)
		}
	}

	// Bidi / RTL text unchanged.
	for _, rtlText := range []string{"مرحبا العالم", "שלום 123 עולם"} {
		rSys := s.Layout(Params{Text: rtlText, Style: Style{Family: "system-ui", Size: 14}, RTL: true})
		rWeb := s.Layout(Params{Text: rtlText, Style: Style{Family: "system-ui", Size: 14, WebMetrics: true}, RTL: true})
		if math.Abs(float64(rSys.Width-rWeb.Width)) > 1e-4 || len(rSys.Lines[0].Glyphs) != len(rWeb.Lines[0].Glyphs) {
			t.Errorf("RTL %q changed: sys=%.4f web=%.4f", rtlText, rSys.Width, rWeb.Width)
		}
	}

	// Justified text stretches wrapped line to target width.
	const justText = "添加 SSH、数据库、Redis 等资产后开始连接。"
	just := s.Layout(Params{
		Text:    justText,
		Style:   Style{Family: "system-ui", Size: 12, WebMetrics: true},
		Width:   160,
		Justify: true,
	})
	if len(just.Lines) != 2 {
		t.Fatalf("justified lines = %d, want 2", len(just.Lines))
	}
	if math.Abs(float64(just.Lines[0].Width)-160) > 0.5 {
		t.Errorf("justified line 0 width = %.2f, want ~160", just.Lines[0].Width)
	}
}

func TestWebMetricsHitTestAndCaret(t *testing.T) {
	s := newSystem()
	const sentence = "添加 SSH、数据库、Redis 等资产后开始连接。"
	l := s.Layout(Params{
		Text:  sentence,
		Style: Style{Family: "system-ui", Size: 12, WebMetrics: true},
		Width: 160,
		Align: Center,
	})
	if len(l.Lines) != 2 {
		t.Fatalf("lines = %d, want 2", len(l.Lines))
	}
	for li, ln := range l.Lines {
		// Glyph X positions must match cumulative advances.
		pen := ln.X
		for gi, g := range ln.Glyphs {
			if math.Abs(float64(g.X-pen)) > 0.02 {
				t.Errorf("line %d glyph %d: X=%.4f, want pen=%.4f", li, gi, g.X, pen)
			}
			pen += g.Advance
		}
		// Caret positions along the line must be strictly monotonic and round-trip via HitTest.
		midY := ln.Y + ln.Height/2
		prevX := float32(-1e9)
		for idx := ln.Start; idx <= ln.End; idx++ {
			if idx == ln.End && li < len(l.Lines)-1 {
				continue // line-break boundary belongs to next line's start
			}
			cx, cy, _ := l.Caret(idx)
			if cx < prevX-1e-3 {
				t.Errorf("line %d rune %d: caret X=%.3f went backwards from %.3f", li, idx, cx, prevX)
			}
			prevX = cx
			if math.Abs(float64(cy-ln.Y)) > 1 {
				t.Errorf("line %d rune %d: caret Y=%.3f != line Y=%.3f", li, idx, cy, ln.Y)
			}
			if idx < ln.End {
				nx, _, _ := l.Caret(idx + 1)
				if nx > cx+0.5 {
					hit := l.PositionAt(cx+0.25*(nx-cx), midY).Index
					if hit != idx {
						t.Errorf("line %d rune %d: PositionAt near left returned %d", li, idx, hit)
					}
					hitR := l.PositionAt(cx+0.75*(nx-cx), midY).Index
					if hitR != idx+1 {
						t.Errorf("line %d rune %d: PositionAt near right returned %d, want %d", li, idx, hitR, idx+1)
					}
				}
			}
		}
	}
}

func TestHasGlyph(t *testing.T) {
	s := newSystem()
	if !s.HasGlyph(Style{Family: "system-ui", Size: 14}, '\uF79A') {
		t.Error("system-ui at 14px should have U+F79A")
	}
	if s.HasGlyph(Style{Family: "Helvetica", Size: 14}, '\uF79A') {
		t.Error("Helvetica at 14px should not have U+F79A")
	}
}

// Widths measured in WebKit at font: 14px system-ui.
func TestWebMetricsNoRoomBetweenScripts(t *testing.T) {
	s := newSystem()
	style := Style{Family: "system-ui", Size: 14, WebMetrics: true}
	for _, tc := range []struct {
		text string
		want float32
	}{
		{"途（", 27.7821},
		{"I可", 17.4868},
		{"，A", 23.1743},
		{"描述该分组的用途（可选，AI可见）", 221.2447},
	} {
		if got := s.Layout(Params{Text: tc.text, Style: style}).Width; math.Abs(float64(got-tc.want)) > 0.05 {
			t.Errorf("%q is %.4f wide, want %.4f", tc.text, got, tc.want)
		}
	}

	// A line takes what fits once the room is gone.
	const text = "用AI看B的C和D再E"
	w := s.Layout(Params{Text: text, Style: style}).Width
	if n := len(s.Layout(Params{Text: text, Style: style, Width: w}).Lines); n != 1 {
		t.Errorf("%d lines at the width of the text, want 1", n)
	}
	l := s.Layout(Params{Text: text + text, Style: style, Width: w})
	if len(l.Lines) != 2 || l.Lines[0].End != len([]rune(text)) {
		t.Errorf("lines %+v, want the text once on each of two", l.Lines)
	}
}

// Widths measured in WebKit at font: <weight> 12px system-ui, on a system in
// Chinese, whose own system font draws · and “ ” from a Chinese one.
func TestWebMetricsSystemFont(t *testing.T) {
	s := newSystem()
	for _, tc := range []struct {
		text   string
		weight int
		want   float32
	}{
		{"·", 400, 3.563},
		{"行·退", 400, 27.406},
		{"行 · 退", 600, 34.188},
		{"“行”", 400, 22.938},
		{"Hamburgefonts 0123", 400, 118.875},
		{"Hamburgefonts 0123", 500, 121.766},
		{"Hamburgefonts 0123", 600, 124.656},
		{"Hamburgefonts 0123", 700, 127.563},
	} {
		style := Style{Family: "system-ui", Size: 12, Weight: tc.weight, WebMetrics: true}
		if got := s.Layout(Params{Text: tc.text, Style: style}).Width; math.Abs(float64(got-tc.want)) > 0.05 {
			t.Errorf("%q at %d is %.4f wide, want %.4f", tc.text, tc.weight, got, tc.want)
		}
	}
}
