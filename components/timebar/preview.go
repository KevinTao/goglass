package timebar

import (
	"math"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// PreviewValue describes the visible date, which can differ from the selection.
// Index is zero-based. New fills Day and NewDiscrete fills Tick. Text is the
// formatted day or the supplied tick label.
type PreviewValue struct {
	Index    int
	Text     string
	Day      time.Time
	Tick     Tick
	Dragging bool
}

// Preview customizes the floating date. Pass it directly to New or NewDiscrete.
// Style applies to the glass container and TextStyle to both rolling lines.
// TintFunc overrides Tint. Content replaces the lines with non-interactive
// children and receives a live reader for the duration of the preview.
//
//	timebar.Preview{Content: func(value ui.Reader[timebar.PreviewValue]) {
//	    ui.Text(func() string { return value.Get().Text })
//	}}
type Preview struct {
	Tint      sty.Color
	TintFunc  func() sty.Color
	Style     []sty.Attr
	TextStyle []sty.Attr
	Content   func(ui.Reader[PreviewValue])
}

func (p Preview) apply(cfg *config) { cfg.preview = p }

// PreviewBlur sets the built-in date glass's backdrop blur in DIPs. The
// default is the theme's panel blur. Zero removes the frost. Accepts signals.
func PreviewBlur[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.previewBlur = read })
}

// PreviewGap adjusts the distance from the tallest tick to the preview in
// DIPs (default 12). Accepts signals.
func PreviewGap[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.previewGap = read })
}

// ShowPreview toggles the floating date without changing input, the tick
// wave or the value exposed to assistive technology. Defaults to true.
func ShowPreview[V ui.BoolValue](show V) Option {
	read := values.Bool(show)
	return optionFunc(func(cfg *config) { cfg.showPreview = read })
}

func dimension(read func() float32, fallback float32) float32 {
	if read != nil {
		if v := read(); !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) {
			return max(0, v)
		}
	}
	return fallback
}

// A flat preview still follows the caller's radius and the system outline.
type flatPreview struct {
	theme theme.Theme
	fill  sty.Color
}

func (m flatPreview) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	face.FlatSurfaceFill(p, r, radii[0], m.theme, m.fill, m.theme.PopoverEdge)
}

func (b *TimeBar) previewMaterial(t theme.Theme, prefs ui.Preferences) ui.Material {
	skin := b.cfg.resolveSkin()
	if skin == skinCustom && b.cfg.face.Label != nil && !prefs.ReduceTransparency && !prefs.HighContrast {
		return b.cfg.face.Label
	}
	tint := b.cfg.preview.Tint
	if read := b.cfg.preview.TintFunc; read != nil {
		tint = read()
	}
	if t.FlatSurface || prefs.HighContrast || prefs.ReduceTransparency {
		if tint.A == 0 {
			tint = t.Popover
		}
		return flatPreview{t, tint}
	}
	// The label is small enough that a control's clear bezel would reveal
	// individual lines of text behind the date. Frost only the backdrop, using
	// one Regular glass pass with a shallower bevel for the denser finishes.
	mat := liquid.Material{Style: liquid.Regular, Specular: true, AdaptiveRim: true, BezelProfile: liquid.BezelSoft}
	var weight float32
	switch skin {
	case skinLens:
		mat.Refraction, mat.Bezel, mat.Dispersion = 12, 6, .22
		weight = .64
	case skinLiquid:
		mat.Refraction, mat.Bezel, mat.Dispersion = 8, 5, .12
		weight = .70
	default:
		mat.Refraction, mat.Bezel, mat.Dispersion = 4, 4, -1
		weight = .82
	}
	if tint.A == 0 {
		tint = t.Popover.Alpha(weight)
	}
	mat.Tint = tint
	return mat.WithBackdropBlur(dimension(b.cfg.previewBlur, t.Blur))
}

func (b *TimeBar) label(c *ui.Context) {
	a := &b.st.anim
	preview := b.cfg.preview
	pill := ui.Box().IgnoreInput(true).AccessHidden(true).Style(
		sty.Padding(5, 11), sty.Width(sty.MaxContent), sty.Radius(func() float32 { return b.readTheme().ControlRadius }),
		sty.TextColor(func() sty.Color { return b.readTheme().Foreground }),
		sty.Dynamic(func() sty.Attr {
			t := b.readTheme()
			prefs := c.Preferences()
			if t.FlatSurface || prefs.ReduceTransparency || prefs.HighContrast {
				return sty.Of()
			}
			return sty.Shadow(sty.BoxShadow{Y: 4, Blur: 12, Spread: -4, Color: t.Shade})
		}),
	)
	pill.Style(preview.Style...)
	ui.Effect(func() {
		pill.Material(b.previewMaterial(b.readTheme(), c.Preferences()))
	})
	railSize, pillSize := b.Size(), pill.Size()
	pill.Style(sty.Position(sty.Absolute), sty.Opacity(a.label.Get), sty.Dynamic(func() sty.Attr {
		bounds := railSize.Get()
		m := metricsFor(b.cfg, ui.Rect{W: bounds.Width, H: bounds.Height}, b.days)
		measured := pillSize.Get()
		span := measured.Width
		if m.vertical {
			span = measured.Height
		}
		// Allow for a wide custom date and keep the same inset on every dock.
		lo := min(span/2+8, m.length/2)
		at := clamp(a.position.Get(), lo, m.length-lo)
		offset := peakLength(m.thickness) + dimension(b.cfg.previewGap, labelGap)
		switch b.cfg.dock {
		case Right:
			return sty.Of(sty.Left(m.thickness-offset), sty.Top(at), sty.TranslatePercent(-100, -50))
		case Left:
			return sty.Of(sty.Left(offset), sty.Top(at), sty.TranslatePercent(0, -50))
		case Top:
			return sty.Of(sty.Left(at), sty.Top(offset), sty.TranslatePercent(-50, 0))
		default:
			return sty.Of(sty.Left(at), sty.Top(m.thickness-offset), sty.TranslatePercent(-50, -100))
		}
	}))
	pill.Children(func() {
		if preview.Content != nil {
			preview.Content(a.current)
			return
		}
		text := sty.Of(sty.FontSize(12), sty.FontWeight(600), sty.NoWrap(true), sty.FontFeatures("tnum"), sty.Of(preview.TextStyle...))
		line := func() string { return a.current.Get().Text }
		ui.Box().Style(sty.MinHeight(16), sty.Overflow(sty.Clip), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
			// Only the sizing line participates in layout, including custom typography.
			ui.Text(line).Style(text, sty.Opacity(0))
			ui.Show(func() bool { return a.previous.Get() != "" && a.roll.Get() < .999 }, func() {
				ui.Text(a.previous).Style(text, sty.Position(sty.Absolute), sty.Dynamic(func() sty.Attr {
					v := a.roll.Get()
					return sty.Of(sty.Opacity(1-v), sty.TranslatePercent(0, -a.direction.Get()*v*100))
				}))
			})
			ui.Text(line).Style(text, sty.Position(sty.Absolute), sty.Opacity(a.roll.Get), sty.Dynamic(func() sty.Attr {
				return sty.TranslatePercent(0, a.direction.Get()*(1-a.roll.Get())*100)
			}))
		})
	})
}
