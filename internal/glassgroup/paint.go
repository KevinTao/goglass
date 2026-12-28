package glassgroup

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

type Skin uint8

const (
	Solid Skin = iota
	Liquid
	Lens
	Custom
)

func MaterialFor(s Skin, custom liquid.Material, t theme.Theme) liquid.Material {
	switch s {
	case Custom:
		return custom
	case Solid:
		return liquid.Material{
			Style:      liquid.Regular,
			Refraction: 16,
			Bezel:      12,
			Specular:   true,
			Dispersion: 0,
		}
	case Liquid:
		return liquid.Material{
			Style:      liquid.Clear,
			Refraction: 24,
			Bezel:      14,
			Specular:   true,
			Dispersion: 0.10,
		}
	default: // Lens
		refraction := float32(28)
		if t.Dark {
			refraction = 24
		}
		return liquid.Material{
			Style:      liquid.Regular,
			Refraction: refraction,
			Bezel:      15,
			Specular:   true,
			Dispersion: 0.16,
		}
	}
}

// Face is a snapshot of a single control's surface. A zero Tint uses theme tokens.
type Face struct {
	Tint             sty.Color
	Hover, Press     float32
	Disabled, Active bool
}

func (it Face) fill(t theme.Theme) sty.Color {
	if it.Tint.A != 0 {
		return it.Tint
	}
	return t.Control
}

func (it Face) MorphTint(s Skin, t theme.Theme) sty.Color {
	if s == Solid {
		return it.solidMorphTint(t)
	}
	return it.liquidTint(t)
}

func (it Face) solidMorphTint(t theme.Theme) sty.Color {
	base := it.fill(t)
	if it.Tint.A == 0 && it.Active {
		base = base.MixOklab(t.Progress, 0.22)
	}
	if it.Disabled {
		return base.Alpha(0.55)
	}
	if it.Hover > 0.004 {
		base = base.MixOklab(sty.RGB(255, 255, 255), it.Hover*0.12)
	}
	if it.Press > 0.004 {
		base = base.MixOklab(sty.RGB(255, 255, 255), it.Press*0.08)
	}
	return base
}

func (it Face) liquidTint(t theme.Theme) sty.Color {
	base := it.fill(t)
	if it.Tint.A == 0 {
		if it.Active {
			base = t.Progress.Alpha(0.28)
		} else if t.Dark {
			base = sty.RGB(255, 255, 255).Alpha(0.10)
		} else {
			base = sty.RGB(255, 255, 255).Alpha(0.32)
		}
	} else {
		// Semantic or custom tint: translucent enough to keep liquid refraction visible.
		alpha := float32(0.76)
		if t.Dark {
			alpha = 0.68
		}
		base = base.Alpha(alpha)
	}
	if it.Disabled {
		return base.Alpha(0.55)
	}
	if it.Hover > 0.004 {
		bright := sty.RGB(255, 255, 255)
		if !t.Dark && it.Tint.A == 0 {
			bright = t.Foreground
			base = base.MixOklab(bright.Alpha(0.14), it.Hover*0.45)
		} else {
			base = base.MixOklab(bright, it.Hover*0.14)
		}
	}
	if it.Press > 0.004 {
		base = base.MixOklab(sty.RGB(255, 255, 255), it.Press*0.10)
	}
	return base
}

func (it Face) PaintSolid(p *ui.Painter, box ui.Rect, radii [4]float32, t theme.Theme) {
	fill := it.fill(t)
	edge := t.Edge
	rim := t.ControlRim
	if it.Tint.A == 0 {
		if it.Active {
			fill = fill.MixOklab(t.Progress, 0.22)
			edge = t.Progress.Alpha(0.45)
		}
	} else {
		edge = fill.MixOklab(sty.RGB(255, 255, 255), 0.25).Alpha(0.55)
		rim = sty.RGB(255, 255, 255).Alpha(0.42)
	}
	if !it.Disabled && it.Hover > 0.004 {
		fill = fill.MixOklab(sty.RGB(255, 255, 255), it.Hover*0.12)
	}
	if it.Disabled {
		fill = fill.Alpha(0.55)
		edge = edge.Alpha(0.55)
		rim = rim.Alpha(0.4)
	}
	if t.Contact.A > 0 && !it.Disabled {
		p.Shadow(box, min(radii[0], radii[1]), 0, 1, 3, 0, t.Contact)
	}
	face.LiftedControl(p, box, radii, t, fill, edge, rim, it.Press)
}

func (it Face) PaintFlat(p *ui.Painter, box ui.Rect, radii [4]float32, t theme.Theme) {
	fill := it.fill(t)
	edge := t.Border
	if it.Tint.A == 0 && it.Active {
		fill = fill.MixOklab(t.Progress, 0.20)
		edge = t.Progress.Alpha(0.55)
	}
	if !it.Disabled && it.Hover > 0.004 {
		fill = fill.MixOklab(t.Hover, it.Hover*0.6)
	}
	if it.Disabled {
		fill = fill.Alpha(0.55)
		edge = edge.Alpha(0.55)
	}
	width := t.Hairline
	prefs := p.Preferences()
	if prefs.ReduceTransparency || prefs.HighContrast {
		bg := p.Theme().Background
		bg.A = 255
		fill = fill.Over(bg)
		edge = t.Foreground
		if prefs.HighContrast {
			width = max(width, 2)
		}
	}
	corner.Fill(p, box, radii, fill)
	corner.Stroke(p, box, radii, width, edge)
}
