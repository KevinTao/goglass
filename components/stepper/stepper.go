// Package stepper draws two circular buttons joined to a numeric pill.
// Activating a button writes the bounded result to the signal before OnChange.
//
//	copies := ui.NewSignal(1.0)
//	stepper.New(copies, 1, 99,
//	    stepper.Label("Copies"),
//	    stepper.Gap(4), stepper.Merge(14),
//	    stepper.Readout(stepper.Part{Style: []sty.Attr{sty.MinWidth(64)}}),
//	)
package stepper

import (
	"math"
	"strconv"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glassgroup"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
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

// OnChange runs fn after a button changes the value. External signal
// updates refresh the readout without invoking fn.
func OnChange(fn func(float64)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Solid uses the frosted glass group finish (default). Supports
// reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	return Skin(values.BoolSkin(solid, theme.SkinSolid, theme.SkinDefault))
}

// Liquid uses the clear Glass Pair finish. Supports reactive
// ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	return Skin(values.BoolSkin(liquid, theme.SkinLiquid, theme.SkinSolid))
}

// Lens draws the stepper with goglass's Liquid Glass. Supports reactive
// ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	return Skin(values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid))
}

// Skin selects the stepper's surface material family (Solid, Liquid, or Lens)
// and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.face = nil
	})
}

// LiquidWith uses liquid.Material for the joined surface. Other MyGo
// materials attach to each part individually, without liquid bridges.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = nil
		cfg.face = m
	})
}

// Pill selects circular buttons and a capsule readout (default). False
// uses the theme control radius on all three parts.
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
}

// State supplies reactive readers to custom content. Read them inside
// ui.Text, reactive styles or another tracked scope.
type State struct {
	Value    func() float64
	Text     func() string
	Disabled func() bool
	Hovered  func() bool
	Pressed  func() bool
}

// Part customizes one control. Style applies to its container after the
// defaults. Content builds its children once, preserving the stepper's
// buttons, focus handling, bounds and signal updates. Use non-interactive
// children. A zero Tint inherits the surface color. Reactive Func fields
// take precedence over the corresponding static fields.
type Part struct {
	Label       string
	LabelFunc   func() string
	Tooltip     string
	TooltipFunc func() string
	Tint        sty.Color
	TintFunc    func() sty.Color
	Style       []sty.Attr
	Content     func(State)
}

const (
	minus = iota
	center
	plus
)

// Decrease customizes the left button (accessible name "Decrease").
func Decrease(part Part) Option {
	return optionFunc(func(cfg *config) { cfg.parts[minus] = part })
}

// Readout customizes the center pill. Its default child displays Format's result.
func Readout(part Part) Option {
	return optionFunc(func(cfg *config) { cfg.parts[center] = part })
}

// Increase customizes the right button (accessible name "Increase").
func Increase(part Part) Option {
	return optionFunc(func(cfg *config) { cfg.parts[plus] = part })
}

// Icons replaces the minus and plus glyphs. Nil keeps the built-in glyph.
// A part's Content takes precedence over its icon.
func Icons(decrease, increase *ui.SVG) Option {
	return optionFunc(func(cfg *config) {
		if decrease != nil {
			cfg.icons[minus] = decrease
			cfg.iconSpecs[minus] = icon.Spec{}
		}
		if increase != nil {
			cfg.icons[plus] = increase
			cfg.iconSpecs[plus] = icon.Spec{}
		}
	})
}

// IconSpecs replaces the minus and plus glyphs with unified icon.Spec values
// (SVG, SF Symbol, or animated PulsoIcon). Unset specs keep the built-in glyph.
func IconSpecs(decrease, increase icon.Spec) Option {
	return optionFunc(func(cfg *config) {
		if decrease.IsSet() {
			cfg.iconSpecs[minus] = decrease
		}
		if increase.IsSet() {
			cfg.iconSpecs[plus] = increase
		}
	})
}

// Height sets the button diameter and pill height in DIPs. The readout
// minimum width and glyphs scale proportionally to the selected size.
func Height[V values.Float32Value](dips V) Option {
	return optionFunc(func(cfg *config) { cfg.height = values.Float32(dips) })
}

// Gap sets the reactive gap on each side of the readout (default 5 DIPs).
func Gap[V values.Float32Value](dips V) Option {
	return optionFunc(func(cfg *config) { cfg.gap = values.Float32(dips) })
}

// Merge sets the reactive Glass Pair blend radius (default 14 DIPs).
// Zero disconnects both bridges without changing the layout.
func Merge[V values.Float32Value](dips V) Option {
	return optionFunc(func(cfg *config) { cfg.merge = values.Float32(dips) })
}

// GroupBlend uses the broad Glass Pair union (default) or a localized neck.
func GroupBlend(enable bool) Option {
	return optionFunc(func(cfg *config) { cfg.groupBlend = enable })
}

// Feedback sets the reactive hover and motion policy, including value pulses.
func Feedback(read feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedback = read })
}

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type config struct {
	policy             face.SurfacePolicy
	size               Size
	step               float64
	format             func(float64) string
	label              func() string
	disabled           func() bool
	onChange           func(float64)
	pill               bool
	parts              [3]Part
	icons              [3]*ui.SVG
	iconSpecs          [3]icon.Spec
	height, gap, merge func() float32
	groupBlend         bool
	feedback           feedback.Source
	skinFunc           func() theme.Skin
	face               ui.Material
}

func (cfg config) resolveSkin() glassgroup.Skin {
	if cfg.face != nil {
		return glassgroup.Custom
	}
	if cfg.skinFunc != nil {
		switch cfg.skinFunc() {
		case theme.SkinLiquid:
			return glassgroup.Liquid
		case theme.SkinLens:
			return glassgroup.Lens
		}
	}
	return glassgroup.Solid
}

func dimension(read func() float32, fallback float32) float32 {
	if read != nil {
		v := read()
		if !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) {
			return max(0, v)
		}
	}
	return fallback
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

	cfg := config{
		size: MD, step: 1, pill: true, groupBlend: true,
		icons: [3]*ui.SVG{minusIcon, nil, plusIcon},
		label: values.String("Stepper"),
	}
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
	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.face != nil)
	m := metricsFor(cfg.size)
	height := func() float32 {
		if h := dimension(cfg.height, m.height); h > 0 {
			return h
		}
		return m.height
	}
	scale := func() float32 { return height() / m.height }
	gap := func() float32 { return dimension(cfg.gap, glassgroup.DefaultGap) }
	merge := func() float32 { return dimension(cfg.merge, glassgroup.DefaultMerge) }
	fx := ui.NewMemo(func() feedback.Result {
		return feedback.Resolve(feedback.Read(cfg.feedback), feedback.Medium, feedback.Medium, true, c.Preferences())
	})
	text := ui.NewMemo(func() string { return formatValue(cur(), cfg.step, cfg.format) })
	el := ui.Row().Role(ui.RoleGroup).Label(cfg.label).Value(text.Get).Style(
		sty.Align(sty.Center), sty.Height(height), sty.Gap(gap),
	)
	if !el.Valid() {
		return Stepper{Element: el}
	}

	change := func(delta float64) {
		v := ui.Untrack(cur)
		places := max(values.Precision(v), values.Precision(cfg.step))
		next := clamp(values.RoundDecimal(v+delta*cfg.step, places), lo, hi)
		if next == v {
			return
		}
		value.Set(next)
		el.SetChanged()
		if cfg.onChange != nil {
			cfg.onChange(next)
		}
	}

	var slots [3]slot
	slots[minus].pull = glassgroup.NewPull()
	slots[plus].pull = glassgroup.NewPull()
	slots[minus].disabled = func() bool { return cfg.isDisabled() || cur() <= lo }
	slots[plus].disabled = func() bool { return cfg.isDisabled() || cur() >= hi }
	slots[center].disabled = cfg.isDisabled

	pop := ui.NewAnimated(1, motion.Toggle)
	ui.Watch(cur, func(v, prev float64) {
		if v != prev && fx.Peek().Gain > 0 {
			pop.Jump(1.1)
			pop.Set(1)
		}
	})

	el.Children(func() {
		for i, part := range cfg.parts {
			s := &slots[i]
			state := State{Value: cur, Text: text.Get, Disabled: s.disabled, Pressed: func() bool { return false }}
			if i == center {
				s.el = ui.Row().Style(
					sty.MinWidth(func() float32 { return m.valueWidth * scale() }),
					sty.Grow(1), sty.Padding(0, 10),
					sty.FontSize(func() float32 { return m.fontSize * scale() }), sty.FontWeight(500),
					sty.Scale(func() float32 { return 1 + (pop.Get()-1)*fx.Get().Gain }),
				)
			} else {
				delta, label := -1.0, "Decrease"
				if i == plus {
					delta, label = 1, "Increase"
				}
				if part.Label == "" {
					part.Label = label
				}
				s.el = ui.ButtonBase().FocusRing(true).Disabled(s.disabled).Style(
					sty.Width(height), sty.Shrink(0), sty.Padding(0), sty.Cursor(sty.CursorPointer),
					sty.Disabled(sty.Cursor(sty.CursorDefault)), sty.Background(sty.Transparent),
				)
				s.el.OnClick(func() {
					if !ui.Untrack(s.disabled) {
						change(delta)
					}
				})
				s.pull.Bind(s.el, s.disabled, ui.Point{X: float32(i - center)})
				state.Pressed = s.pull.Pressed.Get
				s.glow = glow.Track(s.el)
			}
			if part.LabelFunc != nil {
				s.el.Label(part.LabelFunc)
			} else if part.Label != "" {
				s.el.Label(part.Label)
			}
			if part.TooltipFunc != nil {
				s.el.Tooltip(part.TooltipFunc)
			} else if part.Tooltip != "" {
				s.el.Tooltip(part.Tooltip)
			}
			hover := ui.NewSignal(false)
			s.el.OnHover(hover.Set)
			state.Hovered = func() bool { return hover.Get() && !s.disabled() }
			s.hover = ui.AnimateTo(func() float32 { return motion.Bool(state.Hovered() && fx.Get().Hover != feedback.None) }, motion.Color)
			s.el.Style(
				sty.Height(height), sty.Align(sty.Center), sty.Justify(sty.Center),
				sty.Radius(func() float32 {
					if cfg.pill {
						return height() / 2
					}
					return readTheme().ControlRadius
				}),
				sty.TextColor(func() sty.Color { return readTheme().Foreground }),
				sty.Opacity(func() float32 {
					if s.disabled() {
						return .45
					}
					return 1
				}),
			)
			s.el.Style(part.Style...)
			s.el.Children(func() {
				switch {
				case part.Content != nil:
					part.Content(state)
				case i == center:
					ui.Text(text.Get).Style(sty.SingleLine(true))
				default:
					if cfg.iconSpecs[i].IsSet() {
						cfg.iconSpecs[i].Mount(icon.MountOptions{Size: m.iconSize, Hovered: state.Hovered, Feedback: cfg.feedback}).Style(sty.Scale(scale))
					} else {
						size := func() float32 { return m.iconSize * scale() }
						ui.Icon(cfg.icons[i]).Style(sty.Width(size), sty.Height(size))
					}
				}
			})
		}
	})
	cfg.bindSurface(el, &slots, readTheme, merge, fx)
	return Stepper{Element: el}
}

type metrics struct {
	height, valueWidth, fontSize, iconSize float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{28, 40, 12.5, 15}
	case LG:
		return metrics{40, 56, 15, 20}
	default:
		return metrics{34, 48, 13.5, 18}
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
