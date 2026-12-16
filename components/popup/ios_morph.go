package popup

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/morph"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/theme"
)

// IOSMorph expands the trigger itself into the panel. The placement names
// describe growth from a shared edge: BottomEnd keeps the top end aligned
// while the menu grows down and toward the start. Without IOSMorph the
// popup separates from the trigger as usual.
func IOSMorph() Option { return optionFunc(func(cfg *config) { cfg.ios = true }) }

// MorphContraction sets the fraction of the narrower cross-axis span
// lost at the tightest part of IOSMorph (0..0.8, default 0.366).
func MorphContraction(fraction float32) Option {
	return optionFunc(func(cfg *config) { cfg.morphStyle.Contraction = min(.8, max(0, fraction)) })
}

// MorphTail scales the liquid trail from the trigger during IOSMorph (0..1, default 1).
func MorphTail(amount float32) Option {
	return optionFunc(func(cfg *config) { cfg.morphStyle.Tail = motion.Clamp01(amount) })
}

// MorphBlur sets the final backdrop blur of IOSMorph in DIPs (default 13).
func MorphBlur(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.morphBlur = max(0, dips) })
}

// MorphCurve sets an optional timing curve (such as curve.EaseOutCubic.Easing())
// applied to IOSMorph's normalized timeline. Nil keeps the default linear clock.
func MorphCurve(ease ui.Easing) Option {
	return optionFunc(func(cfg *config) { cfg.morphStyle.Curve = ease })
}

func attachMorph(panel, anchor ui.Element, placement Placement, gap float32) {
	at := ui.AnchorTopStart
	switch placement {
	case BottomCenter:
		at = ui.AnchorTop
	case BottomEnd:
		at = ui.AnchorTopEnd
	case TopStart:
		at = ui.AnchorBottomStart
	case TopCenter:
		at = ui.AnchorBottom
	case TopEnd:
		at = ui.AnchorBottomEnd
	case RightStart:
		at = ui.AnchorTopLeft
	case LeftStart:
		at = ui.AnchorTopRight
	}
	panel.AttachTo(anchor, at, at)
	switch placement {
	case TopStart, TopCenter, TopEnd:
		panel.Margin(0, 0, gap, 0)
	case RightStart:
		panel.Margin(0, 0, 0, gap)
	case LeftStart:
		panel.Margin(0, gap, 0, 0)
	default:
		panel.Margin(gap, 0, 0, 0)
	}
}

// AttachTo may flip either edge. Follow the actual edge after layout.
func morphDirection(panel ui.Element, placement Placement) morph.Direction {
	at, _ := panel.AttachedAnchors()
	if placement == LeftStart || placement == RightStart {
		if at == ui.AnchorTopRight || at == ui.AnchorBottomRight {
			return morph.Left
		}
		return morph.Right
	}
	switch at {
	case ui.AnchorBottom, ui.AnchorBottomStart, ui.AnchorBottomEnd:
		return morph.Up
	}
	return morph.Down
}

func newIOSPopup(c *ui.Context, anchor Anchor, open *bool, content func(), cfg config) Popup {
	trigger := anchor.Element
	clock := ui.Local(trigger, "gg:ios-popup", func() morph.Transition { return morph.Transition{} })
	if cfg.hasManual {
		clock.Returning = false
		clock.Seek(float64(cfg.manualProgress))
	} else if clock.Open != *open || (!clock.Running() && clock.Progress() != motion.Bool(*open)) {
		clock.Play(c.Now(), *open)
	}
	duration := cfg.openDuration
	if duration == 0 {
		duration = morph.OpenDuration
	}
	if clock.Returning {
		duration = cfg.closeDuration
		if duration == 0 {
			duration = morph.CloseDuration
		}
	}
	clock.Advance(c.Now(), duration, c.Preferences().ReduceMotion)
	if clock.Running() {
		c.AnimationFrame()
	}
	pop := Popup{progress: clock.Progress(), elapsed: time.Duration(clock.Time * float64(duration))}
	if pop.progress == 0 && !clock.Running() {
		return pop
	}

	t := theme.Resolve(c)
	if cfg.bounce >= 0 {
		cfg.morphStyle.Bounce = float32(cfg.bounce)
	}
	radius := cfg.radius
	if !cfg.hasRadius {
		radius = 2 * t.Radius
	}
	fromRadius := anchor.CornerRadius
	if fromRadius <= 0 {
		fromRadius = t.ControlRadius
	}
	surface := morph.NewSurface(cfg.skin, t)
	if cfg.skin == skinCustom {
		surface.Material = cfg.customMat
	} else {
		surface.Material.Dispersion = cfg.dispersion
		if cfg.tint.A > 0 {
			surface.Material.Tint = cfg.tint
		}
	}
	surface.Material = applyOptics(surface.Material, cfg)

	before := *open
	ui.Overlay(c, func() {
		canvas := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).IgnoreInput(true)
		panel := ui.Box(c).Role(ui.RolePopup).FocusRing(false).TextColor(t.Foreground).Radius(radius).Clip()
		pop.Element = panel
		if cfg.width > 0 {
			panel.Width(cfg.width)
		}
		if cfg.title != "" {
			panel.Label(cfg.title)
		}
		attachMorph(panel, trigger, cfg.placement, max(0, cfg.gap))
		phase, returning := float32(clock.Time), clock.Returning
		resolve := func() morph.Frame {
			from := morph.Endpoint{Bounds: rectOf(trigger), Radius: fromRadius}
			to := morph.Endpoint{Bounds: panel.LayoutBounds(), Radius: radius}
			return cfg.morphStyle.Resolve(from, to, morphDirection(panel, cfg.placement), phase, returning)
		}
		frame := resolve()
		pop.mergeRadius = frame.Merge
		// Keep the real trigger mounted for layout, focus and reversal.
		// Fade its pixels before the new content becomes interactive.
		trigger.Opacity(frame.Source)
		canvas.Opacity(frame.SurfaceOpacity(anchor.SurfaceTint))
		if frame.Source > 0 && frame.Source < 1 {
			trigger.Blur(3 * (1 - frame.Source))
			r, clipRadius := frame.TriggerClip()
			if a := rectOf(trigger); a.W > 0 && a.H > 0 && r.W > 0 && r.H > 0 {
				trigger.ClipInset(r.Y-a.Y, a.X+a.W-r.X-r.W, a.Y+a.H-r.Y-r.H, r.X-a.X, clipRadius)
			}
		}
		inert := !*open || frame.Content < .95
		panel.IgnoreInput(inert).AccessHidden(inert).Opacity(frame.Content)
		if target := panel.LayoutBounds(); target.W > 0 && target.H > 0 {
			r := frame.Body
			scale := 1 + .5*(1-frame.Content)
			x, y := (target.W-r.W/scale)/2, (target.H-r.H/scale)/2
			panel.ClipInset(y, x, y, x, frame.Radius/scale).Scale(scale, scale).
				Translate(r.X-target.X+(r.W-target.W)/2, r.Y-target.Y+(r.H-target.H)/2).
				Blur(5 * (1 - frame.Content))
		} else if frame.Content < 1 {
			panel.Opacity(0)
			c.AnimationFrame()
		}
		canvas.Draw(func(p *ui.Painter, _ ui.Rect) {
			// Read the final layout again so scroll, resize and content
			// changes move the glass in the same frame as the panel.
			f := resolve()
			if f.Bounds.W <= 0 || f.Bounds.H <= 0 || f.Source == 1 {
				return
			}
			f.Paint(p, t, surface.FromTrigger(f, anchor.SurfaceTint), cfg.morphBlur)
		})
		pop.dismissed = buildPanel(c, t, panel, open, content, cfg)
		if pop.dismissed && panel.FocusWithin() {
			trigger.Focus()
		}
	})
	if pop.dismissed && cfg.onDismiss != nil {
		cfg.onDismiss()
	}
	if *open != before {
		c.Invalidate()
	}
	return pop
}
