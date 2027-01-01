package terminal

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/plugins/terminal/internal/vt"
)

func TestViewportHTTPURLSpans(t *testing.T) {
	for _, tc := range []struct {
		name, out  string
		cols, rows int
		want       []LinkSpan
	}{
		{"wide text before", "中文 https://a.example/x 尾", 40, 4, []LinkSpan{{Row: 0, Col0: 5, Col1: 24}}},
		{"punctuation after", "(see HTTP://a.example/x).", 40, 4, []LinkSpan{{Row: 0, Col0: 5, Col1: 23}}},
		{"no host", "https:// and http://", 40, 4, nil},
		{"ends in a wide cell", "https://a/中", 40, 4, []LinkSpan{{Row: 0, Col0: 0, Col1: 12}}},
		{"two on a row", "http://a http://b", 40, 4, []LinkSpan{{Row: 0, Col0: 0, Col1: 8}, {Row: 0, Col0: 9, Col1: 17}}},
		{"soft wrap", "ab https://a.example/long x", 12, 4, []LinkSpan{{Row: 0, Col0: 3, Col1: 12}, {Row: 1, Col0: 0, Col1: 12}, {Row: 2, Col0: 0, Col1: 1}}},
		{"starts above the viewport", "https://a.example/long\r\nz", 12, 2, []LinkSpan{{Row: 0, Col0: 0, Col1: 10}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term, err := vt.NewTerminal(tc.cols, tc.rows, vt.Effects{})
			if err != nil {
				t.Fatal(err)
			}
			term.Write([]byte(tc.out))
			if got := viewportHTTPURLSpans(term, tc.cols, tc.rows); !slices.Equal(got, tc.want) {
				t.Errorf("spans = %v, want %v", got, tc.want)
			}
		})
	}
}
