package richtext

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAttachmentDescent(t *testing.T) {
	renderWithDescent := func(descent float32) (drawn ui.Rect, contentH float32) {
		chip := &Attachment{
			Name:    "@web-01",
			Width:   60,
			Height:  20,
			Descent: descent,
			Draw: func(_ *ui.Painter, r ui.Rect) {
				drawn = r
			},
		}
		doc := NewDocument(TextOf(Paragraph{Runs: []Run{
			{Text: "hi "},
			{Text: string(ObjectReplacement), Attributes: Attributes{Attachment: chip}},
			{Text: " end"},
		}}))
		tt := ui.NewTester(func() {
			EditorBase(doc, EditorOptions{FontSize: 14, LineHeight: 20.0 / 14.0})
		}, 300, 120)
		defer tt.Close()
		tt.Frame()
		h, _ := doc.ContentHeight()
		return drawn, h
	}

	r0, h0 := renderWithDescent(0)
	r4, h4 := renderWithDescent(4)
	if r0.H != 20 || r4.H != 20 {
		t.Fatalf("attachment height changed: r0=%+v r4=%+v", r0, r4)
	}
	if h4 >= h0 {
		t.Fatalf("positive Descent should lower line height: h0=%v h4=%v", h0, h4)
	}
	if r4.Y <= r0.Y {
		t.Fatalf("positive Descent should paint lower: r0.Y=%v r4.Y=%v", r0.Y, r4.Y)
	}
}
