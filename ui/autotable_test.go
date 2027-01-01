package ui

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
)

func TestAutoTableVerticalAlign(t *testing.T) {
	var rowEl, cDef, cTop, cBot, cStretch, cTall Element
	_ = NewTester(func() {
		AutoTable().Style(style.Width(style.Fill)).Children(func() {
			rowEl = AutoTableRow().Style(style.BorderWidth(0, 0, 1, 0)).Children(func() {
				cDef = Box().Style(style.Width(60), style.Height(20))
				cTop = Box().Style(style.Width(60), style.Height(20), style.AlignSelf(style.Start))
				cBot = Box().Style(style.Width(60), style.Height(20), style.AlignSelf(style.End))
				cStretch = Box().Style(style.Width(60), style.AlignSelf(style.Stretch))
				cTall = Box().Style(style.Width(60), style.Height(60))
			})
		})
	}, 400, 200)

	rr := rowEl.Bounds()
	if rr.W != 400 || rr.H != 61 { // 60 + 1px bottom border
		t.Fatalf("row rect = %+v, want W=400 H=61", rr)
	}
	if r := cDef.Bounds(); r.Y != 20 || r.H != 20 {
		t.Errorf("default (middle) cell = %+v, want Y=20 H=20", r)
	}
	if r := cTop.Bounds(); r.Y != 0 || r.H != 20 {
		t.Errorf("top cell = %+v, want Y=0 H=20", r)
	}
	if r := cBot.Bounds(); r.Y != 40 || r.H != 20 {
		t.Errorf("bottom cell = %+v, want Y=40 H=20", r)
	}
	if r := cStretch.Bounds(); r.Y != 0 || r.H != 60 {
		t.Errorf("stretch cell = %+v, want Y=0 H=60", r)
	}
	if r := cTall.Bounds(); r.Y != 0 || r.H != 60 {
		t.Errorf("tall cell = %+v, want Y=0 H=60", r)
	}
}

func TestAutoTableBaselineAlign(t *testing.T) {
	var big, small Element
	tt := NewTester(func() {
		AutoTable().Style(style.Width(style.Fill)).Children(func() {
			AutoTableRow().Style(style.Align(style.Baseline)).Children(func() {
				big = Text("Big").Style(style.FontSize(28), style.Padding(4))
				small = Text("Small").Style(style.FontSize(12), style.Padding(4))
			})
		})
	}, 400, 200)

	bb, okB := tt.e.baselineOf(big.node())
	sb, okS := tt.e.baselineOf(small.node())
	if !okB || !okS {
		t.Fatalf("baselines not available: big=%v small=%v", okB, okS)
	}
	by := big.Bounds().Y + bb
	sy := small.Bounds().Y + sb
	if math.Abs(float64(by-sy)) > 0.05 {
		t.Errorf("baselines not aligned: big=%.2f small=%.2f", by, sy)
	}
}

func TestAutoTableNestingAndSameFrameReactivity(t *testing.T) {
	type item struct {
		id   int
		col0 string
		col1 string
	}
	items := NewSignalFunc([]item{
		{1, "A", "short"},
		{2, "B", "medium text"},
	}, slices.Equal)
	showPlaceholder := NewSignal(false)
	dynWide := NewSignal(false)

	var hdr0, hdr1, placeholderCell Element
	tt := NewTester(func() {
		AutoTable().Style(style.Width(style.Fill)).Children(func() {
			Column().Children(func() {
				AutoTableRow().Children(func() {
					hdr0 = Text("H0").Style(style.Padding(8, 12), style.NoWrap(true))
					hdr1 = Text("H1").Style(style.Padding(8, 12), style.Width(style.Fill), style.MaxWidth(0), style.NoWrap(true), style.Ellipsis("…"))
				})
			})
			Column().Children(func() {
				Show(func() bool { return showPlaceholder.Get() }, func() {
					AutoTableRow().Children(func() {
						placeholderCell = Text("Empty state").Style(style.ColumnSpan(-1), style.Padding(16))
					})
				})
				For(func() []item { return items.Get() }, func(it item) int { return it.id }, func(it item) {
					AutoTableRow().Children(func() {
						Text(it.col0).Style(style.Padding(8, 12), style.NoWrap(true))
						Text(it.col1).Style(style.Padding(8, 12), style.Width(style.Fill), style.MaxWidth(0), style.NoWrap(true), style.Ellipsis("…"))
					})
				})
				Dynamic(func() {
					if dynWide.Get() {
						AutoTableRow().Children(func() {
							Text("VeryLongDynamicHeaderValue").Style(style.Padding(8, 12), style.NoWrap(true))
							Text("val").Style(style.Padding(8, 12))
						})
					}
				})
			})
		})
	}, 600, 300)

	w0Before := hdr0.Bounds().W
	w1Before := hdr1.Bounds().W
	if math.Abs(float64(w0Before+w1Before-600)) > 0.1 {
		t.Fatalf("initial col widths %.2f + %.2f != 600", w0Before, w1Before)
	}

	// Add a wider row via ui.For — header must widen in the SAME single frame.
	items.Set([]item{
		{1, "A", "short"},
		{2, "B", "medium text"},
		{3, "MuchWiderColumnZeroValue", "cmd"},
	})
	tt.Frame()
	w0After := hdr0.Bounds().W
	w1After := hdr1.Bounds().W
	if w0After <= w0Before+40 {
		t.Errorf("col0 did not widen in same frame after For update: before=%.2f after=%.2f", w0Before, w0After)
	}
	if math.Abs(float64(w0After+w1After-600)) > 0.1 {
		t.Errorf("after For update col widths %.2f + %.2f != 600", w0After, w1After)
	}

	// Show placeholder row with ColumnSpan(-1): must span full 600px in the same frame.
	showPlaceholder.Set(true)
	tt.Frame()
	if pr := placeholderCell.Bounds(); math.Abs(float64(pr.W-600)) > 0.1 {
		t.Errorf("placeholder colspan=-1 width = %.2f, want 600", pr.W)
	}

	// Toggle Dynamic row that widens col0 even further: same-frame update.
	dynWide.Set(true)
	tt.Frame()
	if w0Dyn := hdr0.Bounds().W; w0Dyn <= w0After {
		t.Errorf("col0 did not widen in same frame after Dynamic update: after=%.2f dyn=%.2f", w0After, w0Dyn)
	}
}

func TestAutoTableStickyHeader(t *testing.T) {
	var scroller, thead Element
	tt := NewTester(func() {
		scroller = Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Scroll)).Children(func() {
			AutoTable().Style(style.Width(style.Fill)).Children(func() {
				thead = Column().Style(
					style.Position(style.Sticky),
					style.Top(0),
					style.ZIndex(10),
					style.Background(style.RGB(30, 30, 30)),
					style.BorderWidth(0, 0, 1, 0),
				).Children(func() {
					AutoTableRow().Children(func() {
						Text("Col A").Style(style.Padding(8, 12), style.NoWrap(true))
						Text("Col B").Style(style.Padding(8, 12), style.Width(style.Fill), style.MaxWidth(0))
					})
				})
				Column().Children(func() {
					for i := range 30 {
						AutoTableRow().Style(style.BorderWidth(0, 0, 1, 0)).Children(func() {
							Text(fmt.Sprintf("Row %d", i)).Style(style.Padding(8, 12), style.NoWrap(true))
							Text("content").Style(style.Padding(8, 12), style.Width(style.Fill), style.MaxWidth(0))
						})
					}
				})
			})
		})
	}, 400, 200)

	if r := thead.Bounds(); r.Y != 0 {
		t.Fatalf("initial thead Y = %v, want 0", r.Y)
	}
	scroller.ScrollTo(0, 150)
	tt.Frame()
	if r := thead.Bounds(); r.Y != 0 {
		t.Errorf("sticky thead Y after scroll 150 = %v, want 0", r.Y)
	}
}

func TestAutoTableMinWidthAndIncrementalCost(t *testing.T) {
	const rows = 200
	cmdSig := NewSignal("SELECT 1")
	var scroller, tbl Element
	tt := NewTester(func() {
		scroller = Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.ScrollBoth)).Children(func() {
			tbl = AutoTable().Style(style.Width(style.Fill), style.MinWidth(720)).Children(func() {
				for i := range rows {
					idx := i
					AutoTableRow().Style(style.BorderWidth(0, 0, 1, 0)).Children(func() {
						Text(fmt.Sprintf("01/02 00:%02d:00", idx%60)).Style(style.Padding(8, 12), style.NoWrap(true))
						Text("ssh_exec").Style(style.Padding(8, 12), style.NoWrap(true))
						if idx == 100 {
							Text(cmdSig).Style(style.Padding(8, 12), style.Width(style.Fill), style.MaxWidth(0), style.NoWrap(true), style.Ellipsis("…"))
						} else {
							Text("systemctl status nginx").Style(style.Padding(8, 12), style.Width(style.Fill), style.MaxWidth(0), style.NoWrap(true), style.Ellipsis("…"))
						}
						Text("OK").Style(style.Padding(8), style.Width(40))
					})
				}
			})
		})
	}, 500, 300)

	if w := tbl.Bounds().W; w < 720 {
		t.Fatalf("table width with MinWidth(720) in 500px container = %v, want >= 720", w)
	}

	// Change one cell in row 100 (w-full max-w-0): must NOT re-measure the other 199 rows.
	tt.e.stats = Stats{}
	cmdSig.Set("SELECT * FROM audit_logs WHERE id > 1000 ORDER BY id DESC")
	tt.Frame()
	if tt.e.stats.Measured > 10 {
		t.Errorf("changing 1 cell measured %d nodes, want <= 10 (must not re-measure other rows)", tt.e.stats.Measured)
	}

	// Scroll: must NOT lay out again.
	tt.e.stats = Stats{}
	scroller.ScrollTo(0, 400)
	tt.Frame()
	if tt.e.stats.Arranged != 0 || tt.e.stats.Measured != 0 {
		t.Errorf("scrolling arranged=%d measured=%d, want 0, 0", tt.e.stats.Arranged, tt.e.stats.Measured)
	}
}

// A cell that does not wrap keeps its content's width, as a <td> with
// white-space: nowrap does, when what is in it could be cut.
func TestAutoTableNoWrapCellKeepsCutContent(t *testing.T) {
	var box, text, label, cut Element
	NewTester(func() {
		label = Text("orders-mysql").Style(style.Position(style.Absolute))
		AutoTable().Style(style.Width(200)).Children(func() {
			AutoTableRow().Children(func() {
				box = Box().Style(style.NoWrap(true), style.Padding(0, 16)).Children(func() {
					Box().Style(style.MaxWidth(160), style.Overflow(style.Clip)).Children(func() {
						text = Text("orders-mysql").Style(style.SingleLine(true))
					})
				})
				cut = Text("SHOW PROCESSLIST and more that does not fit").
					Style(style.Width(style.Fill), style.MaxWidth(0), style.SingleLine(true))
			})
		})
	}, 400, 200)
	want := label.Bounds().W
	if got := text.Bounds().W; got < want-0.01 {
		t.Errorf("text is %.2f wide, want all of its %.2f", got, want)
	}
	if got := box.Bounds().W; got > want+33 {
		t.Errorf("cell is %.2f wide, want %.2f", got, want+32)
	}
	if b := cut.Bounds(); b.X+b.W > 200.01 {
		t.Errorf("the cell that gives way ends at %.2f, past the table", b.X+b.W)
	}
}
