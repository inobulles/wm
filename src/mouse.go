// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	aqua "github.com/inobulles/aqua/lib/bindings/go"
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

	if !s.cursor.hw {
		s.wm.ScheduleFrame()
	}

	s.op.motion(s, time, int32(s.cursor.x), int32(s.cursor.y))
}

func (s *State) mouse_button(time uint32, pressed bool, button uint32, mods aqua.WmMod) {
	s.op.button(s, time, pressed, button, mods)
}

func (s *State) mouse_axis(time uint32, source aqua.WmAxisSource, orientation aqua.WmAxisOrientation, direction aqua.WmAxisDirection, delta float64, delta_discrete int32, _ aqua.WmMod) {
	s.op.axis(s, time, source, orientation, direction, delta, delta_discrete)
}

func (s *State) gesture(time uint32, kind aqua.WmGestureKind, phase aqua.WmGesturePhase, fingers uint32, dx, dy, scale, rotation float64, cancelled bool, _ aqua.WmMod) {
	s.op.gesture(s, time, kind, phase, fingers, dx, dy, scale, rotation, cancelled)
}
