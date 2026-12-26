package face

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

// KnobHighlight resolves the resting style and the fraction drawn as a
// lifted lens. A missing material leaves an explicitly styled knob visible
// throughout the press. Solid and custom defaults keep their own treatments.
func KnobHighlight(p *ui.Painter, mode theme.HighlightMode, glassSkin bool, knob ui.Material, opaque float32) (theme.HighlightMode, float32) {
	prefs := p.Preferences()
	if mode == theme.HighlightDefault && glassSkin {
		mode = theme.HighlightFlat
	}
	if prefs.HighContrast || prefs.ReduceTransparency {
		if mode != theme.HighlightDefault {
			mode = theme.HighlightFlat
		}
		return mode, 0
	}
	if knob == nil && mode != theme.HighlightDefault {
		return mode, 0
	}
	return mode, min(1, max(0, 1-opaque))
}

// FlatKnob keeps a thin positioning outline where the knob meets a track
// of the same color. The fill and outline fade together as the lens rises.
func FlatKnob(p *ui.Painter, box ui.Rect, radius float32, color sty.Color, amount float32) {
	if amount <= 0 {
		return
	}
	fill := p.Theme().Resolve(color)
	if fill.A < 255 {
		bg := p.Theme().Background
		bg.A = 255
		fill = fill.Over(bg)
	}
	edge := sty.RGB(0, 0, 0)
	if 299*int(fill.R)+587*int(fill.G)+114*int(fill.B) < 128000 {
		edge = sty.RGB(255, 255, 255)
	}
	width, alpha := max(.5, 1/p.Scale()), float32(.24)
	if p.Preferences().HighContrast {
		width, alpha = 1.5, 1
	}
	p.Fill(box, fill.Alpha(amount), radius)
	p.Border(box, edge.Alpha(alpha*amount), width, radius)
}
