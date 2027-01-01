package text

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

// A baseline moved by whole pixels, which are not exact in DIPs at most
// scales, moves by as many pixels, from the middle of one too.
func TestBaselineMovedByWholePixels(t *testing.T) {
	s := newSystem()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range []engine{s.engine(), &stubEngine{}} {
		for _, scale := range []float32{1, 1.25, 1.5, 1.75, 2, 3} {
			for quarters := range 400 {
				y := float32(quarters) / 4
				for px := range 64 {
					moved := y - float32(px)/scale
					if got, want := e.baseline(moved*scale), e.baseline(y*scale)-float32(px); got != want {
						t.Fatalf("%T at scale %v: baseline %v moved up by %d pixels is at %v, want %v", e, scale, y, px, got, want)
					}
				}
			}
		}
	}
}

func TestNearestBaseline(t *testing.T) {
	cases := []struct {
		y, want float32
	}{
		{20.0, 20},
		{20.2, 20},
		{20.49, 20},
		{20.5, 21},
		{20.9, 21},
	}
	for _, tc := range cases {
		if got := NearestBaseline(tc.y); got != tc.want {
			t.Errorf("NearestBaseline(%v) = %v, want %v", tc.y, got, tc.want)
		}
	}
}

func TestAppendGlyphsNearestBaseline(t *testing.T) {
	s := newSystem()
	l := s.Layout(Params{Text: "Hello", Style: Style{Size: 12}})
	if len(l.Lines) == 0 || len(l.Lines[0].Glyphs) == 0 {
		t.Fatal("empty layout")
	}
	// Pick y so (y + line.Baseline)*2 falls at N + 0.2, where Ceil != Nearest on macOS.
	b := l.Lines[0].Baseline
	scale := float32(2)
	y := (float32(int(b*scale)+1) + 0.2 - b*scale) / scale
	sysGlyphs, _ := s.AppendGlyphs(nil, l, 0, y, scale, 0, 0, -1e6, 1e6, Flat, true, true, false, scene.Color{A: 255}, 0)
	webGlyphs, _ := s.AppendGlyphs(nil, l, 0, y, scale, 0, 0, -1e6, 1e6, Flat, true, true, true, scene.Color{A: 255}, 0)
	if len(sysGlyphs) == 0 || len(sysGlyphs) != len(webGlyphs) {
		t.Fatalf("glyph counts: sys=%d web=%d", len(sysGlyphs), len(webGlyphs))
	}
	wantDiff := s.Baseline((y+b)*scale) - NearestBaseline((y+b)*scale)
	if runtime.GOOS == "darwin" && wantDiff != 1 {
		t.Fatalf("darwin baseline diff = %v, want 1", wantDiff)
	}
	for i := range sysGlyphs {
		if got := sysGlyphs[i].Y - webGlyphs[i].Y; got != wantDiff {
			t.Errorf("glyph %d: sys Y=%v, web Y=%v, diff=%v, want %v", i, sysGlyphs[i].Y, webGlyphs[i].Y, got, wantDiff)
		}
	}
}
