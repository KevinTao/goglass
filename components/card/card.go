// Package card draws Solid Glass's card: a pane of smoked glass with a header,
// content and an optional footer — the thickness the design system gives cards,
// panels and dialogs, a step up from the page and a step down from a popover.
//
//	card.New(
//		card.Title("Deploy"),
//		card.Description("Ship the build to everyone."),
//		card.Content(func() { ui.Text("…") }),
//		card.Footer(func() { button.New("Deploy", button.Primary) }),
//	)
//
// A card without sections is a bare pane: card.New().Children(…). Liquid(true)
// draws it on mygo's glass plugin instead. Pressed on a part of its own, a card
// grows a little, its content with it; moved, it follows the pointer and lights
// where it is. A press on a control inside it is the control's, and leaves the
// card where it is.
package card

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/light"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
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

// Title is the card's heading. Supports reactive ui.StringValue.
func Title[V ui.StringValue](title V) Option {
	return optionFunc(func(c *config) { c.title = values.String(title) })
}

// Description is the line under the title, in the muted color.
func Description[V ui.StringValue](text V) Option {
	return optionFunc(func(c *config) { c.description = values.String(text) })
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
// a card back from another face. Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(c *config) {
		c.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		c.skin = ui.Untrack(c.resolveSkin)
	})
}

// Liquid draws the card's pane with mygo's glass plugin instead of the
// stylesheet's: what is behind it shows through, frosted and bent near its
// edges, with no fill of its own. Supports reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(c *config) {
		c.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		c.skin = ui.Untrack(c.resolveSkin)
	})
}

// Lens draws the card's pane with goglass's own Liquid Glass, the reference
// implementation's optics: a frosted Regular pane with a specular rim.
// Supports reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(c *config) {
		c.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		c.skin = ui.Untrack(c.resolveSkin)
	})
}

// Skin selects the card's surface material family (Solid, Liquid, or Lens) and
// updates it in place without rebuilding the card subtree when given a reactive
// theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(c *config) {
		c.skinFunc = read
		c.skin = ui.Untrack(c.resolveSkin)
	})
}

// Surface controls this card’s surface and the glass shared by descendants.
// Auto shares the nearest glass background. A custom
// material counts as a glass background unless explicitly flattened.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(c *config) { c.policy.Mode = read })
}

// LiquidWith draws the card's pane with m instead of the glass plugin's, for a
// material of the caller's: goglass's liquid package, for instance.
func LiquidWith(m ui.Material) Option {
	return LiquidWithFunc(func() ui.Material { return m })
}

// LiquidWithFunc updates the custom material when its signals change, keeping
// the card's contents, focus and pointer interaction mounted.
func LiquidWithFunc(read func() ui.Material) Option {
	return optionFunc(func(c *config) {
		c.skin = skinCustom
		c.skinFunc = nil
		c.liquidWith = read
	})
}

// Etching applies an optical glass etching / watermark mask to a Lens card
// (or a custom liquid.Material card if its Etching field is nil).
func Etching(e *liquid.Etching) Option {
	return optionFunc(func(c *config) { c.etching = e })
}

// Interactive makes the card clickable and keyboard-focusable with a pointer
// cursor, subtle hover tint, and focus ring. The default Solid reflection
// follows the pointer unless motion or edge animation is disabled.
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
	// LightNone keeps just the crisp rim and hairline, disabling the directional
	// reflection that blurred Solid cards use by default.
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

func (e LightEffect) apply(c *config) { c.lightEffect, c.lightSet = e, true }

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

// Light replaces the default Solid reflection with the selected effect.
func Light(effect LightEffect) Option {
	return effect
}

// LightColor overrides the edge light tint (zero value uses theme Progress).
func LightColor(color sty.Color) Option {
	return optionFunc(func(c *config) { c.lightColor = color })
}

// LightSecondary sets an optional secondary tint for dual-tone edge highlights
// (such as opposite-corner specular catch-lights or sweep trails).
func LightSecondary(color sty.Color) Option {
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

// Animated controls continuous edge lighting such as Sweep and pointer
// movement of the default Solid reflection. It defaults to true.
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

// Feedback configures hover and decorative drag/press gain for interactive cards.
func Feedback(read feedback.Source) Option {
	return optionFunc(func(c *config) { c.feedbackSource = read })
}

type config struct {
	title           func() string
	description     func() string
	action, content func()
	footer          func()
	small           bool
	interactive     bool
	onClick         func()
	skin            skin
	skinFunc        func() theme.Skin
	policy          face.SurfacePolicy
	liquidWith      func() ui.Material
	etching         *liquid.Etching
	feedbackSource  feedback.Source
	lightEffect     LightEffect
	lightSet        bool
	lightColor      sty.Color
	lightSecondary  sty.Color
	lightIntensity  float32
	lightAngle      float32
	lightBloomWidth float32
	lightIncidence  *float32
	lightSpread     float32
	animated        bool
	dragFollow      bool
	pressGrow       bool
}

func (c config) resolveSkin() skin {
	if c.skinFunc != nil {
		switch c.skinFunc() {
		case theme.SkinLiquid:
			return skinLiquid
		case theme.SkinLens:
			return skinLens
		default:
			return skinSolid
		}
	}
	return c.skin
}

// New builds a card showing the sections its options give, in that order.
func New(opts ...Option) Card {
	c := ui.Current()

	cfg := config{animated: true, dragFollow: true, pressGrow: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	spacing := float32(16)
	if cfg.small {
		spacing = 12
	}
	readTheme := cfg.policy.Track(c, face.ContainerSurface, cfg.skin == skinCustom)
	el := cfg.policy.Column(func() bool {
		return cfg.resolveSkin() != skinSolid || readTheme().Blur > 0
	})
	if cfg.interactive {
		el.Focusable().Role(ui.RoleButton)
	}
	radius := func() float32 { return readTheme().Radius * 1.4 } // rounded-xl
	el.Style(sty.Shrink(0), sty.Radius(radius))
	if cfg.interactive {
		el.Style(sty.Direction(sty.Vertical), sty.Align(sty.Stretch)).FocusRing(false).Style(sty.Cursor(sty.CursorPointer))
		if cfg.title != nil {
			el.Label(cfg.title)
		}
		if cfg.onClick != nil {
			el.OnClick(cfg.onClick)
		}
	}
	lightMode := lightModeFor(cfg.lightEffect)
	ownsPointer := cfg.interactive || lightMode == light.Pointer
	var drawEdge, drawFlat bool
	var mat ui.Material
	var prevMat ui.Material
	ui.Effect(func() {
		readTheme()
		sk := cfg.resolveSkin()
		mat = nil
		drawFlat = cfg.policy.Flat()
		if drawFlat {
			drawEdge = false
			prevMat = nil
			el.Material(nil).Repaint()
			return
		}
		switch sk {
		case skinLiquid:
			mat = face.Liquid{}
		case skinLens:
			mat = liquid.Material{Style: liquid.Regular, Refraction: 44, Bezel: 20, BezelProfile: liquid.BezelSoft, Specular: true, Etching: cfg.etching}.Enhanced()
		case skinCustom:
			if cfg.liquidWith != nil {
				mat = cfg.liquidWith()
			}
			// Copy caller-owned lenses so two cards can use the same template.
			if ptr, ok := mat.(*liquid.Material); ok {
				mat = nil
				if ptr != nil {
					mat = *ptr
				}
			}
			if lens, ok := mat.(liquid.Material); ok {
				if lens.Etching == nil {
					lens.Etching = cfg.etching
				}
				if lens.Interactive && prevMat == nil {
					lens = lens.WithInteraction()
				}
				mat = lens
			}
			if mat == nil {
				mat = face.Liquid{}
			}
		}
		if mat != nil {
			drawEdge = false
			mat = liquid.PreserveInteraction(mat, prevMat)
			prevMat = mat
			if _, lens := mat.(liquid.Material); lens && ownsPointer {
				// PreserveInteraction already allocated this lens's state. Expose
				// only PaintMaterial so AttachMaterial cannot replace our listeners.
				el.Material(struct{ ui.Material }{mat})
			} else {
				el.Material(mat)
			}
		} else {
			drawEdge = true
			prevMat = nil
			face.ApplyThemedPane(el, func(t theme.Theme) (float32, sty.Color) { return t.Blur, t.Card })
		}
		el.Repaint()
	})
	el.Style(sty.Dynamic(func() sty.Attr {
		if cfg.policy.Flat() {
			return sty.Shadow(sty.BoxShadow{})
		}
		t := readTheme()
		return sty.Shadow(sty.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: t.Contact}, sty.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: -14, Color: t.Shade})
	}))
	sections(readTheme, el, cfg, spacing)
	// A press on the card's own surface lights it where the pointer is;
	// a press on a control inside it lights that control instead.
	glowAt := glow.Track(el)
	var hover, focus float32
	lightPtr := func() light.PointerState { return light.PointerState{} }
	if ownsPointer {
		// MyGo stores one listener per event. Share it across feedback, the
		// pointer rim and etching, even when a reactive skin changes.
		h := ui.NewAnimated(0, motion.Color)
		var pos light.PointerState
		el.OnHover(func(over bool) {
			active := over
			if cfg.interactive && over {
				r := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, true, c.Preferences())
				active = r.Hover != feedback.None
			}
			h.Set(motion.Bool(active))
			if lm, ok := mat.(liquid.Material); ok && lm.UpdatePointer(pos.X, pos.Y, over) {
				el.Repaint()
			}
		})
		el.OnPointerMove(func(x, y float32) {
			pos.X, pos.Y = x, y
			if lm, ok := mat.(liquid.Material); ok && lm.UpdatePointer(x, y, true) {
				el.Repaint()
				return
			}
			if lightMode != light.Pointer {
				prefs := c.Preferences()
				if !drawEdge || cfg.lightSet || !cfg.animated || prefs.ReduceMotion || !face.SolidRimEnabled(ui.Untrack(readTheme), prefs) {
					return
				}
			}
			el.Repaint()
		})
		if cfg.interactive {
			f := ui.AnimateTo(func() float32 { return motion.Bool(el.FocusVisible()) }, motion.Color)
			ui.Effect(func() { hover, focus = h.Get(), f.Get(); el.Repaint() })
		} else {
			ui.Effect(func() { h.Get(); el.Repaint() })
		}
		lightPtr = func() light.PointerState { pos.Strength = h.Peek(); return pos }
	}
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		rad := t.Radius * 1.4
		if drawFlat {
			face.FlatSurfaceFill(p, r, rad, t, t.Card, t.Border)
		}
		if hover > .004 {
			p.Fill(r, t.Hover.Alpha(.5*hover), rad)
		}
		if drawFlat {
			return
		}
		if drawEdge {
			face.PanelEdge(p, r, corner.Uniform(rad), t, !cfg.lightSet, lightPtr())
		}
		gs, gx, gy := glowAt()
		if gs <= .004 {
			return
		}
		box, glowRad := r, rad
		if f, ok := mat.(glowBoxer); ok && !p.Preferences().ReduceTransparency {
			box, glowRad = f.GlowBox(p, r, rad)
		}
		glow.Draw(p, box, glowRad, r.X+gx, r.Y+gy, gs, t.Dark)
	})

	if lightMode != light.None || cfg.interactive {
		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			th := p.Theme()
			t := ui.Untrack(readTheme)
			rad := t.Radius * 1.4
			w := th.FocusRingWidth
			if w <= 0 {
				w = 2
			}
			offset := th.FocusRingOffset
			lightColor := cfg.lightColor
			if lightColor.A == 0 && lightMode != light.Specular {
				lightColor = t.Progress
			}
			outer := t.FocusLine.Alpha(focus)
			gap := t.Background.Alpha(focus)

			if !drawFlat && lightMode != light.None {
				light.DrawRect(p, r, rad, light.Spec{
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
					Pointer:         lightPtr(),
					TipFlare:        lightMode == light.Sweep,
				})
			}
			if focus > 0.01 {
				stroke := func(distance, width float32, color sty.Color) {
					box := ui.Rect{X: r.X - distance, Y: r.Y - distance, W: r.W + 2*distance, H: r.H + 2*distance}
					p.Border(box, color, width, rad+distance)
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
	cardFollow := follow.CardLimits(cfg.dragFollow, cfg.pressGrow)
	cardFollow.Gain = func() float32 {
		lvl := feedback.None
		if cfg.interactive {
			lvl = feedback.Medium
		}
		return feedback.Resolve(feedback.Read(cfg.feedbackSource), lvl, lvl, cfg.interactive, c.Preferences()).Gain
	}
	follow.Apply(c, el, el, cardFollow)
	return Card{Element: el}
}

// ThemedPane is the reactive card material: it resolves the active theme's
// backdrop blur and card fill from p.Theme() on each paint, so theme changes
// update in place without rebuilding the element:
//
//	ui.Column().Style(sty.Radius(14)).Material(card.ThemedPane()).Draw(card.ThemedEdge(nil))
func ThemedPane() ui.Material {
	return face.ThemedPane(func(t theme.Theme) (float32, sty.Color) { return t.Blur, t.Card })
}

// ThemedEdge returns a reactive card finish that resolves its tokens from
// p.Theme() on each paint. If radius is nil, it uses the card's default radius
// (t.Radius * 1.4).
func ThemedEdge(radius func(theme.Theme) float32) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		t := theme.FromUI(p.Theme())
		rad := t.Radius * 1.4
		if radius != nil {
			rad = radius(t)
		}
		Edge(t, rad)(p, r)
	}
}

// Pane is the card's material for a fixed theme snapshot. Prefer ThemedPane
// when the element should follow theme changes in place.
func Pane(t theme.Theme) ui.Material {
	if t.Blur <= 0 {
		return nil
	}
	return face.Pane(t.Blur, t.Card)
}

// Edge returns the card's finish for a fixed theme snapshot and radius. Prefer
// ThemedEdge when the element should follow theme changes in place.
func Edge(t theme.Theme, radius float32) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		face.PanelEdge(p, r, corner.Uniform(radius), t, true, light.PointerState{})
	}
}

type glowBoxer interface {
	GlowBox(p *ui.Painter, box ui.Rect, radius float32) (ui.Rect, float32)
}

// sections builds the card's header, content and footer, with the padding the
// stylesheet gives each: the card holds no horizontal padding of its own, so the
// footer's fill and hairline run its full width.
func sections(readTheme func() theme.Theme, el ui.Element, cfg config, spacing float32) {
	el.Style(sty.Gap(spacing), sty.Overflow(sty.Clip), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	hasStaticHeader := cfg.action != nil
	if !hasStaticHeader && cfg.title == nil && cfg.content == nil && cfg.footer == nil && cfg.description == nil {
		return
	}
	hasHeaderText := func() bool {
		return (cfg.title != nil && cfg.title() != "") || (cfg.description != nil && cfg.description() != "")
	}
	switch {
	case !hasStaticHeader && cfg.content == nil && cfg.footer == nil:
		el.Style(sty.When(hasHeaderText, sty.Padding(spacing, 0)))
	case cfg.footer != nil:
		el.Style(sty.Padding(spacing, 0, 0, 0))
	default:
		el.Style(sty.Padding(spacing, 0, spacing, 0))
	}
	el.Children(func() {
		if hasStaticHeader {
			header(readTheme, cfg, spacing)
		} else if cfg.title != nil || cfg.description != nil {
			ui.Show(hasHeaderText, func() { header(readTheme, cfg, spacing) })
		}
		if cfg.content != nil {
			ui.Column().Style(sty.Padding(0, spacing, 0, spacing)).Children(cfg.content)
		}
		if cfg.footer != nil {
			ui.Row().Style(sty.Align(sty.Center), sty.Gap(8), sty.Padding(spacing), sty.Dynamic(func() sty.Attr {
				t := readTheme()
				return sty.Of(sty.BorderWidth(t.Hairline, 0, 0, 0), sty.BorderColor(t.Border), sty.Background(t.Muted.Alpha(0.5)))
			})).Children(cfg.footer)
		}
	})
}

// header builds the title and description, with the action beside them.
func header(readTheme func() theme.Theme, cfg config, spacing float32) {
	size := float32(16) // text-base
	if cfg.small {
		size = 14
	}
	titles := func() {
		if cfg.title != nil {
			ui.Show(func() bool { return cfg.title() != "" }, func() {
				ui.Text(cfg.title).Style(sty.FontSize(size), sty.FontWeight(500), sty.LineHeight(1.35), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
			})
		}
		if cfg.description != nil {
			ui.Show(func() bool { return cfg.description() != "" }, func() {
				ui.Text(cfg.description).Style(sty.FontSize(14), sty.LineHeight(1.4), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
			})
		}
	}
	ui.Column().Style(sty.Padding(0, spacing, 0, spacing), sty.Gap(4)).Children(func() {
		if cfg.action == nil {
			titles()
			return
		}
		ui.Row().Style(sty.Align(sty.Start), sty.Gap(spacing)).Children(func() {
			ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.Gap(2)).Children(titles)
			cfg.action()
		})
	})
}
