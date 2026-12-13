// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"fmt"
	"image"
	"image/draw"
	"os"

	aqua "github.com/inobulles/aqua/lib/bindings/go"
)

const WP_PATH = "wp.jpg"

type Wp struct {
	div          *aqua.UiElem
	x_res, y_res uint32
}

func init_wp(root *aqua.UiElem) *Wp {
	rgba := load_wp(WP_PATH)
	wp := root.AddDiv("")

	wp.SetAttr("bg", aqua.UiRaster{
		XRes: uint32(rgba.Bounds().Dx()),
		YRes: uint32(rgba.Bounds().Dy()),
		Data: rgba.Pix,
	})

	wp.SetAttr("corner_radius", float32(0))
	wp.SetAttr("shadow", float32(0))

	wp.SetAttr("abs", true)
	wp.SetAttr("abs.x", aqua.UiDim{}.ParentFrac(0.5))
	wp.SetAttr("abs.y", aqua.UiDim{}.ParentFrac(0.5))

	wp.SetAttr("min_w", aqua.UiDim{}.Full())
	wp.SetAttr("min_h", aqua.UiDim{}.Full())

	return &Wp{
		div:   wp,
		x_res: uint32(rgba.Bounds().Dx()),
		y_res: uint32(rgba.Bounds().Dy()),
	}
}

func (wp *Wp) fit(x_res, y_res uint32) {
	if wp.x_res == 0 || wp.y_res == 0 || x_res == 0 || y_res == 0 {
		return
	}

	wp_aspect := float64(wp.x_res) / float64(wp.y_res)
	aspect := float64(x_res) / float64(y_res)

	if wp_aspect > aspect {
		wp.div.SetAttr("min_w", aqua.UiDim{}.ParentFrac(wp_aspect/aspect))
		wp.div.SetAttr("min_h", aqua.UiDim{}.Full())
	} else {
		wp.div.SetAttr("min_w", aqua.UiDim{}.Full())
		wp.div.SetAttr("min_h", aqua.UiDim{}.ParentFrac(aspect/wp_aspect))
	}
}

func load_wp(path string) *image.RGBA {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		fmt.Printf("Couldn't decode wallpaper \"%s\": %v\n", path, err)
		return nil
	}

	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)

	return rgba
}
