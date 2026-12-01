// Package checkbox draws Solid Glass's checkbox — a rounded square of glass
// with a spring-animated check or indeterminate mark — for mygo's native UI.
//
//	agree := false
//	checkbox.New(c, &agree, checkbox.Label("Accept terms"))
//
// Behaviour — clicking, Space, focus and assistive technology's checkbox role —
// comes from ui.CheckboxBase. The box has the same three faces as every other
// goglass component: Solid (default), Liquid, Lens and LiquidWith.
package checkbox

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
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
func Label(text string) Option {
	return optionFunc(func(cfg *config) { cfg.label = text })
}

// Description sets a secondary muted line below the label.
func Description(text string) Option {
	return optionFunc(func(cfg *config) { cfg.description = text })
}

// Name sets the accessible name for a checkbox without a visible label.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Indeterminate draws a mixed horizontal bar instead of a checkmark.
func Indeterminate(mixed bool) Option {
	return optionFunc(func(cfg *config) { cfg.indeterminate = mixed })
}

// Tint sets the checked fill color (theme.Progress by default).
func Tint(color ui.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Disabled disables clicks and focus at half opacity.
func Disabled(disabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = disabled })
}

// Invalid highlights the box in the theme's destructive color.
func Invalid(invalid bool) Option {
	return optionFunc(func(cfg *config) { cfg.invalid = invalid })
}

// Solid draws the checkbox as the stylesheet does (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the checkbox on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the checkbox with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Face builds a custom material for the checkbox box.
type Face func(t theme.Theme, active bool) ui.Material

// LiquidWith draws the checkbox box with a caller-provided material.
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.face = face
	})
}

// OnChange runs fn with the new state when the user toggles the checkbox.
func OnChange(fn func(checked bool)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	size          Size
	label         string
	description   string
	name          string
	indeterminate bool
	tint          ui.Color
	disabled      bool
	invalid       bool
	skin          skin
	face          Face
	onChange      func(bool)
}

// Checkbox is a built checkbox element.
type Checkbox struct {
	ui.Element
	checked *bool
}

// Checked reports whether the checkbox is currently checked.
func (cb Checkbox) Checked() bool {
	if cb.checked == nil {
		return false
	}
	return *cb.checked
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

// New builds a checkbox bound to *checked.
func New(c *ui.Context, checked *bool, opts ...Option) Checkbox {
	cfg := config{size: MD}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if checked == nil {
		return Checkbox{}
	}

	el := ui.CheckboxBase(c, checked)
	if !el.Valid() {
		return Checkbox{Element: el, checked: checked}
	}

	t := theme.Resolve(c)
	m := metricsFor(cfg.size)
	tint := cfg.tint
	if tint == ui.Transparent {
		tint = t.Progress
	}

	align := ui.Center
	if cfg.description != "" {
		align = ui.Start
	}
	el.Shrink(0).
		Gap(m.gap).
		AlignItems(align).
		FocusRing(false).
		DimDisabled(false).
		Disabled(cfg.disabled).
		Cursor(ui.CursorPointer)
	if cfg.invalid {
		el.Invalid(true)
	}
	accName := cfg.label
	if accName == "" {
		accName = cfg.name
	}
	if accName != "" {
		el.Label(accName)
	}

	enabled := el.AnimateTo("gg:cb-on", boolFloat(!cfg.disabled), motion.Color)
	if enabled < 1 {
		el.Opacity(0.5 + 0.5*enabled)
	}

	active := *checked || cfg.indeterminate
	fillMix := el.AnimateTo("gg:cb-active", boolFloat(active), motion.Color)
	markScale := el.AnimateTo("gg:cb-mark", boolFloat(active), motion.Toggle)
	focus := el.AnimateTo("gg:cb-focus", boolFloat(el.FocusVisible() && !cfg.disabled), motion.Color)
	hovered := el.Hovered() && !cfg.disabled
	button, held := el.PressedButton()
	pressed := held && button == 0 && !cfg.disabled
	boxScale := motion.PressScale(el, "gg:cb-press", pressed, 0.92)
	gs, gx, gy := glow.Apply(el, pressed)

	mat := boxMaterial(t, cfg, m, tint, active)
	el.Children(func() {
		box := ui.Box(c).Size(m.box, m.box).Shrink(0).Radius(m.radius).
			AlignItems(ui.Center).Justify(ui.Center)
		if boxScale != 1 {
			box.Scale(boxScale, boxScale)
		}
		if cfg.description != "" {
			box.Margin(2, 0, 0, 0)
		}
		if mat != nil {
			box.Material(mat)
		}
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			if mat == nil || p.Preferences().ReduceTransparency {
				offFill := t.Field
				if hovered && !active {
					offFill = t.Hover
				}
				onFill := tint.Alpha(t.PrimarySolid)
				fill := offFill.MixOklab(onFill, clamp(fillMix, 0, 1))
				edge := t.FieldEdge
				if cfg.invalid {
					edge = t.Destructive
				} else {
					edge = edge.MixOklab(theme.Mix(tint, t.PrimaryEdge, 55), clamp(fillMix, 0, 1))
				}
				top := t.FieldRim.MixOklab(t.PrimaryRim, clamp(fillMix, 0, 1))
				face.Draw(p, r, m.radius, t.Hairline, fill, edge, []face.Line{{Y: t.Hairline, C: top}}, 1)
			} else if cfg.invalid {
				p.Stroke(r, t.Destructive, m.radius, t.Hairline)
			}
			if gs > 0.004 {
				glow.Draw(p, r, m.radius, r.X+gx, r.Y+gy, gs, t.Dark)
			}
		})
		if focus > 0.01 {
			box.DrawOver(func(p *ui.Painter, r ui.Rect) {
				off, w := float32(1), float32(2)
				p.Stroke(ui.Rect{X: r.X - off - w, Y: r.Y - off - w, W: r.W + 2*(off+w), H: r.H + 2*(off+w)},
					t.FocusLine.Alpha(focus), m.radius+off+w, w)
				p.Stroke(ui.Rect{X: r.X - off, Y: r.Y - off, W: r.W + 2*off, H: r.H + 2*off},
					t.Background.Alpha(focus), m.radius+off, off)
			})
		}
		if markScale > 0.05 {
			ico := checkIcon
			if cfg.indeterminate {
				ico = minusIcon
			}
			box.Children(func() {
				ui.Icon(c, ico).Size(m.icon, m.icon).
					TextColor(t.PrimaryText).
					Scale(markScale, markScale).
					Opacity(clamp(markScale, 0, 1))
			})
		}
		if cfg.label != "" || cfg.description != "" {
			ui.Column(c).Gap(2).Children(func() {
				if cfg.label != "" {
					ui.Text(c, cfg.label).FontSize(m.font).FontWeight(500).TextColor(t.Foreground).SingleLine()
				}
				if cfg.description != "" {
					ui.Text(c, cfg.description).FontSize(max(m.font-1.5, 11.5)).TextColor(t.MutedText)
				}
			})
		}
	})

	if el.Changed() && cfg.onChange != nil {
		cfg.onChange(*checked)
	}
	return Checkbox{Element: el, checked: checked}
}

func boxMaterial(t theme.Theme, cfg config, m metrics, tint ui.Color, active bool) ui.Material {
	var matTint ui.Color
	if active {
		matTint = tint
	}
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Style: glass.Clear, Tint: matTint, Interactive: true}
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
