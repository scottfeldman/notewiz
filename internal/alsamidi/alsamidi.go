// Package alsamidi talks to the ALSA sequencer, which PipeWire also exposes.
// Opening a subscription shares the keyboard with other clients instead of
// taking exclusive ownership of the USB device.
package alsamidi

/*
#cgo pkg-config: alsa
#include "seq.h"
*/
import "C"

import (
	"fmt"
	"strings"
	"sync"
)

// Port is a readable MIDI source on the sequencer.
type Port struct {
	Client     int
	Port       int
	ClientName string
	PortName   string
}

func (p Port) ID() string {
	return fmt.Sprintf("%d:%d", p.Client, p.Port)
}

func (p Port) Label() string {
	if p.PortName == "" || p.PortName == p.ClientName {
		return p.ClientName
	}
	return p.ClientName + " — " + strings.TrimSpace(p.PortName)
}

// Event is a note-on or note-off from the connected source.
type Event struct {
	On      bool
	Channel int
	Note    int
	Vel     int
}

// Seq is an ALSA sequencer client named notewiz.
type Seq struct {
	mu sync.Mutex
	s  *C.nw_seq
}

func Open() (*Seq, error) {
	var s *C.nw_seq
	if C.nw_seq_open(&s) < 0 {
		return nil, fmt.Errorf("cannot open ALSA sequencer (is PipeWire or ALSA MIDI available?)")
	}
	return &Seq{s: s}, nil
}

func (s *Seq) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.s != nil {
		C.nw_seq_close(s.s)
		s.s = nil
	}
}

func (s *Seq) List() ([]Port, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.s == nil {
		return nil, fmt.Errorf("sequencer closed")
	}
	buf := make([]C.nw_port, 64)
	n := int(C.nw_seq_list(s.s, &buf[0], C.int(len(buf))))
	out := make([]Port, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Port{
			Client:     int(buf[i].client),
			Port:       int(buf[i].port),
			ClientName: C.GoString(&buf[i].client_name[0]),
			PortName:   C.GoString(&buf[i].port_name[0]),
		})
	}
	return out, nil
}

func (s *Seq) Connect(p Port) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.s == nil {
		return fmt.Errorf("sequencer closed")
	}
	if C.nw_seq_connect(s.s, C.int(p.Client), C.int(p.Port)) < 0 {
		return fmt.Errorf("cannot subscribe to %s", p.Label())
	}
	return nil
}

// Read waits up to timeoutMs and returns the next note event, or ok=false.
func (s *Seq) Read(timeoutMs int) (Event, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.s == nil {
		return Event{}, false, fmt.Errorf("sequencer closed")
	}
	if C.nw_seq_pending(s.s) <= 0 {
		pr := C.nw_seq_poll(s.s, C.int(timeoutMs))
		if pr < 0 {
			return Event{}, false, fmt.Errorf("MIDI poll failed")
		}
		if pr == 0 {
			return Event{}, false, nil
		}
	}
	for {
		var kind, channel, note, vel C.int
		r := C.nw_seq_next(s.s, &kind, &channel, &note, &vel)
		if r < 0 {
			return Event{}, false, fmt.Errorf("MIDI read failed")
		}
		if r == 0 {
			return Event{}, false, nil
		}
		if kind == 1 || kind == 2 {
			return Event{
				On:      kind == 1,
				Channel: int(channel),
				Note:    int(note),
				Vel:     int(vel),
			}, true, nil
		}
	}
}
