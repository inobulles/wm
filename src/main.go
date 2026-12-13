// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2025-2026 Aymeric Wibo

package main

import (
	"fmt"
	_ "image/jpeg"
	_ "image/png"
	"runtime"
	"unsafe"

	wgpu "github.com/inobulles/aqua/external/go-webgpu"
	aqua "github.com/inobulles/aqua/lib/bindings/go"
)

type State struct {
	wm              *aqua.Wm
	ui              *aqua.Ui
	dev             *wgpu.Device
	queue           *wgpu.Queue
	format          wgpu.TextureFormat
	last_submission wgpu.SubmissionIndex
	super_mod       aqua.WmMod
	wp              *Wp
	status          *Status
	cursor          *Cursor
	op              Op
	x_res, y_res    uint32

	win_container *aqua.UiElem
	wins          map[aqua.WmWin]*Win
	win_order     []aqua.WmWin // Back to front.

	// Track images until we are told to get rid of them.
	images map[unsafe.Pointer]*Image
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

	s := &State{
		wm:     wm,
		format: wgpu.TextureFormatBGRA8Unorm,
		wins:   make(map[aqua.WmWin]*Win),
		images: make(map[unsafe.Pointer]*Image),
		op:     &OpDefault{},
	}
	s.get_super_mod()

	// Create WebGPU instance, get device from WM, and initialize UI WebGPU backend.

	instance := wgpu.CreateInstance(&wgpu.InstanceDescriptor{
		Backends: wgpu.WGPUInstanceBackend_Vulkan,
	})
	if instance == nil {
		panic("Couldn't create WebGPU instance")
	}
	defer instance.Release()

	dev := instance.DeviceFromWm(wm)
	defer dev.Release()
	s.dev = &dev

	s.queue = dev.GetQueue()
	defer s.queue.Release()

	// Create a UI.

	s.ui = ui_ctx.Create()
	defer s.ui.Destroy()

	s.ui.RegisterNeedsFrameCb(func() {
		s.wm.ScheduleFrame()
	})

	dev.UiInit(s.ui, s.format)

	root := s.ui.GetRoot()
	s.wp = init_wp(root)
	s.status = init_status(root)

	s.win_container = root.AddDiv("")
	s.win_container.SetAttr("abs", true)
	s.win_container.SetAttr("min_w", aqua.UiDim{}.Full())
	s.win_container.SetAttr("min_h", aqua.UiDim{}.Full())

	s.cursor = s.NewCursor(root)

	// Register all the various callbacks for the WM.

	wm.RegisterMouseButtonCb(s.mouse_button)
	wm.RegisterNewWinCb(s.new_win)
	wm.RegisterDestroyWinCb(s.destroy_win)
	wm.RegisterRedrawWinCb(s.redraw_win)
	wm.RegisterRedrawCb(s.redraw)
	wm.RegisterDestroyImageCb(s.image_destroy)
	wm.RegisterMouseMotionCb(s.mouse_motion)
	wm.RegisterMouseAxisCb(s.mouse_axis)
	wm.RegisterGestureCb(s.gesture)
	wm.RegisterKeyCb(s.key)

	wm.Loop()
}
