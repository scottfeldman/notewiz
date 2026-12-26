package theme

import (
	"bufio"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Theme struct {
	Mode       string
	Background color.NRGBA
	Foreground color.NRGBA
	Accent     color.NRGBA
	Muted      color.NRGBA
	Panel      color.NRGBA
}

func Load() Theme {
	t := Theme{
		Mode:       "dark",
		Background: color.NRGBA{R: 6, G: 11, B: 30, A: 255},
		Foreground: color.NRGBA{R: 255, G: 206, B: 173, A: 255},
		Accent:     color.NRGBA{R: 125, G: 130, B: 217, A: 255},
		Muted:      color.NRGBA{R: 109, G: 125, B: 182, A: 255},
		Panel:      color.NRGBA{R: 19, G: 26, B: 58, A: 255},
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return t
	}
	path := filepath.Join(home, ".local/state/omarchy/current/theme/colors.toml")
	f, err := os.Open(path)
	if err != nil {
		return t
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if i := strings.Index(v, "#"); i >= 0 && !strings.HasPrefix(v, "\"") && !strings.HasPrefix(v, "'") {
			// keep hex; comments after quoted values handled below
		}
		v = strings.Trim(v, `"'`)
		if i := strings.IndexAny(v, " \t"); i >= 0 && strings.HasPrefix(v, "#") {
			v = v[:i]
		}
		switch k {
		case "mode":
			t.Mode = v
		case "background":
			if c, ok := parseHex(v); ok {
				t.Background = c
			}
		case "foreground":
			if c, ok := parseHex(v); ok {
				t.Foreground = c
			}
		case "accent":
			if c, ok := parseHex(v); ok {
				t.Accent = c
			}
		case "muted":
			if c, ok := parseHex(v); ok {
				t.Muted = c
			}
		case "lighter_background":
			if c, ok := parseHex(v); ok {
				t.Panel = c
			}
		}
	}
	return t
}

func parseHex(v string) (color.NRGBA, bool) {
	v = strings.TrimPrefix(v, "#")
	if len(v) != 6 {
		return color.NRGBA{}, false
	}
	n, err := strconv.ParseUint(v, 16, 32)
	if err != nil {
		return color.NRGBA{}, false
	}
	return color.NRGBA{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 255}, true
}
