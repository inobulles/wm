// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2025-2026 Aymeric Wibo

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
	cursor.SetAttr("abs.anchor_x", float32(0.5))
	cursor.SetAttr("abs.anchor_y", float32(0.5))

	// Start the cursor in the centre of the display.

	cursor.SetAttr("abs.x", aqua.UiDim{}.ParentFrac(0.5))
	cursor.SetAttr("abs.y", aqua.UiDim{}.ParentFrac(0.5))

	cursor.SetAttr("min_w", aqua.UiDim{}.Pixels(10))
	cursor.SetAttr("min_h", aqua.UiDim{}.Pixels(10))

	// cursor.SetAttr("frost", true)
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

	x := 0.0

	var x_res, y_res uint32 = 0, 0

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

		if x_res == 0 || y_res == 0 {
			cursor_x = float64(new_x_res) / 2
			cursor_y = float64(new_y_res) / 2

			mx, my = uint32(cursor_x), uint32(cursor_y)
		}

		x_res, y_res = new_x_res, new_y_res

		img, ok := images[raw_vk_image]

		if !ok {
			tex := dev.TextureFromVkImage(raw_vk_image, wgpu.TextureUsageRenderAttachment, format, x_res, y_res)
			img = &Image{tex: &tex}
			images[raw_vk_image] = img
		}

		// TODO Create WebGPU command encoder for Vulkan command pool and command buffer.

		cmd_enc, err := dev.CreateCommandEncoder(&wgpu.CommandEncoderDescriptor{})
		if err != nil {
			panic(err)
		}
		defer cmd_enc.Release()

		x += 0.01
		root.SetAttr("rot", float32(x))

		// cursor.SetAttr("abs.x", aqua.UiDim{}.Pixels(int32(100 + x)))
		cmd_enc.UiRender(ui, img.tex, x_res, y_res)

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

	var holding_win_dx int32
	var holding_win_dy int32

	wm.RegisterMouseMotionCb(func(time uint32, is_abs bool, dx float64, dy float64, x float64, y float64, _ float64, _ float64, mods aqua.WmMod) {
		if x_res == 0 || y_res == 0 {
			return
		}

		// Absolute motion is what we get when running nested (e.g. under the Wayland backend).
		// Under DRM (libinput), mice only report relative motion, so we have to accumulate it ourselves.

		if is_abs {
			cursor_x = x * float64(x_res)
			cursor_y = y * float64(y_res)
		} else {
			cursor_x = min(max(cursor_x+dx, 0), float64(x_res-1))
			cursor_y = min(max(cursor_y+dy, 0), float64(y_res-1))
		}

		cursor.SetAttr("abs.x", aqua.UiDim{}.ParentFrac(cursor_x/float64(x_res)))
		cursor.SetAttr("abs.y", aqua.UiDim{}.ParentFrac(cursor_y/float64(y_res)))

		mx = uint32(cursor_x)
		my = uint32(cursor_y)

		if holding_win != nil {
			holding_win.x = int32(mx) - holding_win_dx
			holding_win.y = int32(my) - holding_win_dy

			holding_win.div.SetAttr("abs.x", aqua.UiDim{}.Pixels(holding_win.x))
			holding_win.div.SetAttr("abs.y", aqua.UiDim{}.Pixels(holding_win.y))
			move_surfs(holding_win)
		} else {
			if internal, dx, dy := get_win_by_mouse(); internal != nil {
				wm.WinNotifyMouseMotion(*internal, time, uint32(dx), uint32(dy))
			}
		}
	})

	wm.RegisterMouseButtonCb(func(time uint32, pressed bool, button uint32, mods aqua.WmMod) {
		clicked_win_internal, dx, dy := get_win_by_mouse()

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
			holding_win_dx, holding_win_dy = dx, dy

			return
		}

		// Pass click through to window.

		wm.WinNotifyMouseButton(*clicked_win_internal, time, pressed, button)
	})

	wm.Loop()
}
