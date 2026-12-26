package engrave

// SMuFL code points used by the Bravura font.
const (
	Brace             = '\uE000'
	GClef             = '\uE050'
	FClef             = '\uE062'
	TimeSig0          = '\uE080'
	NoteheadWhole     = '\uE0A2'
	NoteheadHalf      = '\uE0A3'
	NoteheadBlack     = '\uE0A4'
	AugmentationDot   = '\uE1E7'
	Flag8thUp         = '\uE240'
	Flag8thDown       = '\uE241'
	Flag16thUp        = '\uE242'
	Flag16thDown      = '\uE243'
	AccidentalFlat    = '\uE260'
	AccidentalNatural = '\uE261'
	AccidentalSharp   = '\uE262'
	RestWhole         = '\uE4E3'
	RestHalf          = '\uE4E4'
	RestQuarter       = '\uE4E5'
	Rest8th           = '\uE4E6'
	Rest16th          = '\uE4E7'
)

func TimeSigDigit(d int) rune {
	if d < 0 {
		d = 0
	}
	if d > 9 {
		d = 9
	}
	return TimeSig0 + rune(d)
}

func Notehead(hollow, whole bool) rune {
	if whole {
		return NoteheadWhole
	}
	if hollow {
		return NoteheadHalf
	}
	return NoteheadBlack
}

func RestGlyph(ticks int) rune {
	switch {
	case ticks >= 16:
		return RestWhole
	case ticks >= 8:
		return RestHalf
	case ticks >= 4:
		return RestQuarter
	case ticks >= 2:
		return Rest8th
	default:
		return Rest16th
	}
}

func FlagGlyph(flags int, up bool) rune {
	if flags >= 2 {
		if up {
			return Flag16thUp
		}
		return Flag16thDown
	}
	if up {
		return Flag8thUp
	}
	return Flag8thDown
}
