package markdown

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProseThemeOptions(t *testing.T) {
	src := strings.Join([]string{
		"# Title with `code`",
		"",
		"Use `systemctl status nginx` now.",
		"",
		"> Backup first.",
		"",
		"- [x] Checked",
		"- [ ] Unchecked",
		"",
		"| Name | Note |",
		"| --- | --- |",
		"| **web-01** | `ok` |",
	}, "\n")

	th := &Theme{
		InlineCodeWeight: 600,
		InlineCodeQuotes: true,
		QuoteItalic:      true,
		QuoteWeight:      500,
		QuotePadding:     1.1,
		QuoteMarks:       true,
		QuoteTop:         1.6,
		QuoteBottom:      1.6,
		RuleTop:          2.8,
		RuleBottom:       2.8,
		TaskListBullet:   true,
		TableAuto:        true,
		TableFontSize:    12.0 / 14.0,
		TableLineHeight:  1.5,
		Headings: [6]HeadingStyle{
			{Size: 30.0 / 14.0, LineHeight: 1.2, Weight: 800, Top: 0, Bottom: 1.7},
		},
	}
	opts := &Options{Theme: th}
	var ve *ViewElement
	tt := ui.NewTester(func() {
		ve = View(src, opts)
	}, 400, 600)
	defer tt.Close()
	tt.Frame()

	// Generated backticks and typographic quotes appear in rendered text.
	if !tt.HasText("`systemctl status nginx`") {
		t.Fatalf("expected rendered backticks around inline code; texts=%v", tt.Texts())
	}
	if !tt.HasText("“Backup first.”") {
		t.Fatalf("expected typographic quotes around blockquote; texts=%v", tt.Texts())
	}
	if !tt.HasText("web-01") || !tt.HasText("`ok`") {
		t.Fatalf("expected inline markdown in AutoTable cells; texts=%v", tt.Texts())
	}

	// CopyText must omit theme-generated backticks and typographic quotes.
	var parts []ui.SelectedText
	for _, n := range ve.st.elems {
		if n.line != -1 || n.row == nil || len(n.row.para.generated) == 0 {
			continue
		}
		full := spansText(n.row.para.spans)
		parts = append(parts, ui.SelectedText{
			Element: n.el,
			Text:    full,
			Start:   0,
			End:     len([]rune(full)),
		})
	}
	if len(parts) == 0 {
		t.Fatal("expected paragraphs with generated glyphs")
	}
	copied := ve.st.copyText(parts)
	if strings.Contains(copied, "`") || strings.Contains(copied, "“") || strings.Contains(copied, "”") {
		t.Fatalf("copied text must not include generated glyphs: %q", copied)
	}
	if !strings.Contains(copied, "systemctl status nginx") || !strings.Contains(copied, "Backup first.") {
		t.Fatalf("copied text missing content: %q", copied)
	}
}
