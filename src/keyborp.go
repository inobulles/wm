// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

/*
#include <aqua/xkbcommon-keysyms.h>
*/
import "C"

import (
	"os"

	aqua "github.com/inobulles/aqua/lib/bindings/go"
)

func (s *State) get_super_mod() {
	// If we are running nested, use Alt instead of Super key.

	switch s.wm.GetBackend() {
	case aqua.WM_BACKEND_WAYLAND, aqua.WM_BACKEND_X11:
		s.super_mod = aqua.WM_MOD_ALT
	default:
		s.super_mod = aqua.WM_MOD_META
	}
}

func (s *State) key(time uint32, pressed bool, keycode uint32, keysym uint32, mods aqua.WmMod) {
	if pressed && mods&s.super_mod != 0 && s.check_bindings(keysym, mods) {
		return
	}

	if s.op.key(s, time, pressed, keycode, keysym, mods) {
		return
	}

	if internal, ok := s.focused_win(); ok {
		s.wm.WinNotifyKey(internal, time, pressed, keycode)
	}
}

func (s *State) check_bindings(keysym uint32, mods aqua.WmMod) bool {
	switch keysym {
	case C.XKB_KEY_Escape:
		exit_mods := aqua.WM_MOD_CTRL | aqua.WM_MOD_SHIFT
		if mods&exit_mods == exit_mods {
			os.Exit(0)
		}
	case C.XKB_KEY_t, C.XKB_KEY_T:
		launch("kitty")
	case C.XKB_KEY_b, C.XKB_KEY_B:
		launch("firefox")
	case C.XKB_KEY_q, C.XKB_KEY_Q:
		if internal, ok := s.focused_win(); ok {
			s.wm.WinClose(internal)
		}
	default:
		return false
	}

	return true
}
