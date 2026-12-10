// Package card draws Solid Glass's card: a pane of smoked glass with a header,
// content and an optional footer — the thickness the design system gives cards,
// panels and dialogs, a step up from the page and a step down from a popover.
//
//	card.New(c,
//		card.Title("Deploy"),
//		card.Description("Ship the build to everyone."),
//		card.Content(func() { ui.Text(c, "…") }),
//		card.Footer(func() { button.New(c, "Deploy", button.Primary) }),
//	)
//
// A card without sections is a bare pane: card.New(c).Children(…). Liquid(true)
// draws it on mygo's glass plugin instead. Pressed on a part of its own, a card
// grows a little, its content with it; moved, it follows the pointer and lights
// where it is. A press on a control inside it is the control's, and leaves the
// card where it is.
package card

import (
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/light"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Card is a built card. It is a ui.Element, so Padding, Grow, Width and the rest
// of mygo's API still apply to it.
type Card struct{ ui.Element }

// Option configures a card before New builds it. The sections are built in the
// order they are written, so Title, Description, Content and Footer read top to
// bottom.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(c *config) { f(c) }

// Title is the card's heading.
func Title(title string) Option {
	return optionFunc(func(c *config) { c.title = title })
}

// Description is the line under the title, in the muted color.
func Description(text string) Option {
	return optionFunc(func(c *config) { c.description = text })
}

// Action builds controls beside the title, at the top right.
func Action(build func()) Option {
	return optionFunc(func(c *config) { c.action = build })
}

// Content builds the card's body.
func Content(build func()) Option {
	return optionFunc(func(c *config) { c.content = build })
}

// Footer builds the row along the bottom, on the quieter fill the design system
// gives it, with a hairline above.
func Footer(build func()) Option {
	return optionFunc(func(c *config) { c.footer = build })
}

// Small tightens the card's spacing and its title, as the design system's sm
// size does.
func Small(small bool) Option {
	return optionFunc(func(c *config) { c.small = small })
}

// Solid draws the card's pane as the stylesheet does: smoked glass with its
// rim, inner line and hairline. It is the default, so it is only needed to take
// a card back from another face.
func Solid(solid bool) Option {
	return optionFunc(func(c *config) {
		if solid {
			c.skin = skinSolid
		}
	})
}

// Liquid draws the card's pane with mygo's glass plugin instead of the
// stylesheet's: what is behind it shows through, frosted and bent near its
// edges, with no fill of its own.
func Liquid(liquid bool) Option {
	return optionFunc(func(c *config) {
		if liquid {
			c.skin = skinLiquid
		} else {
			c.skin = skinSolid
		}
	})
}

// Lens draws the card's pane with goglass's own Liquid Glass, the reference
// implementation's optics: a frosted Regular pane with a specular rim.
func Lens(lens bool) Option {
	return optionFunc(func(c *config) {
		if lens {
			c.skin = skinLens
		} else {
			c.skin = skinSolid
		}
	})
}

// LiquidWith draws the card's pane with m instead of the glass plugin's, for a
// material of the caller's: goglass's liquid package, for instance.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(c *config) {
		c.skin = skinCustom
		c.liquidWith = m
	})
}

// Interactive makes the card clickable and keyboard-focusable with a pointer
// cursor, subtle hover tint, and focus ring.
func Interactive(interactive bool) Option {
	return optionFunc(func(c *config) { c.interactive = interactive })
}

// OnClick makes the card interactive and runs fn when clicked or activated via
// keyboard.
func OnClick(fn func()) Option {
	return optionFunc(func(c *config) {
		c.onClick = fn
		if fn != nil {
			c.interactive = true
		}
	})
}

// LightEffect selects the edge lighting effect painted along the card's border.
type LightEffect uint8

const (
	// LightNone keeps only the standard glass rim and hairline (default).
	LightNone LightEffect = iota
	// LightGlow paints a soft luminous edge with Gaussian bloom.
	LightGlow
	// LightSweep animates a flowing light beam traveling around the border.
	LightSweep
	// LightPointer illuminates the border segment nearest to the pointer.
	LightPointer
	// LightIridescent paints a Kage-shader chromatic iridescent rim with
	// specular hotspots and soft outer bloom.
	LightIridescent
	// LightSpecular paints a tinted Fresnel highlight inside the glass edge.
	LightSpecular
)

func (e LightEffect) apply(c *config) { c.lightEffect = e }

// String names the card's edge light effect.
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

// Light selects an edge lighting effect for the card's perimeter.
func Light(effect LightEffect) Option {
	return optionFunc(func(c *config) { c.lightEffect = effect })
}

// LightColor overrides the edge light tint (zero value uses theme Progress).
func LightColor(color ui.Color) Option {
	return optionFunc(func(c *config) { c.lightColor = color })
}

// LightSecondary sets an optional secondary tint for dual-tone edge highlights
// (such as opposite-corner specular catch-lights or sweep trails).
func LightSecondary(color ui.Color) Option {
	return optionFunc(func(c *config) { c.lightSecondary = color })
}

// LightIntensity scales the edge light brightness and bloom (<= 0 defaults to 1).
func LightIntensity(intensity float32) Option {
	return optionFunc(func(c *config) { c.lightIntensity = intensity })
}

// LightBloomWidth sets the Gaussian halo width for Glow and Sweep as a
// multiple of the default width, independently of the core stroke.
func LightBloomWidth(scale float32) Option {
	return optionFunc(func(c *config) { c.lightBloomWidth = scale })
}

// LightIncidenceAngle sets the Specular light's angle from the screen normal,
// in degrees, for Fresnel reflection around the perimeter.
func LightIncidenceAngle(degrees float32) Option {
	return optionFunc(func(c *config) { c.lightIncidence = &degrees })
}

// LightAngle sets the directional angle of edge lighting in degrees (e.g. -135
// for upper-left, -45 for upper-right, 180 for left). Zero uses the mode's
// default angle.
func LightAngle(degrees float32) Option {
	return optionFunc(func(c *config) { c.lightAngle = degrees })
}

// LightSpread sets the inward frosted diffusion distance in DIPs for Specular
// (e.g. 6 tight bevel, 18 medium frosted rim, 40 wide diagonal flood), or the
// bloom/reveal radius for Iridescent and Pointer modes.
func LightSpread(dips float32) Option {
	return optionFunc(func(c *config) { c.lightSpread = dips })
}

// Animated enables or disables continuous edge-light animation such as Sweep
// (default true; always respects Reduce Motion).
func Animated(animated bool) Option {
	return optionFunc(func(c *config) { c.animated = animated })
}

// DragFollow enables or disables the press-and-drag follow and soft-body
// stretch animation when the card is pressed and dragged (default true; always
// respects Reduce Motion).
func DragFollow(enabled bool) Option {
	return optionFunc(func(c *config) { c.dragFollow = enabled })
}

// PressGrow enables or disables the press-grow scale animation when the card
// is pressed (default true; always respects Reduce Motion).
func PressGrow(enabled bool) Option {
	return optionFunc(func(c *config) { c.pressGrow = enabled })
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	title, description string
	action, content    func()
	footer             func()
	small              bool
	interactive        bool
	onClick            func()
	skin               skin
	liquidWith         ui.Material
	lightEffect        LightEffect
	lightColor         ui.Color
	lightSecondary     ui.Color
	lightIntensity     float32
	lightAngle         float32
	lightBloomWidth    float32
	lightIncidence     *float32
	lightSpread        float32
	animated           bool
	dragFollow         bool
	pressGrow          bool
}

// New builds a card showing the sections its options give, in that order.
func New(c *ui.Context, opts ...Option) Card {
	cfg := config{animated: true, dragFollow: true, pressGrow: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	spacing := float32(16)
	if cfg.small {
		spacing = 12
	}
	radius := t.Radius * 1.4 // rounded-xl

	var el ui.Element
	if cfg.interactive {
		el = ui.ButtonBase(c).Column().Shrink(0).Radius(radius).
			AlignItems(ui.Stretch).FocusRing(false).Cursor(ui.CursorPointer)
		if cfg.title != "" {
			el.Label(cfg.title)
		}
		if cfg.onClick != nil {
			el.OnClick(cfg.onClick)
		}
	} else {
		el = ui.Column(c).Shrink(0).Radius(radius)
	}
	var finish func(p *ui.Painter, r ui.Rect)
	var mat ui.Material
	switch cfg.skin {
	case skinLiquid:
		mat = glass.Glass{}
		el.Material(mat)
	case skinLens:
		mat = liquid.Material{Style: liquid.Regular, Refraction: 44, Bezel: 20, BezelProfile: liquid.BezelSoft, Specular: true}.Enhanced()
		el.Material(mat)
	case skinCustom:
		if cfg.liquidWith != nil {
			mat = cfg.liquidWith
		} else {
			mat = glass.Glass{}
		}
		el.Material(mat)
	default:
		face.ApplyPane(c, el, t.Blur, t.Card)
		finish = Edge(t, radius)
	}
	el.Shadow(0, 1, 2, 0, t.Contact).Shadow(0, 12, 32, -14, t.Shade)
	sections(c, el, t, cfg, spacing)
	// A press on the card's own surface lights it where the pointer is;
	// a press on a control inside it lights that control instead.
	button, held := el.PressedButton()
	gs, gx, gy := glow.Apply(el, held && button == 0)
	var hover, focus float32
	if cfg.interactive {
		a := ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
		hoverTarget, focusTarget := float32(0), float32(0)
		if el.Hovered() {
			hoverTarget = 1
		}
		if el.FocusVisible() {
			focusTarget = 1
		}
		hover = el.AnimateTo("gg:card-hover", hoverTarget, a)
		focus = el.AnimateTo("gg:card-focus", focusTarget, a)
	}
	switch {
	case gs > 0.004 || hover > 0.004:
		f, grows := mat.(glowBoxer)
		grows = grows && !c.Preferences().ReduceTransparency
		var glowBox ui.Rect
		var glowRadius float32
		if grows {
			glowBox, glowRadius = f.GlowBox(el, el.LayoutBounds(), radius)
			grows = glowBox.W > 0 && glowBox.H > 0
		}
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			if hover > 0.004 {
				p.Fill(r, t.Hover.Alpha(0.5*hover), radius)
			}
			if finish != nil {
				finish(p, r)
			}
			if gs > 0.004 {
				if !grows {
					glowBox, glowRadius = r, radius
				}
				glow.Draw(p, glowBox, glowRadius, r.X+gx, r.Y+gy, gs, t.Dark)
			}
		})
	case finish != nil:
		el.Draw(finish)
	}
	lightMode := lightModeFor(cfg.lightEffect)
	var lightPtr light.PointerState
	if lightMode == light.Pointer {
		lightPtr = light.Track(el, true)
	}
	if lightMode != light.None || focus > 0.01 {
		lightColor := cfg.lightColor
		if lightColor.A == 0 && lightMode != light.Specular {
			lightColor = t.Progress
		}
		th := c.Theme()
		w := th.FocusRingWidth
		if w <= 0 {
			w = 2
		}
		offset := th.FocusRingOffset
		outer := t.FocusLine.Alpha(focus)
		gap := t.Background.Alpha(focus)
		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if lightMode != light.None {
				light.DrawRect(p, r, radius, light.Spec{
					Mode:            lightMode,
					Color:           lightColor,
					Secondary:       cfg.lightSecondary,
					Intensity:       cfg.lightIntensity,
					Angle:           cfg.lightAngle,
					BloomWidthScale: cfg.lightBloomWidth,
					IncidenceAngle:  cfg.lightIncidence,
					Spread:          cfg.lightSpread,
					AdaptiveRim:     lightMode == light.Specular,
					Dark:            t.Dark,
					Animated:        cfg.animated,
					Pointer:         lightPtr,
					TipFlare:        lightMode == light.Sweep,
				})
			}
			if focus > 0.01 {
				stroke := func(distance, width float32, color ui.Color) {
					box := ui.Rect{X: r.X - distance, Y: r.Y - distance, W: r.W + 2*distance, H: r.H + 2*distance}
					p.Stroke(box, color, radius+distance, width)
				}
				stroke(offset+w, w, outer)
				if offset > 0 {
					stroke(offset, offset, gap)
				}
			}
		})
	}
	// Pressed on a area of its own and moved, the card follows the pointer
	// a little. A press on a control inside it is the control's, not the
	// card's, so the card stays where it is then.
	follow.Apply(c, el, el, follow.Options{
		NoFollow: !cfg.dragFollow,
		NoGrow:   !cfg.pressGrow,
	})
	return Card{Element: el}
}

// Pane is the card's material: the backdrop blur and the fill over it, painted
// as one, as the design system draws a pane's body. A component that draws a
// pane of the card's thickness takes it in place of a background and Edge for
// the finish, so that its panes read as the card's:
//
//	t := theme.Resolve(c)
//	ui.Column(c).Radius(14).Material(card.Pane(t)).Draw(card.Edge(t, 14))
//
// It is nil when the theme disables backdrop blur, for the caller to draw a
// flat surface that respects the desktop's transparency preference.
func Pane(t theme.Theme) ui.Material {
	if t.Blur <= 0 {
		return nil
	}
	return face.Pane(t.Blur, t.Card)
}

// Edge returns the card's finish for a pane of the given radius: the line of
// light along the top, the faint ring inside, and the hairline round the
// outside. Each is a stroke at the pane's edge rather than a shadow grown by a
// spread, so that the renderer rounds it to one whole device pixel instead of
// laying it across two.
func Edge(t theme.Theme, radius float32) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		face.Draw(p, r, radius, 0, ui.Color{}, ui.Color{}, []face.Line{
			{Y: t.Hairline, C: t.Rim},
			{Spread: t.Hairline, C: t.Inner},
		}, 1)
		face.Ring(p, r, radius, t.Hairline, t.Edge)
	}
}

type glowBoxer interface {
	GlowBox(el ui.Element, box ui.Rect, radius float32) (ui.Rect, float32)
}

// sections builds the card's header, content and footer, with the padding the
// stylesheet gives each: the card holds no horizontal padding of its own, so the
// footer's fill and hairline run its full width.
func sections(c *ui.Context, el ui.Element, t theme.Theme, cfg config, spacing float32) {
	el.Gap(spacing).Clip().TextColor(t.Foreground)
	hasHeader := cfg.title != "" || cfg.description != "" || cfg.action != nil
	if !hasHeader && cfg.content == nil && cfg.footer == nil {
		return
	}
	if cfg.footer != nil {
		el.Padding(spacing, 0, 0, 0)
	} else {
		el.Padding(spacing, 0, spacing, 0)
	}
	el.Children(func() {
		if hasHeader {
			header(c, t, cfg, spacing)
		}
		if cfg.content != nil {
			ui.Column(c).Padding(0, spacing, 0, spacing).Children(cfg.content)
		}
		if cfg.footer != nil {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(spacing).
				BorderWidth(t.Hairline, 0, 0, 0).BorderColor(t.Border).
				Background(t.Muted.Alpha(0.5)).Children(cfg.footer)
		}
	})
}

// header builds the title and description, with the action beside them.
func header(c *ui.Context, t theme.Theme, cfg config, spacing float32) {
	size := float32(16) // text-base
	if cfg.small {
		size = 14
	}
	titles := func() {
		if cfg.title != "" {
			ui.Text(c, cfg.title).FontSize(size).FontWeight(500).
				LineHeight(1.35).TextColor(t.Foreground)
		}
		if cfg.description != "" {
			ui.Text(c, cfg.description).FontSize(14).LineHeight(1.4).TextColor(t.MutedText)
		}
	}
	ui.Column(c).Padding(0, spacing, 0, spacing).Gap(4).Children(func() {
		if cfg.action == nil {
			titles()
			return
		}
		ui.Row(c).AlignItems(ui.Start).Gap(spacing).Children(func() {
			ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(titles)
			cfg.action()
		})
	})
}
