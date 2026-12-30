// Package motion re-exports goglass/motion for internal components and adds
// internal UI helpers such as BusyIndicator.
package motion

import (
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	pub "github.com/kevintao/goglass/motion"
)

// Shared animation presets used across goglass components.
var (
	Color     = pub.Color
	FastFade  = pub.FastFade
	Press     = pub.Press
	PressBack = pub.PressBack
	Toggle    = pub.Toggle
	Pop       = pub.Pop
	Slide     = pub.Slide
)

func Timed(d time.Duration, ease ui.Easing) ui.Animation          { return pub.Timed(d, ease) }
func TimedNonMotion(d time.Duration, ease ui.Easing) ui.Animation { return pub.TimedNonMotion(d, ease) }
func WithCurve(anim ui.Animation, ease ui.Easing) ui.Animation    { return pub.WithCurve(anim, ease) }
func Bool(v bool) float32                                         { return pub.Bool(v) }
func Clamp01(v float32) float32                                   { return pub.Clamp01(v) }
func Enter(el ui.Element, anim ui.Animation) *ui.Animated         { return pub.Enter(el, anim) }
func PressScale(el ui.Element, pressedScale float32) *ui.Animated {
	return pub.PressScale(el, pressedScale)
}

// BusyIndicator keeps the same accessibility node when motion preferences change.
func BusyIndicator(c *ui.Context) ui.Element {
	return ui.Box().Style(sty.Shrink(0)).Role(ui.RoleProgress).Range(0, 1, -1).Label("Loading").Busy(true).
		Children(func() {
			ui.Show(func() bool { return !c.Preferences().ReduceMotion }, func() {
				ui.Spinner().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).AccessHidden(true)
			}, func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
					size := min(r.W, r.H)
					width := max(1, size*.12)
					d := max(0, size-2*width)
					p.Border(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, p.Theme().TextMuted, width, d/2)
				})
			})
		})
}
