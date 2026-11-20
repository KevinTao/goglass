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
// with — Padding, Grow, OnClick, Label — still applies to it.
package button

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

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

// EdgeEnds tapers a line along an edge toward its ends: 1 draws it flat, as the
// stylesheet does, 0 fades it out entirely at the ends, and the default 0.55
// keeps 55% of its light there. Light gathers in the middle of a pane's edge as
// its rounded corners turn away from it, and a flat line across a wide button
// reads as a drawn stroke rather than as light.
func EdgeEnds(brightness float32) Option {
	return optionFunc(func(cfg *config) { cfg.edgeEnds = min(max(brightness, 0), 1) })
}

// PressScale shrinks the button while it is pressed, by this factor: 1, the
// default, leaves its size to the stylesheet; 0.97 shrinks it by 3% as it
// settles, which reads as weight under the finger. The shrink eases with the
// press.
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

// Liquid draws the button's face with mygo's glass plugin instead of the
// stylesheet's pane: what is behind the button shows through, frosted and bent
// along its edges as through a lens, with the variant's color as the glass's
// tint. Sizes, type, icons, states and accessibility are the same; the lines of
// light and the hairline are the plugin's then, so Edge and EdgeEnds have no
// effect.
//
//	button.New(c, "Save", button.Primary, button.MD, button.Liquid(true))
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) { cfg.liquid = liquid })
}

// Strong lights a Glass button one step brighter: the button of a group that
// asks to be pressed. It has no effect on the other variants.
func Strong(strong bool) Option {
	return optionFunc(func(cfg *config) { cfg.strong = strong })
}

type config struct {
	variant    Variant
	size       Size
	label      string
	name       string
	tooltip    string
	disabled   bool
	strong     bool
	leading    *ui.SVG
	trailing   *ui.SVG
	iconSize   float32
	content    func()
	onClick    func()
	edge       float32
	edgeEnds   float32
	pressScale float32
	liquid     bool
}

// Button is a built button. It is a ui.Element, so its state reads as any
// element's: Clicked, Hovered, Focused and the rest.
type Button struct {
	ui.Element
	cfg config
	c   *ui.Context
}

// New builds a button showing label, with opts applied in order.
//
// A button that is glass in front of what is behind it is wrapped in one box
// more: the wrapper paints the backdrop blur as its material, and the button
// on it paints the tint, the border and the line of light, in that order, as
// the stylesheet composes backdrop-filter and box-shadow. Every element is in
// the flow, so a child never paints over the text its parent's row holds.
func New(c *ui.Context, label string, opts ...Option) Button {
	cfg := config{
		variant: Primary, size: MD, label: label,
		edge: 1, edgeEnds: defaultEdgeEnds, pressScale: 1,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	m := metricsFor(cfg.size)
	if cfg.iconSize > 0 {
		m.icon = cfg.iconSize
	}

	b := Button{cfg: cfg, c: c}
	if cfg.liquid {
		b.Element = ui.ButtonBase(c)
		if b.Element.Valid() {
			b.paintLiquid(t, m)
		}
		return b
	}

	blurred := blurs(cfg.variant) && t.ControlBlur > 0
	if blurred {
		wrap := ui.Box(c).Shrink(0).Radius(m.radius).
			Material(glass.Blur{Radius: t.ControlBlur})
		// The wrapper is the button's size, whatever the row it sits in
		// stretches its children to.
		if m.square {
			wrap = wrap.Size(m.height, m.height)
		} else {
			wrap = wrap.Height(m.height)
		}
		wrap.Children(func() {
			b.Element = ui.ButtonBase(c)
			if b.Element.Valid() {
				b.paint(t, m)
			}
		})
		return b
	}

	b.Element = ui.ButtonBase(c)
	if b.Element.Valid() {
		b.paint(t, m)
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

func metricsFor(s Size) metrics {
	switch s {
	case XS:
		return metrics{height: 24, padX: 8, padXIcon: 6, gap: 4, font: 12, icon: 12, radius: 8.4}
	case SM:
		return metrics{height: 28, padX: 10, padXIcon: 6, gap: 4, font: 12.8, icon: 14, radius: 8.4}
	case LG:
		return metrics{height: 36, padX: 10, padXIcon: 8, gap: 6, font: 14, icon: 16, radius: 11.2}
	case Icon:
		return metrics{height: 32, gap: 6, font: 14, icon: 16, radius: 11.2, square: true}
	case IconXS:
		return metrics{height: 24, gap: 4, font: 12, icon: 12, radius: 8.4, square: true}
	case IconSM:
		return metrics{height: 28, gap: 4, font: 12.8, icon: 16, radius: 8.4, square: true}
	case IconLG:
		return metrics{height: 36, gap: 6, font: 14, icon: 16, radius: 11.2, square: true}
	}
	return metrics{height: 32, padX: 10, padXIcon: 8, gap: 6, font: 14, icon: 16, radius: 11.2}
}

// boolFloat is 1 where b is true, 0 where it is false, for an animation.
func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// line is one inner or outer shadow of the button's box.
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
	text        ui.Color
	underline   bool
	insets      []line
	shadows     []line
}

// transition is how long a color of the button takes to reach its new value,
// as the design system's transition-all.
const transition = 150 * time.Millisecond

// defaultEdgeEnds is how much of a line's light the ends of an edge keep: the
// stylesheet's line is flat, and this is the design's intention read into a
// wider control.
const defaultEdgeEnds = 0.45

// edgeSpan is the share of an edge the light's falloff climbs across, centered:
// 0.7 leaves the outer 15% at the ends' level and gathers the light in the
// middle 70% of the edge, rather than ramping from corner to corner.
const edgeSpan float32 = 0.7

func (b *Button) paint(t theme.Theme, m metrics) {
	el := b.Element
	hovered := el.Hovered()
	pressed := el.Pressed() && !b.cfg.disabled
	focused := el.FocusVisible()
	// The press eases as the colors do: the button settles onto the page and
	// gathers its shadow over the transition, rather than jumping a DIP.
	press := el.AnimateTo("gg:press", boolFloat(pressed), ui.Animation{Duration: transition, Ease: ui.EaseOut})
	s := b.style(t, hovered, press, focused)
	if b.cfg.edge != 1 {
		for i := range s.insets {
			s.insets[i].c = s.insets[i].c.Alpha(b.cfg.edge)
		}
	}

	a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
	s.fill = el.AnimateColor("gg:fill", s.fill, a)
	s.borderColor = el.AnimateColor("gg:border", s.borderColor, a)
	s.text = el.AnimateColor("gg:text", s.text, a)

	focus := el.AnimateTo("gg:focus", boolFloat(focused), a)
	on := el.AnimateTo("gg:on", boolFloat(!b.cfg.disabled), a)

	el.Shrink(0).
		Radius(m.radius).
		TextColor(s.text).
		FocusRing(false).
		DimDisabled(false)
	if m.square {
		el.Size(m.height, m.height)
	} else {
		el.Height(m.height)
	}
	if b.cfg.disabled {
		el.Disabled(true)
	}
	// The stylesheet fades a disabled button to half its opacity over the
	// transition; mygo dims it at once, so it is dimmed here instead.
	if on < 1 {
		el.Opacity(0.5 + 0.5*on)
	}
	b.focusRing(el, t, m, focus)
	if b.cfg.name != "" {
		el.Label(b.cfg.name)
	}
	if b.cfg.tooltip != "" {
		el.Tooltip(b.cfg.tooltip)
	}
	if b.cfg.onClick != nil {
		el.OnClick(b.cfg.onClick)
	}
	// Pressed, the button sits down on the page: it moves a DIP, and the
	// shadow under it gathers closer.
	if press > 0 {
		el.Translate(0, press)
		if b.cfg.pressScale < 1 {
			scale := 1 - (1-b.cfg.pressScale)*press
			el.Scale(scale, scale)
		}
	}

	// A transparent border still takes its DIP: the focus ring recolors it
	// then without moving what is inside, as the stylesheet's does.
	if s.border > 0 {
		el.Border(s.border, ui.Transparent)
	}
	for _, l := range s.shadows {
		el.Shadow(l.x, l.y, l.blur, l.spread, l.c)
	}
	// The face is painted in Draw, which runs after the backdrop blur and
	// before the content, so the fill can stop inside the border and the
	// lines can lie over it in the order the stylesheet paints them.
	if s.fill.A > 0 || len(s.insets) > 0 || s.border > 0 || s.borderColor.A > 0 {
		face := s
		el.Draw(func(p *ui.Painter, r ui.Rect) { b.face(p, r, m, face, b.cfg.edgeEnds) })
	}

	// The content is the button's child: built inside Children, the context's
	// parent is the button itself.
	el.Children(func() { b.content(m, s.underline) })
}

// paintLiquid builds the button on a pane of the glass plugin's Liquid Glass,
// keeping the layout and behavior of the stylesheet's button: the material is
// the face, so the fill, the border and the inner lines are the plugin's, and
// only the outer shadow and the text color are the design system's.
func (b *Button) paintLiquid(t theme.Theme, m metrics) {
	el := b.Element
	look := b.liquidLook(t, el.Hovered())

	a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
	focus := el.AnimateTo("gg:focus", boolFloat(el.FocusVisible()), a)
	on := el.AnimateTo("gg:on", boolFloat(!b.cfg.disabled), a)

	el.Shrink(0).
		Radius(m.radius).
		TextColor(look.text).
		FocusRing(false).
		DimDisabled(false)
	if m.square {
		el.Size(m.height, m.height)
	} else {
		el.Height(m.height)
	}
	if b.cfg.disabled {
		el.Disabled(true)
	}
	// The stylesheet fades a disabled button to half its opacity over the
	// transition; mygo dims it at once, so it is dimmed here instead.
	if on < 1 {
		el.Opacity(0.5 + 0.5*on)
	}
	b.focusRing(el, t, m, focus)
	if b.cfg.name != "" {
		el.Label(b.cfg.name)
	}
	if b.cfg.tooltip != "" {
		el.Tooltip(b.cfg.tooltip)
	}
	if b.cfg.onClick != nil {
		el.OnClick(b.cfg.onClick)
	}
	if look.glass != nil {
		el.Material(*look.glass)
	}
	if look.fill.A > 0 {
		el.Background(look.fill)
	}
	for _, l := range look.shadows {
		el.Shadow(l.x, l.y, l.blur, l.spread, l.c)
	}
	if look.underline {
		el.Children(func() { b.liquidLabel(m, true) })
		return
	}
	el.Children(func() { b.content(m, false) })
}

// liquidLabel is the content of a liquid Link: the label underlined.
func (b *Button) liquidLabel(m metrics, underline bool) {
	text := ui.Text(b.c, b.cfg.label).FontSize(m.font).FontWeight(500).SingleLine()
	if underline {
		text.Underline().UnderlineOffset(4)
	}
}

// liquid is the glass plugin's face of a variant: the glass itself, what is
// written on it, and the shadow it stands on.
type liquid struct {
	glass     *glass.Glass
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
		look.glass = &glass.Glass{Tint: t.Primary, Interactive: true}
		look.text = t.PrimaryText
		look.shadows = []line{{0, 1, 2, 0, t.Contact}, {0, 8, 18, -9, t.Shade}}
	case Outline:
		look.glass = &glass.Glass{Interactive: true}
		look.shadows = shade
	case Secondary:
		// A clearer pane tells a second action from the first.
		look.glass = &glass.Glass{Clarity: 0.5, Interactive: true}
		look.shadows = shade
	case Destructive:
		// A light tint: the ink of the failure color on it stays legible,
		// where a deep tint would swallow it.
		look.glass = &glass.Glass{Tint: t.Destructive.Alpha(0.12), Interactive: true}
		look.text = t.Destructive
	case Glass:
		look.glass = &glass.Glass{Style: glass.Clear, Interactive: true}
	case Ghost:
		if hovered {
			look.fill = t.Muted
		}
	case Link:
		look.text = t.Primary
		look.underline = hovered
	}
	return look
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
	d := th.FocusRingOffset + w
	color := t.Ring.Alpha(0.5 * focus)
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Stroke(ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d},
			color, m.radius+d, w)
	})
}

// face paints what the stylesheet paints with background-color, box-shadow
// and border, in its order: the fill (stopping at the padding box, as
// background-clip: padding-box has it), the lines of light and shade inside it,
// then the border over both.
func (b *Button) face(p *ui.Painter, r ui.Rect, m metrics, s style, ends float32) {
	bw := s.border
	inner := ui.Rect{
		X: r.X + bw, Y: r.Y + bw,
		W: max(r.W-2*bw, 0), H: max(r.H-2*bw, 0),
	}
	radius := max(m.radius-bw, 0)

	if s.fill.A > 0 {
		p.Fill(inner, s.fill, radius)
	}
	// As in CSS's box-shadow list, the first line is the topmost: paint them
	// from the last to the first.
	for i := len(s.insets) - 1; i >= 0; i-- {
		edgeLine(p, inner, radius, s.insets[i], ends)
	}
	if bw > 0 && s.borderColor.A > 0 {
		p.Stroke(r, s.borderColor, m.radius, bw)
	}
}

// edgeLine paints one of the stylesheet's inner shadows: "inset 0 1px 0" a line
// of light along the top, "inset 0 -1px 0" a line of shade along the bottom, and
// "inset 0 0 0 1px" a ring inside the edge. A line along an edge tapers toward
// its ends by ends, as light does where the pane's rounded corners turn away;
// 1 leaves it flat, as the stylesheet draws it.
func edgeLine(p *ui.Painter, r ui.Rect, radius float32, l line, ends float32) {
	if l.blur > 0 || l.c.A == 0 {
		return // the design system draws its inner lines without blur
	}
	if l.spread > 0 {
		p.Stroke(r, l.c, radius, l.spread)
	}
	if l.y == 0 {
		return
	}
	h := l.y
	if h < 0 {
		h = -h
	}
	band := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: h}
	if l.y < 0 {
		band.Y = r.Y + r.H - h
	}
	p.Clip(r, radius, func() {
		if ends >= 1 {
			p.Fill(band, l.c, 0)
			return
		}
		dim := l.c.Alpha(ends)
		outer := (1 - edgeSpan) / 2
		p.FillGradient(band, ui.LinearGradient{
			Angle: 90, // across the edge, left to right
			Stops: []ui.GradientStop{
				{Color: dim, At: 0},
				{Color: dim, At: outer},
				{Color: l.c, At: outer + edgeSpan/2},
				{Color: dim, At: 1 - outer},
				{Color: dim, At: 1},
			},
		}, 0)
	})
}

// content builds the row inside the button: the leading icon, the label or the
// children given with Content, and the trailing icon.
func (b *Button) content(m metrics, underline bool) {
	padL, padR := m.padX, m.padX
	if b.cfg.leading != nil {
		padL = m.padXIcon
	}
	if b.cfg.trailing != nil {
		padR = m.padXIcon
	}

	row := ui.Row(b.c).Gap(m.gap).AlignItems(ui.Center).Justify(ui.Center)
	if !m.square {
		row = row.Padding(0, padR, 0, padL)
	}
	row.Children(func() {
		if b.cfg.leading != nil {
			ui.Icon(b.c, b.cfg.leading).Size(m.icon, m.icon)
		}
		if b.cfg.content != nil {
			b.cfg.content()
		} else if b.cfg.label != "" {
			text := ui.Text(b.c, b.cfg.label).FontSize(m.font).FontWeight(500).SingleLine()
			if underline {
				text.Underline().UnderlineOffset(4)
			}
		}
		if b.cfg.trailing != nil {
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
		border: 1,
		text:   t.Foreground,
	}

	switch b.cfg.variant {
	case Outline:
		clear.borderColor = t.Border
		clear.insets = []line{{0, 1, 0, 0, t.ControlRim}}
		clear.shadows = []line{{0, 1, 2 - press, 0, t.Contact}}
		if hovered {
			clear.fill = theme.Solid(t.Foreground, 12)
		}
		if focused {
			clear.borderColor = t.Ring
		}
		return clear

	case Secondary:
		clear.borderColor = t.Edge
		clear.insets = []line{{0, 1, 0, 0, t.ControlRim}}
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
		s := style{border: 1, text: t.Foreground}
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
			border:      1,
			borderColor: destructiveHairline(t, focused),
			text:        t.Destructive,
			insets:      []line{{0, 1, 0, 0, theme.Solid(t.Destructive, 30)}},
		}

	case Glass:
		s := style{
			fill:    t.Control,
			text:    t.Foreground,
			insets:  []line{{0, 1, 0, 0, t.Rim}},
			shadows: []line{{0, 0, 0, 1, t.Edge}, {0, 1, 2 - press, 0, t.Contact}},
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
		s := style{border: 1, text: t.Primary, underline: hovered}
		if focused {
			s.borderColor = t.Ring
		}
		return s

	default: // Primary
		s := style{
			fill:        t.PrimaryFill(hovered),
			border:      1,
			borderColor: t.PrimaryHairline(),
			text:        t.PrimaryText,
			insets: []line{
				{0, 1, 0, 0, t.PrimaryRim},
				{0, -1, 0, 0, t.PrimaryUnder},
				{0, 0, 0, 1, t.PrimaryInner},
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
