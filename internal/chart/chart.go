// Package chart holds shared utilities for goglass's data visualization
// components (linechart, barchart): OKLCH palettes, nice axis tick scaling,
// compact number formatting, glass container framing across Solid/Liquid/Lens
// skins, and floating glass tooltips.
package chart

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Skin selects which of the three glass faces a chart wears.
type Skin uint8

const (
	SkinSolid Skin = iota
	SkinLiquid
	SkinLens
	SkinCustom
)

// LegendPos places the legend relative to the chart plot area.
type LegendPos uint8

const (
	LegendTop LegendPos = iota
	LegendBottom
	LegendRight
)

// ReferenceLine draws a horizontal or vertical threshold/target line across the
// plot area.
type ReferenceLine struct {
	Value  float64
	Label  string
	Color  sty.Color // zero uses theme Destructive/Link accent
	Dashed bool
}

// TooltipItem is one series row inside a floating chart tooltip.
type TooltipItem struct {
	Name  string
	Value string
	Color sty.Color
}

var (
	lightPalette = []sty.Color{
		sty.Oklch(0.58, 0.17, 250), // azure
		sty.Oklch(0.60, 0.16, 160), // emerald
		sty.Oklch(0.58, 0.18, 300), // violet
		sty.Oklch(0.68, 0.17, 65),  // amber
		sty.Oklch(0.60, 0.20, 18),  // coral rose
		sty.Oklch(0.60, 0.14, 205), // cyan
		sty.Oklch(0.55, 0.18, 275), // indigo
		sty.Oklch(0.64, 0.16, 130), // lime
	}
	darkPalette = []sty.Color{
		sty.Oklch(0.73, 0.15, 245), // bright azure
		sty.Oklch(0.74, 0.15, 162), // bright emerald
		sty.Oklch(0.74, 0.16, 300), // bright violet
		sty.Oklch(0.79, 0.15, 72),  // bright amber
		sty.Oklch(0.73, 0.17, 18),  // bright rose
		sty.Oklch(0.75, 0.13, 205), // bright cyan
		sty.Oklch(0.71, 0.16, 275), // bright indigo
		sty.Oklch(0.77, 0.15, 132), // bright lime
	}
)

// DefaultPalette returns goglass's built-in OKLCH chart series colors tuned for
// light or dark glass surfaces.
func DefaultPalette(dark bool) []sty.Color {
	if dark {
		return darkPalette
	}
	return lightPalette
}

// SeriesColor resolves a series' color: explicit if non-transparent, otherwise
// cycling through palette (or DefaultPalette when palette is empty).
func SeriesColor(explicit sty.Color, palette []sty.Color, index int, dark bool) sty.Color {
	if explicit.A > 0 {
		return explicit
	}
	if len(palette) == 0 {
		palette = DefaultPalette(dark)
	}
	return palette[index%len(palette)]
}

// Scale describes a computed numeric axis range and its tick values.
type Scale struct {
	Min   float64
	Max   float64
	Step  float64
	Ticks []float64
}

// Norm maps v to [0, 1] within [Min, Max].
func (s Scale) Norm(v float64) float32 {
	span := s.Max - s.Min
	if span <= 0 {
		return 0
	}
	return float32((v - s.Min) / span)
}

// ComputeScale calculates nice human-readable axis bounds and ticks for a data
// range. tickCount defaults to 5 when <= 1.
func ComputeScale(dataMin, dataMax float64, tickCount int, includeZero bool, hasMin, hasMax bool, fixedMin, fixedMax float64) Scale {
	if tickCount <= 1 {
		tickCount = 5
	}
	lo, hi := dataMin, dataMax
	if math.IsNaN(lo) || math.IsInf(lo, 0) || math.IsNaN(hi) || math.IsInf(hi, 0) {
		lo, hi = 0, 100
	}
	if includeZero {
		if lo > 0 {
			lo = 0
		}
		if hi < 0 {
			hi = 0
		}
	}
	if hasMin {
		lo = fixedMin
	}
	if hasMax {
		hi = fixedMax
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	if lo == hi {
		if lo == 0 {
			hi = 10
		} else {
			pad := math.Abs(lo) * 0.2
			if pad == 0 {
				pad = 1
			}
			if !hasMin {
				lo -= pad
			}
			if !hasMax {
				hi += pad
			}
			if lo == hi {
				hi = lo + 1
			}
		}
	}

	rawStep := (hi - lo) / float64(tickCount-1)
	step := niceNum(rawStep, true)
	if step <= 0 {
		step = 1
	}

	niceMin := lo
	if !hasMin {
		niceMin = math.Floor(lo/step) * step
	}
	niceMax := hi
	if !hasMax {
		niceMax = math.Ceil(hi/step) * step
	}
	if niceMax <= niceMin {
		niceMax = niceMin + step
	}

	var ticks []float64
	if hasMin || hasMax {
		// Evenly spaced ticks between fixed bounds.
		exactStep := (niceMax - niceMin) / float64(tickCount-1)
		for i := 0; i < tickCount; i++ {
			v := niceMin + float64(i)*exactStep
			if math.Abs(v) < 1e-12*step {
				v = 0
			}
			ticks = append(ticks, v)
		}
		return Scale{Min: niceMin, Max: niceMax, Step: exactStep, Ticks: ticks}
	}

	eps := step * 1e-6
	for v := niceMin; v <= niceMax+eps && len(ticks) < 32; v += step {
		val := v
		if math.Abs(val) < 1e-12*step {
			val = 0
		}
		ticks = append(ticks, val)
	}
	return Scale{Min: niceMin, Max: niceMax, Step: step, Ticks: ticks}
}

func niceNum(x float64, round bool) float64 {
	if x <= 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return 1
	}
	exp := math.Floor(math.Log10(x))
	f := x / math.Pow(10, exp)
	var nf float64
	if round {
		switch {
		case f < 1.5:
			nf = 1
		case f < 3:
			nf = 2
		case f < 7:
			nf = 5
		default:
			nf = 10
		}
	} else {
		switch {
		case f <= 1:
			nf = 1
		case f <= 2:
			nf = 2
		case f <= 5:
			nf = 5
		default:
			nf = 10
		}
	}
	return nf * math.Pow(10, exp)
}

// FormatNumber produces a concise human-readable tick or tooltip number.
func FormatNumber(v float64) string {
	if math.IsNaN(v) {
		return "—"
	}
	if math.IsInf(v, 1) {
		return "+∞"
	}
	if math.IsInf(v, -1) {
		return "-∞"
	}
	if math.Abs(v) < 1e-12 {
		return "0"
	}
	abs := math.Abs(v)
	switch {
	case abs >= 1e9:
		return trimZero(fmt.Sprintf("%.1f", v/1e9)) + "B"
	case abs >= 1e6:
		return trimZero(fmt.Sprintf("%.1f", v/1e6)) + "M"
	case abs >= 1e4:
		return trimZero(fmt.Sprintf("%.1f", v/1e3)) + "k"
	case abs >= 100:
		return trimZero(fmt.Sprintf("%.1f", v))
	case abs >= 1:
		return trimZero(fmt.Sprintf("%.2f", v))
	default:
		return strconv.FormatFloat(v, 'g', 3, 64)
	}
}

func trimZero(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" {
		return "0"
	}
	return s
}

// SkinFromTheme maps a theme.Skin onto a chart.Skin.
func SkinFromTheme(s theme.Skin) Skin {
	switch s {
	case theme.SkinLiquid:
		return SkinLiquid
	case theme.SkinLens:
		return SkinLens
	default:
		return SkinSolid
	}
}

// ApplyFrame configures a chart container element with the Solid, Liquid, Lens,
// or custom glass card surface.
func ApplyFrame(el ui.Element, readTheme func() theme.Theme, radius func(theme.Theme) float32, skin Skin, custom ui.Material) {
	ApplyFrameReactive(el, readTheme, radius, func() Skin { return skin }, custom)
}

// ApplyFrameReactive configures a chart container element whose surface
// material updates in place whenever skinFn or the active theme changes.
func ApplyFrameReactive(el ui.Element, readTheme func() theme.Theme, radius func(theme.Theme) float32, skinFn func() Skin, custom ui.Material) {
	radFor := func(t theme.Theme) float32 {
		if radius != nil {
			return radius(t)
		}
		return t.Radius * 1.4
	}
	el.Style(sty.Radius(func() float32 { return radFor(readTheme()) }))
	var drawSolid bool
	var prevMat ui.Material
	ui.Effect(func() {
		readTheme()
		var mat ui.Material
		switch skinFn() {
		case SkinLiquid:
			mat = face.Liquid{}
		case SkinLens:
			mat = liquid.Material{Style: liquid.Regular, Refraction: 44, Bezel: 20, BezelProfile: liquid.BezelSoft, Specular: true}.Enhanced()
		case SkinCustom:
			if custom != nil {
				mat = custom
			} else {
				mat = face.Liquid{}
			}
		}
		if mat != nil {
			drawSolid = false
			mat = liquid.PreserveInteraction(mat, prevMat)
			prevMat = mat
			el.Material(mat)
		} else {
			drawSolid = true
			prevMat = nil
			face.ApplySurfacePane(el, readTheme, func(t theme.Theme) (float32, sty.Color) { return t.Blur, t.Card })
		}
		el.Repaint()
	})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if !drawSolid {
			return
		}
		t := ui.Untrack(readTheme)
		card.Edge(t, radFor(t))(p, r)
	})
	el.Style(sty.Dynamic(func() sty.Attr {
		t := readTheme()
		return sty.Shadow(sty.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: t.Contact}, sty.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: -14, Color: t.Shade})
	}))
}

// DrawDashedLine paints a dashed horizontal or vertical line between two points.
func DrawDashedLine(p *ui.Painter, x0, y0, x1, y1, width float32, c sty.Color, dash, gap float32) {
	var path ui.Path
	path.MoveTo(x0, y0).LineTo(x1, y1).Dash(0, dash, gap)
	p.StrokePath(&path, width, c)
}

// DrawTooltip renders a floating glass tooltip near anchor, clamped within
// bounds so it never clips outside the plot or card.
func DrawTooltip(p *ui.Painter, bounds ui.Rect, anchor ui.Point, title string, items []TooltipItem, t theme.Theme, skin Skin) {
	DrawTooltipAlpha(p, bounds, anchor, title, items, t, skin, 1)
}

// DrawTooltipAlpha renders a floating glass tooltip with an animated opacity in
// [0, 1] and subtle vertical lift as it fades in/out.
func DrawTooltipAlpha(p *ui.Painter, bounds ui.Rect, anchor ui.Point, title string, items []TooltipItem, t theme.Theme, skin Skin, alpha float32) {
	alpha = max(0, min(1, alpha))
	if alpha <= 0.01 || (len(items) == 0 && title == "") {
		return
	}

	const (
		padX     = float32(10)
		padY     = float32(8)
		gapY     = float32(4)
		dotSize  = float32(7)
		dotGap   = float32(7)
		colGap   = float32(14)
		titleSz  = float32(11.5)
		rowSz    = float32(11.5)
		tipRad   = float32(9)
		anchorDx = float32(12)
	)

	var contentW, contentH float32
	if title != "" {
		tw, th := Measure(p, 0, ui.Span{Text: title, Style: sty.Of(sty.FontSize(titleSz), sty.FontWeight(600), sty.TextColor(t.Foreground))})
		contentW = max(contentW, tw)
		contentH += th + gapY + 2
	}

	type rowMetrics struct {
		item   TooltipItem
		nameW  float32
		valW   float32
		height float32
	}
	rows := make([]rowMetrics, len(items))
	for i, it := range items {
		nw, nh := Measure(p, 0, ui.Span{Text: it.Name, Style: sty.Of(sty.FontSize(rowSz), sty.FontWeight(400), sty.TextColor(t.MutedText))})
		vw, vh := Measure(p, 0, ui.Span{Text: it.Value, Style: sty.Of(sty.FontSize(rowSz), sty.FontWeight(600), sty.TextColor(t.Foreground))})
		rh := max(nh, vh)
		rowW := dotSize + dotGap + nw + colGap + vw
		contentW = max(contentW, rowW)
		contentH += rh
		if i > 0 {
			contentH += gapY
		}
		rows[i] = rowMetrics{item: it, nameW: nw, valW: vw, height: rh}
	}

	boxW := contentW + 2*padX
	boxH := contentH + 2*padY

	// Place to the right of anchor; flip to the left if it overflows bounds.
	x := anchor.X + anchorDx
	if x+boxW > bounds.X+bounds.W-4 {
		x = anchor.X - anchorDx - boxW
	}
	if x < bounds.X+4 {
		x = bounds.X + 4
	}
	y := anchor.Y - boxH/2 + (1-alpha)*4
	if y < bounds.Y+4 {
		y = bounds.Y + 4
	}
	if y+boxH > bounds.Y+bounds.H-4 {
		y = bounds.Y + bounds.H - 4 - boxH
	}

	box := ui.Rect{X: x, Y: y, W: boxW, H: boxH}
	radii := [4]float32{tipRad, tipRad, tipRad, tipRad}

	// Shadow + glass material according to active skin.
	p.Shadow(box, tipRad, 0, 6, 18, -4, t.Shade.Alpha(alpha))
	switch skin {
	case SkinLiquid, SkinLens:
		// The material owns the rim. Fading and opaque fallbacks use a
		// single vector outline instead of layering it over live glass.
		prefs := p.Preferences()
		if prefs.ReduceTransparency || prefs.HighContrast {
			bg := p.Theme().Background
			bg.A = 255
			p.Fill(box, t.Popover.Over(bg).Alpha(alpha), tipRad)
			p.Border(box, t.PopoverEdge.Alpha(alpha), t.Hairline, tipRad)
		} else if alpha <= .25 {
			p.Fill(box, t.Popover.Alpha(.72*alpha), tipRad)
		} else if skin == SkinLiquid {
			face.Liquid{}.PaintMaterial(p, box, radii)
			p.Fill(box, t.Popover.Alpha(.72*alpha), tipRad)
		} else {
			liquid.Material{Style: liquid.Regular, Refraction: 20, Bezel: 10, Specular: true}.Enhanced().PaintMaterial(p, box, radii)
			p.Fill(box, t.Popover.Alpha(.68*alpha), tipRad)
		}
	default:
		face.Control(p, box, tipRad, t.Hairline, t.Popover.Alpha(alpha), t.PopoverEdge.Alpha(alpha), []face.Line{
			{Y: t.Hairline, C: t.Rim.Alpha(alpha)},
		}, t)
	}

	cy := box.Y + padY
	if title != "" {
		_, th := p.RichText(box.X+padX, cy, 0, ui.Span{Text: title, Style: sty.Of(sty.FontSize(titleSz), sty.FontWeight(600), sty.TextColor(t.Foreground.Alpha(alpha)))})
		cy += th + gapY + 2
	}
	for i, rm := range rows {
		if i > 0 {
			cy += gapY
		}
		dotRect := ui.Rect{
			X: box.X + padX,
			Y: cy + (rm.height-dotSize)/2,
			W: dotSize,
			H: dotSize,
		}
		p.Fill(dotRect, rm.item.Color.Alpha(alpha), dotSize/2)
		p.RichText(box.X+padX+dotSize+dotGap, cy, 0, ui.Span{Text: rm.item.Name, Style: sty.Of(sty.FontSize(rowSz), sty.FontWeight(400), sty.TextColor(t.MutedText.Alpha(alpha)))})
		p.RichText(box.X+box.W-padX-rm.valW, cy, 0, ui.Span{Text: rm.item.Value, Style: sty.Of(sty.FontSize(rowSz), sty.FontWeight(600), sty.TextColor(t.Foreground.Alpha(alpha)))})
		cy += rm.height
	}
}

// Measure shapes chart labels with the chart's own font and size.
func Measure(p *ui.Painter, width float32, spans ...ui.Span) (float32, float32) {
	size := p.Theme().FontSize
	if len(spans) > 0 {
		size = sty.Resolve(spans[0].Style).FontSize()
		for _, span := range spans[1:] {
			size = min(size, sty.Resolve(span.Style).FontSize())
		}
		if size == 0 {
			size = p.Theme().FontSize
		}
	}
	layout := ui.ShapeRichText(spans, sty.Of(sty.Font(p.Theme().Font), sty.FontSize(size)), width)
	return layout.Width, layout.Height
}
