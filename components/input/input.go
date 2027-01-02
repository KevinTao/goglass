// Package input draws Solid Glass's text field: a pane of clear glass to type
// on, with a line of light inside its top edge, a hairline round it, and, while
// it is being typed into, a brighter hairline where that was. The design system
// draws no ring round a focused field.
//
//	email := ui.NewSignal("")
//	input.New(email, input.Placeholder("you@example.com"), input.Name("Email"))
//	input.New(email, input.OnSubmit(send))
//
// Behaviour — the caret, selection, undo, input methods and the clipboard —
// comes from ui.TextInputBase, so a field behaves as mygo's own does. Pressed,
// it grows a little, its text with it; dragged, it follows the pointer a few
// DIPs and lights where it is, quietly enough that selecting text still reads as
// selecting text.
package input

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a field's height, type and padding.
type Size int

const (
	// SM is 28 DIPs tall with 12.8 DIP text.
	SM Size = iota
	// MD is 32 DIPs tall with 14 DIP text: the default.
	MD
	// LG is 36 DIPs tall with 14 DIP text.
	LG
)

// Sizes lists the sizes of a text field.
var Sizes = []Size{SM, MD, LG}

func (s Size) String() string {
	switch s {
	case SM:
		return "sm"
	case MD:
		return "md"
	case LG:
		return "lg"
	}
	return "size(" + strconv.Itoa(int(s)) + ")"
}

// apply makes a Size an Option.
func (s Size) apply(c *config) { c.size = s }

// Input is a built field. It is a ui.Element with a styled shell. Focused and
// TextSelection read the editor even when adornments are present.
type Input struct {
	ui.Element
	field *ui.TextInputElement
}

// Focused reports whether the field has keyboard focus.
func (in Input) Focused() bool {
	return in.field.Focused()
}

// Control returns the editable element for focus and accessibility relations,
// including when the visible field also contains icons or a clear button.
func (in Input) Control() ui.Element {
	return in.field.Element
}

// TextSelection returns the field's current text selection range.
func (in Input) TextSelection() (int, int) {
	return in.field.TextSelection()
}

// Option configures a field before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(c *config) { f(c) }

// Placeholder is the text the field shows while it is empty.
func Placeholder[V ui.StringValue](text V) Option {
	return optionFunc(func(c *config) { c.placeholder = values.String(text) })
}

// Name is what screen readers call the field, for one whose label is drawn
// beside it.
func Name(name string) Option {
	return optionFunc(func(c *config) { c.name = name })
}

// Password hides what is typed.
func Password(password bool) Option {
	return optionFunc(func(c *config) { c.password = password })
}

// PasswordToggle shows an eye icon button to toggle visibility of a Password
// field. It has no effect unless Password(true) is also set.
func PasswordToggle(toggle bool) Option {
	return optionFunc(func(c *config) { c.passwordToggle = toggle })
}

// Leading puts an icon before the text area.
func Leading(ic *ui.SVG) Option {
	return optionFunc(func(c *config) { c.leading = ic; c.leadingSpec = icon.Spec{} })
}

// LeadingIcon puts a unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon)
// before the text area.
func LeadingIcon(spec icon.Spec) Option {
	return optionFunc(func(c *config) { c.leadingSpec = spec })
}

// Trailing puts an icon after the text area.
func Trailing(ic *ui.SVG) Option {
	return optionFunc(func(c *config) { c.trailing = ic; c.trailingSpec = icon.Spec{} })
}

// TrailingIcon puts a unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon)
// after the text area.
func TrailingIcon(spec icon.Spec) Option {
	return optionFunc(func(c *config) { c.trailingSpec = spec })
}

// Clearable shows a clear button inside the field whenever it is non-empty and
// editable.
func Clearable(clearable bool) Option {
	return optionFunc(func(c *config) { c.clearable = clearable })
}

// OnChange runs fn with the updated value whenever the user edits or clears the
// field.
func OnChange(fn func(value string)) Option {
	return optionFunc(func(c *config) { c.onChange = fn })
}

// OnSubmit runs fn with the current value when the user presses Return in the
// field.
func OnSubmit(fn func(value string)) Option {
	return optionFunc(func(c *config) { c.onSubmit = fn })
}

// Disabled leaves the field out of the tab order, at half opacity. Supports
// reactive ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(c *config) { c.disabled = values.Bool(disabled) })
}

// ReadOnly shows the value but takes no typing, as the design system's does.
// Supports reactive ui.BoolValue.
func ReadOnly[V ui.BoolValue](readOnly V) Option {
	return optionFunc(func(c *config) { c.readOnly = values.Bool(readOnly) })
}

// Invalid draws the field in the color of failure, with the quiet ring the
// design system gives an invalid field.
func Invalid[V ui.BoolValue](invalid V) Option {
	return optionFunc(func(c *config) { c.invalid = values.Bool(invalid); c.dynamicInvalid = values.Dynamic(invalid) })
}

// Solid draws the field's pane as the stylesheet does: clear glass with a line
// of light along its top edge and a hairline round it. It is the default, so it
// is only needed to take a field back from another face. Supports reactive
// ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(c *config) {
		c.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		c.skin = ui.Untrack(c.resolveSkin)
	})
}

// Liquid draws the field's pane with mygo's glass plugin instead of the
// stylesheet's: what is behind it shows through, frosted. Supports reactive
// ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(c *config) {
		c.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		c.skin = ui.Untrack(c.resolveSkin)
	})
}

// Lens draws the field's pane with goglass's own Liquid Glass, the reference
// implementation's optics: a clear refracting pane with a specular rim.
// Supports reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(c *config) {
		c.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		c.skin = ui.Untrack(c.resolveSkin)
	})
}

// Skin selects the input field's surface material family (Solid, Liquid, or
// Lens) and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(c *config) {
		c.skinFunc = read
		c.skin = ui.Untrack(c.resolveSkin)
	})
}

// LiquidWith draws the field's pane with m instead of the glass plugin's, for a
// material of the caller's: goglass's liquid package, for instance.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(c *config) {
		c.skin = skinCustom
		c.skinFunc = nil
		c.liquidWith = m
	})
}

// Pill rounds the field into a capsule (radius = height / 2) with extra
// horizontal padding.
func Pill(pill bool) Option {
	return optionFunc(func(c *config) { c.pill = pill })
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

// Feedback configures the input's hover and decorative follow intensity.
func Feedback(read feedback.Source) Option {
	return optionFunc(func(c *config) { c.feedbackSource = read })
}

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type config struct {
	policy                   face.SurfacePolicy
	size                     Size
	placeholder              func() string
	name                     string
	leading, trailing        *ui.SVG
	leadingSpec              icon.Spec
	trailingSpec             icon.Spec
	password, passwordToggle bool
	clearable                bool
	disabled, readOnly       func() bool
	invalid                  func() bool
	dynamicInvalid           bool
	pill                     bool
	skin                     skin
	skinFunc                 func() theme.Skin
	liquidWith               ui.Material
	feedbackSource           feedback.Source
	onChange                 func(string)
	onSubmit                 func(string)
}

func (c config) resolveSkin() skin {
	if c.policy.Flat() {
		return skinSolid
	}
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

func (c config) isDisabled() bool { return c.disabled != nil && c.disabled() }
func (c config) isReadOnly() bool { return c.readOnly != nil && c.readOnly() }

type metrics struct {
	height, font, padX, padY, icon, gap, radius float32
}

func metricsFor(s Size, radius float32) metrics {
	switch s {
	case SM:
		return metrics{height: 28, font: 12.8, padX: 8, padY: 3, icon: 14, gap: 6, radius: radius * 0.75}
	case LG:
		return metrics{height: 36, font: 14, padX: 12, padY: 6, icon: 16, gap: 8, radius: radius}
	default:
		return metrics{height: 32, font: 14, padX: 10, padY: 4, icon: 16, gap: 6, radius: radius}
	}
}

const (
	ringW   = 3
	opacity = 0.5
)

// transition is how long a color of the field takes to reach its new value.
const transition = 150 * time.Millisecond

var (
	clearIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
	eyeIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/></svg>`))
	eyeOffIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49"/><path d="M14.084 14.158a3 3 0 0 1-4.242-4.242"/><path d="M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143"/><path d="m2 2 20 20"/></svg>`))
)

// New builds a field editing value.
func New(value *ui.Signal[string], opts ...Option) Input {
	c := ui.Current()

	cfg := config{invalid: values.Bool(false), placeholder: values.String(""), size: MD}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	m := metricsFor(cfg.size, ui.Untrack(readTheme).ControlRadius)
	if cfg.pill {
		m.radius = m.height / 2
		m.padX += 4
	}
	radiusFor := func(t theme.Theme) float32 {
		if cfg.pill {
			return m.height / 2
		}
		return metricsFor(cfg.size, t.ControlRadius).radius
	}
	if value == nil {
		value = ui.NewSignal("")
	}
	el := ui.Row().Style(sty.Height(m.height), sty.Radius(func() float32 { return radiusFor(readTheme()) }), sty.Padding(0, m.padX), sty.Gap(m.gap), sty.Align(sty.Center)).FocusRing(false).DimDisabled(false)
	var ed *ui.TextInputElement
	leadSpec := icon.Resolve(cfg.leadingSpec, cfg.leading)
	trailSpec := icon.Resolve(cfg.trailingSpec, cfg.trailing)
	mutedColor := func() sty.Color { return readTheme().MutedText }
	el.Children(func() {
		if leadSpec.IsSet() {
			leadSpec.Mount(icon.MountOptions{Size: m.icon, Color: mutedColor, Feedback: cfg.feedbackSource})
		}
		reveal := ui.NewSignal(false)
		ed = ui.TextInputBase(value).Placeholder(cfg.placeholder).ReadOnly(cfg.isReadOnly)
		ed.Style(sty.Grow(1), sty.Height(sty.Fill), sty.Padding(m.padY, 0), sty.FontSize(m.font), sty.Dynamic(func() sty.Attr {
			t := readTheme()
			return sty.Of(sty.TextColor(t.Foreground), sty.PlaceholderColor(t.MutedText), sty.CaretColor(t.Foreground))
		}))
		if cfg.password {
			ed.Password(func() bool { return !reveal.Get() })
		}
		if cfg.onSubmit != nil {
			ed.OnSubmit(func() { cfg.onSubmit(value.Peek()) })
		}
		button := func() ui.Element {
			hovered := ui.NewSignal(false)
			return ui.ButtonBase().Style(sty.Width(m.icon+2), sty.Height(m.icon+2), sty.Shrink(0), sty.Radius(999), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer), sty.TextColor(func() sty.Color {
				t := readTheme()
				if hovered.Get() {
					return t.Foreground
				}
				return t.MutedText
			})).FocusRing(false).OnHover(hovered.Set)
		}
		if cfg.clearable {
			ui.Show(func() bool { return !cfg.isDisabled() && !cfg.isReadOnly() && value.Get() != "" }, func() {
				btn := button().Label("Clear")
				btn.Children(func() { ui.Icon(clearIcon).Style(sty.Width(m.icon-2), sty.Height(m.icon-2)) })
				btn.OnClick(func() { value.Set(""); ed.SetChanged(); ed.Focus() })
			})
		}
		if cfg.password && cfg.passwordToggle {
			ui.Show(func() bool { return !cfg.isDisabled() }, func() {
				btn := button().Label(func() string {
					if reveal.Get() {
						return "Hide password"
					}
					return "Show password"
				})
				btn.Children(func() {
					ui.Show(reveal, func() { ui.Icon(eyeOffIcon).Style(sty.Width(m.icon-2), sty.Height(m.icon-2)) }, func() { ui.Icon(eyeIcon).Style(sty.Width(m.icon-2), sty.Height(m.icon-2)) })
				})
				btn.OnClick(func() { reveal.Set(!reveal.Peek()); ed.Focus() })
			})
		}
		if trailSpec.IsSet() {
			trailSpec.Mount(icon.MountOptions{Size: m.icon, Color: mutedColor, Feedback: cfg.feedbackSource})
		}
	})
	field := ed.Element

	field.FocusRing(false).DimDisabled(false).Disabled(cfg.isDisabled).Invalid(cfg.invalid)
	if cfg.name != "" {
		field.Label(cfg.name)
	}
	field.OnChange(func() {
		el.SetChanged()
		if cfg.onChange != nil {
			cfg.onChange(value.Peek())
		}
	})
	hoverEl := ui.NewSignal(false)
	el.OnHover(hoverEl.Set)
	border := ui.AnimateColorTo(func() sty.Color {
		t := readTheme()
		if cfg.resolveSkin() != skinSolid {
			switch {
			case cfg.invalid():
				return t.Destructive
			case !cfg.isDisabled() && field.Focused():
				return t.FocusLine
			default:
				return sty.Transparent
			}
		}
		editable := !cfg.isDisabled() && !cfg.isReadOnly()
		res := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, editable, c.Preferences())
		h := float32(0)
		if hoverEl.Get() && res.Hover != feedback.None {
			h = 1
		}
		return feedback.FieldInk(t.FieldEdge, t.FocusLine, t.Destructive, cfg.invalid(), !cfg.isDisabled() && field.Focused(), editable, h)
	}, ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})
	el.Style(sty.Opacity(func() float32 {
		if cfg.isDisabled() {
			return opacity
		}
		return 1
	}))
	glowAt := glow.TrackFeedback(field, cfg.feedbackSource)
	ui.Effect(func() { readTheme(); cfg.isDisabled(); border.Get(); el.Repaint() })
	drawGlow := func(p *ui.Painter, t theme.Theme, rad float32, r, inner ui.Rect) {
		gs, gx, gy := glowAt()
		if gs > 0.004 && !ui.Untrack(cfg.isDisabled) {
			f, b := field.LayoutBounds(), el.LayoutBounds()
			glow.Draw(p, inner, max(rad-t.Hairline, 0), r.X+gx+f.X-b.X, r.Y+gy+f.Y-b.Y, gs, t.Dark)
		}
	}

	inside := func(t theme.Theme, r ui.Rect) ui.Rect {
		return ui.Rect{X: r.X + t.Hairline, Y: r.Y + t.Hairline,
			W: max(r.W-2*t.Hairline, 0), H: max(r.H-2*t.Hairline, 0)}
	}
	var isSolid bool
	var prevMat ui.Material
	ui.Effect(func() {
		t := readTheme()
		sk := cfg.resolveSkin()
		if sk != skinSolid {
			isSolid = false
			var mat ui.Material
			switch sk {
			case skinLens:
				mat = liquid.Material{Style: liquid.Clear, Refraction: 14, Bezel: 10, Specular: true}
			case skinCustom:
				if cfg.liquidWith != nil {
					mat = cfg.liquidWith
				} else {
					mat = face.Liquid{}
				}
			default:
				mat = face.Liquid{}
			}
			mat = liquid.PreserveInteraction(mat, prevMat)
			prevMat = mat
			el.Material(mat)
		} else {
			isSolid = true
			prevMat = nil
			if t.ControlBlur > 0 {
				el.Material(glass.Blur{Radius: t.ControlBlur})
			} else {
				el.Material(nil)
			}
		}
		el.Repaint()
	})
	el.Style(sty.Dynamic(func() sty.Attr {
		t := readTheme()
		if cfg.resolveSkin() != skinSolid {
			return sty.Of(sty.BorderWidth(t.Hairline), sty.BorderColor(border.Get()))
		}
		return sty.Of(sty.BorderWidth(t.Hairline), sty.BorderColor(sty.Transparent))
	}))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		rad := radiusFor(t)
		if !isSolid {
			drawGlow(p, t, rad, r, inside(t, r))
			return
		}
		color := t.Field
		if ui.Untrack(cfg.isDisabled) {
			color = t.Input.Alpha(0.5)
		}
		if t.ControlBlur <= 0 && p.Preferences().ReduceTransparency {
			bg := p.Theme().Background
			bg.A = 255
			color = color.Over(bg)
		}
		face.Control(p, r, rad, t.Hairline, color, face.FieldBorder(t, border, ui.Untrack(cfg.isDisabled)), []face.Line{{Y: t.Hairline, C: face.FieldRim(t)}}, t)
		drawGlow(p, t, rad, r, inside(t, r))
	})
	invalid := func() float32 {
		if cfg.invalid() {
			return 1
		}
		return 0
	}
	if cfg.dynamicInvalid {
		invalid = ui.AnimateTo(invalid, ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}).Get
		ui.Effect(func() { invalid(); el.Repaint() })
	}
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		alpha := invalid()
		if alpha <= .01 {
			return
		}
		t := ui.Untrack(readTheme)
		color := theme.Solid(t.Destructive, 20).Alpha(alpha)
		d := float32(ringW)
		p.Border(ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}, color, d, radiusFor(t)+d)
	})
	// A field follows the pointer a little while it is pressed and dragged;
	// the movement is kept small so that selecting text still reads as
	// selecting text.
	follow.Apply(c, el, field, follow.Options{
		Max:    1.2,
		Deform: 0.035,
		Gain: func() float32 {
			return feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, !cfg.isDisabled() && !cfg.isReadOnly(), c.Preferences()).Gain
		},
	})

	return Input{Element: el, field: ed}
}
