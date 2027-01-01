package ui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
)

func buildBenchAutoTable(rows int, cellSig *Signal[string]) (func(), *Element) {
	var scroller Element
	view := func() {
		scroller = Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Scroll)).Children(func() {
			AutoTable().Style(style.Width(style.Fill), style.MinWidth(720)).Children(func() {
				Column().Style(style.Position(style.Sticky), style.Top(0), style.ZIndex(10), style.BorderWidth(0, 0, 1, 0)).Children(func() {
					AutoTableRow().Children(func() {
						Text("Time").Style(style.Padding(8, 16), style.NoWrap(true))
						Text("Source").Style(style.Padding(8, 16), style.NoWrap(true))
						Text("Tool").Style(style.Padding(8, 16), style.NoWrap(true))
						Text("Asset").Style(style.Padding(8, 16), style.NoWrap(true))
						Text("Command").Style(style.Padding(8, 16))
						Text("Decision").Style(style.Padding(8, 16), style.NoWrap(true))
						Text("OK").Style(style.Padding(8), style.Width(40))
					})
				})
				Column().Children(func() {
					for i := range rows {
						idx := i
						AutoTableRow().Style(style.BorderWidth(0, 0, 1, 0)).Children(func() {
							Text(fmt.Sprintf("01/02 %02d:%02d:00", (idx/60)%24, idx%60)).Style(style.Padding(8, 16), style.NoWrap(true))
							Text("Terminal").Style(style.Padding(8, 16), style.NoWrap(true))
							Text("ssh_exec").Style(style.Padding(8, 16), style.NoWrap(true))
							Text(fmt.Sprintf("prod-node-%03d", idx%50)).Style(style.Padding(8, 16), style.MaxWidth(160), style.NoWrap(true), style.Ellipsis("…"))
							if idx == rows/2 && cellSig != nil {
								Text(cellSig).Style(style.Padding(8, 16), style.Width(style.Fill), style.MaxWidth(0), style.NoWrap(true), style.Ellipsis("…"))
							} else {
								Text("systemctl status nginx && journalctl -u nginx -n 20").Style(style.Padding(8, 16), style.Width(style.Fill), style.MaxWidth(0), style.NoWrap(true), style.Ellipsis("…"))
							}
							Text("allow").Style(style.Padding(8, 16), style.NoWrap(true))
							Text("ok").Style(style.Padding(8))
						})
					}
				})
			})
		})
	}
	return view, &scroller
}

func BenchmarkAutoTableFirstLayout(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		view, _ := buildBenchAutoTable(1000, nil)
		_ = NewTester(view, 1280, 720)
	}
}

func BenchmarkAutoTableOneCellChange(b *testing.B) {
	sig := NewSignal("systemctl status nginx")
	view, _ := buildBenchAutoTable(1000, sig)
	tt := NewTester(view, 1280, 720)
	b.ReportAllocs()
	b.ResetTimer()
	i := 0
	for b.Loop() {
		if i&1 == 0 {
			sig.Set("SHOW PROCESSLIST")
		} else {
			sig.Set("df -h /var/log")
		}
		tt.Frame()
		i++
	}
}

func BenchmarkAutoTableScroll(b *testing.B) {
	view, scroller := buildBenchAutoTable(1000, nil)
	tt := NewTester(view, 1280, 720)
	b.ReportAllocs()
	b.ResetTimer()
	var y float32
	for b.Loop() {
		y += 40
		if y > 20000 {
			y = 0
		}
		scroller.ScrollTo(0, y)
		tt.Frame()
	}
}
