// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"fmt"
	"os"
	"unsafe"

	wgpu "github.com/inobulles/aqua/external/go-webgpu"
	aqua "github.com/inobulles/aqua/lib/bindings/go"
)

const CURSOR_SIZE = 96

type Cursor struct {
	wm       *aqua.Wm
	renderer *CursorRenderer

	// If hw, we draw into cursor plane images the VDEV gives us.
	// Otherwise, it's drawn to sw_tex, which is shown through the sw_cursor UI element.

	hw bool

	sw_cursor *aqua.UiElem
	sw_tex    *wgpu.Texture
	sw_view   *wgpu.TextureView

	dirty bool

	x, y float64
}

func (s *State) NewCursor(root *aqua.UiElem) *Cursor {
	c := &Cursor{
		wm:       s.wm,
		renderer: NewCursorRenderer(s.dev),
		dirty:    true,
		x:        float64(s.x_res / 2),
		y:        float64(s.y_res / 2),
	}

	max_x_res, max_y_res, ok := s.wm.GetHwCursorMaxSize()

	if os.Getenv("WM_FORCE_SW_CURSOR") == "" && ok && max_x_res >= CURSOR_SIZE && max_y_res >= CURSOR_SIZE {
		s.wm.RegisterRedrawHwCursorCb(s.redraw_hw_cursor)
		c.hw = s.wm.ScheduleHwCursorRedraw(CURSOR_SIZE, CURSOR_SIZE, CURSOR_SIZE/2, CURSOR_SIZE/2)
	}

	if c.hw {
		fmt.Printf("Using a %dx%d hardware cursor (up to %dx%d supported).\n", CURSOR_SIZE, CURSOR_SIZE, max_x_res, max_y_res)
	} else {
		fmt.Println("Using a software cursor.")
		c.init_sw(s, root)
	}

	return c
}

func (c *Cursor) init_sw(s *State, root *aqua.UiElem) {
	var err error

	c.sw_tex, err = s.dev.CreateTexture(&wgpu.TextureDescriptor{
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

	c.sw_view, err = c.sw_tex.CreateView(nil)
	if err != nil {
		panic(err)
	}

	c.sw_cursor = root.AddDiv("")

	c.sw_cursor.SetAttr("abs", true)
	c.sw_cursor.SetAttr("display_rect.anim", false)

	c.sw_cursor.SetAttr("min_w", aqua.UiDim{}.Pixels(CURSOR_SIZE))
	c.sw_cursor.SetAttr("min_h", aqua.UiDim{}.Pixels(CURSOR_SIZE))

	c.sw_cursor.SetAttr("corner_radius", float32(0))
	c.sw_cursor.SetAttr("bg.wgpu_tex_view", c.sw_view.ToRaw())

	// Anchor is equivalent to the hotspot of the cursor.

	c.sw_cursor.SetAttr("abs.anchor_x", float32(0.5))
	c.sw_cursor.SetAttr("abs.anchor_y", float32(0.5))

	// Start cursor in the middle of the display.

	c.sw_cursor.SetAttr("abs.x", aqua.UiDim{}.ParentFrac(0.5))
	c.sw_cursor.SetAttr("abs.y", aqua.UiDim{}.ParentFrac(0.5))
}

func (c *Cursor) Render(cmd_enc *wgpu.CommandEncoder, format wgpu.TextureFormat) {
	if c.hw || !c.dirty {
		return
	}

	c.renderer.Encode(cmd_enc, c.sw_view, format)
	c.dirty = false
}

func (s *State) redraw_hw_cursor(raw_vk_image unsafe.Pointer, x_res, y_res uint32, raw_format uint32) {
	format := wgpu.TextureFormat(raw_format)
	img, ok := s.images[raw_vk_image]

	if !ok {
		tex := s.dev.TextureFromVkImage(raw_vk_image, wgpu.TextureUsageRenderAttachment, format, x_res, y_res)
		view, err := tex.CreateView(nil)
		if err != nil {
			panic(err)
		}

		img = &Image{tex: &tex, view: view}
		s.images[raw_vk_image] = img
	}

	cmd_enc, err := s.dev.CreateCommandEncoder(&wgpu.CommandEncoderDescriptor{})
	if err != nil {
		panic(err)
	}
	defer cmd_enc.Release()

	s.cursor.renderer.Encode(cmd_enc, img.view, format)

	cmd_buf, err := cmd_enc.Finish(nil)
	if err != nil {
		panic(err)
	}
	defer cmd_buf.Release()

	s.last_submission = s.queue.Submit(cmd_buf)
	s.dev.Poll(false, uint64(s.last_submission))
}

func (c *Cursor) UpdatePos() {
	c.ShowAt(c.x, c.y)
}

func (c *Cursor) SetAnim(anim bool) {
	if c.hw {
		return
	}

	c.sw_cursor.SetAttr("display_rect.anim", anim)
}

func (c *Cursor) ShowAt(x, y float64) {
	if c.hw {
		c.wm.SetHwCursorPos(x, y)
		return
	}

	c.sw_cursor.SetAttr("abs.x", aqua.UiDim{}.Pixels(int32(x)))
	c.sw_cursor.SetAttr("abs.y", aqua.UiDim{}.Pixels(int32(y)))
}
