// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"unsafe"

	wgpu "github.com/inobulles/aqua/external/go-webgpu"
	aqua "github.com/inobulles/aqua/lib/bindings/go"
)

func (s *State) redraw(raw_vk_image unsafe.Pointer, x_res, y_res uint32) {
	// We only know the resolution once we get our first frame, so that's when we can centre the cursor.

	if s.x_res == 0 || s.y_res == 0 {
		s.cursor.x = float64(x_res) / 2
		s.cursor.y = float64(y_res) / 2
		s.cursor.UpdatePos()
	}

	// Refit wallpaper if resolution changes.

	if x_res != s.x_res || y_res != s.y_res {
		s.wp.fit(x_res, y_res)
	}

	s.x_res, s.y_res = x_res, y_res

	// Get swapchain image.

	img, ok := s.images[raw_vk_image]

	if !ok {
		tex := s.dev.TextureFromVkImage(raw_vk_image, wgpu.TextureUsageRenderAttachment, s.format, s.x_res, s.y_res)
		img = &Image{tex: &tex}
		s.images[raw_vk_image] = img
	}

	cmd_enc, err := s.dev.CreateCommandEncoder(&wgpu.CommandEncoderDescriptor{})
	if err != nil {
		panic(err)
	}
	defer cmd_enc.Release()

	s.update_win_visibility()
	s.status.update()
	s.cursor.Render(cmd_enc, s.format)

	// The UI tells us if it needs another frame (e.g. because it's still animating).

	if cmd_enc.UiRender(s.ui, img.tex, s.x_res, s.y_res)&aqua.UI_RENDER_FLAG_NEEDS_FRAME != 0 {
		s.wm.ScheduleFrame()
	}

	cmd_buf, err := cmd_enc.Finish(nil)
	if err != nil {
		panic(err)
	}
	defer cmd_buf.Release()

	// No need to wait for rendering to finish: the WM makes the output wait for it before displaying the image.
	// We still poll (without blocking) so that WebGPU can free resources from previous frames which it's done with.

	s.last_submission = s.queue.Submit(cmd_buf)
	s.dev.Poll(false, uint64(s.last_submission))
}
