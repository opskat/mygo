package tablelayout

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

type wkCell struct {
	ColSpan int     `json:"colSpan"`
	WPx     float32 `json:"wPx"`
	WPct    float32 `json:"wPct"`
	MinW    float32 `json:"minW"`
	MaxW    float32 `json:"maxW"`
	Empty   bool    `json:"empty"`
}

type wkRow struct {
	Header  bool     `json:"header"`
	BorderB float32  `json:"borderB"`
	Cells   []wkCell `json:"cells"`
}

type wkCase struct {
	Name       string    `json:"name"`
	ContainerW float32   `json:"containerW"`
	TableWPct  float32   `json:"tableWPct"`
	TableWPx   float32   `json:"tableWPx"`
	TableMinW  float32   `json:"tableMinW"`
	Separate   bool      `json:"separate"`
	Spacing    float32   `json:"spacing"`
	Rows       []wkRow   `json:"rows"`
	WantTableW float32   `json:"wantTableW"`
	WantCols   []float32 `json:"wantCols"`
}

func TestWebKitParity(t *testing.T) {
	raw, err := os.ReadFile("testdata/webkit_cases.json")
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	var cases []wkCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("unmarshal testdata: %v", err)
	}
	if len(cases) < 40 {
		t.Fatalf("got %d cases, want at least 40", len(cases))
	}

	var scratch Scratch
	const tol = 0.02

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			var cells []Cell
			numCols := len(tc.WantCols)
			for _, row := range tc.Rows {
				col := 0
				for _, c := range row.Cells {
					sp := max(c.ColSpan, 1)
					var w Length
					if c.WPx >= 0 {
						w = FixedLength(c.WPx)
					} else if c.WPct >= 0 {
						w = PercentLength(c.WPct)
					}
					cells = append(cells, Cell{
						Col:     col,
						ColSpan: sp,
						Width:   w,
						MinW:    c.MinW,
						MaxW:    c.MaxW,
						Empty:   c.Empty,
					})
					col += sp
				}
			}

			var tw Length
			if tc.TableWPx >= 0 {
				tw = FixedLength(tc.TableWPx)
			} else if tc.TableWPct >= 0 {
				tw = PercentLength(tc.TableWPct)
			}
			spec := Spec{
				NumCols:       numCols,
				TableWidth:    tw,
				TableMinWidth: max(tc.TableMinW, 0),
				ContainerW:    tc.ContainerW,
				BorderSpacing: tc.Spacing,
			}

			got := Layout(spec, cells, &scratch)
			if len(got.ColW) != len(tc.WantCols) {
				t.Fatalf("col count = %d, want %d", len(got.ColW), len(tc.WantCols))
			}
			if diff := math.Abs(float64(got.TableW - tc.WantTableW)); diff > tol {
				t.Errorf("tableW: got %.4f, want %.4f (diff %.4f > %.2f)",
					got.TableW, tc.WantTableW, diff, tol)
			}
			for i, want := range tc.WantCols {
				if want < 0 {
					continue
				}
				diff := math.Abs(float64(got.ColW[i] - want))
				if diff > tol {
					t.Errorf("col[%d]: got %.4f, want %.4f (diff %.4f > %.2f)\n  all got:  %v\n  all want: %v",
						i, got.ColW[i], want, diff, tol, got.ColW, tc.WantCols)
				}
			}
		})
	}
}
