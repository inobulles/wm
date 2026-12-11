// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"os"

	"obiw.ac/aqua/wgpu"
)

const CURSOR_SHADER_PATH = "shaders/cursor.wgsl"

type CursorRenderer struct {
	dev    *wgpu.Device
	shader *wgpu.ShaderModule

	// Format is only known once we're told what we're rendering to (the hardware cursor's format comes from the WM).

	pipeline        *wgpu.RenderPipeline
	pipeline_format wgpu.TextureFormat
}

func NewCursorRenderer(dev *wgpu.Device) *CursorRenderer {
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

	return &CursorRenderer{
		dev:    dev,
		shader: shader,
	}
}

func (r *CursorRenderer) get_pipeline(format wgpu.TextureFormat) *wgpu.RenderPipeline {
	if r.pipeline != nil && r.pipeline_format == format {
		return r.pipeline
	}

	if r.pipeline != nil {
		r.pipeline.Release()
	}

	pipeline, err := r.dev.CreateRenderPipeline(&wgpu.RenderPipelineDescriptor{
		Label: "Cursor",
		Primitive: wgpu.PrimitiveState{
			Topology:  wgpu.PrimitiveTopologyTriangleList,
			FrontFace: wgpu.FrontFaceCCW,
			CullMode:  wgpu.CullModeNone,
		},
		Vertex: wgpu.VertexState{
			Module:     r.shader,
			EntryPoint: "vert_main",
		},
		Fragment: &wgpu.FragmentState{
			Module:     r.shader,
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

	r.pipeline = pipeline
	r.pipeline_format = format

	return pipeline
}

func (r *CursorRenderer) Encode(cmd_enc *wgpu.CommandEncoder, view *wgpu.TextureView, format wgpu.TextureFormat) {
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

	pass.SetPipeline(r.get_pipeline(format))
	pass.Draw(3, 1, 0, 0)

	if err := pass.End(); err != nil {
		panic(err)
	}

	pass.Release()
}
