package vt

import (
	"regexp"
	"slices"
	"unicode"
	"unicode/utf8"
)

// SearchOptions configures how Search matches text.
type SearchOptions struct {
	CaseSensitive bool
	WholeWord     bool
	Regex         bool
}

// SearchStatus is how far a search went.
type SearchStatus int32

const (
	// SearchRunning: Tick makes progress.
	SearchRunning SearchStatus = iota
	// SearchFeedRequired: Feed must read the terminal first.
	SearchFeedRequired
	// SearchComplete: the search caught up with the terminal as of the last Feed.
	SearchComplete
)

// Search searches a terminal, its scrollback included, for text: matches
// follow the screen as it changes, and the screens as programs switch them.
// Matching is exact except for ASCII letters, whose case it ignores.
type Search struct {
	t        *Terminal
	needle   []rune // lowercased needle runes (or exact when opts.CaseSensitive)
	rawText  string
	opts     SearchOptions
	re       *regexp.Regexp
	status   SearchStatus
	matches  []Selection // newest-first (index 0 = bottom-most / newest)
	selected int         // -1 if none selected

	// Incremental scan state.
	lastGen    uint64
	lastScreen uint8
	scanRow    int // next row to scan (scanning bottom-to-top)
	pending    []Selection
}

// NewSearch makes a search of t, which looks for nothing until SetText.
func NewSearch(t *Terminal) (*Search, error) {
	return &Search{
		t:        t,
		status:   SearchComplete,
		selected: -1,
	}, nil
}

// Free frees the search.
func (s *Search) Free() {
	*s = Search{selected: -1, status: SearchComplete}
}

// SetText searches for text from scratch, or keeps the matches when it is
// the text searched already; "" searches for nothing.
func (s *Search) SetText(text string) {
	s.SetQuery(text, SearchOptions{})
}

// SetQuery searches for text with opts from scratch, or keeps the matches
// when both text and opts are unchanged; "" searches for nothing.
func (s *Search) SetQuery(text string, opts SearchOptions) {
	if text == s.rawText && opts == s.opts {
		return
	}
	s.rawText = text
	s.opts = opts
	s.re = nil
	s.matches = s.matches[:0]
	s.pending = s.pending[:0]
	s.selected = -1
	if text == "" {
		s.needle = nil
		s.status = SearchComplete
		return
	}
	if opts.Regex {
		pat := text
		if !opts.CaseSensitive {
			pat = "(?i)" + pat
		}
		if opts.WholeWord {
			pat = `\b(?:` + pat + `)\b`
		}
		re, err := regexp.Compile(pat)
		if err != nil {
			s.needle = nil
			s.status = SearchComplete
			return
		}
		s.re = re
		s.needle = []rune(text)
	} else {
		s.needle = s.needle[:0]
		for _, r := range text {
			if opts.CaseSensitive {
				s.needle = append(s.needle, r)
			} else {
				s.needle = append(s.needle, asciiLower(r))
			}
		}
	}
	s.lastGen = 0
	s.status = SearchFeedRequired
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func asciiLower(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + ('a' - 'A')
	}
	return r
}

// Feed reads what changed of the terminal.
func (s *Search) Feed() {
	if s.t == nil || len(s.needle) == 0 {
		s.status = SearchComplete
		return
	}
	sc := s.t.active
	if s.lastGen == s.t.renderGen && s.lastScreen == sc.rows.screenID && s.status == SearchComplete {
		return
	}
	s.lastGen = s.t.renderGen
	s.lastScreen = sc.rows.screenID
	s.scanRow = sc.rows.len() - 1
	s.pending = s.pending[:0]
	if s.scanRow < 0 {
		s.matches = s.matches[:0]
		s.selected = -1
		s.status = SearchComplete
		return
	}
	s.status = SearchRunning
}

// Tick makes a bounded amount of progress.
func (s *Search) Tick() SearchStatus {
	if s.t == nil || len(s.needle) == 0 {
		s.status = SearchComplete
		return SearchComplete
	}
	sc := s.t.active
	if s.lastGen != s.t.renderGen || s.lastScreen != sc.rows.screenID {
		s.status = SearchFeedRequired
		return SearchFeedRequired
	}
	if s.status != SearchRunning {
		return s.status
	}

	const batchLines = 256
	processed := 0
	var lineRunes []rune
	var lineRefs []GridRef

	for s.scanRow >= 0 && processed < batchLines {
		// Find logical line ending at s.scanRow.
		endRow := s.scanRow
		startRow := endRow
		for startRow > 0 && sc.rows.at(startRow-1).wrap {
			startRow--
		}
		s.scanRow = startRow - 1
		processed++

		// Extract runes and their GridRefs for logical line [startRow..endRow].
		lineRunes = lineRunes[:0]
		lineRefs = lineRefs[:0]
		for y := startRow; y <= endRow; y++ {
			r := sc.rows.at(y)
			for x := range sc.cols {
				c := r.cells[x]
				w := c.wide()
				if w == SpacerTail || w == SpacerHead {
					continue
				}
				ref := GridRef{row: r, id: r.id, x: uint16(x), screenID: sc.rows.screenID}
				if c.tag() == cellTagGrapheme {
					if gs := r.graphemes[uint16(x)]; len(gs) > 0 {
						for _, ru := range gs {
							if !s.opts.CaseSensitive && !s.opts.Regex {
								ru = asciiLower(ru)
							}
							lineRunes = append(lineRunes, ru)
							lineRefs = append(lineRefs, ref)
						}
						continue
					}
				}
				cp := rune(0)
				if c.tag() <= cellTagGrapheme {
					cp = c.codepoint()
				}
				if cp == 0 {
					cp = ' '
				}
				if !s.opts.CaseSensitive && !s.opts.Regex {
					cp = asciiLower(cp)
				}
				lineRunes = append(lineRunes, cp)
				lineRefs = append(lineRefs, ref)
			}
		}

		// Find all non-overlapping matches in this line, then append rightmost-first
		// so s.pending stays in newest-first order.
		var lineMatches []Selection
		if s.re != nil {
			lineStr := string(lineRunes)
			// Build byte-offset -> rune-index map only if needed.
			locs := s.re.FindAllStringIndex(lineStr, -1)
			if len(locs) > 0 {
				runeIdx := 0
				byteOff := 0
				for _, loc := range locs {
					if loc[0] == loc[1] {
						continue
					}
					for byteOff < loc[0] {
						_, sz := utf8.DecodeRuneInString(lineStr[byteOff:])
						byteOff += sz
						runeIdx++
					}
					startPos := runeIdx
					endIdx := runeIdx
					endOff := byteOff
					for endOff < loc[1] {
						_, sz := utf8.DecodeRuneInString(lineStr[endOff:])
						endOff += sz
						endIdx++
					}
					if startPos < endIdx && endIdx <= len(lineRefs) {
						startRef := lineRefs[startPos]
						endRef := lineRefs[endIdx-1]
						if int(endRef.x)+1 < sc.cols && endRef.row.cells[endRef.x].wide() == WideChar {
							endRef.x++
						}
						lineMatches = append(lineMatches, Selection{start: startRef, end: endRef})
					}
				}
			}
		} else {
			nLen := len(s.needle)
			if len(lineRunes) < nLen {
				continue
			}
			for pos := 0; pos <= len(lineRunes)-nLen; {
				if slices.Equal(lineRunes[pos:pos+nLen], s.needle) {
					if s.opts.WholeWord {
						if pos > 0 && isWordRune(lineRunes[pos-1]) {
							pos++
							continue
						}
						if pos+nLen < len(lineRunes) && isWordRune(lineRunes[pos+nLen]) {
							pos++
							continue
						}
					}
					startRef := lineRefs[pos]
					endRef := lineRefs[pos+nLen-1]
					// Include SpacerTail if match ends on a wide character.
					if int(endRef.x)+1 < sc.cols && endRef.row.cells[endRef.x].wide() == WideChar {
						endRef.x++
					}
					lineMatches = append(lineMatches, Selection{start: startRef, end: endRef})
					pos += nLen
				} else {
					pos++
				}
			}
		}
		for i := len(lineMatches) - 1; i >= 0; i-- {
			s.pending = append(s.pending, lineMatches[i])
		}
	}

	if s.scanRow < 0 {
		// Preserve previously selected match if still present.
		var prevSel Selection
		hadSel := s.selected >= 0 && s.selected < len(s.matches)
		if hadSel {
			prevSel = s.matches[s.selected]
		}
		s.matches = append(s.matches[:0], s.pending...)
		s.pending = s.pending[:0]
		if hadSel {
			idx := -1
			for i, m := range s.matches {
				if m == prevSel {
					idx = i
					break
				}
			}
			if idx >= 0 {
				s.selected = idx
			} else if len(s.matches) == 0 {
				s.selected = -1
			} else if s.selected >= len(s.matches) {
				s.selected = len(s.matches) - 1
			}
		} else {
			s.selected = -1
		}
		s.status = SearchComplete
		return SearchComplete
	}
	return SearchRunning
}

// Status returns how far the search went.
func (s *Search) Status() SearchStatus { return s.status }

// Total returns how many matches the search found so far.
func (s *Search) Total() int {
	if s.status == SearchRunning && len(s.matches) == 0 {
		return len(s.pending)
	}
	return len(s.matches)
}

// Selected returns the index of the selected match, 0 the newest, and
// reports whether one is selected.
func (s *Search) Selected() (int, bool) {
	if s.selected < 0 || s.selected >= len(s.matches) {
		return 0, false
	}
	return s.selected, true
}

// SelectedMatch returns the selected match.
func (s *Search) SelectedMatch() (Selection, bool) {
	if s.selected < 0 || s.selected >= len(s.matches) {
		return Selection{}, false
	}
	return s.matches[s.selected], true
}

// Select selects the next match toward older output, or toward newer
// output when back, wrapping around.
func (s *Search) Select(back bool) bool {
	n := len(s.matches)
	if n == 0 {
		s.selected = -1
		return false
	}
	if s.selected < 0 {
		if back {
			s.selected = n - 1
		} else {
			s.selected = 0
		}
		return true
	}
	if back {
		s.selected--
		if s.selected < 0 {
			s.selected = n - 1
		}
	} else {
		s.selected++
		if s.selected >= n {
			s.selected = 0
		}
	}
	return true
}

// ViewportMatches returns the matches visible in the viewport, in buf's
// memory when it has room.
func (s *Search) ViewportMatches(buf []Selection) []Selection {
	buf = buf[:0]
	if s.t == nil || len(s.matches) == 0 {
		return buf
	}
	sc := s.t.active
	vpTop := sc.viewportTop()
	vpEnd := vpTop + sc.rowsN - 1
	for _, m := range s.matches {
		y0, ok0 := sc.rows.indexOf(m.start.row, m.start.id)
		y1, ok1 := sc.rows.indexOf(m.end.row, m.end.id)
		if !ok0 || !ok1 {
			continue
		}
		if y1 >= vpTop && y0 <= vpEnd {
			buf = append(buf, m)
		}
	}
	return buf
}

// Ensure utf8 import is used or remove if unneeded.
var _ = utf8.RuneSelf
