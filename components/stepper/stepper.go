// Package stepper draws Solid Glass's numeric stepper — a glass pill with
// decrement (−), formatted value readout, and increment (+) controls — for
// mygo's native UI.
//
//	copies := ui.NewSignal(1.0)
//	stepper.New(copies, 1, 99,
//		stepper.Step(1),
//		stepper.OnChange(setCopies),
//	)
package stepper

import (
	"math"
	"strconv"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects the stepper's height and typography.
type Size int

const (
	SM Size = iota
	MD
	LG
)

// Sizes lists all stepper sizes.
var Sizes = []Size{SM, MD, LG}

func (s Size) String() string {
	switch s {
	case SM:
		return "sm"
	case MD:
		return "md"
	case LG:
		return "lg"
	}
	return "size(" + strconv.Itoa(int(s)) + ")"
}

func (s Size) apply(cfg *config) { cfg.size = s }

// Option configures a stepper before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Step sets the increment/decrement step size (1 by default).
func Step(step float64) Option {
	return optionFunc(func(cfg *config) { cfg.step = step })
}

// Format sets a custom formatter for the displayed value.
func Format(fn func(float64) string) Option {
	return optionFunc(func(cfg *config) { cfg.format = fn })
}

// Label sets the accessible name of the stepper. Supports reactive
// ui.StringValue.
func Label[V ui.StringValue](name V) Option {
	return optionFunc(func(cfg *config) { cfg.label = values.String(name) })
}

// Disabled greys out the stepper and ignores interaction. Supports reactive
// ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = values.Bool(disabled) })
}

// OnChange runs fn whenever the stepper's value changes.
func OnChange(fn func(float64)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Solid draws the stepper as the stylesheet's glass pill (default). Supports
// reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the stepper on mygo's glass plugin. Supports reactive
// ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the stepper with goglass's Liquid Glass. Supports reactive
// ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Skin selects the stepper's surface material family (Solid, Liquid, or Lens)
// and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the stepper with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = m
	})
}

// Pill rounds the stepper into a capsule (radius = height / 2).
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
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
	policy   face.SurfacePolicy
	size     Size
	step     float64
	format   func(float64) string
	label    func() string
	disabled func() bool
	onChange func(float64)
	pill     bool
	skin     skin
	skinFunc func() theme.Skin
	face     ui.Material
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
	if cfg.skinFunc != nil {
		switch cfg.skinFunc() {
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

func (cfg config) isDisabled() bool { return cfg.disabled != nil && cfg.disabled() }

// Stepper is a built numeric stepper element.
type Stepper struct {
	ui.Element
}

var (
	minusIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/></svg>`))
	plusIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="M12 5v14"/></svg>`))
)

// New builds a glass numeric stepper bound to value within [lo, hi]. Clicking
// the minus/plus buttons automatically writes the new value back to value and
// invokes OnChange.
func New(value *ui.Signal[float64], lo, hi float64, opts ...Option) Stepper {
	c := ui.Current()

	cfg := config{size: MD, step: 1}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if hi < lo {
		lo, hi = hi, lo
	}
	if cfg.step <= 0 || math.IsNaN(cfg.step) || math.IsInf(cfg.step, 0) {
		cfg.step = 1
	}

	if value == nil {
		value = ui.NewSignal(lo)
		cfg.disabled = values.Bool(true)
	}
	cur := func() float64 { return clamp(value.Get(), lo, hi) }
	if v := ui.Untrack(cur); v != value.Peek() {
		value.Set(v)
	}
	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	height, btnW, valMinW, fontSize, iconSize := sizeMetrics(cfg.size)
	radiusFor := func(t theme.Theme) float32 {
		if cfg.pill {
			return height / 2
		}
		return t.Radius
	}

	el := ui.Row().Style(sty.Height(height), sty.Align(sty.Center), sty.Radius(func() float32 { return radiusFor(readTheme()) }), sty.Overflow(sty.Clip), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	if cfg.label != nil {
		el.Label(cfg.label)
	}
	el.Style(sty.Opacity(func() float32 {
		if cfg.isDisabled() {
			return .5
		}
		return 1
	}))
	var isSolid bool
	var prevMat ui.Material
	ui.Effect(func() {
		readTheme()
		mat := materialFor(cfg)
		if mat != nil {
			isSolid = false
			mat = liquid.PreserveInteraction(mat, prevMat)
			prevMat = mat
			el.Material(mat)
		} else {
			isSolid = true
			prevMat = nil
			face.ApplySurfacePane(el, readTheme, func(t theme.Theme) (float32, sty.Color) { return t.ControlBlur, t.Control })
		}
		el.Repaint()
	})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if !isSolid {
			return
		}
		t := ui.Untrack(readTheme)
		face.Control(p, r, radiusFor(t), t.Hairline, sty.Color{}, t.Border, []face.Line{
			{Y: t.Hairline, C: t.Rim},
		}, t)
	})

	control := func(label string, icon *ui.SVG, delta float32, leftBorder, rightBorder bool, disabled func() bool) {
		btn := ui.ButtonBase().Style(
			sty.Width(btnW), sty.Height(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer),
			sty.Dynamic(func() sty.Attr {
				t := readTheme()
				var left, right float32
				if leftBorder {
					left = t.Hairline
				}
				if rightBorder {
					right = t.Hairline
				}
				return sty.Of(
					sty.BorderWidth(0, right, 0, left),
					sty.BorderColor(t.Border),
					sty.TextColor(t.Foreground),
					sty.Disabled(sty.TextColor(t.MutedText.Alpha(.45))),
				)
			}),
		).Label(label).Disabled(disabled)
		hover := ui.NewSignal(false)
		btn.OnHover(hover.Set)
		hov := ui.AnimateTo(func() float32 { return motion.Bool(hover.Get() && !disabled()) }, motion.Color)
		btn.Style(sty.Background(func() sty.Color { return readTheme().Hover.Alpha(hov.Get()) }))
		sc := motion.PressScale(btn, .9)
		btn.Children(func() { ui.Icon(icon).Style(sty.Width(iconSize), sty.Height(iconSize), sty.Scale(sc.Get)) })
		btn.OnClick(func() {
			v := cur()
			places := max(values.Precision(v), values.Precision(cfg.step))
			next := clamp(values.RoundDecimal(v+float64(delta)*cfg.step, places), lo, hi)
			if next == v {
				return
			}
			value.Set(next)
			el.SetChanged()
			if cfg.onChange != nil {
				cfg.onChange(next)
			}
		})
	}
	el.Children(func() {
		control("Decrease", minusIcon, -1, false, true, func() bool { return cfg.isDisabled() || cur() <= lo })
		pop := ui.NewAnimated(1, motion.Toggle)
		ui.Watch(cur, func(v, prev float64) {
			if v != prev {
				pop.Jump(1.1)
				pop.Set(1)
			}
		})
		ui.Row().Style(sty.MinWidth(valMinW), sty.Padding(0, 10), sty.Height(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
			ui.Text(func() string { return formatValue(cur(), cfg.step, cfg.format) }).Style(sty.FontSize(fontSize), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.Scale(pop.Get))
		})
		control("Increase", plusIcon, 1, true, false, func() bool { return cfg.isDisabled() || cur() >= hi })
	})
	return Stepper{Element: el}
}

func sizeMetrics(s Size) (height, btnW, valMinW, fontSize, iconSize float32) {
	switch s {
	case SM:
		return 28, 28, 38, 12.5, 13
	case LG:
		return 40, 38, 52, 15, 16
	default:
		return 34, 32, 44, 13.5, 14
	}
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func formatValue(v, step float64, custom func(float64) string) string {
	if custom != nil {
		return custom(v)
	}
	prec := max(values.Precision(v), values.Precision(step))
	return strconv.FormatFloat(v, 'f', prec, 64)
}

func materialFor(cfg config) ui.Material {
	switch cfg.resolveSkin() {
	case skinLiquid:
		return face.Liquid{}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Refraction: 28, Bezel: 14, Specular: true}.Enhanced()
	case skinCustom:
		return cfg.face
	}
	return nil
}
