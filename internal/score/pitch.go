package score

// DiatonicIndex maps a MIDI note onto staff steps. Sharps share the letter
// of the natural below them, matching a C-major default spelling.
func DiatonicIndex(midi int) int {
	pc := midi % 12
	if pc < 0 {
		pc += 12
	}
	letter := [...]int{0, 0, 1, 1, 2, 3, 3, 4, 4, 5, 5, 6}[pc]
	oct := midi/12 - 1
	return oct*7 + letter
}

func Accidental(midi int) Acc {
	switch midi % 12 {
	case 1, 3, 6, 8, 10:
		return Sharp
	default:
		return None
	}
}

func NoteName(midi int) string {
	names := [...]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
	if midi < 0 || midi > 127 {
		return "?"
	}
	return names[midi%12] + itoa(midi/12-1)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

type Acc int

const (
	None Acc = iota
	Sharp
	Flat
	Natural
)

type StaffKind int

const (
	Treble StaffKind = iota
	Bass
)

// StaffSteps is the number of diatonic steps above the bottom staff line.
func StaffSteps(kind StaffKind, midi int) int {
	switch kind {
	case Bass:
		return DiatonicIndex(midi) - DiatonicIndex(43) // G2
	default:
		return DiatonicIndex(midi) - DiatonicIndex(64) // E4
	}
}
