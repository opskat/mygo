package ui

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/style"
)

func TestTextRenderingDefaultUnchanged(t *testing.T) {
	if (Theme{}).TextRendering != SystemText {
		t.Fatalf("zero Theme.TextRendering = %v, want SystemText", (Theme{}).TextRendering)
	}
	if LightTheme().TextRendering != SystemText || DarkTheme().TextRendering != SystemText {
		t.Fatalf("default themes should use SystemText")
	}
	render := func(th *Theme) []byte {
		tt := NewTester(func() {
			if th != nil {
				Current().SetTheme(th)
			}
			Column().Style(style.Padding(8)).Children(func() {
				Text("Hello, world").Style(style.FontSize(12), style.FixedLineHeight(16))
			})
		}, 160, 48)
		tt.SetScale(2)
		return tt.Image().Pix
	}
	def := render(nil)
	sys := LightTheme()
	sys.TextRendering = SystemText
	if !bytes.Equal(def, render(sys)) {
		t.Fatalf("explicit SystemText differs from default theme")
	}
}
