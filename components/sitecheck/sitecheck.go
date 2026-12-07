// Package sitecheck presents results supplied by the caller. Use New for a
// compact two-line tile, or compose ApplySurface, Dot, and Result in your own
// layout.
//
//	sitecheck.New(c, "Google", sitecheck.Normal, 846*time.Millisecond)
//	sitecheck.New(c, "Netflix", sitecheck.Timeout, 0)
//
//	row := ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(6, 10)
//	sitecheck.ApplySurface(c, row, sitecheck.Normal).Children(func() {
//		sitecheck.Dot(c, sitecheck.Normal)
//		ui.Text(c, "Google")
//		sitecheck.Result(c, sitecheck.Normal, 846*time.Millisecond)
//	})
package sitecheck

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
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

type config struct {
	skin     skin
	material ui.Material
}

// Solid selects the default translucent control surface.
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid selects mygo's clear liquid glass surface.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinSolid
		if liquid {
			cfg.skin = skinLiquid
		}
	})
}

// Lens selects goglass's clear liquid glass optics.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinSolid
		if lens {
			cfg.skin = skinLens
		}
	})
}

// LiquidWith sets a custom glass surface. Nil restores the default surface.
func LiquidWith(material ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.material = material
	})
}

// ApplySurface gives an unstyled element the theme's control radius and tinted
// glass finish. The caller chooses its layout, spacing, and contents.
func ApplySurface(c *ui.Context, el ui.Element, status Status, opts ...Option) ui.Element {
	if !el.Valid() {
		return el
	}
	var cfg config
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	accent := statusColor(status, t)
	radius := t.ControlRadius
	el.Radius(radius)

	var material ui.Material
	if !c.Preferences().ReduceTransparency {
		tint := accent.Alpha(0.10)
		switch cfg.skin {
		case skinLiquid:
			material = glass.Glass{Style: glass.Clear, Tint: tint}
		case skinLens:
			material = liquid.Material{
				Style: liquid.Clear, Tint: tint, Refraction: 16, Bezel: 7, Specular: true,
			}
		case skinCustom:
			material = cfg.material
		}
	}
	if material != nil {
		return el.Material(material)
	}
	// The translucent control surface can sit on a backdrop supplied by the caller.
	fill := face.FlatFill(c, t.Control)
	tint := accent.Alpha(0.08)
	return el.Draw(func(p *ui.Painter, r ui.Rect) {
		face.Draw(p, r, radius, t.Hairline, fill, ui.Transparent, nil, 1)
		face.Draw(p, r, radius, t.Hairline, tint, t.Edge, []face.Line{
			{Y: t.Hairline, C: t.ControlRim},
		}, 1)
	})
}

// Dot draws a decorative status indicator. Pair it with visible or accessible
// status text so the result can be understood without color.
func Dot(c *ui.Context, status Status) ui.Element {
	return ui.Box(c).Size(6, 6).Radius(3).Shrink(0).
		Background(statusColor(status, theme.Resolve(c))).Role(ui.RoleNone)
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
func Result(c *ui.Context, status Status, latency time.Duration) ui.Element {
	t := theme.Resolve(c)
	color := statusColor(status, t).MixOklab(t.Foreground, 0.45)
	return ui.Text(c, ResultText(status, latency)).FontSize(12).FontWeight(500).TextColor(color).
		SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
}

// New draws a two-line tile with the site name above its check result.
func New(c *ui.Context, site string, status Status, latency time.Duration, opts ...Option) SiteCheck {
	t := theme.Resolve(c)
	result := ResultText(status, latency)
	el := ui.Column(c).Shrink(1).MinWidth(0).Padding(8, 10).Gap(2).
		AlignItems(ui.Center).Role(ui.RoleGroup).Label(site).Description(result).Tooltip(site + " · " + result)
	if !el.Valid() {
		return SiteCheck{Element: el}
	}
	ApplySurface(c, el, status, opts...)
	el.Children(func() {
		ui.Text(c, site).FontSize(13).FontWeight(600).TextColor(t.Foreground).
			SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
		ui.Row(c).Shrink(1).MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
			Dot(c, status)
			Result(c, status, latency)
		})
	})
	return SiteCheck{Element: el}
}

func statusColor(status Status, t theme.Theme) ui.Color {
	switch status {
	case Normal:
		if t.Dark {
			return ui.Oklch(0.72, 0.16, 150)
		}
		return ui.Oklch(0.55, 0.16, 150)
	case Slow, Timeout:
		if t.Dark {
			return ui.Oklch(0.78, 0.15, 78)
		}
		return ui.Oklch(0.62, 0.16, 75)
	default:
		return t.MutedText
	}
}
