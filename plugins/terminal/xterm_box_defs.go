// Code generated from @xterm/addon-webgl CustomGlyphs.ts boxDrawingDefinitions; DO NOT EDIT.
//
// Copyright (c) 2018, The xterm.js authors (MIT License); the notice in full is
// in xterm_box.go.

package terminal

type xtermPathCmd struct {
	op  byte
	pts [3][6]float32 // each point: {ax,bxx,byx, ay,bxy,byy} for a + bx*xp + by*yp
}
type xtermStroke struct {
	weight float32
	cmds   []xtermPathCmd
}

var xtermBoxStrokes = map[rune][]xtermStroke{
	0x2500: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2501: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2502: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2503: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x250C: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x250F: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2510: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2513: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2514: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2517: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2518: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x251B: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x251C: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2523: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2524: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x252B: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x252C: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2533: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2534: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
	},
	0x253B: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
	},
	0x253C: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x254B: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2574: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2578: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2575: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
	},
	0x2579: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
	},
	0x2576: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x257A: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2577: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x257B: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2550: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
		}},
	},
	0x2551: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
		}},
	},
	0x2552: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
		}},
	},
	0x2553: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
		}},
	},
	0x2554: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
		}},
	},
	0x2555: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 1}}},
		}},
	},
	0x2556: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
		}},
	},
	0x2557: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
		}},
	},
	0x2558: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
		}},
	},
	0x2559: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
		}},
	},
	0x255A: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
		}},
	},
	0x255B: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, -1}}},
		}},
	},
	0x255C: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
		}},
	},
	0x255D: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
		}},
	},
	0x255E: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
		}},
	},
	0x255F: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2560: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
		}},
	},
	0x2561: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, -1}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 1}}},
		}},
	},
	0x2562: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
		}},
	},
	0x2563: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
		}},
	},
	0x2564: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2565: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
		}},
	},
	0x2566: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
		}},
	},
	0x2567: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, -1}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
		}},
	},
	0x2568: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
		}},
	},
	0x2569: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
		}},
	},
	0x256A: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
		}},
	},
	0x256B: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
		}},
	},
	0x256C: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, 1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, -1, 0, 0, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0.5, 0, -1}}},
			{op: 'L', pts: [3][6]float32{{0.5, 1, 0, 0, 0, 0}}},
		}},
	},
	0x2571: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2572: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2573: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{1, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 1, 0, 0}}},
		}},
	},
	0x257C: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x257D: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x257E: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x257F: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
	},
	0x250D: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x250E: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2511: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2512: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2515: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2516: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
	},
	0x2519: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x251A: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
	},
	0x251D: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x251E: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
	},
	0x251F: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2520: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2521: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2522: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2525: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2526: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
	},
	0x2527: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2528: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2529: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x252A: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x252D: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x252E: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x252F: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2530: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2531: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2532: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2535: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2536: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2537: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2538: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
	},
	0x2539: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x253A: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x253D: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x253E: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x253F: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2540: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
	},
	0x2541: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2542: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2543: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2544: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2545: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2546: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2547: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2548: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
		}},
	},
	0x2549: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x254A: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0, 0, 0, 0.5, 0, 0}}},
		}},
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x254C: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.1, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.4, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.6, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.9, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x254D: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.1, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.4, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.6, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.9, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2504: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.0667, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.2667, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.4, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.6, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.7333, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.9333, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2505: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.0667, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.2667, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.4, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.6, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.7333, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.9333, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2508: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.05, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.2, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.3, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.45, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.55, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.7, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.8, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.95, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2509: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.05, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.2, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.3, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.45, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.55, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.7, 0, 0, 0.5, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.8, 0, 0, 0.5, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.95, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x254E: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.4, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.6, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.9, 0, 0}}},
		}},
	},
	0x254F: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.4, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.6, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.9, 0, 0}}},
		}},
	},
	0x2506: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.0667, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.2667, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.4, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.6, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.7333, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.9333, 0, 0}}},
		}},
	},
	0x2507: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.0667, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.2667, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.4, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.6, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.7333, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.9333, 0, 0}}},
		}},
	},
	0x250A: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.05, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.2, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.3, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.45, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.55, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.7, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.95, 0, 0}}},
		}},
	},
	0x250B: {
		{weight: 3, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.05, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.2, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.3, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.45, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.55, 0, 0}}},
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0.7, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.95, 0, 0}}},
		}},
	},
	0x256D: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 3.3333333}}},
			{op: 'C', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 3.3333333}, {0.5, 0, 0, 0.5, 0, 0}, {1, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x256E: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 1, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 3.3333333}}},
			{op: 'C', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, 3.3333333}, {0.5, 0, 0, 0.5, 0, 0}, {0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x256F: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, -3.3333333}}},
			{op: 'C', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, -3.3333333}, {0.5, 0, 0, 0.5, 0, 0}, {0, 0, 0, 0.5, 0, 0}}},
		}},
	},
	0x2570: {
		{weight: 1, cmds: []xtermPathCmd{
			{op: 'M', pts: [3][6]float32{{0.5, 0, 0, 0, 0, 0}}},
			{op: 'L', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, -3.3333333}}},
			{op: 'C', pts: [3][6]float32{{0.5, 0, 0, 0.5, 0, -3.3333333}, {0.5, 0, 0, 0.5, 0, 0}, {1, 0, 0, 0.5, 0, 0}}},
		}},
	},
}
