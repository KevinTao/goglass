// Package pulsoicon integrates github.com/KevinTao/mygo-pulsoicon's 10,380
// micro-animated vector icons into goglass with unified Size presets, reactive
// options, theme/TextColor inheritance, feedback policy support, and
// accessibility metadata.
//
// Import only the icons you use from github.com/KevinTao/mygo-pulsoicon/icons
// so the Go linker strips unused icons automatically:
//
//	import (
//		"github.com/KevinTao/mygo-pulsoicon/icons"
//		"github.com/kevintao/goglass/components/pulsoicon"
//	)
//
//	pulsoicon.New(icons.Bell(), pulsoicon.LG)
//	pulsoicon.New(icons.Heart(), pulsoicon.XL, pulsoicon.Solid(true), pulsoicon.Color(sty.Hex("#E11D48")))
//	pulsoicon.New(icons.Save(), pulsoicon.MD, pulsoicon.Within(btn))
package pulsoicon

import (
	"math"
	"strconv"

	upstream "github.com/KevinTao/mygo-pulsoicon"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/values"
)

// Icon is one animated PulsoIcon value returned by functions in
// github.com/KevinTao/mygo-pulsoicon/icons.
type Icon = upstream.Icon

// Handle imperatively starts and stops one or more mounted PulsoIcon views.
type Handle = upstream.Handle

// NewHandle creates a Handle that can be passed to WithHandle.
func NewHandle() *Handle { return upstream.NewHandle() }

// PulsoIcon is an animated vector icon element that embeds ui.Element so
// callers can chain standard mygo layout modifiers such as Style.
type PulsoIcon struct{ ui.Element }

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

type metrics struct {
	dips        float32
	strokeWidth float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{dips: 16, strokeWidth: 2}
	case LG:
		return metrics{dips: 24, strokeWidth: 2}
	case XL:
		return metrics{dips: 32, strokeWidth: 2}
	default:
		return metrics{dips: 20, strokeWidth: 2}
	}
}

func (s Size) apply(cfg *config) {
	cfg.size = s
	cfg.pointSize = nil
	cfg.dynamicPointSize = false
}

// IconValue is what New takes: a static *Icon, a getter function, or a
// reactive Signal, Memo, or Async of *Icon.
type IconValue interface {
	*Icon | func() *Icon | *ui.Signal[*Icon] | *ui.Memo[*Icon] | *ui.Async[*Icon]
}

// ColorValue is what Color takes: a static style.Color, a getter function, or
// a reactive Signal, Memo, or Async of style.Color.
type ColorValue interface {
	sty.Color | func() sty.Color | *ui.Signal[sty.Color] | *ui.Memo[sty.Color] | *ui.Async[sty.Color]
}

// Option configures a PulsoIcon before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

type config struct {
	size                Size
	pointSize           func() float32
	dynamicPointSize    bool
	color               func() sty.Color
	dynamicColor        bool
	solid               func() bool
	dynamicSolid        bool
	strokeWidth         func() float32
	dynamicStrokeWidth  bool
	absStroke           func() bool
	dynamicAbsStroke    bool
	className           string
	within              ui.Element
	hasWithin           bool
	hovered             func() bool
	dynamicHovered      bool
	still               bool
	hasStill            bool
	handle              *Handle
	trigger             func() int
	dynamicTrigger      bool
	animated            func() bool
	dynamicAnimated     bool
	feedbackSource      feedback.Source
	label               func() string
	hasLabel            bool
	decorative          bool
	hasDecorative       bool
}

// PointSize overrides the preset Size with an explicit DIP dimension.
// Nonpositive or nonfinite values fall back to the preset Size.
func PointSize[V values.Float32Value](v V) Option {
	read := values.Float32(v)
	dyn := isDynamicFloat32(v)
	return optionFunc(func(c *config) {
		c.pointSize = read
		c.dynamicPointSize = dyn
	})
}

// Color sets an explicit tint color for the icon. When unset or zero, the icon
// inherits the resolved TextColor of its surrounding container and theme.
func Color[V ColorValue](v V) Option {
	read, dyn := readColorValue(v)
	return optionFunc(func(c *config) {
		c.color = read
		c.dynamicColor = dyn
	})
}

// Solid selects PulsoIcon's filled solid drawing instead of the outline variant.
func Solid[V ui.BoolValue](v V) Option {
	read := values.Bool(v)
	dyn := values.Dynamic(v)
	return optionFunc(func(c *config) {
		c.solid = read
		c.dynamicSolid = dyn
	})
}

// StrokeWidth sets the outline stroke width in 24-unit grid units (default 2).
func StrokeWidth[V values.Float32Value](v V) Option {
	read := values.Float32(v)
	dyn := isDynamicFloat32(v)
	return optionFunc(func(c *config) {
		c.strokeWidth = read
		c.dynamicStrokeWidth = dyn
	})
}

// AbsoluteStrokeWidth keeps the stroke's DIP thickness constant as the icon
// size changes (strokeWidth * 24 / size in grid units).
func AbsoluteStrokeWidth[V ui.BoolValue](v V) Option {
	read := values.Bool(v)
	dyn := values.Dynamic(v)
	return optionFunc(func(c *config) {
		c.absStroke = read
		c.dynamicAbsStroke = dyn
	})
}

// ClassName appends a class name to the generated SVG root element.
func ClassName(name string) Option {
	return optionFunc(func(c *config) { c.className = name })
}

// Within coordinates hover and FocusWithin playback with an interactive
// ancestor element (such as a button or list row). Self-hover is disabled
// automatically unless Still(false) is also passed.
func Within(el ui.Element) Option {
	return optionFunc(func(c *config) {
		c.within = el
		c.hasWithin = el != (ui.Element{})
	})
}

// Hovered drives playback from a boolean value or reactive signal: true plays
// the icon's motion, false eases it back to rest over 0.25s without remounting.
func Hovered[V ui.BoolValue](v V) Option {
	read := values.Bool(v)
	dyn := values.Dynamic(v)
	return optionFunc(func(c *config) {
		c.hovered = read
		c.dynamicHovered = dyn
	})
}

// Still stops the icon from reacting to hover or focus on its own square.
// Within, Hovered, WithHandle, and Trigger still work.
func Still(v bool) Option {
	return optionFunc(func(c *config) {
		c.still = v
		c.hasStill = true
	})
}

// WithHandle attaches an imperative Handle for StartAnimation and StopAnimation.
func WithHandle(h *Handle) Option {
	return optionFunc(func(c *config) { c.handle = h })
}

// Trigger fires the icon's motion once each time the integer value changes
// (for example, incrementing a click counter Signal[int]).
func Trigger[V values.IntValue](v V) Option {
	read := values.Int(v)
	dyn := isDynamicInt(v)
	return optionFunc(func(c *config) {
		c.trigger = read
		c.dynamicTrigger = dyn
	})
}

// Animated enables or disables icon micro-animations (default true).
// System ReduceMotion always disables motion regardless of this setting.
func Animated[V ui.BoolValue](v V) Option {
	read := values.Bool(v)
	dyn := values.Dynamic(v)
	return optionFunc(func(c *config) {
		c.animated = read
		c.dynamicAnimated = dyn
	})
}

// Feedback connects the icon's motion to a goglass feedback.Source. When the
// resolved policy disables decorative hover or accent gain, the icon stays at
// rest without losing layout or accessibility state.
func Feedback(src feedback.Source) Option {
	return optionFunc(func(c *config) { c.feedbackSource = src })
}

// Label sets the accessible name announced by assistive technology and exposes
// the icon with ui.RoleImage.
func Label[V ui.StringValue](v V) Option {
	read := values.String(v)
	return optionFunc(func(c *config) {
		c.label = read
		c.hasLabel = true
	})
}

// Decorative hides the icon from assistive technology. Icons without a Label
// are decorative by default.
func Decorative(v bool) Option {
	return optionFunc(func(c *config) {
		c.decorative = v
		c.hasDecorative = true
	})
}

// SVG returns the static rest-frame *ui.SVG for icon using the same goglass
// sizing and drawing options (Size, PointSize, Solid, StrokeWidth,
// AbsoluteStrokeWidth, ClassName). It is useful when passing a PulsoIcon into
// controls that expect a *ui.SVG, such as button.Icon or sidebar.Item.Leading.
func SVG(icon *Icon, opts ...Option) *ui.SVG {
	if icon == nil {
		return nil
	}
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}
	return icon.SVG(upstream.Options{
		Size:                cfg.resolveSize(),
		Solid:               cfg.resolveSolid(),
		StrokeWidth:         cfg.resolveStrokeWidth(),
		AbsoluteStrokeWidth: cfg.resolveAbsStroke(),
		ClassName:           cfg.className,
	})
}

func defaultConfig() config {
	return config{size: MD}
}

func (c *config) resolveSize() float32 {
	if c.pointSize != nil {
		if n := c.pointSize(); n > 0 && !math.IsNaN(float64(n)) && !math.IsInf(float64(n), 0) {
			return n
		}
	}
	return metricsFor(c.size).dips
}

func (c *config) resolveSolid() bool {
	if c.solid != nil {
		return c.solid()
	}
	return false
}

func (c *config) resolveStrokeWidth() float32 {
	if c.strokeWidth != nil {
		if w := c.strokeWidth(); w > 0 && !math.IsNaN(float64(w)) && !math.IsInf(float64(w), 0) {
			return w
		}
	}
	return metricsFor(c.size).strokeWidth
}

func (c *config) resolveAbsStroke() bool {
	if c.absStroke != nil {
		return c.absStroke()
	}
	return false
}

func (c *config) resolveStill() bool {
	if c.hasStill {
		return c.still
	}
	return c.hasWithin
}

type drawKey struct {
	icon      *Icon
	size      float32
	solid     bool
	stroke    float32
	absStroke bool
	allowed   bool
}

// New mounts a PulsoIcon bound to icon (static *Icon or reactive IconValue).
// Drawing options (icon, PointSize, Solid, StrokeWidth, AbsoluteStrokeWidth)
// update reactively when given signals or getters; Color, Hovered, Trigger,
// and Handle update in place without remounting the icon view.
func New[V IconValue](icon V, opts ...Option) PulsoIcon {
	readIcon, dynamicIcon := readIconValue(icon)
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}

	c := ui.Current()
	handle := cfg.handle
	if handle == nil && cfg.trigger != nil {
		handle = upstream.NewHandle()
	}

	motionAllowed := func() bool {
		if cfg.animated != nil && !cfg.animated() {
			return false
		}
		if cfg.feedbackSource != nil {
			res := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Strong, true, c.Preferences())
			if res.Gain == 0 || res.Hover == feedback.None {
				return false
			}
		}
		return true
	}

	// Only allocate a trigger Watch when Trigger is reactive.
	if cfg.dynamicTrigger {
		initialized := false
		var last int
		ui.Watch(cfg.trigger, func(v, _ int) {
			if !initialized {
				initialized = true
				last = v
				return
			}
			if v != last {
				last = v
				if ui.Untrack(motionAllowed) && handle != nil {
					handle.StartAnimation()
				}
			}
		})
	}

	// Build outer wrapper box that owns layout size, color inheritance, and
	// accessibility metadata so Color and Label updates never remount View.
	var box ui.Element
	if cfg.dynamicPointSize {
		box = ui.Box().Style(
			sty.Width(cfg.resolveSize),
			sty.Height(cfg.resolveSize),
			sty.AlignSelf(sty.Center),
			sty.Shrink(0),
		)
	} else {
		d := cfg.resolveSize()
		box = ui.Box().Style(
			sty.Width(d),
			sty.Height(d),
			sty.AlignSelf(sty.Center),
			sty.Shrink(0),
		)
	}

	if cfg.color != nil {
		if cfg.dynamicColor {
			box.Style(sty.Dynamic(func() sty.Attr {
				if col := cfg.color(); col.IsSet() {
					return sty.TextColor(col)
				}
				return sty.Attr{}
			}))
		} else if col := cfg.color(); col.IsSet() {
			box.Style(sty.TextColor(col))
		}
	}

	// Accessibility: decorative by default unless Label is supplied (or
	// Decorative(false) is explicitly requested).
	decorative := cfg.decorative
	if !cfg.hasDecorative && !cfg.hasLabel {
		decorative = true
	}
	if decorative {
		box.AccessHidden(true)
	} else {
		box.Role(ui.RoleImage)
		if cfg.hasLabel {
			box.Label(cfg.label)
		}
	}

	still := cfg.resolveStill()
	if still {
		box.PassThrough(true)
	}

	mountInner := func(k drawKey) {
		if k.icon == nil {
			return
		}
		up := upstream.Options{
			Size:                k.size,
			Solid:               k.solid,
			StrokeWidth:         k.stroke,
			AbsoluteStrokeWidth: k.absStroke,
			ClassName:           cfg.className,
			Still:               still || !k.allowed,
		}
		if k.allowed {
			up.Handle = handle
			if cfg.hasWithin {
				up.Within = cfg.within
			}
			if cfg.hovered != nil {
				if cfg.dynamicHovered {
					up.HoveredWhen = cfg.hovered
				} else {
					up.Hovered = cfg.hovered()
				}
			}
		}
		k.icon.View(up)
	}

	dynamicDraw := dynamicIcon || cfg.dynamicPointSize || cfg.dynamicSolid ||
		cfg.dynamicStrokeWidth || cfg.dynamicAbsStroke ||
		cfg.dynamicAnimated || cfg.feedbackSource != nil

	box.Children(func() {
		if !dynamicDraw {
			mountInner(drawKey{
				icon:      readIcon(),
				size:      cfg.resolveSize(),
				solid:     cfg.resolveSolid(),
				stroke:    cfg.resolveStrokeWidth(),
				absStroke: cfg.resolveAbsStroke(),
				allowed:   motionAllowed(),
			})
			return
		}
		ui.DynamicOn(func() drawKey {
			return drawKey{
				icon:      readIcon(),
				size:      cfg.resolveSize(),
				solid:     cfg.resolveSolid(),
				stroke:    cfg.resolveStrokeWidth(),
				absStroke: cfg.resolveAbsStroke(),
				allowed:   motionAllowed(),
			}
		}, mountInner)
	})

	return PulsoIcon{Element: box}
}

func readIconValue[V IconValue](v V) (func() *Icon, bool) {
	switch x := any(v).(type) {
	case *Icon:
		return func() *Icon { return x }, false
	case ui.Reader[*Icon]:
		return x.Get, true
	case func() *Icon:
		return x, true
	default:
		return func() *Icon { return nil }, false
	}
}

func readColorValue[V ColorValue](v V) (func() sty.Color, bool) {
	switch x := any(v).(type) {
	case sty.Color:
		return func() sty.Color { return x }, false
	case ui.Reader[sty.Color]:
		return x.Get, true
	case func() sty.Color:
		return x, true
	default:
		return func() sty.Color { return sty.Color{} }, false
	}
}

func isDynamicFloat32[V values.Float32Value](v V) bool {
	switch any(v).(type) {
	case ui.Reader[float32], func() float32, ui.Reader[float64], func() float64:
		return true
	default:
		return false
	}
}

func isDynamicInt[V values.IntValue](v V) bool {
	switch any(v).(type) {
	case ui.Reader[int], func() int:
		return true
	default:
		return false
	}
}
