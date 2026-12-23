// Package separator draws Solid Glass's glass hairline divider — horizontal or
// vertical, with an optional centered label — for mygo's native UI.
//
//	separator.New()
//	separator.New(separator.Label("OR"))
//	separator.New(separator.Vertical(true), separator.Length(24))
package separator

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/light"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/theme"
)

// Option configures a separator before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Skin selects the divider's edge and reflection colors. Hairlines use
// two strokes on every skin, with no per-line backdrop capture.
func Skin[V theme.SkinValue](skin V) Option {
	read := values.Skin(skin)
	return optionFunc(func(cfg *config) { cfg.skin = read })
}

// Solid restores the default Solid hairline.
func Solid[V ui.BoolValue](enabled V) Option {
	return Skin(values.BoolSkin(enabled, theme.SkinSolid, theme.SkinDefault))
}

// Liquid switches between a translucent Liquid edge and Solid.
func Liquid[V ui.BoolValue](enabled V) Option {
	return Skin(values.BoolSkin(enabled, theme.SkinLiquid, theme.SkinSolid))
}

// Lens switches between a bright Lens rim and Solid.
func Lens[V ui.BoolValue](enabled V) Option {
	return Skin(values.BoolSkin(enabled, theme.SkinLens, theme.SkinSolid))
}

// LightEffect selects the line lighting effect painted along the separator.
type LightEffect uint8

const (
	// LightNone draws only the standard glass hairline (default).
	LightNone LightEffect = iota
	// LightGlow paints a luminous divider with Gaussian bloom.
	LightGlow
	// LightSweep animates a flowing light beam gliding along the divider.
	LightSweep
	// LightPointer illuminates the segment nearest to the pointer.
	LightPointer
	// LightIridescent paints a chromatic iridescent glowing line.
	LightIridescent
	// LightSpecular paints a tinted Fresnel highlight that tapers toward the ends.
	LightSpecular
)

func (e LightEffect) apply(cfg *config) { cfg.lightEffect = e }

// String names the separator's line light effect.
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

// Light selects a line lighting effect for the separator.
func Light(effect LightEffect) Option {
	return optionFunc(func(cfg *config) { cfg.lightEffect = effect })
}

// LightColor overrides the line light tint (zero value uses theme Progress, or
// frosted white for LightSpecular).
func LightColor(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.lightColor = color })
}

// LightSecondary sets an optional secondary tint for dual-tone line highlights.
func LightSecondary(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.lightSecondary = color })
}

// LightIntensity scales the line light brightness and bloom (<= 0 defaults to 1).
func LightIntensity(intensity float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightIntensity = intensity })
}

// LightBloomWidth sets the Gaussian halo width for Glow and Sweep as a
// multiple of the default width, independently of the core stroke.
func LightBloomWidth(scale float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightBloomWidth = scale })
}

// LightIncidenceAngle sets the Specular light's angle from the screen normal,
// in degrees, for Fresnel reflection around the line.
func LightIncidenceAngle(degrees float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightIncidence = &degrees })
}

// LightAngle shifts the specular highlight angle/position along the separator
// in degrees.
func LightAngle(degrees float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightAngle = degrees })
}

// LightSpread sets the frosted diffusion width in DIPs for LightSpecular (or
// reveal radius for LightPointer).
func LightSpread(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightSpread = dips })
}

// Animated enables or disables continuous line-light animation such as Sweep
// (default true; always respects Reduce Motion).
func Animated(animated bool) Option {
	return optionFunc(func(cfg *config) { cfg.animated = animated })
}

// Vertical draws a vertical hairline instead of a horizontal one.
func Vertical(vertical bool) Option {
	return optionFunc(func(cfg *config) { cfg.vertical = vertical })
}

// Label places a centered muted label between two horizontal glass hairlines.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Label[V ui.StringValue](text V) Option {
	fn := values.String(text)
	return optionFunc(func(cfg *config) { cfg.label = fn })
}

// Length sets an explicit height (for Vertical) or width (for horizontal) in
// DIPs. Zero fills the available axis.
// Accepts a static float32, *ui.Signal[float32], *ui.Memo[float32], or func() float32.
func Length[V values.Float32Value](dips V) Option {
	fn := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.length = fn })
}

// Inset adds symmetric margin at both ends of the separator in DIPs.
func Inset(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.inset = dips })
}

type config struct {
	skin            func() theme.Skin
	vertical        bool
	label           func() string
	length          func() float32
	inset           float32
	lightEffect     LightEffect
	lightColor      sty.Color
	lightSecondary  sty.Color
	lightIntensity  float32
	lightAngle      float32
	lightBloomWidth float32
	lightIncidence  *float32
	lightSpread     float32
	animated        bool
}

func (cfg config) lineColors(t theme.Theme) (sty.Color, sty.Color, float32) {
	if cfg.skin != nil {
		switch cfg.skin() {
		case theme.SkinLiquid:
			return t.Border.Alpha(.72), t.Rim.Alpha(.78), 1
		case theme.SkinLens:
			return t.Edge, t.Rim, 1
		}
	}
	return t.Border, t.Rim.Alpha(.5), face.ControlEnds
}

// Separator is a built separator element.
type Separator struct{ ui.Element }

// New builds a glass hairline separator.
func New(opts ...Option) Separator {
	c := ui.Current()

	cfg := config{animated: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := theme.Track(c)
	mode := lightModeFor(cfg.lightEffect)
	lightColorFor := func(t theme.Theme) sty.Color {
		if cfg.lightColor.A == 0 && mode != light.Specular {
			return t.Progress
		}
		return cfg.lightColor
	}

	if cfg.vertical {
		el := ui.Box().Style(sty.Width(func() float32 { return 2 * readTheme().Hairline }), sty.Shrink(0))
		if cfg.length != nil {
			el.Style(sty.Dynamic(func() sty.Attr {
				if l := cfg.length(); l > 0 {
					return sty.Height(l)
				}
				return sty.Height(sty.Fill)
			}))
		} else {
			el.Style(sty.Height(sty.Fill))
		}
		if cfg.inset > 0 {
			el.Style(sty.Margin(cfg.inset, 0))
		}
		ptr := light.Track(el, mode == light.Pointer)
		var edge, rim sty.Color
		var ends float32
		ui.Effect(func() { edge, rim, ends = cfg.lineColors(readTheme()); el.Repaint() })
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			w := max(t.Hairline, 1/p.Scale())
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, edge, 0)
			face.Glint(p, ui.Rect{X: r.X + w, Y: r.Y, W: w, H: r.H}, 0, rim, ends)
			if mode != light.None {
				x := r.X + w*0.5
				light.DrawLine(p, x, r.Y, x, r.Y+r.H, light.Spec{
					Mode:            mode,
					Color:           lightColorFor(t),
					Secondary:       cfg.lightSecondary,
					Width:           max(1.1, w*1.5),
					Intensity:       cfg.lightIntensity,
					Angle:           cfg.lightAngle,
					BloomWidthScale: cfg.lightBloomWidth,
					IncidenceAngle:  cfg.lightIncidence,
					Spread:          cfg.lightSpread,
					Dark:            t.Dark,
					Animated:        cfg.animated,
					Pointer:         ptr(),
					TipFlare:        mode == light.Sweep,
				})
			}
		})
		return Separator{Element: el}
	}

	if cfg.label != nil {
		row := ui.Row().Style(sty.Align(sty.Center), sty.Gap(10))
		if cfg.length != nil {
			row.Style(sty.Dynamic(func() sty.Attr {
				if l := cfg.length(); l > 0 {
					return sty.Width(l)
				}
				return sty.Width(sty.Fill)
			}))
		} else {
			row.Style(sty.Width(sty.Fill))
		}
		if cfg.inset > 0 {
			row.Style(sty.Padding(0, cfg.inset))
		}
		row.Children(func() {
			drawLine(readTheme, cfg, mode, lightColorFor, 0).Style(sty.Grow(1))
			ui.Show(func() bool { return cfg.label() != "" }, func() {
				ui.Text(cfg.label).Style(sty.FontSize(11.5), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.SingleLine(true))
			})
			drawLine(readTheme, cfg, mode, lightColorFor, 0.35).Style(sty.Grow(1))
		})
		return Separator{Element: row}
	}

	el := drawLine(readTheme, cfg, mode, lightColorFor, 0)
	if cfg.length != nil {
		el.Style(sty.Dynamic(func() sty.Attr {
			if l := cfg.length(); l > 0 {
				return sty.Width(l)
			}
			return sty.Width(sty.Fill)
		}))
	} else {
		el.Style(sty.Width(sty.Fill))
	}
	if cfg.inset > 0 {
		el.Style(sty.Margin(0, cfg.inset))
	}
	return Separator{Element: el}
}

func drawLine(readTheme func() theme.Theme, cfg config, mode light.Mode, lightColorFor func(theme.Theme) sty.Color, phaseOffset float32) ui.Element {
	el := ui.Box().Style(sty.Height(func() float32 { return 2 * readTheme().Hairline }), sty.Shrink(0))
	ptr := light.Track(el, mode == light.Pointer)
	var edge, rim sty.Color
	var ends float32
	ui.Effect(func() { edge, rim, ends = cfg.lineColors(readTheme()); el.Repaint() })
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		h := max(t.Hairline, 1/p.Scale())
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: h}, edge, 0)
		face.Glint(p, ui.Rect{X: r.X, Y: r.Y + h, W: r.W, H: h}, 0, rim, ends)
		if mode != light.None {
			y := r.Y + h*0.5
			light.DrawLine(p, r.X, y, r.X+r.W, y, light.Spec{
				Mode:            mode,
				Color:           lightColorFor(t),
				Secondary:       cfg.lightSecondary,
				Width:           max(1.1, h*1.5),
				Intensity:       cfg.lightIntensity,
				Angle:           cfg.lightAngle,
				BloomWidthScale: cfg.lightBloomWidth,
				IncidenceAngle:  cfg.lightIncidence,
				Spread:          cfg.lightSpread,
				Dark:            t.Dark,
				Animated:        cfg.animated,
				PhaseOffset:     phaseOffset,
				Pointer:         ptr(),
				TipFlare:        mode == light.Sweep,
			})
		}
	})
	return el
}
