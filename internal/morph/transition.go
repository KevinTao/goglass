package morph

import "time"

const (
	OpenDuration  = 420 * time.Millisecond
	CloseDuration = 560 * time.Millisecond
)

// Transition uses one clock for every channel. Time runs from 0 to 1
// along the current track. Mid-flight reversals retrace that same track.
type Transition struct {
	Open, Returning bool
	Time            float64
	last            time.Time
}

func (s *Transition) Running() bool { return !s.last.IsZero() }

func (s *Transition) Play(now time.Time, open bool) {
	if s.Time == 1 && open == s.Returning {
		s.Returning = !s.Returning
		s.Time = 0
	}
	s.Open, s.last = open, now
}

func (s *Transition) Advance(now time.Time, duration time.Duration, reduced bool) {
	if !s.Running() {
		return
	}
	step := float64(now.Sub(s.last)) / float64(max(1, duration))
	if reduced {
		step = 1
	}
	s.last = now
	if s.Open == s.Returning {
		s.Time = max(0, s.Time-step)
		if s.Time == 0 {
			s.last = time.Time{}
		}
	} else {
		s.Time = min(1, s.Time+step)
		if s.Time == 1 {
			s.last = time.Time{}
		}
	}
}

// Seek pauses the current track for manual inspection.
func (s *Transition) Seek(t float64) {
	s.Time = min(1, max(0, t))
	s.Open = (s.Time > 0) != s.Returning
	s.last = time.Time{}
}

// Progress is zero at the source and one at the destination on either track.
func (s Transition) Progress() float32 {
	if s.Returning {
		return float32(1 - s.Time)
	}
	return float32(s.Time)
}
