// Package input draws Solid Glass's text field: a pane of clear glass to type
// on, with a line of light inside its top edge, a hairline round it, and, while
// it is being typed into, a brighter hairline where that was. The design system
// draws no ring round a focused field.
//
//	email := ""
//	input.New(c, &email, input.Placeholder("you@example.com"), input.Name("Email"))
//	if input.New(c, &email).Submitted() { … }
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
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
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

// Input is a built field. It is a ui.Element, so Width, Grow and the rest of
// mygo's layout API apply to it, and Changed, Submitted, Focused and
// TextSelection forward to the underlying text input even when adornments are
// present.
type Input struct {
	ui.Element
	field   ui.Element
	cleared bool
}

// Changed reports whether the field's text changed in this frame (including via
// the clear button).
func (in Input) Changed() bool {
	return in.cleared || in.field.Changed()
}

// Submitted reports whether the user pressed Return in the field.
func (in Input) Submitted() bool {
	return in.field.Submitted()
}

// Focused reports whether the field has keyboard focus.
func (in Input) Focused() bool {
	return in.field.Focused()
}

// Control returns the editable element for focus and accessibility relations,
// including when the visible field also contains icons or a clear button.
func (in Input) Control() ui.Element {
	return in.field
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
func Placeholder(text string) Option {
	return optionFunc(func(c *config) { c.placeholder = text })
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
func Leading(icon *ui.SVG) Option {
	return optionFunc(func(c *config) { c.leading = icon })
}

// Trailing puts an icon after the text area.
func Trailing(icon *ui.SVG) Option {
	return optionFunc(func(c *config) { c.trailing = icon })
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

// Disabled leaves the field out of the tab order, at half opacity.
func Disabled(disabled bool) Option {
	return optionFunc(func(c *config) { c.disabled = disabled })
}

// ReadOnly shows the value but takes no typing, as the design system's does.
func ReadOnly(readOnly bool) Option {
	return optionFunc(func(c *config) { c.readOnly = readOnly })
}

// Invalid draws the field in the color of failure, with the quiet ring the
// design system gives an invalid field.
func Invalid(invalid bool) Option {
	return optionFunc(func(c *config) { c.invalid = invalid })
}

// Solid draws the field's pane as the stylesheet does: clear glass with a line
// of light along its top edge and a hairline round it. It is the default, so it
// is only needed to take a field back from another face.
func Solid(solid bool) Option {
	return optionFunc(func(c *config) {
		if solid {
			c.skin = skinSolid
		}
	})
}

// Liquid draws the field's pane with mygo's glass plugin instead of the
// stylesheet's: what is behind it shows through, frosted.
func Liquid(liquid bool) Option {
	return optionFunc(func(c *config) {
		if liquid {
			c.skin = skinLiquid
		} else {
			c.skin = skinSolid
		}
	})
}

// Lens draws the field's pane with goglass's own Liquid Glass, the reference
// implementation's optics: a clear refracting pane with a specular rim.
func Lens(lens bool) Option {
	return optionFunc(func(c *config) {
		if lens {
			c.skin = skinLens
		} else {
			c.skin = skinSolid
		}
	})
}

// LiquidWith draws the field's pane with m instead of the glass plugin's, for a
// material of the caller's: goglass's liquid package, for instance.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(c *config) {
		c.skin = skinCustom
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

type config struct {
	size                        Size
	placeholder                 string
	name                        string
	leading, trailing           *ui.SVG
	password, passwordToggle    bool
	clearable                   bool
	disabled, invalid, readOnly bool
	pill                        bool
	skin                        skin
	liquidWith                  ui.Material
	onChange                    func(string)
	onSubmit                    func(string)
}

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

// New builds a field editing *value.
func New(c *ui.Context, value *string, opts ...Option) Input {
	cfg := config{size: MD}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	m := metricsFor(cfg.size, t.ControlRadius)
	if cfg.pill {
		m.radius = m.height / 2
		m.padX += 4
	}
	adorned := cfg.leading != nil || cfg.trailing != nil || cfg.clearable || (cfg.password && cfg.passwordToggle)

	var el, field ui.Element
	cleared := false
	if !adorned {
		el = ui.TextInputBase(c, value)
		field = el
		if !el.Valid() {
			return Input{Element: el, field: field}
		}
		styleField(field, t, m, cfg, cfg.password, true)
	} else {
		el = ui.Row(c).Height(m.height).Radius(m.radius).Padding(0, m.padX).Gap(m.gap).
			AlignItems(ui.Center).FocusRing(false).DimDisabled(false)
		if !el.Valid() {
			return Input{Element: el}
		}
		reveal := ui.Local(el, "gg:input-reveal", func() bool { return false })
		masked := cfg.password && (reveal == nil || !*reveal)
		el.Children(func() {
			if cfg.leading != nil {
				ui.Icon(c, cfg.leading).Size(m.icon, m.icon).TextColor(t.MutedText)
			}
			field = ui.TextInputBase(c, value)
			if field.Valid() {
				field.Grow(1).FillHeight().Background(ui.Transparent).Border(0, ui.Transparent)
				styleField(field, t, m, cfg, masked, false)
			}
			if cfg.clearable && !cfg.disabled && !cfg.readOnly && value != nil && *value != "" {
				btn := ui.ButtonBase(c).Size(m.icon+2, m.icon+2).Shrink(0).Radius(999).
					AlignItems(ui.Center).Justify(ui.Center).
					Cursor(ui.CursorPointer).FocusRing(false).Label("Clear").
					TextColor(t.MutedText)
				if btn.Hovered() {
					btn.TextColor(t.Foreground)
				}
				btn.Children(func() {
					ui.Icon(c, clearIcon).Size(m.icon-2, m.icon-2)
				})
				if btn.Clicked() {
					*value = ""
					cleared = true
					el.SetChanged()
					if field.Valid() {
						field.Focus()
					}
				}
			}
			if cfg.password && cfg.passwordToggle && !cfg.disabled && reveal != nil {
				label := "Show password"
				ico := eyeIcon
				if *reveal {
					label = "Hide password"
					ico = eyeOffIcon
				}
				btn := ui.ButtonBase(c).Size(m.icon+2, m.icon+2).Shrink(0).Radius(999).
					AlignItems(ui.Center).Justify(ui.Center).
					Cursor(ui.CursorPointer).FocusRing(false).Label(label).
					TextColor(t.MutedText)
				if btn.Hovered() {
					btn.TextColor(t.Foreground)
				}
				btn.Children(func() {
					ui.Icon(c, ico).Size(m.icon-2, m.icon-2)
				})
				if btn.Clicked() {
					*reveal = !*reveal
				}
			}
			if cfg.trailing != nil {
				ui.Icon(c, cfg.trailing).Size(m.icon, m.icon).TextColor(t.MutedText)
			}
		})
	}

	radius := m.radius
	focused := field.Valid() && field.Focused() && !cfg.disabled
	border := t.FieldEdge
	switch {
	case cfg.invalid:
		border = t.Destructive
	case focused:
		border = t.FocusLine
	case cfg.skin != skinSolid:
		border = ui.Transparent
	}
	a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
	border = el.AnimateColor("gg:border", border, a)
	on := el.AnimateTo("gg:on", boolFloat(!cfg.disabled), a)
	if on < 1 {
		el.Opacity(opacity + (1-opacity)*on)
	}

	pressSrc := el
	if adorned && field.Valid() {
		pressSrc = field
	}
	button, held := pressSrc.PressedButton()
	gs, gx, gy := glow.Apply(el, held && button == 0 && !cfg.disabled)
	// The room inside the hairline, where the glow is lit.
	inside := func(r ui.Rect) ui.Rect {
		return ui.Rect{X: r.X + t.Hairline, Y: r.Y + t.Hairline,
			W: max(r.W-2*t.Hairline, 0), H: max(r.H-2*t.Hairline, 0)}
	}
	if cfg.skin != skinSolid {
		var mat ui.Material
		switch cfg.skin {
		case skinLens:
			mat = liquid.Material{Style: liquid.Clear, Refraction: 14, Bezel: 10, Specular: true}
		case skinCustom:
			if cfg.liquidWith != nil {
				mat = cfg.liquidWith
			} else {
				mat = glass.Glass{}
			}
		default:
			mat = glass.Glass{}
		}
		el.Material(mat).Border(t.Hairline, border)
		if gs > 0.004 {
			el.Draw(func(p *ui.Painter, r ui.Rect) {
				inner := inside(r)
				glow.Draw(p, inner, max(radius-t.Hairline, 0), r.X+gx, r.Y+gy, gs, t.Dark)
			})
		}
	} else {
		if t.ControlBlur > 0 {
			el.Material(glass.Blur{Radius: t.ControlBlur})
		}
		// Reserve the hairline in layout. The face paints it around the fill.
		el.Border(t.Hairline, ui.Transparent)
		fill := t.Field
		if cfg.disabled {
			fill = t.Input.Alpha(0.5)
		}
		if t.ControlBlur <= 0 {
			fill = face.FlatFill(c, fill)
		}
		rim := t.FieldRim
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			face.Draw(p, r, radius, t.Hairline, fill, border, []face.Line{{Y: t.Hairline, C: rim}}, 1)
			if gs > 0.004 {
				inner := inside(r)
				glow.Draw(p, inner, max(radius-t.Hairline, 0), r.X+gx, r.Y+gy, gs, t.Dark)
			}
		})
	}
	invalidRing := el.AnimateTo("gg:invalid", boolFloat(cfg.invalid),
		ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})
	if invalidRing > 0.01 {
		color := theme.Solid(t.Destructive, 20).Alpha(invalidRing)
		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			d := float32(ringW)
			p.Stroke(ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}, color, radius+d, d)
		})
	}
	// A field follows the pointer a little while it is pressed and dragged;
	// the movement is kept small so that selecting text still reads as
	// selecting text.
	if !cfg.disabled {
		follow.Apply(c, el, pressSrc, follow.Options{Max: 1.2, Deform: 0.035})
	}

	in := Input{Element: el, field: field, cleared: cleared}
	if in.Changed() && cfg.onChange != nil && value != nil {
		cfg.onChange(*value)
	}
	if in.Submitted() && cfg.onSubmit != nil && value != nil {
		cfg.onSubmit(*value)
	}
	return in
}

func styleField(field ui.Element, t theme.Theme, m metrics, cfg config, masked, standalone bool) {
	if standalone {
		field.Height(m.height).Radius(m.radius).Padding(m.padY, m.padX)
	} else {
		field.Padding(m.padY, 0)
	}
	field.TextColor(t.Foreground).
		Placeholder(cfg.placeholder).
		PlaceholderColor(t.MutedText).
		CaretColor(t.Foreground).
		FontSize(m.font).
		FocusRing(false).
		DimDisabled(false)
	if cfg.name != "" {
		field.Label(cfg.name)
	}
	if masked {
		field.Password()
	}
	if cfg.readOnly {
		field.ReadOnly(true)
	}
	if cfg.invalid {
		field.Invalid(true)
	}
	if cfg.disabled {
		field.Disabled(true)
	}
}

// boolFloat is 1 where b is true, 0 where it is false, for an animation.
func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
