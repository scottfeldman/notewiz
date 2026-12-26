package score

import (
	"testing"
	"time"
)

func TestQuantizeGrid(t *testing.T) {
	// 100 BPM: a quarter note is 0.6s, a sixteenth is 0.15s.
	if g := Quantize(0.15, 100); g != 1 {
		t.Fatalf("sixteenth: got %d", g)
	}
	if g := Quantize(0.60, 100); g != 4 {
		t.Fatalf("quarter: got %d", g)
	}
}

func TestStaffStepsMiddleC(t *testing.T) {
	if s := StaffSteps(Treble, 60); s != -2 {
		t.Fatalf("middle C on treble: got %d", s)
	}
	if s := StaffSteps(Bass, 60); s != 10 {
		t.Fatalf("middle C on bass: got %d", s)
	}
}

func TestDecompose(t *testing.T) {
	got := Decompose(5)
	if len(got) != 2 || got[0] != 4 || got[1] != 1 {
		t.Fatalf("got %v", got)
	}
}

func TestBuildSplitsHandsAndFillsRests(t *testing.T) {
	sc := Build(100, 4, 4, []InputEvent{
		{Start: 0, Dur: 4, Pitches: []int{48, 60}},
		{Start: 8, Dur: 4, Pitches: []int{64}},
	}, 16)
	if len(sc.Measures) != 1 {
		t.Fatalf("measures: %d", len(sc.Measures))
	}
	m := sc.Measures[0]
	if m.Treble[0].Rest || len(m.Treble[0].Pitches) != 1 || m.Treble[0].Pitches[0] != 60 {
		t.Fatalf("treble first: %+v", m.Treble[0])
	}
	if m.Bass[0].Rest || m.Bass[0].Pitches[0] != 48 {
		t.Fatalf("bass first: %+v", m.Bass[0])
	}
	hasRest := false
	for _, e := range m.Treble {
		if e.Rest {
			hasRest = true
		}
	}
	if !hasRest {
		t.Fatal("expected a treble rest in the gap")
	}
}

func TestPauseIgnoresLaterNotesAndFreezesClock(t *testing.T) {
	c := NewCapture()
	start := time.Now()
	c.NoteOn(60, start)
	c.NoteOff(60, start.Add(300*time.Millisecond))
	c.Pause()
	if c.Recording() {
		t.Fatal("still recording after pause")
	}
	frozen := c.CurrentTick()
	c.NoteOn(64, start.Add(2*time.Second))
	c.NoteOff(64, start.Add(2300*time.Millisecond))
	if c.Recording() {
		t.Fatal("pause resumed from a later note")
	}
	sc := c.Snapshot()
	for _, m := range sc.Measures {
		for _, e := range m.Treble {
			for _, p := range e.Pitches {
				if p == 64 {
					t.Fatal("paused session wrote a later note")
				}
			}
		}
	}
	time.Sleep(20 * time.Millisecond)
	if c.CurrentTick() != frozen {
		t.Fatalf("clock moved while paused: %d -> %d", frozen, c.CurrentTick())
	}
}

func TestTieAcrossBar(t *testing.T) {
	sc := Build(100, 4, 4, []InputEvent{
		{Start: 12, Dur: 8, Pitches: []int{67}},
	}, 32)
	if len(sc.Measures) < 2 {
		t.Fatalf("need two bars, got %d", len(sc.Measures))
	}
	foundOut, foundIn := false, false
	for _, e := range sc.Measures[0].Treble {
		if e.TieOut && !e.Rest {
			foundOut = true
		}
	}
	for _, e := range sc.Measures[1].Treble {
		if e.TieIn && !e.Rest {
			foundIn = true
		}
	}
	if !foundOut || !foundIn {
		t.Fatalf("tie flags missing out=%v in=%v", foundOut, foundIn)
	}
}
