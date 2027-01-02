// Package sfsymbol renders Apple's SF Symbols natively on iOS and macOS inside
// goglass's reactive UI tree, with automatic theme coloring, HiDPI caching,
// accessibility metadata, and cross-platform SVG fallback.
//
//	sfsymbol.New("gearshape.fill", sfsymbol.MD)
//	sfsymbol.New(iconName, sfsymbol.LG, sfsymbol.Weight(sfsymbol.Semibold), sfsymbol.Fallback(iconSettings))
//	sfsymbol.New("cloud.sun.rain.fill", sfsymbol.XL, sfsymbol.Mode(sfsymbol.Multicolor))
package sfsymbol

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/theme"
)

// SFSymbol is a noninteractive SF Symbol element that embeds ui.Element so
// callers can chain standard mygo layout modifiers such as Style.
type SFSymbol struct{ ui.Element }

// Size selects a preset symbol box size in DIPs.
type Size int

const (
	SM Size = iota // 14 DIPs
	MD             // 18 DIPs (default)
	LG             // 24 DIPs
	XL             // 32 DIPs
)

// Sizes lists all preset symbol sizes.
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
		return 14
	case LG:
		return 24
	case XL:
		return 32
	default:
		return 18
	}
}

func (s Size) apply(cfg *config) {
	cfg.size = s
	cfg.pointSize = nil
}

// SymbolWeight matches Apple's UIImageSymbolWeight / NSFontWeight tiers.
type SymbolWeight uint8

const (
	WeightRegular SymbolWeight = iota
	WeightUltralight
	WeightThin
	WeightLight
	WeightMedium
	WeightSemibold
	WeightBold
	WeightHeavy
	WeightBlack
)

// SymbolScale matches Apple's UIImageSymbolScale / NSImageSymbolScale tiers.
type SymbolScale uint8

const (
	ScaleMedium SymbolScale = iota
	ScaleSmall
	ScaleLarge
)

// RenderingMode selects how Apple renders multi-layer SF Symbols.
type RenderingMode uint8

const (
	// Monochrome renders a white alpha template tinted via GPU to match the
	// resolved foreground color. Theme and color changes hit the cache with
	// zero re-rasterization.
	Monochrome RenderingMode = iota
	// Hierarchical applies Apple's hierarchical opacity layers derived from
	// the primary color.
	Hierarchical
	// Palette applies up to three explicit colors to symbol layers.
	Palette
	// Multicolor uses Apple's intrinsic multicolor palette for the symbol.
	Multicolor
)

// ColorValue is what Color takes: a static style.Color, a getter function, or
// a reactive Signal, Memo, or Async of style.Color.
type ColorValue interface {
	sty.Color | func() sty.Color | *ui.Signal[sty.Color] | *ui.Memo[sty.Color] | *ui.Async[sty.Color]
}

// Option configures an SFSymbol before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Feedback connects the symbol's decorative animation to a goglass
// feedback.Source. When the resolved policy sets accent gain to zero,
// decorative symbol effects settle cleanly without affecting layout.
func Feedback(src feedback.Source) Option {
	return optionFunc(func(c *config) { c.feedbackSource = src })
}

type config struct {
	feedbackSource feedback.Source
	size       Size
	pointSize  func() float32
	weight     SymbolWeight
	scale      SymbolScale
	mode       RenderingMode
	color      func() sty.Color
	palette    []sty.Color
	fallback   *ui.SVG
	label      func() string
	hasLabel   bool
	decorative bool

	varValue   func() float32
	effect     Effect
	active     func() bool
	trigger    func() int
	replace    bool
}

// PointSize overrides the preset Size with an explicit DIP dimension.
// Nonpositive or nonfinite values fall back to the preset Size.
func PointSize[V values.Float32Value](v V) Option {
	read := values.Float32(v)
	return optionFunc(func(c *config) { c.pointSize = read })
}

// Weight sets the SF Symbol stroke weight (default WeightRegular).
func Weight(w SymbolWeight) Option {
	return optionFunc(func(c *config) { c.weight = w })
}

// Scale sets the SF Symbol scale relative to its point size (default ScaleMedium).
func Scale(s SymbolScale) Option {
	return optionFunc(func(c *config) { c.scale = s })
}

// Mode sets the SF Symbol rendering mode (default Monochrome).
func Mode(m RenderingMode) Option {
	return optionFunc(func(c *config) { c.mode = m })
}

// Color overrides the default theme foreground color used for Monochrome tint,
// Hierarchical base color, and Fallback SVG tint.
func Color[V ColorValue](v V) Option {
	read := readColorValue(v)
	return optionFunc(func(c *config) { c.color = read })
}

// PaletteColors configures 1 to 3 colors for Palette rendering mode and sets
// the rendering mode to Palette.
func PaletteColors(colors ...sty.Color) Option {
	copied := append([]sty.Color(nil), colors...)
	if len(copied) > 3 {
		copied = copied[:3]
	}
	return optionFunc(func(c *config) {
		c.mode = Palette
		c.palette = copied
	})
}

// Fallback supplies an explicit per-instance SVG icon used when SF Symbols
// are unavailable (non-Apple platforms, CGO disabled, or unknown symbol name).
// Common SF Symbols already resolve automatically via the built-in cross-platform
// fallback table and RegisterFallback, so Fallback is optional.
func Fallback(svg *ui.SVG) Option {
	return optionFunc(func(c *config) { c.fallback = svg })
}

// Label sets the accessible name announced by assistive technology.
func Label[V ui.StringValue](v V) Option {
	read := values.String(v)
	return optionFunc(func(c *config) {
		c.label = read
		c.hasLabel = true
	})
}

// Decorative hides the symbol from assistive technology. Use it when a parent
// button or label already owns the accessible name.
func Decorative(v bool) Option {
	return optionFunc(func(c *config) { c.decorative = v })
}

// VariableValue sets Apple's native variable color level in [0, 1] (iOS 16+ /
// macOS 13+) for layered symbols such as wifi or speaker.wave.3.fill.
func VariableValue[V values.Float32Value](v V) Option {
	read := values.Float32(v)
	return optionFunc(func(c *config) { c.varValue = read })
}

// Animate attaches a Symbol Effect animation (Bounce, Pulse, Breathe, Wiggle,
// Rotate, or VariableColor). Combine with Active(...) to toggle continuous
// playback, or Trigger(...) for one-shot discrete playback.
func Animate(effect Effect) Option {
	return optionFunc(func(c *config) { c.effect = effect })
}

// Active enables or pauses a continuous Animate(...) effect (default true).
func Active[V ui.BoolValue](v V) Option {
	read := values.Bool(v)
	return optionFunc(func(c *config) { c.active = read })
}

// Trigger fires the configured Animate(...) effect once each time the integer
// value changes (for example, incrementing a click counter Signal[int]).
func Trigger[V values.IntValue](v V) Option {
	read := values.Int(v)
	return optionFunc(func(c *config) { c.trigger = read })
}

// Replace enables a smooth symbol-replacement transition (shrink-out old,
// spring-in new) whenever a reactive symbol name changes.
func Replace(v bool) Option {
	return optionFunc(func(c *config) { c.replace = v })
}

// Supported reports whether native SF Symbol rendering is available on the
// current build target.
func Supported() bool { return nativeSupported() }

// Bitmap rasterizes name into a cached white-alpha *ui.Bitmap of pxSize pixels
// suitable for GPU tinting or liquid.Etching masks. Weight, Scale,
// VariableValue, and Fallback options are respected; non-Apple targets fall
// back to rasterizing the resolved fallback SVG.
func Bitmap(name string, pxSize int, opts ...Option) *ui.Bitmap {
	if name == "" || pxSize <= 0 {
		return nil
	}
	if pxSize > 512 {
		pxSize = 512
	}
	cfg := config{
		size:   MD,
		weight: WeightRegular,
		scale:  ScaleMedium,
		mode:   Monochrome,
	}
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}
	varBucket := int8(-1)
	if cfg.varValue != nil {
		varBucket = quantizeVariable(cfg.varValue())
	}
	key := cacheKey{
		name:      name,
		pxSize:    pxSize,
		weight:    cfg.weight,
		scale:     cfg.scale,
		mode:      Monochrome,
		varBucket: varBucket,
	}
	if bmp := cachedBitmap(key, float32(pxSize), 1); bmp != nil {
		return bmp
	}
	if fb := resolveFallback(name, cfg.fallback); fb != nil {
		img := fb.Image(pxSize, pxSize, color.White)
		if img != nil {
			return ui.NewBitmap(img)
		}
	}
	return nil
}

// Unused reference guard when image is only needed by platform helpers.
var _ image.Image

// New mounts an SF Symbol element bound to name (static string or reactive
// ui.StringValue). It follows the active goglass theme automatically and
// ignores pointer input so parent buttons and interactive rows stay clickable.
func New[V ui.StringValue](name V, opts ...Option) SFSymbol {
	readName := values.String(name)
	cfg := config{
		size:   MD,
		weight: WeightRegular,
		scale:  ScaleMedium,
		mode:   Monochrome,
	}
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}

	th := theme.Track(ui.Current())

	resolveDips := func() float32 {
		if cfg.pointSize != nil {
			if n := cfg.pointSize(); n > 0 && !math.IsNaN(float64(n)) && !math.IsInf(float64(n), 0) {
				return n
			}
		}
		return cfg.size.dips()
	}

	resolveColor := func() sty.Color {
		if cfg.color != nil {
			if c := cfg.color(); c.IsSet() {
				return c
			}
		}
		return th().Foreground
	}

	var el ui.Element
	if cfg.pointSize != nil {
		el = ui.Box().IgnoreInput(true).Style(
			sty.Width(resolveDips),
			sty.Height(resolveDips),
			sty.AlignSelf(sty.Center),
			sty.Shrink(0),
		)
	} else {
		d := cfg.size.dips()
		el = ui.Box().IgnoreInput(true).Style(
			sty.Width(d),
			sty.Height(d),
			sty.AlignSelf(sty.Center),
			sty.Shrink(0),
		)
	}

	if cfg.decorative {
		el.AccessHidden(true)
	} else {
		el.Role(ui.RoleImage)
		if cfg.hasLabel {
			el.Label(cfg.label)
		}
	}

	// Track all reactive dependencies in an effect so custom Draw repaints
	// whenever name, size, color, variable value, animation state, or theme
	// changes, while avoiding static effects (theme.Track always reads the
	// active theme signal).
	anim := &animState{}
	ui.Effect(func() {
		symName := readName()
		_ = resolveDips()
		_ = resolveColor()
		_ = th()
		if cfg.varValue != nil {
			_ = cfg.varValue()
		}
		if cfg.active != nil {
			_ = cfg.active()
		}
		if cfg.trigger != nil {
			tv := cfg.trigger()
			if !anim.hasTrigger {
				anim.hasTrigger = true
				anim.lastTrigger = tv
			} else if tv != anim.lastTrigger {
				anim.lastTrigger = tv
				anim.triggerActive = true
				anim.triggerStart = time.Time{}
			}
		}
		if cfg.replace {
			if !anim.hasName {
				anim.hasName = true
				anim.currentName = symName
			} else if symName != anim.currentName {
				anim.prevName = anim.currentName
				anim.currentName = symName
				anim.replaceActive = true
				anim.replaceStart = time.Time{}
			}
		}
		if cfg.feedbackSource != nil {
			cfg.feedbackSource()
		}
		el.Repaint()
	})

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		symName := readName()
		if symName == "" && !anim.replaceActive {
			return
		}
		c := resolveColor()
		t := th()
		dpr := p.Scale()
		if dpr <= 0 {
			dpr = 1
		}

		targetDips := min(r.W, r.H)
		if targetDips <= 0 {
			return
		}
		pxSize := int(math.Round(float64(targetDips * dpr)))
		if pxSize < 1 {
			pxSize = 1
		}
		if pxSize > 512 {
			pxSize = 512
		}

		now := p.Now()
		reduceMotion := p.Preferences().ReduceMotion
		if !reduceMotion && cfg.feedbackSource != nil {
			res := feedback.Resolve(ui.Untrack(func() feedback.Policy { return feedback.Read(cfg.feedbackSource) }), feedback.Medium, feedback.Strong, true, p.Preferences())
			if res.Gain <= 0 {
				reduceMotion = true
			}
		}
		isActive := true
		if cfg.active != nil {
			isActive = cfg.active()
		}
		pose := anim.evalEffect(cfg.effect, isActive, cfg.trigger != nil, now, reduceMotion)

		varBucket := int8(-1)
		if pose.varBucket >= 0 {
			varBucket = pose.varBucket
		} else if cfg.varValue != nil {
			varBucket = quantizeVariable(cfg.varValue())
		}

		prevAlpha, prevScale, currAlpha, currScale, replaceRunning := anim.evalReplace(now, reduceMotion)
		if pose.running || replaceRunning {
			p.RepaintNext()
		}

		cx, cy := r.X+r.W/2, r.Y+r.H/2

		drawOne := func(name string, scale, angle, alpha float32) {
			if name == "" || alpha <= 0.004 || scale <= 0.01 {
				return
			}
			var key cacheKey
			key.name = name
			key.pxSize = pxSize
			key.weight = cfg.weight
			key.scale = cfg.scale
			key.mode = cfg.mode
			key.dark = t.Dark
			key.varBucket = varBucket

			switch cfg.mode {
			case Hierarchical:
				key.colors[0] = colorKey(c)
				key.colorCount = 1
			case Palette:
				if len(cfg.palette) == 0 {
					key.colors[0] = colorKey(c)
					key.colorCount = 1
				} else {
					for i, pc := range cfg.palette {
						if i >= 3 {
							break
						}
						key.colors[i] = colorKey(pc)
						key.colorCount++
					}
				}
			}

			paintSymbol := func() {
				if bmp := cachedBitmap(key, targetDips, dpr); bmp != nil {
					bw, bh := bmp.Size()
					dst := fitContain(r, float32(bw), float32(bh))
					if cfg.mode == Monochrome {
						p.ImageRegion(bmp, ui.Rect{}, dst, ui.ImageOptions{Tint: c.Alpha(alpha)})
					} else if alpha < 0.999 {
						p.ImageRegion(bmp, ui.Rect{}, dst, ui.ImageOptions{Tint: sty.RGB(255, 255, 255).Alpha(alpha)})
					} else {
						p.ImageRegion(bmp, ui.Rect{}, dst)
					}
					return
				}
				if fb := resolveFallback(name, cfg.fallback); fb != nil {
					p.Icon(fb, r, c.Alpha(alpha))
				}
			}

			if scale != 1 || angle != 0 {
				p.Transform(centerTransform(cx, cy, scale, angle), paintSymbol)
			} else {
				paintSymbol()
			}
		}

		if replaceRunning && prevAlpha > 0.004 {
			drawOne(anim.prevName, prevScale, 0, prevAlpha)
		}
		drawOne(symName, pose.scale*currScale, pose.angle, pose.alpha*currAlpha)
	})

	return SFSymbol{Element: el}
}

func readColorValue[V ColorValue](v V) func() sty.Color {
	switch x := any(v).(type) {
	case sty.Color:
		return func() sty.Color { return x }
	case ui.Reader[sty.Color]:
		return x.Get
	case func() sty.Color:
		return x
	default:
		return func() sty.Color { return sty.Color{} }
	}
}

func colorKey(c sty.Color) [4]uint8 {
	return [4]uint8{c.R, c.G, c.B, c.A}
}

func fitContain(box ui.Rect, w, h float32) ui.Rect {
	if w <= 0 || h <= 0 || box.W <= 0 || box.H <= 0 {
		return box
	}
	scale := min(box.W/w, box.H/h)
	dw, dh := w*scale, h*scale
	return ui.Rect{
		X: box.X + (box.W-dw)/2,
		Y: box.Y + (box.H-dh)/2,
		W: dw,
		H: dh,
	}
}
