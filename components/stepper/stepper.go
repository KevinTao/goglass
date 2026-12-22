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
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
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

// Label sets the accessible name of the stepper.
func Label(name string) Option {
	return optionFunc(func(cfg *config) { cfg.label = name })
}

// Disabled greys out the stepper and ignores interaction.
func Disabled(disabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = disabled })
}

// OnChange runs fn whenever the stepper's value changes.
func OnChange(fn func(float64)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Solid draws the stepper as the stylesheet's glass pill (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the stepper on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the stepper with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the stepper with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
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

type config struct {
	size     Size
	step     float64
	format   func(float64) string
	label    string
	disabled bool
	onChange func(float64)
	pill     bool
	skin     skin
	face     ui.Material
}

// Stepper is a built numeric stepper element.
type Stepper struct {
	ui.Element
}

var (
	minusIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/></svg>`))
	plusIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="M12 5v14"/></svg>`))
)

// New builds a glass numeric stepper bound to value within [lo, hi].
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
		cfg.disabled = true
	}
	cur := func() float64 { return clamp(value.Get(), lo, hi) }
	if v := ui.Untrack(cur); v != value.Peek() {
		value.Set(v)
	}
	readTheme := theme.Track(c)
	height, btnW, valMinW, fontSize, iconSize := sizeMetrics(cfg.size)
	radiusFor := func(t theme.Theme) float32 {
		if cfg.pill {
			return height / 2
		}
		return t.Radius
	}

	el := ui.Row().Style(sty.Height(height), sty.Align(sty.Center), sty.Radius(func() float32 { return radiusFor(readTheme()) }), sty.Overflow(sty.Clip), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.disabled {
		el.Style(sty.Opacity(.5))
	}
	mat := materialFor(cfg)
	if mat != nil {
		el.Material(mat)
	} else {
		face.ApplyThemedPaneFrom(el, readTheme, func(t theme.Theme) (float32, sty.Color) { return t.ControlBlur, t.Control })
		ui.Effect(func() { readTheme(); el.Repaint() })
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			face.Draw(p, r, radiusFor(t), t.Hairline, sty.Color{}, t.Border, []face.Line{
				{Y: t.Hairline, C: t.Rim},
			}, 1)
		})
	}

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
			next := clamp(roundToStep(cur()+float64(delta)*cfg.step, cfg.step), lo, hi)
			if math.Abs(next-cur()) <= 1e-12 {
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
		control("Decrease", minusIcon, -1, false, true, func() bool { return cfg.disabled || cur() <= lo+1e-9 })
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
		control("Increase", plusIcon, 1, true, false, func() bool { return cfg.disabled || cur() >= hi-1e-9 })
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

func roundToStep(v, step float64) float64 {
	prec := stepPrecision(step)
	pow := math.Pow10(prec)
	return math.Round(v*pow) / pow
}

func stepPrecision(step float64) int {
	s := strconv.FormatFloat(step, 'f', -1, 64)
	if idx := strings.IndexByte(s, '.'); idx >= 0 {
		return len(s) - idx - 1
	}
	return 0
}

func formatValue(v, step float64, custom func(float64) string) string {
	if custom != nil {
		return custom(v)
	}
	prec := stepPrecision(step)
	if prec == 0 {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return strconv.FormatFloat(v, 'f', prec, 64)
}

func materialFor(cfg config) ui.Material {
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Refraction: 28, Bezel: 14, Specular: true}.Enhanced()
	case skinCustom:
		return cfg.face
	}
	return nil
}
