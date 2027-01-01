//go:build darwin

package ui

import (
	"encoding/json"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
)

type wkTestCell struct {
	Text     string  `json:"text"`
	Pad      string  `json:"pad"`
	FS       float32 `json:"fs"`
	Mono     bool    `json:"mono"`
	Nowrap   bool    `json:"nowrap"`
	BreakAll bool    `json:"breakAll"`
	Anywhere bool    `json:"anywhere"`
	Ellipsis bool    `json:"ellipsis"`
	MinWAttr float32 `json:"minWAttr"`
	MaxWAttr float32 `json:"maxWAttr"`
	BorderB  float32 `json:"borderB"`
	ColSpan  int     `json:"colSpan"`
	WPx      float32 `json:"wPx"`
	WPct     float32 `json:"wPct"`
}

type wkTestRow struct {
	Header  bool         `json:"header"`
	BorderB float32      `json:"borderB"`
	Cells   []wkTestCell `json:"cells"`
}

type wkWantCell struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
	W float32 `json:"w"`
	H float32 `json:"h"`
}

type wkWantRow struct {
	H     float32      `json:"h"`
	Cells []wkWantCell `json:"cells"`
}

type wkTestCase struct {
	Name       string      `json:"name"`
	ContainerW float32     `json:"containerW"`
	TableWPct  float32     `json:"tableWPct"`
	TableWPx   float32     `json:"tableWPx"`
	TableMinW  float32     `json:"tableMinW"`
	Rows       []wkTestRow `json:"rows"`
	WantTableW float32     `json:"wantTableW"`
	WantCols   []float32   `json:"wantCols"`
	WantRows   []wkWantRow `json:"wantRows"`
}

func parseCSSPad(pad string) style.Edges {
	if pad == "" {
		return style.Pad(0)
	}
	fields := strings.Fields(pad)
	vals := make([]float32, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSuffix(f, "px")
		v, _ := strconv.ParseFloat(f, 32)
		vals = append(vals, float32(v))
	}
	return style.Pad(vals...)
}

func TestAutoTableWebKitDarwin(t *testing.T) {
	raw, err := os.ReadFile("../internal/tablelayout/testdata/webkit_cases.json")
	if err != nil {
		t.Fatalf("read webkit_cases.json: %v", err)
	}
	var all []wkTestCase
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	// Select 10 varied cases covering English, CJK, fixed, percent, max-w-0,
	// min-width, colspan, and real opskat tables.
	selected := map[string]bool{
		"auto_wide_600":                true,
		"cjk_mixed_800":                true,
		"fixed_and_auto_600":           true,
		"pct_100_maxw0_640":            true,
		"pct_30_auto_600":              true,
		"colspan_full_placeholder_600": true,
		"table_minw_720_in_500":        true,
		"audit_log_640":                true,
		"audit_log_1280":               true,
		"k8s_pods_960":                 true,
		"kafka_messages_1100":          true,
		"file_transfer_1400":           true,
	}

	const tol = 0.5
	ran := 0
	for _, tc := range all {
		if !selected[tc.Name] {
			continue
		}
		ran++
		t.Run(tc.Name, func(t *testing.T) {
			th := webTheme(false)
			th.FontSize = 14
			var cellEls [][]Element
			_ = NewTester(func() {
				Current().SetTheme(th)
				var tAttrs []style.Attr
				if tc.TableWPct > 0 {
					tAttrs = append(tAttrs, style.Width(style.Percent(tc.TableWPct)))
				} else if tc.TableWPx > 0 {
					tAttrs = append(tAttrs, style.Width(tc.TableWPx))
				}
				if tc.TableMinW > 0 {
					tAttrs = append(tAttrs, style.MinWidth(tc.TableMinW))
				}
				AutoTable().Style(tAttrs...).Children(func() {
					cellEls = make([][]Element, len(tc.Rows))
					for ri, row := range tc.Rows {
						var rAttrs []style.Attr
						if row.BorderB > 0 {
							rAttrs = append(rAttrs, style.BorderWidth(0, 0, row.BorderB, 0))
						}
						AutoTableRow().Style(rAttrs...).Children(func() {
							cellEls[ri] = make([]Element, len(row.Cells))
							for ci, c := range row.Cells {
								attrs := []style.Attr{
									style.Padding(parseCSSPad(c.Pad)),
									style.LineHeight(20),
								}
								if row.Header {
									attrs = append(attrs, style.FontWeight(style.Medium))
								}
								if c.FS > 0 {
									attrs = append(attrs, style.FontSize(c.FS))
								}
								if c.Mono {
									attrs = append(attrs, style.Font("Menlo"))
								}
								if c.Nowrap {
									attrs = append(attrs, style.NoWrap(true))
								}
								if c.BreakAll || c.Anywhere {
									attrs = append(attrs, style.BreakAll(true))
								}
								if c.Ellipsis {
									attrs = append(attrs, style.Ellipsis("…"), style.Overflow(style.Clip))
								}
								if c.MinWAttr >= 0 {
									attrs = append(attrs, style.MinWidth(c.MinWAttr))
								}
								if c.MaxWAttr >= 0 {
									attrs = append(attrs, style.MaxWidth(c.MaxWAttr))
								}
								if c.WPx >= 0 {
									attrs = append(attrs, style.Width(c.WPx))
								} else if c.WPct >= 0 {
									attrs = append(attrs, style.Width(style.Percent(c.WPct)))
								}
								if c.ColSpan > 1 {
									attrs = append(attrs, style.ColumnSpan(c.ColSpan))
								}
								if c.BorderB > 0 {
									attrs = append(attrs, style.BorderWidth(0, 0, c.BorderB, 0))
								}
								cellEls[ri][ci] = Text(c.Text).Style(attrs...)
							}
						})
					}
				})
			}, tc.ContainerW, 600)

			for ri, wantRow := range tc.WantRows {
				for ci, wantCell := range wantRow.Cells {
					got := cellEls[ri][ci].Bounds()
					if dx := math.Abs(float64(got.X - wantCell.X)); dx > tol {
						t.Errorf("row[%d] cell[%d] X: got %.2f, want %.2f (diff %.2f > %.1f)",
							ri, ci, got.X, wantCell.X, dx, tol)
					}
					if dw := math.Abs(float64(got.W - wantCell.W)); dw > tol {
						t.Errorf("row[%d] cell[%d] W: got %.2f, want %.2f (diff %.2f > %.1f)",
							ri, ci, got.W, wantCell.W, dw, tol)
					}
				}
			}
		})
	}
	if ran < 6 {
		t.Fatalf("only ran %d cases, want at least 6", ran)
	}
}
