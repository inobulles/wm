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

type Win struct {
	div *aqua.UiElem

	tex  *wgpu.Texture
	view *wgpu.TextureView

	x, y          int32
	width, height uint32
}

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

	root.AddText("text.title", "Hello WM!")

	win_container := root.AddDiv("")
	win_container.SetAttr("abs", true)
	win_container.SetAttr("min_w", aqua.UiDim{}.Full())
	win_container.SetAttr("min_h", aqua.UiDim{}.Full())

	cursor := root.AddDiv("")

	cursor.SetAttr("abs", true)
	cursor.SetAttr("abs.anchor_x", float32(0))
	cursor.SetAttr("abs.anchor_y", float32(0))

	cursor.SetAttr("min_w", aqua.UiDim{}.Pixels(10))
	cursor.SetAttr("min_h", aqua.UiDim{}.Pixels(10))

	cursor.SetAttr("bg.r", float32(1.0))
	cursor.SetAttr("bg.g", float32(0.0))
	cursor.SetAttr("bg.b", float32(1.0))
	cursor.SetAttr("bg.a", float32(1.0))

	// Set up WebGPU backend for UI.

	format := wgpu.TextureFormatBGRA8Unorm
	dev.UiInit(ui, format)

	// Start WM loop.

	var win_order []aqua.WmWin
	wins := make(map[aqua.WmWin]*Win)

	rem_from_win_order := func(win aqua.WmWin) {
		for i, v := range win_order {
			if v == win {
				win_order = append(win_order[:i], win_order[i+1:]...)
				break
			}
		}
	}

	wm.RegisterNewWinCb(func(internal aqua.WmWin, app_id string) {
		println("New window:", app_id)

		win := Win{
			div: win_container.AddDiv(""),
		}

		win.div.SetAttr("abs", true)
		win.div.SetAttr("abs.anchor_x", float32(0))
		win.div.SetAttr("abs.anchor_y", float32(0))
		win.div.SetAttr("abs.x", aqua.UiDim{}.Zero())
		win.div.SetAttr("abs.y", aqua.UiDim{}.Zero())

		win_order = append(win_order, internal)
		wins[internal] = &win

		// TODO When we get a new window:
		// - We should add it to some list that we have.
		// - We should have a different callback probably for (sub)surfaces of that window (or a way to loop through this?).
		// - And also a resize (sub)surface callback for giving the VkImage we can turn into a WebGPU texture.
		// - Then we gotta create a div for the window itself. This will contain the base surface I guess.
		// - And then that div contains all of the subsurfaces (below, I guess we just don't do above).
	})

	wm.RegisterDestroyWinCb(func(internal_win aqua.WmWin) {
		win := wins[internal_win]
		win.div.Rem()

		if win.view != nil {
			win.view.Release()
		}
		if win.tex != nil {
			win.tex.Release()
		}

		delete(wins, internal_win)
		rem_from_win_order(internal_win)
	})

	wm.RegisterRedrawWinCb(func(internal_win aqua.WmWin, x_res, y_res uint32, raw_image unsafe.Pointer) {
		win := wins[internal_win]

		// if win.view != nil {
		// 	win.view.Release()
		// }
		// if win.tex != nil {
		// 	win.tex.Release()
		// 	// return;
		// }

		win.width = x_res
		win.height = y_res

		tex := dev.TextureFromVkImage(raw_image, wgpu.TextureUsageCopySrc|wgpu.TextureUsageTextureBinding, format, x_res, y_res)
		win.tex = &tex

		view, err := tex.CreateView(&wgpu.TextureViewDescriptor{
			Format:          format,
			Dimension:       wgpu.TextureViewDimension2D,
			BaseMipLevel:    0,
			MipLevelCount:   1,
			BaseArrayLayer:  0,
			ArrayLayerCount: 1,
			Aspect:          wgpu.TextureAspectAll,
		})
		if err != nil {
			panic(err)
		}
		win.view = view

		win.div.SetAttr("min_w", aqua.UiDim{}.Pixels(int32(x_res)))
		win.div.SetAttr("min_h", aqua.UiDim{}.Pixels(int32(y_res)))
		// win.div.SetAttr("bg.a", float32(1.0))
		win.div.SetAttr("bg.wgpu_tex_view", view.ToRaw())
	})

	x := 0.0

	/*
		wm.RegisterRedrawCb(func(raw_vk_image unsafe.Pointer, raw_vk_cmd_pool unsafe.Pointer, raw_vk_cmd_buf unsafe.Pointer) {
			print("IUYDUIDSFJ\n")

			tex := dev.TextureFromVkImage(raw_vk_image, wgpu.TextureUsageCopyDst | wgpu.TextureUsageRenderAttachment, format, 1280, 720)
			defer tex.Release()

			cmd_enc := dev.CommandEncoderFromVk(raw_vk_cmd_pool, raw_vk_cmd_buf)
			defer cmd_enc.Release()

			view, err := tex.CreateView(nil)
			if err != nil {
				panic(err)
			}
			defer view.Release()

			x += 0.01
			root.SetAttr("rot", float32(x))

			cmd_enc.UiRender(ui, view, 1280, 720)
		})
	*/

	wm.RegisterRedrawCb(func(raw_vk_image unsafe.Pointer, raw_vk_cmd_pool unsafe.Pointer, raw_vk_cmd_buf unsafe.Pointer) {
		tex := dev.TextureFromVkImage(raw_vk_image, wgpu.TextureUsageCopyDst|wgpu.TextureUsageRenderAttachment, format, 1280, 720)
		defer tex.Release()

		queue := dev.GetQueue()

		// TODO Create WebGPU command encoder for Vulkan command pool and command buffer.

		cmd_enc, err := dev.CreateCommandEncoder(&wgpu.CommandEncoderDescriptor{})
		if err != nil {
			panic(err)
		}
		defer cmd_enc.Release()

		view, err := tex.CreateView(nil)
		if err != nil {
			panic(err)
		}
		defer view.Release()

		x += 0.01
		// root.SetAttr("rot", float32(x))

		cmd_enc.UiRender(ui, view, 1280, 720)

		cmd_buf, err := cmd_enc.Finish(nil)
		if err != nil {
			panic(err)
		}
		defer cmd_buf.Release()

		queue.Submit(cmd_buf)
	})

	// Mouse-related stuff.

	var mx uint32
	var my uint32

	get_win_by_mouse := func() (internal *aqua.WmWin, dx, dy int32) {
		// Go front to back.

		for i := len(win_order) - 1; i >= 0; i-- {
			internal := win_order[i]
			win := wins[internal]

			dx := int32(mx) - int32(win.x)
			dy := int32(my) - int32(win.y)

			if dx > 0 && dy > 0 && dx < int32(win.width) && dy < int32(win.height) {
				return &internal, dx, dy
			}
		}

		return nil, 0, 0
	}

	var holding_win *Win = nil

	var holding_win_dx int32
	var holding_win_dy int32

	wm.RegisterMouseMotionCb(func(time uint32, is_abs bool, dx float64, dy float64, x float64, y float64, _ float64, _ float64) {
		if !is_abs {
			return
		}

		cursor.SetAttr("abs.x", aqua.UiDim{}.ParentFrac(x))
		cursor.SetAttr("abs.y", aqua.UiDim{}.ParentFrac(y))

		mx = uint32(x * 1280)
		my = uint32(y * 720)

		if holding_win != nil {
			holding_win.x = int32(mx) - holding_win_dx
			holding_win.y = int32(my) - holding_win_dy

			holding_win.div.SetAttr("abs.x", aqua.UiDim{}.Pixels(holding_win.x))
			holding_win.div.SetAttr("abs.y", aqua.UiDim{}.Pixels(holding_win.y))
		} else {
			if internal, dx, dy := get_win_by_mouse(); internal != nil {
				wm.WinNotifyMouseMotion(*internal, time, uint32(dx), uint32(dy))
			}
		}
	})

	wm.RegisterMouseButtonCb(func(time uint32, pressed bool, button uint32) {
		clicked_win_internal, dx, dy := get_win_by_mouse()

		if holding_win != nil || true { // TODO If holding window OR meta modifier is pressed.
			if !pressed {
				// If already moving window, let go of it.

				holding_win = nil
			} else {
				// If we are clicking on a window, then we start dragging it.

				if clicked_win_internal != nil {
					holding_win = wins[*clicked_win_internal]
					holding_win_dx, holding_win_dy = dx, dy
					holding_win.div.Move(nil, false)

					rem_from_win_order(*clicked_win_internal)
					win_order = append(win_order, *clicked_win_internal)
				}
			}

			return
		}

		if clicked_win_internal != nil {
			wm.WinNotifyMouseButton(*clicked_win_internal, time, pressed, button)
		}

		// Clicked dans le vide.
		// Maybe we could have some kind of "pulse" animation as feedback to the user here?
	})

	wm.Loop()
}
