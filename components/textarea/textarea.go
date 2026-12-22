// Package textarea draws Solid Glass's multiline text field — a pane of clear
// glass for multi-line editing, notes and prompts — for mygo's native UI.
//
//	notes := ui.NewSignal("")
//	textarea.New(notes, textarea.Placeholder("Write a note…"), textarea.Rows(4))
//
// Behaviour — caret, selection, wrapping, scrolling, undo, IME and clipboard —
// comes from ui.TextAreaBase.
package textarea

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Option configures a textarea before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(c *config) { f(c) }

// Placeholder is shown while the textarea is empty.
func Placeholder[V ui.StringValue](text V) Option {
	return optionFunc(func(c *config) { c.placeholder = values.String(text) })
}

// Name is what screen readers call the textarea.
func Name(name string) Option {
	return optionFunc(func(c *config) { c.name = name })
}

// Rows sets the visible height in approximate text lines (4 by default).
func Rows(rows int) Option {
	return optionFunc(func(c *config) {
		if rows > 0 {
			c.rows = rows
		}
	})
}

// MaxLength limits the input length in runes and shows a subtle character
// counter in the bottom-right corner. Zero disables the limit.
func MaxLength(limit int) Option {
	return optionFunc(func(c *config) { c.maxLength = limit })
}

// Disabled leaves the textarea out of the tab order, at half opacity.
func Disabled(disabled bool) Option {
	return optionFunc(func(c *config) { c.disabled = disabled })
}

// ReadOnly shows the text without accepting edits.
func ReadOnly(readOnly bool) Option {
	return optionFunc(func(c *config) { c.readOnly = readOnly })
}

// Invalid draws the textarea in the theme's destructive color with a quiet ring.
func Invalid[V ui.BoolValue](invalid V) Option {
	return optionFunc(func(c *config) { c.invalid = values.Bool(invalid); c.dynamicInvalid = values.Dynamic(invalid) })
}

// OnChange runs fn with the updated value whenever the user edits the text.
func OnChange(fn func(value string)) Option {
	return optionFunc(func(c *config) { c.onChange = fn })
}

// Solid draws the textarea as the stylesheet does (default).
func Solid(solid bool) Option {
	return optionFunc(func(c *config) {
		if solid {
			c.skin = skinSolid
		}
	})
}

// Liquid draws the textarea on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(c *config) {
		if liquid {
			c.skin = skinLiquid
		} else {
			c.skin = skinSolid
		}
	})
}

// Lens draws the textarea with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(c *config) {
		if lens {
			c.skin = skinLens
		} else {
			c.skin = skinSolid
		}
	})
}

// LiquidWith draws the textarea with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(c *config) {
		c.skin = skinCustom
		c.liquidWith = m
	})
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	placeholder        func() string
	name               string
	rows               int
	maxLength          int
	disabled, readOnly bool
	invalid            func() bool
	dynamicInvalid     bool
	skin               skin
	liquidWith         ui.Material
	onChange           func(string)
}

// TextArea is a built multiline text field.
type TextArea struct {
	ui.Element
	field ui.Element
}

// Focused reports whether the textarea has keyboard focus.
func (ta TextArea) Focused() bool { return ta.field.Focused() }

const (
	fontSize   = 14
	lineHeight = 20
	padX       = 10
	padY       = 8
	ringW      = 3
	opacity    = 0.5
)

// New builds a glass multiline textarea editing value.
func New(value *ui.Signal[string], opts ...Option) TextArea {
	c := ui.Current()

	cfg := config{invalid: values.Bool(false), placeholder: values.String(""), rows: 4}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if value == nil {
		value = ui.NewSignal("")
	}
	// The component counts runes (the editor's MaxLength counts UTF-16 units).
	trim := func(s string) {
		if cfg.maxLength > 0 && utf8.RuneCountInString(s) > cfg.maxLength {
			value.Set(string([]rune(s)[:cfg.maxLength]))
		}
	}
	if cfg.maxLength > 0 {
		ui.Watch(value.Get, func(s, prev string) { trim(s) })
	}
	readTheme := theme.Track(c)
	height := float32(cfg.rows)*lineHeight + 2*padY
	el := ui.Column().Style(sty.Radius(func() float32 { return readTheme().ControlRadius })).FocusRing(false).DimDisabled(false)
	if cfg.maxLength > 0 {
		el.Style(sty.Height(height+20), sty.Padding(padY, padX, 6, padX), sty.Gap(4))
	} else {
		el.Style(sty.Height(height), sty.Padding(padY, padX))
	}
	var field ui.Element
	el.Children(func() {
		ed := ui.TextAreaBase(value).Placeholder(cfg.placeholder).ReadOnly(cfg.readOnly)
		field = ed.Element.Style(sty.Grow(1), sty.Width(sty.Fill), sty.FontSize(fontSize), sty.Dynamic(func() sty.Attr {
			t := readTheme()
			return sty.Of(sty.TextColor(t.Foreground), sty.PlaceholderColor(t.MutedText), sty.CaretColor(t.Foreground))
		}))
		if cfg.maxLength > 0 {
			ed.OnChange(func() { trim(value.Peek()) })
			count := func() int { return utf8.RuneCountInString(value.Get()) }
			ui.Row().Style(sty.Width(sty.Fill), sty.Justify(sty.End)).Children(func() {
				ui.Text(func() string { return fmt.Sprintf("%d / %d", count(), cfg.maxLength) }).Style(sty.FontSize(11), sty.TextColor(func() sty.Color {
					t := readTheme()
					if count() >= cfg.maxLength {
						return t.Destructive
					}
					return t.MutedText
				}), sty.SingleLine(true))
			})
		}
	})

	field.FocusRing(false).DimDisabled(false).Disabled(cfg.disabled).Invalid(cfg.invalid)
	if cfg.name != "" {
		field.Label(cfg.name)
	}
	field.OnChange(func() {
		el.SetChanged()
		if cfg.onChange != nil {
			cfg.onChange(value.Peek())
		}
	})
	border := ui.AnimateColorTo(func() sty.Color {
		t := readTheme()
		switch {
		case cfg.invalid():
			return t.Destructive
		case !cfg.disabled && field.Focused():
			return t.FocusLine
		case cfg.skin != skinSolid:
			return sty.Transparent
		default:
			return t.FieldEdge
		}
	}, motion.Color)
	if cfg.disabled {
		el.Style(sty.Opacity(opacity))
	}
	glowAt := glow.Track(field)
	ui.Effect(func() { readTheme(); border.Get(); el.Repaint() })
	drawGlow := func(p *ui.Painter, t theme.Theme, r, inner ui.Rect) {
		gs, gx, gy := glowAt()
		if gs > 0.004 && !cfg.disabled {
			f, b := field.LayoutBounds(), el.LayoutBounds()
			glow.Draw(p, inner, max(t.ControlRadius-t.Hairline, 0), r.X+gx+f.X-b.X, r.Y+gy+f.Y-b.Y, gs, t.Dark)
		}
	}

	inside := func(t theme.Theme, r ui.Rect) ui.Rect {
		return ui.Rect{X: r.X + t.Hairline, Y: r.Y + t.Hairline,
			W: max(r.W-2*t.Hairline, 0), H: max(r.H-2*t.Hairline, 0)}
	}

	if cfg.skin != skinSolid {
		var mat ui.Material
		switch cfg.skin {
		case skinLens:
			mat = liquid.Material{Style: liquid.Clear, Refraction: 18, Bezel: 12, Specular: true}
		case skinCustom:
			if cfg.liquidWith != nil {
				mat = cfg.liquidWith
			} else {
				mat = glass.Glass{}
			}
		default:
			mat = glass.Glass{}
		}
		el.Material(mat).Style(sty.Dynamic(func() sty.Attr { return sty.BorderWidth(readTheme().Hairline) }), sty.BorderColor(border.Get))
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			drawGlow(p, t, r, inside(t, r))
		})
	} else {
		ui.Effect(func() {
			t := readTheme()
			if t.ControlBlur > 0 {
				el.Material(glass.Blur{Radius: t.ControlBlur})
			} else {
				el.Material(nil)
			}
		})
		el.Style(sty.Dynamic(func() sty.Attr {
			return sty.Of(sty.BorderWidth(readTheme().Hairline), sty.BorderColor(sty.Transparent))
		}))
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			color := t.Field
			if cfg.disabled {
				color = t.Input.Alpha(opacity)
			}
			if t.ControlBlur <= 0 && p.Preferences().ReduceTransparency {
				bg := p.Theme().Background
				bg.A = 255
				color = color.Over(bg)
			}
			face.Draw(p, r, t.ControlRadius, t.Hairline, color, border.Peek(), []face.Line{{Y: t.Hairline, C: t.FieldRim}}, 1)
			drawGlow(p, t, r, inside(t, r))
		})
	}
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
		p.Border(ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}, color, d, t.ControlRadius+d)
	})

	if !cfg.disabled {
		follow.Apply(c, el, field, follow.Options{Max: 1.0, Deform: 0.025})
	}

	return TextArea{Element: el, field: field}
}
