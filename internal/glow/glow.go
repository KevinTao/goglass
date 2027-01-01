// Package glow draws the highlight a glass component wears while it is pressed:
// a soft light at the pointer that follows it as the component is dragged, as
// the reference implementation's interactive glass does.
package glow

import (
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/corner"
)

// Sample describes a pointer highlight's position, intensity, and radial spread.
type Sample struct {
	X, Y     float32
	Strength float32
	Spread   float32
}

var (
	glowOnAnim     = ui.Animation{Duration: 100 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	glowOffAnim    = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	glowSpreadAnim = ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
)

// TrackSample captures press highlight intensity and radial spread with an
// 80ms minimum visibility window for brief taps (skipped on PointerCancel).
func TrackSample(el ui.Element) func() Sample {
	return trackSample(el, nil)
}

func trackSample(el ui.Element, src feedback.Source) func() Sample {
	c := ui.Current()
	var position ui.Point
	var cancelHold func()
	var pressedAt time.Time
	intensity := ui.NewAnimated(0, glowOnAnim)
	spread := ui.NewAnimated(0.65, glowSpreadAnim)
	clearHold := func() {
		if cancelHold != nil {
			cancelHold()
			cancelHold = nil
		}
	}
	fadeOut := func() {
		clearHold()
		intensity.Animate(0, glowOffAnim)
		spread.Animate(1.08, glowOffAnim)
	}
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			clearHold()
			pressedAt = c.Now()
			if intensity.Peek() <= 0.004 {
				spread.Jump(0.65)
			}
			intensity.Animate(1, glowOnAnim)
			spread.Animate(1, glowSpreadAnim)
		case ui.PointerRelease:
			rem := 80*time.Millisecond - c.Now().Sub(pressedAt)
			if rem > 0 {
				clearHold()
				cancelHold = c.After(rem, fadeOut)
			} else {
				fadeOut()
			}
			return
		case ui.PointerCancel:
			fadeOut()
			return
		}
		position = ui.Point{X: ev.X, Y: ev.Y}
		el.Repaint()
	})
	ui.OnCleanup(clearHold)
	var strength float32
	ui.Effect(func() {
		strength = intensity.Get()
		if strength > 0 && src != nil {
			strength *= feedback.Resolve(feedback.Read(src), feedback.None, feedback.None, true, c.Preferences()).Gain
		}
		spread.Get()
		el.Repaint()
	})
	return func() Sample {
		return Sample{
			X:        position.X,
			Y:        position.Y,
			Strength: strength,
			Spread:   spread.Peek(),
		}
	}
}

// MergeHoverLight blends a localized hover highlight (at x, y with pre-scaled
// peak strength such as 0.24*h or 0.12*h) with an active press glow Sample so
// hover and press share a single radial light pass without double-brightening.
func MergeHoverLight(x, y, peak float32, press Sample) Sample {
	a := min(float32(1), max(float32(0), peak))
	b := min(float32(1), max(float32(0), press.Strength))
	outPeak := max(a, b)
	if outPeak <= 0.004 {
		return Sample{}
	}
	q := b / outPeak
	return Sample{
		X:        x + (press.X-x)*q,
		Y:        y + (press.Y-y)*q,
		Strength: outPeak,
		Spread:   0.75 + (press.Spread-0.75)*q,
	}
}

// Track captures the highlight on press and keeps the last position for
// the fade-out. The returned sampler is read by the element's Draw callback.
func Track(el ui.Element) func() (strength, x, y float32) {
	return TrackFeedback(el, nil)
}

// TrackFeedback follows live accent changes while the press light is visible.
func TrackFeedback(el ui.Element, src feedback.Source) func() (strength, x, y float32) {
	read := trackSample(el, src)
	return func() (float32, float32, float32) {
		s := read()
		return s.Strength, s.X, s.Y
	}
}

// Draw paints the highlight over box r, rounded by radius (as continuous
// squircle corners), its center at x, y in the painter's coordinates and its
// strength from 0 to 1. It is a light white in daylight and a fainter one in
// the dark, as the reference's is.
func Draw(p *ui.Painter, r ui.Rect, radius, x, y, strength float32, dark bool) {
	if radius < 0 {
		return
	}
	DrawRadii(p, r, corner.Uniform(radius), x, y, strength, dark)
}

// DrawRadii paints the highlight over box r clipped to four independent
// continuous-corner radii (TL, TR, BR, BL).
func DrawRadii(p *ui.Painter, r ui.Rect, radii [4]float32, x, y, strength float32, dark bool) {
	DrawSample(p, r, radii, Sample{X: x, Y: y, Strength: strength, Spread: 1}, dark)
}

// DrawSample paints the highlight using Sample's strength and radial spread.
func DrawSample(p *ui.Painter, r ui.Rect, radii [4]float32, s Sample, dark bool) {
	if s.Strength <= 0.004 || r.W <= 0 || r.H <= 0 {
		return
	}
	a := float32(0.30)
	if dark {
		a = 0.16
	}
	a *= min(s.Strength, 1)
	spread := s.Spread
	if spread <= 0 {
		spread = 1
	}
	size := max(36, min(180, max(r.W, r.H)*0.9)) * spread
	// A pointer dragged just past the edge still lights the rim it went
	// through; one dragged far away lights nothing inside.
	cx := min(max((s.X-r.X)/r.W, -0.15), 1.15)
	cy := min(max((s.Y-r.Y)/r.H, -0.15), 1.15)
	corner.Clip(p, r, radii, func() {
		p.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: cx, Y: cy},
			Radius: size,
			Stops: []ui.GradientStop{
				{Color: sty.RGB(255, 255, 255).Alpha(a), At: 0},
				{Color: sty.RGB(255, 255, 255).Alpha(a * 0.5), At: 0.5},
				{Color: sty.Transparent, At: 1},
			},
		}, 0)
	})
}
