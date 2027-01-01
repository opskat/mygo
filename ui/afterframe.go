package ui

import "slices"

// frameHooks are the window's AfterFrame functions, in the order they
// were made.
type frameHooks struct {
	fns []*func()
	// once are NextFrame's.
	once []func()
}

// hooksOf returns the hooks of the window whose context is current.
func hooksOf(c *Context, name string) *frameHooks {
	if c == &outside {
		panic("ui." + name + " called outside a window: call it while a view is made or while the window's handlers and effects run")
	}
	e := c.e
	h, _ := e.hooks.(*frameHooks)
	if h == nil {
		h = &frameHooks{}
		e.hooks = h
		// Once a window, however many hooks come and go.
		e.afterFrame(h.run)
	}
	return h
}

// NextFrame runs fn once, after the next frame the window lays out and
// presents, which it asks for: for what follows a change once it is laid
// out, as scrolling to the end of a text that grew. It runs as AfterFrame's
// functions do, even when what called it has left by then: check
// Element.Valid of an element that may have.
func NextFrame(fn func()) {
	c := top
	h := hooksOf(c, "NextFrame")
	h.once = append(h.once, fn)
	// A frame with nothing to paint presents nothing.
	c.e.mark(c.e.root, dirtyPaint)
}

// AfterFrame runs fn after each frame the window lays out and presents,
// for as long as the component, branch or row calling it lasts: for what
// is placed by where the frame put other things, as a menu beside a caret
// an element drew itself. fn reads the layout (Element.Bounds) and sets
// signals, which the next frame shows:
//
//	at := ui.NewSignal(ui.Point{})
//	ui.AfterFrame(func() {
//		r := canvas.Bounds()
//		at.Set(ui.Point{X: r.X + caretX, Y: r.Y + caretY})
//	})
//
// It asks for no frames itself, and a signal set to the value it has
// makes none, so that a window at rest stays so. It runs with the
// window's context current and its changes batched with those of the
// window's other AfterFrame functions, as a handler does. Element.Size
// follows an element's size alone, and OnFrame runs before the frame lays
// out, for what moves by itself. For once, see NextFrame.
func AfterFrame(fn func()) {
	h := hooksOf(top, "AfterFrame")
	hook := &fn
	h.fns = append(h.fns, hook)
	OnCleanup(func() {
		if i := slices.Index(h.fns, hook); i >= 0 {
			// A new slice: run may be going through the old one.
			h.fns = slices.Concat(h.fns[:i], h.fns[i+1:])
		}
	})
}

// run runs the functions, in the batch of what the frame showed
// (afterPresent). One made by another runs from the next frame.
func (h *frameHooks) run() {
	once := h.once
	h.once = nil
	for _, fn := range once {
		fn()
	}
	for _, fn := range h.fns {
		(*fn)()
	}
}
