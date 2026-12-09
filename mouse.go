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

	s.cursor.UpdatePos()
	println(dx, dy, x, y, is_abs)

	if internal, dx, dy, ok := s.win_at(int32(s.cursor.x), int32(s.cursor.y)); ok {
		s.wm.WinNotifyMouseMotion(internal, time, uint32(dx), uint32(dy))
	}
}

// TODO Move mouse button event handler here.
