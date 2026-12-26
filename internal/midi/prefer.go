package midi

import (
	"strings"

	"github.com/sfeldma/notewiz/internal/alsamidi"
)

// Prefer picks a likely keyboard from the available sources.
func Prefer(ports []alsamidi.Port) (alsamidi.Port, bool) {
	if len(ports) == 0 {
		return alsamidi.Port{}, false
	}
	rank := func(p alsamidi.Port) int {
		s := strings.ToLower(p.ClientName + " " + p.PortName)
		switch {
		case strings.Contains(s, "keystation"), strings.Contains(s, "keyboard"),
			strings.Contains(s, "piano"), strings.Contains(s, "midi in"):
			return 0
		case strings.Contains(s, "through"):
			return 3
		case strings.Contains(s, "pipewire"):
			return 2
		default:
			return 1
		}
	}
	best := ports[0]
	bestRank := rank(best)
	for _, p := range ports[1:] {
		if r := rank(p); r < bestRank {
			best, bestRank = p, r
		}
	}
	return best, true
}
