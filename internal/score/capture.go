package score

import (
	"sync"
	"time"
)

const chordWindow = 70 * time.Millisecond

type heldNote struct {
	at time.Time
}

// Capture turns live MIDI into quantized score events.
type Capture struct {
	mu sync.Mutex

	BPM      float64
	Beats    int
	BeatUnit int

	recording bool
	start     time.Time
	pausedAt  time.Time
	pausedFor time.Duration
	held      map[int]heldNote
	events    []InputEvent
	open      int // index of the still-growing event, or -1
	openAt    time.Time
	lastNote  int
	version   int
}

func NewCapture() *Capture {
	return &Capture{
		BPM:      100,
		Beats:    4,
		BeatUnit: 4,
		held:     map[int]heldNote{},
		open:     -1,
		lastNote: -1,
	}
}

func (c *Capture) Version() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.advanceLocked(time.Now())
	return c.version
}

func (c *Capture) Recording() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.recording
}

func (c *Capture) LastNote() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastNote
}

func (c *Capture) Held(note int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.held[note]
	return ok
}

func (c *Capture) Tempo() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.BPM
}

func (c *Capture) Meter() (int, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Beats, c.BeatUnit
}

func (c *Capture) MeterLabel() string {
	beats, unit := c.Meter()
	return itoa(beats) + "/" + itoa(unit)
}

func (c *Capture) SetTempo(bpm float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if bpm < 30 {
		bpm = 30
	}
	if bpm > 240 {
		bpm = 240
	}
	c.BPM = bpm
	c.version++
}

func (c *Capture) SetMeter(beats, unit int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if beats < 1 {
		beats = 1
	}
	if beats > 12 {
		beats = 12
	}
	if unit != 4 && unit != 8 {
		unit = 4
	}
	c.Beats = beats
	c.BeatUnit = unit
	c.version++
}

func (c *Capture) Start() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.startLocked(time.Now())
}

func (c *Capture) Pause() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.recording {
		return
	}
	now := time.Now()
	c.closeOpenLocked(now)
	c.held = map[int]heldNote{}
	c.recording = false
	c.pausedAt = now
	c.version++
}

func (c *Capture) Toggle() {
	if c.Recording() {
		c.Pause()
		return
	}
	c.Start()
}

func (c *Capture) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.recording = false
	c.start = time.Time{}
	c.pausedAt = time.Time{}
	c.pausedFor = 0
	c.held = map[int]heldNote{}
	c.events = nil
	c.open = -1
	c.lastNote = -1
	c.version++
}

func (c *Capture) NoteOn(note int, at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastNote = note
	if !c.recording {
		// The first note may start a session. An explicit Pause stays paused
		// until Record, even if the keyboard keeps sending notes.
		if !c.start.IsZero() {
			return
		}
		c.startLocked(at)
	}
	c.advanceLocked(at)
	c.held[note] = heldNote{at: at}
	tick := Quantize(c.elapsedLocked(at).Seconds(), c.BPM)
	if c.open >= 0 && at.Sub(c.openAt) <= chordWindow {
		c.events[c.open].Pitches = appendUnique(c.events[c.open].Pitches, note)
		c.version++
		return
	}
	c.closeOpenLocked(at)
	c.events = append(c.events, InputEvent{Start: tick, Dur: 1, Pitches: []int{note}})
	c.open = len(c.events) - 1
	c.openAt = at
	c.version++
}

func (c *Capture) NoteOff(note int, at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.held, note)
	if !c.recording {
		return
	}
	c.advanceLocked(at)
	if c.open >= 0 && !c.anyOpenHeldLocked() {
		c.closeOpenLocked(at)
	}
	c.version++
}

func (c *Capture) Snapshot() Score {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	c.advanceLocked(now)
	end := 0
	if !c.start.IsZero() {
		end = Quantize(c.elapsedLocked(now).Seconds(), c.BPM)
	}
	in := make([]InputEvent, len(c.events))
	copy(in, c.events)
	return Build(c.BPM, c.Beats, c.BeatUnit, in, end)
}

func (c *Capture) CurrentTick() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.start.IsZero() {
		return 0
	}
	return Quantize(c.elapsedLocked(time.Now()).Seconds(), c.BPM)
}

func (c *Capture) startLocked(at time.Time) {
	if c.recording {
		return
	}
	if c.start.IsZero() {
		c.start = at
	} else if !c.pausedAt.IsZero() {
		c.pausedFor += at.Sub(c.pausedAt)
		c.pausedAt = time.Time{}
	}
	c.recording = true
	c.version++
}

func (c *Capture) elapsedLocked(now time.Time) time.Duration {
	if c.start.IsZero() {
		return 0
	}
	end := now
	if !c.recording && !c.pausedAt.IsZero() {
		end = c.pausedAt
	}
	d := end.Sub(c.start) - c.pausedFor
	if d < 0 {
		return 0
	}
	return d
}

func (c *Capture) advanceLocked(now time.Time) {
	if c.open < 0 || c.start.IsZero() {
		return
	}
	tick := Quantize(c.elapsedLocked(now).Seconds(), c.BPM)
	dur := tick - c.events[c.open].Start
	if dur < 1 {
		dur = 1
	}
	if dur != c.events[c.open].Dur {
		c.events[c.open].Dur = dur
		c.version++
	}
}

func (c *Capture) closeOpenLocked(at time.Time) {
	if c.open < 0 {
		return
	}
	c.advanceLocked(at)
	if c.events[c.open].Dur < 1 {
		c.events[c.open].Dur = 1
	}
	c.open = -1
}

func (c *Capture) anyOpenHeldLocked() bool {
	if c.open < 0 {
		return false
	}
	for _, p := range c.events[c.open].Pitches {
		if _, ok := c.held[p]; ok {
			return true
		}
	}
	return false
}

func appendUnique(ps []int, n int) []int {
	for _, p := range ps {
		if p == n {
			return ps
		}
	}
	return append(ps, n)
}

// DemoEvents is a short piano phrase used for screenshots and --demo.
func DemoEvents() []InputEvent {
	return []InputEvent{
		{Start: 0, Dur: 4, Pitches: []int{60, 64, 67}},
		{Start: 4, Dur: 2, Pitches: []int{72}},
		{Start: 6, Dur: 2, Pitches: []int{71}},
		{Start: 8, Dur: 4, Pitches: []int{69}},
		{Start: 12, Dur: 4, Pitches: []int{67}},
		{Start: 16, Dur: 8, Pitches: []int{65, 69}},
		{Start: 24, Dur: 4, Pitches: []int{64}},
		{Start: 28, Dur: 4, Pitches: []int{62}},
		{Start: 0, Dur: 8, Pitches: []int{48}},
		{Start: 8, Dur: 8, Pitches: []int{43}},
		{Start: 16, Dur: 8, Pitches: []int{53}},
		{Start: 24, Dur: 8, Pitches: []int{48}},
	}
}
