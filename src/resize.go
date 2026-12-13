// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

/*
#include <aqua/xkbcommon-keysyms.h>
*/
import "C"

import (
	"slices"

	aqua "github.com/inobulles/aqua/lib/bindings/go"
)

const MIN_WIN_SIZE = 200
const RESIZE_REACH = 40 // Behaviour undefined if RESIZE_REACH * 2 > MIN_WIN_SIZE.

type Edges uint8

const (
	EDGE_LEFT Edges = 1 << iota
	EDGE_RIGHT
	EDGE_TOP
	EDGE_BOTTOM
)

func (s *State) resize_target_at(x, y int32, mods aqua.WmMod) (aqua.WmWin, Edges) {
	if mods&s.super_mod == 0 {
		return 0, 0
	}

	for _, internal := range slices.Backward(s.win_order) {
		win := s.wins[internal]

		if !win.mapped {
			continue
		}

		l, t := win.x, win.y
		r, b := l+int32(win.width), t+int32(win.height)

		if x < l-RESIZE_REACH || x >= r+RESIZE_REACH || y < t-RESIZE_REACH || y >= b+RESIZE_REACH {
			continue
		}

		var edges Edges

		if x < l+RESIZE_REACH {
			edges |= EDGE_LEFT
		} else if x >= r-RESIZE_REACH {
			edges |= EDGE_RIGHT
		}

		if y < t+RESIZE_REACH {
			edges |= EDGE_TOP
		} else if y >= b-RESIZE_REACH {
			edges |= EDGE_BOTTOM
		}

		if edges != 0 {
			return internal, edges
		}

		// Clicked in window, which hides resize handles of those behind.

		break
	}

	return 0, 0
}

type OpResize struct {
	OpBase

	win         aqua.WmWin
	grab_button uint32

	grab_x, grab_y       int32
	cursor_dx, cursor_dy float64 // Offset from edge/corner when resize started.
	shown_x, shown_y     float64

	orig_w, orig_h uint32
	req_w, req_h   uint32
	acked          bool
	cancelled      bool

	released             bool
	release_x, release_y float64
}

func (s *State) start_resize(internal aqua.WmWin, edges Edges, button uint32) {
	win := s.wins[internal]

	s.set_win_anim(win, false)
	win.resize_edges = edges

	op := &OpResize{
		win:         internal,
		grab_button: button,
		grab_x:      int32(s.cursor.x),
		grab_y:      int32(s.cursor.y),
		orig_w:      win.width,
		orig_h:      win.height,
		req_w:       win.width,
		req_h:       win.height,
		acked:       true,
	}

	ref_x, ref_y := op.dragged_point_reference(win)
	op.cursor_dx = s.cursor.x - ref_x
	op.cursor_dy = s.cursor.y - ref_y

	s.set_op(op)
	op.place_cursor(s)

	s.wm.WinSetResizing(internal, true)
}

func (op *OpResize) dragged_point_reference(win *Win) (float64, float64) {
	x, y := float64(win.x), float64(win.y)

	if win.resize_edges&EDGE_RIGHT != 0 {
		x += float64(win.width)
	}

	if win.resize_edges&EDGE_BOTTOM != 0 {
		y += float64(win.height)
	}

	return x, y
}

func (op *OpResize) place_cursor(s *State) {
	ref_x, ref_y := op.dragged_point_reference(s.wins[op.win])

	op.shown_x = ref_x + op.cursor_dx
	op.shown_y = ref_y + op.cursor_dy

	if op.released {
		op.shown_x += s.cursor.x - op.release_x
		op.shown_y += s.cursor.y - op.release_y
	}

	s.cursor.ShowAt(op.shown_x, op.shown_y)
}

func (op *OpResize) end(s *State) {
	s.cursor.SetAnim(false)
	s.cursor.x, s.cursor.y = op.shown_x, op.shown_y

	s.set_op(&OpDefault{})
}

func (op *OpResize) request_size(s *State, w, h uint32) {
	if w == op.req_w && h == op.req_h {
		return
	}

	op.req_w, op.req_h = w, h
	op.acked = false
	s.wm.WinSetSize(op.win, w, h)
}

func (op *OpResize) settle(s *State) {
	if op.released && !op.cancelled && op.acked {
		op.end(s)
	}
}

func (op *OpResize) motion(s *State, time uint32, x, y int32) {
	op.place_cursor(s)

	if op.released && op.cancelled {
		op.end(s)
		s.op.motion(s, time, int32(s.cursor.x), int32(s.cursor.y))
		return
	}

	if op.released || op.cancelled {
		return
	}

	edges := s.wins[op.win].resize_edges
	dx, dy := x-op.grab_x, y-op.grab_y
	w, h := int32(op.orig_w), int32(op.orig_h)

	if edges&EDGE_LEFT != 0 {
		w -= dx
	} else if edges&EDGE_RIGHT != 0 {
		w += dx
	}

	if edges&EDGE_TOP != 0 {
		h -= dy
	} else if edges&EDGE_BOTTOM != 0 {
		h += dy
	}

	op.request_size(s, uint32(max(w, MIN_WIN_SIZE)), uint32(max(h, MIN_WIN_SIZE)))
}

func (op *OpResize) button(s *State, time uint32, pressed bool, button uint32, mods aqua.WmMod) {
	if op.released {
		if pressed {
			op.end(s)
			s.op.button(s, time, pressed, button, mods)
		}

		return
	}

	if pressed || button != op.grab_button {
		return
	}

	s.wm.WinSetResizing(op.win, false)

	op.released = true
	op.release_x, op.release_y = s.cursor.x, s.cursor.y

	op.settle(s)
}

func (op *OpResize) key(s *State, time uint32, pressed bool, keycode uint32, keysym uint32, mods aqua.WmMod) bool {
	if keysym != C.XKB_KEY_Escape || op.released {
		return false
	}

	if pressed && !op.cancelled {
		op.cancelled = true

		s.set_win_anim(s.wins[op.win], true)
		s.cursor.SetAnim(true) // All elements share the same spring, so the cursor stays on the animating corner.

		op.request_size(s, op.orig_w, op.orig_h)
	}

	return true
}

func (op *OpResize) win_destroyed(s *State, internal aqua.WmWin) {
	if internal == op.win {
		op.end(s)
	}
}

func (op *OpResize) win_redrawn(s *State, internal aqua.WmWin, size_acked bool) {
	if internal == op.win {
		op.acked = size_acked
		op.place_cursor(s)
		op.settle(s)
	}
}
