package editor

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestGutterWidthsLayout(t *testing.T) {
	st := &State{
		Buffer:             NewBuffer("one\ntwo\n"),
		GutterLeading:      18,
		GutterNumbersWidth: 37,
		GutterDecorations:  10,
		GutterPadding:      -1,
	}
	tt := newTester(func() { focus(View(st).Style(fillStyle)) }, 300, 120)
	defer tt.Close()
	tt.Frame()
	if got := st.GutterWidth(); got != 65 {
		t.Fatalf("GutterWidth = %v, want 65", got)
	}
	if got := st.TextX(); got != 65 {
		t.Fatalf("TextX = %v, want 65", got)
	}

	unified := &State{
		Buffer:                NewBuffer("one\ntwo\n"),
		GutterOldNumbersWidth: 37,
		GutterLeading:         18,
		GutterNumbersWidth:    37,
		GutterDecorations:     10,
		GutterPadding:         -1,
	}
	tt2 := newTester(func() { View(unified).Style(fillStyle) }, 300, 120)
	defer tt2.Close()
	tt2.Frame()
	if got := unified.GutterWidth(); got != 102 {
		t.Fatalf("unified GutterWidth = %v, want 102", got)
	}
}

func TestCompletionSortTextOrdersItems(t *testing.T) {
	st := &State{Buffer: NewBuffer("x")}
	tt := newTester(func() { focus(View(st).Style(fillStyle)) }, 300, 120)
	defer tt.Close()
	st.SetSelections(Selection{Anchor: 1, Head: 1})
	st.ShowCompletions(0, []Completion{
		{Label: "x2", Insert: "x2", SortText: "2"},
		{Label: "x1", Insert: "x1", SortText: "1"},
	})
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := st.Buffer.String(); got != "x1" {
		t.Fatalf("after accepting sorted completion: %q, want %q", got, "x1")
	}
}

func TestNoCaretFindOnlySeedsFromSelection(t *testing.T) {
	st := &State{Buffer: NewBuffer("hello world"), NoCaretFind: true}
	tt := newTester(func() { focus(View(st).Style(fillStyle)) }, 300, 120)
	defer tt.Close()
	st.SetSelections(Selection{Anchor: 6, Head: 6})
	tt.Frame()
	st.Run(Find)
	tt.Frame()
	if got := st.FindQuery().Text; got != "" {
		t.Fatalf("NoCaretFind query = %q, want empty", got)
	}

	st2 := &State{Buffer: NewBuffer("hello world")}
	tt2 := newTester(func() { View(st2).Style(fillStyle) }, 300, 120)
	defer tt2.Close()
	st2.SetSelections(Selection{Anchor: 6, Head: 6})
	tt2.Frame()
	st2.Run(Find)
	tt2.Frame()
	if got := st2.FindQuery().Text; got != "world" {
		t.Fatalf("default query = %q, want %q", got, "world")
	}
}

func TestHighlightWordAtCaretPaints(t *testing.T) {
	theme := &Theme{
		Background:    style.RGB(255, 255, 255),
		Text:          style.RGB(0, 0, 0),
		WordHighlight: style.RGB(255, 0, 0),
	}
	render := func(enabled bool) int {
		st := &State{
			Buffer:               NewBuffer("alpha beta"),
			Theme:                theme,
			HighlightWordAtCaret: enabled,
		}
		tt := newTester(func() { focus(View(st).Style(fillStyle)) }, 300, 100)
		defer tt.Close()
		st.SetSelections(Selection{Anchor: 2, Head: 2})
		tt.Frame()
		img := tt.Image()
		count := 0
		for y := 0; y < 40; y++ {
			for x := 0; x < 120; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if r>>8 > 200 && g>>8 < 80 && b>>8 < 80 {
					count++
				}
			}
		}
		return count
	}
	if n := render(false); n != 0 {
		t.Fatalf("no highlight painted %d red pixels", n)
	}
	if n := render(true); n < 50 {
		t.Fatalf("word highlight painted only %d red pixels", n)
	}
}

func TestFindMatchAboveSelectionAndSquare(t *testing.T) {
	theme := &Theme{
		Background:        style.RGB(255, 255, 255),
		Text:              style.RGB(0, 0, 0),
		Selection:         style.RGB(0, 0, 255),
		InactiveSelection: style.RGB(0, 0, 255),
		Match:             style.RGB(255, 0, 0),
		CurrentMatch:      style.RGB(255, 0, 0),
	}
	render := func(above, square bool) int {
		st := &State{
			Buffer:                  NewBuffer("xoo"),
			Theme:                   theme,
			FindMatchAboveSelection: above,
			FindMatchSquare:         square,
		}
		tt := newTester(func() { focus(View(st).Style(fillStyle)) }, 300, 100)
		defer tt.Close()
		tt.Frame()
		st.Find("oo")
		tt.Frame()
		img := tt.Image()
		red := 0
		for y := 0; y < 40; y++ {
			for x := 0; x < 120; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if r>>8 > 200 && g>>8 < 80 && b>>8 < 80 {
					red++
				}
			}
		}
		return red
	}
	if n := render(false, false); n != 0 {
		t.Fatalf("without option match should be under selection, got %d red pixels", n)
	}
	if n := render(true, true); n < 50 {
		t.Fatalf("with options match should paint over selection, got %d red pixels", n)
	}
}

func TestScrollbarEdgePaints(t *testing.T) {
	theme := &Theme{
		Background:    style.RGB(255, 255, 255),
		Text:          style.RGB(0, 0, 0),
		ScrollbarEdge: style.RGB(255, 0, 0),
	}
	st := &State{
		Buffer:    NewBuffer("x"),
		Theme:     theme,
		Scrollbar: ScrollbarStyle{TrackWidth: 8},
	}
	tt := newTester(func() { View(st).Style(fillStyle) }, 200, 80)
	defer tt.Close()
	tt.Frame()
	img := tt.Image()
	// scale 1 in tester? check pixel at x = 200 - 8 - width? fillStyle fills 200x80.
	// Scan row for the red edge at x=192.
	r, g, b, _ := img.At(192, 40).RGBA()
	if r>>8 < 200 || g>>8 > 80 || b>>8 > 80 {
		t.Fatalf("scrollbar edge pixel = (%d,%d,%d), want red", r>>8, g>>8, b>>8)
	}
}

func TestDiffActiveLineAndFillerBands(t *testing.T) {
	theme := &Theme{
		Background: style.RGB(255, 255, 255),
		Text:       style.RGB(0, 0, 0),
		ActiveLine: style.RGB(0, 0, 255),
		DiffFiller: style.RGB(255, 0, 0),
		Added:      style.RGB(0, 180, 0),
		Deleted:    style.RGB(180, 0, 0),
		Modified:   style.RGB(180, 120, 0),
	}
	ds := &DiffState{
		Old:         NewBuffer("a\nz\n"),
		New:         NewBuffer("a\nb\nz\n"),
		Layout:      DiffSplit,
		Theme:       theme,
		ActiveLine:  true,
		FillerBands: true,
	}
	tt := newTester(func() { DiffView(ds).Style(fillStyle) }, 400, 120)
	defer tt.Close()
	tt.Frame()
	img := tt.Image()
	blue, red := 0, 0
	for y := 0; y < 120; y++ {
		for x := 0; x < 400; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			r8, g8, b8 := r>>8, g>>8, b>>8
			if b8 > 200 && r8 < 80 && g8 < 80 {
				blue++
			}
			if r8 > 200 && g8 < 80 && b8 < 80 {
				red++
			}
		}
	}
	if blue < 100 {
		t.Fatalf("active line painted %d blue pixels, want at least 100", blue)
	}
	if red < 50 {
		t.Fatalf("filler bands painted %d red pixels, want at least 50", red)
	}
}
