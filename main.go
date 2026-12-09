// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2025-2026 Aymeric Wibo

package main

import (
	"fmt"
	_ "image/jpeg"
	_ "image/png"
	"runtime"
	"unsafe"

	"obiw.ac/aqua"
	"obiw.ac/aqua/wgpu"
)

type State struct {
	wm *aqua.Wm
	super_mod aqua.WmMod
	cursor *Cursor
	x_res, y_res uint32
}

// WebGPU texture created from an image the WM passed us.
// These are kept around until the WM tells us the image is about to be destroyed.
type Image struct {
	tex  *wgpu.Texture
	view *wgpu.TextureView // Only for window images; the UI creates its own views of the swapchain images it renders to.
}

type Surf struct {
	div *aqua.UiElem

	// Image the surface is currently drawn with.

	image unsafe.Pointer

	// Position relative to the window's geometry.

	x, y int32
}

type Win struct {
	div   *aqua.UiElem
	surfs []*Surf

	// Position and size of the window on screen.
	// This is that of its geometry, i.e. excluding things like client-side shadows which are in its image.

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

	// Get VDEVs.

	wm_comp := ctx.WmInit()
	wm_ctx := wm_comp.Conn(find_vdev("WM", wm_comp.NewVdevIter()))
	defer wm_ctx.Disconn()

	_ = wgpu.Conn(find_vdev("WebGPU", ctx.WgpuInit().NewVdevIter()))
	defer wgpu.Disconn()

	ui_comp := ctx.UiInit()
	ui_ctx := ui_comp.Conn(find_vdev("UI", ui_comp.NewVdevIter()))

	if ui_ctx.GetSupportedBackends()&aqua.UI_BACKEND_WGPU == 0 {
		panic("WebGPU UI backend is not supported.")
	}

	// Create WM.

	wm := wm_ctx.Create()
	defer wm.Destroy()

	s := &State{wm: wm}
	s.get_super_mod()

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

	// Create a UI.

	ui := ui_ctx.Create()
	defer ui.Destroy()

	root := ui.GetRoot()
	wp := init_wp(root)

	win_container := root.AddDiv("")
	win_container.SetAttr("abs", true)
	win_container.SetAttr("min_w", aqua.UiDim{}.Full())
	win_container.SetAttr("min_h", aqua.UiDim{}.Full())

	s.cursor = s.NewCursor(root)

	// Set up WebGPU backend for UI.

	format := wgpu.TextureFormatBGRA8Unorm
	dev.UiInit(ui, format)

	// Start WM loop.

	var win_order []aqua.WmWin
	wins := make(map[aqua.WmWin]*Win)
	images := make(map[unsafe.Pointer]*Image)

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

		win.div.SetAttr("frost", true)
		win.div.SetAttr("abs", true)
		win.div.SetAttr("abs.anchor_x", float32(0))
		win.div.SetAttr("abs.anchor_y", float32(0))
		win.div.SetAttr("abs.x", aqua.UiDim{}.Zero())
		win.div.SetAttr("abs.y", aqua.UiDim{}.Zero())

		win_order = append(win_order, internal)
		wins[internal] = &win
	})

	wm.RegisterDestroyWinCb(func(internal_win aqua.WmWin) {
		win := wins[internal_win]

		// This also releases the UI's reference to the window's texture view.
		// The texture itself is released when the WM tells us its image is being destroyed.

		win.div.Rem()

		delete(wins, internal_win)
		rem_from_win_order(internal_win)
	})

	// Absolutely positioned elements are positioned in screen space, so surfaces have to be moved along with their window.

	move_surfs := func(win *Win) {
		for _, surf := range win.surfs {
			surf.div.SetAttr("abs.x", aqua.UiDim{}.Pixels(win.x+surf.x))
			surf.div.SetAttr("abs.y", aqua.UiDim{}.Pixels(win.y+surf.y))
		}
	}

	wm.RegisterRedrawWinCb(func(internal_win aqua.WmWin, x_res, y_res uint32, wm_surfs []aqua.WmSurf) {
		win := wins[internal_win]

		win.width = x_res
		win.height = y_res

		win.div.SetAttr("min_w", aqua.UiDim{}.Pixels(int32(x_res)))
		win.div.SetAttr("min_h", aqua.UiDim{}.Pixels(int32(y_res)))

		// Make sure we have as many surface elements as the window has surfaces.

		for len(win.surfs) < len(wm_surfs) {
			surf := &Surf{div: win.div.AddDiv("")}

			surf.div.SetAttr("abs", true)
			surf.div.SetAttr("abs.anchor_x", float32(0))
			surf.div.SetAttr("abs.anchor_y", float32(0))

			// Only frost behind the bottom-most surface.

			if len(win.surfs) == 0 {
				surf.div.SetAttr("frost", true)
			}

			win.surfs = append(win.surfs, surf)
		}

		for len(win.surfs) > len(wm_surfs) {
			win.surfs[len(win.surfs)-1].div.Rem()
			win.surfs = win.surfs[:len(win.surfs)-1]
		}

		for i, wm_surf := range wm_surfs {
			surf := win.surfs[i]

			surf.x, surf.y = wm_surf.X, wm_surf.Y
			surf.image = wm_surf.RawImage

			// Only create a texture for the image the first time we see it; the WM keeps passing us the same one until the client starts using a new buffer.

			img, ok := images[wm_surf.RawImage]

			if !ok {
				tex := dev.TextureFromVkImage(wm_surf.RawImage, wgpu.TextureUsageCopySrc|wgpu.TextureUsageTextureBinding, format, wm_surf.XRes, wm_surf.YRes)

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

				img = &Image{tex: &tex, view: view}
				images[wm_surf.RawImage] = img
			}

			surf.div.SetAttr("min_w", aqua.UiDim{}.Pixels(int32(wm_surf.XRes)))
			surf.div.SetAttr("min_h", aqua.UiDim{}.Pixels(int32(wm_surf.YRes)))
			surf.div.SetAttr("bg.wgpu_tex_view", img.view.ToRaw())
		}

		move_surfs(win)
	})

	var mx, my uint32
	var cursor_x, cursor_y float64 // In pixels.

	// Get the queue once, as each wgpuDeviceGetQueue() call allocates a new reference which must be released.

	queue := dev.GetQueue()
	defer queue.Release()

	var last_submission wgpu.SubmissionIndex

	wm.RegisterDestroyImageCb(func(raw_image unsafe.Pointer) {
		img, ok := images[raw_image]

		if !ok {
			return
		}

		// Nothing must reference the image once we return, so make sure the UI isn't using it anymore either.

		for _, win := range wins {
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
		delete(images, raw_image)

		// WebGPU only actually destroys textures and views once the GPU is done with them, which it checks for when polling.
		// So wait for everything we've submitted to complete.
		// Images aren't destroyed often (e.g. when a window is resized), so blocking here is fine.

		dev.Poll(true, uint64(last_submission))
	})

	wm.RegisterRedrawCb(func(raw_vk_image unsafe.Pointer, new_x_res, new_y_res uint32) {
		// We only know the resolution once we get our first frame, so that's when we can centre the cursor.

		if s.x_res == 0 || s.y_res == 0 {
			cursor_x = float64(new_x_res) / 2
			cursor_y = float64(new_y_res) / 2

			mx, my = uint32(cursor_x), uint32(cursor_y)
		}

		if new_x_res != s.x_res || new_y_res != s.y_res {
			wp.fit(new_x_res, new_y_res)
		}

		s.x_res, s.y_res = new_x_res, new_y_res

		img, ok := images[raw_vk_image]

		if !ok {
			tex := dev.TextureFromVkImage(raw_vk_image, wgpu.TextureUsageRenderAttachment, format, s.x_res, s.y_res)
			img = &Image{tex: &tex}
			images[raw_vk_image] = img
		}

		// TODO Create WebGPU command encoder for Vulkan command pool and command buffer.

		cmd_enc, err := dev.CreateCommandEncoder(&wgpu.CommandEncoderDescriptor{})
		if err != nil {
			panic(err)
		}
		defer cmd_enc.Release()

		// cursor.SetAttr("abs.x", aqua.UiDim{}.Pixels(int32(100 + x)))
		cmd_enc.UiRender(ui, img.tex, s.x_res, s.y_res)

		cmd_buf, err := cmd_enc.Finish(nil)
		if err != nil {
			panic(err)
		}
		defer cmd_buf.Release()

		// No need to wait for rendering to finish: the WM makes the output wait for it before displaying the image.
		// We still poll (without blocking) so that WebGPU can free resources from previous frames which it's done with.

		last_submission = queue.Submit(cmd_buf)
		dev.Poll(false, uint64(last_submission))
	})

	// Mouse-related stuff.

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

	wm.RegisterMouseButtonCb(func(time uint32, pressed bool, button uint32, mods aqua.WmMod) {
		clicked_win_internal, _, _ := get_win_by_mouse()

		// If already moving a window, let go of it.

		if holding_win != nil {
			if !pressed {
				holding_win = nil
			}

			return
		}

		// Clicked dans le vide.
		// Maybe we could have some kind of "pulse" animation as feedback to the user here?
		// Or a "stretchy" ripple on the wallpaper!

		if clicked_win_internal == nil {
			return
		}

		// Clicking on a window moves it to the front.

		if pressed {
			wins[*clicked_win_internal].div.Move(nil, false)

			rem_from_win_order(*clicked_win_internal)
			win_order = append(win_order, *clicked_win_internal)
		}

		// If clicking on a window while holding the super key, start dragging it.

		if pressed && mods & aqua.WM_MOD_ALT != 0 && clicked_win_internal != nil {
			holding_win = wins[*clicked_win_internal]
			return
		}

		// Pass click through to window.

		wm.WinNotifyMouseButton(*clicked_win_internal, time, pressed, button)
	})

	wm.RegisterMouseMotionCb(s.mouse_motion)
	wm.RegisterKeyCb(s.key)

	wm.Loop()
}
