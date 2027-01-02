// Package button draws Solid Glass's button for mygo's native UI: one
// component for the seven variants and eight sizes of the design system, built
// on ui.ButtonBase so the pointer, the keyboard, the focus and assistive
// technology behave as mygo's own button does.
//
//	button.New("Save", button.Primary, button.MD, button.OnClick(app.save))
//
// Options are given to New, before the button is built, so the look is
// applied once and the content is laid out once. A button without a visible
// label is an icon button; name it, for screen readers and for tooltips:
//
//	button.New("", button.Icon, button.Name("Delete"), button.Leading(trash)).
//		Tooltip("Delete")
//
// The returned Button is a ui.Element, so everything mygo styles an element
// with — Style, OnClick, Label — still applies to it. Pressed, it grows
// a little, its label and icons with it; pressed and moved, it follows the
// pointer, leaning and stretching, and wears a soft light where the pointer is.
// It settles when let go.
package button

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	liquidglass "github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Variant selects a button's look.
type Variant int

const (
	// Primary is solid-glass's default: a solid pane the color of the ink,
	// lit along its top edge, shaded along its bottom one and standing on a
	// shadow. It lets through just enough of what is behind it for the line
	// of light to read brighter than the pane.
	Primary Variant = iota
	// Outline is clear glass in a hairline of the theme's border: the line
	// of light is drawn just inside it, the fill stops short of it, so the
	// page does not show between the two.
	Outline
	// Secondary is outline in a fainter hairline, for a second action.
	Secondary
	// Ghost has no face at all until the pointer is over it, and then a
	// quiet tint: a button in a toolbar, or one that follows a link.
	Ghost
	// Destructive is glass tinted the color of failure, its hairline and
	// its line of light mixed from that color.
	Destructive
	// Glass is the bare control pane: no border, the hairline drawn as a
	// shadow, the rim lit. Strong lights it a step brighter, for the one
	// button of a group that asks to be pressed.
	Glass
	// Link is text alone, in the ink's color, underlined under the pointer.
	Link
)

// Variants lists every variant, as solid-glass's docs show them.
var Variants = []Variant{Primary, Outline, Secondary, Ghost, Destructive, Glass, Link}

func (v Variant) String() string {
	switch v {
	case Primary:
		return "primary"
	case Outline:
		return "outline"
	case Secondary:
		return "secondary"
	case Ghost:
		return "ghost"
	case Destructive:
		return "destructive"
	case Glass:
		return "glass"
	case Link:
		return "link"
	}
	return "variant(" + strconv.Itoa(int(v)) + ")"
}

// Size selects a button's height, type and padding.
type Size int

const (
	// XS is 24 DIPs tall with 12 DIP text.
	XS Size = iota
	// SM is 28 DIPs tall with 12.8 DIP text.
	SM
	// MD is 32 DIPs tall with 14 DIP text: the default.
	MD
	// LG is 36 DIPs tall with 14 DIP text.
	LG
	// Icon is a 32 by 32 DIP button.
	Icon
	// IconXS is a 24 by 24 DIP button.
	IconXS
	// IconSM is a 28 by 28 DIP button.
	IconSM
	// IconLG is a 36 by 36 DIP button.
	IconLG
)

// Sizes lists the sizes of a button with a label.
var Sizes = []Size{XS, SM, MD, LG}

// IconSizes lists the sizes of a button shown as an icon alone.
var IconSizes = []Size{IconXS, IconSM, Icon, IconLG}

func (s Size) String() string {
	switch s {
	case XS:
		return "xs"
	case SM:
		return "sm"
	case MD:
		return "md"
	case LG:
		return "lg"
	case Icon:
		return "icon"
	case IconXS:
		return "icon-xs"
	case IconSM:
		return "icon-sm"
	case IconLG:
		return "icon-lg"
	}
	return "size(" + strconv.Itoa(int(s)) + ")"
}

// Option configures a button before New builds it.
type Option interface{ apply(*config) }

// Variant and Size are options themselves, so a button reads as the design
// system writes it:
//
//	button.New("Save", button.Primary, button.LG)
func (v Variant) apply(cfg *config) { cfg.variant = v }

// apply makes a Size an Option.
func (s Size) apply(cfg *config) { cfg.size = s }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Disabled disables the button: it takes neither clicks nor the focus, and
// mygo draws it at half opacity, as the design system does.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(cfg *config) {
		cfg.disabled = values.Bool(disabled)
		cfg.dynamicDisabled = values.Dynamic(disabled)
	})
}

// Loading puts the button in a busy state: it disables clicks and focus, and
// shows a spinner before the label (or in place of the icon on an icon button).
func Loading[V ui.BoolValue](loading V) Option {
	return optionFunc(func(cfg *config) { cfg.loading = values.Bool(loading) })
}

// LoadingLabel replaces the button's label while Loading(true) is active.
// An empty string keeps the button's regular label.
// LoadingLabel replaces the button's label while Loading is true. Supports
// reactive ui.StringValue.
func LoadingLabel[V ui.StringValue](label V) Option {
	return optionFunc(func(cfg *config) { cfg.loadingLabel = values.String(label) })
}

// Name is the name screen readers give a button, for one shown as an icon
// alone. A button with text is named by it.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Tooltip is the tip beside the button while the pointer rests on it. Supports
// reactive ui.StringValue.
func Tooltip[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) { cfg.tooltip = values.String(text) })
}

// Leading puts an icon before the label, and narrows the padding on that side
// as the design system does. It is how an icon button shows its icon too.
func Leading(ic *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.leading = ic; cfg.leadingSpec = icon.Spec{} })
}

// LeadingIcon puts a unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon)
// before the label. PulsoIcon and SFOnHover specs automatically animate when
// the button is hovered.
func LeadingIcon(spec icon.Spec) Option {
	return optionFunc(func(cfg *config) { cfg.leadingSpec = spec })
}

// Trailing puts an icon after the label.
func Trailing(ic *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.trailing = ic; cfg.trailingSpec = icon.Spec{} })
}

// TrailingIcon puts a unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon)
// after the label.
func TrailingIcon(spec icon.Spec) Option {
	return optionFunc(func(cfg *config) { cfg.trailingSpec = spec })
}

// IconSize overrides the size of the button's icons, in DIPs: a size of the
// design system gives them 12, 14 or 16 DIPs.
func IconSize(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.iconSize = dips })
}

// Content replaces the label with children of your own, such as a spinner and
// a label side by side. It is built in the button's row, between the leading
// and the trailing icon.
func Content(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.content = build })
}

// OnClick runs fn when the user activates the button.
func OnClick(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onClick = fn })
}

// Edge scales the lines along the button's edges — the light along the top, the
// shade along the bottom and the hairline just inside them — from 0, a flat
// face, to 1, the design system's. The stylesheet draws them at full strength;
// a quieter edge suits a button on a busy backdrop.
//
//	button.New("Save", button.Primary, button.Edge(0.75))
func Edge(strength float32) Option {
	return optionFunc(func(cfg *config) { cfg.edge = max(strength, 0) })
}

// EdgeEnds sets how much light a Solid edge keeps toward its ends.
// By default the light follows the contour. An explicit value selects
// the linear profile, from faded ends (0) to a uniform line (1).
func EdgeEnds(brightness float32) Option {
	return optionFunc(func(cfg *config) { cfg.edgeEnds = min(max(brightness, 0), 1) })
}

// PressScale shrinks the button while it is pressed, by this factor, in place
// of the press growth every button has: 1, the default, keeps that growth; 0.97
// shrinks it by 3% as it settles, which reads as weight under the finger. The
// shrink eases with the press.
//
// It has no effect on a Liquid button, whose pane already grows when pressed.
func PressScale(scale float32) Option {
	return optionFunc(func(cfg *config) {
		if scale > 0 && scale < 1 {
			cfg.pressScale = scale
			return
		}
		cfg.pressScale = 1
	})
}

// Solid draws the button's face as the stylesheet does: a pane of clear glass
// or ink with its hairline and lines of light. It is the default, so it is
// only needed to take a button back from another face. Supports reactive
// ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the button's face with mygo's glass plugin instead of the
// stylesheet's pane: what is behind the button shows through, frosted and bent
// along its edges as through a lens, with the variant's color as the glass's
// tint. Sizes, type, icons, states and accessibility are the same; the lines of
// light and the hairline are the plugin's then, so Edge and EdgeEnds have no
// effect. Supports reactive ui.BoolValue.
//
//	button.New("Save", button.Primary, button.MD, button.Liquid(true))
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the button's face with goglass's own Liquid Glass, the reference
// implementation's optics: clear refracting glass tinted by the variant.
// Supports reactive ui.BoolValue.
//
//	button.New("Save", button.Primary, button.MD, button.Lens(true))
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Surface controls backdrop sampling on this button's face. Inside a glass
// container, built-in panes default to SurfaceAuto. Ghost and Link
// remain pane-free. SurfaceFlat also suppresses custom materials.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(c *config) { c.surface = read })
}

// Skin selects the button's surface material family (Solid, Liquid, or Lens)
// and updates it in place without rebuilding the button when given a reactive
// theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidFace builds the material a Liquid button's pane is drawn with, for the
// variant and the state being built. It lets a caller put another glass on the
// button, as goglass's liquid package does, without changing the button's
// sizes, type, icons, focus or accessibility.
//
// It is called for the variants that draw a pane — Primary, Outline,
// Secondary, Destructive and Glass — and its material replaces the glass
// plugin's. Ghost and Link draw no pane and are left as they are.
//
//	button.New("Save", button.Primary, button.LiquidWith(func(t theme.Theme, v button.Variant, hovered bool) ui.Material {
//		return liquid.Material{Style: liquid.Clear, Specular: true, Interactive: true}
//	}))
func LiquidWith(face LiquidFace) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.liquidFace = face
	})
}

// LiquidFace builds a Liquid button's material.
type LiquidFace func(t theme.Theme, v Variant, hovered bool) ui.Material

// Strong lights a Glass button one step brighter: the button of a group that
// asks to be pressed. It has no effect on the other variants. Supports reactive
// ui.BoolValue.
func Strong[V ui.BoolValue](strong V) Option {
	return optionFunc(func(cfg *config) { cfg.strong = values.Bool(strong) })
}

// Circle rounds a button into a circle: its corners take half its height, so an
// icon button — square already — becomes a round one. Sizes, variants and faces
// are unchanged, and the radius follows the size. A button with a label wider
// than it is tall takes the same radius as a pill rather than a circle.
//
//	button.New("", button.IconLG, button.Name("Add"), button.Leading(plus), button.Circle(true))
func Circle(circle bool) Option {
	return optionFunc(func(cfg *config) { cfg.circle = circle })
}

// Pill rounds a button into a capsule: its corners take half its height, and a
// labeled button gets extra horizontal padding so text and icons sit comfortably
// inside the semicircular ends. On an icon button it produces a circle, matching
// Circle(true).
//
//	button.New("Continue", button.Primary, button.MD, button.Pill(true))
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
	variant         Variant
	size            Size
	label           func() string
	name            string
	tooltip         func() string
	disabled        func() bool
	dynamicDisabled bool
	loading         func() bool
	loadingLabel    func() string
	strong          func() bool
	leading         *ui.SVG
	trailing        *ui.SVG
	leadingSpec     icon.Spec
	trailingSpec    icon.Spec
	iconSize        float32
	content         func()
	onClick         func()
	edge            float32
	edgeEnds        float32
	pressScale      float32
	circle          bool
	pill            bool
	skin            skin
	skinFunc        func() theme.Skin
	surface         func() theme.SurfaceMode
	liquidFace      LiquidFace
	feedbackSource  feedback.Source
}

func (cfg config) resolveSkin() skin {
	if cfg.skinFunc != nil {
		switch cfg.skinFunc() {
		case theme.SkinLiquid:
			return skinLiquid
		case theme.SkinLens:
			return skinLens
		default:
			return skinSolid
		}
	}
	return cfg.skin
}

func (cfg config) isStrong() bool {
	if cfg.strong != nil {
		return cfg.strong()
	}
	return false
}

func (cfg config) getLoadingLabel() string {
	if cfg.loadingLabel != nil {
		return cfg.loadingLabel()
	}
	return ""
}

// Button is a built button. It is a ui.Element, so its state reads as any
// element's through OnClick, OnHover, Focused and other methods.
type Button struct {
	ui.Element
	contentRow ui.Element
	cfg        config
	c          *ui.Context
	radius     float32
	readTheme  func() theme.Theme
	tint       func() sty.Color
	tintTrack  func() sty.Color
	ink        func() sty.Color
	opacity    *ui.Signal[float32]
	surface    *surface
}

type surface struct {
	custom  *ui.Signal[bool]
	paint   func(*ui.Painter, ui.Rect)
	restore ui.Material
	draw    func(*ui.Painter, ui.Rect)
}

// CornerRadius returns the button's resolved corner radius in DIPs.
func (b Button) CornerRadius() float32 {
	if b.readTheme != nil {
		return b.radiusFor(ui.Untrack(b.readTheme))
	}
	return b.radius
}

// TrackCornerRadius returns a reactive reader for the button's corner radius.
func (b Button) TrackCornerRadius() func() float32 {
	return func() float32 {
		if b.readTheme != nil {
			return b.radiusFor(b.readTheme())
		}
		return b.radius
	}
}

// SurfaceTint returns the color of the button's current face.
func (b Button) SurfaceTint() sty.Color {
	if b.tint == nil {
		return sty.Color{}
	}
	return b.tint()
}

// TrackSurfaceTint returns a reactive reader for the button's current face color.
func (b Button) TrackSurfaceTint() func() sty.Color {
	return func() sty.Color {
		if b.tintTrack != nil {
			return b.tintTrack()
		}
		return b.SurfaceTint()
	}
}

// ContentOpacity fades the label, icons and custom content of a built
// button together without changing its layout, surface or focus target.
func (b Button) ContentOpacity(alpha float32) {
	if b.opacity != nil {
		b.opacity.Set(motion.Clamp01(alpha))
	}
}

// ReplaceSurface paints a morph under the content. A nil painter restores
// the original material and its state-dependent drawing.
func (b Button) ReplaceSurface(paint func(*ui.Painter, ui.Rect)) {
	if !b.Valid() {
		return
	}
	s := b.surface
	s.paint = paint
	if paint == nil {
		if s.custom.Peek() {
			s.custom.Set(false)
			b.Material(s.restore).Draw(s.draw)
		}
	} else if !s.custom.Peek() {
		s.custom.Set(true)
		b.Draw(nil).Material(buttonSurface(func(p *ui.Painter, r ui.Rect) {
			if s.paint != nil {
				s.paint(p, r)
			}
		}))
	}
	b.Repaint()
}

type buttonSurface func(*ui.Painter, ui.Rect)

func (s buttonSurface) PaintMaterial(p *ui.Painter, box ui.Rect, _ [4]float32) {
	s(p, box)
}

// New builds a button showing label, with opts applied in order.
func New[V ui.StringValue](label V, opts ...Option) Button {
	c := ui.Current()

	cfg := config{
		variant: Primary, size: MD, label: values.String(label), disabled: values.Bool(false), loading: values.Bool(false),
		edge: 1, edgeEnds: -1, pressScale: 1,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := theme.Track(c)
	b := Button{Element: ui.ButtonBase(), cfg: cfg, c: c, readTheme: readTheme, opacity: ui.NewSignal(float32(1)), surface: &surface{custom: ui.NewSignal(false)}}
	if b.Valid() {
		m := metricsFor(cfg.size, ui.Untrack(b.readTheme).ControlRadius)
		if cfg.iconSize > 0 {
			m.icon = cfg.iconSize
		}
		if cfg.pill {
			m.radius = m.height / 2
			if !m.square {
				m.padX, m.padXIcon = pillPaddingFor(cfg.size)
			}
		} else if cfg.circle {
			m.radius = m.height / 2
		}
		b.radius = m.radius
		b.build(m)
	}
	return b
}

func (b *Button) radiusFor(t theme.Theme) float32 {
	m := metricsFor(b.cfg.size, t.ControlRadius)
	if b.cfg.pill || b.cfg.circle {
		return m.height / 2
	}
	return m.radius
}

// blurs reports whether a variant is glass in front of what is behind it:
// every look but the barren ones has a backdrop filter.
func blurs(v Variant) bool {
	switch v {
	case Ghost, Link, Destructive:
		return false
	}
	return true
}

// metrics are the distances a size is laid out by, in DIPs.
type metrics struct {
	height              float32
	padX, padXIcon, gap float32
	font, icon, radius  float32
	square              bool
}

func metricsFor(s Size, radius float32) metrics {
	switch s {
	case XS:
		return metrics{height: 24, padX: 8, padXIcon: 6, gap: 4, font: 12, icon: 12, radius: radius * 0.75}
	case SM:
		return metrics{height: 28, padX: 10, padXIcon: 6, gap: 4, font: 12.8, icon: 14, radius: radius * 0.75}
	case LG:
		return metrics{height: 36, padX: 10, padXIcon: 8, gap: 6, font: 14, icon: 16, radius: radius}
	case Icon:
		return metrics{height: 32, gap: 6, font: 14, icon: 16, radius: radius, square: true}
	case IconXS:
		return metrics{height: 24, gap: 4, font: 12, icon: 12, radius: radius * 0.75, square: true}
	case IconSM:
		return metrics{height: 28, gap: 4, font: 12.8, icon: 16, radius: radius * 0.75, square: true}
	case IconLG:
		return metrics{height: 36, gap: 6, font: 14, icon: 16, radius: radius, square: true}
	}
	return metrics{height: 32, padX: 10, padXIcon: 8, gap: 6, font: 14, icon: 16, radius: radius}
}

func pillPaddingFor(s Size) (padX, padXIcon float32) {
	switch s {
	case XS:
		return 11, 8
	case SM:
		return 13, 9
	case LG:
		return 17, 13
	default: // MD
		return 15, 11
	}
}

// boolFloat is 1 where b is true, 0 where it is false, for an animation.
func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// line is an outer shadow of the button.
type line struct {
	x, y, blur, spread float32
	c                  sty.Color
}

// style is what a button looks like in one frame: the paint of its face, its
// border, the light and shade along its edges, and the shadow it stands on.
type style struct {
	fill        sty.Color
	border      float32
	borderColor sty.Color
	ring        sty.Color
	text        sty.Color
	underline   bool
	insets      []face.Line
	shadows     []line
}

const transition = 150 * time.Millisecond

func shadows(lines []line) sty.Attr {
	if len(lines) == 0 {
		return sty.Attr{}
	}
	layers := make([]sty.BoxShadow, len(lines))
	for i, l := range lines {
		layers[i] = sty.BoxShadow{X: l.x, Y: l.y, Blur: l.blur, Spread: l.spread, Color: l.c}
	}
	return sty.Shadow(layers[0], layers[1:]...)
}

func (b *Button) build(m metrics) {
	el := b.Element
	readTheme := b.readTheme
	inactive := func() bool { return b.cfg.disabled() || b.cfg.loading() }
	el.Disabled(inactive).Busy(b.cfg.loading).FocusRing(false).DimDisabled(false)
	el.Style(sty.Shrink(0), sty.Radius(func() float32 { return b.radiusFor(readTheme()) }), sty.Height(m.height))
	if m.square {
		el.Style(sty.Width(m.height))
	}
	focused := func() bool { return el.FocusVisible() && !inactive() }
	a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
	focus := ui.AnimateTo(func() float32 { return boolFloat(focused()) }, motion.Color)
	on := func() float32 { return boolFloat(!b.cfg.disabled()) }
	if b.cfg.dynamicDisabled {
		on = ui.AnimateTo(on, motion.Color).Get
	}
	el.Style(sty.Opacity(func() float32 {
		if opacity := on(); opacity < 1 {
			return .5 + .5*opacity
		}
		if b.cfg.loading() {
			return .82
		}
		return 1
	}))
	b.focusRing(el, focus)
	if b.cfg.name != "" {
		el.Label(b.cfg.name)
	} else if m.square {
		el.Label(func() string {
			if b.cfg.loading() {
				if lbl := b.cfg.getLoadingLabel(); lbl != "" {
					return lbl
				}
				if b.cfg.label() == "" {
					return "Loading"
				}
			}
			return b.cfg.label()
		})
	}
	if b.cfg.tooltip != nil {
		el.Tooltip(b.cfg.tooltip)
	}
	if b.cfg.onClick != nil {
		el.OnClick(b.cfg.onClick)
	}
	rawHover := ui.NewSignal(false)
	el.OnHover(rawHover.Set)
	resolvedFeedback := ui.NewMemo(func() feedback.Result {
		return b.cfg.resolveFeedback(b.c, !inactive())
	})
	var getGlow func() glow.Sample
	opts := follow.Options{
		Gain: func() float32 { return resolvedFeedback.Get().Gain },
	}
	if paneVariant(b.cfg.variant) {
		var sx, sy func() float32
		getGlow, sx, sy = b.trackButtonHover(el, rawHover, resolvedFeedback)
		opts.ScaleX, opts.ScaleY = sx, sy
	}
	var hover ui.Reader[bool] = rawHover
	if b.cfg.feedbackSource != nil {
		hover = ui.NewMemo(func() bool {
			return rawHover.Get() && resolvedFeedback.Get().Hover != feedback.None
		})
	}
	var flat func() bool
	if paneVariant(b.cfg.variant) {
		flat = face.FlatSurface(b.c, b.cfg.surface, face.GlassAncestor(b.c), b.cfg.skin == skinCustom)
	}
	switch {
	case b.cfg.skinFunc != nil || flat != nil:
		b.paintDynamic(readTheme, hover, focused, a, getGlow, &opts, flat)
	case b.cfg.skin == skinSolid:
		b.paintSolid(readTheme, hover, focused, a, getGlow, &opts)
		opts.NoGrow = b.cfg.pressScale < 1
	default:
		opts.NoGrow = b.paintLiquid(readTheme, hover, getGlow)
	}
	el.Children(func() { b.content(m, hover, flat) })
	follow.Apply(b.c, el, el, opts)
}

func (b *Button) drawSolid(p *ui.Painter, r ui.Rect, t theme.Theme, radius float32, s style, fill, edge sty.Color) {
	if b.cfg.edgeEnds < 0 && b.cfg.edge > 0 {
		face.Control(p, r, radius, s.border, fill, edge, s.insets, t)
		face.ControlRing(p, r, radius, t, s.ring)
		return
	}
	// Keep explicit edge profiles, including a completely flat face.
	face.Draw(p, r, radius, s.border, fill, edge, s.insets, max(0, b.cfg.edgeEnds))
	face.Ring(p, r, radius, t.Hairline, s.ring)
}

func (b *Button) paintSolid(readTheme func() theme.Theme, hover ui.Reader[bool], focused func() bool, a ui.Animation, getGlow func() glow.Sample, opts *follow.Options) {
	el := b.Element
	pressed := ui.NewSignal(false)
	el.OnPress(pressed.Set)
	press := ui.AnimateTo(func() float32 { return boolFloat(pressed.Get()) }, a)
	look := func() style { return b.style(readTheme(), hover.Get(), press.Get(), focused()) }
	fill := ui.AnimateColorTo(func() sty.Color { return look().fill }, a)
	border := ui.AnimateColorTo(func() sty.Color { return look().borderColor }, a)
	ink := ui.AnimateColorTo(func() sty.Color { return look().text }, a)
	b.tint = fill.Peek
	b.tintTrack = fill.Get
	b.ink = ink.Get
	el.Style(sty.TextColor(b.ink),
		sty.Dynamic(func() sty.Attr {
			if b.surface.custom.Get() {
				return sty.Shadow(sty.BoxShadow{})
			}
			return shadows(look().shadows)
		}))
	if blurs(b.cfg.variant) {
		var prevBlur float32
		hasSetBlur := false
		ui.Effect(func() {
			blur := readTheme().ControlBlur
			if hasSetBlur && blur == prevBlur {
				return
			}
			prevBlur = blur
			if blur > 0 {
				b.surface.restore = glass.Blur{Radius: blur}
				hasSetBlur = true
				if !b.surface.custom.Peek() {
					el.Material(b.surface.restore)
				}
				return
			}
			b.surface.restore = nil
			if hasSetBlur && !b.surface.custom.Peek() {
				el.Material(nil)
			}
			hasSetBlur = true
		})
	}
	opts.OffsetY = press.Get
	if b.cfg.pressScale < 1 {
		shrink := ui.AnimateTo(func() float32 {
			if pressed.Get() {
				return b.cfg.pressScale
			}
			return 1
		}, motion.Press)
		opts.Scale = shrink.Get
	}
	el.Style(sty.Dynamic(func() sty.Attr {
		if width := b.style(readTheme(), false, 0, false).border; width > 0 {
			return sty.Of(sty.BorderWidth(width), sty.BorderColor(sty.Transparent))
		}
		return sty.Attr{}
	}))
	ui.Effect(func() {
		fill.Get()
		border.Get()
		press.Get()
		b.repaintSurface()
	})
	b.surface.draw = func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		rad := b.radiusFor(t)
		s := b.style(t, hover.Peek(), press.Peek(), focused())
		if b.cfg.edge != 1 {
			for i := range s.insets {
				s.insets[i].C = s.insets[i].C.Alpha(b.cfg.edge)
			}
		}
		color := fill.Peek()
		if blurs(b.cfg.variant) && t.ControlBlur <= 0 {
			if p.Preferences().ReduceTransparency {
				bg := p.Theme().Background
				bg.A = 255
				color = color.Over(bg)
			}
		}
		b.drawSolid(p, r, t, rad, s, color, border.Peek())
		if getGlow != nil {
			gs := getGlow()
			if gs.Strength > 0.004 {
				inner := ui.Rect{X: r.X + s.border, Y: r.Y + s.border, W: max(r.W-2*s.border, 0), H: max(r.H-2*s.border, 0)}
				gs.X += r.X
				gs.Y += r.Y
				radIn := max(rad-s.border, 0)
				glow.DrawSample(p, inner, [4]float32{radIn, radIn, radIn, radIn}, gs, t.Dark)
			}
		}
	}
	el.Draw(b.surface.draw)
}

func (b *Button) paintLiquid(readTheme func() theme.Theme, hover ui.Reader[bool], getGlow func() glow.Sample) bool {
	el := b.Element
	b.tint = func() sty.Color {
		return b.materialTint(b.surface.restore, ui.Untrack(readTheme), hover.Peek())
	}
	b.tintTrack = func() sty.Color {
		t := readTheme()
		over := false
		if b.cfg.skin == skinCustom {
			over = hover.Get()
		}
		if b.cfg.skin == skinLens && paneVariant(b.cfg.variant) {
			return b.lensTint(t)
		}
		look := b.liquidLook(t, over)
		return b.materialTint(look.material, t, over)
	}
	var lensBase *liquidglass.Material
	if b.cfg.skin == skinLens && paneVariant(b.cfg.variant) {
		m := b.lensMaterial(ui.Untrack(readTheme)).WithInteraction()
		lensBase = &m
	}
	ui.Effect(func() {
		t := readTheme()
		if lensBase != nil {
			m := *lensBase
			m.Tint = b.lensTint(t)
			b.surface.restore = m
			if !b.surface.custom.Peek() {
				el.Material(b.surface.restore)
			}
			return
		}
		over := false
		if b.cfg.skin == skinCustom {
			over = hover.Get()
		}
		b.surface.restore = liquidglass.PreserveInteraction(b.liquidLook(t, over).material, b.surface.restore)
		if !b.surface.custom.Peek() {
			el.Material(b.surface.restore)
		}
	})
	b.ink = func() sty.Color { return b.liquidLook(readTheme(), false).text }
	el.Style(
		sty.TextColor(b.ink),
		sty.Dynamic(func() sty.Attr {
			if b.surface.custom.Get() {
				return sty.Shadow(sty.BoxShadow{})
			}
			return shadows(b.liquidLook(readTheme(), false).shadows)
		}),
	)
	if b.cfg.variant == Ghost {
		el.Style(sty.Background(func() sty.Color {
			if hover.Get() {
				return readTheme().Muted
			}
			return sty.Color{}
		}))
	}
	if getGlow != nil {
		b.surface.draw = func(p *ui.Painter, r ui.Rect) {
			gs := getGlow()
			if gs.Strength <= .004 {
				return
			}
			t := ui.Untrack(readTheme)
			box, radius := r, b.radiusFor(t)
			if f, ok := b.surface.restore.(glowBoxer); ok && !p.Preferences().ReduceTransparency {
				box, radius = f.GlowBox(p, r, radius)
			}
			gs.X += r.X
			gs.Y += r.Y
			glow.DrawSample(p, box, [4]float32{radius, radius, radius, radius}, gs, t.Dark)
		}
		el.Draw(b.surface.draw)
	}
	return isInteractiveMaterial(b.surface.restore)
}

func (b *Button) repaintSurface() {
	b.Repaint()
	if !b.surface.custom.Peek() && b.surface.restore == nil && b.contentRow.Valid() {
		// Invalidate the group via the private row, leaving the caller's
		// material and drawing callbacks on the button untouched.
		b.contentRow.Draw(nil)
	}
}

func (b *Button) paintDynamic(readTheme func() theme.Theme, hover ui.Reader[bool], focused func() bool, a ui.Animation, getGlow func() glow.Sample, opts *follow.Options, flat func() bool) {
	isFlat := func() bool { return flat != nil && flat() }
	useFill := func() bool { return isFlat() || b.cfg.resolveSkin() == skinSolid }
	el := b.Element
	pressed := ui.NewSignal(false)
	el.OnPress(pressed.Set)
	press := ui.AnimateTo(func() float32 { return boolFloat(pressed.Get()) }, a)
	look := func() style { return b.style(readTheme(), hover.Get(), press.Get(), focused()) }
	fill := ui.AnimateColorTo(func() sty.Color { return look().fill }, a)
	border := ui.AnimateColorTo(func() sty.Color { return look().borderColor }, a)
	ink := ui.AnimateColorTo(func() sty.Color { return look().text }, a)
	b.tint = func() sty.Color {
		if ui.Untrack(useFill) {
			return fill.Peek()
		}
		return b.materialTint(b.surface.restore, ui.Untrack(readTheme), hover.Peek())
	}
	b.tintTrack = func() sty.Color {
		if useFill() {
			return fill.Get()
		}
		t := readTheme()
		if b.cfg.resolveSkin() == skinLens && paneVariant(b.cfg.variant) {
			return b.lensTint(t)
		}
		over := b.cfg.resolveSkin() == skinCustom && hover.Get()
		lk := b.liquidLook(t, over)
		return b.materialTint(lk.material, t, over)
	}

	var lastBlur float32
	hasLastBlur := false
	ui.Effect(func() {
		t := readTheme()
		sk := b.cfg.resolveSkin()
		b.cfg.isStrong()
		if sk == skinSolid || isFlat() {
			blur := float32(0)
			if !isFlat() && blurs(b.cfg.variant) {
				blur = t.ControlBlur
			}
			if hasLastBlur && lastBlur == blur {
				return
			}
			lastBlur, hasLastBlur = blur, true
			if blur > 0 {
				b.surface.restore = glass.Blur{Radius: blur}
			} else {
				b.surface.restore = nil
			}
			if !b.surface.custom.Peek() {
				el.Material(b.surface.restore)
			}
			el.Repaint()
			return
		}
		hasLastBlur = false
		over := sk == skinCustom && hover.Get()
		next := b.liquidLook(t, over).material
		// Built-in materials grow independently of follow.Apply. Keep the
		// original glass finish when feedback or spatial motion is disabled.
		if sk != skinCustom && opts.Gain() == 0 {
			switch m := next.(type) {
			case face.Liquid:
				m.Interactive = false
				next = m
			case liquidglass.Material:
				m.Interactive = false
				next = m
			}
		}
		b.surface.restore = liquidglass.PreserveInteraction(next, b.surface.restore)
		if !b.surface.custom.Peek() {
			el.Material(b.surface.restore)
		}
		el.Repaint()
	})

	opts.OffsetY = func() float32 {
		if useFill() {
			return press.Get()
		}
		return 0
	}
	if b.cfg.pressScale < 1 {
		shrink := ui.AnimateTo(func() float32 {
			if useFill() && pressed.Get() {
				return b.cfg.pressScale
			}
			return 1
		}, motion.Press)
		opts.Scale = shrink.Get
	}
	b.ink = func() sty.Color {
		if useFill() {
			return ink.Get()
		}
		return b.liquidLook(readTheme(), false).text
	}
	el.Style(
		sty.TextColor(b.ink),
		sty.Dynamic(func() sty.Attr {
			if b.surface.custom.Get() || isFlat() {
				return sty.Shadow(sty.BoxShadow{})
			}
			if b.cfg.resolveSkin() == skinSolid {
				return shadows(look().shadows)
			}
			return shadows(b.liquidLook(readTheme(), false).shadows)
		}),
		sty.Dynamic(func() sty.Attr {
			if b.cfg.resolveSkin() == skinSolid {
				if width := b.style(readTheme(), false, 0, false).border; width > 0 {
					return sty.Of(sty.BorderWidth(width), sty.BorderColor(sty.Transparent))
				}
			}
			return sty.Of(sty.BorderWidth(0), sty.BorderColor(sty.Transparent))
		}),
	)
	if b.cfg.variant == Ghost {
		el.Style(sty.Background(func() sty.Color {
			if b.cfg.resolveSkin() != skinSolid && hover.Get() {
				return readTheme().Muted
			}
			return sty.Color{}
		}))
	}
	ui.Effect(func() {
		fill.Get()
		border.Get()
		press.Get()
		b.cfg.resolveSkin()
		isFlat()
		b.repaintSurface()
	})
	b.surface.draw = func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		rad := b.radiusFor(t)
		if ui.Untrack(isFlat) {
			edge := border.Peek()
			if b.cfg.variant == Glass {
				edge = t.Edge
			}
			face.FlatSurfaceFill(p, r, rad, t, fill.Peek(), edge)
			return
		}
		if ui.Untrack(b.cfg.resolveSkin) == skinSolid {
			s := b.style(t, hover.Peek(), press.Peek(), focused())
			if b.cfg.edge != 1 {
				for i := range s.insets {
					s.insets[i].C = s.insets[i].C.Alpha(b.cfg.edge)
				}
			}
			color := fill.Peek()
			if blurs(b.cfg.variant) && t.ControlBlur <= 0 && p.Preferences().ReduceTransparency {
				bg := p.Theme().Background
				bg.A = 255
				color = color.Over(bg)
			}
			b.drawSolid(p, r, t, rad, s, color, border.Peek())
			if getGlow != nil {
				gs := getGlow()
				if gs.Strength > 0.004 {
					inner := ui.Rect{X: r.X + s.border, Y: r.Y + s.border, W: max(r.W-2*s.border, 0), H: max(r.H-2*s.border, 0)}
					gs.X += r.X
					gs.Y += r.Y
					radIn := max(rad-s.border, 0)
					glow.DrawSample(p, inner, [4]float32{radIn, radIn, radIn, radIn}, gs, t.Dark)
				}
			}
			return
		}
		if getGlow != nil {
			gs := getGlow()
			if gs.Strength <= .004 {
				return
			}
			box, radius := r, rad
			if f, ok := b.surface.restore.(glowBoxer); ok && !p.Preferences().ReduceTransparency {
				box, radius = f.GlowBox(p, r, radius)
			}
			gs.X += r.X
			gs.Y += r.Y
			glow.DrawSample(p, box, [4]float32{radius, radius, radius, radius}, gs, t.Dark)
		}
	}
	el.Draw(b.surface.draw)
	opts.NoGrowFunc = func() bool {
		return b.cfg.pressScale < 1 || isInteractiveMaterial(b.surface.restore)
	}
}

func isInteractiveMaterial(m ui.Material) bool {
	if g, ok := face.GlassValue(m); ok {
		return g.Interactive
	}
	switch v := m.(type) {
	case liquidglass.Material:
		return v.Interactive
	case *liquidglass.Material:
		return v != nil && v.Interactive
	}
	return false
}

// glowBoxer is a pane that grows as it is pressed and can report the box it is
// painted in. A button's press light follows it, so the light reaches the
// grown pane's edge instead of stopping at the element's layout box.
type glowBoxer interface {
	GlowBox(p *ui.Painter, box ui.Rect, radius float32) (ui.Rect, float32)
}

// liquid is the glass plugin's face of a variant: the glass itself, what is
// written on it, and the shadow it stands on.
type liquid struct {
	material  ui.Material
	fill      sty.Color
	text      sty.Color
	underline bool
	shadows   []line
}

// liquidLook is what the glass plugin's face of a variant is. The variants
// without a pane keep the stylesheet's look, which is no pane at all.
func (b *Button) liquidLook(t theme.Theme, hovered bool) liquid {
	look := liquid{text: t.Foreground}
	shade := []line{{0, 1, 2, 0, t.Contact}}
	switch b.cfg.variant {
	case Primary:
		look.material = face.Liquid{Tint: t.Primary, Interactive: true}
		look.text = t.PrimaryText
		look.shadows = []line{{0, 1, 2, 0, t.Contact}, {0, 8, 18, -9, t.Shade}}
	case Outline:
		look.material = face.Liquid{Interactive: true}
		look.shadows = shade
	case Secondary:
		// A clearer pane tells a second action from the first.
		look.material = face.Liquid{Clarity: 0.5, Interactive: true}
		look.shadows = shade
	case Destructive:
		// A light tint: the ink of the failure color on it stays legible,
		// where a deep tint would swallow it.
		look.material = face.Liquid{Tint: t.Destructive.Alpha(0.12), Interactive: true}
		look.text = t.Destructive
	case Glass:
		g := face.Liquid{Style: glass.Clear, Interactive: true}
		if b.cfg.isStrong() {
			g.Tint = theme.Solid(t.Foreground, 16)
		}
		look.material = g
	case Ghost:
		if hovered {
			look.fill = t.Muted
		}
	case Link:
		look.text = t.Primary
		look.underline = hovered
	}
	if paneVariant(b.cfg.variant) {
		switch b.cfg.resolveSkin() {
		case skinLens:
			look.material = b.lensMaterial(t).WithInteraction()
		case skinCustom:
			if b.cfg.liquidFace != nil {
				look.material = b.cfg.liquidFace(t, b.cfg.variant, hovered)
			}
		}
	}
	return look
}

func (b *Button) lensMaterial(t theme.Theme) liquidglass.Material {
	m := liquidglass.Material{
		Style:       liquidglass.Clear,
		Refraction:  30,
		Bezel:       16,
		Specular:    true,
		Interactive: true,
		Tint:        b.lensTint(t),
	}
	switch b.cfg.variant {
	case Secondary:
		m.Refraction = 24
	case Glass:
		m.Refraction = 20
	}
	return m
}

func (b *Button) lensTint(t theme.Theme) sty.Color {
	switch b.cfg.variant {
	case Primary:
		return t.Primary
	case Destructive:
		return t.Destructive.Alpha(0.12)
	case Glass:
		if b.cfg.isStrong() {
			return theme.Solid(t.Foreground, 16)
		}
	}
	return sty.Color{}
}

// paneVariant reports whether v draws a pane of glass in the Liquid face.
func paneVariant(v Variant) bool {
	switch v {
	case Primary, Outline, Secondary, Destructive, Glass:
		return true
	}
	return false
}

// focusRing draws the focus ring, eased from 0 to 1 as the stylesheet's
// transition fades its box-shadow: mygo's own ring comes and goes at once, so
// the button draws one with the theme's width and offset.
func (b *Button) materialTint(m ui.Material, t theme.Theme, hovered bool) sty.Color {
	if g, ok := face.GlassValue(m); ok {
		return g.Tint
	}
	switch mat := m.(type) {
	case liquidglass.Material:
		return mat.Tint
	case *liquidglass.Material:
		if mat != nil {
			return mat.Tint
		}
	}
	return b.liquidLook(t, hovered).fill
}

func (b *Button) focusRing(el ui.Element, focus *ui.Animated) {
	ui.Effect(func() { focus.Get(); el.Repaint() })
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		alpha := focus.Peek()
		if alpha <= .01 {
			return
		}
		th := p.Theme()
		t := ui.Untrack(b.readTheme)
		rad := b.radiusFor(t)
		w := th.FocusRingWidth
		if w <= 0 {
			w = 2
		}
		offset := th.FocusRingOffset
		stroke := func(distance, width float32, color sty.Color) {
			box := ui.Rect{X: r.X - distance, Y: r.Y - distance, W: r.W + 2*distance, H: r.H + 2*distance}
			corner.Stroke(p, box, corner.Uniform(rad+distance), width, color)
		}
		stroke(offset+w, w, t.FocusLine.Alpha(alpha))
		if offset > 0 {
			stroke(offset, offset, t.Background.Alpha(alpha))
		}
	})
}

func (b *Button) content(m metrics, hover ui.Reader[bool], flat func() bool) {
	var row ui.Element
	if b.cfg.content != nil && paneVariant(b.cfg.variant) {
		row = face.SurfaceColumn(theme.TrackUI(b.c), face.GlassAncestor(b.c), func() bool {
			if flat != nil && flat() {
				return false
			}
			return b.cfg.resolveSkin() != skinSolid || (blurs(b.cfg.variant) && b.readTheme().ControlBlur > 0)
		}).Style(sty.Direction(sty.Horizontal))
	} else {
		row = ui.Row()
	}
	row.Style(sty.Gap(m.gap), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Opacity(b.opacity.Get))
	b.contentRow = row
	leadSpec := icon.Resolve(b.cfg.leadingSpec, b.cfg.leading)
	trailSpec := icon.Resolve(b.cfg.trailingSpec, b.cfg.trailing)
	if !m.square {
		row.Style(sty.Dynamic(func() sty.Attr {
			left, right := m.padX, m.padX
			if leadSpec.IsSet() || b.cfg.loading() {
				left = m.padXIcon
			}
			if trailSpec.IsSet() && !b.cfg.loading() {
				right = m.padXIcon
			}
			return sty.Padding(0, right, 0, left)
		}))
	}
	mountIcon := func(spec icon.Spec) {
		spec.Mount(icon.MountOptions{
			Size:     m.icon,
			Color:    b.ink,
			Hovered:  hover.Get,
			Feedback: b.cfg.feedbackSource,
		})
	}
	row.Children(func() {
		ui.Show(b.cfg.loading, func() { motion.BusyIndicator(b.c).Style(sty.Width(m.icon), sty.Height(m.icon)).AccessHidden(true) }, func() {
			if leadSpec.IsSet() {
				mountIcon(leadSpec)
			}
		})
		content := func() {
			if b.cfg.content != nil {
				b.cfg.content()
			} else {
				label := func() string {
					if b.cfg.loading() {
						if lbl := b.cfg.getLoadingLabel(); lbl != "" {
							return lbl
						}
					}
					return b.cfg.label()
				}
				ui.Show(func() bool { return label() != "" }, func() {
					text := ui.Text(label).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.SingleLine(true))
					if b.cfg.variant == Link {
						text.Style(sty.Underline(hover.Get), sty.UnderlineOffset(4))
					}
				})
			}
			if trailSpec.IsSet() {
				ui.Show(func() bool { return !b.cfg.loading() }, func() { mountIcon(trailSpec) })
			}
		}
		if m.square {
			ui.Show(func() bool { return !b.cfg.loading() }, content)
		} else {
			content()
		}
	})
}

// style is the button's look in the given state, following the rules of the
// design system's stylesheet: the finish is at the edge, the face stays flat,
// and every variant that is not the ink is a pane of clear glass.
func (b *Button) style(t theme.Theme, hovered bool, press float32, focused bool) style {
	clear := style{
		fill:   t.Control,
		border: t.Hairline,
		text:   t.Foreground,
	}

	switch b.cfg.variant {
	case Outline, Secondary:
		clear.borderColor = t.Border
		if b.cfg.variant == Secondary {
			clear.borderColor = t.Edge
		}
		clear.insets = []face.Line{{Y: t.Hairline, C: t.ControlRim}}
		clear.shadows = []line{{0, 1, 2 - press, 0, t.Contact}}
		if hovered {
			clear.fill = theme.Solid(t.Foreground, 12)
		}
		if focused {
			clear.borderColor = t.Ring
		}
		return clear

	case Ghost:
		// The stylesheet keeps a transparent border on every button, so the
		// focus ring recolors it without moving what is inside.
		s := style{border: t.Hairline, text: t.Foreground}
		if hovered {
			s.fill = t.Muted
		}
		if focused {
			s.borderColor = t.Ring
		}
		return s

	case Destructive:
		solid := float32(10)
		if t.Dark {
			solid = 20
		}
		if hovered {
			solid += 10
		}
		return style{
			fill:        theme.Solid(t.Destructive, solid),
			border:      t.Hairline,
			borderColor: destructiveHairline(t, focused),
			text:        t.Destructive,
			insets:      []face.Line{{Y: t.Hairline, C: theme.Solid(t.Destructive, 30)}},
		}

	case Glass:
		s := style{
			fill:    t.Control,
			text:    t.Foreground,
			ring:    t.Edge,
			insets:  []face.Line{{Y: t.Hairline, C: t.Rim}},
			shadows: []line{{0, 1, 2 - press, 0, t.Contact}},
		}
		// Under the pointer the pane becomes a tint of the ink: a step
		// brighter on the one button of a group that asks to be pressed.
		tint := float32(0)
		switch {
		case b.cfg.isStrong() && hovered:
			tint = 22
		case b.cfg.isStrong():
			tint = 16
		case hovered:
			tint = 12
		}
		if tint > 0 {
			s.fill = theme.Solid(t.Foreground, tint)
		}
		return s

	case Link:
		s := style{border: t.Hairline, text: t.Primary, underline: hovered}
		if focused {
			s.borderColor = t.Ring
		}
		return s

	default: // Primary
		s := style{
			fill:        t.PrimaryFill(hovered),
			border:      t.Hairline,
			borderColor: t.PrimaryHairline(),
			text:        t.PrimaryText,
			insets: []face.Line{
				{Y: t.Hairline, C: t.PrimaryRim},
				{Y: -t.Hairline, C: t.PrimaryUnder},
				{Spread: t.Hairline, C: t.PrimaryInner},
			},
		}
		// Pressed, it sits down on the page: the shadow under it gathers
		// closer and the shade it stands on fades as it lands.
		s.shadows = []line{
			{0, 1, 2 - press, 0, t.Contact},
			{0, 8, 18, -9, t.Shade.Alpha(1 - press)},
		}
		if focused {
			s.borderColor = t.Ring
		}
		return s
	}
}

// destructiveHairline mixes the failure color into the hairline, as the design
// system does, and lets the focus ring take it over while the focus is visible.
func destructiveHairline(t theme.Theme, focused bool) sty.Color {
	if focused {
		return theme.Solid(t.Destructive, 40)
	}
	return theme.Solid(t.Destructive, 16)
}
