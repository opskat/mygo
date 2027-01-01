package vt

import (
	"unicode"

	"golang.org/x/text/width"
)

type runeRange struct {
	lo, hi rune
	val    uint8
}

// widthOverrides holds the exact ranges where Ghostty's Unicode 17 width
// differs from (unicode.Mn/Me/Cf -> 0, x/text/width Wide/Fullwidth -> 2,
// else -> 1). Sorted ascending by lo for binary search.
var widthOverrides = []runeRange{
	{0x00AD, 0x00AD, 1},
	{0x05C8, 0x05C9, 0},
	{0x0600, 0x0605, 1},
	{0x06DD, 0x06DD, 1},
	{0x070F, 0x070F, 1},
	{0x0890, 0x0891, 1},
	{0x08E2, 0x08E2, 1},
	{0x0B53, 0x0B54, 0},
	{0x115F, 0x11FF, 0},
	{0x1ADE, 0x1ADF, 0},
	{0x1AEC, 0x1AF0, 0},
	{0x2028, 0x2029, 0},
	{0x2065, 0x2065, 0},
	{0x2E3A, 0x2E3B, 2},
	{0x3164, 0x3164, 0},
	{0xD7B0, 0xD7C6, 0},
	{0xD7CB, 0xD7FB, 0},
	{0xFFA0, 0xFFA0, 0},
	{0xFFF0, 0xFFF8, 0},
	{0xFFF9, 0xFFFB, 1},
	{0x10ECB, 0x10ECF, 0},
	{0x10EF0, 0x10EF9, 0},
	{0x110BD, 0x110BD, 1},
	{0x110CD, 0x110CD, 1},
	{0x11DF0, 0x11DF0, 0},
	{0x13430, 0x1343F, 1},
	{0x16D63, 0x16D63, 0},
	{0x16D67, 0x16D6A, 0},
	{0x18CD6, 0x18CDA, 2},
	{0x18D1F, 0x18D20, 2},
	{0x18E00, 0x19191, 2},
	{0x191A0, 0x191D2, 2},
	{0x1B123, 0x1B128, 2},
	{0x1B168, 0x1B168, 2},
	{0x1D127, 0x1D128, 0},
	{0x1D25B, 0x1D25C, 0},
	{0x1F1AE, 0x1F1AE, 2},
	{0x1F1E6, 0x1F1FF, 2},
	{0x1F6D9, 0x1F6D9, 2},
	{0x1F7DA, 0x1F7DA, 2},
	{0x1FA8B, 0x1FA8D, 2},
	{0x1FACC, 0x1FACC, 2},
	{0x1FADD, 0x1FADD, 2},
	{0x1FAEB, 0x1FAEB, 2},
	{0x1FAF9, 0x1FAFA, 2},
	{0x2FFFE, 0x2FFFF, 1},
	{0x3FFFE, 0x3FFFF, 1},
	{0xE0000, 0xE0000, 0},
	{0xE0002, 0xE001F, 0},
	{0xE0080, 0xE00FF, 0},
	{0xE01F0, 0xE0FFF, 0},
}

// charWidth returns the display width (0, 1, or 2) of rune r, matching
// libghostty-vt across all Unicode scalar values.
func charWidth(r rune) int {
	if r < 0x7F {
		if r < 0x20 {
			return 0
		}
		return 1
	}
	if r < 0xA0 {
		return 0
	}
	if isPlainCJK(r) {
		return 2
	}
	// Binary search overrides.
	lo, hi := 0, len(widthOverrides)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if r < widthOverrides[mid].lo {
			hi = mid
		} else if r > widthOverrides[mid].hi {
			lo = mid + 1
		} else {
			return int(widthOverrides[mid].val)
		}
	}
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r) {
		return 0
	}
	switch width.LookupRune(r).Kind() {
	case width.EastAsianWide, width.EastAsianFullwidth:
		return 2
	}
	return 1
}

// isPlainCJK reports whether r is one of the ideographs or kana most CJK
// text is made of, which are all wide and join nothing.
func isPlainCJK(r rune) bool {
	return r >= 0x3041 && r <= 0x3096 || r >= 0x30A1 && r <= 0x30FA || r >= 0x3400 && r <= 0x4DBF || r >= 0x4E00 && r <= 0x9FFF
}

// Grapheme cluster break properties (UAX #29).
type gbp uint8

const (
	gbOther gbp = iota
	gbControl
	gbExtend
	gbZWJ
	gbRegionalIndicator
	gbPrepend
	gbSpacingMark
	gbL
	gbV
	gbT
	gbLV
	gbLVT
	gbExtPict
)

// graphemeState tracks UAX #29 stateful rules across consecutive runes in a
// terminal cell (mode 2027).
type graphemeState struct {
	lastProp     gbp
	extPictChain bool // saw ExtPict followed by zero or more Extend
	extPictZWJ   bool // saw ExtPict Extend* ZWJ
	riOdd        bool // odd number of consecutive Regional Indicators
}

// start initializes grapheme state for a new base rune r.
func (g *graphemeState) start(r rune) {
	p := graphemeProp(r)
	g.lastProp = p
	g.extPictChain = p == gbExtPict
	g.extPictZWJ = false
	g.riOdd = p == gbRegionalIndicator
}

// shouldJoin reports whether rune r joins the grapheme cluster started by
// previous runes (updating state if it joins).
func (g *graphemeState) shouldJoin(r rune) bool {
	p := graphemeProp(r)
	if g.lastProp == gbControl || p == gbControl {
		return false
	}
	// A skin tone changes an emoji and is one of its own after anything
	// else, though Unicode has it extend whatever it follows.
	if r >= 0x1F3FB && r <= 0x1F3FF && g.lastProp != gbExtPict {
		return false
	}
	// GB9: x (Extend | ZWJ)
	if p == gbExtend {
		g.lastProp = p
		// extPictChain stays as is; extPictZWJ resets
		g.extPictZWJ = false
		g.riOdd = false
		return true
	}
	if p == gbZWJ {
		g.extPictZWJ = g.extPictChain
		g.extPictChain = false
		g.lastProp = p
		g.riOdd = false
		return true
	}
	// GB9a: x SpacingMark
	if p == gbSpacingMark {
		g.lastProp = p
		g.extPictChain = false
		g.extPictZWJ = false
		g.riOdd = false
		return true
	}
	// GB9b: Prepend x
	if g.lastProp == gbPrepend {
		g.lastProp = p
		g.extPictChain = p == gbExtPict
		g.extPictZWJ = false
		g.riOdd = p == gbRegionalIndicator
		return true
	}
	// GB11: ExtPict Extend* ZWJ x ExtPict
	if g.extPictZWJ && p == gbExtPict {
		g.lastProp = p
		g.extPictChain = true
		g.extPictZWJ = false
		g.riOdd = false
		return true
	}
	// GB12/13: Regional_Indicator x Regional_Indicator (pairs only)
	if p == gbRegionalIndicator && g.riOdd {
		g.lastProp = p
		g.extPictChain = false
		g.extPictZWJ = false
		g.riOdd = false
		return true
	}
	// GB6-GB8: Hangul syllable sequences
	switch g.lastProp {
	case gbL:
		if p == gbL || p == gbV || p == gbLV || p == gbLVT {
			g.lastProp = p
			return true
		}
	case gbLV, gbV:
		if p == gbV || p == gbT {
			g.lastProp = p
			return true
		}
	case gbLVT, gbT:
		if p == gbT {
			g.lastProp = p
			return true
		}
	}
	return false
}

func graphemeProp(r rune) gbp {
	if r < 0x80 {
		if r < 0x20 || r == 0x7F {
			return gbControl
		}
		return gbOther
	}
	if isPlainCJK(r) {
		return gbOther
	}
	if r == 0x200D {
		return gbZWJ
	}
	if r >= 0x1F1E6 && r <= 0x1F1FF {
		return gbRegionalIndicator
	}
	// Emoji modifiers (Fitzpatrick skin tones) are Extend in UAX #29.
	if r >= 0x1F3FB && r <= 0x1F3FF {
		return gbExtend
	}
	// Variation selectors and Tags are Extend.
	if (r >= 0xFE00 && r <= 0xFE0F) || (r >= 0xE0100 && r <= 0xE01EF) || (r >= 0xE0020 && r <= 0xE007F) {
		return gbExtend
	}
	if r == 0x200C { // ZWNJ
		return gbExtend
	}
	// Hangul Jamo & Syllables.
	if r >= 0x1100 && r <= 0x115F || r >= 0xA960 && r <= 0xA97C {
		return gbL
	}
	if r >= 0x1160 && r <= 0x11A7 || r >= 0xD7B0 && r <= 0xD7C6 {
		return gbV
	}
	if r >= 0x11A8 && r <= 0x11FF || r >= 0xD7CB && r <= 0xD7FB {
		return gbT
	}
	if r >= 0xAC00 && r <= 0xD7A3 {
		if (r-0xAC00)%28 == 0 {
			return gbLV
		}
		return gbLVT
	}
	// Extended_Pictographic ranges (Unicode 17).
	if isExtPict(r) {
		return gbExtPict
	}
	// Combining marks: Mn and Me are Extend; Mc is SpacingMark (except a few Extend).
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
		return gbExtend
	}
	if unicode.Is(unicode.Mc, r) {
		return gbSpacingMark
	}
	// Control / format (other than ZWJ/ZWNJ/Prepend).
	if r <= 0x9F || r == 0x2028 || r == 0x2029 {
		return gbControl
	}
	if isPrepend(r) {
		return gbPrepend
	}
	return gbOther
}

func isPrepend(r rune) bool {
	return (r >= 0x0600 && r <= 0x0605) || r == 0x06DD || r == 0x070F ||
		r == 0x0890 || r == 0x0891 || r == 0x08E2 || r == 0x110BD || r == 0x110CD
}

// isExtPict reports whether r has the Unicode Extended_Pictographic property.
func isExtPict(r rune) bool {
	if r < 0x00A9 {
		return false
	}
	if r >= 0x1F000 && r <= 0x1FAFF {
		return true
	}
	if r >= 0x2600 && r <= 0x27BF {
		return true
	}
	switch r {
	case 0x00A9, 0x00AE, 0x203C, 0x2049, 0x2122, 0x2139,
		0x2328, 0x23CF, 0x24C2, 0x25AA, 0x25AB, 0x25B6, 0x25C0,
		0x2934, 0x2935, 0x3030, 0x303D, 0x3297, 0x3299:
		return true
	}
	if (r >= 0x2194 && r <= 0x21AA) || (r >= 0x231A && r <= 0x231B) ||
		(r >= 0x23E9 && r <= 0x23FA) || (r >= 0x25FB && r <= 0x25FE) ||
		(r >= 0x2B05 && r <= 0x2B55) {
		return true
	}
	return false
}

// canWidenWithVS16 reports whether a narrow base rune widens to 2 columns
// when followed by U+FE0F (VS16) under mode 2027.
func canWidenWithVS16(r rune) bool {
	if r == '#' || r == '*' || (r >= '0' && r <= '9') {
		return true
	}
	return isExtPict(r)
}
