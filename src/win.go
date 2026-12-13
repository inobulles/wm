// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"slices"
	"unsafe"

	wgpu "github.com/inobulles/aqua/external/go-webgpu"
	aqua "github.com/inobulles/aqua/lib/bindings/go"
)

type Surf struct {
	div   *aqua.UiElem
	image unsafe.Pointer

	// Position relative to the window's geometry.
	x, y int32
}

type Win struct {
	div   *aqua.UiElem
	surfs []*Surf

	x, y          int32
	width, height uint32

	// Whether the window has been given its initial position yet.
	mapped bool

	resize_edges Edges
	anim         bool
	hidden       bool
}

func (s *State) new_win(internal aqua.WmWin, app_id string) {
	println("New window:", app_id)

	win := &Win{div: s.win_container.AddDiv("")}

	win.div.SetAttr("frost", true)
	win.div.SetAttr("shadow", float32(1.0))
	win.div.SetAttr("bg", aqua.UiRaster{
		XRes: 1,
		YRes: 1,
		Data: []byte{0, 0, 0, 0},
	})

	win.div.SetAttr("abs", true)
	win.div.SetAttr("abs.anchor_x", float32(0))
	win.div.SetAttr("abs.anchor_y", float32(0))
	win.div.SetAttr("abs.x", aqua.UiDim{}.Zero())
	win.div.SetAttr("abs.y", aqua.UiDim{}.Zero())

	win.div.SetAttr("scale", float32(0.9))
	win.div.SetAttr("scale.anim", float32(1.0))

	s.set_win_anim(win, false)

	s.win_order = append(s.win_order, internal)
	s.wins[internal] = win
}

func (s *State) destroy_win(internal aqua.WmWin) {
	s.op.win_destroyed(s, internal)

	// The textures themselves are released when the WM tells us their images are being destroyed.

	s.wins[internal].div.Rem()
	delete(s.wins, internal)
	s.rem_from_win_order(internal)
}

func (s *State) redraw_win(internal aqua.WmWin, x_res, y_res uint32, size_acked bool, wm_surfs []aqua.WmSurf) {
	win := s.wins[internal]

	if win.mapped {
		if win.resize_edges&EDGE_LEFT != 0 {
			win.x += int32(win.width) - int32(x_res)
		}

		if win.resize_edges&EDGE_TOP != 0 {
			win.y += int32(win.height) - int32(y_res)
		}
	}

	win.width, win.height = x_res, y_res

	// We only know the window's size once we get its first frame, so that's when we can centre it.
	// Also wait until we have the WM's resolution (though idk if that can happen irl whatever).

	if !win.mapped && s.x_res != 0 && s.y_res != 0 {
		win.mapped = true
		win.x = (int32(s.x_res) - int32(x_res)) / 2
		win.y = (int32(s.y_res) - int32(y_res)) / 2
	}

	s.update_surfs(win, wm_surfs)
	s.map_win(win)

	s.op.win_redrawn(s, internal, size_acked)
}

func (s *State) map_win(win *Win) {
	win.div.SetAttr("abs.x", aqua.UiDim{}.Pixels(win.x))
	win.div.SetAttr("abs.y", aqua.UiDim{}.Pixels(win.y))
	win.div.SetAttr("min_w", aqua.UiDim{}.Pixels(int32(win.width)))
	win.div.SetAttr("min_h", aqua.UiDim{}.Pixels(int32(win.height)))

	// Absolutely positioned elements are positioned in screen space, so surfaces have to be moved along with their window.

	for _, surf := range win.surfs {
		surf.div.SetAttr("abs.x", aqua.UiDim{}.Pixels(win.x+surf.x))
		surf.div.SetAttr("abs.y", aqua.UiDim{}.Pixels(win.y+surf.y))
	}
}

func (s *State) set_win_anim(win *Win, anim bool) {
	win.anim = anim
	win.div.SetAttr("display_rect.anim", anim)

	for _, surf := range win.surfs {
		surf.div.SetAttr("display_rect.anim", anim)
	}
}

func (s *State) update_surfs(win *Win, wm_surfs []aqua.WmSurf) {
	for len(win.surfs) < len(wm_surfs) {
		surf := &Surf{div: win.div.AddDiv("")}

		surf.div.SetAttr("abs", true)
		surf.div.SetAttr("abs.anchor_x", float32(0))
		surf.div.SetAttr("abs.anchor_y", float32(0))
		surf.div.SetAttr("display_rect.anim", win.anim)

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

		surf.div.SetAttr("min_w", aqua.UiDim{}.Pixels(int32(wm_surf.XRes)))
		surf.div.SetAttr("min_h", aqua.UiDim{}.Pixels(int32(wm_surf.YRes)))
		surf.div.SetAttr("bg.wgpu_tex_view", s.surf_image(wm_surf).view.ToRaw())

		// Formats like XRGB8888 have padding instead of an alpha channel, which mustn't be interpreted as alpha.

		surf.div.SetAttr("bg.opaque", wm_surf.Opaque)
	}
}

func (s *State) surf_image(wm_surf aqua.WmSurf) *Image {
	if img, ok := s.images[wm_surf.RawImage]; ok {
		return img
	}

	format := wgpu.TextureFormat(wm_surf.Format)
	tex := s.dev.TextureFromVkImage(wm_surf.RawImage, wgpu.TextureUsageCopySrc|wgpu.TextureUsageTextureBinding, format, wm_surf.XRes, wm_surf.YRes)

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

	img := &Image{tex: &tex, view: view}
	s.images[wm_surf.RawImage] = img

	return img
}

func (s *State) raise_win(internal aqua.WmWin) {
	s.wins[internal].div.Move(nil, false)

	s.rem_from_win_order(internal)
	s.win_order = append(s.win_order, internal)
}

func (s *State) rem_from_win_order(internal aqua.WmWin) {
	if i := slices.Index(s.win_order, internal); i >= 0 {
		s.win_order = slices.Delete(s.win_order, i, i+1)
	}
}

func (s *State) focused_win() (aqua.WmWin, bool) {
	if len(s.win_order) == 0 {
		return 0, false
	}

	return s.win_order[len(s.win_order)-1], true
}

func (s *State) win_at(x, y int32) (internal aqua.WmWin, dx, dy int32, ok bool) {
	for _, internal := range slices.Backward(s.win_order) {
		win := s.wins[internal]

		dx, dy := x-win.x, y-win.y

		if dx >= 0 && dy >= 0 && dx < int32(win.width) && dy < int32(win.height) {
			return internal, dx, dy, true
		}
	}

	return internal, 0, 0, false
}
