// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"unsafe"

	"obiw.ac/aqua/wgpu"
)

type Image struct {
	tex *wgpu.Texture

	// Only for window images, not swapchain images.

	view *wgpu.TextureView
}

func (s *State) image_destroy(raw_image unsafe.Pointer) {
	img, ok := s.images[raw_image]

	if !ok {
		return
	}

	// TODO Nothing must reference the image once we return, so make sure UI isn't using it anymore.
	// That means we go through all windows and their surfaces and see which ones still use the image.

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
