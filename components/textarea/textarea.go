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

	"github.com/kevintao/goglass/feedback"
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

// Disabled leaves the textarea out of the tab order, at half opacity. Supports
// reactive ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(c *config) { c.disabled = values.Bool(disabled) })
}

// ReadOnly shows the text without accepting edits. Supports reactive
// ui.BoolValue.
func ReadOnly[V ui.BoolValue](readOnly V) Option {
	return optionFunc(func(c *config) { c.readOnly = values.Bool(readOnly) })
}

// Invalid draws the textarea in the theme's destructive color with a quiet ring.
func Invalid[V ui.BoolValue](invalid V) Option {
	return optionFunc(func(c *config) { c.invalid = values.Bool(invalid); c.dynamicInvalid = values.Dynamic(invalid) })
}

// OnChange runs fn with the updated value whenever the user edits the text.
func OnChange(fn func(value string)) Option {
	return optionFunc(func(c *config) { c.onChange = fn })
}

// Solid draws the textarea as the stylesheet does (default). Supports reactive
// ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(c *config) {
		c.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		c.skin = ui.Untrack(c.resolveSkin)
	})
}

// Liquid draws the textarea on mygo's glass plugin. Supports reactive
// ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(c *config) {
		c.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		c.skin = ui.Untrack(c.resolveSkin)
	})
}

// Lens draws the textarea with goglass's Liquid Glass. Supports reactive
// ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(c *config) {
		c.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		c.skin = ui.Untrack(c.resolveSkin)
	})
}

// Skin selects the textarea's surface material family (Solid, Liquid, or Lens)
// and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(c *config) {
		c.skinFunc = read
		c.skin = ui.Untrack(c.resolveSkin)
	})
}

// LiquidWith draws the textarea with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(c *config) {
		c.skin = skinCustom
		c.skinFunc = nil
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

// Feedback configures the textarea's hover and decorative follow intensity.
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
	policy             face.SurfacePolicy
	placeholder        func() string
	name               string
	rows               int
	maxLength          int
	disabled, readOnly func() bool
	invalid            func() bool
	dynamicInvalid     bool
	skin               skin
	skinFunc           func() theme.Skin
	liquidWith         ui.Material
	feedbackSource     feedback.Source
	onChange           func(string)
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
	// Keep the editor's draft separate so an overlong paste never reaches
	// observers of the public value. The editor's own limit counts UTF-16 units.
	draft := value
	if cfg.maxLength > 0 {
		draft = ui.NewSignal(value.Peek())
		ui.Watch(value.Get, func(s, _ string) {
			if utf8.RuneCountInString(s) > cfg.maxLength {
				s = string([]rune(s)[:cfg.maxLength])
				value.Set(s)
			}
			draft.Set(s)
		})
	}
	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	// Dim flat ink directly. Keeping a translucent group around the editor
	// can retain pixels from the previous refractive material.
	ink := func(color sty.Color) sty.Color {
		if cfg.policy.Flat() && cfg.isDisabled() {
			return color.Alpha(opacity)
		}
		return color
	}
	height := float32(cfg.rows)*lineHeight + 2*padY
	el := ui.Column().Style(sty.Radius(func() float32 { return readTheme().ControlRadius })).FocusRing(false).DimDisabled(false)
	if cfg.maxLength > 0 {
		el.Style(sty.Height(height+20), sty.Padding(padY, padX, 6, padX), sty.Gap(4))
	} else {
		el.Style(sty.Height(height), sty.Padding(padY, padX))
	}
	var field ui.Element
	el.Children(func() {
		ed := ui.TextAreaBase(draft).Placeholder(cfg.placeholder).ReadOnly(cfg.isReadOnly)
		field = ed.Style(sty.Grow(1), sty.Width(sty.Fill), sty.FontSize(fontSize), sty.Dynamic(func() sty.Attr {
			t := readTheme()
			return sty.Of(sty.TextColor(ink(t.Foreground)), sty.PlaceholderColor(ink(t.MutedText)), sty.CaretColor(t.Foreground))
		}))
		ed.OnChange(func() {
			if cfg.maxLength > 0 {
				next := draft.Peek()
				if excess := utf8.RuneCountInString(next) - cfg.maxLength; excess > 0 {
					// User edits leave the caret just past the inserted runes.
					// Reject only the overflowing portion before that caret.
					runes := []rune(next)
					_, end := ed.TextSelection()
					end = min(len(runes), max(excess, end))
					pos := end - excess
					next = string(append(runes[:pos], runes[end:]...))
					draft.Set(next)
					ed.SetTextSelection(pos, pos)
				}
				if next == value.Peek() {
					return
				}
				value.Set(next)
			}
			el.SetChanged()
			if cfg.onChange != nil {
				cfg.onChange(value.Peek())
			}
		})
		if cfg.maxLength > 0 {
			count := func() int { return utf8.RuneCountInString(value.Get()) }
			ui.Row().Style(sty.Width(sty.Fill), sty.Justify(sty.End)).Children(func() {
				ui.Text(func() string { return fmt.Sprintf("%d / %d", count(), cfg.maxLength) }).Style(sty.FontSize(11), sty.TextColor(func() sty.Color {
					t := readTheme()
					if count() >= cfg.maxLength {
						return ink(t.Destructive)
					}
					return ink(t.MutedText)
				}), sty.SingleLine(true))
			})
		}
	})

	field.FocusRing(false).DimDisabled(false).Disabled(cfg.isDisabled).Invalid(cfg.invalid)
	if cfg.name != "" {
		field.Label(cfg.name)
	}
	border := ui.AnimateColorTo(func() sty.Color {
		t := readTheme()
		switch {
		case cfg.invalid():
			return t.Destructive
		case !cfg.isDisabled() && field.Focused():
			return t.FocusLine
		case cfg.resolveSkin() != skinSolid:
			return sty.Transparent
		default:
			return t.FieldEdge
		}
	}, motion.Color)
	el.Style(sty.Opacity(func() float32 {
		if cfg.isDisabled() && !cfg.policy.Flat() {
			return opacity
		}
		return 1
	}))
	glowAt := glow.TrackFeedback(field, cfg.feedbackSource)
	ui.Effect(func() { readTheme(); cfg.isDisabled(); border.Get(); el.Repaint() })
	drawGlow := func(p *ui.Painter, t theme.Theme, r, inner ui.Rect) {
		gs, gx, gy := glowAt()
		if gs > 0.004 && !ui.Untrack(cfg.isDisabled) {
			f, b := field.LayoutBounds(), el.LayoutBounds()
			glow.Draw(p, inner, max(t.ControlRadius-t.Hairline, 0), r.X+gx+f.X-b.X, r.Y+gy+f.Y-b.Y, gs, t.Dark)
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
				mat = liquid.Material{Style: liquid.Clear, Refraction: 18, Bezel: 12, Specular: true}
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
		if !isSolid {
			drawGlow(p, t, r, inside(t, r))
			return
		}
		color := t.Field
		if ui.Untrack(cfg.isDisabled) {
			color = t.Input.Alpha(opacity)
		}
		if t.ControlBlur <= 0 && p.Preferences().ReduceTransparency {
			bg := p.Theme().Background
			bg.A = 255
			color = color.Over(bg)
		}
		edge := face.FieldBorder(t, border, ui.Untrack(cfg.isDisabled))
		if t.FlatSurface && ui.Untrack(cfg.isDisabled) {
			color, edge = color.Alpha(opacity), edge.Alpha(opacity)
		}
		face.Control(p, r, t.ControlRadius, t.Hairline, color, edge, []face.Line{{Y: t.Hairline, C: face.FieldRim(t)}}, t)
		drawGlow(p, t, r, inside(t, r))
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
		p.Border(ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}, color, d, t.ControlRadius+d)
	})

	follow.Apply(c, el, field, follow.Options{
		Max:    1.0,
		Deform: 0.025,
		Gain: func() float32 {
			return feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, !cfg.isDisabled() && !cfg.isReadOnly(), c.Preferences()).Gain
		},
	})

	return TextArea{Element: el, field: field}
}
