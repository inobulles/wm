// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"obiw.ac/aqua"
)

const CURSOR_SIZE = 96

type Cursor struct {
	sw_cursor *aqua.UiElem

	x, y float64
}

func (s *State) NewCursor(root *aqua.UiElem) *Cursor {
	// TODO Just creating software cursor for the time being.

	sw_cursor := root.AddDiv("")

	sw_cursor.SetAttr("abs", true)
	sw_cursor.SetAttr("display_rect.anim", false)

	sw_cursor.SetAttr("min_w", aqua.UiDim{}.Pixels(CURSOR_SIZE))
	sw_cursor.SetAttr("min_h", aqua.UiDim{}.Pixels(CURSOR_SIZE))

	sw_cursor.SetAttr("corner_radius", float32(0))
	sw_cursor.SetAttr("shadow", float32(0))

	sw_cursor.SetAttr("bg.r", float32(1.0))
	sw_cursor.SetAttr("bg.g", float32(0.0))
	sw_cursor.SetAttr("bg.b", float32(1.0))
	sw_cursor.SetAttr("bg.a", float32(127.0/255))

	// Anchor is equivalent to the hotspot of the cursor.

	sw_cursor.SetAttr("abs.anchor_x", float32(0.5))
	sw_cursor.SetAttr("abs.anchor_y", float32(0.5))

	// Start cursor in the middle of the display.

	sw_cursor.SetAttr("abs.x", aqua.UiDim{}.ParentFrac(0.5))
	sw_cursor.SetAttr("abs.y", aqua.UiDim{}.ParentFrac(0.5))

	return &Cursor{
		sw_cursor: sw_cursor,
		x:         float64(s.x_res / 2),
		y:         float64(s.y_res / 2),
	}
}

func (c *Cursor) UpdatePos() {
	c.ShowAt(c.x, c.y)
}

func (c *Cursor) SetAnim(anim bool) {
	c.sw_cursor.SetAttr("display_rect.anim", anim)
}

func (c *Cursor) ShowAt(x, y float64) {
	c.sw_cursor.SetAttr("abs.x", aqua.UiDim{}.Pixels(int32(x)))
	c.sw_cursor.SetAttr("abs.y", aqua.UiDim{}.Pixels(int32(y)))
}
