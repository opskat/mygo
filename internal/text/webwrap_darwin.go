package text

import (
	"strings"

	"github.com/go-text/typesetting/segmenter"
)

// Breaking lines as WebKit does, under WebMetrics. Core Text's own breaks
// are not WebKit's: it breaks /usr/local after each slash, where WebKit
// breaks it nowhere, and 1-365 before the 1. WebKit takes the breaks between
// ASCII characters from a table, those beside any other from Unicode's
// algorithm.

// webLineBreaks is lineBreaks with the breaks WebKit has.
func webLineBreaks(seg *segmenter.Segmenter, breaks []bool, text []rune) []bool {
	breaks = lineBreaks(seg, breaks, text)
	for i := 1; i < len(text); i++ {
		if a, b := text[i-1], text[i]; a < 0x7F && b < 0x7F {
			before := rune(0)
			if i > 1 {
				before = text[i-2]
			}
			breaks[i] = webBreaksASCII(before, a, b)
		}
	}
	return breaks
}

// webBreaksASCII reports whether WebKit breaks a line between the ASCII
// characters a and b, before being the one before a.
func webBreaksASCII(before, a, b rune) bool {
	switch {
	case a == ' ' || a == '\t':
		return b != ' ' && b != '\t'
	case b == ' ' || b == '\t':
		return false // it hangs at the end of the line
	case a == '-' && b >= '0' && b <= '9':
		// A minus sign, unless it follows a letter or a digit.
		return before < 0x7F && isWebAlnum(before)
	case a == '-':
		return b != ',' && b != '.'
	case a == '?':
		return !strings.ContainsRune("!\"'),./:;?]}", b)
	}
	return strings.ContainsRune("!\"#%&)*+,.:;=>\\]|}~", a) && strings.ContainsRune("(<[{", b)
}

func isWebAlnum(r rune) bool {
	return r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z'
}

// typesetWeb is typesetLines under WebMetrics: lines take what fits of the
// text up to one of breaks, by the widths the glyphs have once laid out as
// WebKit does. A word longer than a line breaks between any characters, as
// with CSS's overflow-wrap: break-word, or, with wholeWords, goes past the
// width, as without it.
func (e *coreText) typesetWeb(typesetter uintptr, start, n int, width float32, breaks []bool, wholeWords bool, index []int, text []rune, italic bool) []shapedLine {
	runMark, glyphMark := len(e.shapeScratch.runs), len(e.shapeScratch.glyphs)
	// pens is how far each rune is from the start of the text on one line.
	first, end := index[start], index[n]
	pens := growTo(e.webPens, end-first+1)
	e.webPens = pens
	clear(pens)
	if line := ct.typesetterCreateLine(typesetter, cfRange{start, n - start}); line != 0 {
		for _, r := range e.lineMetrics(line, index, n, text, italic, true).runs {
			for _, g := range r.glyphs {
				if at := g.Cluster - first + 1; at > 0 && at < len(pens) {
					pens[at] += g.Advance
				}
			}
		}
		ct.release(line)
	}
	e.shapeScratch.runs = e.shapeScratch.runs[:runMark]
	e.shapeScratch.glyphs = e.shapeScratch.glyphs[:glyphMark]
	for i := 1; i < len(pens); i++ {
		pens[i] += pens[i-1]
	}
	// fits reports whether the runes from from to to fit in a line, the
	// spaces they end with hanging past it.
	limit := float64(width) + 1.0/1024
	fits := func(from, to int) bool {
		for to > from && isBreakableSpace(text[to-1]) {
			to--
		}
		return float64(pens[to-first]-pens[from-first]) <= limit
	}

	var lines []shapedLine
	mark := len(e.shapeScratch.lines)
	for start < n {
		from, stop := index[start], 0
		unit := start // where stop is
		for u := start + 1; u <= n; u++ {
			if u < n && !breakAt(breaks, index, u) {
				continue
			}
			if !fits(from, index[u]) {
				if stop == 0 && wholeWords {
					stop, unit = index[u], u
				}
				break
			}
			stop, unit = index[u], u
		}
		if stop == 0 {
			unit = start + max(ct.suggestClusterBreak(typesetter, start, limit), 1)
		}
		line := ct.typesetterCreateLine(typesetter, cfRange{start, unit - start})
		if line == 0 {
			break
		}
		lines = e.addLine(mark, e.lineMetrics(line, index, n, text, italic, true))
		ct.release(line)
		start = unit
	}
	return lines
}

func isBreakableSpace(r rune) bool { return r == ' ' || r == '\t' || r == '\n' }
