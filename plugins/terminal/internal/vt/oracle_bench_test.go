//go:build ghostty_oracle

package vt_test

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/plugins/terminal/internal/ghostty"
	"github.com/egoist/mygo/plugins/terminal/internal/vt"
)

// benchTerm is what the benchmarks use of either implementation.
type benchTerm interface {
	Write([]byte)
	Resize(cols, rows, cellWidth, cellHeight int) error
	Free()
}

func benchBoth(b *testing.B, run func(b *testing.B, open func() (benchTerm, func()))) {
	b.Run("go", func(b *testing.B) {
		run(b, func() (benchTerm, func()) {
			t, err := vt.NewTerminal(160, 50, vt.Effects{})
			if err != nil {
				b.Fatal(err)
			}
			rs, _ := vt.NewRenderState()
			return t, func() {
				_ = rs.Update(t)
				for rs.Rows(); rs.NextRow(); {
					rs.RowCells()
				}
			}
		})
	})
	b.Run("ghostty", func(b *testing.B) {
		if err := ghostty.LoadDefault(); err != nil {
			b.Fatal(err)
		}
		run(b, func() (benchTerm, func()) {
			t, err := ghostty.NewTerminal(160, 50, ghostty.Effects{})
			if err != nil {
				b.Fatal(err)
			}
			rs, _ := ghostty.NewRenderState()
			return t, func() {
				_ = rs.Update(t)
				for rs.Rows(); rs.NextRow(); {
					rs.RowCells()
				}
			}
		})
	})
}

func benchInputs() map[string][]byte {
	line := func(n int, f func(i int) string) []byte {
		var b bytes.Buffer
		for i := range n {
			b.WriteString(f(i))
		}
		return b.Bytes()
	}
	in := map[string][]byte{
		"ascii": line(8000, func(i int) string { return strings.Repeat("The quick brown fox ", 1+i%7) + "\r\n" }),
		"cjk":   line(6000, func(i int) string { return strings.Repeat("服务巡检报告", 1+i%8) + "\r\n" }),
		"color": line(8000, func(i int) string {
			return fmt.Sprintf("\x1b[32m2026-01-02\x1b[0m \x1b[1;3%dmINFO\x1b[0m \x1b[38;5;%dmrequest\x1b[0m id=%d\r\n", i%8, i%256, i)
		}),
		"region": line(8000, func(i int) string { return fmt.Sprintf("\x1b[5;40r\x1b[40;1H\nline %d", i) }),
		"repaint": line(200, func(i int) string {
			var b strings.Builder
			for y := range 50 {
				fmt.Fprintf(&b, "\x1b[%d;1H\x1b[4%dm%-159d", y+1, (i+y)%8, i*y)
			}
			return b.String()
		}),
	}
	if b, err := os.ReadFile("../../testdata/claude-code.vt"); err == nil {
		in["claude-code"] = b
	}
	return in
}

func BenchmarkOracleWrite(b *testing.B) {
	for name, data := range benchInputs() {
		b.Run(name, func(b *testing.B) {
			benchBoth(b, func(b *testing.B, open func() (benchTerm, func())) {
				t, _ := open()
				defer t.Free()
				b.SetBytes(int64(len(data)))
				b.ReportAllocs()
				for b.Loop() {
					for p := data; len(p) > 0; {
						n := min(len(p), 32<<10)
						t.Write(p[:n])
						p = p[n:]
					}
				}
			})
		})
	}
}

func BenchmarkOracleResize(b *testing.B) {
	data := bytes.Repeat(benchInputs()["ascii"], 8)
	benchBoth(b, func(b *testing.B, open func() (benchTerm, func())) {
		t, _ := open()
		defer t.Free()
		t.Write(data)
		i := 0
		for b.Loop() {
			i++
			_ = t.Resize(160-i%2*40, 50, 10, 20)
		}
	})
}

func BenchmarkOracleFrame(b *testing.B) {
	for _, name := range []string{"steady", "line"} {
		b.Run(name, func(b *testing.B) {
			benchBoth(b, func(b *testing.B, open func() (benchTerm, func())) {
				t, frame := open()
				defer t.Free()
				t.Write(benchInputs()["color"])
				frame()
				b.ReportAllocs()
				for b.Loop() {
					if name == "line" {
						t.Write([]byte("\r\nsome output"))
					}
					frame()
				}
			})
		})
	}
}
