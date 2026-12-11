// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"obiw.ac/aqua"
	"obiw.ac/aqua/wgpu"
)

const CURSOR_SIZE = 96

type Cursor struct {
	renderer *CursorRenderer

	sw_cursor *aqua.UiElem
	sw_tex    *wgpu.Texture
	sw_view   *wgpu.TextureView

	dirty bool

	x, y float64
}

func (s *State) NewCursor(root *aqua.UiElem) *Cursor {
	// TODO Just creating software cursor for the time being.

	sw_tex, err := s.dev.CreateTexture(&wgpu.TextureDescriptor{
		Label: "Software cursor",
		Size: wgpu.Extent3D{
			Width:              CURSOR_SIZE,
			Height:             CURSOR_SIZE,
			DepthOrArrayLayers: 1,
		},
		MipLevelCount: 1,
		SampleCount:   1,
		Dimension:     wgpu.TextureDimension2D,
		Format:        s.format,
		Usage:         wgpu.TextureUsageRenderAttachment | wgpu.TextureUsageTextureBinding,
	})
	if err != nil {
		panic(err)
	}

	sw_view, err := sw_tex.CreateView(nil)
	if err != nil {
		panic(err)
	}

	sw_cursor := root.AddDiv("")

	sw_cursor.SetAttr("abs", true)
	sw_cursor.SetAttr("display_rect.anim", false)

	sw_cursor.SetAttr("min_w", aqua.UiDim{}.Pixels(CURSOR_SIZE))
	sw_cursor.SetAttr("min_h", aqua.UiDim{}.Pixels(CURSOR_SIZE))

	sw_cursor.SetAttr("corner_radius", float32(0))
	sw_cursor.SetAttr("bg.wgpu_tex_view", sw_view.ToRaw())

	// Anchor is equivalent to the hotspot of the cursor.

	sw_cursor.SetAttr("abs.anchor_x", float32(0.5))
	sw_cursor.SetAttr("abs.anchor_y", float32(0.5))

	// Start cursor in the middle of the display.

	sw_cursor.SetAttr("abs.x", aqua.UiDim{}.ParentFrac(0.5))
	sw_cursor.SetAttr("abs.y", aqua.UiDim{}.ParentFrac(0.5))

	return &Cursor{
		renderer:  NewCursorRenderer(s.dev, s.format),
		sw_cursor: sw_cursor,
		sw_tex:    sw_tex,
		sw_view:   sw_view,
		dirty:     true,
		x:         float64(s.x_res / 2),
		y:         float64(s.y_res / 2),
	}
}

func (c *Cursor) Render(cmd_enc *wgpu.CommandEncoder) {
	if !c.dirty {
		return
	}

	c.renderer.Encode(cmd_enc, c.sw_view)
	c.dirty = false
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
