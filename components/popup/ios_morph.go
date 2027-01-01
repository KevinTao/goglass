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

// MorphPull draws a panel out of the edge of its shrinking trigger, then
// springs back over it. Use with IOSMorph for wide anchors such as a tag bar.
// Pass the full-size child that paints the trigger. Its parent stays fixed
// so the attached panel measures against the resting width.
func MorphPull(face ui.Element) Option {
	return optionFunc(func(cfg *config) {
		cfg.pullFace = face
		cfg.morphStyle.Pull = face.Valid()
	})
}

func (cfg config) iosFace(trigger ui.Element) ui.Element {
	if cfg.morphStyle.Pull {
		return cfg.pullFace
	}
	return trigger
}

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
	face := cfg.iosFace(trigger)
	face.Style(sty.Opacity(frame.Source), sty.ScaleX(1), sty.ScaleY(1), sty.Translate(0, 0), sty.ClipInset(sty.Inset{Percent: true})).Blur(0)
	opacity := frame.SurfaceOpacity(anchor.SurfaceTint)
	if cfg.morphStyle.Pull && !t.FlatSurface && !c.Preferences().ReduceTransparency {
		// The shader fades just the upper lobe over the live trigger.
		// Give the emerging body its own coverage as soon as it clears the bar.
		opacity = min(1, 6*frame.Growth)
	}
	canvas.Style(sty.Opacity(opacity))
	if frame.Source > 0 && frame.Source < 1 {
		fade := 1 - frame.Source
		face.Blur(3 * fade)
		r, clipRadius := frame.TriggerClip()
		a := anchorBounds()
		if cfg.morphStyle.Pull && a.W > 0 && a.H > 0 {
			// Carry the entire label with the shrinking lobe, without cropping it.
			bar := frame.Tail
			face.Style(sty.ScaleX(bar.W/a.W), sty.ScaleY(bar.H/a.H),
				sty.Translate(bar.X-a.X+(bar.W-a.W)/2, bar.Y-a.Y+(bar.H-a.H)/2))
		} else if a.W > 0 && a.H > 0 && r.W > 0 && r.H > 0 {
			if face == trigger {
				// Never translate or scale the anchor element itself: ui.AttachTo
				// reads shownBox(trigger), so moving the anchor feeds back into
				// panel placement and causes vertical flicker near window edges.
				left := r.X - a.X
				top := r.Y - a.Y
				right := (a.X + a.W) - (r.X + r.W)
				bottom := (a.Y + a.H) - (r.Y + r.H)
				face.Style(
					sty.ClipInset(sty.Inset{Top: top, Right: right, Bottom: bottom, Left: left, Radius: clipRadius}),
				)
			} else {
				scale := 1 + .14*fade
				dx := (frame.Bounds.X + frame.Bounds.W/2 - (a.X + a.W/2)) * .35 * fade
				dy := (frame.Bounds.Y + frame.Bounds.H/2 - (a.Y + a.H/2)) * .35 * fade
				cx, cy := a.X+a.W/2+dx, a.Y+a.H/2+dy
				left := (r.X-cx)/scale + a.W/2
				top := (r.Y-cy)/scale + a.H/2
				right := a.W - ((r.X+r.W-cx)/scale + a.W/2)
				bottom := a.H - ((r.Y+r.H-cy)/scale + a.H/2)
				face.Style(
					sty.ScaleX(scale), sty.ScaleY(scale), sty.Translate(dx, dy),
					sty.ClipInset(sty.Inset{Top: top, Right: right, Bottom: bottom, Left: left, Radius: clipRadius / scale}),
				)
			}
		}
	}
	inert := !open || frame.Content < .95
	panel.IgnoreInput(inert).AccessHidden(inert).Style(sty.Opacity(frame.Content))
	if target := panel.LayoutBounds(); target.W > 0 && target.H > 0 {
		r := frame.Bounds
		scale := 1 + .5*(1-frame.Content)
		if cfg.morphStyle.Pull {
			// Keep the content inside the growing body, clear of the neck.
			r = frame.Body
			panel.Style(sty.Origin(.5, .5))
			scale = max(.01, min(r.W/target.W, r.H/target.H))
		}
		x, y := (target.W-r.W/scale)/2, (target.H-r.H/scale)/2
		clip := sty.Inset{Top: y, Right: x, Bottom: y, Left: x, Radius: frame.Radius / scale}
		if !clip.IsSet() {
			clip.Percent = true // explicitly clear the last animated inset
		}
		panel.Style(sty.ClipInset(clip), sty.ScaleX(scale), sty.ScaleY(scale), sty.Translate(r.X-target.X+(r.W-target.W)/2, r.Y-target.Y+(r.H-target.H)/2)).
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
