package raster

/*
#cgo pkg-config: freetype2
#include "ft.h"
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"unsafe"

	"github.com/sfeldma/notewiz/assets"
	"github.com/sfeldma/notewiz/internal/engrave"
)

type FaceCache struct {
	ft *C.nw_ft
}

func NewFaceCache() (*FaceCache, error) {
	var ft *C.nw_ft
	if len(assets.Bravura) == 0 {
		return nil, fmt.Errorf("Bravura font is missing")
	}
	ptr := (*C.uchar)(unsafe.Pointer(&assets.Bravura[0]))
	if C.nw_ft_open(&ft, ptr, C.int(len(assets.Bravura))) != 0 {
		return nil, fmt.Errorf("cannot load Bravura")
	}
	return &FaceCache{ft: ft}, nil
}

func (c *FaceCache) Close() {
	if c != nil && c.ft != nil {
		C.nw_ft_close(c.ft)
		c.ft = nil
	}
}

func Render(lay engrave.Layout, bg color.NRGBA) (*image.RGBA, error) {
	cache, err := NewFaceCache()
	if err != nil {
		return nil, err
	}
	defer cache.Close()

	w := int(math.Ceil(lay.Width))
	h := int(math.Ceil(lay.Height))
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: bg}, image.Point{}, draw.Src)

	for _, op := range lay.Ops {
		switch op.Kind {
		case engrave.OpRect:
			fillRect(img, op.X1, op.Y1, op.X2, op.Y2, op.Color)
		case engrave.OpLine:
			strokeLine(img, op.X1, op.Y1, op.X2, op.Y2, op.W, op.Color)
		case engrave.OpGlyph:
			cache.drawGlyph(img, op)
		case engrave.OpBrace:
			drawBrace(img, op)
		}
	}
	return img, nil
}

func (c *FaceCache) drawGlyph(dst *image.RGBA, op engrave.Op) {
	var bitmap *C.uchar
	var width, height, left, top, pitch C.int
	px := int(op.Size + 0.5)
	if px < 1 {
		px = 1
	}
	if C.nw_ft_glyph(c.ft, C.uint(op.R), C.int(px), &bitmap, &width, &height, &left, &top, &pitch) != 0 {
		return
	}
	if bitmap == nil || width <= 0 || height <= 0 {
		return
	}
	src := unsafe.Slice((*byte)(unsafe.Pointer(bitmap)), int(pitch)*int(height))
	x0 := int(op.X1+0.5) + int(left)
	y0 := int(op.Y1+0.5) - int(top)
	for row := 0; row < int(height); row++ {
		for col := 0; col < int(width); col++ {
			a := src[row*int(pitch)+col]
			if a == 0 {
				continue
			}
			x := x0 + col
			y := y0 + row
			if !image.Pt(x, y).In(dst.Bounds()) {
				continue
			}
			dst.SetRGBA(x, y, blend(dst.RGBAAt(x, y), op.Color, a))
		}
	}
}

func blend(dst color.RGBA, src color.NRGBA, a uint8) color.RGBA {
	sa := uint16(a)
	ia := 255 - sa
	return color.RGBA{
		R: uint8((uint16(src.R)*sa + uint16(dst.R)*ia) / 255),
		G: uint8((uint16(src.G)*sa + uint16(dst.G)*ia) / 255),
		B: uint8((uint16(src.B)*sa + uint16(dst.B)*ia) / 255),
		A: 255,
	}
}

func fillRect(img *image.RGBA, x1, y1, x2, y2 float64, c color.NRGBA) {
	r := image.Rect(int(x1), int(y1), int(x2)+1, int(y2)+1).Intersect(img.Bounds())
	draw.Draw(img, r, &image.Uniform{C: c}, image.Point{}, draw.Src)
}

func strokeLine(img *image.RGBA, x1, y1, x2, y2, w float64, c color.NRGBA) {
	if w < 1 {
		w = 1
	}
	dx := x2 - x1
	dy := y2 - y1
	steps := int(math.Hypot(dx, dy)) + 1
	hw := w / 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := x1 + dx*t
		y := y1 + dy*t
		fillRect(img, x-hw, y-hw, x+hw, y+hw, c)
	}
}

func drawBrace(img *image.RGBA, op engrave.Op) {
	xRight := op.X2
	xLeft := op.X1
	y0 := op.Y1
	y1 := op.Y2
	w := math.Max(1.6, (op.X2-op.X1)*0.18)
	steps := int((y1-y0)*2) + 8
	prevX, prevY := xRight, y0
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		y := y0 + (y1-y0)*t
		var u float64
		if t < 0.5 {
			u = t * 2
		} else {
			u = (t - 0.5) * 2
		}
		bulge := math.Sin(u * math.Pi)
		x := xRight - (xRight-xLeft)*bulge
		strokeLine(img, prevX, prevY, x, y, w, op.Color)
		prevX, prevY = x, y
	}
}
