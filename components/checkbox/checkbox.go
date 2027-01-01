// Package checkbox draws Solid Glass's checkbox — a rounded square of glass
// with a spring-animated check or indeterminate mark — for mygo's native UI.
//
//	agree := ui.NewSignal(false)
//	checkbox.New(agree, checkbox.Label("Accept terms"))
//
// Behaviour — clicking, Space, focus and assistive technology's checkbox role —
// comes from ui.CheckboxBase. The box has the same three faces as every other
// goglass component: Solid (default), Liquid, Lens and LiquidWith.
package checkbox

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a checkbox's box and label dimensions.
type Size int

const (
	// SM is a 14 DIP box with 12.8 DIP text.
	SM Size = iota
	// MD is a 16 DIP box with 14 DIP text: the default.
	MD
	// LG is a 20 DIP box with 14 DIP text.
	LG
)

// Sizes lists the sizes of a checkbox.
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

func (s Size) apply(cfg *config) { cfg.size = s }

// Option configures a checkbox before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Label sets the visible label beside the checkbox and its accessible name.
// Supports reactive ui.StringValue.
func Label[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) { cfg.label = values.String(text) })
}

// Description sets a secondary muted line below the label. Supports reactive
// ui.StringValue.
func Description[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) { cfg.description = values.String(text) })
}

// Name sets the accessible name for a checkbox without a visible label.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Indeterminate draws a mixed horizontal bar instead of a checkmark. Supports
// reactive ui.BoolValue.
func Indeterminate[V ui.BoolValue](mixed V) Option {
	return optionFunc(func(cfg *config) { cfg.indeterminate = values.Bool(mixed) })
}

// Tint sets the checked fill color (theme.Progress by default).
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Disabled disables clicks and focus at half opacity. Supports reactive
// ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = values.Bool(disabled) })
}

// Invalid highlights the box in the theme's destructive color. Supports
// reactive ui.BoolValue.
func Invalid[V ui.BoolValue](invalid V) Option {
	return optionFunc(func(cfg *config) { cfg.invalid = values.Bool(invalid) })
}

// Solid draws the checkbox as the stylesheet does (default). Supports reactive
// ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the checkbox on mygo's glass plugin. Supports reactive
// ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the checkbox with goglass's Liquid Glass. Supports reactive
// ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Skin selects the checkbox's surface material family (Solid, Liquid, or Lens)
// and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Face builds a custom material for the checkbox box.
type Face func(t theme.Theme, active bool) ui.Material

// LiquidWith draws the checkbox box with a caller-provided material.
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = face
	})
}

// OnChange runs fn with the new state when the user toggles the checkbox.
func OnChange(fn func(checked bool)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Feedback configures the checkbox's hover and decorative accent intensity.
func Feedback(read feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = read })
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type config struct {
	policy         face.SurfacePolicy
	size           Size
	label          func() string
	description    func() string
	name           string
	indeterminate  func() bool
	tint           sty.Color
	disabled       func() bool
	invalid        func() bool
	skin           skin
	skinFunc       func() theme.Skin
	face           Face
	feedbackSource feedback.Source
	onChange       func(bool)
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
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

func (cfg config) isDisabled() bool      { return cfg.disabled != nil && cfg.disabled() }
func (cfg config) isInvalid() bool       { return cfg.invalid != nil && cfg.invalid() }
func (cfg config) isIndeterminate() bool { return cfg.indeterminate != nil && cfg.indeterminate() }

// Checkbox is a built checkbox element.
type Checkbox struct {
	ui.Element
	checked *ui.Signal[bool]
}

// Checked reports whether the checkbox is currently checked.
func (cb Checkbox) Checked() bool {
	if cb.checked == nil {
		return false
	}
	return cb.checked.Get()
}

type metrics struct {
	box, radius, icon, font, gap float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{box: 14, radius: 4, icon: 10, font: 12.8, gap: 7}
	case LG:
		return metrics{box: 20, radius: 5.5, icon: 14, font: 14, gap: 10}
	default:
		return metrics{box: 16, radius: 4.5, icon: 12, font: 14, gap: 8}
	}
}

var (
	checkIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	minusIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/></svg>`))
)

// New builds a checkbox bound to checked. Clicking or pressing Space
// automatically toggles checked and invokes OnChange.
func New(checked *ui.Signal[bool], opts ...Option) Checkbox {
	c := ui.Current()

	cfg := config{size: MD}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if checked == nil {
		return Checkbox{}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	el := ui.CheckboxBase(checked)
	if !el.Valid() {
		return Checkbox{Element: el, checked: checked}
	}

	m := metricsFor(cfg.size)
	tintFor := func(t theme.Theme) sty.Color {
		if cfg.tint.A != 0 {
			return cfg.tint
		}
		return t.Progress
	}

	align := sty.Center
	if cfg.description != nil && ui.Untrack(cfg.description) != "" {
		align = sty.Start
	}
	el.Style(sty.Shrink(0), sty.Gap(m.gap), sty.Align(align)).
		FocusRing(false).
		DimDisabled(false).
		Disabled(cfg.isDisabled).Style(sty.Cursor(sty.CursorPointer))
	if cfg.invalid != nil {
		el.Invalid(cfg.isInvalid)
	}
	if cfg.label != nil {
		el.Label(func() string {
			if s := cfg.label(); s != "" {
				return s
			}
			return cfg.name
		})
	} else if cfg.name != "" {
		el.Label(cfg.name)
	}

	el.Style(sty.Opacity(func() float32 {
		if cfg.isDisabled() {
			return .5
		}
		return 1
	}))
	active := func() bool { return checked.Get() || cfg.isIndeterminate() }
	target := func() float32 { return boolFloat(active()) }
	mixAnim := ui.AnimateTo(target, motion.Color)
	mark := ui.AnimateTo(target, motion.Toggle)
	ring := ui.AnimateTo(func() float32 { return boolFloat(el.FocusVisible() && !cfg.isDisabled()) }, motion.Color)
	hover := ui.NewSignal(false)
	el.OnHover(hover.Set)
	hoverMix := ui.NewAnimated(0, motion.Color)
	ui.Effect(func() {
		over := hover.Get()
		res := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, !cfg.isDisabled(), c.Preferences())
		target := float32(0)
		if over && res.Hover != feedback.None {
			target = 1
		}
		if res.Static || res.Hover == feedback.None {
			hoverMix.Jump(target)
		} else {
			hoverMix.Animate(target, res.Fade(over, false))
		}
	})
	press := motion.PressFeedback(el, .92, cfg.feedbackSource)
	glowAt := glow.TrackFeedback(el, cfg.feedbackSource)
	el.Children(func() {
		box := ui.Box().Style(sty.Width(m.box), sty.Height(m.box), sty.Shrink(0), sty.Radius(m.radius), sty.Align(sty.Center), sty.Justify(sty.Center))
		box.Style(sty.Scale(press))
		if cfg.description != nil {
			box.Style(sty.Dynamic(func() sty.Attr {
				if cfg.description() != "" {
					return sty.Margin(2, 0, 0, 0)
				}
				return sty.Margin(0)
			}))
		}
		var mat ui.Material
		ui.Effect(func() {
			t := readTheme()
			on := active()
			mat = liquid.PreserveInteraction(boxMaterial(t, cfg, m, tintFor(t), on), mat)
			box.Material(mat)
			box.Repaint()
		})
		ui.Effect(func() {
			readTheme()
			cfg.isInvalid()
			hover.Get()
			hoverMix.Get()
			mixAnim.Get()
			mark.Get()
			ring.Get()
			box.Repaint()
		})
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			tint := tintFor(t)
			hm := clamp(hoverMix.Peek(), 0, 1)
			fillMix := mixAnim.Peek()
			active := ui.Untrack(active)
			invalid := ui.Untrack(cfg.isInvalid)
			gs, gx, gy := glowAt()
			if mat == nil || p.Preferences().ReduceTransparency {
				offFill := t.Field.MixOklab(t.Hover, hm)
				onFill := tint.Alpha(t.PrimarySolid)
				fill := offFill.MixOklab(onFill, clamp(fillMix, 0, 1))
				edge := t.FieldEdge
				if invalid {
					edge = t.Destructive
				} else {
					edge = edge.MixOklab(theme.Mix(tint, t.PrimaryEdge, 55), clamp(fillMix, 0, 1))
					if active && hm > 0.004 {
						edge = edge.MixOklab(t.Foreground, 0.20*hm)
					}
				}
				top := face.FieldRim(t).MixOklab(t.PrimaryRim, clamp(fillMix, 0, 1))
				face.Control(p, r, m.radius, t.Hairline, fill, edge, []face.Line{{Y: t.Hairline, C: top}}, t)
			} else if invalid {
				p.Border(r, t.Destructive, t.Hairline, m.radius)
			}
			if gs > 0.004 {
				glow.Draw(p, r, m.radius, r.X+gx, r.Y+gy, gs, t.Dark)
			}
		})
		{
			box.DrawOver(func(p *ui.Painter, r ui.Rect) {
				focus := ring.Peek()
				if focus <= .01 {
					return
				}
				t := ui.Untrack(readTheme)
				off, w := float32(1), float32(2)
				p.Border(ui.Rect{X: r.X - off - w, Y: r.Y - off - w, W: r.W + 2*(off+w), H: r.H + 2*(off+w)}, t.FocusLine.Alpha(focus), w, m.radius+off+w)
				p.Border(ui.Rect{X: r.X - off, Y: r.Y - off, W: r.W + 2*off, H: r.H + 2*off}, t.Background.Alpha(focus), off, m.radius+off)
			})
		}
		box.Children(func() {
			ui.Show(cfg.isIndeterminate, func() {
				ui.Icon(minusIcon).Style(sty.Width(m.icon), sty.Height(m.icon), sty.TextColor(func() sty.Color { return readTheme().PrimaryText }), sty.Scale(mark.Get), sty.Opacity(func() float32 { return clamp(mark.Get(), 0, 1) }))
			}, func() {
				ui.Icon(checkIcon).Style(sty.Width(m.icon), sty.Height(m.icon), sty.TextColor(func() sty.Color { return readTheme().PrimaryText }), sty.Scale(mark.Get), sty.Opacity(func() float32 { return clamp(mark.Get(), 0, 1) }))
			})
		})
		if cfg.label != nil || cfg.description != nil {
			ui.Column().Style(sty.Gap(2)).Children(func() {
				if cfg.label != nil {
					ui.Show(func() bool { return cfg.label() != "" }, func() {
						ui.Text(cfg.label).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true))
					})
				}
				if cfg.description != nil {
					ui.Show(func() bool { return cfg.description() != "" }, func() {
						ui.Text(cfg.description).Style(sty.FontSize(max(m.font-1.5, 11.5)), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
					})
				}
			})
		}
	})

	if cfg.onChange != nil {
		el.OnChange(func() { cfg.onChange(checked.Peek()) })
	}
	return Checkbox{Element: el, checked: checked}
}

func boxMaterial(t theme.Theme, cfg config, m metrics, tint sty.Color, active bool) ui.Material {
	var matTint sty.Color
	if active {
		matTint = tint
	}
	switch cfg.resolveSkin() {
	case skinLiquid:
		return face.Liquid{Style: glass.Clear, Tint: matTint, Interactive: true}
	case skinLens:
		return liquid.Material{
			Style: liquid.Clear, Tint: matTint,
			Refraction: m.box * 0.6, Bezel: m.box * 0.35, Specular: true, Interactive: true,
		}
	case skinCustom:
		if cfg.face != nil {
			return cfg.face(t, active)
		}
	}
	return nil
}

func clamp(v, lo, hi float32) float32 { return min(max(v, lo), hi) }

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
