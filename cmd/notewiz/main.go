package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"

	"github.com/sfeldma/notewiz/internal/alsamidi"
	"github.com/sfeldma/notewiz/internal/engrave"
	"github.com/sfeldma/notewiz/internal/raster"
	"github.com/sfeldma/notewiz/internal/score"
	"github.com/sfeldma/notewiz/internal/theme"
	"github.com/sfeldma/notewiz/internal/ui"
)

func main() {
	devices := flag.Bool("devices", false, "list MIDI sources and exit")
	demo := flag.Bool("demo", false, "open the window with a sample score")
	export := flag.String("export-png", "", "write a demo score PNG and exit")
	port := flag.String("port", "", "MIDI source as client:port, for example 20:0")
	flag.Parse()

	if *devices {
		if err := listDevices(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if *export != "" {
		if err := exportPNG(*export); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := ui.Run(*demo, *port); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func listDevices() error {
	seq, err := alsamidi.Open()
	if err != nil {
		return err
	}
	defer seq.Close()
	ports, err := seq.List()
	if err != nil {
		return err
	}
	if len(ports) == 0 {
		fmt.Println("no MIDI sources")
		return nil
	}
	for _, p := range ports {
		fmt.Printf("%s\t%s\n", p.ID(), p.Label())
	}
	return nil
}

func exportPNG(path string) error {
	sc := score.Build(100, 4, 4, score.DemoEvents(), 32)
	th := theme.Load()
	lay := engrave.LayoutScore(sc, engrave.Options{
		Width:      1100,
		Staff:      10,
		Cursor:     12,
		ShowCursor: true,
		Accent:     th.Accent,
	})
	img, err := raster.Render(lay, th.Background)
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
