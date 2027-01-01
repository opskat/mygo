package vt

// applySGR applies CSI ... m parameters to the active cursor's style.
func (t *Terminal) applySGR(params []csiParam) {
	s := t.active.curStyle
	if len(params) == 0 {
		s = Style{}
		t.active.setStyle(s, &t.styles)
		return
	}

	i := 0
	for i < len(params) {
		p := params[i]
		// Skip stray subparameters that weren't consumed by a parent param.
		if p.sub {
			i++
			continue
		}
		code := 0
		if p.has {
			code = p.val
		}

		// Collect colon subparameters belonging to this parameter.
		subStart := i + 1
		subEnd := subStart
		for subEnd < len(params) && params[subEnd].sub {
			subEnd++
		}
		subs := params[subStart:subEnd]

		switch code {
		case 0:
			s = Style{}
		case 1:
			s.Bold = true
		case 2:
			s.Faint = true
		case 3:
			s.Italic = true
		case 4:
			if len(subs) > 0 {
				v := 0
				if subs[0].has {
					v = subs[0].val
				}
				if v >= UnderlineNone && v <= UnderlineDashed {
					s.Underline = v
				} else {
					s.Underline = UnderlineNone
				}
			} else {
				s.Underline = UnderlineSingle
			}
		case 5, 6:
			s.Blink = true
		case 7:
			s.Inverse = true
		case 8:
			s.Invisible = true
		case 9:
			s.Strikethrough = true
		case 21:
			s.Underline = UnderlineDouble
		case 22:
			s.Bold = false
			s.Faint = false
		case 23:
			s.Italic = false
		case 24:
			s.Underline = UnderlineNone
		case 25:
			s.Blink = false
		case 27:
			s.Inverse = false
		case 28:
			s.Invisible = false
		case 29:
			s.Strikethrough = false
		case 30, 31, 32, 33, 34, 35, 36, 37:
			s.FG = Color{Kind: 1, Index: uint8(code - 30)}
		case 38:
			if c, adv, ok := parseExtendedColor(params, i, subs); ok {
				s.FG = c
				i += adv
				continue
			}
		case 39:
			s.FG = Color{}
		case 40, 41, 42, 43, 44, 45, 46, 47:
			s.BG = Color{Kind: 1, Index: uint8(code - 40)}
		case 48:
			if c, adv, ok := parseExtendedColor(params, i, subs); ok {
				s.BG = c
				i += adv
				continue
			}
		case 49:
			s.BG = Color{}
		case 53:
			s.Overline = true
		case 55:
			s.Overline = false
		case 58:
			if c, adv, ok := parseExtendedColor(params, i, subs); ok {
				s.UnderlineColor = c
				i += adv
				continue
			}
		case 59:
			s.UnderlineColor = Color{}
		case 90, 91, 92, 93, 94, 95, 96, 97:
			s.FG = Color{Kind: 1, Index: uint8(code - 90 + 8)}
		case 100, 101, 102, 103, 104, 105, 106, 107:
			s.BG = Color{Kind: 1, Index: uint8(code - 100 + 8)}
		}
		i = subEnd
	}
	t.active.setStyle(s, &t.styles)
}

func clampByte(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// parseExtendedColor parses 38/48/58 color in either colon or semicolon syntax.
func parseExtendedColor(params []csiParam, idx int, subs []csiParam) (Color, int, bool) {
	if len(subs) > 0 {
		// Colon form: 38:5:idx or 38:2:cs:r:g:b or 38:2:r:g:b
		kind := subs[0].val
		adv := 1 + len(subs)
		switch kind {
		case 5:
			if len(subs) >= 2 {
				return Color{Kind: 1, Index: clampByte(subs[1].val)}, adv, true
			}
		case 2:
			if len(subs) >= 5 {
				// 38:2:cs:r:g:b (standard ITU T.416 with colorspace slot)
				return Color{Kind: 2, RGB: RGB{
					R: clampByte(subs[2].val),
					G: clampByte(subs[3].val),
					B: clampByte(subs[4].val),
				}}, adv, true
			}
			if len(subs) == 4 {
				// 38:2:r:g:b (without colorspace slot)
				return Color{Kind: 2, RGB: RGB{
					R: clampByte(subs[1].val),
					G: clampByte(subs[2].val),
					B: clampByte(subs[3].val),
				}}, adv, true
			}
		}
		return Color{}, adv, false
	}

	// Semicolon form: 38;5;idx or 38;2;r;g;b
	if idx+1 >= len(params) || params[idx+1].sub {
		return Color{}, 1, false
	}
	kind := params[idx+1].val
	switch kind {
	case 5:
		if idx+2 < len(params) && !params[idx+2].sub {
			return Color{Kind: 1, Index: clampByte(params[idx+2].val)}, 3, true
		}
	case 2:
		if idx+4 < len(params) && !params[idx+2].sub && !params[idx+3].sub && !params[idx+4].sub {
			return Color{Kind: 2, RGB: RGB{
				R: clampByte(params[idx+2].val),
				G: clampByte(params[idx+3].val),
				B: clampByte(params[idx+4].val),
			}}, 5, true
		}
	}
	return Color{}, 1, false
}
