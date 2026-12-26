package score

import "sort"

// Event is one rhythmic attack, possibly a chord, on one staff.
type Event struct {
	Start   int
	Dur     int
	Pitches []int
	Rest    bool
	TieOut  bool
	TieIn   bool
}

type Measure struct {
	Index  int
	Treble []Event
	Bass   []Event
}

type Score struct {
	BPM      float64
	Beats    int
	BeatUnit int
	Measures []Measure
	EndTick  int
}

type InputEvent struct {
	Start   int
	Dur     int
	Pitches []int
}

// Build turns a live event list into measures with rests, ties, and staves.
func Build(bpm float64, beats, unit int, in []InputEvent, endTick int) Score {
	bar := BarTicks(beats, unit)
	if endTick < bar {
		endTick = bar
	}
	if n := len(in); n > 0 {
		last := in[n-1].Start + in[n-1].Dur
		if last > endTick {
			endTick = last
		}
	}
	if rem := endTick % bar; rem != 0 {
		endTick += bar - rem
	}

	treble := splitStaff(in, true)
	bass := splitStaff(in, false)
	nMeasures := endTick / bar
	if nMeasures < 1 {
		nMeasures = 1
	}
	sc := Score{BPM: bpm, Beats: beats, BeatUnit: unit, EndTick: endTick}
	for i := 0; i < nMeasures; i++ {
		start := i * bar
		sc.Measures = append(sc.Measures, Measure{
			Index:  i,
			Treble: fillMeasure(treble, start, bar),
			Bass:   fillMeasure(bass, start, bar),
		})
	}
	return sc
}

func splitStaff(in []InputEvent, treble bool) []Event {
	var raw []Event
	for _, ev := range in {
		var ps []int
		for _, p := range ev.Pitches {
			if treble && p >= 60 || !treble && p < 60 {
				ps = append(ps, p)
			}
		}
		if len(ps) == 0 {
			continue
		}
		sort.Ints(ps)
		raw = append(raw, Event{Start: ev.Start, Dur: max(ev.Dur, 1), Pitches: ps})
	}
	sort.Slice(raw, func(i, j int) bool { return raw[i].Start < raw[j].Start })
	// Clip overlaps so each staff stays one voice.
	for i := 0; i < len(raw)-1; i++ {
		limit := raw[i+1].Start - raw[i].Start
		if limit < 1 {
			limit = 1
		}
		if raw[i].Dur > limit {
			raw[i].Dur = limit
		}
	}
	return raw
}

func fillMeasure(src []Event, barStart, bar int) []Event {
	barEnd := barStart + bar
	var clipped []Event
	for _, ev := range src {
		evEnd := ev.Start + ev.Dur
		if evEnd <= barStart || ev.Start >= barEnd {
			continue
		}
		start := ev.Start
		end := evEnd
		tieIn := false
		tieOut := false
		if start < barStart {
			start = barStart
			tieIn = true
		}
		if end > barEnd {
			end = barEnd
			tieOut = true
		}
		if end <= start {
			continue
		}
		clipped = append(clipped, Event{
			Start:   start - barStart,
			Dur:     end - start,
			Pitches: append([]int(nil), ev.Pitches...),
			TieIn:   tieIn,
			TieOut:  tieOut,
		})
	}

	var out []Event
	cursor := 0
	emitRest := func(from, to int) {
		for _, d := range Decompose(to - from) {
			out = append(out, Event{Start: from, Dur: d, Rest: true})
			from += d
		}
	}
	for _, ev := range clipped {
		if ev.Start > cursor {
			emitRest(cursor, ev.Start)
		}
		parts := Decompose(ev.Dur)
		at := ev.Start
		for i, d := range parts {
			piece := ev
			piece.Start = at
			piece.Dur = d
			piece.TieIn = ev.TieIn || i > 0
			piece.TieOut = ev.TieOut || i < len(parts)-1
			out = append(out, piece)
			at += d
		}
		cursor = ev.Start + ev.Dur
	}
	if cursor < bar {
		emitRest(cursor, bar)
	}
	if len(out) == 0 {
		return []Event{{Start: 0, Dur: bar, Rest: true}}
	}
	return out
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
