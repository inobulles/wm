// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

/*
#include <aqua/xkbcommon-keysyms.h>
*/
import "C"

import (
	aqua "github.com/inobulles/aqua/lib/bindings/go"
)

// An op is the mode the seat is currently in (hovering, dragging a window, etc.) (idea comes from Sway).
// Exactly one op is active at any time, and all input not handled by global bindings is routed to it.

type Op interface {
	motion(s *State, time uint32, x, y int32)
	button(s *State, time uint32, pressed bool, button uint32, mods aqua.WmMod)
	axis(s *State, time uint32, source aqua.WmAxisSource, orientation aqua.WmAxisOrientation, direction aqua.WmAxisDirection, delta float64, delta_discrete int32)
	gesture(s *State, time uint32, kind aqua.WmGestureKind, phase aqua.WmGesturePhase, fingers uint32, dx, dy, scale, rotation float64, cancelled bool)

	// Returns true if the key event was consumed and mustn't be passed on to the focused window.
	key(s *State, time uint32, pressed bool, keycode uint32, keysym uint32, mods aqua.WmMod) bool

	win_destroyed(s *State, internal aqua.WmWin)
	win_redrawn(s *State, internal aqua.WmWin, size_acked bool)
}

func (s *State) set_op(op Op) {
	s.op = op
}

type OpBase struct{}

func (OpBase) key(s *State, time uint32, pressed bool, keycode uint32, keysym uint32, mods aqua.WmMod) bool {
	return false
}

func (OpBase) axis(s *State, time uint32, source aqua.WmAxisSource, orientation aqua.WmAxisOrientation, direction aqua.WmAxisDirection, delta float64, delta_discrete int32) {
}

func (OpBase) gesture(s *State, time uint32, kind aqua.WmGestureKind, phase aqua.WmGesturePhase, fingers uint32, dx, dy, scale, rotation float64, cancelled bool) {
}

func (OpBase) win_destroyed(s *State, internal aqua.WmWin)                {}
func (OpBase) win_redrawn(s *State, internal aqua.WmWin, size_acked bool) {}

// Default op: just hovering over things.

type OpDefault struct {
	OpBase
}

func (op *OpDefault) motion(s *State, time uint32, x, y int32) {
	if internal, dx, dy, ok := s.win_at(x, y); ok {
		s.wm.WinNotifyMouseMotion(internal, time, uint32(dx), uint32(dy))
	}
}

func (op *OpDefault) axis(s *State, time uint32, source aqua.WmAxisSource, orientation aqua.WmAxisOrientation, direction aqua.WmAxisDirection, delta float64, delta_discrete int32) {
	if internal, _, _, ok := s.win_at(int32(s.cursor.x), int32(s.cursor.y)); ok {
		s.wm.WinNotifyMouseAxis(internal, time, source, orientation, direction, delta, delta_discrete)
	}
}

func (op *OpDefault) gesture(s *State, time uint32, kind aqua.WmGestureKind, phase aqua.WmGesturePhase, fingers uint32, dx, dy, scale, rotation float64, cancelled bool) {
	if internal, _, _, ok := s.win_at(int32(s.cursor.x), int32(s.cursor.y)); ok {
		s.wm.WinNotifyGesture(internal, time, kind, phase, fingers, dx, dy, scale, rotation, cancelled)
	}
}

func (op *OpDefault) button(s *State, time uint32, pressed bool, button uint32, mods aqua.WmMod) {
	// Don't worry, windows still get releases, as they'll be in OpWinPressed.
	// This is just for stray releases.

	if !pressed {
		return
	}

	// Check if we clicked a resize handle.

	x, y := int32(s.cursor.x), int32(s.cursor.y)

	if internal, edges := s.resize_target_at(x, y, mods); edges != 0 {
		s.raise_win(internal)
		s.start_resize(internal, edges, button)

		return
	}

	clicked, _, _, ok := s.win_at(x, y)

	if !ok {
		// Clicked dans le vide.
		// Maybe we could have some kind of "pulse" animation as feedback to the user here?
		// Or a "stretchy" ripple on the wallpaper!

		return
	}

	// Clicking on a window moves it to the front.

	s.raise_win(clicked)

	// If clicking on a window while holding the super key, start dragging it.

	if mods&s.super_mod != 0 {
		win := s.wins[clicked]

		s.set_win_anim(win, false)

		s.set_op(&OpMove{
			win:         clicked,
			grab_button: button,
			grab_x:      x - win.x,
			grab_y:      y - win.y,
			orig_x:      win.x,
			orig_y:      win.y,
		})

		return
	}

	// Otherwise, pass click through to window, which grabs the pointer until all buttons are released.

	s.wm.WinNotifyMouseButton(clicked, time, pressed, button)
	s.set_op(&OpWinPressed{win: clicked, held: 1})
}

// Window pressed op.
// While any button is held after clicking on a window, all pointer events go to that window, even if the cursor leaves it (e.g. when selecting text past its edge).

type OpWinPressed struct {
	OpBase

	win  aqua.WmWin
	held int
}

func (op *OpWinPressed) motion(s *State, time uint32, x, y int32) {
	win := s.wins[op.win]

	// TODO The WM VDEV only takes unsigned window-relative coordinates, so we can't report the cursor as being outside of the window yet.
	// Clamp to the window's bounds in the meantime.

	dx := min(max(x-win.x, 0), max(int32(win.width)-1, 0))
	dy := min(max(y-win.y, 0), max(int32(win.height)-1, 0))

	s.wm.WinNotifyMouseMotion(op.win, time, uint32(dx), uint32(dy))
}

func (op *OpWinPressed) button(s *State, time uint32, pressed bool, button uint32, mods aqua.WmMod) {
	s.wm.WinNotifyMouseButton(op.win, time, pressed, button)

	if pressed {
		op.held++
		return
	}

	op.held--

	if op.held <= 0 {
		s.set_op(&OpDefault{})
	}
}

func (op *OpWinPressed) axis(s *State, time uint32, source aqua.WmAxisSource, orientation aqua.WmAxisOrientation, direction aqua.WmAxisDirection, delta float64, delta_discrete int32) {
	s.wm.WinNotifyMouseAxis(op.win, time, source, orientation, direction, delta, delta_discrete)
}

func (op *OpWinPressed) win_destroyed(s *State, internal aqua.WmWin) {
	if internal == op.win {
		s.set_op(&OpDefault{})
	}
}

// Move op: dragging a window around.

type OpMove struct {
	OpBase

	win         aqua.WmWin
	grab_button uint32

	// Where the cursor grabbed the window, relative to its position.
	grab_x, grab_y int32

	// Where the window was before we started moving it, so we can put it back if the move is cancelled.
	orig_x, orig_y int32
	cancelled      bool
}

func (op *OpMove) motion(s *State, time uint32, x, y int32) {
	if op.cancelled {
		return
	}

	win := s.wins[op.win]

	win.x = x - op.grab_x
	win.y = y - op.grab_y

	s.map_win(win)
}

func (op *OpMove) button(s *State, time uint32, pressed bool, button uint32, mods aqua.WmMod) {
	// Only letting go of the button which started the move ends it.

	if !pressed && button == op.grab_button {
		s.set_op(&OpDefault{})
	}
}

func (op *OpMove) key(s *State, time uint32, pressed bool, keycode uint32, keysym uint32, mods aqua.WmMod) bool {
	if keysym != C.XKB_KEY_Escape {
		return false
	}

	// Escape cancels the move and puts the window back where it was.
	// We stay in this op until the button is released though, so that the window doesn't get the release.

	if pressed && !op.cancelled {
		op.cancelled = true

		win := s.wins[op.win]
		win.x, win.y = op.orig_x, op.orig_y

		s.set_win_anim(win, true)
		s.map_win(win)
	}

	return true
}

func (op *OpMove) win_destroyed(s *State, internal aqua.WmWin) {
	if internal == op.win {
		s.set_op(&OpDefault{})
	}
}
