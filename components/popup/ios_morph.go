package popup

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/morph"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/theme"
)

// IOSMorph expands the trigger itself into the panel. The placement names
// describe growth from a shared edge: BottomEnd keeps the top end aligned
// while the menu grows down and toward the start. Without IOSMorph the
// popup separates from the trigger as usual.
func IOSMorph() Option { return optionFunc(func(cfg *config) { cfg.mode = iosMode }) }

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

// Use the resolved side so a window-edge flip reverses the morph.
func morphDirection(trigger, panel ui.Element, placement Placement) morph.Direction {
	switch panel.AttachedPlacement().Side {
	case ui.SideLeft:
		return morph.Left
	case ui.SideRight:
		return morph.Right
	case ui.SideTop:
		return morph.Up
	case ui.SideBottom:
		return morph.Down
	default:
		d, _ := dropDirection(trigger.LayoutBounds(), panel.LayoutBounds(), placement.horizontal())
		return d
	}
}

func applyIOS(c *ui.Context, t theme.Theme, anchor Anchor, canvas, panel ui.Element, cfg config, clock *morph.Transition, open bool) float32 {
	trigger := anchor.Element
	fromRadius, radius := anchor.CornerRadius, cfg.radius
	if cfg.bounce >= 0 {
		cfg.morphStyle.Bounce = float32(cfg.bounce)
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

	phase, returning := float32(clock.Time), clock.Returning
	anchorBounds := func() ui.Rect {
		if a := trigger.LayoutBounds(); a.W > 0 && a.H > 0 {
			return a
		}
		return rectOf(trigger)
	}
	resolve := func() morph.Frame {
		from := morph.Endpoint{Bounds: anchorBounds(), Radius: fromRadius}
		to := morph.Endpoint{Bounds: panel.LayoutBounds(), Radius: radius}
		return cfg.morphStyle.Resolve(from, to, morphDirection(trigger, panel, cfg.placement), phase, returning)
	}
	frame := resolve()

	// Keep the real trigger mounted for layout, focus and reversal.
	// Flow its pixels with the morphing glass as it dissolves into the drop.
	trigger.Style(sty.Opacity(frame.Source), sty.ScaleX(1), sty.ScaleY(1), sty.Translate(0, 0), sty.ClipInset(sty.Inset{Percent: true})).Blur(0)
	canvas.Style(sty.Opacity(frame.SurfaceOpacity(anchor.SurfaceTint)))
	if frame.Source > 0 && frame.Source < 1 {
		fade := 1 - frame.Source
		trigger.Blur(3 * fade)
		r, clipRadius := frame.TriggerClip()
		if a := anchorBounds(); a.W > 0 && a.H > 0 && r.W > 0 && r.H > 0 {
			scale := 1 + .14*fade
			dx := (frame.Bounds.X + frame.Bounds.W/2 - (a.X + a.W/2)) * .35 * fade
			dy := (frame.Bounds.Y + frame.Bounds.H/2 - (a.Y + a.H/2)) * .35 * fade
			cx, cy := a.X+a.W/2+dx, a.Y+a.H/2+dy
			left := (r.X-cx)/scale + a.W/2
			top := (r.Y-cy)/scale + a.H/2
			right := a.W - ((r.X+r.W-cx)/scale + a.W/2)
			bottom := a.H - ((r.Y+r.H-cy)/scale + a.H/2)
			trigger.Style(
				sty.ScaleX(scale), sty.ScaleY(scale), sty.Translate(dx, dy),
				sty.ClipInset(sty.Inset{Top: top, Right: right, Bottom: bottom, Left: left, Radius: clipRadius / scale}),
			)
		}
	}
	inert := !open || frame.Content < .95
	panel.IgnoreInput(inert).AccessHidden(inert).Style(sty.Opacity(frame.Content))
	if target := panel.LayoutBounds(); target.W > 0 && target.H > 0 {
		r := frame.Bounds
		scale := 1 + .5*(1-frame.Content)
		x, y := (target.W-r.W/scale)/2, (target.H-r.H/scale)/2
		panel.Style(sty.ClipInset(sty.Inset{Top: y, Right: x, Bottom: y, Left: x, Radius: frame.Radius / scale}), sty.ScaleX(scale), sty.ScaleY(scale), sty.Translate(r.X-target.X+(r.W-target.W)/2, r.Y-target.Y+(r.H-target.H)/2)).
			Blur(5 * (1 - frame.Content))
	} else if frame.Content < 1 {
		panel.Style(sty.Opacity(0))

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
	return frame.Merge
}
