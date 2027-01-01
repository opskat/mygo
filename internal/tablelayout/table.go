// Package tablelayout computes column widths for CSS automatic table layout
// (table-layout: auto), matching WebKit's AutoTableLayout algorithm.
package tablelayout

import (
	"math"
	"slices"
)

// Unbounded is an unknown container width.
const Unbounded = float32(1e30)

// LengthKind is how a cell or table width is specified.
type LengthKind uint8

const (
	// Auto sizes from content.
	Auto LengthKind = iota
	// Fixed is an explicit width in DIPs.
	Fixed
	// Percent is a percentage of the table or container width.
	Percent
)

// Length is a cell or table width specification.
type Length struct {
	Kind  LengthKind
	Value float32
}

// FixedLength returns a Fixed Length of v DIPs.
func FixedLength(v float32) Length { return Length{Kind: Fixed, Value: max(v, 0)} }

// PercentLength returns a Percent Length of p percent.
func PercentLength(p float32) Length { return Length{Kind: Percent, Value: max(p, 0)} }

// Cell is one cell's contribution to the table's column widths.
type Cell struct {
	Col     int
	ColSpan int
	Width   Length
	MinW    float32
	MaxW    float32
	Empty   bool
}

// Spec describes the table's sizing constraints.
type Spec struct {
	NumCols       int
	TableWidth    Length
	TableMinWidth float32
	ContainerW    float32
	// BorderSpacing is the horizontal border-spacing between columns and at
	// the outer edges (0 for border-collapse: collapse or border-spacing: 0).
	BorderSpacing float32
}

// Result is the computed column geometry of a table.
type Result struct {
	ColAt  []float32
	ColW   []float32
	TableW float32
	MinW   float32
	MaxW   float32
}

// colState holds WebKit's AutoTableLayout::Layout fields for one column.
type colState struct {
	logicalW    Length
	effLogicalW Length
	minW        float32
	maxW        float32
	effMinW     float32
	effMaxW     float32
	calcW       float32
	emptyOnly   bool
}

// Scratch holds reusable buffers across Layout calls.
type Scratch struct {
	cols  []colState
	spans []Cell
	colAt []float32
	colW  []float32
}

// ceil64 rounds v up to the next 1/64 DIP, matching WebKit's LayoutUnit::fromFloatCeil.
func ceil64(v float32) float32 {
	return float32(math.Ceil(float64(v)*64-1e-6) / 64)
}

// Layout computes column widths and x positions for spec and cells.
// The returned ColAt and ColW slices are backed by scratch when scratch != nil.
func Layout(spec Spec, cells []Cell, scratch *Scratch) Result {
	if scratch == nil {
		scratch = &Scratch{}
	}
	n := spec.NumCols
	if n <= 0 {
		for _, c := range cells {
			sp := max(c.ColSpan, 1)
			if end := c.Col + sp; end > n {
				n = end
			}
		}
	}
	if n <= 0 {
		return Result{}
	}

	cols := scratch.cols[:0]
	if cap(cols) < n {
		cols = make([]colState, n)
	} else {
		cols = cols[:n]
	}
	for i := range cols {
		cols[i] = colState{emptyOnly: true}
	}
	spans := scratch.spans[:0]

	// Phase 1: recalcColumn for single-column cells, collect spanning cells.
	for _, c := range cells {
		if c.Col < 0 || c.Col >= n {
			continue
		}
		sp := c.ColSpan
		if sp <= 1 {
			col := &cols[c.Col]
			mn := max(c.MinW, 0)
			mx := max(c.MaxW, mn)
			w := c.Width
			if w.Kind == Fixed {
				// WebKit: fixed cell sets max to max(min, fixed) while keeping min at content min.
				mx = max(mn, w.Value)
			}
			if !c.Empty || mn > 0 || mx > 0 || w.Kind != Auto {
				col.emptyOnly = false
			}
			if mn > col.minW {
				col.minW = mn
			}
			if mx > col.maxW {
				col.maxW = mx
			}
			switch w.Kind {
			case Percent:
				if col.logicalW.Kind != Percent || w.Value > col.logicalW.Value {
					col.logicalW = w
				}
			case Fixed:
				if col.logicalW.Kind == Auto || (col.logicalW.Kind == Fixed && w.Value > col.logicalW.Value) {
					col.logicalW = w
				}
			}
		} else {
			if c.Col+sp > n {
				sp = n - c.Col
			}
			c.ColSpan = sp
			spans = append(spans, c)
		}
	}
	scratch.cols = cols
	scratch.spans = spans

	// Phase 2: calcEffectiveLogicalWidth.
	calcEffective(cols, spans, spec.BorderSpacing)

	// Phase 3: computeIntrinsicLogicalWidths.
	hSpacing := spec.BorderSpacing * float32(n+1)
	tableMin, tableMax := intrinsicTableWidths(cols, hSpacing)

	// Determine target table width.
	var targetW float32
	switch spec.TableWidth.Kind {
	case Fixed:
		targetW = max(spec.TableWidth.Value, spec.TableMinWidth)
	case Percent:
		if spec.ContainerW < Unbounded {
			targetW = max(spec.ContainerW*spec.TableWidth.Value/100, spec.TableMinWidth)
		} else {
			targetW = max(tableMax, spec.TableMinWidth)
		}
	default: // Auto
		if spec.ContainerW < Unbounded {
			targetW = min(max(tableMin, spec.ContainerW), tableMax)
		} else {
			targetW = tableMax
		}
		targetW = max(targetW, spec.TableMinWidth)
	}
	tableW := max(targetW, tableMin)
	availInner := max(tableW-hSpacing, 0)

	// Phase 4: AutoTableLayout::layout distribution.
	distribute(cols, availInner)

	colAt := slices.Grow(scratch.colAt[:0], n)[:n]
	colW := slices.Grow(scratch.colW[:0], n)[:n]
	x := spec.BorderSpacing
	for i := range cols {
		colAt[i] = x
		colW[i] = cols[i].calcW
		x += cols[i].calcW + spec.BorderSpacing
	}
	scratch.colAt = colAt
	scratch.colW = colW

	return Result{
		ColAt:  colAt,
		ColW:   colW,
		TableW: tableW,
		MinW:   tableMin,
		MaxW:   tableMax,
	}
}

// IntrinsicWidths returns the table's min-content and max-content widths.
func IntrinsicWidths(spec Spec, cells []Cell, scratch *Scratch) (minW, maxW float32) {
	spec.ContainerW = Unbounded
	r := Layout(spec, cells, scratch)
	return r.MinW, r.MaxW
}

func calcEffective(cols []colState, spans []Cell, spacing float32) {
	remainingPct := float32(100)
	for i := range cols {
		c := &cols[i]
		c.effMinW = c.minW
		c.effMaxW = max(c.maxW, c.minW)
		c.effLogicalW = c.logicalW
		if c.effLogicalW.Kind == Percent {
			p := min(c.effLogicalW.Value, remainingPct)
			remainingPct -= p
			if p <= 0 {
				c.effLogicalW = Length{Kind: Auto}
			} else {
				c.effLogicalW = PercentLength(p)
			}
		}
	}

	if len(spans) == 0 {
		return
	}
	// Sort span cells by ascending ColSpan (stable).
	slices.SortStableFunc(spans, func(a, b Cell) int {
		return a.ColSpan - b.ColSpan
	})

	for _, sc := range spans {
		pos := sc.Col
		end := pos + sc.ColSpan
		spanSpacing := spacing * float32(sc.ColSpan-1)
		cellMin := max(sc.MinW-spanSpacing, 0)
		cellMax := max(sc.MaxW-spanSpacing, cellMin)
		if sc.Width.Kind == Fixed {
			cellMax = max(cellMin, sc.Width.Value-spanSpacing)
		}

		// Compute sums over spanned columns.
		var sumMin, sumMax, sumAutoMax, sumFixedMax, sumPct float32
		var autoCount, fixedCount, pctCount, nonEmptyCount int
		for i := pos; i < end; i++ {
			c := &cols[i]
			sumMin += c.effMinW
			sumMax += c.effMaxW
			if !c.emptyOnly {
				nonEmptyCount++
			}
			switch c.effLogicalW.Kind {
			case Percent:
				sumPct += c.effLogicalW.Value
				pctCount++
			case Fixed:
				sumFixedMax += c.effMaxW
				fixedCount++
			default:
				if !c.emptyOnly {
					sumAutoMax += c.effMaxW
					autoCount++
				}
			}
		}

		// Distribute span's min-width excess.
		if cellMin > sumMin {
			rem := cellMin - sumMin
			// First, if there are columns with effMax > effMin, grow effMin toward effMax.
			var growRoom float32
			for i := pos; i < end; i++ {
				if d := cols[i].effMaxW - cols[i].effMinW; d > 0 {
					growRoom += d
				}
			}
			if growRoom > 0 {
				take := min(rem, growRoom)
				for i := pos; i < end; i++ {
					if d := cols[i].effMaxW - cols[i].effMinW; d > 0 {
						cols[i].effMinW += take * (d / growRoom)
					}
				}
				rem -= take
			}
			if rem > 0 {
				// Still need more min width: prefer auto cols, then fixed, then percent, then all.
				switch {
				case autoCount > 0:
					for i := pos; i < end; i++ {
						c := &cols[i]
						if c.effLogicalW.Kind == Auto && !c.emptyOnly {
							var share float32
							if sumAutoMax > 0 {
								share = rem * (c.effMaxW / sumAutoMax)
							} else {
								share = rem / float32(autoCount)
							}
							c.effMinW += share
						}
					}
				case fixedCount > 0:
					for i := pos; i < end; i++ {
						c := &cols[i]
						if c.effLogicalW.Kind == Fixed {
							var share float32
							if sumFixedMax > 0 {
								share = rem * (c.effMaxW / sumFixedMax)
							} else {
								share = rem / float32(fixedCount)
							}
							c.effMinW += share
						}
					}
				case pctCount > 0:
					for i := pos; i < end; i++ {
						c := &cols[i]
						if c.effLogicalW.Kind == Percent {
							var share float32
							if sumPct > 0 {
								share = rem * (c.effLogicalW.Value / sumPct)
							} else {
								share = rem / float32(pctCount)
							}
							c.effMinW += share
						}
					}
				default:
					share := rem / float32(sc.ColSpan)
					for i := pos; i < end; i++ {
						cols[i].effMinW += share
					}
				}
			}
		}

		// Distribute span's max-width excess.
		// WebKit distributes (cellMax - sumMax) proportionally to effMaxW across all
		// spanned columns (using sumMax as denominator), applying the increase to
		// auto columns. Notably, WebKit does not raise effMaxW to effMinW afterward.
		if cellMax > sumMax {
			rem := cellMax - sumMax
			if sumMax > 0 {
				for i := pos; i < end; i++ {
					c := &cols[i]
					if c.effLogicalW.Kind == Auto && !c.emptyOnly {
						c.effMaxW += rem * (c.effMaxW / sumMax)
					}
				}
			} else {
				share := rem / float32(sc.ColSpan)
				for i := pos; i < end; i++ {
					cols[i].effMaxW += share
					cols[i].emptyOnly = false
				}
			}
		}
	}
}

func intrinsicTableWidths(cols []colState, hSpacing float32) (minW, maxW float32) {
	var totalMin, totalMax float32
	var totalPct, nonPctMax float32
	for i := range cols {
		c := &cols[i]
		totalMin += c.effMinW
		totalMax += c.effMaxW
		if c.effLogicalW.Kind == Percent {
			totalPct += c.effLogicalW.Value
		} else {
			nonPctMax += c.effMaxW
		}
	}
	scaledMax := totalMax
	if totalPct > 0 {
		for i := range cols {
			c := &cols[i]
			if c.effLogicalW.Kind == Percent && c.effLogicalW.Value > 0 {
				scaledMax = max(scaledMax, c.effMaxW*100/c.effLogicalW.Value)
			}
		}
		if totalPct < 100 && nonPctMax > 0 {
			scaledMax = max(scaledMax, nonPctMax*100/(100-totalPct))
		}
	}
	return totalMin + hSpacing, max(scaledMax, totalMin) + hSpacing
}

func distribute(cols []colState, tableW float32) {
	var totalMin float32
	for i := range cols {
		cols[i].calcW = cols[i].effMinW
		totalMin += cols[i].effMinW
	}
	avail := tableW - totalMin
	if avail <= 0 {
		return
	}

	// Pass 1: Percent columns.
	var totalPctWant float32
	for i := range cols {
		c := &cols[i]
		if c.effLogicalW.Kind == Percent {
			target := tableW * c.effLogicalW.Value / 100
			if want := target - c.effMinW; want > 0 {
				totalPctWant += want
			}
		}
	}
	if totalPctWant > 0 && avail > 0 {
		scale := float32(1)
		if totalPctWant > avail {
			scale = avail / totalPctWant
		}
		var used float32
		for i := range cols {
			c := &cols[i]
			if c.effLogicalW.Kind == Percent {
				target := tableW * c.effLogicalW.Value / 100
				if want := target - c.effMinW; want > 0 {
					add := want * scale
					c.calcW = ceil64(c.effMinW + add)
					used += add
				}
			}
		}
		avail = max(avail-used, 0)
	}

	// Pass 2: Fixed columns up to effMaxW.
	if avail > 0 {
		var totalFixedWant float32
		for i := range cols {
			c := &cols[i]
			if c.effLogicalW.Kind == Fixed {
				if want := c.effMaxW - c.effMinW; want > 0 {
					totalFixedWant += want
				}
			}
		}
		if totalFixedWant > 0 {
			scale := float32(1)
			if totalFixedWant > avail {
				scale = avail / totalFixedWant
			}
			var used float32
			for i := range cols {
				c := &cols[i]
				if c.effLogicalW.Kind == Fixed {
					if want := c.effMaxW - c.effMinW; want > 0 {
						add := want * scale
						c.calcW = ceil64(c.effMinW + add)
						used += add
					}
				}
			}
			avail = max(avail-used, 0)
		}
	}

	// Pass 3 & 4: Auto (non-empty) columns.
	// WebKit walks auto columns left-to-right, giving each max(effMinW, remBudget * effMaxW / remMax)
	// and subtracting the granted width from remBudget. If a later column's effMinW floor causes
	// the total to exceed budget, WebKit shrinks the columns that exceeded their effMinW
	// proportionally to (calcW - effMinW).
	if avail > 0 {
		var totalAutoMax, totalAutoMin float32
		var autoCount int
		for i := range cols {
			c := &cols[i]
			if c.effLogicalW.Kind == Auto && !c.emptyOnly {
				totalAutoMax += c.effMaxW
				totalAutoMin += c.effMinW
				autoCount++
			}
		}
		if autoCount > 0 {
			budget := avail + totalAutoMin
			if totalAutoMax > 0 {
				remBudget := budget
				remMax := totalAutoMax
				var assigned float32
				for i := range cols {
					c := &cols[i]
					if c.effLogicalW.Kind != Auto || c.emptyOnly {
						continue
					}
					w := c.effMinW
					if remMax > 0 && remBudget > 0 {
						share := remBudget * (c.effMaxW / remMax)
						if share > w {
							w = share
						}
					}
					c.calcW = w
					remBudget -= w
					remMax -= c.effMaxW
					assigned += w
				}
				if excess := assigned - budget; excess > 1e-4 {
					var totalShrinkable float32
					for i := range cols {
						c := &cols[i]
						if c.effLogicalW.Kind == Auto && !c.emptyOnly {
							if s := c.calcW - c.effMinW; s > 0 {
								totalShrinkable += s
							}
						}
					}
					if totalShrinkable > 0 {
						for i := range cols {
							c := &cols[i]
							if c.effLogicalW.Kind == Auto && !c.emptyOnly {
								if s := c.calcW - c.effMinW; s > 0 {
									c.calcW -= excess * (s / totalShrinkable)
								}
							}
						}
					}
				}
				for i := range cols {
					c := &cols[i]
					if c.effLogicalW.Kind == Auto && !c.emptyOnly {
						c.calcW = ceil64(c.calcW)
					}
				}
				avail = 0
			} else {
				share := budget / float32(autoCount)
				for i := range cols {
					c := &cols[i]
					if c.effLogicalW.Kind == Auto && !c.emptyOnly {
						c.calcW = ceil64(max(c.effMinW, share))
					}
				}
				avail = 0
			}
		}
	}

	// Pass 5: Remaining space to Fixed columns (when no auto columns took it).
	if avail > 0 {
		var totalFixedMax float32
		for i := range cols {
			c := &cols[i]
			if c.effLogicalW.Kind == Fixed {
				totalFixedMax += c.effMaxW
			}
		}
		if totalFixedMax > 0 {
			for i := range cols {
				c := &cols[i]
				if c.effLogicalW.Kind == Fixed {
					c.calcW = ceil64(c.calcW + avail*(c.effMaxW/totalFixedMax))
				}
			}
			avail = 0
		}
	}

	// Pass 6: Remaining space to Percent columns.
	if avail > 0 {
		var totalPct float32
		for i := range cols {
			c := &cols[i]
			if c.effLogicalW.Kind == Percent {
				totalPct += c.effLogicalW.Value
			}
		}
		if totalPct > 0 {
			for i := range cols {
				c := &cols[i]
				if c.effLogicalW.Kind == Percent {
					c.calcW = ceil64(c.calcW + avail*(c.effLogicalW.Value/totalPct))
				}
			}
			avail = 0
		}
	}

	// Pass 7: Remaining space to Empty columns.
	if avail > 0 {
		var emptyCount int
		for i := range cols {
			if cols[i].emptyOnly {
				emptyCount++
			}
		}
		if emptyCount > 0 {
			share := avail / float32(emptyCount)
			for i := range cols {
				if cols[i].emptyOnly {
					cols[i].calcW = ceil64(cols[i].calcW + share)
				}
			}
		}
	}
}
