// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"slices"
)

type Rect struct {
	x0, y0, x1, y1 int32
}

func (r Rect) empty() bool {
	return r.x0 >= r.x1 || r.y0 >= r.y1
}

func (r Rect) intersect(o Rect) Rect {
	return Rect{max(r.x0, o.x0), max(r.y0, o.y0), min(r.x1, o.x1), min(r.y1, o.y1)}
}

// Parts of r not covered by o, as up to 4 non-overlapping rects.

func (r Rect) sub(o Rect) []Rect {
	i := r.intersect(o)

	if i.empty() {
		return []Rect{r}
	}

	parts := []Rect{
		{r.x0, r.y0, r.x1, i.y0}, // Above.
		{r.x0, i.y1, r.x1, r.y1}, // Below.
		{r.x0, i.y0, i.x0, i.y1}, // Left.
		{i.x1, i.y0, r.x1, i.y1}, // Right.
	}

	return slices.DeleteFunc(parts, Rect.empty)
}

// Windows are hinted as hidden to the WM when offscreen or completely covered by the windows above them, so they stop drawing new frames.
// All windows are assumed to be opaque for this: windows below frosted ones don't stop being drawn, but they do stop updating.

func (s *State) update_win_visibility() {
	screen := Rect{0, 0, int32(s.x_res), int32(s.y_res)}
	var above []Rect

	for _, internal := range slices.Backward(s.win_order) {
		win := s.wins[internal]

		// Unmapped windows need to keep drawing to get their first frame.

		if !win.mapped {
			continue
		}

		r := Rect{win.x, win.y, win.x + int32(win.width), win.y + int32(win.height)}
		uncovered := []Rect{r.intersect(screen)}

		for _, a := range above {
			var next []Rect

			for _, u := range uncovered {
				next = append(next, u.sub(a)...)
			}

			uncovered = next
		}

		uncovered = slices.DeleteFunc(uncovered, Rect.empty)
		above = append(above, r)

		if hidden := len(uncovered) == 0; hidden != win.hidden {
			win.hidden = hidden
			s.wm.WinHintVisible(internal, !hidden)
		}
	}
}
