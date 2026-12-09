// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"fmt"
	"image"
	"image/draw"
	"os"

	"obiw.ac/aqua"
)

const WP_PATH = "wp.jpg"

func init_wp(root *aqua.UiElem) {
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

	// TODO Fit and preserve aspect ratio.

	wp.SetAttr("min_w", aqua.UiDim{}.Full())
	wp.SetAttr("min_h", aqua.UiDim{}.Full())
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
