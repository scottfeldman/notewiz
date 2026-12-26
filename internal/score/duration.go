package score

// Grid is sixteenths. A quarter note is 4, a bar of 4/4 is 16.
const (
	Sixteenth = 1
	Eighth    = 2
	Quarter   = 4
	Half      = 8
	Whole     = 16
)

// Symbol is one written duration, possibly dotted.
type Symbol struct {
	Ticks  int
	Dots   int
	Flags  int // 0 quarter or longer, 1 eighth, 2 sixteenth, 3 thirty-second
	Hollow bool
	Whole  bool
}

func SymbolFor(ticks int) Symbol {
	switch ticks {
	case 16:
		return Symbol{Ticks: 16, Whole: true, Hollow: true}
	case 12:
		return Symbol{Ticks: 12, Dots: 1, Hollow: true}
	case 8:
		return Symbol{Ticks: 8, Hollow: true}
	case 6:
		return Symbol{Ticks: 6, Dots: 1}
	case 4:
		return Symbol{Ticks: 4}
	case 3:
		return Symbol{Ticks: 3, Dots: 1, Flags: 1}
	case 2:
		return Symbol{Ticks: 2, Flags: 1}
	case 1:
		return Symbol{Ticks: 1, Flags: 2}
	default:
		if ticks > 16 {
			return Symbol{Ticks: ticks, Whole: true, Hollow: true}
		}
		return Symbol{Ticks: ticks}
	}
}

// Decompose splits a duration into standard tied values.
func Decompose(ticks int) []int {
	if ticks <= 0 {
		return nil
	}
	units := []int{16, 12, 8, 6, 4, 3, 2, 1}
	var out []int
	for ticks > 0 {
		placed := false
		for _, u := range units {
			if ticks >= u {
				out = append(out, u)
				ticks -= u
				placed = true
				break
			}
		}
		if !placed {
			break
		}
	}
	return out
}

// Quantize maps elapsed time onto the sixteenth grid.
func Quantize(elapsedSec, bpm float64) int {
	if bpm <= 0 {
		bpm = 100
	}
	sixteenths := elapsedSec * bpm / 60.0 * 4.0
	q := int(sixteenths + 0.5)
	if q < 0 {
		return 0
	}
	return q
}

func BarTicks(beats, unit int) int {
	if beats <= 0 {
		beats = 4
	}
	if unit <= 0 {
		unit = 4
	}
	// unit 4 => quarter = 4 sixteenths; unit 8 => eighth = 2 sixteenths
	perBeat := 16 / unit
	if perBeat < 1 {
		perBeat = 1
	}
	return beats * perBeat
}
