package engrave

import (
	"image/color"

	"github.com/sfeldma/notewiz/internal/score"
)

type Kind int

const (
	OpLine Kind = iota
	OpRect
	OpGlyph
	OpBrace
)

type Op struct {
	Kind   Kind
	X1, Y1 float64
	X2, Y2 float64
	W      float64
	R      rune
	Size   float64
	Color  color.NRGBA
}

type System struct {
	Y       float64
	Height  float64
	CursorX float64
}

type Layout struct {
	Width   float64
	Height  float64
	Staff   float64
	Ops     []Op
	Systems []System
	CursorY float64
}

type Options struct {
	Width      float64
	Staff      float64
	Cursor     int
	ShowCursor bool
	Ink        color.NRGBA
	Paper      color.NRGBA
	Accent     color.NRGBA
}

var (
	inkBlack = color.NRGBA{R: 20, G: 18, B: 16, A: 255}
	paper    = color.NRGBA{R: 252, G: 250, B: 244, A: 255}
)

func LayoutScore(sc score.Score, opt Options) Layout {
	if opt.Staff <= 0 {
		opt.Staff = 9
	}
	if opt.Width <= 0 {
		opt.Width = 1100
	}
	if opt.Ink.A == 0 {
		opt.Ink = inkBlack
	}
	if opt.Paper.A == 0 {
		opt.Paper = paper
	}
	if opt.Accent.A == 0 {
		opt.Accent = color.NRGBA{R: 125, G: 130, B: 217, A: 255}
	}

	sp := opt.Staff
	marginX := sp * 3
	marginY := sp * 4
	sysH := sp * 22
	header := sp * 9

	lay := Layout{Width: opt.Width, Staff: sp, Height: marginY}
	bar := score.BarTicks(sc.Beats, sc.BeatUnit)

	measures := sc.Measures
	if len(measures) == 0 {
		measures = []score.Measure{{Index: 0,
			Treble: []score.Event{{Rest: true, Dur: bar}},
			Bass:   []score.Event{{Rest: true, Dur: bar}},
		}}
	}

	i := 0
	for i < len(measures) {
		sysTop := lay.Height
		trebleTop := sysTop + marginY
		bassTop := trebleTop + sp*10
		lay.Ops = append(lay.Ops, Op{Kind: OpRect, X1: sp, Y1: sysTop + sp, X2: opt.Width - sp, Y2: sysTop + sysH + marginY - sp, Color: opt.Paper})

		drawStaff(&lay, marginX, opt.Width-marginX, trebleTop, sp, opt.Ink)
		drawStaff(&lay, marginX, opt.Width-marginX, bassTop, sp, opt.Ink)
		// grand-staff bar at the left
		lay.Ops = append(lay.Ops, Op{Kind: OpLine, X1: marginX, Y1: trebleTop, X2: marginX, Y2: bassTop + 4*sp, W: sp * 0.18, Color: opt.Ink})
		lay.Ops = append(lay.Ops, Op{Kind: OpBrace, X1: marginX - sp*2.2, Y1: trebleTop, X2: marginX - sp*0.4, Y2: bassTop + 4*sp, Color: opt.Ink, Size: 4 * sp})

		fontSize := 4 * sp
		// G clef sits on the G line, second from the bottom.
		lay.Ops = append(lay.Ops, Op{Kind: OpGlyph, X1: marginX + sp*0.4, Y1: trebleTop + 3*sp, R: GClef, Size: fontSize, Color: opt.Ink})
		// F clef sits on the F line, second from the top.
		lay.Ops = append(lay.Ops, Op{Kind: OpGlyph, X1: marginX + sp*0.4, Y1: bassTop + sp, R: FClef, Size: fontSize, Color: opt.Ink})

		hx := marginX + header
		drawMeter(&lay, hx, trebleTop, sc.Beats, sc.BeatUnit, sp, opt.Ink)
		drawMeter(&lay, hx, bassTop, sc.Beats, sc.BeatUnit, sp, opt.Ink)
		x := hx + sp*4.2
		sysStartX := x
		avail := opt.Width - marginX - sysStartX

		start := i
		natural := 0.0
		for i < len(measures) {
			mw := measureWidth(measures[i], sp)
			if natural+mw > avail && i > start {
				break
			}
			natural += mw
			i++
		}
		count := i - start
		scale := 1.0
		if natural > 0 && count > 0 {
			scale = avail / natural
			if scale < 1 {
				scale = 1
			}
			// Keep the last system from stretching a single leftover bar
			// into a huge empty measure.
			if i == len(measures) && scale > 1.35 {
				scale = 1.35
			}
		}

		cursorX := -1.0
		mx := sysStartX
		for j := 0; j < count; j++ {
			m := measures[start+j]
			mw := measureWidth(m, sp) * scale
			drawMeasure(&lay, m, mx, mw, trebleTop, bassTop, sp, opt, bar)
			if opt.ShowCursor {
				rel := opt.Cursor - m.Index*bar
				if rel >= 0 && rel <= bar {
					cursorX = mx + (mw-sp)*float64(rel)/float64(bar) + sp*0.4
				}
			}
			mx += mw
		}
		x = mx
		// closing barline
		lay.Ops = append(lay.Ops, Op{Kind: OpLine, X1: x, Y1: trebleTop, X2: x, Y2: bassTop + 4*sp, W: sp * 0.16, Color: opt.Ink})
		if cursorX >= 0 {
			lay.Ops = append(lay.Ops, Op{Kind: OpLine, X1: cursorX, Y1: trebleTop - sp, X2: cursorX, Y2: bassTop + 5*sp, W: sp * 0.18, Color: opt.Accent})
			lay.CursorY = trebleTop
		}
		lay.Systems = append(lay.Systems, System{Y: sysTop, Height: sysH + marginY, CursorX: cursorX})
		lay.Height += sysH + marginY
	}
	lay.Height += marginY
	return lay
}

func drawStaff(lay *Layout, x1, x2, top, sp float64, ink color.NRGBA) {
	for i := 0; i < 5; i++ {
		y := top + float64(i)*sp
		lay.Ops = append(lay.Ops, Op{Kind: OpLine, X1: x1, Y1: y, X2: x2, Y2: y, W: sp * 0.13, Color: ink})
	}
}

func drawMeter(lay *Layout, x, top float64, beats, unit int, sp float64, ink color.NRGBA) {
	size := 4 * sp
	// SMuFL time-signature digits sit on the baseline and occupy the two
	// staff spaces above it, so the upper digit rests on the middle line
	// and the lower digit rests on the bottom line.
	drawDigits(lay, x, top+2*sp, beats, size, ink)
	drawDigits(lay, x, top+4*sp, unit, size, ink)
}

func drawDigits(lay *Layout, x, baseline float64, n int, size float64, ink color.NRGBA) {
	if n >= 10 {
		lay.Ops = append(lay.Ops, Op{Kind: OpGlyph, X1: x, Y1: baseline, R: TimeSigDigit(n / 10), Size: size, Color: ink})
		x += size * 0.45
		n = n % 10
	}
	lay.Ops = append(lay.Ops, Op{Kind: OpGlyph, X1: x, Y1: baseline, R: TimeSigDigit(n), Size: size, Color: ink})
}

func measureWidth(m score.Measure, sp float64) float64 {
	n := len(m.Treble)
	if len(m.Bass) > n {
		n = len(m.Bass)
	}
	if n < 4 {
		n = 4
	}
	w := float64(n)*sp*2.2 + sp*2.4
	min := sp * 14
	if w < min {
		return min
	}
	return w
}

func drawMeasure(lay *Layout, m score.Measure, x, w, trebleTop, bassTop, sp float64, opt Options, bar int) {
	ink := opt.Ink
	lay.Ops = append(lay.Ops, Op{Kind: OpLine, X1: x, Y1: trebleTop, X2: x, Y2: bassTop + 4*sp, W: sp * 0.12, Color: ink})
	if m.Index%1 == 0 {
		// measure number above the staff
		// drawn as ordinary digits by the rasterizer via glyph? skip: keep SMuFL only
	}
	placeEvents(lay, m.Treble, score.Treble, x, w, trebleTop, sp, ink, bar)
	placeEvents(lay, m.Bass, score.Bass, x, w, bassTop, sp, ink, bar)
}

func placeEvents(lay *Layout, evs []score.Event, kind score.StaffKind, x, w, top, sp float64, ink color.NRGBA, bar int) {
	fontSize := 4 * sp
	usable := w - sp*1.4
	type placed struct {
		ev    score.Event
		x     float64
		up    bool
		beam  int
		stemX float64
		stemY float64
	}
	var notes []placed
	beamID := 0
	lastBeamTick := -99
	for _, ev := range evs {
		px := x + sp*0.8 + usable*float64(ev.Start)/float64(bar)
		if ev.Rest {
			ry := top + 2*sp
			if ev.Dur >= 16 {
				ry = top + sp
			}
			lay.Ops = append(lay.Ops, Op{Kind: OpGlyph, X1: px, Y1: ry, R: RestGlyph(ev.Dur), Size: fontSize, Color: ink})
			sym := score.SymbolFor(ev.Dur)
			if sym.Dots > 0 {
				lay.Ops = append(lay.Ops, Op{Kind: OpGlyph, X1: px + sp*1.6, Y1: ry, R: AugmentationDot, Size: fontSize, Color: ink})
			}
			continue
		}
		avg := 0
		for _, p := range ev.Pitches {
			avg += score.StaffSteps(kind, p)
		}
		if len(ev.Pitches) > 0 {
			avg /= len(ev.Pitches)
		}
		up := avg < 4
		sym := score.SymbolFor(ev.Dur)
		head := Notehead(sym.Hollow, sym.Whole)

		// accidentals, then heads from low to high
		accX := px - sp*1.3
		for _, p := range ev.Pitches {
			steps := score.StaffSteps(kind, p)
			ny := noteY(top, sp, steps)
			drawLedgers(lay, px, ny, top, sp, steps, ink)
			if score.Accidental(p) == score.Sharp {
				lay.Ops = append(lay.Ops, Op{Kind: OpGlyph, X1: accX, Y1: ny, R: AccidentalSharp, Size: fontSize, Color: ink})
				accX -= sp * 0.9
			}
			lay.Ops = append(lay.Ops, Op{Kind: OpGlyph, X1: px, Y1: ny, R: head, Size: fontSize, Color: ink})
			if sym.Dots > 0 {
				lay.Ops = append(lay.Ops, Op{Kind: OpGlyph, X1: px + sp*1.5, Y1: ny - sp*0.5, R: AugmentationDot, Size: fontSize, Color: ink})
			}
		}

		stemX := px + sp*1.15
		if !up {
			stemX = px + sp*0.12
		}
		lowY := noteY(top, sp, score.StaffSteps(kind, ev.Pitches[0]))
		highY := noteY(top, sp, score.StaffSteps(kind, ev.Pitches[len(ev.Pitches)-1]))
		var stemFrom, stemTo float64
		if up {
			stemFrom = lowY
			stemTo = highY - 3.5*sp
			if stemTo > top-sp {
				// keep stems from colliding with the staff too aggressively
			}
		} else {
			stemFrom = highY
			stemTo = lowY + 3.5*sp
		}
		if !sym.Whole {
			lay.Ops = append(lay.Ops, Op{Kind: OpLine, X1: stemX, Y1: stemFrom, X2: stemX, Y2: stemTo, W: sp * 0.14, Color: ink})
		}

		b := 0
		if sym.Flags > 0 && !ev.TieIn {
			if ev.Start-lastBeamTick <= 2 && ev.Start/2 == (ev.Start-1)/2 || (lastBeamTick >= 0 && ev.Start-lastBeamTick <= 2) {
				b = beamID
			} else {
				beamID++
				b = beamID
			}
			lastBeamTick = ev.Start
		} else {
			lastBeamTick = -99
		}
		notes = append(notes, placed{ev: ev, x: px, up: up, beam: b, stemX: stemX, stemY: stemTo})

		if ev.TieOut {
			ty := (lowY + highY) / 2
			lay.Ops = append(lay.Ops, Op{Kind: OpLine, X1: px + sp*0.4, Y1: ty + sp*0.7, X2: px + sp*2.4, Y2: ty + sp*0.7, W: sp * 0.12, Color: ink})
		}
	}

	// flags or beams
	groups := map[int][]placed{}
	for _, n := range notes {
		sym := score.SymbolFor(n.ev.Dur)
		if sym.Flags == 0 || n.ev.Rest {
			continue
		}
		groups[n.beam] = append(groups[n.beam], n)
	}
	for _, g := range groups {
		if len(g) >= 2 {
			y := g[0].stemY
			for _, n := range g[1:] {
				if g[0].up {
					if n.stemY < y {
						y = n.stemY
					}
				} else if n.stemY > y {
					y = n.stemY
				}
			}
			for _, n := range g {
				lay.Ops = append(lay.Ops, Op{Kind: OpLine, X1: n.stemX, Y1: n.stemY, X2: n.stemX, Y2: y, W: sp * 0.14, Color: ink})
			}
			lay.Ops = append(lay.Ops, Op{Kind: OpLine, X1: g[0].stemX, Y1: y, X2: g[len(g)-1].stemX, Y2: y, W: sp * 0.5, Color: ink})
			continue
		}
		n := g[0]
		sym := score.SymbolFor(n.ev.Dur)
		lay.Ops = append(lay.Ops, Op{Kind: OpGlyph, X1: n.stemX, Y1: n.stemY, R: FlagGlyph(sym.Flags, n.up), Size: fontSize, Color: ink})
	}
}

func noteY(top, sp float64, steps int) float64 {
	bottom := top + 4*sp
	return bottom - float64(steps)*sp/2
}

func drawLedgers(lay *Layout, x, ny, top, sp float64, steps int, ink color.NRGBA) {
	for s := -2; s >= steps && s >= -8; s -= 2 {
		y := noteY(top, sp, s)
		lay.Ops = append(lay.Ops, Op{Kind: OpLine, X1: x - sp*0.4, Y1: y, X2: x + sp*1.6, Y2: y, W: sp * 0.13, Color: ink})
	}
	for s := 10; s <= steps && s <= 16; s += 2 {
		y := noteY(top, sp, s)
		lay.Ops = append(lay.Ops, Op{Kind: OpLine, X1: x - sp*0.4, Y1: y, X2: x + sp*1.6, Y2: y, W: sp * 0.13, Color: ink})
	}
	_ = ny
}
