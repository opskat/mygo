package editor

import "testing"

// With MinWrapColumns 1 a narrow editor wraps its text at the width it has,
// rather than reserving the default minimum of eight columns.
func TestNarrowEditorWrapsToAvailableWidth(t *testing.T) {
	st := &State{Buffer: NewBuffer("GET /_cluster/health")}
	st.SoftWrap = true
	st.MinWrapColumns = 1
	st.Font = Font{Size: 12}
	st.GutterNumbersWidth = 37
	st.GutterDecorations = 26
	st.GutterPadding = -1
	st.Scrollbar = ScrollbarStyle{TrackWidth: 8}
	tt := newTester(func() {
		View(st).Style(fillStyle)
	}, 110, 200)
	tt.Frame()
	if w := st.ed.view.wrapWidth; w <= 0 || w >= 110-37-26-8 {
		t.Fatalf("wrap width = %v, want the 110px editor's remaining width", w)
	}
	if rows := len(st.ed.view.line(0).rows); rows < 5 {
		t.Fatalf("wrapped into %d rows, want the narrow width's rows", rows)
	}
	checkRowsFit(t, &st.ed.view)
}
