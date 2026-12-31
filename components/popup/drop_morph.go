package popup

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/morph"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Use the laid-out endpoints, including any flips made by AttachTo.
func dropDirection(a, b ui.Rect, horizontal bool) (morph.Direction, ui.Point) {
	if horizontal {
		if b.X+b.W/2 < a.X+a.W/2 {
			return morph.Left, ui.Point{X: -1}
		}
		return morph.Right, ui.Point{X: 1}
	}
	if b.Y+b.H/2 < a.Y+a.H/2 {
		return morph.Up, ui.Point{Y: -1}
	}
	return morph.Down, ui.Point{Y: 1}
}

func directionVector(d morph.Direction) ui.Point {
	switch d {
	case morph.Left:
		return ui.Point{X: -1}
	case morph.Right:
		return ui.Point{X: 1}
	case morph.Up:
		return ui.Point{Y: -1}
	default:
		return ui.Point{Y: 1}
	}
}

func applyDrop(c *ui.Context, t theme.Theme, anchor Anchor, canvas, panel ui.Element, cfg config, progress float32, open bool, fadeTrigger func(float32)) float32 {
	trigger := anchor.Element
	radius, cap := cfg.radius, anchor.CornerRadius
	lens := liquid.Material{Style: liquid.Regular, Refraction: 44, Bezel: 20, Specular: true, Tint: cfg.tint}
	if cfg.skin == skinCustom {
		lens = cfg.customMat
	}
	surface := morph.NewDropSurface(c, t, cfg.skin, applyOptics(lens, cfg))
	contract := fadeTrigger != nil && anchor.ReplaceSurface != nil
	anchorBounds := func() ui.Rect {
		if a := trigger.LayoutBounds(); a.W > 0 && a.H > 0 {
			return a
		}
		return rectOf(trigger)
	}
	resolve := func(a, b ui.Rect) (morph.DropFrame, ui.Point) {
		d := morphDirection(trigger, panel, cfg.placement)
		return morph.ResolveDrop(morph.Endpoint{Bounds: a, Radius: cap}, morph.Endpoint{Bounds: b, Radius: radius}, d, progress, contract), directionVector(d)
	}
	a, b := anchorBounds(), panel.LayoutBounds()
	f, v := resolve(a, b)

	// Replace only the face behind the button's custom label. Draw the
	// outward half above neighboring controls, using the same contour.
	if contract && progress > 0 {
		if f.Bar.W > 0 {
			fadeTrigger(f.Label)
		}
	}
	if anchor.ReplaceSurface != nil && (f.Joined() || (contract && progress > 0 && f.Bar.W > 0)) {
		back, _ := splitAtTrigger(a, b, v)
		anchor.ReplaceSurface(func(p *ui.Painter, box ui.Rect) {
			dx, dy := box.X-a.X, box.Y-a.Y
			if !f.Joined() {
				bar := f.Bar
				bar.X += dx
				bar.Y += dy
				r := min(bar.W, bar.H) / 2
				p.Shadow(bar, r, 0, 3, 9, -2, t.Lift)
				surface.Paint(p, bar, r)
			} else {
				backLocal := back
				backLocal.X += dx
				backLocal.Y += dy
				p.Clip(backLocal, 0, func() { f.PaintJoined(p, surface, dx, dy) })
			}
			if contract && f.Chevron > 0 {
				x, y := box.X+box.W/2, box.Y+box.H/2
				// The chevron points back toward the source.
				path := new(ui.Path).MoveTo(x+v.X*2-4*v.Y, y+v.Y*2+4*v.X).
					LineTo(x-v.X*2, y-v.Y*2).
					LineTo(x+v.X*2+4*v.Y, y+v.Y*2-4*v.X)
				p.StrokePath(path, 1.5, t.Foreground.Alpha(f.Chevron))
			}
		})
	} else if anchor.ReplaceSurface != nil {
		// A custom anchor without label contraction regains its own
		// painter as soon as the filament breaks.
		anchor.ReplaceSurface(nil)
	}
	ready := open && (progress >= 1 || f.Content == 1)
	panel.IgnoreInput(!ready).AccessHidden(!ready)
	if progress >= 1 {
		canvas.Draw(nil)
		panel.Style(sty.Opacity(1), sty.ScaleX(1), sty.ScaleY(1), sty.Translate(0, 0))
		panel.Style(sty.Shadow(sty.BoxShadow{X: 0, Y: 6, Blur: 18, Spread: -4, Color: t.Lift}))
		surface.Control(c, panel, panel, radius)
	} else {
		panel.Material(nil)
		panel.Draw(nil).Style(sty.Shadow(sty.BoxShadow{}))
		if f.Scale > 0 && b.W > 0 && b.H > 0 {
			r := f.Body
			panel.Style(sty.Opacity(f.Content), sty.ScaleX(f.Scale), sty.ScaleY(f.Scale), sty.Translate(r.X-b.X+(r.W-b.W)/2, r.Y-b.Y+(r.H-b.H)/2))
		} else {
			panel.Style(sty.Opacity(0), sty.ScaleX(1), sty.ScaleY(1), sty.Translate(0, 0))
		}
		canvas.Draw(func(p *ui.Painter, _ ui.Rect) {
			a, b := anchorBounds(), panel.LayoutBounds()
			if b.W <= 0 || b.H <= 0 {
				return
			}
			frame, v := resolve(a, b)
			if frame.Joined() {
				_, front := splitAtTrigger(a, b, v)
				p.Clip(front, 0, func() { frame.PaintJoined(p, surface, 0, 0) })
			} else if frame.Body.W > 0 && frame.Body.H > 0 {
				p.Shadow(frame.Body, frame.Radius, 0, 6, 18, -4, t.Lift)
				surface.Paint(p, frame.Body, frame.Radius)
			}
		})
	}
	return f.Neck / 2
}
