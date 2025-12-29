// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2025 Aymeric Wibo

package main

import (
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"runtime"
	"unsafe"

	"obiw.ac/aqua"
	"obiw.ac/aqua/wgpu"
)

const WP_PATH = "wp.jpg"

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ctx := aqua.Init()

	if ctx == nil {
		panic("Failed to initialize AQUA context.")
	}

	descr := ctx.GetKosDescr()
	fmt.Printf("AQUA context initialized successfully: KOS v%d, %s.\n", descr.ApiVers, descr.Name)

	var iter *aqua.VdevIter

	// Get WM VDEV.

	wm_comp := ctx.WmInit()
	iter = wm_comp.NewVdevIter()

	var found *aqua.VdevDescr

	for vdev := iter.Next(); vdev != nil; vdev = iter.Next() {
		fmt.Printf("Found WM VDEV: %s (\"%s\", from \"%s\").\n", vdev.Spec, vdev.Human, vdev.VdriverHuman)
		found = vdev
	}

	if found == nil {
		panic("No WM VDEV found.")
	}

	wm_ctx := wm_comp.Conn(found)
	defer wm_ctx.Disconn()

	// Get WebGPU VDEV.

	wgpu_comp := ctx.WgpuInit()
	iter = wgpu_comp.NewVdevIter()

	for vdev := iter.Next(); vdev != nil; vdev = iter.Next() {
		fmt.Printf("Found WebGPU VDEV: %s (\"%s\", from \"%s\").\n", vdev.Spec, vdev.Human, vdev.VdriverHuman)
		found = vdev
	}

	if found == nil {
		panic("No WebGPU VDEV found.")
	}

	_ = wgpu.Conn(found)
	defer wgpu.Disconn()

	// Get UI VDEV.

	ui_comp := ctx.UiInit()
	iter = ui_comp.NewVdevIter()

	found = nil

	for vdev := iter.Next(); vdev != nil; vdev = iter.Next() {
		fmt.Printf("Found UI VDEV: %s (\"%s\", from \"%s\").\n", vdev.Spec, vdev.Human, vdev.VdriverHuman)
		found = vdev
	}

	if found == nil {
		panic("No UI VDEV found.")
	}

	ui_ctx := ui_comp.Conn(found)

	if ui_ctx.GetSupportedBackends()&aqua.UI_BACKEND_WGPU == 0 {
		panic("WebGPU UI backend is not supported.")
	}

	// Create WM.

	wm := wm_ctx.Create()
	defer wm.Destroy()

	// Create WebGPU instance and get device from WM.

	instance := wgpu.CreateInstance(&wgpu.InstanceDescriptor{
		Backends: wgpu.WGPUInstanceBackend_Vulkan,
	})
	if instance == nil {
		panic("Couldn't create WebGPU instance")
	}
	defer instance.Release()

	dev := instance.DeviceFromWm(wm)
	defer dev.Release()

	// Read wallpaper file.

	f, err := os.Open(WP_PATH)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		panic(err)
	}

	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)

	// Create a UI.

	ui := ui_ctx.Create()
	defer ui.Destroy()

	root := ui.GetRoot()

	root.SetAttr("bg", aqua.UiRaster{
		XRes: uint32(img.Bounds().Dx()),
		YRes: uint32(img.Bounds().Dy()),
		Data: rgba.Pix,
	})

	// Set up WebGPU backend for UI.

	// TODO

	// Start WM loop.

	wm.RegisterRedrawCb(func(raw_image unsafe.Pointer) {
		tex := dev.RenderTextureFromVkImage(raw_image, wgpu.TextureFormatRGBA8Snorm, 1280, 720)
		queue := dev.GetQueue()
		cmd_enc, err := dev.CreateCommandEncoder(&wgpu.CommandEncoderDescriptor{})
		if err != nil {
			panic(err)
		}
		view, err := tex.CreateView(nil)
		if err != nil {
			panic(err)
		}
		pass := cmd_enc.BeginRenderPass(&wgpu.RenderPassDescriptor{
			Label: "render pass",
			ColorAttachments: []wgpu.RenderPassColorAttachment{
				{
					View:       view,
					LoadOp:     wgpu.LoadOpClear,
					StoreOp:    wgpu.StoreOpStore,
					ClearValue: wgpu.ColorGreen,
				},
			},
		})
		pass.End()
		pass.Release()
		cmd_buf, err := cmd_enc.Finish(nil)
		if err != nil {
			panic(err)
		}
		queue.Submit(cmd_buf)
		cmd_enc.Release()
		view.Release()
		tex.Release()
	})

	wm.Loop()
}
