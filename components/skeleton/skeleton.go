// Package skeleton draws Solid Glass's loading placeholder — translucent glass
// blocks with a soft sweeping shimmer that respects ReduceMotion — for mygo's
// native UI.
//
//	skeleton.New(c, 220, 16)
//	skeleton.New(c, 40, 40, skeleton.Circle(true))
//	skeleton.Lines(c, 3, skeleton.Lens(true))
package skeleton

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Option configures a skeleton before New or Lines builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Circle rounds the skeleton into a full circle / pill.
func Circle(circle bool) Option {
	return optionFunc(func(cfg *config) { cfg.circle = circle })
}

// Radius overrides the corner radius in DIPs.
func Radius(radius float32) Option {
	return optionFunc(func(cfg *config) { cfg.radius = radius; cfg.radiusSet = true })
}

// Animated enables or disables the sweeping shimmer (true by default; always
// paused under ReduceMotion).
func Animated(animated bool) Option {
	return optionFunc(func(cfg *config) { cfg.animated = animated })
}

// Solid draws the skeleton as a muted glass block (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the skeleton on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the skeleton with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the skeleton with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.face = m
	})
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	circle    bool
	radius    float32
	radiusSet bool
	animated  bool
	skin      skin
	face      ui.Material
}

// Skeleton is a built skeleton placeholder element.
type Skeleton struct{ ui.Element }

const shimmerMs = 1500

// New builds a glass skeleton block of width w and height h in DIPs. Passing
// w <= 0 lets the caller size width with FillWidth() or Grow(1).
func New(c *ui.Context, w, h float32, opts ...Option) Skeleton {
	cfg := config{animated: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	radius := min(t.ControlRadius*0.7, h/2)
	if cfg.circle {
		radius = min(w, h) / 2
		if w <= 0 {
			radius = h / 2
		}
	}
	if cfg.radiusSet {
		radius = cfg.radius
	}

	el := ui.Box(c).Height(h).Radius(radius).Shrink(0)
	if w > 0 {
		el.Width(w)
	}
	if !el.Valid() {
		return Skeleton{Element: el}
	}

	mat := materialFor(t, cfg, h)
	if mat != nil {
		el.Material(mat)
	}

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		rad := min(radius, min(r.W, r.H)/2)
		if mat == nil || p.Preferences().ReduceTransparency {
			fill := t.Secondary
			face.Draw(p, r, rad, t.Hairline, fill, t.Edge.Alpha(0.5),
				[]face.Line{{Y: t.Hairline, C: t.WellShade.Alpha(0.5)}}, 1)
		}
		if cfg.animated && !p.Preferences().ReduceMotion {
			p.AnimationFrame()
			phase := float32(p.Now().UnixMilli()%shimmerMs) / shimmerMs
			bandW := max(r.W*0.45, 48)
			x := r.X - bandW + (r.W+2*bandW)*phase
			peak := float32(0.32)
			if t.Dark {
				peak = 0.14
			}
			p.Clip(r, rad, func() {
				p.FillGradient(ui.Rect{X: x, Y: r.Y, W: bandW, H: r.H}, ui.LinearGradient{
					Angle: 90,
					Stops: []ui.GradientStop{
						{Color: ui.Transparent, At: 0},
						{Color: ui.RGB(255, 255, 255).Alpha(peak), At: 0.5},
						{Color: ui.Transparent, At: 1},
					},
				}, 0)
			})
		}
	})
	return Skeleton{Element: el}
}

// Lines builds n stacked text-line skeletons, with the last line shortened to
// 68% width to resemble a paragraph.
func Lines(c *ui.Context, n int, opts ...Option) ui.Element {
	col := ui.Column(c).Gap(8).FillWidth()
	col.Children(func() {
		for i := range n {
			line := New(c, 0, 12, opts...)
			if i == n-1 && n > 1 {
				line.WidthPercent(68)
			} else {
				line.FillWidth()
			}
		}
	})
	return col
}

func materialFor(t theme.Theme, cfg config, h float32) ui.Material {
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Style: glass.Clear, Tint: t.Muted}
	case skinLens:
		return liquid.Material{
			Style: liquid.Regular, Refraction: min(h*0.7, 16), Bezel: min(h*0.4, 10), Specular: true,
		}
	case skinCustom:
		return cfg.face
	}
	return nil
}
