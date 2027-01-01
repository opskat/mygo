# terminal

A terminal for [MyGo](https://github.com/egoist/mygo) apps of native UI: a
view that runs the user's shell, or any program, in a pseudo-terminal. The
terminal emulator is Go, behaves as [Ghostty](https://ghostty.org)'s, and
needs no native library.

```go
import (
	"github.com/egoist/mygo/plugins/terminal"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

term, err := terminal.New(terminal.Options{})
// ...
mygo.NewWindow(mygo.WindowOptions{Title: "Terminal", Content: ui.View(func() {
	terminal.View(term).Style(s.Width(s.Fill), s.Height(s.Fill)).Focus()
})})
```

## Links an app supplies

`Options.LinkAt` asks an app for links the built-in detection misses,
including a path a program hard-wrapped onto an indented row, which is not
a soft wrap. It is asked first, on hover and on Command+click, and returns a
`Link` whose `Text` is what opens, `Path` whether it is a file path, and
`Spans` the cells of each row to underline. Returning `ok=false` falls back
to the built-in detection: hyperlinks, URLs and printed paths.

```go
term, err := terminal.New(terminal.Options{
	LinkAt: func(screen terminal.LinkScreen, col, row int) (terminal.Link, bool) {
		first, firstCols := screen.RowText(0)
		second, secondCols := screen.RowText(1)
		first = strings.TrimRight(first, " ")
		second = strings.TrimRight(second, " ")
		if first == "" || second == "" || row > 1 {
			return terminal.Link{}, false
		}
		path := first + strings.TrimSpace(second)
		if !strings.HasPrefix(path, "/home/user/project/docs/") {
			return terminal.Link{}, false
		}
		indent := len(second) - len(strings.TrimLeft(second, " "))
		n1, n2 := len([]rune(first)), len([]rune(second))
		spans := []terminal.LinkSpan{
			{Row: 0, Col0: firstCols[0], Col1: firstCols[n1-1] + 1},
			{Row: 1, Col0: secondCols[indent], Col1: secondCols[n2-1] + 1},
		}
		inside := false
		for _, s := range spans {
			inside = inside || s.Row == row && col >= s.Col0 && col < s.Col1
		}
		if !inside {
			return terminal.Link{}, false
		}
		return terminal.Link{Text: path, Path: true, Spans: spans}, true
	},
})
```

`LinkScreen` reads the viewport size, each row's text with its runes' cell
columns (`RowText`) and whether a row soft-wraps (`Wraps`). It is valid only
during the call: the callback runs on the main thread with the terminal's
lock held, so it reads through `LinkScreen` rather than the terminal's
locking methods and does not keep the screen after returning.

See [the documentation](../../docs/plugins/terminal.md), and
`examples/terminal` for an app.

On Android and iOS, there is no local PTY: pass `Options.Conn` to attach the
terminal to a remote stream (such as SSH or a remote PTY).

`go generate` here writes `ghostty_themes.go`, the themes that Ghostty
ships.

## Comparing with Ghostty

With the tag `ghostty_oracle`, the tests of `internal/vt` feed the same
streams to the emulator and to libghostty-vt, which they download once into
the user's cache, and compare the screens; no app contains that library:

```sh
go test -tags ghostty_oracle ./plugins/terminal/internal/vt
ORACLE_SEED=7 ORACLE_CASES=200000 go test -tags ghostty_oracle -run Random ./plugins/terminal/internal/vt
```

`go run ./internal/libbuild` builds the library with Zig, from the commit of
Ghostty it names with the crash fixes in its `patches/`, into `build/`, and
writes `internal/ghostty/manifest.json`, which names the files to publish.
