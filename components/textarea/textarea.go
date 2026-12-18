// Package textarea draws Solid Glass's multiline text field — a pane of clear
// glass for multi-line editing, notes and prompts — for mygo's native UI.
//
//	notes := ""
//	textarea.New(c, &notes, textarea.Placeholder("Write a note…"), textarea.Rows(4))
//
// Behaviour — caret, selection, wrapping, scrolling, undo, IME and clipboard —
// comes from ui.TextAreaBase.
package textarea

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Option configures a textarea before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(c *config) { f(c) }

// Placeholder is shown while the textarea is empty.
func Placeholder(text string) Option {
	return optionFunc(func(c *config) { c.placeholder = text })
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
func Invalid(invalid bool) Option {
	return optionFunc(func(c *config) { c.invalid = invalid })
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
	placeholder                 string
	name                        string
	rows                        int
	maxLength                   int
	disabled, readOnly, invalid bool
	skin                        skin
	liquidWith                  ui.Material
	onChange                    func(string)
}

// TextArea is a built multiline text field.
type TextArea struct {
	ui.Element
	field ui.Element
}

// Changed reports whether the text changed in this frame.
func (ta TextArea) Changed() bool { return ta.field.Changed() }

// Focused reports whether the textarea has keyboard focus.
func (ta TextArea) Focused() bool { return ta.field.Focused() }

const (
	fontSize   = 14
	lineHeight = 20
	padX       = 10
	padY       = 8
	ringW      = 3
	opacity    = 0.5
	transition = 150 * time.Millisecond
)

// New builds a glass multiline textarea editing *value.
func New(c *ui.Context, value *string, opts ...Option) TextArea {
	cfg := config{rows: 4}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if value != nil && cfg.maxLength > 0 {
		if utf8.RuneCountInString(*value) > cfg.maxLength {
			runes := []rune(*value)
			*value = string(runes[:cfg.maxLength])
		}
	}

	t := theme.Resolve(c)
	radius := t.ControlRadius
	height := float32(cfg.rows)*lineHeight + 2*padY
	hasCounter := cfg.maxLength > 0

	var el, field ui.Element
	if !hasCounter {
		el = ui.TextAreaBase(c, value)
		field = el
		if !el.Valid() {
			return TextArea{Element: el, field: field}
		}
		field.Height(height).Radius(radius).Padding(padY, padX)
		styleArea(field, t, cfg)
	} else {
		el = ui.Column(c).Height(height + 20).Radius(radius).Padding(padY, padX, 6, padX).Gap(4).
			FocusRing(false).DimDisabled(false)
		if !el.Valid() {
			return TextArea{Element: el}
		}
		el.Children(func() {
			field = ui.TextAreaBase(c, value)
			if field.Valid() {
				field.Grow(1).FillWidth().Background(ui.Transparent).Border(0, ui.Transparent).Padding(0)
				styleArea(field, t, cfg)
			}
			count := 0
			if value != nil {
				count = utf8.RuneCountInString(*value)
			}
			counterColor := t.MutedText
			if count >= cfg.maxLength {
				counterColor = t.Destructive
			}
			ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
				ui.Text(c, fmt.Sprintf("%d / %d", count, cfg.maxLength)).
					FontSize(11).TextColor(counterColor).SingleLine()
			})
		})
	}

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
	border = el.AnimateColor("gg:ta-border", border, motion.Color)
	on := el.AnimateTo("gg:ta-on", boolFloat(!cfg.disabled), motion.Color)
	if on < 1 {
		el.Opacity(opacity + (1-opacity)*on)
	}

	pressSrc := el
	if hasCounter && field.Valid() {
		pressSrc = field
	}
	button, held := pressSrc.PressedButton()
	gs, gx, gy := glow.Apply(el, held && button == 0 && !cfg.disabled)
	inside := func(r ui.Rect) ui.Rect {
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
		el.Material(mat).Border(t.Hairline, border)
		if gs > 0.004 {
			el.Draw(func(p *ui.Painter, r ui.Rect) {
				glow.Draw(p, inside(r), max(radius-t.Hairline, 0), r.X+gx, r.Y+gy, gs, t.Dark)
			})
		}
	} else {
		if t.ControlBlur > 0 {
			el.Material(glass.Blur{Radius: t.ControlBlur})
		}
		el.Border(t.Hairline, ui.Transparent)
		fill := t.Field
		if cfg.disabled {
			fill = t.Input.Alpha(opacity)
		}
		if t.ControlBlur <= 0 {
			fill = face.FlatFill(c, fill)
		}
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			face.Draw(p, r, radius, t.Hairline, fill, border, []face.Line{{Y: t.Hairline, C: t.FieldRim}}, 1)
			if gs > 0.004 {
				glow.Draw(p, inside(r), max(radius-t.Hairline, 0), r.X+gx, r.Y+gy, gs, t.Dark)
			}
		})
	}

	invalidRing := el.AnimateTo("gg:ta-invalid", boolFloat(cfg.invalid),
		ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})
	if invalidRing > 0.01 {
		color := theme.Solid(t.Destructive, 20).Alpha(invalidRing)
		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			d := float32(ringW)
			p.Stroke(ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}, color, radius+d, d)
		})
	}

	if !cfg.disabled {
		follow.Apply(c, el, pressSrc, follow.Options{Max: 1.0, Deform: 0.025})
	}

	ta := TextArea{Element: el, field: field}
	if ta.Changed() && cfg.onChange != nil && value != nil {
		cfg.onChange(*value)
	}
	return ta
}

func styleArea(field ui.Element, t theme.Theme, cfg config) {
	field.TextColor(t.Foreground).
		Placeholder(cfg.placeholder).
		PlaceholderColor(t.MutedText).
		CaretColor(t.Foreground).
		FontSize(fontSize).
		FocusRing(false).
		DimDisabled(false)
	if cfg.name != "" {
		field.Label(cfg.name)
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

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
