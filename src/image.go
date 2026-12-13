// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"unsafe"

	wgpu "github.com/inobulles/aqua/external/go-webgpu"
)

type Image struct {
	tex *wgpu.Texture

	// Only for window and HW cursor images, not swapchain images.

	view *wgpu.TextureView
}

func (s *State) image_destroy(raw_image unsafe.Pointer) {
	img, ok := s.images[raw_image]

	if !ok {
		return
	}

	// Nothing must reference the image once we return, so make sure the UI isn't using it anymore.

	for _, win := range s.wins {
		for _, surf := range win.surfs {
			if surf.image == raw_image {
				surf.div.SetAttr("bg.wgpu_tex_view", unsafe.Pointer(nil))
				surf.image = nil
			}
		}
	}

	if img.view != nil {
		img.view.Release()
	}

	img.tex.Release()
	delete(s.images, raw_image)

	// WebGPU only actually destroys textures and views once the GPU is done with them, which it checks for when polling.
	// So wait for everything we've submitted to complete.
	// Images aren't destroyed often (e.g. when a window is resized), so blocking here is fine.

	s.dev.Poll(true, uint64(s.last_submission))
}
