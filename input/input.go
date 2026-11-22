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
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/theme"
)

// Input is a built field. It is a ui.Element, so Changed, Submitted, Focused
// and the rest of mygo's text input API still apply to it.
type Input struct{ ui.Element }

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

// Liquid draws the field's pane with mygo's glass plugin instead of the
// stylesheet's: what is behind it shows through, frosted.
func Liquid(liquid bool) Option {
	return optionFunc(func(c *config) { c.liquid = liquid })
}

// LiquidWith draws the field's pane with m instead of the glass plugin's, for a
// material of the caller's: goglass's liquid package, for instance.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(c *config) {
		c.liquid = true
		c.liquidWith = m
	})
}

type config struct {
	placeholder                 string
	name                        string
	password, disabled, invalid bool
	readOnly, liquid            bool
	liquidWith                  ui.Material
}

// The field's distances, in DIPs.
const (
	height  = 32
	font    = 14
	padX    = 10
	padY    = 4
	ringW   = 3
	opacity = 0.5
)

// transition is how long a color of the field takes to reach its new value.
const transition = 150 * time.Millisecond

// New builds a field editing *value.
func New(c *ui.Context, value *string, opts ...Option) Input {
	cfg := config{}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	el := ui.TextInputBase(c, value)
	if !el.Valid() {
		return Input{Element: el}
	}

	radius := t.ControlRadius
	focused := el.Focused() && !cfg.disabled
	border := t.FieldEdge
	switch {
	case cfg.invalid:
		border = t.Destructive
	case focused:
		border = t.FocusLine
	case cfg.liquid:
		border = ui.Transparent
	}
	a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
	border = el.AnimateColor("gg:border", border, a)
	on := el.AnimateTo("gg:on", boolFloat(!cfg.disabled), a)

	el.Height(height).Radius(radius).Padding(padY, padX).
		TextColor(t.Foreground).
		Placeholder(cfg.placeholder).
		PlaceholderColor(t.MutedText).
		CaretColor(t.Foreground).
		FontSize(font).
		FocusRing(false).
		DimDisabled(false)
	if cfg.name != "" {
		el.Label(cfg.name)
	}
	if cfg.password {
		el.Password()
	}
	if cfg.readOnly {
		el.ReadOnly(true)
	}
	if cfg.invalid {
		el.Invalid(true)
	}
	if cfg.disabled {
		el.Disabled(true)
	}
	if on < 1 {
		el.Opacity(opacity + (1-opacity)*on)
	}
	button, held := el.PressedButton()
	gs, gx, gy := glow.Apply(el, held && button == 0 && !cfg.disabled)
	if cfg.liquid {
		if cfg.liquidWith != nil {
			el.Material(cfg.liquidWith).Border(1, border)
		} else {
			el.Material(glass.Glass{}).Border(1, border)
		}
		if gs > 0.004 {
			el.Draw(func(p *ui.Painter, r ui.Rect) {
				inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: max(r.W-2, 0), H: max(r.H-2, 0)}
				glow.Draw(p, inner, max(radius-1, 0), r.X+gx, r.Y+gy, gs, t.Dark)
			})
		}
	} else {
		// Reserve the hairline in layout. The face paints it around the fill.
		el.Border(1, ui.Transparent)
		fill := t.Field
		if cfg.disabled {
			fill = t.Input.Alpha(0.5)
		}
		rim := t.FieldRim
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			face.Draw(p, r, radius, 1, fill, border, []face.Line{{Y: 1, C: rim}}, 1)
			if gs > 0.004 {
				inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: max(r.W-2, 0), H: max(r.H-2, 0)}
				glow.Draw(p, inner, max(radius-1, 0), r.X+gx, r.Y+gy, gs, t.Dark)
			}
		})
	}
	if cfg.invalid {
		color := theme.Solid(t.Destructive, 20)
		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			d := float32(ringW)
			p.Stroke(ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}, color, radius+d, d)
		})
	}
	// A field follows the pointer a little while it is pressed and dragged;
	// the movement is kept small so that selecting text still reads as
	// selecting text.
	follow.Apply(c, el, el, follow.Options{Max: 4, Deform: 0.03})
	return Input{Element: el}
}

// boolFloat is 1 where b is true, 0 where it is false, for an animation.
func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
