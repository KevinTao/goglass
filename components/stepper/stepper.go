// Package stepper draws Solid Glass's numeric stepper — a glass pill with
// decrement (−), formatted value readout, and increment (+) controls — for
// mygo's native UI.
//
//	stepper.New(c, &app.copies, 1, 99,
//		stepper.Step(1),
//		stepper.OnChange(func(v float64) { ... }),
//	)
package stepper

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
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
	skin     skin
	face     ui.Material
}

// Stepper is a built numeric stepper element.
type Stepper struct {
	ui.Element
	changed bool
}

// Changed reports whether the value changed in this frame.
func (s Stepper) Changed() bool { return s.changed }

var (
	minusIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/></svg>`))
	plusIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="M12 5v14"/></svg>`))
)

type pane struct {
	blur glass.Blur
	fill ui.Color
}

func (m pane) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	m.blur.PaintMaterial(p, r, radii)
	p.FillRadii(r, radii, m.fill)
}

// New builds a glass numeric stepper bound to *value within [lo, hi].
func New(c *ui.Context, value *float64, lo, hi float64, opts ...Option) Stepper {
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

	var cur float64
	if value != nil {
		cur = clamp(*value, lo, hi)
		*value = cur
	} else {
		cur = lo
	}

	t := theme.Resolve(c)
	height, btnW, valMinW, fontSize, iconSize := sizeMetrics(cfg.size)
	radius := t.Radius

	el := ui.Row(c).Height(height).AlignItems(ui.Center).Radius(radius).Clip().
		TextColor(t.Foreground)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	en := el.AnimateTo("gg:step-en", motion.Bool(!cfg.disabled), motion.Color)
	if en < 1 {
		el.Opacity(0.5 + 0.5*en)
	}

	mat := materialFor(cfg)
	if mat != nil {
		el.Material(mat)
	} else {
		if t.ControlBlur > 0 {
			el.Material(pane{blur: glass.Blur{Radius: t.ControlBlur}, fill: t.Control})
		} else {
			el.Background(t.Control)
		}
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			face.Draw(p, r, radius, t.Hairline, ui.Color{}, t.Border, []face.Line{
				{Y: t.Hairline, C: t.Rim},
			}, 1)
		})
	}

	decDisabled := cfg.disabled || cur <= lo+1e-9
	incDisabled := cfg.disabled || cur >= hi-1e-9
	changed := false

	applyDelta := func(delta float64) {
		if value == nil || cfg.disabled {
			return
		}
		next := clamp(roundToStep(cur+delta, cfg.step), lo, hi)
		if math.Abs(next-cur) > 1e-12 {
			*value = next
			cur = next
			changed = true
		}
	}

	el.Children(func() {
		// Decrement button
		dec := ui.ButtonBase(c).Width(btnW).FillHeight().
			AlignItems(ui.Center).Justify(ui.Center).
			FocusRing(false).Label("Decrease").
			BorderWidth(0, t.Hairline, 0, 0).BorderColor(t.Border)
		decHov := dec.AnimateTo("gg:step-dec-hov", motion.Bool(!decDisabled && dec.Hovered()), motion.Color)
		decSc := motion.PressScale(dec, "gg:step-dec-press", !decDisabled && dec.Pressed(), 0.90)
		if decDisabled {
			dec.Disabled(true).TextColor(t.MutedText.Alpha(0.45))
		} else {
			dec.Cursor(ui.CursorPointer).TextColor(t.Foreground)
			if decHov > 0.01 {
				dec.Background(t.Hover.Alpha(decHov))
			}
		}
		dec.Children(func() {
			ic := ui.Icon(c, minusIcon).Size(iconSize, iconSize)
			if decSc != 1 {
				ic.Scale(decSc, decSc)
			}
		})
		if !decDisabled && dec.Clicked() {
			applyDelta(-cfg.step)
		}

		// Value display with subtle pop when value changes
		text := formatValue(cur, cfg.step, cfg.format)
		valBox := ui.Row(c).MinWidth(valMinW).Padding(0, 10).FillHeight().
			AlignItems(ui.Center).Justify(ui.Center)
		lastVal := ui.Local(valBox, "gg:step-last", func() float64 { return cur })
		if lastVal != nil && math.Abs(*lastVal-cur) > 1e-12 {
			*lastVal = cur
			valBox.Jump("gg:step-pop", 0)
		}
		pop := valBox.AnimateTo("gg:step-pop", 1, motion.Toggle)
		valBox.Children(func() {
			txt := ui.Text(c, text).FontSize(fontSize).FontWeight(500).TextColor(t.Foreground)
			if pop < 0.999 {
				s := 1 + 0.1*(1-pop)
				txt.Scale(s, s)
			}
		})

		// Increment button
		inc := ui.ButtonBase(c).Width(btnW).FillHeight().
			AlignItems(ui.Center).Justify(ui.Center).
			FocusRing(false).Label("Increase").
			BorderWidth(0, 0, 0, t.Hairline).BorderColor(t.Border)
		incHov := inc.AnimateTo("gg:step-inc-hov", motion.Bool(!incDisabled && inc.Hovered()), motion.Color)
		incSc := motion.PressScale(inc, "gg:step-inc-press", !incDisabled && inc.Pressed(), 0.90)
		if incDisabled {
			inc.Disabled(true).TextColor(t.MutedText.Alpha(0.45))
		} else {
			inc.Cursor(ui.CursorPointer).TextColor(t.Foreground)
			if incHov > 0.01 {
				inc.Background(t.Hover.Alpha(incHov))
			}
		}
		inc.Children(func() {
			ic := ui.Icon(c, plusIcon).Size(iconSize, iconSize)
			if incSc != 1 {
				ic.Scale(incSc, incSc)
			}
		})
		if !incDisabled && inc.Clicked() {
			applyDelta(cfg.step)
		}
	})

	if changed && cfg.onChange != nil {
		cfg.onChange(cur)
	}
	return Stepper{Element: el, changed: changed}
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
		return liquid.Material{Style: liquid.Regular, Refraction: 28, Bezel: 14, Specular: true}
	case skinCustom:
		return cfg.face
	}
	return nil
}
