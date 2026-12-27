// Package skeleton draws Solid Glass's loading placeholder — translucent glass
// blocks with a soft sweeping shimmer that respects ReduceMotion — for mygo's
// native UI.
//
//	skeleton.New(220, 16)
//	skeleton.New(40, 40, skeleton.Circle(true))
//	skeleton.Lines(3, skeleton.Lens(true))
package skeleton

import (
	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/values"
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

// Skin selects the skeleton surface skin (Solid, Liquid, or Lens) and updates
// in place without rebuilding the skeleton when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Solid draws the skeleton as a muted glass block (default).
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the skeleton on mygo's glass plugin.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the skeleton with goglass's Liquid Glass.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the skeleton with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skinFn = nil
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

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type config struct {
	policy    face.SurfacePolicy
	circle    bool
	radius    float32
	radiusSet bool
	animated  bool
	skin      skin
	skinFn    func() theme.Skin
	face      ui.Material
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
	if cfg.face != nil {
		return skinCustom
	}
	if cfg.skinFn != nil {
		switch cfg.skinFn() {
		case theme.SkinLiquid:
			return skinLiquid
		case theme.SkinLens:
			return skinLens
		default:
			return skinSolid
		}
	}
	return cfg.skin
}

// Skeleton is a built skeleton placeholder element.
type Skeleton struct{ ui.Element }

const shimmerMs = 1500

// New builds a glass skeleton block of width w and height h in DIPs. Passing
// w <= 0 lets the caller size width with FillWidth() or Grow(1).
func New(w, h float32, opts ...Option) Skeleton {
	c := ui.Current()

	cfg := config{animated: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	radiusFor := func(t theme.Theme) float32 {
		if cfg.radiusSet {
			return cfg.radius
		}
		if cfg.circle {
			if w <= 0 {
				return h / 2
			}
			return min(w, h) / 2
		}
		return min(t.ControlRadius*0.7, h/2)
	}

	el := ui.Box().Style(sty.Height(h), sty.Radius(func() float32 { return radiusFor(readTheme()) }), sty.Shrink(0))
	if w > 0 {
		el.Style(sty.Width(w))
	}
	if !el.Valid() {
		return Skeleton{Element: el}
	}

	ui.Effect(func() {
		t := readTheme()
		sk := cfg.resolveSkin()
		if sk == skinLiquid || sk == skinLens || (sk == skinCustom && cfg.face != nil) {
			el.Material(materialFor(t, cfg, sk, h))
		} else {
			el.Material(nil)
		}
		el.Repaint()
	})

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		t := ui.Untrack(readTheme)
		sk := ui.Untrack(cfg.resolveSkin)
		hasMat := sk == skinLiquid || sk == skinLens || (sk == skinCustom && cfg.face != nil)
		rad := min(radiusFor(t), min(r.W, r.H)/2)
		reflect := sk == skinSolid && face.SolidRimEnabled(t, p.Preferences())
		if reflect {
			face.Control(p, r, rad, t.Hairline, t.Secondary, sty.Transparent, nil, t)
		} else if !hasMat || p.Preferences().ReduceTransparency {
			fill := t.Secondary
			face.Control(p, r, rad, t.Hairline, fill, t.Edge.Alpha(0.5),
				[]face.Line{{Y: t.Hairline, C: t.WellShade.Alpha(0.5)}}, t)
		}
		if cfg.animated && !p.Preferences().ReduceMotion {
			p.RepaintNext()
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
						{Color: sty.Transparent, At: 0},
						{Color: sty.RGB(255, 255, 255).Alpha(peak), At: 0.5},
						{Color: sty.Transparent, At: 1},
					},
				}, 0)
			})
		}
		// Keep the moving shimmer beneath the stationary reflection.
		if reflect {
			face.ControlEdge(p, r, rad, t, t.Edge.Alpha(0.5), t.ControlRim.Alpha(0.5))
		}
	})
	return Skeleton{Element: el}
}

// Lines builds n stacked text-line skeletons, with the last line shortened to
// 68% width to resemble a paragraph.
func Lines(n int, opts ...Option) ui.Element {
	col := ui.Column().Style(sty.Gap(8), sty.Width(sty.Fill))
	col.Children(func() {
		for i := range n {
			line := New(0, 12, opts...)
			if i == n-1 && n > 1 {
				line.Style(sty.Width(sty.Percent(68)))
			} else {
				line.Style(sty.Width(sty.Fill))
			}
		}
	})
	return col
}

func materialFor(t theme.Theme, cfg config, sk skin, h float32) ui.Material {
	switch sk {
	case skinLiquid:
		return face.Liquid{Style: glass.Clear, Tint: t.Muted}
	case skinLens:
		return liquid.Material{
			Style: liquid.Regular, Refraction: min(h*0.7, 16), Bezel: min(h*0.4, 10), Specular: true,
		}
	case skinCustom:
		return cfg.face
	}
	return nil
}
