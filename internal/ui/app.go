package ui

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"time"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/sfeldma/notewiz/internal/alsamidi"
	"github.com/sfeldma/notewiz/internal/engrave"
	"github.com/sfeldma/notewiz/internal/midi"
	"github.com/sfeldma/notewiz/internal/raster"
	"github.com/sfeldma/notewiz/internal/score"
	"github.com/sfeldma/notewiz/internal/theme"
)

type App struct {
	theme   theme.Theme
	th      *material.Theme
	seq     *alsamidi.Seq
	ports   []alsamidi.Port
	port    alsamidi.Port
	hasPort bool
	status  string
	err     string

	cap     *score.Capture
	follow  bool
	help    bool
	zoom    float64
	scrollY float32
	demo    bool

	scoreImg   *image.RGBA
	imgOp      paint.ImageOp
	imgVer     int
	lastCursor int
	lastW      int
	layH       float64

	recordBtn  widget.Clickable
	clearBtn   widget.Clickable
	followBtn  widget.Clickable
	refreshBtn widget.Clickable
	bpmDown    widget.Clickable
	bpmUp      widget.Clickable
	meterBtn   widget.Clickable
	portBtns   []widget.Clickable
	helpBtn    widget.Clickable
	list       layout.List
}

func Run(demo bool, portID string) error {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Notewiz"), app.Size(unit.Dp(1180), unit.Dp(820)))
		a, err := newApp(demo, portID)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := a.loop(w); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
	return nil
}

func newApp(demo bool, portID string) (*App, error) {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	a := &App{
		theme:  theme.Load(),
		th:     th,
		cap:    score.NewCapture(),
		follow: true,
		zoom:   1,
		demo:   demo,
		list:   layout.List{Axis: layout.Vertical},
	}
	a.th.Palette.Bg = a.theme.Background
	a.th.Palette.Fg = a.theme.Foreground
	a.th.Palette.ContrastBg = a.theme.Accent
	a.th.Palette.ContrastFg = contrastOn(a.theme.Accent)

	if demo {
		a.status = "Demo score"
		return a, nil
	}

	seq, err := alsamidi.Open()
	if err != nil {
		a.err = err.Error()
		a.status = "No MIDI"
		return a, nil
	}
	a.seq = seq
	a.refreshPorts()
	if portID != "" {
		a.connectID(portID)
	}
	go a.midiLoop()
	return a, nil
}

func (a *App) connectID(id string) {
	for _, p := range a.ports {
		if p.ID() == id {
			if err := a.seq.Connect(p); err != nil {
				a.err = err.Error()
				return
			}
			a.port = p
			a.hasPort = true
			a.err = ""
			a.status = "Listening · shared with other apps"
			return
		}
	}
	a.err = "MIDI port " + id + " is not available"
}

func (a *App) refreshPorts() {
	if a.seq == nil {
		return
	}
	ports, err := a.seq.List()
	if err != nil {
		a.err = err.Error()
		return
	}
	a.ports = ports
	a.portBtns = make([]widget.Clickable, len(ports))
	if p, ok := midi.Prefer(ports); ok {
		if err := a.seq.Connect(p); err != nil {
			a.err = err.Error()
			a.hasPort = false
			a.status = "MIDI idle"
			return
		}
		a.port = p
		a.hasPort = true
		a.err = ""
		a.status = "Listening · shared with other apps"
	} else {
		a.hasPort = false
		a.status = "No MIDI sources"
		a.err = "Plug in a keyboard, then press Refresh."
	}
}

func (a *App) midiLoop() {
	for {
		if a.seq == nil {
			return
		}
		ev, ok, err := a.seq.Read(40)
		if err != nil {
			a.err = err.Error()
			time.Sleep(200 * time.Millisecond)
			continue
		}
		if !ok {
			continue
		}
		now := time.Now()
		if ev.On {
			a.cap.NoteOn(ev.Note, now)
		} else {
			a.cap.NoteOff(ev.Note, now)
		}
	}
}

func (a *App) loop(w *app.Window) error {
	var ops op.Ops
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	go func() {
		for range ticker.C {
			w.Invalidate()
		}
	}()

	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			if a.seq != nil {
				a.seq.Close()
			}
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			a.handleKeys(gtx)
			a.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (a *App) handleKeys(gtx layout.Context) {
	for {
		ev, ok := gtx.Event(
			key.Filter{Name: key.NameSpace},
			key.Filter{Name: "R"},
			key.Filter{Name: "C"},
			key.Filter{Name: "F"},
			key.Filter{Name: "Q"},
			key.Filter{Name: "?"},
			key.Filter{Name: "H"},
			key.Filter{Name: key.NameEscape},
			key.Filter{Name: "+"},
			key.Filter{Name: "="},
			key.Filter{Name: "-"},
			key.Filter{Name: key.NameReturn},
		)
		if !ok {
			break
		}
		ke, ok := ev.(key.Event)
		if !ok || ke.State != key.Press {
			continue
		}
		switch ke.Name {
		case key.NameSpace, "R":
			a.cap.Toggle()
		case "C":
			a.cap.Clear()
		case "F":
			a.follow = !a.follow
		case "Q":
			os.Exit(0)
		case "?", "H":
			a.help = !a.help
		case key.NameEscape:
			a.help = false
		case "+", "=":
			a.zoom = min(2.0, a.zoom+0.1)
			a.imgVer = -1
		case "-":
			a.zoom = max(0.6, a.zoom-0.1)
			a.imgVer = -1
		}
	}
	event.Op(gtx.Ops, a)
}

func (a *App) layout(gtx layout.Context) layout.Dimensions {
	paint.Fill(gtx.Ops, a.theme.Background)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(a.toolbar),
		layout.Rigid(a.portRow),
		layout.Flexed(1, a.scoreView),
		layout.Rigid(a.statusBar),
	)
}

// clickThen runs the handler before the button is drawn. Gio's button layout
// consumes the click, so checking afterward never sees it.
func clickThen(gtx layout.Context, btn *widget.Clickable, fn func()) {
	if btn.Clicked(gtx) {
		fn()
	}
}

func (a *App) toolbar(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Top: 10, Bottom: 8, Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		rec := "Record"
		if a.cap.Recording() {
			rec = "Pause"
		}
		follow := "Follow"
		if a.follow {
			follow = "Following"
		}
		clickThen(gtx, &a.recordBtn, a.cap.Toggle)
		clickThen(gtx, &a.clearBtn, func() {
			a.cap.Clear()
			a.imgVer = -1
		})
		clickThen(gtx, &a.followBtn, func() { a.follow = !a.follow })
		clickThen(gtx, &a.bpmDown, func() {
			a.cap.SetTempo(a.cap.Tempo() - 4)
			a.imgVer = -1
		})
		clickThen(gtx, &a.bpmUp, func() {
			a.cap.SetTempo(a.cap.Tempo() + 4)
			a.imgVer = -1
		})
		clickThen(gtx, &a.meterBtn, func() {
			beats, _ := a.cap.Meter()
			if beats == 4 {
				a.cap.SetMeter(3, 4)
			} else {
				a.cap.SetMeter(4, 4)
			}
			a.imgVer = -1
		})
		clickThen(gtx, &a.refreshBtn, a.refreshPorts)
		clickThen(gtx, &a.helpBtn, func() { a.help = !a.help })
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(material.H6(a.th, "Notewiz").Layout),
			layout.Rigid(spacer(16)),
			layout.Rigid(a.button(&a.recordBtn, rec, true).Layout),
			layout.Rigid(spacer(8)),
			layout.Rigid(a.button(&a.clearBtn, "Clear", false).Layout),
			layout.Rigid(spacer(8)),
			layout.Rigid(a.button(&a.followBtn, follow, a.follow).Layout),
			layout.Rigid(spacer(16)),
			layout.Rigid(a.button(&a.bpmDown, "−", false).Layout),
			layout.Rigid(spacer(6)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := material.Body1(a.th, fmt.Sprintf("%.0f BPM", a.cap.Tempo()))
				l.Color = a.theme.Foreground
				return l.Layout(gtx)
			}),
			layout.Rigid(spacer(6)),
			layout.Rigid(a.button(&a.bpmUp, "+", false).Layout),
			layout.Rigid(spacer(12)),
			layout.Rigid(a.button(&a.meterBtn, a.cap.MeterLabel(), false).Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Min} }),
			layout.Rigid(a.button(&a.refreshBtn, "Refresh MIDI", false).Layout),
			layout.Rigid(spacer(8)),
			layout.Rigid(a.button(&a.helpBtn, "?", false).Layout),
		)
	})
}

func (a *App) portRow(gtx layout.Context) layout.Dimensions {
	if a.demo {
		return layout.Dimensions{}
	}
	return layout.Inset{Left: 12, Right: 12, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := material.Body2(a.th, "MIDI")
				l.Color = a.theme.Muted
				return l.Layout(gtx)
			}),
			layout.Rigid(spacer(10)),
		}
		for i, p := range a.ports {
			i, p := i, p
			clickThen(gtx, &a.portBtns[i], func() {
				if a.seq == nil {
					return
				}
				if err := a.seq.Connect(p); err != nil {
					a.err = err.Error()
					return
				}
				a.port = p
				a.hasPort = true
				a.err = ""
				a.status = "Listening · shared with other apps"
			})
			active := a.hasPort && p.ID() == a.port.ID()
			children = append(children,
				layout.Rigid(a.button(&a.portBtns[i], p.Label(), active).Layout),
				layout.Rigid(spacer(6)),
			)
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
	})
}

func (a *App) scoreView(gtx layout.Context) layout.Dimensions {
	sc := a.currentScore()
	staff := 9 * a.zoom
	width := float64(gtx.Constraints.Max.X)
	if width < 400 {
		width = 400
	}
	ver := a.cap.Version()
	if a.demo {
		ver = 1
	}
	cursor := a.cap.CurrentTick()
	if a.demo {
		cursor = 12
	}
	need := a.scoreImg == nil || ver != a.imgVer || int(width) != a.lastW || cursor != a.lastCursor
	if need {
		lay := engrave.LayoutScore(sc, engrave.Options{
			Width:      width,
			Staff:      staff,
			Cursor:     cursor,
			ShowCursor: a.cap.Recording() || a.demo,
			Accent:     a.theme.Accent,
		})
		img, err := raster.Render(lay, a.theme.Background)
		if err != nil {
			a.err = err.Error()
		} else {
			a.scoreImg = img
			a.imgOp = paint.NewImageOp(img)
			a.imgVer = ver
			a.lastCursor = cursor
			a.lastW = int(width)
			a.layH = lay.Height
			if a.follow {
				a.scrollToCursor(lay, float32(gtx.Constraints.Max.Y))
			}
		}
	}

	return layout.Inset{Left: 8, Right: 8, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
		a.list.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
			if a.scoreImg == nil {
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}
			img := widget.Image{Src: a.imgOp, Fit: widget.Unscaled, Position: layout.NW}
			return img.Layout(gtx)
		})
		if a.help {
			a.drawHelp(gtx)
		}
		return layout.Dimensions{Size: gtx.Constraints.Max}
	})
}

func (a *App) currentScore() score.Score {
	if a.demo {
		return score.Build(100, 4, 4, score.DemoEvents(), 32)
	}
	return a.cap.Snapshot()
}

func (a *App) scrollToCursor(lay engrave.Layout, viewH float32) {
	for _, sys := range lay.Systems {
		if sys.CursorX >= 0 {
			target := float32(sys.Y) - viewH*0.25
			if target < 0 {
				target = 0
			}
			a.list.Position.Offset = int(target)
			a.list.Position.BeforeEnd = true
			return
		}
	}
}

func (a *App) statusBar(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Left: 12, Right: 12, Top: 6, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		msg := a.status
		if a.hasPort {
			msg = a.port.Label() + "  ·  " + a.status
		}
		if n := a.cap.LastNote(); n >= 0 && !a.demo {
			msg += "  ·  " + score.NoteName(n)
		}
		if a.err != "" {
			msg = a.err
		}
		l := material.Body2(a.th, msg+"    Space record   C clear   F follow   ? help   Q quit")
		if a.err != "" {
			l.Color = color.NRGBA{R: 237, G: 91, B: 90, A: 255}
		} else {
			l.Color = a.theme.Muted
		}
		return l.Layout(gtx)
	})
}

func (a *App) drawHelp(gtx layout.Context) {
	paint.FillShape(gtx.Ops, color.NRGBA{A: 180}, clip.Rect{Max: gtx.Constraints.Max}.Op())
	layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(24)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			txt := "Notewiz live notation\n\nSpace / R   start or pause\nC           clear the score\nF           follow the writing cursor\n+ / −       zoom\n?           this help\nQ           quit\n\nPlay in time with the BPM. MIDI is subscribed through ALSA/PipeWire,\nso another app can keep the same keyboard."
			l := material.Body1(a.th, txt)
			l.Color = a.theme.Foreground
			l.Font.Weight = font.Medium
			return l.Layout(gtx)
		})
	})
}

func (a *App) button(c *widget.Clickable, label string, active bool) material.ButtonStyle {
	btn := material.Button(a.th, c, label)
	btn.CornerRadius = 0
	btn.Inset = layout.Inset{Top: 6, Bottom: 6, Left: 10, Right: 10}
	if active {
		btn.Background = a.theme.Accent
		btn.Color = contrastOn(a.theme.Accent)
	} else {
		btn.Background = a.theme.Panel
		btn.Color = a.theme.Foreground
	}
	return btn
}

func spacer(dp float32) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Spacer{Width: unit.Dp(dp)}.Layout(gtx)
	}
}

func contrastOn(c color.NRGBA) color.NRGBA {
	luma := 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
	if luma > 150 {
		return color.NRGBA{R: 20, G: 18, B: 16, A: 255}
	}
	return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
