package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// Chassis colors. The faceplate stays dark like rack gear even when the
// desktop theme is light. The score paper stays cream on a dark music stand.
var (
	chassis   = color.NRGBA{R: 18, G: 16, B: 14, A: 255}
	face      = color.NRGBA{R: 32, G: 30, B: 28, A: 255}
	faceHi    = color.NRGBA{R: 52, G: 48, B: 44, A: 255}
	groove    = color.NRGBA{R: 10, G: 9, B: 8, A: 255}
	well      = color.NRGBA{R: 22, G: 20, B: 18, A: 255}
	wellRim   = color.NRGBA{R: 72, G: 64, B: 52, A: 255}
	keyWhite  = color.NRGBA{R: 236, G: 228, B: 210, A: 255}
	keyBlack  = color.NRGBA{R: 18, G: 16, B: 14, A: 255}
	keyDown   = color.NRGBA{R: 255, G: 176, B: 32, A: 255}
	silk      = color.NRGBA{R: 214, G: 206, B: 190, A: 255}
	silkDim   = color.NRGBA{R: 138, G: 132, B: 120, A: 255}
	lcdBg     = color.NRGBA{R: 22, G: 16, B: 6, A: 255}
	lcdFg     = color.NRGBA{R: 255, G: 176, B: 32, A: 255}
	lcdDim    = color.NRGBA{R: 120, G: 78, B: 12, A: 255}
	recRed    = color.NRGBA{R: 226, G: 48, B: 48, A: 255}
	recDim    = color.NRGBA{R: 72, G: 22, B: 22, A: 255}
	ledGreen  = color.NRGBA{R: 92, G: 214, B: 122, A: 255}
	screw     = color.NRGBA{R: 78, G: 80, B: 84, A: 255}
	screwSlot = color.NRGBA{R: 28, G: 28, B: 30, A: 255}
)

func (a *App) drawChassis(gtx layout.Context) {
	paint.Fill(gtx.Ops, chassis)
	w := gtx.Constraints.Max.X
	h := gtx.Constraints.Max.Y
	ear := gtx.Dp(16)
	paint.FillShape(gtx.Ops, face, clip.Rect{Max: image.Pt(ear, h)}.Op())
	paint.FillShape(gtx.Ops, face, clip.Rect{Min: image.Pt(w-ear, 0), Max: image.Pt(w, h)}.Op())
	paint.FillShape(gtx.Ops, groove, clip.Rect{Min: image.Pt(ear, 0), Max: image.Pt(ear+1, h)}.Op())
	paint.FillShape(gtx.Ops, groove, clip.Rect{Min: image.Pt(w-ear-1, 0), Max: image.Pt(w-ear, h)}.Op())
	a.drawScrew(gtx, ear/2, gtx.Dp(18))
	a.drawScrew(gtx, ear/2, h-gtx.Dp(18))
	a.drawScrew(gtx, w-ear/2, gtx.Dp(18))
	a.drawScrew(gtx, w-ear/2, h-gtx.Dp(18))
}

func (a *App) drawScrew(gtx layout.Context, cx, cy int) {
	r := gtx.Dp(5)
	defer clip.Ellipse{Min: image.Pt(cx-r, cy-r), Max: image.Pt(cx+r, cy+r)}.Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, screw)
	slot := clip.Rect{Min: image.Pt(cx-r+2, cy-1), Max: image.Pt(cx+r-2, cy+1)}.Push(gtx.Ops)
	paint.Fill(gtx.Ops, screwSlot)
	slot.Pop()
}

func (a *App) drawLED(gtx layout.Context, on bool, onColor, offColor color.NRGBA) layout.Dimensions {
	d := gtx.Dp(9)
	defer clip.Ellipse{Max: image.Pt(d, d)}.Push(gtx.Ops).Pop()
	if on {
		paint.Fill(gtx.Ops, onColor)
	} else {
		paint.Fill(gtx.Ops, offColor)
	}
	return layout.Dimensions{Size: image.Pt(d, d)}
}

func (a *App) silkLabel(txt string, size unit.Sp, col color.NRGBA) material.LabelStyle {
	l := material.Label(a.th, size, txt)
	l.Color = col
	l.Font.Weight = font.Medium
	return l
}

func (a *App) lcd(gtx layout.Context, caption, value string) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.silkLabel(caption, 10, silkDim).Layout(gtx)
		}),
		layout.Rigid(spacerH(3)),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Background{}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					defer clip.Rect{Max: gtx.Constraints.Min}.Push(gtx.Ops).Pop()
					paint.Fill(gtx.Ops, lcdBg)
					return layout.Dimensions{Size: gtx.Constraints.Min}
				},
				func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 4, Bottom: 3, Left: 10, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						l := material.Label(a.th, 18, value)
						l.Color = lcdFg
						l.Font.Typeface = "Go Mono"
						l.Font.Weight = font.Bold
						l.Alignment = text.Middle
						return l.Layout(gtx)
					})
				},
			)
		}),
	)
}

func (a *App) gearButton(gtx layout.Context, btn *widget.Clickable, label string, active bool, led color.NRGBA) layout.Dimensions {
	return btn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		macro := op.Record(gtx.Ops)
		dims := layout.Inset{Top: 7, Bottom: 6, Left: 10, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					on := led
					if led.A == 0 {
						on = a.theme.Accent
					}
					off := color.NRGBA{R: on.R / 4, G: on.G / 4, B: on.B / 4, A: 255}
					return a.drawLED(gtx, active, on, off)
				}),
				layout.Rigid(spacer(6)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					col := silk
					if !active {
						col = silkDim
					}
					l := a.silkLabel(label, 12, col)
					l.Font.Weight = font.Bold
					return l.Layout(gtx)
				}),
			)
		})
		call := macro.Stop()

		bg := faceHi
		if btn.Hovered() || btn.Pressed() {
			bg = color.NRGBA{R: 58, G: 62, B: 70, A: 255}
		}
		if active {
			bg = color.NRGBA{R: 40, G: 36, B: 28, A: 255}
		}
		stack := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
		paint.Fill(gtx.Ops, bg)
		// top highlight and bottom shadow, like a rubber panel key
		paint.FillShape(gtx.Ops, color.NRGBA{R: 255, G: 255, B: 255, A: 28}, clip.Rect{Max: image.Pt(dims.Size.X, 1)}.Op())
		paint.FillShape(gtx.Ops, groove, clip.Rect{Min: image.Pt(0, dims.Size.Y-1), Max: dims.Size}.Op())
		stack.Pop()
		call.Add(gtx.Ops)
		return dims
	})
}

func spacerH(dp float32) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Spacer{Height: unit.Dp(dp)}.Layout(gtx)
	}
}

// keybed draws the C2–G4 span of a 32-key controller. Held notes light amber.
func (a *App) keybed(gtx layout.Context) layout.Dimensions {
	h := gtx.Dp(62)
	w := gtx.Constraints.Max.X
	if w < 1 {
		w = 1
	}
	paint.FillShape(gtx.Ops, face, clip.Rect{Max: image.Pt(w, h)}.Op())
	paint.FillShape(gtx.Ops, faceHi, clip.Rect{Max: image.Pt(w, 1)}.Op())
	paint.FillShape(gtx.Ops, groove, clip.Rect{Min: image.Pt(0, h-1), Max: image.Pt(w, h)}.Op())

	const lo, hi = 36, 67 // C2–G4, 32 keys
	whites := 0
	for n := lo; n <= hi; n++ {
		if isWhite(n) {
			whites++
		}
	}
	pad := gtx.Dp(8)
	top := gtx.Dp(8)
	bottom := h - gtx.Dp(7)
	inner := w - pad*2
	if inner < whites*4 {
		inner = whites * 4
	}
	ww := inner / whites
	if ww < 4 {
		ww = 4
	}

	whiteX := func(i int) int { return pad + i*inner/whites }
	xOfWhite := map[int]int{}
	wi := 0
	for n := lo; n <= hi; n++ {
		if !isWhite(n) {
			continue
		}
		x0, x1 := whiteX(wi), whiteX(wi+1)
		xOfWhite[n] = x0
		col := keyWhite
		if a.cap.Held(n) {
			col = keyDown
		}
		paint.FillShape(gtx.Ops, col, clip.Rect{Min: image.Pt(x0+1, top), Max: image.Pt(x1-1, bottom)}.Op())
		paint.FillShape(gtx.Ops, groove, clip.Rect{Min: image.Pt(x0, top), Max: image.Pt(x0+1, bottom)}.Op())
		wi++
	}

	bw := ww * 3 / 5
	bh := (bottom - top) * 3 / 5
	for n := lo; n <= hi; n++ {
		if isWhite(n) {
			continue
		}
		prev := n - 1
		x0, ok := xOfWhite[prev]
		if !ok {
			continue
		}
		next := x0 + ww
		if i, ok := xOfWhite[n+1]; ok {
			next = i
		}
		x := (x0+next)/2 - bw/2
		col := keyBlack
		if a.cap.Held(n) {
			col = keyDown
		}
		paint.FillShape(gtx.Ops, col, clip.Rect{Min: image.Pt(x, top), Max: image.Pt(x+bw, top+bh)}.Op())
		paint.FillShape(gtx.Ops, faceHi, clip.Rect{Min: image.Pt(x, top), Max: image.Pt(x+bw, top+1)}.Op())
	}
	return layout.Dimensions{Size: image.Pt(w, h)}
}

func isWhite(note int) bool {
	switch note % 12 {
	case 1, 3, 6, 8, 10:
		return false
	default:
		return true
	}
}
