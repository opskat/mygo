package vt

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"strconv"
	"strings"
)

// ImageFormat is how an image's pixels are laid out.
type ImageFormat int32

// Image formats: PNG is decoded to RGBA as an image arrives.
const (
	ImageRGB       ImageFormat = 0
	ImageRGBA      ImageFormat = 1
	ImageGrayAlpha ImageFormat = 3
	ImageGray      ImageFormat = 4
)

// Ghostty's limits on an image, as Kitty's: no side longer than
// maxImageSide pixels, and no more than maxImageBytes of pixels.
const (
	maxImageSide  = 10000
	maxImageBytes = 400 << 20
)

func imageFits(w, h int) bool {
	return w > 0 && h > 0 && w <= maxImageSide && h <= maxImageSide && 4*w*h <= maxImageBytes
}

// Image is an image of the Kitty graphics protocol.
type Image struct {
	ID            uint32
	Width, Height int
	Format        ImageFormat
	Pixels        []byte
	Generation    uint64
}

// Placement is where a program placed an image (Kitty graphics), as the
// screen shows it now.
type Placement struct {
	ImageID, ID                                uint32
	Virtual                                    bool
	Col, Row                                   int
	Visible                                    bool
	XOffset, YOffset                           int
	Width, Height                              int
	Cols, Rows                                 int
	SrcX, SrcY, SrcW, SrcH                     int
	Z                                          int32
	ParamCols, ParamRows                       int
	ParamSrcX, ParamSrcY, ParamSrcW, ParamSrcH int
}

type kittyImage struct {
	id         uint32
	width      int
	height     int
	format     ImageFormat
	pixels     []byte
	generation uint64
}

type kittyPlacement struct {
	imageID uint32
	id      uint32
	virtual bool
	anchor  GridRef // pinned row + col for non-virtual placements
	xOffset int
	yOffset int
	cols    int
	rows    int
	srcX    int
	srcY    int
	srcW    int
	srcH    int
	z       int32
}

type kittyChunkState struct {
	active  bool
	action  byte
	format  int
	comp    byte
	id      uint32
	pid     uint32
	width   int
	height  int
	cols    int
	rows    int
	xOff    int
	yOff    int
	srcX    int
	srcY    int
	srcW    int
	srcH    int
	z       int32
	quiet   int
	virtual bool
	noMove  bool
	buf     []byte
}

type kittyGfx struct {
	images     map[uint32]*kittyImage
	order      []uint32 // insertion/LRU order for eviction
	placements []kittyPlacement
	totalBytes uint64
	nextID     uint32
	nextGen    uint64
	chunk      kittyChunkState
}

func newKittyGfx() *kittyGfx {
	return &kittyGfx{
		images:  make(map[uint32]*kittyImage),
		nextID:  1,
		nextGen: 1,
	}
}

func (g *kittyGfx) clearAll() {
	clear(g.images)
	g.order = g.order[:0]
	g.placements = g.placements[:0]
	g.totalBytes = 0
	g.chunk = kittyChunkState{}
}

func (g *kittyGfx) deleteImage(id uint32) {
	if img, ok := g.images[id]; ok {
		g.totalBytes -= uint64(len(img.pixels))
		delete(g.images, id)
	}
	n := 0
	for _, oid := range g.order {
		if oid != id {
			g.order[n] = oid
			n++
		}
	}
	g.order = g.order[:n]
	np := 0
	for _, p := range g.placements {
		if p.imageID != id {
			g.placements[np] = p
			np++
		}
	}
	g.placements = g.placements[:np]
}

// SetImageLimit sets how many bytes the images of the Kitty graphics
// protocol may take, zero refusing them (and deleting those there are).
func (t *Terminal) SetImageLimit(bytes uint64) {
	t.imageLimit = bytes
	if bytes == 0 {
		if t.main.gfx != nil {
			t.main.gfx.clearAll()
		}
		if t.alt.gfx != nil {
			t.alt.gfx.clearAll()
		}
	}
}

func (t *Terminal) ensureGfx() *kittyGfx {
	if t.active.gfx == nil {
		t.active.gfx = newKittyGfx()
	}
	return t.active.gfx
}

func (t *Terminal) handleKittyGraphics(data []byte) {
	ctrlBytes, payloadBytes, _ := bytes.Cut(data, []byte{';'})
	ctrl := string(ctrlBytes)

	var (
		action  byte = 't'
		hasAct  bool
		format  = 32
		hasFmt  bool
		comp    byte
		id      uint32
		pid     uint32
		width   int
		height  int
		cols    int
		rows    int
		xOff    int
		yOff    int
		srcX    int
		srcY    int
		srcW    int
		srcH    int
		z       int32
		quiet   int
		more    int
		virtual bool
		noMove  bool
		delSpec byte = 'a'
	)

	for kv := range strings.SplitSeq(ctrl, ",") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || len(k) != 1 || len(v) == 0 {
			continue
		}
		switch k[0] {
		case 'a':
			action = v[0]
			hasAct = true
		case 'f':
			if n, err := strconv.Atoi(v); err == nil {
				format = n
				hasFmt = true
			}
		case 'o':
			comp = v[0]
		case 'i':
			if n, err := strconv.ParseUint(v, 10, 32); err == nil {
				id = uint32(n)
			}
		case 'p':
			if n, err := strconv.ParseUint(v, 10, 32); err == nil {
				pid = uint32(n)
			}
		case 's':
			width, _ = strconv.Atoi(v)
		case 'v':
			height, _ = strconv.Atoi(v)
		case 'c':
			cols, _ = strconv.Atoi(v)
		case 'r':
			rows, _ = strconv.Atoi(v)
		case 'X':
			xOff, _ = strconv.Atoi(v)
		case 'Y':
			yOff, _ = strconv.Atoi(v)
		case 'x':
			srcX, _ = strconv.Atoi(v)
		case 'y':
			srcY, _ = strconv.Atoi(v)
		case 'w':
			srcW, _ = strconv.Atoi(v)
		case 'h':
			srcH, _ = strconv.Atoi(v)
		case 'z':
			if n, err := strconv.ParseInt(v, 10, 32); err == nil {
				z = int32(n)
			}
		case 'q':
			quiet, _ = strconv.Atoi(v)
		case 'm':
			more, _ = strconv.Atoi(v)
		case 'U':
			virtual = v == "1"
		case 'C':
			noMove = v == "1"
		case 'd':
			delSpec = v[0]
		}
	}

	reply := func(imgID, plID uint32, q int, msg string) {
		isOK := msg == "OK"
		if q == 2 || (q == 1 && isOK) {
			return
		}
		var b strings.Builder
		b.WriteString("\x1b_G")
		if imgID != 0 {
			fmt.Fprintf(&b, "i=%d", imgID)
			if plID != 0 {
				fmt.Fprintf(&b, ",p=%d", plID)
			}
		}
		b.WriteByte(';')
		b.WriteString(msg)
		b.WriteString("\x1b\\")
		t.writePTY([]byte(b.String()))
	}

	if t.imageLimit == 0 {
		// When graphics are disabled (imageLimit == 0), stay silent so programs
		// time out / fall back cleanly, matching libghostty-vt.
		return
	}

	g := t.ensureGfx()

	// Continuation of a chunked transmission?
	if g.chunk.active && !hasAct {
		if len(payloadBytes) > 0 && uint64(len(g.chunk.buf)+len(payloadBytes)) <= maxAPCBytes {
			g.chunk.buf = append(g.chunk.buf, payloadBytes...)
		}
		if more == 1 {
			return
		}
		// Finalize chunked transfer.
		c := g.chunk
		g.chunk = kittyChunkState{}
		t.finishKittyTransmit(g, c, reply)
		return
	}

	switch action {
	case 'q': // Query support
		reply(id, pid, quiet, "OK")
		return

	case 'd': // Delete
		t.handleKittyDelete(g, delSpec, id, pid, z)
		t.fullDirty = true
		t.touch()
		return

	case 'p': // Put (place an already-transmitted image)
		img := g.images[id]
		if img == nil {
			reply(id, pid, quiet, "ENOENT:image not found")
			return
		}
		t.placeKittyImage(g, img, pid, virtual, noMove, cols, rows, xOff, yOff, srcX, srcY, srcW, srcH, z)
		reply(img.id, pid, quiet, "OK")
		t.fullDirty = true
		t.touch()
		return

	case 't', 'T': // Transmit (and optionally display)
		if !hasFmt {
			format = 32
		}
		c := kittyChunkState{
			active:  more == 1,
			action:  action,
			format:  format,
			comp:    comp,
			id:      id,
			pid:     pid,
			width:   width,
			height:  height,
			cols:    cols,
			rows:    rows,
			xOff:    xOff,
			yOff:    yOff,
			srcX:    srcX,
			srcY:    srcY,
			srcW:    srcW,
			srcH:    srcH,
			z:       z,
			quiet:   quiet,
			virtual: virtual,
			noMove:  noMove,
			buf:     append([]byte(nil), payloadBytes...),
		}
		if more == 1 {
			g.chunk = c
			return
		}
		t.finishKittyTransmit(g, c, reply)
	}
}

func (t *Terminal) finishKittyTransmit(g *kittyGfx, c kittyChunkState, reply func(uint32, uint32, int, string)) {
	raw, err := base64.StdEncoding.DecodeString(string(c.buf))
	if err != nil {
		raw, err = base64.RawStdEncoding.DecodeString(string(c.buf))
		if err != nil {
			reply(c.id, c.pid, c.quiet, "EINVAL:invalid base64")
			return
		}
	}
	if c.comp == 'z' {
		zr, err := zlib.NewReader(bytes.NewReader(raw))
		if err != nil {
			reply(c.id, c.pid, c.quiet, "EINVAL:invalid zlib")
			return
		}
		decompressed, err := io.ReadAll(io.LimitReader(zr, int64(min(t.imageLimit, maxImageBytes))+1))
		zr.Close()
		if err != nil || uint64(len(decompressed)) > maxImageBytes {
			reply(c.id, c.pid, c.quiet, "EINVAL:zlib decode failed")
			return
		}
		raw = decompressed
	}

	var w, h int
	var fmtOut ImageFormat
	var pixels []byte

	switch c.format {
	case 100: // PNG
		cfg, err := png.DecodeConfig(bytes.NewReader(raw))
		if err != nil || !imageFits(cfg.Width, cfg.Height) {
			reply(c.id, c.pid, c.quiet, "EINVAL:invalid PNG")
			return
		}
		img, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			reply(c.id, c.pid, c.quiet, "EINVAL:PNG decode failed")
			return
		}
		b := img.Bounds()
		w, h = b.Dx(), b.Dy()
		if !imageFits(w, h) {
			reply(c.id, c.pid, c.quiet, "EINVAL:PNG exceeds limits")
			return
		}
		dst := image.NewNRGBA(image.Rect(0, 0, w, h))
		if nrgba, ok := img.(*image.NRGBA); ok && nrgba.Stride == 4*w && b.Min == (image.Point{}) {
			copy(dst.Pix, nrgba.Pix)
		} else {
			draw.Draw(dst, dst.Rect, img, b.Min, draw.Src)
		}
		pixels = dst.Pix
		fmtOut = ImageRGBA

	case 32: // RGBA
		w, h = c.width, c.height
		if !imageFits(w, h) || len(raw) < w*h*4 {
			reply(c.id, c.pid, c.quiet, "EINVAL:invalid RGBA dimensions")
			return
		}
		pixels = raw[:w*h*4]
		fmtOut = ImageRGBA

	case 24: // RGB
		w, h = c.width, c.height
		if !imageFits(w, h) || len(raw) < w*h*3 {
			reply(c.id, c.pid, c.quiet, "EINVAL:invalid RGB dimensions")
			return
		}
		pixels = raw[:w*h*3]
		fmtOut = ImageRGB

	default:
		reply(c.id, c.pid, c.quiet, "EINVAL:unsupported format")
		return
	}

	if uint64(len(pixels)) > t.imageLimit {
		reply(c.id, c.pid, c.quiet, "ENOSPC:image exceeds limit")
		return
	}

	id := c.id
	if id == 0 {
		for {
			id = g.nextID
			g.nextID++
			if id != 0 && g.images[id] == nil {
				break
			}
		}
	}

	// Replace existing image with same ID if any.
	if old, ok := g.images[id]; ok {
		g.totalBytes -= uint64(len(old.pixels))
		delete(g.images, id)
	}
	// Evict oldest images if over limit.
	for g.totalBytes+uint64(len(pixels)) > t.imageLimit && len(g.order) > 0 {
		g.deleteImage(g.order[0])
	}

	gen := g.nextGen
	g.nextGen++
	img := &kittyImage{
		id:         id,
		width:      w,
		height:     h,
		format:     fmtOut,
		pixels:     pixels,
		generation: gen,
	}
	g.images[id] = img
	g.order = append(g.order, id)
	g.totalBytes += uint64(len(pixels))

	if c.action == 'T' {
		t.placeKittyImage(g, img, c.pid, c.virtual, c.noMove, c.cols, c.rows, c.xOff, c.yOff, c.srcX, c.srcY, c.srcW, c.srcH, c.z)
		t.fullDirty = true
		t.touch()
	}
	reply(id, c.pid, c.quiet, "OK")
}

func (t *Terminal) placeKittyImage(g *kittyGfx, img *kittyImage, pid uint32, virtual, noMove bool, cols, rows, xOff, yOff, srcX, srcY, srcW, srcH int, z int32) {
	s := t.active
	r := s.activeRow(s.cursor.y)
	anchor := GridRef{row: r, id: r.id, x: uint16(s.cursor.x), screenID: s.rows.screenID}

	// Replace existing placement with same (imageID, id) when pid != 0.
	if pid != 0 {
		for i := range g.placements {
			if g.placements[i].imageID == img.id && g.placements[i].id == pid {
				g.placements[i] = kittyPlacement{
					imageID: img.id, id: pid, virtual: virtual, anchor: anchor,
					xOffset: xOff, yOffset: yOff, cols: cols, rows: rows,
					srcX: srcX, srcY: srcY, srcW: srcW, srcH: srcH, z: z,
				}
				return
			}
		}
	}

	p := kittyPlacement{
		imageID: img.id, id: pid, virtual: virtual, anchor: anchor,
		xOffset: xOff, yOffset: yOff, cols: cols, rows: rows,
		srcX: srcX, srcY: srcY, srcW: srcW, srcH: srcH, z: z,
	}
	g.placements = append(g.placements, p)

	if !virtual && !noMove {
		_, _, gridCols, gridRows := t.placementMetrics(p, img)
		// Advance cursor past placement (matching Kitty graphics spec).
		for range max(0, gridRows-1) {
			s.linefeed(t, false)
		}
		s.cursor.x = min(s.cursor.x+gridCols, s.cols-1)
	}
}

func (t *Terminal) handleKittyDelete(g *kittyGfx, spec byte, id, pid uint32, z int32) {
	freeUnused := spec >= 'A' && spec <= 'Z'
	lower := spec
	if freeUnused {
		lower += 'a' - 'A'
	}
	keep := g.placements[:0]
	for _, p := range g.placements {
		del := false
		switch lower {
		case 'a':
			del = true
		case 'i':
			if p.imageID == id && (pid == 0 || p.id == pid) {
				del = true
			}
		case 'z':
			if p.z == z {
				del = true
			}
		case 'c':
			if !p.virtual {
				if sy, ok := t.active.rows.indexOf(p.anchor.row, p.anchor.id); ok {
					curY := t.active.activeTop() + t.active.cursor.y
					if curY == sy && t.active.cursor.x == int(p.anchor.x) {
						del = true
					}
				}
			}
		}
		if !del {
			keep = append(keep, p)
		}
	}
	g.placements = keep

	if freeUnused {
		if lower == 'a' {
			g.clearAll()
			return
		}
		if lower == 'i' && id != 0 {
			used := false
			for _, p := range g.placements {
				if p.imageID == id {
					used = true
					break
				}
			}
			if !used {
				g.deleteImage(id)
			}
		}
	}
}

func (t *Terminal) placementMetrics(p kittyPlacement, img *kittyImage) (pxW, pxH, gridCols, gridRows int) {
	cw := max(t.cellWidth, 1)
	ch := max(t.cellHeight, 1)
	sw := p.srcW
	if sw <= 0 || p.srcX+sw > img.width {
		sw = max(0, img.width-p.srcX)
	}
	sh := p.srcH
	if sh <= 0 || p.srcY+sh > img.height {
		sh = max(0, img.height-p.srcY)
	}
	switch {
	case p.cols > 0 && p.rows > 0:
		gridCols, gridRows = p.cols, p.rows
		pxW, pxH = gridCols*cw, gridRows*ch
	case p.cols > 0:
		gridCols = p.cols
		pxW = gridCols * cw
		if sw > 0 {
			pxH = max(1, (sh*pxW+sw/2)/sw)
		} else {
			pxH = ch
		}
		gridRows = (pxH + p.yOffset + ch - 1) / ch
	case p.rows > 0:
		gridRows = p.rows
		pxH = gridRows * ch
		if sh > 0 {
			pxW = max(1, (sw*pxH+sh/2)/sh)
		} else {
			pxW = cw
		}
		gridCols = (pxW + p.xOffset + cw - 1) / cw
	default:
		pxW, pxH = sw, sh
		gridCols = (pxW + p.xOffset + cw - 1) / cw
		gridRows = (pxH + p.yOffset + ch - 1) / ch
	}
	return pxW, pxH, gridCols, gridRows
}

// Placements calls fn with each placement of the screen that shows.
func (t *Terminal) Placements(fn func(Placement)) {
	g := t.active.gfx
	if g == nil || len(g.placements) == 0 {
		return
	}
	s := t.active
	vpTop := s.viewportTop()
	for _, p := range g.placements {
		img := g.images[p.imageID]
		if img == nil {
			continue
		}
		out := Placement{
			ImageID:   p.imageID,
			ID:        p.id,
			Virtual:   p.virtual,
			XOffset:   p.xOffset,
			YOffset:   p.yOffset,
			Z:         p.z,
			ParamCols: p.cols,
			ParamRows: p.rows,
			ParamSrcX: p.srcX,
			ParamSrcY: p.srcY,
			ParamSrcW: p.srcW,
			ParamSrcH: p.srcH,
		}
		out.SrcX = min(p.srcX, img.width)
		out.SrcY = min(p.srcY, img.height)
		if p.srcW > 0 {
			out.SrcW = min(p.srcW, img.width-out.SrcX)
		} else {
			out.SrcW = img.width - out.SrcX
		}
		if p.srcH > 0 {
			out.SrcH = min(p.srcH, img.height-out.SrcY)
		} else {
			out.SrcH = img.height - out.SrcY
		}
		out.Width, out.Height, out.Cols, out.Rows = t.placementMetrics(p, img)
		if !p.virtual {
			if sy, ok := s.rows.indexOf(p.anchor.row, p.anchor.id); ok {
				row := sy - vpTop
				out.Col = int(p.anchor.x)
				out.Row = row
				out.Visible = row+out.Rows > 0 && row < s.rowsN && out.Col < s.cols
			}
		}
		fn(out)
	}
}

// ImageGeneration returns the generation of an image, 0 when there is no
// such image or its pixels have yet to arrive.
func (t *Terminal) ImageGeneration(id uint32) uint64 {
	g := t.active.gfx
	if g == nil {
		return 0
	}
	if img := g.images[id]; img != nil && len(img.pixels) > 0 {
		return img.generation
	}
	return 0
}

// Image returns an image, its pixels copied; false when there is no such
// image or its pixels have yet to arrive.
func (t *Terminal) Image(id uint32) (Image, bool) {
	g := t.active.gfx
	if g == nil {
		return Image{}, false
	}
	img := g.images[id]
	if img == nil || len(img.pixels) == 0 {
		return Image{}, false
	}
	px := make([]byte, len(img.pixels))
	copy(px, img.pixels)
	return Image{
		ID:         img.id,
		Width:      img.width,
		Height:     img.height,
		Format:     img.format,
		Pixels:     px,
		Generation: img.generation,
	}, true
}
