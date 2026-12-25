package feedback

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Paint holds the normalized decorative hover weights for text/icon ink,
// surface fill/rim wash, and localized pointer light peak.
type Paint struct {
	Ink, Fill, Peak float32
}

// Paint maps a 0..1 hover progress h into channel weights according to r.
// located reports whether a valid pointer coordinate is available for Peak.
func (r Result) Paint(h float32, located bool) Paint {
	h = max(float32(0), min(float32(1), h))
	var out Paint
	switch r.Hover {
	case Weak:
		out.Ink = 0.65 * h
	case Medium, Strong:
		out.Fill = 0.35 * h
		if located && !r.Static {
			out.Peak = 0.12 * h
			if r.Hover == Strong {
				out.Peak = 0.24 * h
			}
		}
	}
	return out
}

// Fade returns the timed EaseOut animation for hover enter/exit transitions.
// Returns a zero Animation when hover is static or disabled.
func (r Result) Fade(enter, dense bool) ui.Animation {
	if r.Static || r.Hover == None {
		return ui.Animation{}
	}
	ms := 150
	if enter {
		ms = 100
	}
	if dense || r.Hover == Weak {
		ms = 100
		if enter {
			ms = 80
		}
	}
	return ui.Animation{Duration: time.Duration(ms) * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
}
