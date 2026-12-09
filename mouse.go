// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"obiw.ac/aqua"
)

func (s *State) mouse_motion(time uint32, is_abs bool, dx, dy, x, y, _, _ float64, mods aqua.WmMod) {
	// Absolute motion is what we get when running nested (e.g. under the Wayland backend).
	// Under DRM (libinput), mice only report relative motion, so we have to accumulate it ourselves.

	if is_abs {
		s.cursor.x = x * float64(s.x_res)
		s.cursor.y = y * float64(s.y_res)
	} else {
		s.cursor.x = min(max(s.cursor.x+dx, 0), float64(s.x_res-1))
		s.cursor.y = min(max(s.cursor.y+dy, 0), float64(s.y_res-1))
	}

	// The software cursor is drawn as part of our UI, so moving it means we need a new frame.

	s.cursor.UpdatePos()
	s.wm.ScheduleFrame()

	// Pass mouse motion event on to underlying window.

	if internal, dx, dy, ok := s.win_at(int32(s.cursor.x), int32(s.cursor.y)); ok {
		s.wm.WinNotifyMouseMotion(internal, time, uint32(dx), uint32(dy))
	}
}

func (s *State) mouse_button(time uint32, pressed bool, button uint32, mods aqua.WmMod) {
	clicked, _, _, ok := s.win_at(int32(s.cursor.x), int32(s.cursor.y))

	// If already moving a window, let go of it.

	// if holding_win != nil {
	// 	if !pressed {
	// 		holding_win = nil
	// 	}

	// 	return
	// }

	// Clicked dans le vide.
	// Maybe we could have some kind of "pulse" animation as feedback to the user here?
	// Or a "stretchy" ripple on the wallpaper!

	if !ok {
		return
	}

	// Clicking on a window moves it to the front.

	if pressed {
		s.raise_win(clicked)
	}

	// If clicking on a window while holding the super key, start dragging it.

	// if pressed && mods&s.super_mod != 0 {
	// 	holding_win = s.wins[clicked]
	// 	return
	// }

	// Pass click through to window.

	s.wm.WinNotifyMouseButton(clicked, time, pressed, button)
}
