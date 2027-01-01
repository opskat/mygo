package vt

import "encoding/base64"

// ClipboardAnswer is how the ClipboardRead effect answers a program's
// read of the clipboard.
type ClipboardAnswer int

const (
	// ClipboardRefused refuses the read: an empty OSC 52 reply, or silent
	// refusal for the Kitty protocol's OSC 5522. It is the zero value.
	ClipboardRefused ClipboardAnswer = iota
	// ClipboardAnswered answers the read with ClipboardReply.Contents now.
	ClipboardAnswered
	// ClipboardDeferred holds the refusal back and answers the read later
	// with Terminal.AnswerClipboard.
	ClipboardDeferred
)

// DeferredClipboardRead is a read the embedder answers after its effect
// returned (ClipboardDeferred). Pass it to Terminal.AnswerClipboard.
type DeferredClipboardRead struct {
	kitty                       bool
	prefix, terminator, refusal []byte
	mimes                       []string
	list, primary               bool
	id                          string
}

// readChunkSize is how many raw bytes of one MIME type a Kitty protocol
// DATA packet carries.
const readChunkSize = 4096

// AnswerClipboard answers a read that the ClipboardRead effect deferred
// (ClipboardDeferred). It is safe from any goroutine.
func (t *Terminal) AnswerClipboard(d *DeferredClipboardRead, allowed bool, contents map[string][]byte, available []string) {
	if d == nil || t.effects.WritePTY == nil {
		return
	}
	if !allowed {
		t.effects.WritePTY(d.refusal)
		return
	}
	if d.kitty {
		t.effects.WritePTY(d.kittyAnswer(contents, available))
		return
	}
	out := make([]byte, 0, len(d.prefix)+len(d.terminator)+16)
	out = append(out, d.prefix...)
	out = base64.StdEncoding.AppendEncode(out, contents["text/plain"])
	out = append(out, d.terminator...)
	t.effects.WritePTY(out)
}

// kittyAnswer encodes a Kitty clipboard read answer: an OK packet, the
// targets listing when asked for, the requested representations in request
// order as DATA packets, and DONE.
func (d *DeferredClipboardRead) kittyAnswer(contents map[string][]byte, available []string) []byte {
	out := make([]byte, 0, 64)
	packet := func(out []byte, status string, loc bool) []byte {
		out = append(out, "\x1b]5522;type=read:status="...)
		out = append(out, status...)
		if loc && d.primary {
			out = append(out, ":loc=primary"...)
		}
		if d.id != "" {
			out = append(out, ":id="...)
			out = append(out, d.id...)
		}
		return out
	}
	out = packet(out, "OK", true)
	out = append(out, d.terminator...)
	if d.list {
		out = packet(out, "DATA", false)
		out = append(out, ":mime="...)
		out = base64.StdEncoding.AppendEncode(out, []byte("."))
		if len(available) > 0 {
			var raw []byte
			for i, mime := range available {
				sep := 0
				if i > 0 {
					sep = 1
				}
				if len(raw)+sep+len(mime)+1 > readChunkSize {
					break
				}
				if i > 0 {
					raw = append(raw, ' ')
				}
				raw = append(raw, mime...)
			}
			raw = append(raw, '\n')
			out = append(out, ';')
			out = base64.StdEncoding.AppendEncode(out, raw)
		}
		out = append(out, d.terminator...)
	}
	for _, mime := range d.mimes {
		data := contents[mime]
		for i := 0; i < len(data); i += readChunkSize {
			n := min(len(data)-i, readChunkSize)
			out = packet(out, "DATA", false)
			out = append(out, ":mime="...)
			out = base64.StdEncoding.AppendEncode(out, []byte(mime))
			out = append(out, ';')
			out = base64.StdEncoding.AppendEncode(out, data[i:i+n])
			out = append(out, d.terminator...)
		}
	}
	out = packet(out, "DONE", false)
	out = append(out, d.terminator...)
	return out
}
