// Package gauge draws a dashboard gauge — a car's speedometer, a console's
// tachometer — for mygo's native UI: a band of glass around a dial, its zones
// tinted, its scale ticked and numbered, and a needle that springs to the
// value.
//
//	speed := ui.NewSignal(128.0)
//	gauge.New(speed, 0, 240,
//		gauge.Title("Speed"),
//		gauge.Caption("SPEED"),
//		gauge.Unit("km/h"),
//		gauge.Zones(
//			gauge.Zone{From: 0, To: 160, Color: sty.Oklch(0.62, 0.15, 160)},
//			gauge.Zone{From: 160, To: 200, Color: sty.Oklch(0.72, 0.15, 70)},
//			gauge.Zone{From: 200, To: 240, Color: sty.Oklch(0.60, 0.20, 25)},
//		),
//	)
//
// Pass gauge.Arc for a minimalist circular glass dial with a recessed rounded
// groove, a glowing progress arc with no needle, a centered numeric value, and
// a status label in the lower opening:
//
//	risk := ui.NewSignal(70.0)
//	gauge.New(risk, 0, 100,
//		gauge.Arc,
//		gauge.Label("Critical"),
//		gauge.Tint(sty.Oklch(0.64, 0.23, 25)),
//		gauge.Lens(true),
//	)
//
// Liquid and Lens put glass on the chart card or, when frameless, on
// the dial itself. The scale, zones, needle and readout share this surface.
// GlassDetails(true) enables individual materials for the instrument parts.
// gauge.Interactive(true) lets the pointer drag the needle round the dial, and
// gives it the arrows, Home and End, and the value assistive technology reads;
// without it the gauge only reads.
package gauge

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	gfeedback "github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/chart"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/light"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Style selects the visual presentation of a gauge.
type Style int

const (
	// Classic is the default speedometer style: a ticked band, a springing
	// needle, and a frosted center readout inside a card.
	Classic Style = iota
	// Arc is a minimalist circular glass dial: a recessed rounded groove, a
	// glowing progress arc with no needle, a centered value, and a label in
	// the opening below.
	Arc
)

func (s Style) apply(cfg *config) { cfg.style = s }

// String names the gauge style.
func (s Style) String() string {
	switch s {
	case Arc:
		return "Arc"
	default:
		return "Classic"
	}
}

// Zone colours a span of the band, as a car's green, amber and red zones do.
// The parts of From and To outside the gauge's range are cut away; a zone
// whose From is above its To is drawn the other way round. A zero Color takes
// the next of the chart palette.
type Zone struct {
	From, To float64
	Color    sty.Color
}

// Option configures a gauge before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Title sets the card's header title. Supports reactive ui.StringValue.
func Title[V ui.StringValue](title V) Option {
	return optionFunc(func(cfg *config) { cfg.title = values.String(title) })
}

// Description sets the muted subtitle shown beneath Title. Supports reactive
// ui.StringValue.
func Description[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) { cfg.description = values.String(text) })
}

// HeaderAction places custom controls on the top-right beside the title.
func HeaderAction(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.headerAction = build })
}

// GlassDetails enables additional glass layers for the dial and its parts
// on Liquid and Lens. By default only the outer surface samples the backdrop.
func GlassDetails(enabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.glassDetails = enabled })
}

// Frameless removes the outer glass card, so the gauge can sit directly in
// another container. Arc style defaults to frameless when no title or
// description is set.
func Frameless(frameless bool) Option {
	return optionFunc(func(cfg *config) {
		cfg.frameless = frameless
		cfg.framelessSet = true
	})
}

// Height sets the dial's canvas height in DIPs (default 220, or 176 when
// Small). The dial is as wide as the canvas allows, and round.
func Height(dip float32) Option {
	return optionFunc(func(cfg *config) { cfg.height = dip })
}

// Small uses compact typography, tighter padding and a shorter default dial.
func Small(small bool) Option {
	return optionFunc(func(cfg *config) { cfg.small = small })
}

// Radius overrides the outer card's corner radius (<= 0 uses the theme's).
func Radius(dip float32) Option {
	return optionFunc(func(cfg *config) { cfg.radius = dip })
}

// Caption is the small tracked label above the value in the dial, as a
// speedometer's "SPEED". It is set in capitals; an empty caption draws none.
// Supports reactive ui.StringValue.
func Caption[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) { cfg.caption = values.String(text) })
}

// Unit is the label under the value in the dial, as "km/h" or "%". Supports
// reactive ui.StringValue.
func Unit[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) { cfg.unit = values.String(text) })
}

// Label sets the status label shown in the lower opening of an Arc gauge
// (for example, "Low", "Mid", or "Critical"). When unset, Arc falls back to
// Unit. Supports reactive ui.StringValue.
func Label[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) { cfg.label = values.String(text) })
}

// Needle shows or hides the pointer needle. Classic defaults to true; Arc
// defaults to false.
func Needle(show bool) Option {
	return optionFunc(func(cfg *config) {
		if show {
			cfg.needle = 1
		} else {
			cfg.needle = -1
		}
	})
}

// Glow toggles the luminous halo and tip flare along the progress arc. Arc
// defaults to true; Classic defaults to false.
func Glow(show bool) Option {
	return optionFunc(func(cfg *config) {
		if show {
			cfg.glow = 1
		} else {
			cfg.glow = -1
		}
	})
}

// LightEffect selects the lighting effect painted along the gauge's progress
// arc (and its outer rim when applicable).
type LightEffect uint8

const (
	// LightNone follows the Style/Glow defaults (Glow on Arc, none on Classic).
	LightNone LightEffect = iota
	// LightGlow paints a luminous arc with a Gaussian halo and tip flare.
	LightGlow
	// LightSweep animates a flowing light beam sweeping along the progress arc.
	LightSweep
	// LightPointer illuminates the arc segment nearest to the pointer.
	LightPointer
	// LightIridescent paints a chromatic iridescent luminous arc.
	LightIridescent
	// LightSpecular paints a tinted Fresnel highlight along the progress arc.
	LightSpecular
)

func (e LightEffect) apply(cfg *config) {
	cfg.lightEffect = e
	cfg.lightEffectSet = true
}

// String names the gauge's arc light effect.
func (e LightEffect) String() string {
	return lightModeFor(e).String()
}

func lightModeFor(e LightEffect) light.Mode {
	switch e {
	case LightGlow:
		return light.Glow
	case LightSweep:
		return light.Sweep
	case LightPointer:
		return light.Pointer
	case LightIridescent:
		return light.Iridescent
	case LightSpecular:
		return light.Specular
	default:
		return light.None
	}
}

// Light selects the lighting effect painted along the gauge's progress arc.
func Light(effect LightEffect) Option {
	return optionFunc(func(cfg *config) {
		cfg.lightEffect = effect
		cfg.lightEffectSet = true
	})
}

// LightIntensity scales the arc light brightness and bloom (<= 0 defaults to 1).
func LightIntensity(intensity float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightIntensity = intensity })
}

// LightSecondary sets an optional secondary tint for dual-tone arc highlights.
func LightSecondary(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.lightSecondary = color })
}

// LightBloomWidth sets the Gaussian halo width for Glow and Sweep as a
// multiple of the default width, independently of the core stroke.
func LightBloomWidth(scale float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightBloomWidth = scale })
}

// LightIncidenceAngle sets the Specular light's angle from the screen normal,
// in degrees, for Fresnel reflection around the arc.
func LightIncidenceAngle(degrees float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightIncidence = &degrees })
}

// LightAngle sets the directional angle in degrees for Specular and Iridescent
// arc highlights.
func LightAngle(degrees float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightAngle = degrees })
}

// LightSpread sets the frosted diffusion width in DIPs for LightSpecular (or
// tip flare / reveal radius for other light modes).
func LightSpread(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightSpread = dips })
}

// BezelTicks toggles the fine decorative tick ring around the outer edge of an
// Arc dial (default true for Arc, false for Classic).
func BezelTicks(show bool) Option {
	return optionFunc(func(cfg *config) {
		if show {
			cfg.bezelTicks = 1
		} else {
			cfg.bezelTicks = -1
		}
	})
}

// Format customizes the value, the tick labels and what assistive technology
// reads. The default is the charts' compact number.
func Format(fn func(value float64) string) Option {
	return optionFunc(func(cfg *config) { cfg.format = fn })
}

// Angles sets where the scale starts and how far round it runs, in degrees
// clockwise from three o'clock, as the dial is drawn. The default is 135 for
// 270 degrees: the sweep of a speedometer, from the lower left round the top
// to the lower right. The sweep is kept between 30 and 340 degrees, so that
// the dial keeps an opening.
func Angles(start, sweep float32) Option {
	return optionFunc(func(cfg *config) {
		cfg.start, cfg.sweep = start, sweep
		cfg.anglesSet = true
	})
}

// Ticks sets how many numbered ticks the scale has, the two ends included
// (default 6 for Classic, 0 for Arc), at most 12. Fewer than two hides the
// scale.
func Ticks(count int) Option {
	return optionFunc(func(cfg *config) {
		cfg.major = count
		cfg.ticksSet = true
	})
}

// MinorTicks sets how many unnumbered ticks lie between two numbered ones
// (default 4), at most 10. Zero draws none.
func MinorTicks(count int) Option {
	return optionFunc(func(cfg *config) { cfg.minor = count })
}

// TickLabels shows or hides the numbers beside the scale (default true).
func TickLabels(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.tickLabels = show })
}

// Zones colours spans of the band, in the order given, so that a redline and
// the green, amber and red of a dashboard read at a glance.
func Zones(zones ...Zone) Option {
	return optionFunc(func(cfg *config) { cfg.zones = append(cfg.zones, zones...) })
}

// Redline colours the band from at to the gauge's upper bound in the color of
// failure, as a tachometer's redline. It is drawn over the zones.
func Redline(at float64) Option {
	return optionFunc(func(cfg *config) { cfg.redline = &at })
}

// Progress draws the part of the band from the lower bound to the value. It
// is the default when no zone colours the band, and off when one does, so
// that a car's zones read as themselves; Progress(true) draws it over zones
// too, as a thin arc inside the band.
func Progress(show bool) Option {
	return optionFunc(func(cfg *config) {
		if show {
			cfg.progress = 1
		} else {
			cfg.progress = -1
		}
	})
}

// Readout shows or hides the value in the dial (default true).
func Readout(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.readout = show })
}

// Tint is the color of the value's arc, the needle and the hub's dot: the
// progress bar's azure by default, or a product's own.
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Interactive previews the pointer's value on the dial and lets a click or
// drag set it. It also enables arrow keys, Home and End, a focus mark, and
// the value assistive technology reads.
func Interactive(interactive bool) Option {
	return optionFunc(func(cfg *config) { cfg.interactive = interactive })
}

// Step makes the values the lower bound and the multiples of step from it, as
// a stepped scale's: a drag snaps to them, and the arrows move by one. The
// keyboard moves the value by a hundredth of the range otherwise.
func Step(step float64) Option {
	return optionFunc(func(cfg *config) { cfg.step = step })
}

// Disabled dims an interactive gauge and takes it out of the pointer's and
// the keys' way. Supports reactive ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(cfg *config) {
		cfg.disabled = values.Bool(disabled)
		cfg.dynamicDisabled = values.Dynamic(disabled)
	})
}

// OnChange runs fn with the value chosen, as the pointer or the keys choose
// another. The app can read the same change from the value it passed.
func OnChange(fn func(value float64)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Animated enables the needle's spring, the scale's sweep at first sight,
// and pointer feedback transitions, respecting Reduce Motion (default true).
func Animated(animated bool) Option {
	return optionFunc(func(cfg *config) { cfg.animated = animated })
}

// Name is what assistive technology calls the gauge: "Gauge" by default, or
// the title when one is set.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Solid draws the card and the dial as the stylesheet does: it is the
// default, so it is only needed to take a gauge back from another face.
// Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the card or frameless dial with mygo's glass plugin. Supports
// reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	read := values.Bool(liq)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the card or frameless dial with goglass's own Liquid Glass, the
// reference's optics. Supports reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Skin selects the gauge's surface material family (Solid, Liquid, or Lens)
// and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the card with a caller-provided material; the dial keeps
// the stylesheet's finish.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = chart.SkinCustom
		cfg.skinFunc = nil
		cfg.custom = m
	})
}

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

// config is everything the options can change.
// Feedback configures decorative hover highlight and drag-press feedback
// intensity for interactive gauges.
func Feedback(src gfeedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = src })
}

type config struct {
	feedbackSource gfeedback.Source
	policy             face.SurfacePolicy
	style              Style
	title, description func() string
	caption, unit      func() string
	label              func() string
	headerAction       func()
	frameless          bool
	framelessSet       bool
	glassDetails       bool
	height             float32
	small              bool
	radius             float32

	lo, hi          float64
	start, sweep    float32
	anglesSet       bool
	major, minor    int
	ticksSet        bool
	tickLabels      bool
	zones           []Zone
	redline         *float64
	progress        int
	needle          int
	glow            int
	lightEffect     LightEffect
	lightEffectSet  bool
	lightIntensity  float32
	lightSecondary  sty.Color
	lightAngle      float32
	lightBloomWidth float32
	lightIncidence  *float32
	lightSpread     float32
	bezelTicks      int
	readout         bool
	format          func(float64) string

	tint            sty.Color
	interactive     bool
	step            float64
	disabled        func() bool
	dynamicDisabled bool
	onChange        func(float64)

	animated bool
	name     string
	skin     chart.Skin
	skinFunc func() theme.Skin
	custom   ui.Material
}

func (cfg config) resolveSkin() chart.Skin {
	if cfg.policy.Flat() {
		return chart.SkinSolid
	}
	if cfg.skinFunc != nil {
		return chart.SkinFromTheme(cfg.skinFunc())
	}
	return cfg.skin
}

func (cfg config) isDisabled() bool { return cfg.disabled != nil && cfg.disabled() }
func (cfg config) getTitle() string {
	if cfg.title != nil {
		return cfg.title()
	}
	return ""
}
func (cfg config) getDescription() string {
	if cfg.description != nil {
		return cfg.description()
	}
	return ""
}
func (cfg config) getCaption() string {
	if cfg.caption != nil {
		return cfg.caption()
	}
	return ""
}
func (cfg config) getUnit() string {
	if cfg.unit != nil {
		return cfg.unit()
	}
	return ""
}
func (cfg config) getLabel() string {
	if cfg.label != nil {
		return cfg.label()
	}
	return ""
}

// Gauge holds the retained dial and its bound reading.
type Gauge struct {
	ui.Element
	cfg   config
	value *ui.Signal[float64]
	lo    float64
	hi    float64
}

// Value returns the gauge's value, clamped to its range.
func (g Gauge) Value() float64 {
	if g.value == nil {
		return 0
	}
	return clampValue(g.value.Get(), g.lo, g.hi)
}

// dial is the distances a gauge is drawn by, in the element's local axes.
type dial struct {
	cx, cy    float32
	radius    float32 // to the dial's outer edge
	bandOuter float32
	bandInner float32
	bandWidth float32
	labelR    float32
	tipR      float32
	baseR     float32
	rootR     float32
	baseHalf  float32
	rootHalf  float32
	hubR      float32
	readoutR  float32
}

// dialFor measures a dial in a box of w by h DIPs.
func dialFor(w, h float32, small bool) dial {
	r := max(0, min(w, h)/2-4)
	bandW := max(7, min(16, r*0.095))
	if small {
		bandW *= 0.92
	}
	labelOut := max(9, min(21, r*0.13))
	bandOuter := max(0, r-labelOut)
	bandInner := max(0, bandOuter-bandW)
	hubR := max(6, min(12, r*0.078))
	return dial{
		cx:        w / 2,
		cy:        h / 2,
		radius:    r,
		bandOuter: bandOuter,
		bandInner: bandInner,
		bandWidth: bandW,
		labelR:    max(0, r-6),
		tipR:      bandInner + bandW*0.35,
		baseR:     hubR * 2.1,
		rootR:     -hubR * 1.9,
		baseHalf:  max(2.2, min(4.5, r*0.022)),
		rootHalf:  max(1.6, min(3.2, r*0.017)),
		hubR:      hubR,
		readoutR:  min(r*0.49, bandInner*0.66),
	}
}

// The springs of the needle: a drag follows the pointer closely, and a value
// chosen by a click or a key settles into place after it.
var (
	needleSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.14}}
	dragSpring   = ui.Animation{Spring: ui.SpringOptions{Duration: 140 * time.Millisecond}}
)

// fade is how the focus mark, the hover light and the readout follow their
// state. They move nothing, so they keep easing under Reduce Motion.
var fade = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}

// glassy reports whether the gauge's dial is made of glass: mygo's plugin or
// goglass's own Liquid Glass. The stylesheet's face keeps its flat finish.
func glassy(cfg config) bool {
	return cfg.skin == chart.SkinLiquid || cfg.skin == chart.SkinLens
}

// bandGlass is the material the groove is made of: clear glass with the muted
// tint on the plugin, and a regular lens on goglass's, as the progress bar's
// track is.
func bandGlass(cfg config, t theme.Theme, g dial) ui.Material {
	switch cfg.skin {
	case chart.SkinLiquid:
		return face.Liquid{Style: glass.Clear, Tint: t.Muted}
	case chart.SkinLens:
		return liquid.Material{
			Style:        liquid.Regular,
			Circular:     true,
			Refraction:   max(8, g.bandWidth*0.8),
			Bezel:        max(5, g.bandWidth*0.45),
			BezelProfile: liquid.BezelConcave,
			Specular:     true,
		}
	}
	return nil
}

// inkGlass tints a filled arc. The groove supplies its edge lighting.
func inkGlass(cfg config, g dial, tint sty.Color) ui.Material {
	switch cfg.skin {
	case chart.SkinLiquid:
		return face.Liquid{Style: glass.Clear, Tint: tint}
	case chart.SkinLens:
		return liquid.Material{
			Style: liquid.Clear, Tint: tint,
			Circular:   true,
			Refraction: max(6, g.bandWidth*0.8),
			Bezel:      max(3, g.bandWidth*0.45),
		}
	}
	return nil
}

// needleGlass is the material the needle is made of, a lens a little shallower
// than the band's: a blade has little room to bend what is behind it.
func needleGlass(cfg config, tint sty.Color) ui.Material {
	switch cfg.skin {
	case chart.SkinLiquid:
		return face.Liquid{Style: glass.Clear, Tint: tint}
	case chart.SkinLens:
		return liquid.Material{
			Style: liquid.Clear, Tint: tint,
			Circular:   true,
			Refraction: 6, Bezel: 3, Specular: true,
		}
	}
	return nil
}

// paintGlass paints a material within path, on a box of the dial's size, so
// that the material's rim and lens stay at the dial's edge while the path cuts
// the shape it fills. A nil material draws nothing.
func paintGlass(p *ui.Painter, path *ui.Path, box ui.Rect, radii [4]float32, m ui.Material) {
	if path == nil || m == nil {
		return
	}
	p.ClipPath(path, func() { m.PaintMaterial(p, box, radii) })
}

// New builds a gauge of value between lo and hi, with opts applied in order.
// Use c.Key(id) before construction when the gauge needs a stable key. Bounds
// that are equal are widened by one, so that the dial has a scale; bounds that
// are NaN or infinite become 0 and 100.
func New(value *ui.Signal[float64], lo, hi float64, opts ...Option) Gauge {
	c := ui.Current()

	cfg := config{
		start:      135,
		sweep:      270,
		major:      6,
		minor:      4,
		tickLabels: true,
		readout:    true,
		animated:   true,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if value == nil {
		return Gauge{}
	}
	if math.IsNaN(lo) || math.IsNaN(hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
		lo, hi = 0, 100
	}
	if hi < lo {
		lo, hi = hi, lo
	}
	if hi == lo {
		hi = lo + 1
	}
	if cfg.style == Arc {
		if !cfg.framelessSet && cfg.title == nil && cfg.description == nil && cfg.headerAction == nil {
			cfg.frameless = true
		}
		if !cfg.anglesSet {
			cfg.start, cfg.sweep = 145, 250
		}
		if !cfg.ticksSet {
			cfg.major = 0
		}
	}
	cfg.lo, cfg.hi = lo, hi
	cfg.sweep = clamp(cfg.sweep, 30, 340)
	cfg.major = max(0, min(12, cfg.major))
	cfg.minor = max(0, min(10, cfg.minor))

	readTheme := cfg.policy.Track(c, face.ContainerSurface, cfg.skin == chart.SkinCustom)
	spacing := float32(14)
	if cfg.small {
		spacing = 10
	}
	plotH := cfg.height
	if plotH <= 0 {
		if cfg.small {
			plotH = 176
		} else {
			plotH = 220
		}
	}
	radius := func(t theme.Theme) float32 {
		if cfg.radius > 0 {
			return cfg.radius
		}
		return t.Radius * 1.4
	}

	el := cfg.policy.Column(func() bool {
		return !cfg.frameless && (cfg.resolveSkin() != chart.SkinSolid || readTheme().Blur > 0)
	}).Style(sty.Width(sty.Fill), sty.Shrink(0), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	if !cfg.frameless {
		chart.ApplyFrameReactive(el, readTheme, radius, cfg.resolveSkin, cfg.custom)
		el.Style(sty.Padding(spacing), sty.Gap(spacing*0.85), sty.Overflow(sty.Clip))
	} else {
		el.Style(sty.Gap(spacing * 0.75))
	}

	nameFn := func() string {
		if cfg.name != "" {
			return cfg.name
		}
		if s := cfg.getTitle(); s != "" {
			return s
		}
		if s := cfg.getLabel(); s != "" {
			return s
		}
		return "Gauge"
	}

	tintFor := func(t theme.Theme) sty.Color {
		if cfg.tint.A > 0 {
			return cfg.tint
		}
		return t.Progress
	}
	fmtVal := cfg.format
	if fmtVal == nil {
		fmtVal = chart.FormatNumber
	}
	fromZone := len(cfg.zones) > 0 || cfg.redline != nil
	showProgress := cfg.progress > 0 || (cfg.progress == 0 && !fromZone)
	accessValue := func(v float64) string {
		text := fmtVal(clampValue(v, lo, hi))
		if u := cfg.getUnit(); u != "" {
			return text + " " + u
		}
		return text
	}
	if math.IsNaN(cfg.step) || math.IsInf(cfg.step, 0) {
		cfg.step = 0
	}
	nudge := cfg.step
	if nudge <= 0 {
		nudge = (hi - lo) / 100
	}

	var dialEl ui.Element
	reading := func() float64 { return clampValue(value.Get(), lo, hi) }
	commit := func(v float64) {
		v = clampValue(v, lo, hi)
		if cfg.step > 0 {
			v = values.SnapStep(v, lo, hi, cfg.step)
		}
		if v == value.Peek() || (cfg.step <= 0 && math.Abs(v-value.Peek()) <= math.Abs(hi-lo)*1e-6) {
			return
		}
		value.Set(v)
		dialEl.SetChanged()
		el.SetChanged()
		if cfg.onChange != nil {
			cfg.onChange(v)
		}
	}

	el.Children(func() {
		if cfg.title != nil || cfg.description != nil || cfg.headerAction != nil {
			titleSize := float32(15.5)
			descSize := float32(12.5)
			if cfg.small {
				titleSize = 13.5
				descSize = 11.5
			}
			ui.Show(func() bool {
				return cfg.getTitle() != "" || cfg.getDescription() != "" || cfg.headerAction != nil
			}, func() {
				ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Start), sty.Gap(10)).Children(func() {
					ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.Gap(2)).Children(func() {
						if cfg.title != nil {
							ui.Show(func() bool { return cfg.title() != "" }, func() {
								ui.Text(cfg.title).Style(sty.FontSize(titleSize), sty.FontWeight(600), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
							})
						}
						if cfg.description != nil {
							ui.Show(func() bool { return cfg.description() != "" }, func() {
								ui.Text(cfg.description).Style(sty.FontSize(descSize), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
							})
						}
					})
					if cfg.headerAction != nil {
						cfg.headerAction()
					}
				})
			})
		}

		dialEl = ui.Box().Style(sty.Width(sty.Fill), sty.Height(plotH)).
			Label(nameFn).Range(lo, hi, reading).Value(func() string { return accessValue(reading()) })
		enabled := func() bool { return cfg.interactive && !ui.Untrack(cfg.isDisabled) }
		if cfg.interactive {
			dialEl.Focusable().FocusRing(false).Role(ui.RoleSlider).Disabled(cfg.isDisabled)
			if cfg.step > 0 {
				dialEl.Step(cfg.step)
			}
		} else {
			dialEl.Role(ui.RoleProgress)
		}
		held := false
		needle := ui.NewAnimated(0, needleSpring)
		active := ui.NewSignal(false)
		feedback := newFeedback()
		if cfg.interactive {
			dialEl.Style(sty.Cursor(func() sty.CursorShape {
				if cfg.isDisabled() {
					return sty.CursorDefault
				}
				return sty.CursorPointer
			}))
			dialEl.OnKey(func(ev ui.KeyEvent) bool {
				if !enabled() || ev.Mods&^ui.Shift != 0 {
					return false
				}
				step := nudge
				if ev.Mods&ui.Shift != 0 {
					step *= 10
				}
				v := value.Peek()
				switch ev.Key {
				case ui.KeyLeft, ui.KeyDown:
					v -= step
				case ui.KeyRight, ui.KeyUp:
					v += step
				case ui.KeyPageDown:
					v -= step * 10
				case ui.KeyPageUp:
					v += step * 10
				case ui.KeyHome:
					v = lo
				case ui.KeyEnd:
					v = hi
				default:
					return false
				}
				commit(v)
				return true
			})
		}
		// Sample local coordinates from the current committed dial, including
		// a drag that continues outside the element.
		var lightPtr light.PointerState
		lightAlpha := ui.AnimateTo(func() float32 { return motion.Bool(active.Get()) }, motion.Color)
		point := func(x, y float32) {
			lightPtr.X, lightPtr.Y = x, y
			active.Set(true)
			if enabled() {
				bounds := dialEl.LayoutBounds()
				f, valid := fractionAt(dialFor(bounds.W, bounds.H, cfg.small), cfg, x, y)
				v := lo + (hi-lo)*float64(f)
				if valid && held {
					commit(v)
				}
				if cfg.step > 0 {
					f = fractionAtValue(values.SnapStep(v, lo, hi, cfg.step), lo, hi)
				}
				feedback.aim(f, valid, held, cfg.animated)
			}
			dialEl.Repaint()
		}
		if cfg.interactive || effectiveLightMode(cfg) == light.Pointer {
			dialEl.OnPointerMove(point).OnHover(func(in bool) {
				active.Set(in)
				if !in && !held {
					feedback.aim(0, false, false, cfg.animated)
				}
			})
		}
		if cfg.interactive {
			if cfg.dynamicDisabled {
				ui.Watch(cfg.isDisabled, func(disabled, _ bool) {
					if disabled {
						held = false
						active.Set(false)
						feedback.aim(0, false, false, false)
					}
				})
			}
			dialEl.OnPointer(func(e ui.PointerEvent) {
				if !enabled() {
					return
				}
				switch e.Kind {
				case ui.PointerPress:
					held = e.Button == 0
				case ui.PointerMove:
					if !held {
						return
					}
				case ui.PointerRelease, ui.PointerCancel:
					held = false
					if e.Kind == ui.PointerCancel || !active.Peek() {
						feedback.aim(0, false, false, cfg.animated)
						return
					}
				}
				point(e.X, e.Y)
			})
		}
		ui.Watch(reading, func(v, _ float64) {
			f := fractionAtValue(v, lo, hi)
			switch {
			case !cfg.animated:
				needle.Jump(f)
			case held:
				needle.Animate(f, dragSpring)
			default:
				needle.Animate(f, needleSpring)
			}
		})
		entry := ui.NewAnimated(1, fade)
		if cfg.animated {
			entry = motion.Enter(dialEl, ui.Animation{Duration: 620 * time.Millisecond, Ease: ui.EaseOut})
		}
		focus := ui.AnimateTo(func() float32 { return motion.Bool(dialEl.FocusVisible()) }, fade)
		ui.Effect(func() {
			readTheme()
			c.Preferences()
			cfg.resolveSkin()
			cfg.getCaption()
			cfg.getUnit()
			cfg.getLabel()
			needle.Get()
			entry.Get()
			focus.Get()
			lightAlpha.Get()
			feedback.fraction.Get()
			feedback.visible.Get()
			feedback.press.Get()
			if cfg.feedbackSource != nil {
				cfg.feedbackSource()
			}
			value.Get()
			dialEl.Repaint()
		})
		dialEl.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			lightPtr.Strength = lightAlpha.Peek()
			paintCfg := cfg
			paintCfg.skin = ui.Untrack(cfg.resolveSkin)
			flatCard := t.Card
			if p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
				bg := p.Theme().Background
				bg.A = 255
				flatCard = flatCard.Over(bg)
				paintCfg.glassDetails = false
			}
			fb := feedback.sample()
			if cfg.feedbackSource != nil {
				res := gfeedback.Resolve(ui.Untrack(func() gfeedback.Policy { return gfeedback.Read(cfg.feedbackSource) }), gfeedback.Medium, gfeedback.Strong, true, p.Preferences())
				if res.Hover == gfeedback.None {
					fb.visible = 0
				}
				fb.pressed *= res.Gain
				lightPtr.Strength *= res.Gain
			}
			drawGauge(p, r, t, flatCard, paintCfg, dialFor(r.W, r.H, cfg.small),
				needle.Peek(), entry.Peek(), focus.Peek(), fb, lightPtr,
				clampValue(value.Peek(), lo, hi), tintFor(t), fmtVal, fromZone, showProgress)
		})
	})

	return Gauge{Element: el, cfg: cfg, value: value, lo: lo, hi: hi}
}

func showNeedleFor(cfg config) bool {
	return cfg.needle > 0 || (cfg.needle == 0 && cfg.style == Classic)
}

func showGlowFor(cfg config) bool {
	return cfg.glow > 0 || (cfg.glow == 0 && cfg.style == Arc)
}

func effectiveLightMode(cfg config) light.Mode {
	if cfg.lightEffectSet {
		return lightModeFor(cfg.lightEffect)
	}
	if cfg.style == Arc && showGlowFor(cfg) {
		return light.Glow
	}
	return light.None
}

func showBezelTicksFor(cfg config) bool {
	return cfg.bezelTicks > 0 || (cfg.bezelTicks == 0 && cfg.style == Arc)
}

// drawGauge paints the scale and the needle of one gauge.
func drawGauge(p *ui.Painter, r ui.Rect, t theme.Theme, flatCard sty.Color, cfg config, g dial,
	frac, entry, focus float32, feedback dialFeedback, lightPtr light.PointerState, reading float64, tint sty.Color,
	fmtVal func(float64) string, fromZone, showProgress bool,
) {
	if r.W <= 0 || r.H <= 0 || g.radius < 8 {
		return
	}
	if cfg.style == Arc {
		drawArcGauge(p, r, t, flatCard, cfg, g, frac, entry, focus, feedback, lightPtr, reading, tint, fmtVal, fromZone, showProgress)
		return
	}
	cx, cy := r.X+g.cx, r.Y+g.cy
	start := cfg.start * float32(math.Pi) / 180
	sweep := cfg.sweep * float32(math.Pi) / 180
	entry = clamp(entry, 0, 1)
	frac = clamp(frac, 0, 1)
	zoneAlpha := float32(0.90)
	switch cfg.skin {
	case chart.SkinLiquid:
		zoneAlpha = 0.96
	case chart.SkinLens:
		zoneAlpha = 0.94
	}
	glassBand := glassy(cfg) && cfg.glassDetails
	dialBox := ui.Rect{X: cx - g.radius, Y: cy - g.radius, W: 2 * g.radius, H: 2 * g.radius}
	dialRadii := [4]float32{g.radius, g.radius, g.radius, g.radius}

	// The groove: a band recessed in the pane, lit along its upper edge. On
	// request, GlassDetails gives the band its own refraction.
	trackEnd := start + sweep*entry
	if trackEnd > start && g.bandOuter > g.bandInner {
		paint := bandPaint{border: t.Edge.Alpha(0.45), borderWidth: max(t.Hairline, 0.5)}
		if glassBand {
			trackPath := annulusPath(cx, cy, g.bandInner, g.bandOuter, start, trackEnd)
			paintGlass(p, trackPath, dialBox, dialRadii, bandGlass(cfg, t, g))
		} else {
			paint.base = t.Muted
			paint.start, paint.end = t.Rim.Alpha(0.10), t.Shade.Alpha(0.06)
			paint.angle, paint.midAt = 180, 0.55
		}
		paintBand(p, dialBox, g.bandInner, g.bandOuter, start, trackEnd, paint)
	}

	// The zones: bands of product color lying in the groove, cut apart by
	// the page showing between them.
	if fromZone {
		drawZones(p, t, cfg, g, cx, cy, start, sweep, entry, zoneAlpha)
	}

	// The value's arc. Over a plain groove it fills the band; over zones it
	// is a thin arc inside it, so that both read.
	if showProgress && frac > 0.0005 {
		end := start + sweep*frac*entry
		if !fromZone {
			if glassBand {
				paintGlass(p, annulusPath(cx, cy, g.bandInner, g.bandOuter, start, end), dialBox, dialRadii, inkGlass(cfg, g, tint))
			} else {
				paintBand(p, dialBox, g.bandInner, g.bandOuter, start, end, bandPaint{
					angle: 170, midAt: 0.45, mid: tint,
					start: theme.Mix(tint, sty.RGB(255, 255, 255), 80),
					end:   theme.Mix(tint, sty.RGB(0, 0, 0), 88),
				})
			}
		} else {
			inner := g.bandInner + g.bandWidth*0.28
			p.StrokePath(arcPath(cx, cy, inner, start, end).Cap(ui.RoundCap),
				max(2, g.bandWidth*0.22), tint.Alpha(0.9))
		}
	}

	// The instrument's cover, over the colors rather than under them: the
	// band and its fills are read through a circle of glass, whose rim
	// frames the scale as a lens frames a dial. The ticks, the needle and
	// the readout are painted over it, so the type stays sharp.
	drawCover(p, t, cfg, g, cx, cy, dialBox, dialRadii)

	// The groove's light: a shadow under its outer lip, a light along its
	// inner wall and a cool fall across it, so that the band reads as cut
	// into the dial rather than laid on it. The colored fills take the same
	// light, which is what makes them panes of glass in the channel.
	drawGroove(p, t, g, start, start+sweep*entry, dialBox)

	// The scale: numbers outside the band, ticks inside it.
	drawScale(p, t, cfg, g, cx, cy, start, sweep, entry, fmtVal)

	// The readout occupies the middle of the dial. With the readout hidden,
	// the needle spans the scale and its full counterweight is visible.
	hasReadout := cfg.readout && g.readoutR >= 12
	if hasReadout {
		g.rootR = g.readoutR + max(2, g.radius*0.022)
		g.baseR = g.rootR + max(2, g.radius*0.04)
		g.rootHalf = g.baseHalf * 0.75
	}
	angle := start + sweep*frac
	if showNeedleFor(cfg) {
		drawNeedle(p, t, cfg, g, cx, cy, angle, tint)
	}
	if hasReadout {
		drawReadout(p, t, cfg, g.readoutR, cx, cy, reading, tint, fmtVal)
	} else if showNeedleFor(cfg) && g.radius >= g.hubR*1.5 {
		drawHub(p, t, cfg, g, cx, cy, tint)
	}
	if showProgress && frac > 0.0005 {
		end := start + sweep*frac*entry
		midR := (g.bandInner + g.bandOuter) * 0.5
		if mode := effectiveLightMode(cfg); mode != light.None {
			spread := cfg.lightSpread
			if spread <= 0 {
				spread = clamp(g.radius*0.30, 14, 42)
			}
			light.DrawArcPointer(p, cx, cy, midR, start, end, r.X+lightPtr.X, r.Y+lightPtr.Y, light.Spec{
				Mode:            mode,
				Color:           tint,
				Secondary:       cfg.lightSecondary,
				Width:           max(2.5, g.bandWidth*0.36),
				Intensity:       cfg.lightIntensity,
				Angle:           cfg.lightAngle,
				BloomWidthScale: cfg.lightBloomWidth,
				IncidenceAngle:  cfg.lightIncidence,
				Dark:            t.Dark,
				Animated:        cfg.animated,
				Pointer:         lightPtr,
				TipFlare:        showGlowFor(cfg) || mode == light.Glow || mode == light.Sweep,
				Spread:          spread,
			})
		} else if showGlowFor(cfg) {
			tipX, tipY := pointOn(cx, cy, midR, end)
			outerRadius := clamp(g.radius*0.34, 16, 48)
			if cfg.lightBloomWidth > 0 {
				outerRadius *= cfg.lightBloomWidth
			}
			p.Clip(dialBox, g.radius, func() {
				light.DrawTipFlare(p, tipX, tipY, max(3, g.bandWidth*0.42), outerRadius, tint, 1, t.Dark)
			})
		}
	}

	// The pointer previews a position on the scale. The focus ring is
	// independent so the keyboard has a visible target.
	drawDialPointer(p, t, cx, cy, (g.bandInner+g.bandOuter)*0.5, g.bandWidth, start, sweep, tint, feedback)
	if focus > 0.01 {
		ring := ui.Rect{
			X: cx - g.radius - 1, Y: cy - g.radius - 1,
			W: 2 * (g.radius + 1), H: 2 * (g.radius + 1),
		}
		color := t.FocusLine
		if cfg.skin != chart.SkinSolid && cfg.skin != chart.SkinCustom {
			color = t.Ring.Alpha(0.55)
		}
		p.Border(ring, color.Alpha(focus), 2, g.radius+1)
	}
}

// drawArcGauge paints the minimalist circular glass dial: a round translucent
// glass disc with a machined rim and bezel ticks, a recessed rounded groove,
// a glowing progress arc with no needle by default, a centered numeric value,
// and the status label in the lower opening.
func drawArcGauge(p *ui.Painter, r ui.Rect, t theme.Theme, flatCard sty.Color, cfg config, g dial,
	frac, entry, focus float32, feedback dialFeedback, lightPtr light.PointerState, reading float64, tint sty.Color,
	fmtVal func(float64) string, fromZone, showProgress bool,
) {
	cx, cy := r.X+g.cx, r.Y+g.cy
	rad := g.radius
	start := cfg.start * float32(math.Pi) / 180
	sweep := cfg.sweep * float32(math.Pi) / 180
	entry = clamp(entry, 0, 1)
	frac = clamp(frac, 0, 1)

	dialBox := ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}
	dialRadii := [4]float32{rad, rad, rad, rad}

	// 1. Circular glass disc body, outer bevel rim, and optional bezel ticks.
	drawArcDisc(p, t, flatCard, cfg, cx, cy, rad, dialBox, dialRadii)
	if showBezelTicksFor(cfg) {
		drawBezelTicks(p, t, cx, cy, rad)
	}

	// 2. Sleek recessed circular track with soft inward bowl shadow, inset
	// cleanly inside the precision bezel tick ring.
	trackR := rad * 0.74
	trackW := clamp(rad*0.078, 5.5, 9.5)
	if cfg.small {
		trackW = clamp(rad*0.072, 4.8, 8.2)
	}
	trackEnd := start + sweep*entry
	if trackEnd > start+1e-4 {
		trackArc := arcPath(cx, cy, trackR, start, trackEnd).Cap(ui.RoundCap)
		// Soft recessed bowl shadow falling gently inward from the track.
		if !p.Preferences().ReduceTransparency && !p.Preferences().HighContrast {
			shadowR := max(4, trackR-trackW*0.72)
			shadowArc := arcPath(cx, cy, shadowR, start, trackEnd).Cap(ui.RoundCap)
			shadowCol := t.WellShade.Alpha(0.10)
			if t.Dark {
				shadowCol = sty.RGBA(4, 10, 18, 0.24)
			}
			p.StrokePath(shadowArc, trackW*1.15, shadowCol)
		}

		// Subtle outer catch-light around the recessed channel.
		rimAlpha := float32(0.14)
		if t.Dark {
			rimAlpha = 0.12
		}
		p.StrokePath(trackArc, trackW+max(1.2, rad*0.014), t.Rim.Alpha(rimAlpha))

		// Main dark recessed channel.
		channelColor := t.Muted.Alpha(0.76)
		if t.Dark {
			channelColor = sty.RGBA(6, 11, 18, 0.58)
		}
		if p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
			channelColor = theme.Mix(t.Muted, t.Background, 70)
		}
		p.StrokePath(trackArc, trackW, channelColor)

		// Inner shadow depth along the top of the channel and soft catch-light at bottom.
		p.StrokePathGradient(trackArc, trackW*0.86, ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: t.WellShade.Alpha(0.32), At: 0},
				{Color: sty.Transparent, At: 0.48},
				{Color: t.WellRim.Alpha(0.15), At: 1},
			},
		})
	}

	// 3. Optional zones inside the groove.
	if fromZone {
		drawArcZones(p, t, cfg, cx, cy, trackR, trackW*0.42, start, sweep, entry)
	}

	// 4. Luminous progress arc centered flush inside the track channel.
	// Pinpoint tip flare triggers when Glow(true) is explicitly requested or
	// at high/critical readings (frac >= 0.65), matching the HD reference.
	arcW := clamp(trackW*0.60, 3.0, 5.2)
	showGlow := showGlowFor(cfg)
	tipFlare := showGlow && (cfg.glow > 0 || frac >= 0.65)
	if showProgress && frac > 0.0005 {
		end := start + sweep*frac*entry
		if end > start+1e-4 {
			drawArcProgress(p, r, cx, cy, rad, trackR, arcW, start, end, tint, cfg, lightPtr, tipFlare, t.Dark)
		}
	}

	// 5. Optional scale ticks if the caller explicitly requested them.
	if cfg.major >= 2 {
		arcDial := g
		arcDial.bandOuter = trackR + trackW*0.5
		arcDial.bandInner = trackR - trackW*0.5
		arcDial.bandWidth = trackW
		drawScale(p, t, cfg, arcDial, cx, cy, start, sweep, entry, fmtVal)
	}

	// 6. Optional needle if the caller explicitly enabled it.
	if showNeedleFor(cfg) {
		arcDial := g
		arcDial.tipR = trackR
		arcDial.readoutR = rad * 0.34
		if cfg.readout && arcDial.readoutR >= 12 {
			arcDial.rootR = arcDial.readoutR + max(2, rad*0.02)
			arcDial.baseR = arcDial.rootR + max(2, rad*0.04)
			arcDial.rootHalf = arcDial.baseHalf * 0.75
		}
		drawNeedle(p, t, cfg, arcDial, cx, cy, start+sweep*frac, tint)
	}

	// 7. Centered value readout and bottom status label.
	if cfg.readout {
		drawArcReadout(p, t, cfg, cx, cy, rad, reading, fmtVal)
	}

	// 8. Pointer feedback on the track, and the keyboard focus ring.
	drawDialPointer(p, t, cx, cy, trackR, trackW, start, sweep, tint, feedback)
	if focus > 0.01 {
		ring := ui.Rect{
			X: cx - rad - 1, Y: cy - rad - 1,
			W: 2 * (rad + 1), H: 2 * (rad + 1),
		}
		color := t.FocusLine
		if cfg.skin != chart.SkinSolid && cfg.skin != chart.SkinCustom {
			color = t.Ring.Alpha(0.55)
		}
		p.Border(ring, color.Alpha(focus), 2, rad+1)
	}
}

// drawArcDisc paints the circular glass body of an Arc gauge across Solid,
// Liquid, Lens, and custom skins, with an opaque fallback for Reduce
// Transparency.
func drawArcDisc(p *ui.Painter, t theme.Theme, flatCard sty.Color, cfg config,
	cx, cy, rad float32, dialBox ui.Rect, dialRadii [4]float32,
) {
	prefs := p.Preferences()
	p.Shadow(dialBox, rad, 0, max(4, rad*0.05), max(12, rad*0.18), -2, t.Shade.Alpha(0.30))

	if prefs.ReduceTransparency || prefs.HighContrast || (glassy(cfg) && !cfg.frameless && !cfg.glassDetails) {
		p.Fill(dialBox, flatCard, rad)
	} else {
		switch cfg.skin {
		case chart.SkinLens:
			liquid.Material{
				Style:      liquid.Regular,
				Refraction: clamp(rad*0.24, 14, 34),
				Bezel:      clamp(rad*0.18, 10, 24),
				Specular:   true,
			}.Enhanced().PaintMaterial(p, dialBox, dialRadii)
		case chart.SkinLiquid:
			face.Liquid{Style: glass.Clear, Tint: t.Card.Alpha(0.28)}.PaintMaterial(p, dialBox, dialRadii)
		case chart.SkinCustom:
			if cfg.custom != nil {
				cfg.custom.PaintMaterial(p, dialBox, dialRadii)
			} else {
				p.Fill(dialBox, t.Card, rad)
			}
		default:
			if t.ControlBlur > 0 {
				glass.Blur{Radius: t.ControlBlur}.PaintMaterial(p, dialBox, dialRadii)
			}
			p.Fill(dialBox, t.Card.Alpha(0.68), rad)
		}

		// Subtle smoked depth and upper-left glass reflection so the dial
		// stays legible over vivid or high-contrast backgrounds.
		clipDial(p, cx, cy, max(0, rad-max(t.Hairline, 0.5)), func() {
			centerTint := sty.RGBA(255, 255, 255, 0.08)
			edgeTint := sty.RGBA(18, 24, 34, 0.14)
			if t.Dark {
				centerTint = sty.RGBA(14, 22, 32, 0.24)
				edgeTint = sty.RGBA(8, 14, 22, 0.44)
			}
			p.FillRadialGradient(dialBox, ui.RadialGradient{
				Center: ui.Point{X: 0.5, Y: 0.44},
				Radius: rad * 1.05,
				Stops: []ui.GradientStop{
					{Color: centerTint, At: 0},
					{Color: edgeTint, At: 1},
				},
			}, 0)

			p.FillGradient(dialBox, ui.LinearGradient{
				Angle: 140,
				Stops: []ui.GradientStop{
					{Color: t.Rim.Alpha(0.18), At: 0},
					{Color: t.Rim.Alpha(0.06), At: 0.24},
					{Color: sty.Transparent, At: 0.48},
					{Color: sty.Transparent, At: 0.78},
					{Color: t.Rim.Alpha(0.08), At: 1},
				},
			}, 0)
		})
	}

	// Only the inner scale divider is needed when the material owns the rim.
	if cfg.skin == chart.SkinSolid {
		face.ControlEdge(p, dialBox, rad, t, t.Edge, t.Rim)
	} else if cfg.skin == chart.SkinCustom {
		rimW := clamp(rad*0.013, 1, 1.8)
		paintBand(p, dialBox, rad-rimW, rad, 0, 2*math.Pi, bandPaint{
			angle: 145, midAt: 0.35, extraAt: 0.62,
			start: sty.RGBA(230, 244, 255, 0.62), mid: sty.RGBA(220, 238, 255, 0.28),
			extra: t.Edge.Alpha(0.34), end: sty.RGBA(226, 242, 255, 0.36),
		})
	}
	innerBezelR := rad - clamp(rad*0.072, 4.5, 8.5)
	if innerBezelR > 8 {
		bezelLine := t.Edge.Alpha(0.32)
		if t.Dark {
			bezelLine = sty.RGBA(210, 232, 250, 0.24)
		}
		lineW := max(0.65, t.Hairline)
		r := innerBezelR + lineW*0.5
		p.Border(ui.Rect{X: cx - r, Y: cy - r, W: 2 * r, H: 2 * r}, bezelLine, lineW, r)
	}
}

// drawBezelTicks paints a precision 120-tick watch-bezel ring framed between
// the outer rim and the inner bezel ring, with subtly accentuated major ticks.
func drawBezelTicks(p *ui.Painter, t theme.Theme, cx, cy, rad float32) {
	if rad < 28 {
		return
	}
	const count = 120
	outer := rad - max(1.6, rad*0.016)
	innerMinor := rad - clamp(rad*0.062, 3.8, 7.2)
	innerMajor := rad - clamp(rad*0.068, 4.2, 7.8)
	var minorTicks, majorTicks ui.Path
	for i := 0; i < count; i++ {
		a := float32(i) * (2 * float32(math.Pi) / count)
		if i%10 == 0 {
			appendRadialLine(&majorTicks, cx, cy, innerMajor, outer, a)
		} else {
			appendRadialLine(&minorTicks, cx, cy, innerMinor, outer, a)
		}
	}
	minorAlpha := float32(0.24)
	majorAlpha := float32(0.42)
	tickCol := t.Foreground
	if t.Dark {
		tickCol = sty.RGB(224, 238, 252)
		minorAlpha = 0.32
		majorAlpha = 0.56
	}
	p.StrokePath(minorTicks.Cap(ui.ButtCap), max(0.65, t.Hairline*1.25), tickCol.Alpha(minorAlpha))
	p.StrokePath(majorTicks.Cap(ui.ButtCap), max(0.85, t.Hairline*1.6), tickCol.Alpha(majorAlpha))
}

// drawArcZones paints rounded zone arcs inside the Arc groove when zones or a
// redline are configured.
func drawArcZones(p *ui.Painter, t theme.Theme, cfg config,
	cx, cy, trackR, arcW, start, sweep, entry float32,
) {
	span := cfg.hi - cfg.lo
	if span <= 0 {
		return
	}
	palette := chart.DefaultPalette(t.Dark)
	total := len(cfg.zones)
	if cfg.redline != nil {
		total++
	}
	for i := 0; i < total; i++ {
		z := Zone{}
		if i < len(cfg.zones) {
			z = cfg.zones[i]
		} else if cfg.redline != nil {
			z = Zone{From: *cfg.redline, To: cfg.hi, Color: t.Destructive}
		}
		a, b := z.From, z.To
		if math.IsNaN(a) || math.IsNaN(b) || math.IsInf(a, 0) || math.IsInf(b, 0) {
			continue
		}
		if b < a {
			a, b = b, a
		}
		a = max(a, cfg.lo)
		b = min(b, cfg.hi)
		if b <= a {
			continue
		}
		a0 := start + sweep*float32((a-cfg.lo)/span)
		a1 := min(start+sweep*float32((b-cfg.lo)/span), start+sweep*entry)
		if a1 <= a0 {
			continue
		}
		color := z.Color
		if color.A == 0 {
			color = palette[i%len(palette)]
		}
		p.StrokePath(arcPath(cx, cy, trackR, a0, a1).Cap(ui.RoundCap), arcW, color.Alpha(0.75))
	}
}

// drawArcProgress paints the rounded progress arc inside the groove using
// internal/light when a light effect or glow is active, or a clean flat arc
// when glow is explicitly disabled.
func drawArcProgress(p *ui.Painter, r ui.Rect, cx, cy, rad, trackR, arcW, start, end float32,
	tint sty.Color, cfg config, lightPtr light.PointerState, tipFlare, dark bool,
) {
	mode := effectiveLightMode(cfg)
	if mode != light.None {
		spread := cfg.lightSpread
		if spread <= 0 {
			spread = clamp(rad*0.34, 16, 48)
		}
		clipR := max(8, rad-clamp(rad*0.072, 4.5, 8.5))
		clipDial(p, cx, cy, clipR, func() {
			light.DrawArcPointer(p, cx, cy, trackR, start, end, r.X+lightPtr.X, r.Y+lightPtr.Y, light.Spec{
				Mode:            mode,
				Color:           tint,
				Secondary:       cfg.lightSecondary,
				Width:           arcW,
				Intensity:       cfg.lightIntensity,
				Angle:           cfg.lightAngle,
				BloomWidthScale: cfg.lightBloomWidth,
				IncidenceAngle:  cfg.lightIncidence,
				Dark:            dark,
				Animated:        cfg.animated,
				Pointer:         lightPtr,
				TipFlare:        tipFlare || mode == light.Sweep || mode == light.Iridescent,
				Spread:          spread,
			})
		})
		return
	}

	// Plain non-glowing progress arc when Glow(false) and LightNone.
	fullArc := arcPath(cx, cy, trackR, start, end).Cap(ui.RoundCap)
	p.StrokePath(fullArc, arcW, tint)
	span := end - start
	leadStart := start + span*0.25
	if end > leadStart+1e-4 {
		core := theme.Mix(tint, sty.RGB(255, 255, 255), 48)
		p.StrokePath(arcPath(cx, cy, trackR, leadStart, end).Cap(ui.RoundCap),
			max(1.2, arcW*0.36), core.Alpha(0.72))
	}
}

// drawArcReadout sets the centered numeric value inside a subtle frosted glass
// circular medallion and the lower status label (e.g. "Low", "Mid", "Critical")
// in the opening of an Arc gauge.
func drawArcReadout(p *ui.Painter, t theme.Theme, cfg config,
	cx, cy, rad float32, reading float64, fmtVal func(float64) string,
) {
	box := ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}
	secondary := theme.Mix(t.Foreground, t.MutedText, 35)
	medCY := cy - rad*0.02

	p.Clip(box, rad-2, func() {
		// Subtle circular frosted glass medallion framing the central readout.
		if rad >= 34 {
			medR := clamp(rad*0.225, 15, 34)
			medBox := ui.Rect{X: cx - medR, Y: medCY - medR, W: 2 * medR, H: 2 * medR}
			var medFill, medRim sty.Color
			switch {
			case p.Preferences().ReduceTransparency || p.Preferences().HighContrast:
				medFill = theme.Mix(t.Muted, t.Background, 55)
				medRim = t.Edge.Alpha(0.45)
			case t.Dark:
				medFill = sty.RGBA(215, 232, 250, 0.11)
				medRim = sty.RGBA(225, 240, 255, 0.22)
			default:
				medFill = sty.RGBA(20, 32, 48, 0.065)
				medRim = t.Edge.Alpha(0.28)
			}
			p.Fill(medBox, medFill, medR)
			if cfg.skin == chart.SkinSolid {
				face.ControlEdge(p, medBox, medR, t, t.Edge, t.ControlRim)
			} else {
				p.Border(medBox, medRim, max(0.7, t.Hairline), medR)
			}
		}

		// Centered value (with optional small caption above it).
		valSpan := ui.Span{Text: fmtVal(reading), Style: sty.Of(sty.FontSize(clamp(rad*0.215, 12.5, 32)), sty.FontWeight(500), sty.TextColor(t.Foreground), sty.FontFeatures("tnum"))}
		vw, vh := chart.Measure(p, 0, valSpan)
		maxValW := rad * 0.85
		if vw > maxValW && vw > 0 {
			resizeLabel(&valSpan, maxValW/vw)
			vw, vh = chart.Measure(p, 0, valSpan)
		}

		valY := medCY - vh/2
		if capText := ui.Untrack(cfg.getCaption); capText != "" && rad >= 38 {
			capSpan := ui.Span{Text: strings.ToUpper(capText), Style: sty.Of(sty.FontSize(clamp(rad*0.095, 8.5, 11.5)), sty.FontWeight(600), sty.TextColor(secondary), sty.LetterSpacing(1))}
			cw, ch := chart.Measure(p, 0, capSpan)
			if cw > rad*0.95 && cw > 0 {
				s := (rad * 0.95) / cw
				resizeLabel(&capSpan, s)
				cw, ch = chart.Measure(p, 0, capSpan)
			}
			gap := max(2, rad*0.03)
			totalH := ch + gap + vh
			topY := medCY - totalH/2
			p.RichText(cx-cw/2, topY, 0, capSpan)
			valY = topY + ch + gap
		}
		p.RichText(cx-vw/2, valY, 0, valSpan)

		// Bottom status label in the lower opening of the arc.
		bottomText := ui.Untrack(cfg.getLabel)
		if bottomText == "" {
			bottomText = ui.Untrack(cfg.getUnit)
		}
		if bottomText != "" && rad >= 30 {
			lblSpan := ui.Span{Text: bottomText, Style: sty.Of(sty.FontSize(clamp(rad*0.16, 10.5, 21)), sty.FontWeight(400), sty.TextColor(secondary))}
			lw, lh := chart.Measure(p, 0, lblSpan)
			maxLblW := rad * 1.10
			if lw > maxLblW && lw > 0 {
				resizeLabel(&lblSpan, maxLblW/lw)
				lw, lh = chart.Measure(p, 0, lblSpan)
			}
			lblY := cy + rad*0.48 - lh/2
			p.RichText(cx-lw/2, lblY, 0, lblSpan)
		}
	})
}

// drawZones paints the zone bands, cut to the arc the entry has reached.
func drawZones(p *ui.Painter, t theme.Theme, cfg config, g dial,
	cx, cy, start, sweep, entry, zoneAlpha float32,
) {
	span := cfg.hi - cfg.lo
	if span <= 0 {
		return
	}
	palette := chart.DefaultPalette(t.Dark)
	total := len(cfg.zones)
	if cfg.redline != nil {
		total++
	}
	for i := 0; i < total; i++ {
		z := Zone{}
		if i < len(cfg.zones) {
			z = cfg.zones[i]
		} else if cfg.redline != nil {
			z = Zone{From: *cfg.redline, To: cfg.hi, Color: t.Destructive}
		}
		a, b := z.From, z.To
		if math.IsNaN(a) || math.IsNaN(b) || math.IsInf(a, 0) || math.IsInf(b, 0) {
			continue
		}
		if b < a {
			a, b = b, a
		}
		a = max(a, cfg.lo)
		b = min(b, cfg.hi)
		if b <= a {
			continue
		}
		a0 := start + sweep*float32((a-cfg.lo)/span)
		a1 := start + sweep*float32((b-cfg.lo)/span)
		a1 = min(a1, start+sweep*entry)
		if a1 <= a0 {
			continue
		}
		color := z.Color
		if color.A == 0 {
			color = palette[i%len(palette)]
		}
		box := ui.Rect{X: cx - g.radius, Y: cy - g.radius, W: 2 * g.radius, H: 2 * g.radius}
		if glassy(cfg) && cfg.glassDetails {
			// The zone is a pane of tinted glass lying on the band's glass,
			// so that the page bends through its color as well.
			path := annulusPath(cx, cy, g.bandInner, g.bandOuter, a0, a1)
			radii := [4]float32{g.radius, g.radius, g.radius, g.radius}
			tint := color.Alpha(zoneAlpha * float32(color.A) / 255)
			paintGlass(p, path, box, radii, inkGlass(cfg, g, tint))
		} else {
			light := theme.Mix(color, sty.RGB(255, 255, 255), 84)
			dark := theme.Mix(color, sty.RGB(0, 0, 0), 86)
			alpha := zoneAlpha * float32(color.A) / 255
			paintBand(p, box, g.bandInner, g.bandOuter, a0, a1, bandPaint{
				angle: 180, midAt: 0.5,
				start: light.Alpha(alpha), mid: color.Alpha(alpha), end: dark.Alpha(alpha),
			})
		}
		// A cut of the page between two zones, so they read as separate
		// bands rather than one painted arc.
		var dividers ui.Path
		appendRadialLine(&dividers, cx, cy, g.bandInner, g.bandOuter, a0)
		appendRadialLine(&dividers, cx, cy, g.bandInner, g.bandOuter, a1)
		p.StrokePath(dividers.Cap(ui.ButtCap), max(1, t.Hairline*2), t.Background.Alpha(0.55))
	}
}

// drawCover lays the dial's glass cover over the band and the colored fills,
// so that they are read through it as a car's instrument is read through its
// lens. A framed glass gauge normally shares the card's backdrop.
func drawCover(p *ui.Painter, t theme.Theme, cfg config, g dial, cx, cy float32,
	dialBox ui.Rect, dialRadii [4]float32,
) {
	// A flat, opaque cover would paint over the zones and progress arc.
	if prefs := p.Preferences(); prefs.ReduceTransparency || prefs.HighContrast {
		p.Border(dialBox, t.Edge, max(t.Hairline, 1/p.Scale()), g.radius)
		return
	}
	if cfg.skin == chart.SkinSolid {
		// The clear cover sits above the scale. Leave the track lights visible.
		face.Control(p, dialBox, g.radius, t.Hairline, t.Control.Alpha(0.08), t.Edge,
			[]face.Line{{Y: t.Hairline, C: t.Rim}}, t)
		return
	}
	if glassy(cfg) {
		if !cfg.frameless && !cfg.glassDetails {
			// The card already supplies the glass. Do not cover the scale
			// with an opaque fallback when transparency is disabled.
			p.Border(dialBox, t.Edge, max(t.Hairline, 1/p.Scale()), g.radius)
			return
		}
		var cover ui.Material = face.Liquid{Style: glass.Clear}
		if cfg.skin == chart.SkinLens {
			cover = liquid.Material{
				Style: liquid.Clear, Circular: true, Refraction: 30, Bezel: 20, Specular: true,
			}
		}
		cover.PaintMaterial(p, dialBox, dialRadii)
		return
	} else {
		// Keep the scale visible when the material cannot sample the backdrop.
		h := t.Hairline
		r := g.radius - h
		box := ui.Rect{X: cx - r, Y: cy - r, W: 2 * r, H: 2 * r}
		p.Fill(box, t.Control.Alpha(0.08), r)
		p.Clip(box, r, func() {
			p.Fill(ui.Rect{X: box.X, Y: box.Y, W: box.W, H: h}, t.Rim.Alpha(0.45), 0)
			p.Fill(ui.Rect{X: box.X, Y: box.Y + box.H - h, W: box.W, H: h}, t.Shade.Alpha(0.10), 0)
		})
		p.Border(dialBox, t.Edge.Alpha(0.35), h, g.radius)
	}

	// A reflection across the cover, from the upper left: what tells a
	// circle of clear glass from a hole in the dial.
	clipDial(p, cx, cy, max(0, g.radius-max(t.Hairline, 0.5)), func() {
		p.FillGradient(dialBox, ui.LinearGradient{
			Angle: 135,
			Stops: []ui.GradientStop{
				{Color: t.Rim.Alpha(0.10), At: 0},
				{Color: t.Rim.Alpha(0.16), At: 0.12},
				{Color: sty.Transparent, At: 0.34},
				{Color: sty.Transparent, At: 0.72},
				{Color: t.Rim.Alpha(0.04), At: 1},
			},
		}, 0)
	})

	half := max(1, g.radius*0.012) * 0.5
	paintBand(p, dialBox, g.radius-1-half, g.radius-1+half, 0, 2*math.Pi, bandPaint{
		angle: 150, midAt: 0.28, extraAt: 0.58,
		start: sty.RGBA(222, 240, 255, 0.48), mid: sty.RGBA(222, 240, 255, 0.27),
		extra: t.Edge.Alpha(0.22), end: sty.RGBA(222, 240, 255, 0.19),
	})
}

func clipDial(p *ui.Painter, cx, cy, radius float32, draw func()) {
	p.Clip(ui.Rect{X: cx - radius, Y: cy - radius, W: 2 * radius, H: 2 * radius}, radius, draw)
}

// drawScale paints the numbered and unnumbered ticks and their labels.
func drawScale(p *ui.Painter, t theme.Theme, cfg config, g dial,
	cx, cy, start, sweep, entry float32, fmtVal func(float64) string,
) {
	if cfg.major < 2 || g.bandInner < 12 {
		return
	}
	majorColor := t.Foreground.Alpha(0.84 * entry)
	minorColor := t.Foreground.Alpha(0.38 * entry)
	majorW := max(1.4, g.radius*0.013)
	minorW := max(0.8, g.radius*0.008)
	outer := g.bandInner - max(2, g.radius*0.012)
	majorInner := g.bandInner - max(9, g.radius*0.06)
	minorInner := g.bandInner - max(6, g.radius*0.038)
	var major, minor ui.Path
	for i := 0; i < cfg.major; i++ {
		f := float32(i) / float32(cfg.major-1)
		appendRadialLine(&major, cx, cy, majorInner, outer, start+sweep*f)
	}
	p.StrokePath(major.Cap(ui.ButtCap), majorW, majorColor)

	for i := 0; i < cfg.major-1; i++ {
		for j := 1; j < cfg.minor+1; j++ {
			f := (float32(i) + float32(j)/float32(cfg.minor+1)) / float32(cfg.major-1)
			appendRadialLine(&minor, cx, cy, minorInner, outer, start+sweep*f)
		}
	}
	if cfg.minor > 0 {
		p.StrokePath(minor.Cap(ui.ButtCap), minorW, minorColor)
	}
	if cfg.tickLabels {
		drawScaleLabels(p, t, cfg, g, cx, cy, start, sweep, entry, fmtVal)
	}
}

func drawScaleLabels(p *ui.Painter, t theme.Theme, cfg config, g dial,
	cx, cy, start, sweep, entry float32, fmtVal func(float64) string,
) {
	size := clamp(g.radius*0.09, 9, 12.5)
	if cfg.major > 8 {
		size = min(size, 11)
	}
	label := ui.Span{Text: "", Style: sty.Of(sty.FontSize(size), sty.FontWeight(600), sty.FontFeatures("tnum"), sty.TextColor(theme.Mix(t.Foreground, t.MutedText, 30).Alpha(entry)))}
	placed := make([]ui.Rect, 0, cfg.major)
	place := func(i int) {
		f := float64(i) / float64(cfg.major-1)
		label.Text = fmtVal(cfg.lo + (cfg.hi-cfg.lo)*f)
		w, h := chart.Measure(p, 0, label)
		if w <= 0 || w > g.cx*2-4 || h > g.cy*2-4 {
			return
		}
		lx, ly := pointOn(cx, cy, g.labelR, start+sweep*float32(f))
		x := clamp(lx-w/2, cx-g.cx+2, cx+g.cx-w-2)
		y := clamp(ly-h/2, cy-g.cy+2, cy+g.cy-h-2)
		for _, r := range placed {
			if x < r.X+r.W+2 && x+w+2 > r.X && y < r.Y+r.H+1 && y+h+1 > r.Y {
				return
			}
		}
		placed = append(placed, ui.Rect{X: x, Y: y, W: w, H: h})
		p.RichText(x, y, 0, label)
	}
	// Reserve room for the bounds first, then label the ticks that fit
	// between them without crowding a short sweep or a compact dial.
	place(0)
	place(cfg.major - 1)
	for i := 1; i < cfg.major-1; i++ {
		place(i)
	}
}

// drawNeedle paints the tapered blade and its shadow.
func drawNeedle(p *ui.Painter, t theme.Theme, cfg config, g dial,
	cx, cy, angle float32, tint sty.Color,
) {
	if g.tipR <= g.baseR+2 {
		return
	}
	path := needlePath(cx, cy, g, angle, 0, 0)
	p.FillPath(needlePath(cx, cy, g, angle, 1, 2), t.Shade.Alpha(0.28))

	if glassy(cfg) && cfg.glassDetails {
		box := ui.Rect{X: cx - g.radius, Y: cy - g.radius, W: 2 * g.radius, H: 2 * g.radius}
		radii := [4]float32{g.radius, g.radius, g.radius, g.radius}
		paintGlass(p, path, box, radii, needleGlass(cfg, tint))
		p.FillPath(path, tint.Alpha(0.38))
	} else {
		deg := float64(angle) * 180 / math.Pi
		light := theme.Mix(tint, sty.RGB(255, 255, 255), 72)
		dark := theme.Mix(tint, sty.RGB(0, 0, 0), 80)
		p.FillPathGradient(path, ui.LinearGradient{
			Angle: float32(deg) + 180,
			Stops: []ui.GradientStop{
				{Color: light, At: 0},
				{Color: tint, At: 0.45},
				{Color: dark, At: 1},
			},
		})
	}
	p.StrokePath(path, max(0.75, t.Hairline*1.6), theme.Mix(tint, t.Foreground, 75).Alpha(0.58))
}

// needlePath builds a slender blade from its root to the scale. dx and dy
// shift it for the shadow.
func needlePath(cx, cy float32, g dial, angle, dx, dy float32) *ui.Path {
	tipX, tipY := pointOn(cx+dx, cy+dy, g.tipR, angle)
	baseX, baseY := pointOn(cx+dx, cy+dy, g.baseR, angle)
	rootX, rootY := pointOn(cx+dx, cy+dy, g.rootR, angle)
	perp := angle + float32(math.Pi/2)
	px, py := float32(math.Cos(float64(perp))), float32(math.Sin(float64(perp)))

	brX, brY := baseX+px*g.baseHalf, baseY+py*g.baseHalf
	blX, blY := baseX-px*g.baseHalf, baseY-py*g.baseHalf
	trX, trY := rootX+px*g.rootHalf, rootY+py*g.rootHalf
	tlX, tlY := rootX-px*g.rootHalf, rootY-py*g.rootHalf
	// The blade's sides bend toward its spine, so that it tapers rather
	// than reading as a triangle.
	midR := g.baseR + (g.tipR-g.baseR)*0.55
	midX, midY := pointOn(cx+dx, cy+dy, midR, angle)
	c1X, c1Y := midX+px*g.baseHalf*0.45, midY+py*g.baseHalf*0.45
	c2X, c2Y := midX-px*g.baseHalf*0.45, midY-py*g.baseHalf*0.45

	var path ui.Path
	path.MoveTo(tipX, tipY)
	path.QuadTo(c1X, c1Y, brX, brY)
	path.LineTo(trX, trY)
	path.LineTo(tlX, tlY)
	path.LineTo(blX, blY)
	path.QuadTo(c2X, c2Y, tipX, tipY)
	path.Close()
	return &path
}

// drawHub paints the cap the needle turns on: a small pane of glass, its
// center in the needle's tint.
func drawHub(p *ui.Painter, t theme.Theme, cfg config, g dial, cx, cy float32, tint sty.Color) {
	box := ui.Rect{
		X: cx - g.hubR, Y: cy - g.hubR,
		W: 2 * g.hubR, H: 2 * g.hubR,
	}
	radii := [4]float32{g.hubR, g.hubR, g.hubR, g.hubR}
	p.Shadow(box, g.hubR, 0, 2, 6, -1, t.Shade.Alpha(0.35))
	if glassy(cfg) && !cfg.glassDetails {
		fill := t.Popover
		fill.A = 255
		p.Fill(box, fill, g.hubR)
		dot := max(2.4, g.hubR*.3)
		p.Fill(ui.Rect{X: cx - dot, Y: cy - dot, W: dot * 2, H: dot * 2}, tint, dot)
		return
	}
	switch cfg.skin {
	case chart.SkinLiquid:
		face.Liquid{}.PaintMaterial(p, box, radii)
	case chart.SkinLens:
		liquid.Material{
			Style: liquid.Clear, Refraction: g.hubR * 0.6,
			Bezel: g.hubR * 0.55, Specular: true,
		}.PaintMaterial(p, box, radii)
	case chart.SkinSolid:
		face.Control(p, box, g.hubR, t.Hairline, t.Popover.Alpha(0.97), t.Edge,
			[]face.Line{{Y: t.Hairline, C: t.ControlRim}}, t)
	default:
		face.Control(p, box, g.hubR, t.Hairline, t.Popover.Alpha(0.97), t.Edge, []face.Line{
			{Y: t.Hairline, C: t.Rim.Alpha(0.75)},
			{Y: -t.Hairline, C: t.Shade.Alpha(0.18)},
		}, t)
	}
	dot := max(2.4, g.hubR*0.3)
	p.Fill(ui.Rect{X: cx - dot, Y: cy - dot, W: 2 * dot, H: 2 * dot}, tint.Alpha(0.92), dot)
	p.Border(ui.Rect{X: cx - dot, Y: cy - dot, W: 2 * dot, H: 2 * dot}, t.Rim.Alpha(0.4), max(0.7, t.Hairline*1.4), dot)

	// A glint on the hub's upper left, as a machined cap has.
	glint := max(0.8, g.hubR*0.14)
	p.Fill(ui.Rect{
		X: cx - g.hubR*0.42 - glint, Y: cy - g.hubR*0.42 - glint,
		W: 2 * glint, H: 2 * glint,
	}, t.Rim.Alpha(0.55), glint)
}

// drawReadout sets the value in a frosted inset. The caption and unit are
// secondary so the value stays legible in compact dials and at any sweep.
func drawReadout(p *ui.Painter, t theme.Theme, cfg config, radius, cx, cy float32,
	reading float64, tint sty.Color, fmtVal func(float64) string,
) {
	box := ui.Rect{X: cx - radius, Y: cy - radius, W: 2 * radius, H: 2 * radius}
	radii := [4]float32{radius, radius, radius, radius}
	base := theme.Mix(t.Popover, tint, 92)
	prefs := p.Preferences()
	p.Shadow(box, radius, 0, 3, min(14, radius*0.22), 0, t.Shade.Alpha(0.30))
	if prefs.ReduceTransparency || prefs.HighContrast {
		base.A = 255
		p.Fill(box, base, radius)
	} else {
		if glassy(cfg) && cfg.glassDetails {
			glass.Blur{Radius: min(10, radius*0.16)}.PaintMaterial(p, box, radii)
		}
		light := theme.Mix(sty.RGB(245, 250, 255), tint, 80)
		p.FillGradient(box, ui.LinearGradient{
			Angle: 155,
			From:  theme.Mix(base, light, 78).Alpha(0.86),
			To:    base.Alpha(0.94),
		}, radius)
	}

	if cfg.skin == chart.SkinSolid {
		face.ControlEdge(p, box, radius, t, t.Edge, t.ControlRim)
	} else {
		p.Border(box, t.Edge.Alpha(0.42), max(0.8, t.Hairline), radius)
		if cfg.skin == chart.SkinCustom {
			half := max(0.9, radius*0.022) * 0.5
			paintBand(p, box, radius-1-half, radius-1+half, 0, 2*math.Pi, bandPaint{
				angle: 155, midAt: 0.48,
				start: sty.RGBA(235, 246, 255, 0.62), mid: sty.RGBA(235, 246, 255, 0.24),
				end: sty.RGBA(235, 246, 255, 0.09),
			})
		}

	}
	secondary := theme.Mix(t.Foreground, t.MutedText, 25)
	var lines []ui.Span
	if capText := ui.Untrack(cfg.getCaption); capText != "" && radius >= 22 {
		lines = append(lines, ui.Span{Text: strings.ToUpper(capText), Style: sty.Of(sty.FontSize(clamp(radius*0.16, 8.5, 11)), sty.FontWeight(600), sty.TextColor(secondary), sty.LetterSpacing(1))})
	}
	lines = append(lines, ui.Span{Text: fmtVal(reading), Style: sty.Of(sty.FontSize(clamp(radius*0.74, 10, 48)), sty.FontWeight(700), sty.TextColor(t.Foreground), sty.FontFeatures("tnum"))})
	if unitText := ui.Untrack(cfg.getUnit); unitText != "" && radius >= 16 {
		lines = append(lines, ui.Span{Text: unitText, Style: sty.Of(sty.FontSize(clamp(radius*0.20, 8, 14)), sty.FontWeight(500), sty.TextColor(secondary))})
	}

	gap := min(3, radius*0.045)
	widths, heights := [3]float32{}, [3]float32{}
	height := gap * float32(len(lines)-1)
	for i, line := range lines {
		available := radius * 1.38
		if sty.Resolve(line.Style).FontWeight() == 700 {
			available = radius * 1.73
		}
		w, h := chart.Measure(p, 0, line)
		if w > available {
			scale := available / w
			resizeLabel(&line, scale)
			lines[i] = line
			w, h = chart.Measure(p, 0, line)
		}
		widths[i], heights[i] = w, h
		height += h
	}

	// Extremely long formatted values can still exceed the circle, for example
	// when the formatter explicitly inserts a newline.
	p.Clip(box, radius-1, func() {
		y := cy - height/2
		for i, line := range lines {
			p.RichText(cx-widths[i]/2, y, 0, line)
			y += heights[i] + gap
		}
	})
}

// fractionAtValue maps a value in [lo, hi] to a place along the sweep.
func fractionAtValue(v, lo, hi float64) float32 {
	if hi <= lo {
		return 0
	}
	return clamp(float32((v-lo)/(hi-lo)), 0, 1)
}

// fractionAt maps the pointer's place in the dial to a place along the sweep,
// or reports that it lies in the opening below the scale.
func fractionAt(g dial, cfg config, px, py float32) (float32, bool) {
	dx, dy := px-g.cx, py-g.cy
	dist := float32(math.Hypot(float64(dx), float64(dy)))
	if dist < max(10, g.radius*0.18) || dist > g.radius+max(2, g.radius*0.04) {
		return 0, false
	}
	twoPi := 2 * math.Pi
	start := math.Mod(float64(cfg.start)*math.Pi/180, twoPi)
	if start < 0 {
		start += twoPi
	}
	sweep := float64(cfg.sweep) * math.Pi / 180
	ang := math.Atan2(float64(dy), float64(dx))
	for ang < start {
		ang += twoPi
	}
	for ang >= start+twoPi {
		ang -= twoPi
	}
	rel := ang - start
	if rel > sweep {
		return 0, false // the opening below the scale
	}
	return clamp(float32(rel/sweep), 0, 1), true
}

// clampValue keeps v in [lo, hi], reading a NaN as the lower bound.
func clampValue(v, lo, hi float64) float64 {
	if math.IsNaN(v) {
		return lo
	}
	return max(lo, min(hi, v))
}

func clamp(v, lo, hi float32) float32 {
	return max(lo, min(hi, v))
}

// pointOn returns the point r DIPs from cx, cy at angle a, in radians.
func pointOn(cx, cy, r, a float32) (float32, float32) {
	return cx + r*float32(math.Cos(float64(a))), cy + r*float32(math.Sin(float64(a)))
}

func appendRadialLine(path *ui.Path, cx, cy, inner, outer, angle float32) {
	x0, y0 := pointOn(cx, cy, inner, angle)
	x1, y1 := pointOn(cx, cy, outer, angle)
	path.MoveTo(x0, y0).LineTo(x1, y1)
}

// arcPath returns the open arc of radius r from a0 to a1, for a stroke.
func arcPath(cx, cy, r, a0, a1 float32) *ui.Path {
	var path ui.Path
	if a1 <= a0 || r <= 0 {
		return &path
	}
	x, y := pointOn(cx, cy, r, a0)
	path.MoveTo(x, y)
	appendArc(&path, cx, cy, r, a0, a1)
	path.Cap(ui.ButtCap)
	return &path
}

// annulusPath returns the band between inner and outer from a0 to a1.
func annulusPath(cx, cy, inner, outer, a0, a1 float32) *ui.Path {
	if a1 <= a0 || outer <= 0 || outer <= inner {
		return nil
	}
	var path ui.Path
	x, y := pointOn(cx, cy, outer, a0)
	path.MoveTo(x, y)
	appendArc(&path, cx, cy, outer, a0, a1)
	if inner > 0.5 {
		x, y = pointOn(cx, cy, inner, a1)
		path.LineTo(x, y)
		appendArc(&path, cx, cy, inner, a1, a0)
	} else {
		path.LineTo(cx, cy)
	}
	path.Close()
	return &path
}

// appendArc draws a circular arc as cubic Bézier segments of at most 45
// degrees, so that the band's edges stay smooth at every radius.
func appendArc(p *ui.Path, cx, cy, r, a0, a1 float32) {
	delta := float64(a1 - a0)
	if math.Abs(delta) < 1e-6 {
		return
	}
	steps := max(1, int(math.Ceil(math.Abs(delta)/(math.Pi/4))))
	step := delta / float64(steps)
	cur := float64(a0)
	for i := 0; i < steps; i++ {
		next := cur + step
		alpha := (4.0 / 3.0) * math.Tan(step/4.0)
		cos0, sin0 := math.Cos(cur), math.Sin(cur)
		cos1, sin1 := math.Cos(next), math.Sin(next)
		fr := float64(r)
		c1x := float64(cx) + fr*(cos0-alpha*sin0)
		c1y := float64(cy) + fr*(sin0+alpha*cos0)
		c2x := float64(cx) + fr*(cos1+alpha*sin1)
		c2y := float64(cy) + fr*(sin1-alpha*cos1)
		x1 := float64(cx) + fr*cos1
		y1 := float64(cy) + fr*sin1
		p.CubeTo(float32(c1x), float32(c1y), float32(c2x), float32(c2y), float32(x1), float32(y1))
		cur = next
	}
}

// resizeLabel keeps the letter spacing proportional when a readout has
// to fit inside the glass disc.
func resizeLabel(span *ui.Span, scale float32) {
	style := sty.Resolve(span.Style)
	span.Style = sty.Of(span.Style, sty.FontSize(style.FontSize()*scale), sty.LetterSpacing(style.LetterSpacing()*scale))
}
