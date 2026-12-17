// Package button draws Solid Glass's button for mygo's native UI: one
// component for the seven variants and eight sizes of the design system, built
// on ui.ButtonBase so the pointer, the keyboard, the focus and assistive
// technology behave as mygo's own button does.
//
//	b := button.New(c, "Save", button.Primary, button.MD)
//	if b.Clicked() {
//		app.save()
//	}
//
// Options are given to New, before the button is built, so the look is
// applied once and the content is laid out once. A button without a visible
// label is an icon button; name it, for screen readers and for tooltips:
//
//	button.New(c, "", button.Icon, button.Name("Delete"), button.Leading(trash)).
//		Tooltip("Delete")
//
// The returned Button is a ui.Element, so everything mygo styles an element
// with — Padding, Grow, OnClick, Label — still applies to it. Pressed, it grows
// a little, its label and icons with it; pressed and moved, it follows the
// pointer, leaning and stretching, and wears a soft light where the pointer is.
// It settles when let go.
package button

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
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
//	button.New(c, "Save", button.Primary, button.LG)
func (v Variant) apply(cfg *config) { cfg.variant = v }

// apply makes a Size an Option.
func (s Size) apply(cfg *config) { cfg.size = s }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Disabled disables the button: it takes neither clicks nor the focus, and
// mygo draws it at half opacity, as the design system does.
func Disabled(disabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = disabled })
}

// Loading puts the button in a busy state: it disables clicks and focus, and
// shows a spinner before the label (or in place of the icon on an icon button).
func Loading(loading bool) Option {
	return optionFunc(func(cfg *config) { cfg.loading = loading })
}

// LoadingLabel replaces the button's label while Loading(true) is active.
// An empty string keeps the button's regular label.
func LoadingLabel(label string) Option {
	return optionFunc(func(cfg *config) { cfg.loadingLabel = label })
}

// Name is the name screen readers give a button, for one shown as an icon
// alone. A button with text is named by it.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Tooltip is the tip beside the button while the pointer rests on it.
func Tooltip(text string) Option {
	return optionFunc(func(cfg *config) { cfg.tooltip = text })
}

// Leading puts an icon before the label, and narrows the padding on that side
// as the design system does. It is how an icon button shows its icon too.
func Leading(icon *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.leading = icon })
}

// Trailing puts an icon after the label.
func Trailing(icon *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.trailing = icon })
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

// OnClick runs fn after the view finishes building, as Element.OnClick does.
func OnClick(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onClick = fn })
}

// Edge scales the lines along the button's edges — the light along the top, the
// shade along the bottom and the hairline just inside them — from 0, a flat
// face, to 1, the design system's. The stylesheet draws them at full strength;
// a quieter edge suits a button on a busy backdrop.
//
//	button.New(c, "Save", button.Primary, button.Edge(0.75))
func Edge(strength float32) Option {
	return optionFunc(func(cfg *config) { cfg.edge = max(strength, 0) })
}

// EdgeEnds sets how much light an edge keeps toward its ends. The default, 1,
// draws the stylesheet's uniform line. A value of 0.45 keeps 45% at the ends,
// and 0 fades the line out there.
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
// only needed to take a button back from another face.
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the button's face with mygo's glass plugin instead of the
// stylesheet's pane: what is behind the button shows through, frosted and bent
// along its edges as through a lens, with the variant's color as the glass's
// tint. Sizes, type, icons, states and accessibility are the same; the lines of
// light and the hairline are the plugin's then, so Edge and EdgeEnds have no
// effect.
//
//	button.New(c, "Save", button.Primary, button.MD, button.Liquid(true))
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the button's face with goglass's own Liquid Glass, the reference
// implementation's optics: clear refracting glass tinted by the variant.
//
//	button.New(c, "Save", button.Primary, button.MD, button.Lens(true))
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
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
//	button.New(c, "Save", button.Primary, button.LiquidWith(func(t theme.Theme, v button.Variant, hovered bool) ui.Material {
//		return liquid.Material{Style: liquid.Clear, Specular: true, Interactive: true}
//	}))
func LiquidWith(face LiquidFace) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.liquidFace = face
	})
}

// LiquidFace builds a Liquid button's material.
type LiquidFace func(t theme.Theme, v Variant, hovered bool) ui.Material

// Strong lights a Glass button one step brighter: the button of a group that
// asks to be pressed. It has no effect on the other variants.
func Strong(strong bool) Option {
	return optionFunc(func(cfg *config) { cfg.strong = strong })
}

// Circle rounds a button into a circle: its corners take half its height, so an
// icon button — square already — becomes a round one. Sizes, variants and faces
// are unchanged, and the radius follows the size. A button with a label wider
// than it is tall takes the same radius as a pill rather than a circle.
//
//	button.New(c, "", button.IconLG, button.Name("Add"), button.Leading(plus), button.Circle(true))
func Circle(circle bool) Option {
	return optionFunc(func(cfg *config) { cfg.circle = circle })
}

// Pill rounds a button into a capsule: its corners take half its height, and a
// labeled button gets extra horizontal padding so text and icons sit comfortably
// inside the semicircular ends. On an icon button it produces a circle, matching
// Circle(true).
//
//	button.New(c, "Continue", button.Primary, button.MD, button.Pill(true))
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
	variant      Variant
	size         Size
	label        string
	name         string
	tooltip      string
	disabled     bool
	loading      bool
	loadingLabel string
	strong       bool
	leading      *ui.SVG
	trailing     *ui.SVG
	iconSize     float32
	content      func()
	onClick      func()
	edge         float32
	edgeEnds     float32
	pressScale   float32
	circle       bool
	pill         bool
	skin         skin
	liquidFace   LiquidFace
}

// Button is a built button. It is a ui.Element, so its state reads as any
// element's: Clicked, Hovered, Focused and the rest.
type Button struct {
	ui.Element
	contentRow ui.Element
	cfg        config
	c          *ui.Context
	radius     float32
	tint       ui.Color
}

// CornerRadius returns the button's resolved corner radius in DIPs.
func (b Button) CornerRadius() float32 {
	return b.radius
}

// SurfaceTint returns the color of the button's current face.
func (b Button) SurfaceTint() ui.Color {
	return b.tint
}

// ContentOpacity fades the label, icons and custom content of a built
// button together without changing its layout, surface or focus target.
func (b Button) ContentOpacity(alpha float32) {
	if b.contentRow.Valid() {
		b.contentRow.Opacity(motion.Clamp01(alpha))
	}
}

// ReplaceSurface paints a temporary face below the button's existing content.
// It leaves the label, layout, focus and input on the original element.
func (b Button) ReplaceSurface(paint func(*ui.Painter, ui.Rect)) {
	if paint != nil {
		b.Element.NoShadow().Draw(nil).Material(buttonSurface(paint))
	}
}

type buttonSurface func(*ui.Painter, ui.Rect)

func (s buttonSurface) PaintMaterial(p *ui.Painter, box ui.Rect, _ [4]float32) {
	s(p, box)
}

// New builds a button showing label, with opts applied in order.
// Use c.Key(id) before construction when the button needs a stable key.
func New(c *ui.Context, label string, opts ...Option) Button {
	cfg := config{
		variant: Primary, size: MD, label: label,
		edge: 1, edgeEnds: 1, pressScale: 1,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	b := Button{Element: ui.ButtonBase(c), cfg: cfg, c: c}
	if b.Valid() {
		t := theme.Resolve(c)
		m := metricsFor(cfg.size, t.ControlRadius)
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
		b.build(t, m)
	}
	return b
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
	c                  ui.Color
}

// style is what a button looks like in one frame: the paint of its face, its
// border, the light and shade along its edges, and the shadow it stands on.
type style struct {
	fill        ui.Color
	border      float32
	borderColor ui.Color
	ring        ui.Color
	text        ui.Color
	underline   bool
	insets      []face.Line
	shadows     []line
}

// glowInfo is the highlight a pressed button wears, and where it is.
type glowInfo struct {
	strength, x, y float32
}

// transition is how long a color of the button takes to reach its new value,
// as the design system's transition-all.
const transition = 150 * time.Millisecond

func (b *Button) build(t theme.Theme, m metrics) {
	el := b.Element
	inactive := b.cfg.disabled || b.cfg.loading
	el.Disabled(inactive).Busy(b.cfg.loading)
	focused := el.FocusVisible() && !inactive
	a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
	focus := el.AnimateTo("gg:focus", boolFloat(focused), a)
	on := el.AnimateTo("gg:on", boolFloat(!b.cfg.disabled), a)

	el.Shrink(0).
		Radius(m.radius).
		FocusRing(false).
		DimDisabled(false)
	if m.square {
		el.Size(m.height, m.height)
	} else {
		el.Height(m.height)
	}

	// The stylesheet fades a disabled button to half its opacity over the
	// transition; mygo dims it at once, so it is dimmed here instead.
	if on < 1 {
		el.Opacity(0.5 + 0.5*on)
	} else if b.cfg.loading {
		el.Opacity(0.82)
	}
	b.focusRing(el, t, m, focus)
	if b.cfg.name != "" {
		el.Label(b.cfg.name)
	} else if b.cfg.loading && m.square {
		name := b.cfg.loadingLabel
		if name == "" {
			name = b.cfg.label
		}
		if name == "" {
			name = "Loading"
		}
		el.Label(name)
	}
	if b.cfg.tooltip != "" {
		el.Tooltip(b.cfg.tooltip)
	}
	if b.cfg.onClick != nil {
		el.OnClick(b.cfg.onClick)
	}
	var g glowInfo
	if paneVariant(b.cfg.variant) && !inactive {
		button, held := el.PressedButton()
		g.strength, g.x, g.y = glow.Apply(el, held && button == 0)
	}
	var underline, interactiveMat bool
	if b.cfg.skin != skinSolid {
		underline, interactiveMat = b.paintLiquid(t, m, g)
	} else {
		underline = b.paintSolid(t, m, focused, a, g)
	}
	el.Children(func() { b.content(m, underline) })
	// Pressed, the button grows a little, the content with it; pressed and
	// moved, it follows the pointer too. A PressScale below 1 is the
	// button's own press feedback instead, and an interactive glass material
	// already grows on press, so neither is grown a second time.
	opts := follow.Options{}
	if (b.cfg.skin == skinSolid && b.cfg.pressScale < 1) || interactiveMat {
		opts.NoGrow = true
	}
	if !inactive {
		follow.Apply(b.c, el, el, opts)
	}
}

func (b *Button) paintSolid(t theme.Theme, m metrics, focused bool, a ui.Animation, g glowInfo) bool {
	el := b.Element
	hovered := el.Hovered()
	pressed := el.Pressed()

	// The press eases as the colors do: the button settles onto the page and
	// gathers its shadow over the transition, rather than jumping a DIP.
	press := el.AnimateTo("gg:press", boolFloat(pressed), a)
	s := b.style(t, hovered, press, focused)
	if b.cfg.edge != 1 {
		for i := range s.insets {
			s.insets[i].C = s.insets[i].C.Alpha(b.cfg.edge)
		}
	}

	s.fill = el.AnimateColor("gg:fill", s.fill, a)
	if blurs(b.cfg.variant) && t.ControlBlur <= 0 {
		s.fill = face.FlatFill(b.c, s.fill)
	}
	b.tint = s.fill
	s.borderColor = el.AnimateColor("gg:border", s.borderColor, a)
	el.TextColor(el.AnimateColor("gg:text", s.text, a))

	if blurs(b.cfg.variant) && t.ControlBlur > 0 {
		el.Material(glass.Blur{Radius: t.ControlBlur})
	}
	// Pressed, the button sits down on the page: it moves a DIP, and the
	// shadow under it gathers closer.
	if !b.c.Preferences().ReduceMotion {
		if press > 0 {
			el.Translate(0, press)
		}
		if b.cfg.pressScale < 1 {
			scale := motion.PressScale(el, "gg:press-scale", pressed, b.cfg.pressScale)
			if scale != 1 {
				el.Scale(scale, scale)
			}
		}
	}

	// A transparent border still takes its thickness: the focus ring recolors
	// it then without moving what is inside, as the stylesheet's does.
	if s.border > 0 {
		el.Border(s.border, ui.Transparent)
	}
	for _, l := range s.shadows {
		el.Shadow(l.x, l.y, l.blur, l.spread, l.c)
	}
	// The face is painted in Draw, which runs after the backdrop blur and
	// before the content, so the fill can stop inside the border and the
	// lines can lie over it in the order the stylesheet paints them.
	if s.fill.A > 0 || s.ring.A > 0 || len(s.insets) > 0 || s.border > 0 || s.borderColor.A > 0 {
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			face.Draw(p, r, m.radius, s.border, s.fill, s.borderColor, s.insets, b.cfg.edgeEnds)
			face.Ring(p, r, m.radius, t.Hairline, s.ring)
			if g.strength > 0.004 {
				inner := ui.Rect{
					X: r.X + s.border, Y: r.Y + s.border,
					W: max(r.W-2*s.border, 0), H: max(r.H-2*s.border, 0),
				}
				glow.Draw(p, inner, max(m.radius-s.border, 0), r.X+g.x, r.Y+g.y, g.strength, t.Dark)
			}
		})
	}

	return s.underline
}

func (b *Button) paintLiquid(t theme.Theme, m metrics, g glowInfo) (bool, bool) {
	el := b.Element
	look := b.liquidLook(t, el.Hovered())
	b.tint = look.fill
	switch mat := look.material.(type) {
	case glass.Glass:
		b.tint = mat.Tint
	case *glass.Glass:
		if mat != nil {
			b.tint = mat.Tint
		}
	case liquidglass.Material:
		b.tint = mat.Tint
	case *liquidglass.Material:
		if mat != nil {
			b.tint = mat.Tint
		}
	}
	el.TextColor(look.text)
	if look.material != nil {
		el.Material(look.material)
	}
	if look.fill.A > 0 {
		el.Background(look.fill)
	}
	for _, l := range look.shadows {
		el.Shadow(l.x, l.y, l.blur, l.spread, l.c)
	}
	if g.strength > 0.004 {
		// A pane that grows under a press reports its grown box, so the light
		// reaches its edge. Other panes keep the light on the element's box.
		f, grows := look.material.(glowBoxer)
		grows = grows && !b.c.Preferences().ReduceTransparency
		var box ui.Rect
		var radius float32
		if grows {
			box, radius = f.GlowBox(el, el.LayoutBounds(), m.radius)
			grows = box.W > 0 && box.H > 0
		}
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			if !grows {
				box, radius = r, m.radius
			}
			glow.Draw(p, box, radius, r.X+g.x, r.Y+g.y, g.strength, t.Dark)
		})
	}
	return look.underline, isInteractiveMaterial(look.material)
}

func isInteractiveMaterial(m ui.Material) bool {
	switch v := m.(type) {
	case glass.Glass:
		return v.Interactive
	case *glass.Glass:
		return v != nil && v.Interactive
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
	GlowBox(el ui.Element, box ui.Rect, radius float32) (ui.Rect, float32)
}

// liquid is the glass plugin's face of a variant: the glass itself, what is
// written on it, and the shadow it stands on.
type liquid struct {
	material  ui.Material
	fill      ui.Color
	text      ui.Color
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
		look.material = &glass.Glass{Tint: t.Primary, Interactive: true}
		look.text = t.PrimaryText
		look.shadows = []line{{0, 1, 2, 0, t.Contact}, {0, 8, 18, -9, t.Shade}}
	case Outline:
		look.material = &glass.Glass{Interactive: true}
		look.shadows = shade
	case Secondary:
		// A clearer pane tells a second action from the first.
		look.material = &glass.Glass{Clarity: 0.5, Interactive: true}
		look.shadows = shade
	case Destructive:
		// A light tint: the ink of the failure color on it stays legible,
		// where a deep tint would swallow it.
		look.material = &glass.Glass{Tint: t.Destructive.Alpha(0.12), Interactive: true}
		look.text = t.Destructive
	case Glass:
		g := &glass.Glass{Style: glass.Clear, Interactive: true}
		if b.cfg.strong {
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
		switch b.cfg.skin {
		case skinLens:
			m := liquidglass.Material{
				Style:       liquidglass.Clear,
				Refraction:  30,
				Bezel:       16,
				Specular:    true,
				Interactive: true,
			}
			switch b.cfg.variant {
			case Primary:
				m.Tint = t.Primary
			case Destructive:
				m.Tint = t.Destructive.Alpha(0.12)
			case Secondary:
				m.Refraction = 24
			case Glass:
				m.Refraction = 20
				if b.cfg.strong {
					m.Tint = theme.Solid(t.Foreground, 16)
				}
			}
			look.material = m
		case skinCustom:
			if b.cfg.liquidFace != nil {
				look.material = b.cfg.liquidFace(t, b.cfg.variant, hovered)
			}
		}
	}
	return look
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
func (b *Button) focusRing(el ui.Element, t theme.Theme, m metrics, focus float32) {
	if focus <= 0.01 {
		return
	}
	th := b.c.Theme()
	w := th.FocusRingWidth
	if w <= 0 {
		w = 2
	}
	offset := th.FocusRingOffset
	outer := t.FocusLine.Alpha(focus)
	gap := t.Background.Alpha(focus)
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		stroke := func(distance, width float32, color ui.Color) {
			box := ui.Rect{X: r.X - distance, Y: r.Y - distance, W: r.W + 2*distance, H: r.H + 2*distance}
			corner.Stroke(p, box, corner.Uniform(m.radius+distance), width, color)
		}
		stroke(offset+w, w, outer)
		if offset > 0 {
			stroke(offset, offset, gap)
		}
	})
}

// content builds the row inside the button: the leading icon, the label or the
// children given with Content, and the trailing icon.
func (b *Button) content(m metrics, underline bool) {
	padL, padR := m.padX, m.padX
	if b.cfg.leading != nil || b.cfg.loading {
		padL = m.padXIcon
	}
	if b.cfg.trailing != nil && !b.cfg.loading {
		padR = m.padXIcon
	}

	row := ui.Row(b.c).Gap(m.gap).AlignItems(ui.Center).Justify(ui.Center)
	b.contentRow = row
	if !m.square {
		row = row.Padding(0, padR, 0, padL)
	}
	label := b.cfg.label
	if b.cfg.loading && b.cfg.loadingLabel != "" {
		label = b.cfg.loadingLabel
	}
	row.Children(func() {
		if b.cfg.loading {
			motion.BusyIndicator(b.c).Size(m.icon, m.icon).AccessHidden(true)
			if m.square {
				return
			}
		} else if b.cfg.leading != nil {
			ui.Icon(b.c, b.cfg.leading).Size(m.icon, m.icon)
		}
		if b.cfg.content != nil {
			b.cfg.content()
		} else if label != "" {
			text := ui.Text(b.c, label).FontSize(m.font).FontWeight(500).SingleLine()
			if underline {
				text.Underline().UnderlineOffset(4)
			}
		}
		if b.cfg.trailing != nil && !b.cfg.loading {
			ui.Icon(b.c, b.cfg.trailing).Size(m.icon, m.icon)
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
		case b.cfg.strong && hovered:
			tint = 22
		case b.cfg.strong:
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
func destructiveHairline(t theme.Theme, focused bool) ui.Color {
	if focused {
		return theme.Solid(t.Destructive, 40)
	}
	return theme.Solid(t.Destructive, 16)
}
