package text

import "strings"

// pingFangTwins are the fonts of the system font's cascade list that stand
// for the faces of PingFang UI, by what the names of those end with.
var pingFangTwins = map[string]string{
	"SC": ".AppleSimplifiedChineseFont",
	"TC": ".AppleTraditionalChineseFont",
	"HK": ".AppleHongKongChineseFont",
	"MO": ".AppleMacaoChineseFont",
}

// webFont returns the font WebKit draws text in where Core Text falls back
// to font for a system font, which is mostly font itself. From 20 points up
// Core Text takes PingFang UI's display faces, which are narrower. WebKit
// makes the fonts it falls back to from the system font's cascade list, and
// those are the text faces at any size. They have the same glyphs.
func (e *coreText) webFont(font uintptr) uintptr {
	f := e.fontOf(font)
	if f.Size < 20 {
		return font
	}
	twin, ok := e.webTwins[f]
	if !ok {
		twin = f
		if t := pingFangTextFace(font); t != 0 {
			twin = e.fontOf(t)
			ct.release(t)
		}
		e.webTwins[f] = twin
	}
	return twin.native
}

// pingFangTextFace returns the text face of a display face of PingFang UI,
// of its size and weight, owned, or 0 for other fonts.
func pingFangTextFace(font uintptr) uintptr {
	if ct.fontName == 0 {
		return 0
	}
	desc := ct.fontCopyDescriptor(font)
	defer ct.release(desc)
	name, ok := strings.CutPrefix(descriptorName(desc), ".PingFangUIDisplay")
	if !ok {
		return 0
	}
	region, _, _ := strings.Cut(name, "-")
	alias, ok := pingFangTwins[region]
	if !ok {
		return 0
	}

	// The cascade list of the system font in the weight of font.
	size := ct.fontGetSize(font)
	system := ct.uiFontForLanguage(ctFontUIFontSystem, size, 0)
	if system == 0 {
		return 0
	}
	defer func() { ct.release(system) }()
	if traits := ct.descriptorAttribute(desc, ct.traitsAttribute); traits != 0 {
		defer ct.release(traits)
		if weight := ct.dictionaryGetValue(traits, ct.weightTrait); weight != 0 {
			only := cfDictionary([]uintptr{ct.weightTrait}, []uintptr{weight})
			defer ct.release(only)
			attrs := cfDictionary([]uintptr{ct.traitsAttribute}, []uintptr{only})
			defer ct.release(attrs)
			weighted := ct.descriptorWithAttrs(attrs)
			defer ct.release(weighted)
			if f := ct.fontWithAttrs(system, size, 0, weighted); f != 0 {
				ct.release(system)
				system = f
			}
		}
	}
	languages := ct.copyLanguages()
	defer ct.release(languages)
	list := ct.fontCopyCascade(system, languages)
	if list == 0 {
		return 0
	}
	defer ct.release(list)
	for i := range ct.arrayGetCount(list) {
		if d := ct.arrayGetValueAtIndex(list, i); strings.HasPrefix(descriptorName(d), alias) {
			return ct.fontWithDescriptor(d, size, 0)
		}
	}
	return 0
}

// descriptorName returns the PostScript name in a font descriptor.
func descriptorName(desc uintptr) string {
	name := ct.descriptorAttribute(desc, ct.fontName)
	if name == 0 {
		return ""
	}
	defer ct.release(name)
	return goString(name)
}

// readvance gives glyphs, shaped in one font, the advances of another with
// the same glyphs, keeping what shaping and tracking added to them, and
// moves them by what the line was widened before them. It returns how much
// they were widened.
func (e *coreText) readvance(glyphs []Glyph, ids []uint16, from, to uintptr, before float32) float32 {
	old, now := make([]cgSize, len(ids)), make([]cgSize, len(ids))
	ct.fontGetAdvances(from, ctFontOrientationDefault, &ids[0], &old[0], len(ids))
	ct.fontGetAdvances(to, ctFontOrientationDefault, &ids[0], &now[0], len(ids))
	var widened float32
	for i := range glyphs {
		glyphs[i].X += before + widened
		d := float32(now[i].w - old[i].w)
		glyphs[i].Advance += d
		widened += d
	}
	return widened
}
