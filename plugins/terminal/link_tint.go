package terminal

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/egoist/mygo/plugins/terminal/internal/vt"
)

var httpURLTintPattern = regexp.MustCompile("(?i)https?://[^\\s\\p{Z}\\x{feff}<>\"'`]+")

// httpURLTrailing is the punctuation that ends a sentence around a URL
// rather than the URL.
const httpURLTrailing = "),.;!?]}"

// maxTintRows bounds the rows one soft-wrapped line is read over on each
// side of the viewport, so a line of megabytes costs a refresh no more than
// a screen does.
const maxTintRows = 64

// viewportHTTPURLSpans returns the cells of the http(s) URLs the viewport
// shows. A URL a soft wrap breaks is found whole, also where it starts above
// the viewport, and has one span on each of its rows.
func viewportHTTPURLSpans(term *vt.Terminal, cols, rows int) []LinkSpan {
	if cols <= 0 || rows <= 0 {
		return nil
	}
	first := 0
	for first > -maxTintRows {
		if _, _, wrap, ok := term.LineText(first - 1); !ok || !wrap {
			break
		}
		first--
	}
	type cell struct{ row, col0, col1 int }
	var out []LinkSpan
	var line strings.Builder
	var cells []cell // one for each byte of line
	for y := first; y < rows; {
		line.Reset()
		cells = cells[:0]
		for wrap := true; wrap && y < rows+maxTintRows; y++ {
			text, at, w, ok := term.LineText(y)
			if !ok {
				y++
				break
			}
			wrap = w
			for i, r := range text {
				end := cols
				for _, next := range at[i+1:] {
					if next > at[i] {
						end = next
						break
					}
				}
				n, _ := line.WriteRune(r)
				for range n {
					cells = append(cells, cell{y, at[i], end})
				}
			}
		}
		s := line.String()
		for _, loc := range httpURLTintPattern.FindAllStringIndex(s, -1) {
			found := strings.TrimRight(s[loc[0]:loc[1]], httpURLTrailing)
			if u, err := url.Parse(found); err != nil || u.Host == "" {
				continue
			}
			for _, c := range cells[loc[0] : loc[0]+len(found)] {
				if c.row < 0 || c.row >= rows {
					continue
				}
				if n := len(out); n > 0 && out[n-1].Row == c.row && out[n-1].Col1 >= c.col0 {
					out[n-1].Col1 = max(out[n-1].Col1, c.col1)
					continue
				}
				out = append(out, LinkSpan{Row: c.row, Col0: c.col0, Col1: c.col1})
			}
		}
	}
	return out
}
