// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"obiw.ac/aqua/wgpu"
)

type CursorRenderer struct {
}

func NewCursorRenderer() *CursorRenderer {
	return &CursorRenderer{}
}

func (r *CursorRenderer) Encode(cmd_enc *wgpu.CommandEncoder, view *wgpu.TextureView) {
	pass := cmd_enc.BeginRenderPass(&wgpu.RenderPassDescriptor{
		Label: "Cursor",
		ColorAttachments: []wgpu.RenderPassColorAttachment{
			{
				View:       view,
				LoadOp:     wgpu.LoadOpClear,
				StoreOp:    wgpu.StoreOpStore,
				ClearValue: wgpu.Color{R: 0.5, G: 0, B: 0.5, A: 0.5},
			},
		},
	})

	if err := pass.End(); err != nil {
		panic(err)
	}

	pass.Release()
}
