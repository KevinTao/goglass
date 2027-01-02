// Package sitecheck presents results supplied by the caller. Use New for a
// compact two-line tile, or compose ApplySurface, Dot, and Result in your own
// layout.
//
//	sitecheck.New("Google", sitecheck.Normal, 846*time.Millisecond)
//	sitecheck.New("Netflix", sitecheck.Timeout, 0)
//
//	row := ui.Row().Style(sty.Align(sty.Center), sty.Gap(8), sty.Padding(6, 10))
//	sitecheck.ApplySurface(row, sitecheck.Normal).Children(func() {
//		sitecheck.Dot(sitecheck.Normal)
//		ui.Text("Google")
//		sitecheck.Result(sitecheck.Normal, 846*time.Millisecond)
//	})
package sitecheck

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Status is the result of a site check. The caller chooses the latency threshold.
type Status uint8

const (
	Normal Status = iota
	Slow
	Timeout
)

// String returns the display name of a status.
func (s Status) String() string {
	switch s {
	case Normal:
		return "Normal"
	case Slow:
		return "Slow"
	case Timeout:
		return "Timeout"
	default:
		return "Unknown"
	}
}

// SiteCheck is a built site check tile.
type SiteCheck struct{ ui.Element }

// Option configures the tile's glass surface.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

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
	policy    face.SurfacePolicy
	skin      func() theme.Skin
	hasCustom bool
	material  ui.Material
}

// Skin switches between Solid, Liquid, and Lens in place. SkinDefault uses
// the default translucent control surface.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skin = read
		cfg.hasCustom = false
		cfg.material = nil
	})
}

// Solid selects the default translucent control surface.
func Solid[V ui.BoolValue](solid V) Option {
	return Skin(values.BoolSkin(solid, theme.SkinSolid, theme.SkinDefault))
}

// Liquid selects mygo's clear liquid glass surface.
func Liquid[V ui.BoolValue](enabled V) Option {
	return Skin(values.BoolSkin(enabled, theme.SkinLiquid, theme.SkinSolid))
}

// Lens selects goglass's clear liquid glass optics.
func Lens[V ui.BoolValue](enabled V) Option {
	return Skin(values.BoolSkin(enabled, theme.SkinLens, theme.SkinSolid))
}

// LiquidWith sets a custom glass surface. Nil restores the default surface.
func LiquidWith(material ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = nil
		cfg.hasCustom = true
		cfg.material = material
	})
}

func (cfg config) resolveSkin() skin {
	if cfg.hasCustom {
		return skinCustom
	}
	if cfg.skin == nil {
		return skinSolid
	}
	switch cfg.skin() {
	case theme.SkinLiquid:
		return skinLiquid
	case theme.SkinLens:
		return skinLens
	default:
		return skinSolid
	}
}

// ApplySurface gives an unstyled element the theme's control radius and tinted
// glass finish. The caller chooses its layout, spacing, and contents.
func ApplySurface(el ui.Element, status Status, opts ...Option) ui.Element {
	c := ui.Current()
	if !el.Valid() {
		return el
	}
	return applySurface(c, el, theme.Track(c), status, opts...)
}

func applySurface(c *ui.Context, el ui.Element, readTheme func() theme.Theme, status Status, opts ...Option) ui.Element {
	var cfg config
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}

	readTheme = cfg.policy.Bind(c, cfg.hasCustom, readTheme)
	el.Style(sty.Radius(func() float32 { return readTheme().ControlRadius }))

	paintSolid := func(p *ui.Painter, r ui.Rect) {
		t := theme.FromUI(p.Theme())
		t.FlatSurface = ui.Untrack(cfg.policy.Flat)
		accent := statusColor(status, t)
		fill := t.Control
		if p.Preferences().ReduceTransparency {
			bg := p.Theme().Background
			bg.A = 255
			fill = fill.Over(bg)
		}
		tint := accent.Alpha(0.08)
		face.Control(p, r, t.ControlRadius, t.Hairline, fill, sty.Transparent, nil, t)
		face.Control(p, r, t.ControlRadius, t.Hairline, tint, t.Edge, []face.Line{
			{Y: t.Hairline, C: t.ControlRim},
		}, t)
	}

	ui.Effect(func() {
		t := readTheme()
		sk := cfg.resolveSkin()
		switch {
		case t.FlatSurface || c.Preferences().ReduceTransparency:
			el.Material(nil).Draw(paintSolid)
		case sk == skinLiquid || sk == skinLens:
			el.Material(themedSurfaceMaterial{status: status, lens: sk == skinLens, paintSolid: paintSolid}).Draw(nil)
		case sk == skinCustom && cfg.material != nil:
			el.Material(cfg.material).Draw(nil)
		default:
			el.Material(nil).Draw(paintSolid)
		}
		el.Repaint()
	})
	return el
}

type themedSurfaceMaterial struct {
	status     Status
	lens       bool
	paintSolid func(p *ui.Painter, r ui.Rect)
}

func (m themedSurfaceMaterial) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	if p.Preferences().ReduceTransparency {
		m.paintSolid(p, r)
		return
	}
	t := theme.FromUI(p.Theme())
	tint := statusColor(m.status, t).Alpha(0.10)
	if m.lens {
		liquid.Material{
			Style: liquid.Clear, Tint: tint, Refraction: 16, Bezel: 7, Specular: true,
		}.PaintMaterial(p, r, radii)
		return
	}
	face.Liquid{Style: glass.Clear, Tint: tint}.PaintMaterial(p, r, radii)
}

// Dot draws a decorative status indicator. Pair it with visible or accessible
// status text so the result can be understood without color.
func Dot(status Status) ui.Element {
	c := ui.Current()
	readTheme := theme.Track(c)

	return ui.Box().Style(sty.Width(6), sty.Height(6), sty.Radius(3), sty.Shrink(0), sty.Background(func() sty.Color { return statusColor(status, readTheme()) })).Role(ui.RoleNone)
}

// ResultText formats a nonnegative latency in milliseconds for Normal and Slow.
// Other results are shown as the status name alone.
func ResultText(status Status, latency time.Duration) string {
	if (status == Normal || status == Slow) && latency >= 0 {
		return fmt.Sprintf("%d ms · %s", latency.Milliseconds(), status)
	}
	return status.String()
}

// Result draws the status and optional latency as themed, single-line text.
func Result(status Status, latency time.Duration) ui.Element {
	c := ui.Current()
	readTheme := theme.Track(c)

	return ui.Text(ResultText(status, latency)).Style(sty.FontSize(12), sty.FontWeight(500), sty.TextColor(func() sty.Color {
		t := readTheme()
		return statusColor(status, t).MixOklab(t.Foreground, 0.45)
	}), sty.SingleLine(true), sty.Ellipsis("…"), sty.Shrink(1), sty.MinWidth(0))
}

// New draws a two-line tile with the site name above its check result.
func New(site string, status Status, latency time.Duration, opts ...Option) SiteCheck {
	c := ui.Current()
	readTheme := theme.Track(c)

	result := ResultText(status, latency)
	el := ui.Column().Style(sty.Shrink(1), sty.MinWidth(0), sty.Padding(8, 10), sty.Gap(2), sty.Align(sty.Center)).Role(ui.RoleGroup).Label(site).Tooltip(result)
	if !el.Valid() {
		return SiteCheck{Element: el}
	}
	applySurface(c, el, readTheme, status, opts...)
	el.Children(func() {
		ui.Text(site).Style(sty.FontSize(13), sty.FontWeight(600), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true), sty.Ellipsis("…"), sty.Shrink(1), sty.MinWidth(0))
		ui.Row().Style(sty.Shrink(1), sty.MinWidth(0), sty.Gap(4), sty.Align(sty.Center)).Children(func() {
			Dot(status)
			Result(status, latency)
		})
	})
	return SiteCheck{Element: el}
}

func statusColor(status Status, t theme.Theme) sty.Color {
	switch status {
	case Normal:
		if t.Dark {
			return sty.Oklch(0.72, 0.16, 150)
		}
		return sty.Oklch(0.55, 0.16, 150)
	case Slow, Timeout:
		if t.Dark {
			return sty.Oklch(0.78, 0.15, 78)
		}
		return sty.Oklch(0.62, 0.16, 75)
	default:
		return t.MutedText
	}
}
