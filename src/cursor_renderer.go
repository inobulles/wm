// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"os"

	"obiw.ac/aqua/wgpu"
)

const CURSOR_SHADER_PATH = "shaders/cursor.wgsl"

type CursorRenderer struct {
	shader   *wgpu.ShaderModule
	pipeline *wgpu.RenderPipeline
}

func NewCursorRenderer(dev *wgpu.Device, format wgpu.TextureFormat) *CursorRenderer {
	src, err := os.ReadFile(CURSOR_SHADER_PATH)
	if err != nil {
		panic(err)
	}

	shader, err := dev.CreateShaderModule(&wgpu.ShaderModuleDescriptor{
		Label: "Cursor",
		WGSLSource: &wgpu.ShaderSourceWGSL{
			Code: string(src),
		},
	})
	if err != nil {
		panic(err)
	}

	pipeline, err := dev.CreateRenderPipeline(&wgpu.RenderPipelineDescriptor{
		Label: "Cursor",
		Primitive: wgpu.PrimitiveState{
			Topology:  wgpu.PrimitiveTopologyTriangleList,
			FrontFace: wgpu.FrontFaceCCW,
			CullMode:  wgpu.CullModeNone,
		},
		Vertex: wgpu.VertexState{
			Module:     shader,
			EntryPoint: "vert_main",
		},
		Fragment: &wgpu.FragmentState{
			Module:     shader,
			EntryPoint: "frag_main",
			Targets: []wgpu.ColorTargetState{
				{
					Format:    format,
					WriteMask: wgpu.ColorWriteMaskAll,
				},
			},
		},
		Multisample: wgpu.MultisampleState{
			Count: 1,
			Mask:  0xFFFFFFFF,
		},
	})
	if err != nil {
		panic(err)
	}

	return &CursorRenderer{
		shader:   shader,
		pipeline: pipeline,
	}
}

func (r *CursorRenderer) Encode(cmd_enc *wgpu.CommandEncoder, view *wgpu.TextureView) {
	pass := cmd_enc.BeginRenderPass(&wgpu.RenderPassDescriptor{
		Label: "Cursor",
		ColorAttachments: []wgpu.RenderPassColorAttachment{
			{
				View:       view,
				LoadOp:     wgpu.LoadOpClear,
				StoreOp:    wgpu.StoreOpStore,
				ClearValue: wgpu.Color{},
			},
		},
	})

	pass.SetPipeline(r.pipeline)
	pass.Draw(3, 1, 0, 0)

	if err := pass.End(); err != nil {
		panic(err)
	}

	pass.Release()
}
