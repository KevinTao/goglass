// Package icon provides a unified icon component (icon.New) and specification
// (icon.Spec) that brings together static *ui.SVG glyphs, Apple SF Symbols,
// and PulsoIcons with a single controllable animation API across both
// standalone usage and every icon-capable goglass component.
//
// Standalone component:
//
//	ctrl := icon.NewController()
//	icon.New(icon.SVG(syncSVG), icon.LG, icon.Animate(icon.EffectRotate), icon.WithController(ctrl))
//	icon.New(icon.SF("bell.fill"), icon.LG, icon.Animate(icon.EffectWiggle), icon.OnHover(true))
//	icon.New(icon.Pulso(icons.Heart()), icon.XL, icon.WithController(ctrl))
//
// Inside any goglass component (button, tabs, sidebar, menu, badge, alert, ...):
//
//	button.New("Save", button.LeadingIcon(icon.Pulso(icons.Save())))
//	button.New("Notify", button.LeadingIcon(icon.SF("bell.fill").With(icon.Animate(icon.EffectWiggle), icon.OnHover(true))))
//	button.New("Sync", button.LeadingIcon(icon.SVG(syncSVG).With(icon.Animate(icon.EffectRotate), icon.WithController(ctrl))))
package icon

import (
	"math"
	"strconv"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/pulsoicon"
	"github.com/kevintao/goglass/components/sfsymbol"
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/values"
)

// Icon is a unified icon element (SVG, SF Symbol, or PulsoIcon) that embeds
// ui.Element so callers can chain standard mygo layout modifiers such as Style.
type Icon struct{ ui.Element }

// Size selects a preset icon box size in DIPs.
type Size int

const (
	SM Size = iota // 16 DIPs
	MD             // 20 DIPs (default)
	LG             // 24 DIPs
	XL             // 32 DIPs
)

// Sizes lists all preset icon sizes.
var Sizes = []Size{SM, MD, LG, XL}

func (s Size) String() string {
	switch s {
	case SM:
		return "sm"
	case MD:
		return "md"
	case LG:
		return "lg"
	case XL:
		return "xl"
	}
	return "size(" + strconv.Itoa(int(s)) + ")"
}

func (s Size) dips() float32 {
	switch s {
	case SM:
		return 16
	case LG:
		return 24
	case XL:
		return 32
	default:
		return 20
	}
}

func (s Size) apply(cfg *optionConfig) {
	cfg.size = s
	cfg.hasSize = true
	cfg.pointSize = nil
}

// ColorValue is what Color takes: a static style.Color, a getter function, or
// a reactive Signal, Memo, or Async of style.Color.
type ColorValue interface {
	sty.Color | func() sty.Color | *ui.Signal[sty.Color] | *ui.Memo[sty.Color] | *ui.Async[sty.Color]
}

// Option configures a unified icon (both standalone via icon.New and embedded
// in other components via Spec.With).
type Option interface{ apply(*optionConfig) }

type optionFunc func(*optionConfig)

func (f optionFunc) apply(cfg *optionConfig) { f(cfg) }

type optionConfig struct {
	size           Size
	hasSize        bool
	pointSize      func() float32
	color          func() sty.Color
	staticColor    sty.Color
	effect         Effect
	hasEffect      bool
	onHover        bool
	hasOnHover     bool
	active         func() bool
	trigger        func() int
	animated       func() bool
	controller     *Controller
	feedbackSource feedback.Source
	label          func() string
	hasLabel       bool
	decorative     bool
	hasDecorative  bool
}

// PointSize overrides the preset Size with an explicit DIP dimension.
func PointSize[V values.Float32Value](v V) Option {
	read := values.Float32(v)
	return optionFunc(func(c *optionConfig) { c.pointSize = read })
}

// Color overrides the icon's tint color (static or reactive). When unset, the
// icon inherits its surrounding TextColor and theme.
func Color[V ColorValue](v V) Option {
	switch x := any(v).(type) {
	case sty.Color:
		return optionFunc(func(c *optionConfig) { c.staticColor = x; c.color = nil })
	case ui.Reader[sty.Color]:
		return optionFunc(func(c *optionConfig) { c.color = x.Get })
	case func() sty.Color:
		return optionFunc(func(c *optionConfig) { c.color = x })
	default:
		return optionFunc(func(*optionConfig) {})
	}
}

// Animate attaches a unified Effect (EffectAuto, EffectBounce, EffectPulse,
// EffectBreathe, EffectWiggle, EffectRotate, EffectVariableColor) that works
// across SVG, SF Symbol, and PulsoIcon sources.
func Animate(effect Effect) Option {
	return optionFunc(func(c *optionConfig) {
		c.effect = effect
		c.hasEffect = true
	})
}

// OnHover plays the icon's animation while hovered (either its own hover when
// standalone, or the host control's hover when embedded in button/tabs/etc.).
func OnHover(v bool) Option {
	return optionFunc(func(c *optionConfig) {
		c.onHover = v
		c.hasOnHover = true
	})
}

// Active reactively enables or pauses continuous animation playback.
func Active[V ui.BoolValue](v V) Option {
	read := values.Bool(v)
	return optionFunc(func(c *optionConfig) { c.active = read })
}

// Trigger fires a one-shot animation cycle each time the integer value changes.
func Trigger[V values.IntValue](v V) Option {
	read := values.Int(v)
	return optionFunc(func(c *optionConfig) { c.trigger = read })
}

// Animated enables or disables icon animation (default true). System
// ReduceMotion always disables animation regardless of this setting.
func Animated[V ui.BoolValue](v V) Option {
	read := values.Bool(v)
	return optionFunc(func(c *optionConfig) { c.animated = read })
}

// WithController binds a Controller for imperative Play / Start / Stop / Toggle.
func WithController(ctrl *Controller) Option {
	return optionFunc(func(c *optionConfig) { c.controller = ctrl })
}

// Feedback connects icon animation to a goglass feedback.Source.
func Feedback(src feedback.Source) Option {
	return optionFunc(func(c *optionConfig) { c.feedbackSource = src })
}

// Label sets the accessible name announced by assistive technology.
func Label[V ui.StringValue](v V) Option {
	read := values.String(v)
	return optionFunc(func(c *optionConfig) {
		c.label = read
		c.hasLabel = true
	})
}

// Decorative hides the icon from assistive technology.
func Decorative(v bool) Option {
	return optionFunc(func(c *optionConfig) {
		c.decorative = v
		c.hasDecorative = true
	})
}

type kind uint8

const (
	kindNone kind = iota
	kindSVG
	kindSF
	kindPulso
)

// Spec describes an icon from any supported source: a static *ui.SVG, an Apple
// SF Symbol, or a PulsoIcon, together with optional unified animation and
// styling options. The zero value represents no icon.
type Spec struct {
	kind          kind
	svg           *ui.SVG
	sfName        func() string
	sfStatic      string
	sfOpts        []sfsymbol.Option
	sfHoverEffect sfsymbol.Effect
	pulsoIcon     func() *pulsoicon.Icon
	pulsoStatic   *pulsoicon.Icon
	pulsoOpts     []pulsoicon.Option
	opts          []Option
}

// SVG wraps a static *ui.SVG as a Spec. A nil svg produces an unset Spec.
func SVG(svg *ui.SVG) Spec {
	if svg == nil {
		return Spec{}
	}
	return Spec{kind: kindSVG, svg: svg}
}

// SF creates a Spec backed by components/sfsymbol with optional sfsymbol.Option
// modifiers (Weight, Scale, Mode, PaletteColors, VariableValue, Animate,
// Active, Trigger, Replace, Color, Fallback, etc.).
func SF(name string, opts ...sfsymbol.Option) Spec {
	if name == "" {
		return Spec{}
	}
	copied := append([]sfsymbol.Option(nil), opts...)
	return Spec{kind: kindSF, sfStatic: name, sfOpts: copied}
}

// SFOnHover creates an SF Symbol Spec that plays effect while its host control
// is hovered (or continuously if the host has no hover state).
func SFOnHover(name string, effect sfsymbol.Effect, opts ...sfsymbol.Option) Spec {
	if name == "" {
		return Spec{}
	}
	copied := append([]sfsymbol.Option(nil), opts...)
	return Spec{kind: kindSF, sfStatic: name, sfOpts: copied, sfHoverEffect: effect}
}

// SFReactive creates a reactive SF Symbol Spec bound to a ui.StringValue
// (such as a *ui.Signal[string] or getter).
func SFReactive[V ui.StringValue](name V, opts ...sfsymbol.Option) Spec {
	copied := append([]sfsymbol.Option(nil), opts...)
	return Spec{kind: kindSF, sfName: values.String(name), sfOpts: copied}
}

// Pulso creates a Spec backed by components/pulsoicon with optional
// pulsoicon.Option modifiers (Solid, StrokeWidth, AbsoluteStrokeWidth, Color,
// Hovered, Trigger, WithHandle, Animated, Feedback, Still, etc.).
func Pulso(ic *pulsoicon.Icon, opts ...pulsoicon.Option) Spec {
	if ic == nil {
		return Spec{}
	}
	copied := append([]pulsoicon.Option(nil), opts...)
	return Spec{kind: kindPulso, pulsoStatic: ic, pulsoOpts: copied}
}

// PulsoReactive creates a reactive PulsoIcon Spec bound to a
// pulsoicon.IconValue (such as a *ui.Signal[*pulsoicon.Icon] or getter).
func PulsoReactive[V pulsoicon.IconValue](ic V, opts ...pulsoicon.Option) Spec {
	var read func() *pulsoicon.Icon
	switch x := any(ic).(type) {
	case *pulsoicon.Icon:
		return Pulso(x, opts...)
	case ui.Reader[*pulsoicon.Icon]:
		read = x.Get
	case func() *pulsoicon.Icon:
		read = x
	default:
		return Spec{}
	}
	copied := append([]pulsoicon.Option(nil), opts...)
	return Spec{kind: kindPulso, pulsoIcon: read, pulsoOpts: copied}
}

// With returns a copy of s with unified icon.Option modifiers appended
// (Animate, OnHover, Active, Trigger, WithController, Animated, Color, Size, etc.).
func (s Spec) With(opts ...Option) Spec {
	if len(opts) == 0 {
		return s
	}
	next := s
	next.opts = append(append([]Option(nil), s.opts...), opts...)
	return next
}

// Resolve returns spec when set, otherwise falls back to SVG(legacy).
// Components use this to keep existing *ui.SVG fields/options 100% compatible.
func Resolve(spec Spec, legacy *ui.SVG) Spec {
	if spec.IsSet() {
		return spec
	}
	return SVG(legacy)
}

// IsSet reports whether s describes a renderable icon.
func (s Spec) IsSet() bool {
	return s.kind != kindNone
}

// New mounts a standalone unified Icon component from spec (SVG, SF Symbol,
// or PulsoIcon) with unified Size, Color, Accessibility, and controllable
// Animation options.
func New(spec Spec, opts ...Option) Icon {
	combined := spec.With(opts...)
	el := combined.mountInternal(MountOptions{}, true)
	return Icon{Element: el}
}

// MountOptions supplies host layout, tint, hover/trigger coordination, and
// accessibility defaults when mounting a Spec inside a component.
type MountOptions struct {
	// Size is the icon box dimension in DIPs (defaults to 16 when <= 0).
	Size float32
	// Color optionally tints the icon reactively (overrides StaticColor).
	Color func() sty.Color
	// StaticColor optionally tints the icon with a constant color.
	StaticColor sty.Color
	// Hovered optionally passes the host control's reactive hover state so
	// animated icons play when the host is hovered without clobbering the host's
	// own OnHover listener.
	Hovered func() bool
	// Within optionally coordinates PulsoIcon hover/focus with an ancestor that
	// does not already install its own OnHover handler.
	Within ui.Element
	// Trigger optionally fires one-shot playback whenever the counter changes.
	Trigger func() int
	// Feedback optionally connects motion to the host's feedback.Source.
	Feedback feedback.Source
	// Label sets an accessible name (otherwise Decorative defaults to true).
	Label string
}

// Mount creates and returns the ui.Element for s using the host's MountOptions.
// Caller-provided options on s always take precedence over host defaults.
func (s Spec) Mount(opts MountOptions) ui.Element {
	return s.mountInternal(opts, false)
}

func (s Spec) mountInternal(host MountOptions, standalone bool) ui.Element {
	cfg := optionConfig{size: MD}
	for _, opt := range s.opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}

	c := ui.Current()

	// Resolve effective size.
	defaultSize := host.Size
	if defaultSize <= 0 {
		if standalone {
			defaultSize = MD.dips()
		} else {
			defaultSize = 16
		}
	}
	if cfg.hasSize {
		defaultSize = cfg.size.dips()
	}
	resolveSize := func() float32 {
		if cfg.pointSize != nil {
			if n := cfg.pointSize(); n > 0 && !math.IsNaN(float64(n)) && !math.IsInf(float64(n), 0) {
				return n
			}
		}
		return defaultSize
	}

	// Resolve effective color.
	colorFn := host.Color
	staticCol := host.StaticColor
	if cfg.color != nil {
		colorFn = cfg.color
		staticCol = sty.Color{}
	} else if cfg.staticColor.IsSet() {
		colorFn = nil
		staticCol = cfg.staticColor
	}

	// Resolve effective feedback source & animation gate.
	fbSrc := cfg.feedbackSource
	if fbSrc == nil {
		fbSrc = host.Feedback
	}
	allowed := func() bool {
		if cfg.animated != nil && !cfg.animated() {
			return false
		}
		if fbSrc != nil {
			res := feedback.Resolve(feedback.Read(fbSrc), feedback.Medium, feedback.Strong, true, c.Preferences())
			if res.Gain == 0 || res.Hover == feedback.None {
				return false
			}
		}
		return true
	}

	// Resolve hover source (host hover if provided; standalone self-hover if OnHover(true)).
	hoveredFn := host.Hovered
	var selfHover *ui.Signal[bool]
	if hoveredFn == nil && standalone && cfg.onHover {
		selfHover = ui.NewSignal(false)
		hoveredFn = selfHover.Get
	}

	// Combine trigger sources (Controller + Option.Trigger + host.Trigger).
	var triggers []func() int
	if cfg.controller != nil {
		triggers = append(triggers, cfg.controller.trigger.Get)
	}
	if cfg.trigger != nil {
		triggers = append(triggers, cfg.trigger)
	}
	if host.Trigger != nil {
		triggers = append(triggers, host.Trigger)
	}
	var combinedTrigger func() int
	switch len(triggers) {
	case 1:
		combinedTrigger = triggers[0]
	case 2:
		t0, t1 := triggers[0], triggers[1]
		combinedTrigger = func() int { return t0() + t1() }
	case 3:
		t0, t1, t2 := triggers[0], triggers[1], triggers[2]
		combinedTrigger = func() int { return t0() + t1() + t2() }
	}

	// Combine continuous active state (Controller + Option.Active + OnHover).
	hasExplicitActive := cfg.active != nil || cfg.controller != nil || (cfg.hasOnHover && cfg.onHover && hoveredFn != nil)
	var combinedActive func() bool
	if hasExplicitActive {
		combinedActive = func() bool {
			if !allowed() {
				return false
			}
			if cfg.controller != nil && cfg.controller.active.Get() {
				return true
			}
			if cfg.active != nil && cfg.active() {
				return true
			}
			if cfg.hasOnHover && cfg.onHover && hoveredFn != nil && hoveredFn() {
				return true
			}
			return false
		}
	} else if cfg.hasEffect && cfg.effect != EffectNone && combinedTrigger == nil {
		// Animate(effect) with no OnHover/Trigger/Controller/Active runs continuously.
		combinedActive = allowed
	}

	// Accessibility helper.
	decorative := !standalone
	if cfg.hasDecorative {
		decorative = cfg.decorative
	} else if cfg.hasLabel || host.Label != "" {
		decorative = false
	}

	var el ui.Element
	switch s.kind {
	case kindSVG:
		var sizeAttr sty.Attr
		if cfg.pointSize != nil {
			sizeAttr = sty.Of(sty.Width(resolveSize), sty.Height(resolveSize), sty.Shrink(0))
		} else {
			sizeAttr = sty.Of(sty.Width(defaultSize), sty.Height(defaultSize), sty.Shrink(0))
		}
		attrs := []sty.Attr{sizeAttr}
		if colorFn != nil {
			attrs = append(attrs, sty.TextColor(colorFn))
		} else if staticCol.IsSet() {
			attrs = append(attrs, sty.TextColor(staticCol))
		}
		el = ui.Icon(s.svg).Style(attrs...)
		if decorative {
			el.AccessHidden(true)
		} else {
			el.Role(ui.RoleImage)
			if cfg.hasLabel {
				el.Label(cfg.label)
			} else if host.Label != "" {
				el.Label(host.Label)
			}
		}
		if selfHover != nil {
			el.OnHover(selfHover.Set)
		}
		if cfg.hasEffect && cfg.effect != EffectNone {
			applyTransformEffect(el, cfg.effect, combinedActive, combinedTrigger, allowed)
		}
		return el

	case kindSF:
		sfOpts := make([]sfsymbol.Option, 0, len(s.sfOpts)+8)
		if cfg.pointSize != nil {
			sfOpts = append(sfOpts, sfsymbol.PointSize(resolveSize))
		} else {
			sfOpts = append(sfOpts, sfsymbol.PointSize(defaultSize))
		}
		if colorFn != nil {
			sfOpts = append(sfOpts, sfsymbol.Color(colorFn))
		} else if staticCol.IsSet() {
			sfOpts = append(sfOpts, sfsymbol.Color(staticCol))
		}
		if decorative {
			sfOpts = append(sfOpts, sfsymbol.Decorative(true))
		} else if cfg.hasLabel {
			sfOpts = append(sfOpts, sfsymbol.Label(cfg.label))
		} else if host.Label != "" {
			sfOpts = append(sfOpts, sfsymbol.Label(host.Label))
		}
		if combinedTrigger != nil {
			sfOpts = append(sfOpts, sfsymbol.Trigger(combinedTrigger))
		}
		if cfg.hasEffect && cfg.effect != EffectNone {
			sfOpts = append(sfOpts, sfsymbol.Animate(cfg.effect.toSFEffect()))
			if combinedActive != nil {
				sfOpts = append(sfOpts, sfsymbol.Active(combinedActive))
			} else if combinedTrigger != nil {
				sfOpts = append(sfOpts, sfsymbol.Active(false))
			}
		} else if s.sfHoverEffect != sfsymbol.EffectNone {
			sfOpts = append(sfOpts, sfsymbol.Animate(s.sfHoverEffect))
			if hoveredFn != nil {
				sfOpts = append(sfOpts, sfsymbol.Active(func() bool { return allowed() && hoveredFn() }))
			}
		}
		// User sfsymbol options last so explicit overrides win.
		sfOpts = append(sfOpts, s.sfOpts...)
		mountSF := func() ui.Element {
			if s.sfName != nil {
				return sfsymbol.New(s.sfName, sfOpts...).Element
			}
			return sfsymbol.New(s.sfStatic, sfOpts...).Element
		}
		if selfHover != nil {
			// sfsymbol sets IgnoreInput(true); wrap in a hoverable box when standalone OnHover(true).
			box := ui.Box().Style(sty.AlignSelf(sty.Center), sty.Shrink(0)).OnHover(selfHover.Set)
			box.Children(func() { mountSF() })
			return box
		}
		return mountSF()

	case kindPulso:
		pOpts := make([]pulsoicon.Option, 0, len(s.pulsoOpts)+10)
		if cfg.pointSize != nil {
			pOpts = append(pOpts, pulsoicon.PointSize(resolveSize))
		} else {
			pOpts = append(pOpts, pulsoicon.PointSize(defaultSize))
		}
		if colorFn != nil {
			pOpts = append(pOpts, pulsoicon.Color(colorFn))
		} else if staticCol.IsSet() {
			pOpts = append(pOpts, pulsoicon.Color(staticCol))
		}
		if decorative {
			pOpts = append(pOpts, pulsoicon.Decorative(true))
		} else if cfg.hasLabel {
			pOpts = append(pOpts, pulsoicon.Label(cfg.label))
		} else if host.Label != "" {
			pOpts = append(pOpts, pulsoicon.Label(host.Label))
		}
		if cfg.animated != nil {
			pOpts = append(pOpts, pulsoicon.Animated(cfg.animated))
		}
		if fbSrc != nil {
			pOpts = append(pOpts, pulsoicon.Feedback(fbSrc))
		}
		if cfg.controller != nil {
			pOpts = append(pOpts, pulsoicon.WithHandle(cfg.controller.handle))
		}
		if combinedTrigger != nil {
			pOpts = append(pOpts, pulsoicon.Trigger(combinedTrigger))
		}
		if cfg.hasOnHover && !cfg.onHover {
			pOpts = append(pOpts, pulsoicon.Still(true))
		} else if host.Hovered != nil {
			pOpts = append(pOpts, pulsoicon.Hovered(host.Hovered), pulsoicon.Still(true))
		} else if host.Within != (ui.Element{}) {
			pOpts = append(pOpts, pulsoicon.Within(host.Within))
		}
		if cfg.active != nil {
			pOpts = append(pOpts, pulsoicon.Hovered(cfg.active))
		}
		// User pulsoicon options last so explicit overrides win.
		pOpts = append(pOpts, s.pulsoOpts...)
		if s.pulsoIcon != nil {
			el = pulsoicon.New(s.pulsoIcon, pOpts...).Element
		} else {
			el = pulsoicon.New(s.pulsoStatic, pOpts...).Element
		}
		// If the caller explicitly chose a geometric effect (e.g. Rotate/Breathe/Pulse),
		// layer the transform effect on top so all 3 sources share identical behavior.
		if cfg.hasEffect && cfg.effect != EffectNone && cfg.effect != EffectAuto && cfg.effect != EffectVariableColor {
			applyTransformEffect(el, cfg.effect, combinedActive, combinedTrigger, allowed)
		}
		return el

	default:
		return ui.Box().Style(sty.Width(0), sty.Height(0)).AccessHidden(true)
	}
}
