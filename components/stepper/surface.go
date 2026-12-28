package stepper

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/glassgroup"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

type slot struct {
	el       ui.Element
	disabled func() bool
	hover    *ui.Animated
	pull     glassgroup.Pull
	glow     func() (float32, float32, float32)
}

type pose struct{ x, y, sx, sy float32 }

func (cfg config) bindSurface(root ui.Element, slots *[3]slot, readTheme func() theme.Theme, merge func() float32, fx *ui.Memo[feedback.Result]) {
	// Move the readout slightly with either button, but don't transmit a
	// drag through the readout to the opposite button.
	poseFor := func(i int) pose {
		var x, y, lift, otherX, otherY float32
		if i == center {
			otherX = slots[minus].pull.X.Get() + slots[plus].pull.X.Get()
			otherY = slots[minus].pull.Y.Get() + slots[plus].pull.Y.Get()
		} else {
			pull := slots[i].pull
			x, y, lift = pull.X.Get(), pull.Y.Get(), pull.Lift.Get()
		}
		tx, ty, sx, sy := glassgroup.Pose(slots[i].el.LayoutBounds(), x, y, lift, otherX, otherY, merge(), fx.Get().Gain)
		return pose{tx, ty, sx, sy}
	}
	for i := range slots {
		s := &slots[i]
		s.el.Style(sty.Dynamic(func() sty.Attr {
			pose := poseFor(i)
			if i == center {
				return sty.Translate(pose.x, pose.y)
			}
			return sty.Of(sty.Translate(pose.x, pose.y), sty.ScaleX(pose.sx), sty.ScaleY(pose.sy))
		}))
		if i != center {
			s.el.Draw(func(p *ui.Painter, b ui.Rect) {
				strength, x, y := s.glow()
				if strength <= .004 || ui.Untrack(s.disabled) {
					return
				}
				t := ui.Untrack(readTheme)
				radius := t.ControlRadius
				if cfg.pill {
					radius = min(b.W, b.H) / 2
				}
				glow.Draw(p, b, radius, b.X+x, b.Y+y, strength*fx.Peek().Gain, t.Dark)
			})
		}
	}

	var custom liquid.Material
	independent := false
	switch mat := cfg.face.(type) {
	case nil:
	case liquid.Material:
		custom = mat
	case *liquid.Material:
		if mat != nil {
			custom = *mat
		}
	default:
		independent = true
		// Keep third-party material attachment and update hooks intact.
		ui.Effect(func() {
			flat := readTheme().FlatSurface
			for _, s := range slots {
				if flat {
					s.el.Material(nil)
				} else {
					s.el.Material(mat)
				}
			}
		})
	}
	ui.Effect(func() {
		readTheme()
		cfg.resolveSkin()
		merge()
		fx.Get()
		for i, s := range slots {
			s.hover.Get()
			s.disabled()
			if tint := cfg.parts[i].TintFunc; tint != nil {
				tint()
			}
			if i != center {
				s.pull.Track()
			}
		}
		root.Repaint()
	})

	root.Draw(func(p *ui.Painter, bounds ui.Rect) {
		t := ui.Untrack(readTheme)
		flat := t.FlatSurface || p.Preferences().HighContrast || p.Preferences().ReduceTransparency
		skin := ui.Untrack(cfg.resolveSkin)
		if independent && !flat {
			return
		}
		k := ui.Untrack(merge)
		solid := skin == glassgroup.Solid && k <= .5
		var panes [3]liquid.Pane
		var rest [3]ui.Rect
		var press [3]float32
		for i, s := range slots {
			r, ok := glassgroup.LocalBounds(s.el, root)
			if !ok {
				return
			}
			rest[i] = glassgroup.ShiftRect(r, bounds.X, bounds.Y)
			pose := ui.Untrack(func() pose { return poseFor(i) })
			box := glassgroup.TransformRect(rest[i], pose.x, pose.y, pose.sx, pose.sy)
			radii := corner.Capsule(box.W, box.H)
			if !cfg.pill {
				radii = corner.FitRadii(box.W, box.H, corner.Uniform(t.ControlRadius))
			}
			tint := cfg.parts[i].Tint
			if read := cfg.parts[i].TintFunc; read != nil {
				tint = ui.Untrack(read)
			}
			if tint.A == 0 && skin == glassgroup.Custom {
				tint = custom.Tint
			}
			f := glassgroup.Face{Tint: p.Theme().Resolve(tint), Disabled: ui.Untrack(s.disabled), Hover: s.hover.Peek()}
			if i != center {
				f.Press = s.pull.Lift.Peek() * fx.Peek().Gain
			}
			press[i] = f.Press
			switch {
			case flat:
				f.PaintFlat(p, box, radii, t)
			case solid:
				f.PaintSolid(p, box, radii, t)
			default:
				if t.Contact.A > 0 {
					p.Shadow(box, radii[0], 0, 1, 4, 0, t.Contact)
				}
				panes[i] = liquid.Pane{Box: box, Radii: radii, Tint: f.MorphTint(skin, t)}
			}
		}
		if flat || solid {
			return
		}
		var joins [2]float32
		gap := func(a, b ui.Rect) float32 { return b.X - a.X - a.W }
		for i := range joins {
			delta := gap(rest[i], rest[i+1]) - gap(panes[i].Box, panes[i+1].Box)
			joins[i] = glassgroup.Bridge(k, 1, delta, max(press[i], press[i+1]))
		}
		liquid.PaintTrio(p, glassgroup.MaterialFor(skin, custom, t), panes, joins, cfg.pill, cfg.groupBlend)
	})
}
