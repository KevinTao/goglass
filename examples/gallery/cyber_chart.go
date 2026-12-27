package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/avatar"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/internal/chart"
	"github.com/kevintao/goglass/theme"
)

// cyberSeries describes one glowing neon curve inside a cyberLineChart.
type cyberSeries struct {
	Name           string
	Data           []float64
	StrokeGradient []ui.GradientStop
	Glow           float32
	LineWidth      float32
	AreaOpacity    float32
	Dashed         bool
}

// cyberChartConfig configures the self-contained cyber glass line chart
// rendered inside the 3D Glass Lab.
type cyberChartConfig struct {
	Title      string
	Series     []cyberSeries
	Labels     []string
	YMin, YMax float64
	YTicks     []float64
	FormatY    func(float64) string
	Height     float32
	Material   ui.Material
}

var (
	dashboardInk    = sty.Hex("#F4F7FF")
	dashboardMuted  = sty.Hex("#B4C2DC")
	dashboardBlue   = sty.Hex("#8BDCFF")
	dashboardViolet = sty.Hex("#C0AEFF")
	dashboardMint   = sty.Hex("#8EE6C6")

	dashboardMonths   = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul"}
	dashboardViews    = []float64{1.5, 4.1, 3.1, 4.3, 6.0, 5.5, 7.6}
	dashboardBaseline = []float64{1.6, 2.5, 2.7, 1.8, 3.8, 2.1, 3.0}
	dashboardPeriods  = segmented.Labels("3M", "7M")
)

// cyberAnalyticsShowcase demonstrates how the lab's live optics work in a
// dashboard, with a refractive enclosure and quieter frosted panels inside.
func (app *demo) cyberAnalyticsShowcase(c *ui.Context, labMat iridescentMaterial) {
	ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
		ui.Text("Analytics Dashboard").Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))

		const stageRadius = 24
		stage := ui.Column().Style(sty.Width(sty.Fill), sty.Radius(stageRadius), sty.Overflow(sty.Clip), sty.Padding(16)).
			Draw(func(p *ui.Painter, r ui.Rect) {
				p.Clip(r, stageRadius, func() { drawCyberStageBackdrop(p, r) })
			})
		period := ui.NewSignal(1)

		outerMat := labMat
		outerMat.Bezel = 20
		outerMat.Refraction = min(labMat.Refraction, 24)
		outerMat.Dispersion *= 0.55
		outerMat.Iridescence *= 0.66
		outerMat.InnerGlow *= 0.40
		outerMat.OuterGlow *= 0.36
		outerMat.FillAlpha = 0.045
		outerMat.Sheen = 0.55
		outerMat.BevelDouble = 0.22
		outerMat.Pad = 16

		frost := dashboardFrost{blur: labMat.Blur * 0.65}
		stage.Children(func() {
			shell := ui.Column().Style(sty.Width(sty.Fill), sty.Radius(22), sty.Padding(16), sty.Gap(12))
			if c.Preferences().ReduceTransparency {
				shell.Style(sty.Background(sty.Hex("#111B30")), sty.BorderWidth(1), sty.BorderColor(dashboardMuted.Alpha(0.4)))
			} else {
				shell.MaterialFunc(labSurface(c, outerMat, false, sty.Hex("#111B30"))).Style(sty.Shadow(sty.BoxShadow{X: 0, Y: 12, Blur: 28, Spread: -8, Color: sty.Hex("#060C19").Alpha(0.72)}))
			}
			shell.Children(func() {
				ui.DynamicOn(period.Get, func(monthRange int) {
					firstMonth := 0
					if monthRange == 0 {
						firstMonth = len(dashboardMonths) - 3
					}
					months := dashboardMonths[firstMonth:]

					ui.Row().Style(sty.Width(sty.Fill), sty.Wrap(true), sty.Gap(10), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween)).Children(func() {
						ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
							ui.Box().Style(sty.Width(42), sty.Height(42), sty.Radius(11), ui.GradientFill(ui.LinearGradient{From: dashboardBlue.Alpha(0.22), To: dashboardViolet.Alpha(0.09), Angle: 145}), sty.BorderWidth(1), sty.BorderColor(dashboardBlue.Alpha(0.3)), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
								ui.Icon(iconChart).Style(sty.Width(20), sty.Height(20), sty.TextColor(dashboardBlue)).AccessHidden(true)
							})
							ui.Column().Style(sty.Gap(3)).Children(func() {
								ui.Text("Audience overview").Style(sty.FontSize(25), sty.FontWeight(700), sty.LetterSpacing(-0.5), sty.TextColor(dashboardInk))
								ui.Textf("Sample data  ·  %s–%s", months[0], months[len(months)-1]).Style(sty.FontSize(12), sty.TextColor(dashboardMuted))
							})
						})
						{
							ui.Themed(app.dark).Style(sty.Background(sty.Transparent)).Children(func() {
								segmented.New(period, dashboardPeriods, segmented.MD, segmented.Equal(true),
									segmented.Solid(true), segmented.Surface(func() theme.SurfaceMode {
										if app.surfaceMode() == theme.SurfaceGlass {
											return theme.SurfaceGlass
										}
										return theme.SurfaceFlat
									}), segmented.Name("Views date range in months"),
									segmented.OnSelect(period.Set)).Style(sty.Width(106))
							})
						}
					})

					latest := len(dashboardViews) - 1
					views := dashboardViews[latest]
					change := (views/dashboardViews[latest-1] - 1) * 100
					ui.Row().Style(sty.Width(sty.Fill), sty.Wrap(true), sty.Gap(10), sty.Align(sty.Stretch)).Children(func() {
						dashboardMetric(c, frost, "Views in July", fmt.Sprintf("%.1fM", views),
							fmt.Sprintf("%+.0f%% vs June", change), dashboardBlue, dashboardMint)
						dashboardMetric(c, frost, "Followers", "56K", "At end of July", dashboardViolet, dashboardMuted)
						dashboardMetric(c, frost, "Active users", "230", "In July", dashboardMint, dashboardMuted)
					})

					ui.Row().Style(sty.Width(sty.Fill), sty.Wrap(true), sty.Gap(10), sty.Align(sty.Stretch)).Children(func() {
						cyberLineChart(c, cyberChartConfig{
							Title: "Views over time",
							Series: []cyberSeries{
								{
									Name: "Baseline",
									Data: dashboardBaseline[firstMonth:],
									StrokeGradient: []ui.GradientStop{
										{Color: dashboardViolet, At: 0},
										{Color: dashboardViolet, At: 1},
									},
									LineWidth: 1.5,
									Dashed:    true,
								},
								{
									Name: "Views",
									Data: dashboardViews[firstMonth:],
									StrokeGradient: []ui.GradientStop{
										{Color: dashboardBlue, At: 0},
										{Color: sty.Hex("#A0BBFF"), At: 0.65},
										{Color: dashboardViolet, At: 1},
									},
									Glow:        0.53,
									LineWidth:   2.4,
									AreaOpacity: 0.30,
								},
							},
							Labels:   months,
							YMax:     8,
							YTicks:   []float64{0, 2, 4, 6, 8},
							FormatY:  func(v float64) string { return fmt.Sprintf("%gM", v) },
							Height:   158,
							Material: frost,
						}).Style(sty.Basis(316), sty.Grow(3), sty.Shrink(1))
						dashboardProfile(c, frost)
					})
				})
			})
		})
	})
}

type dashboardFrost struct{ blur float32 }

func (m dashboardFrost) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	if p.Preferences().ReduceTransparency {
		p.FillRadii(r, radii, sty.Hex("#1D2A43"))
		return
	}
	glass.Blur{Radius: m.blur}.PaintMaterial(p, r, radii)
	p.FillGradient(r, ui.LinearGradient{
		Angle: 155,
		From:  sty.Hex("#C8DBFF").Alpha(0.12),
		To:    sty.Hex("#090F26").Alpha(0.33),
	}, radii[0])
}

func dashboardPane(c *ui.Context, material ui.Material) ui.Element {
	rim := ui.LinearGradient{
		Angle: 155,
		From:  dashboardInk.Alpha(0.40),
		To:    dashboardViolet.Alpha(0.12),
	}
	return ui.Column().Style(sty.Radius(15)).MaterialFunc(labSurface(c, material, true, sty.Hex("#1D2A43"))).Style(sty.BorderWidth(1), sty.BorderColor(rim.From), ui.BorderGradient(rim), sty.Padding(13))
}

func dashboardMetric(c *ui.Context, frost dashboardFrost, label, value, detail string, accent, detailColor sty.Color) {
	dashboardPane(c, frost).Style(sty.Basis(116), sty.Grow(1), sty.Gap(5)).Children(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween), sty.Gap(6)).Children(func() {
			ui.Text(label).Style(sty.FontSize(12), sty.FontWeight(500), sty.TextColor(dashboardMuted))
			ui.Box().Style(sty.Width(6), sty.Height(6), sty.Shrink(0), sty.Radius(3), sty.Background(accent))
		})
		ui.Text(value).Style(sty.FontSize(25), sty.FontWeight(700), sty.FontFeatures("tnum"), sty.LetterSpacing(-0.5), sty.TextColor(dashboardInk))
		ui.Text(detail).Style(sty.FontSize(12), sty.TextColor(detailColor))
	})
}

func dashboardProfile(c *ui.Context, frost dashboardFrost) {
	dashboardPane(c, frost).Style(sty.Basis(154), sty.Grow(1), sty.Gap(12)).Children(func() {
		ui.Text("Profile summary").Style(sty.FontSize(15), sty.FontWeight(650), sty.TextColor(dashboardInk))
		ui.Row().Style(sty.Align(sty.Center), sty.Gap(8)).Children(func() {
			avatar.New("Neon Pulse", avatar.MD, avatar.Tint(dashboardViolet), avatar.Liquid(true))
			ui.Column().Style(sty.Gap(2)).Children(func() {
				ui.Text("Neon Pulse").Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(dashboardInk))
				ui.Text("@cyberglass").Style(sty.FontSize(11), sty.TextColor(dashboardMuted))
			})
		})
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(1), sty.Background(dashboardMuted.Alpha(0.24)))
		for _, metric := range []struct {
			label, value string
			color        sty.Color
		}{
			{"Posts", "1,289", dashboardInk},
			{"Net followers", "+250", dashboardMint},
		} {
			ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween), sty.Gap(6)).Children(func() {
				ui.Text(metric.label).Style(sty.FontSize(12), sty.TextColor(dashboardMuted))
				ui.Text(metric.value).Style(sty.FontSize(13), sty.FontWeight(650), sty.FontFeatures("tnum"), sty.TextColor(metric.color))
			})
		}
	})
}

// cyberLineChart draws smooth monotone curves with a luminous area fill and
// lets the pointer or keyboard inspect the individual samples.
func cyberLineChart(c *ui.Context, cfg cyberChartConfig) ui.Element {
	plotH := cfg.Height
	if plotH <= 0 {
		plotH = 158
	}
	fmtY := cfg.FormatY
	if fmtY == nil {
		fmtY = func(v float64) string { return fmt.Sprintf("%.1f", v) }
	}

	pointCount := 0
	for _, s := range cfg.Series {
		pointCount = max(pointCount, len(s.Data))
	}

	cardEl := dashboardPane(c, cfg.Material).Style(sty.Gap(8), sty.Overflow(sty.Clip))
	cardEl.Children(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Wrap(true), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween), sty.Gap(8)).Children(func() {
			ui.Text(cfg.Title).Style(sty.FontSize(15), sty.FontWeight(650), sty.TextColor(dashboardInk))
			ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
				for i := len(cfg.Series) - 1; i >= 0; i-- {
					series := cfg.Series[i]
					ui.Row().Style(sty.Gap(4), sty.Align(sty.Center)).Children(func() {
						ui.Box().Style(sty.Width(14), sty.Height(6)).Draw(func(p *ui.Painter, r ui.Rect) {
							var swatch ui.Path
							y := r.Y + r.H/2
							swatch.MoveTo(r.X, y).LineTo(r.X+r.W, y)
							if series.Dashed {
								swatch.Dash(0, 3, 2)
							}
							p.StrokePath(&swatch, 1.5, sampleCyberStops(series.StrokeGradient, 0))
						})
						ui.Text(series.Name).Style(sty.FontSize(11), sty.TextColor(dashboardMuted))
					})
				}
			})
		})

		plotEl := ui.ButtonBase().Style(sty.Width(sty.Fill), sty.Height(plotH), sty.Radius(6)).FocusRingColor(dashboardBlue).Style(sty.Cursor(sty.CursorCrosshair)).Label(cfg.Title + " chart").
			Description("Use the left and right arrow keys to read each month.")

		const (
			padTop    = float32(9)
			padRight  = float32(10)
			padBottom = float32(23)
			padLeft   = float32(34)
		)

		focused := ui.NewSignal(pointCount - 1)
		pointer := ui.NewSignal(-1)
		yPos := ui.NewSignal(float32(0))
		plotEl.OnPointerMove(func(px, py float32) {
			hoveredIdx := -1
			var hoverPY float32
			if pointCount > 0 {
				b := plotEl.LayoutBounds()
				if b.W > padLeft+padRight && b.H > padTop+padBottom {
					plotW := b.W - padLeft - padRight
					relX := px - padLeft
					if relX >= -12 && relX <= plotW+12 && py >= 0 && py <= b.H {
						hoverPY = py
						if pointCount == 1 {
							hoveredIdx = 0
						} else {
							idx := int(math.Round(float64(relX/plotW) * float64(pointCount-1)))
							hoveredIdx = max(0, min(pointCount-1, idx))
						}
					}
				}
			}

			pointer.Set(hoveredIdx)
			yPos.Set(hoverPY)
		}).OnHover(func(inside bool) {
			if !inside {
				pointer.Set(-1)
			}
		})
		if pointCount > 0 {
			plotEl.OnShortcut(0, ui.KeyLeft, func() { focused.Set(max(0, focused.Peek()-1)) }).
				OnShortcut(0, ui.KeyRight, func() { focused.Set(min(pointCount-1, focused.Peek()+1)) }).
				OnClick(func() {
					if pointer.Peek() >= 0 && !plotEl.FocusVisible() {
						focused.Set(pointer.Peek())
					} else {
						focused.Set((focused.Peek() + 1) % pointCount)
					}
				})
			plotEl.Value(func() string {
				index := focused.Get()
				parts := []string{cyberPointLabel(cfg, index)}
				for _, s := range cfg.Series {
					if index < len(s.Data) && !math.IsNaN(s.Data[index]) && !math.IsInf(s.Data[index], 0) {
						parts = append(parts, s.Name+" "+fmtY(s.Data[index]))
					}
				}
				return strings.Join(parts, ", ")
			})
		}
		display := -1
		alpha := ui.NewAnimated(0, ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true})
		glide := ui.Animation{Spring: ui.SpringOptions{Duration: 200 * time.Millisecond, Bounce: 0.06}}
		x, y := ui.NewAnimated(.5, glide), ui.NewAnimated(0, glide)
		type crosshair struct {
			index int
			y     float32
		}
		ui.Watch(func() crosshair {
			if plotEl.FocusVisible() {
				return crosshair{focused.Get(), plotH * .35}
			}
			return crosshair{pointer.Get(), yPos.Get()}
		}, func(v, _ crosshair) {
			if v.index < 0 {
				alpha.Set(0)
				return
			}
			display = v.index
			tx := float32(display) / float32(max(1, pointCount-1))
			if alpha.Peek() <= .01 {
				x.Jump(tx)
				y.Jump(v.y)
			} else {
				x.Set(tx)
				y.Set(v.y)
			}
			alpha.Set(1)
		})
		ui.Effect(func() { alpha.Get(); x.Get(); y.Get(); plotEl.Repaint() })
		plotEl.Draw(func(p *ui.Painter, r ui.Rect) {
			drawCyberPlot(p, r, cfg, pointCount, padTop, padRight, padBottom, padLeft, fmtY, display, alpha.Peek(), x.Peek(), y.Peek())
		})
	})

	return cardEl
}

type cyberPt struct{ x, y float32 }

func cyberPointLabel(cfg cyberChartConfig, index int) string {
	if index < len(cfg.Labels) && cfg.Labels[index] != "" {
		return cfg.Labels[index]
	}
	return fmt.Sprintf("Point %d", index+1)
}

func drawCyberPlot(
	p *ui.Painter,
	r ui.Rect,
	cfg cyberChartConfig,
	pointCount int,
	padTop, padRight, padBottom, padLeft float32,
	fmtY func(float64) string,
	hoverIdx int,
	hoverAlpha, glideNormX, glideTipY float32,
) {
	plot := ui.Rect{
		X: r.X + padLeft,
		Y: r.Y + padTop,
		W: r.W - padLeft - padRight,
		H: r.H - padTop - padBottom,
	}
	if plot.W <= 4 || plot.H <= 4 || pointCount == 0 {
		return
	}

	spanY := cfg.YMax - cfg.YMin
	if spanY <= 0 {
		spanY = 1
	}
	xAt := func(i int) float32 {
		if pointCount <= 1 {
			return plot.X + plot.W/2
		}
		return plot.X + plot.W*float32(i)/float32(pointCount-1)
	}
	yAt := func(v float64) float32 {
		norm := float32((v - cfg.YMin) / spanY)
		return plot.Y + plot.H*(1-norm)
	}

	gridCol := dashboardMuted.Alpha(0.22)
	labelCol := dashboardMuted
	const axisFontSz = float32(11)

	// Put the Y labels in a gutter so they never cross the series.
	for _, tv := range cfg.YTicks {
		y := yAt(tv)
		if y < plot.Y-1 || y > plot.Y+plot.H+1 {
			continue
		}
		var dash ui.Path
		dash.MoveTo(plot.X, y).LineTo(plot.X+plot.W, y).Dash(0, 3, 3)
		p.StrokePath(&dash, 1, gridCol)

		txt := fmtY(tv)
		if txt != "" {
			span := ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.TextColor(labelCol))}
			tw, th := chart.Measure(p, 0, span)
			p.RichText(max(r.X, plot.X-tw-8), y-th/2, 0, span)
		}
	}

	// 2. X-axis labels & subtle separator dots
	for i := 0; i < pointCount; i++ {
		x := xAt(i)
		raw := ""
		if i < len(cfg.Labels) {
			raw = cfg.Labels[i]
		}
		if raw == "" {
			var dot ui.Path
			dot.Circle(x, plot.Y+plot.H+12, 1.5)
			p.FillPath(&dot, labelCol.Alpha(0.55))
			continue
		}
		tw, _ := chart.Measure(p, 0, ui.Span{Text: raw, Style: sty.Of(sty.FontSize(axisFontSz), sty.TextColor(labelCol))})
		lx := min(max(x-tw/2, plot.X), plot.X+plot.W-tw)
		p.RichText(lx, plot.Y+plot.H+7, 0, ui.Span{Text: raw, Style: sty.Of(sty.FontSize(axisFontSz), sty.TextColor(labelCol))})
	}

	// Curves and luminous area fills.
	baseY := plot.Y + plot.H
	for _, s := range cfg.Series {
		if len(s.Data) < 2 {
			continue
		}
		pts := make([]cyberPt, 0, len(s.Data))
		for i, v := range s.Data {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			pts = append(pts, cyberPt{x: xAt(i), y: yAt(v)})
		}
		if len(pts) < 2 {
			continue
		}

		dx, tangents := cyberSplineTangents(pts)
		linePath := buildCyberSplinePath(pts, dx, tangents)

		if s.AreaOpacity > 0 {
			areaPath := buildCyberSplinePath(pts, dx, tangents)
			areaPath.LineTo(pts[len(pts)-1].x, baseY).LineTo(pts[0].x, baseY).Close()
			drawCyberArea2D(p, areaPath, plot, pts, dx, tangents, baseY, s.StrokeGradient, s.AreaOpacity)
		}

		lw := s.LineWidth
		if lw <= 0 {
			lw = 2.2
		}
		linePath.Cap(ui.RoundCap).Join(ui.RoundJoin)
		if s.Dashed {
			linePath.Dash(0, 4, 4)
		}
		g := min(max(s.Glow, 0), 2)
		if g > 0 {
			strokeCyberCurve(p, linePath, lw*5.4, s.StrokeGradient, 0.11*g)
			strokeCyberCurve(p, linePath, lw*3.0, s.StrokeGradient, 0.24*g)
			strokeCyberCurve(p, linePath, lw*1.7, s.StrokeGradient, 0.46*g)
			strokeCyberCurve(p, linePath, lw, s.StrokeGradient, 1.0)
			p.StrokePath(linePath, max(0.75, lw*0.38), sty.RGB(255, 255, 255).Alpha(min(0.84, 0.62*g)))
		} else {
			strokeCyberCurve(p, linePath, lw, s.StrokeGradient, 1.0)
		}
	}

	// 4. Interactive hover crosshair, glowing active markers & floating dark glass tooltip
	if hoverAlpha > 0.01 && hoverIdx >= 0 && hoverIdx < pointCount {
		hx := plot.X + plot.W*glideNormX
		if pointCount <= 1 {
			hx = xAt(0)
		}
		var cross ui.Path
		cross.MoveTo(hx, plot.Y).LineTo(hx, baseY).Dash(0, 3, 3)
		p.StrokePath(&cross, 1, sty.RGBA(186, 224, 255, 0.35*hoverAlpha))

		type tipRow struct {
			name, val string
			col       sty.Color
		}
		var rows []tipRow
		px := xAt(hoverIdx)
		for _, s := range cfg.Series {
			if hoverIdx >= len(s.Data) {
				continue
			}
			v := s.Data[hoverIdx]
			if math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			py := yAt(v)
			col := sampleCyberStops(s.StrokeGradient, (px-plot.X)/plot.W)
			var halo, dot ui.Path
			halo.Circle(px, py, 8.5*hoverAlpha)
			p.FillPath(&halo, col.Alpha(0.28*hoverAlpha))
			dot.Circle(px, py, 3.6*hoverAlpha)
			p.FillPath(&dot, sty.RGB(255, 255, 255).Alpha(hoverAlpha))
			p.StrokePath(&dot, 1.8, col.Alpha(hoverAlpha))
			rows = append(rows, tipRow{name: s.Name, val: fmtY(v), col: col})
		}

		if len(rows) > 0 {
			title := cyberPointLabel(cfg, hoverIdx)
			const padX, padY, gapY, sz = float32(10), float32(7), float32(4), float32(11)
			w, h := chart.Measure(p, 0, ui.Span{Text: title, Style: sty.Of(sty.FontSize(sz), sty.FontWeight(600))})
			contentW, contentH := w, h+gapY
			for _, row := range rows {
				nw, nh := chart.Measure(p, 0, ui.Span{Text: row.name, Style: sty.Of(sty.FontSize(sz))})
				vw, vh := chart.Measure(p, 0, ui.Span{Text: row.val, Style: sty.Of(sty.FontSize(sz), sty.FontWeight(600))})
				contentW = max(contentW, 14+nw+12+vw)
				contentH += max(nh, vh) + gapY
			}
			boxW, boxH := contentW+2*padX, contentH+2*padY-gapY
			tx := hx + 12
			if tx+boxW > r.X+r.W-4 {
				tx = hx - 12 - boxW
			}
			tx = max(r.X+4, tx)
			ty := r.Y + glideTipY - boxH/2
			if glideTipY <= 0 {
				ty = plot.Y + plot.H*0.25
			}
			ty = min(max(ty, r.Y+4), r.Y+r.H-boxH-4)
			box := ui.Rect{X: tx, Y: ty, W: boxW, H: boxH}
			p.Fill(box, sty.RGBA(12, 14, 30, 0.88*hoverAlpha), 10)
			p.Border(box, sty.RGBA(140, 210, 255, 0.35*hoverAlpha), 10, 1)
			cy := box.Y + padY
			_, th := p.RichText(box.X+padX, cy, 0, ui.Span{Text: title, Style: sty.Of(sty.FontSize(sz), sty.FontWeight(600), sty.TextColor(dashboardBlue.Alpha(hoverAlpha)))})
			cy += th + gapY
			for _, row := range rows {
				vw, vh := chart.Measure(p, 0, ui.Span{Text: row.val, Style: sty.Of(sty.FontSize(sz), sty.FontWeight(600))})
				p.Fill(ui.Rect{X: box.X + padX, Y: cy + (vh-6)/2, W: 6, H: 6}, row.col.Alpha(hoverAlpha), 3)
				p.RichText(box.X+padX+12, cy, 0, ui.Span{Text: row.name, Style: sty.Of(sty.FontSize(sz), sty.TextColor(sty.RGBA(210, 222, 250, 0.82*hoverAlpha)))})
				p.RichText(box.X+box.W-padX-vw, cy, 0, ui.Span{Text: row.val, Style: sty.Of(sty.FontSize(sz), sty.FontWeight(600), sty.TextColor(sty.RGB(255, 255, 255).Alpha(hoverAlpha)))})
				cy += vh + gapY
			}
		}
	}
}

func cyberSplineTangents(pts []cyberPt) (dx, t []float64) {
	n := len(pts)
	dx = make([]float64, n-1)
	m := make([]float64, n-1)
	for i := 0; i < n-1; i++ {
		dx[i] = float64(pts[i+1].x - pts[i].x)
		if dx[i] != 0 {
			m[i] = float64(pts[i+1].y-pts[i].y) / dx[i]
		}
	}
	t = make([]float64, n)
	t[0] = m[0]
	t[n-1] = m[n-2]
	for i := 1; i < n-1; i++ {
		if m[i-1]*m[i] > 0 {
			t[i] = (m[i-1] + m[i]) / 2
		}
	}
	for i := 0; i < n-1; i++ {
		if m[i] == 0 {
			t[i], t[i+1] = 0, 0
			continue
		}
		a, b := t[i]/m[i], t[i+1]/m[i]
		if h := math.Hypot(a, b); h > 3 {
			s := 3 / h
			t[i] = s * a * m[i]
			t[i+1] = s * b * m[i]
		}
	}
	return dx, t
}

func buildCyberSplinePath(pts []cyberPt, dx, tangents []float64) *ui.Path {
	p := &ui.Path{}
	p.MoveTo(pts[0].x, pts[0].y)
	if len(pts) == 2 {
		p.LineTo(pts[1].x, pts[1].y)
		return p
	}
	for i := 0; i < len(pts)-1; i++ {
		step := dx[i] / 3
		p.CubeTo(
			float32(float64(pts[i].x)+step),
			float32(float64(pts[i].y)+tangents[i]*step),
			float32(float64(pts[i+1].x)-step),
			float32(float64(pts[i+1].y)-tangents[i+1]*step),
			pts[i+1].x, pts[i+1].y,
		)
	}
	return p
}

func evalCyberSplineY(pts []cyberPt, dx, tangents []float64, x float32) float32 {
	if x <= pts[0].x {
		return pts[0].y
	}
	last := len(pts) - 1
	if x >= pts[last].x {
		return pts[last].y
	}
	for i := 0; i < last; i++ {
		if x >= pts[i].x && x <= pts[i+1].x {
			span := float64(pts[i+1].x - pts[i].x)
			if span <= 0 {
				return pts[i].y
			}
			u := (float64(x) - float64(pts[i].x)) / span
			if len(pts) < 3 {
				return float32(float64(pts[i].y)*(1-u) + float64(pts[i+1].y)*u)
			}
			u2 := u * u
			u3 := u2 * u
			return float32(
				(2*u3-3*u2+1)*float64(pts[i].y) +
					(u3-2*u2+u)*dx[i]*tangents[i] +
					(-2*u3+3*u2)*float64(pts[i+1].y) +
					(u3-u2)*dx[i]*tangents[i+1],
			)
		}
	}
	return pts[last].y
}

func strokeCyberCurve(p *ui.Painter, path *ui.Path, width float32, stops []ui.GradientStop, alpha float32) {
	if alpha <= 0.004 || len(stops) == 0 {
		return
	}
	scaled := make([]ui.GradientStop, len(stops))
	for i, st := range stops {
		scaled[i] = ui.GradientStop{Color: st.Color.Alpha((float32(st.Color.A) / 255) * alpha), At: st.At}
	}
	p.StrokePathGradient(path, width, ui.LinearGradient{Angle: 90, Oklab: true, Stops: scaled})
}

func drawCyberArea2D(
	p *ui.Painter,
	areaPath *ui.Path,
	plot ui.Rect,
	pts []cyberPt,
	dx, tangents []float64,
	baseY float32,
	stops []ui.GradientStop,
	areaAlpha float32,
) {
	x0, x1 := pts[0].x, pts[len(pts)-1].x
	span := x1 - x0
	if span <= 0.5 || areaAlpha <= 0.004 || plot.W <= 0 {
		return
	}
	strips := max(32, min(96, int(span/3)))
	p.ClipPath(areaPath, func() {
		for i := 0; i < strips; i++ {
			sx := float32(math.Round(float64(x0) + float64(span)*float64(i)/float64(strips)))
			nx := float32(math.Round(float64(x0) + float64(span)*float64(i+1)/float64(strips)))
			if nx <= sx {
				continue
			}
			cx := (sx + nx) * 0.5
			col := sampleCyberStops(stops, (cx-plot.X)/plot.W)
			topY := evalCyberSplineY(pts, dx, tangents, cx)
			if topY >= baseY {
				continue
			}
			yStart := max(plot.Y-4, topY-2)
			p.FillGradient(ui.Rect{X: sx, Y: yStart, W: nx - sx, H: baseY - yStart}, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: col.Alpha(areaAlpha), At: 0},
					{Color: col.Alpha(areaAlpha * 0.48), At: 0.42},
					{Color: col.Alpha(areaAlpha * 0.12), At: 0.80},
					{Color: col.Alpha(0), At: 1},
				},
			}, 0)
		}
	})
}

func sampleCyberStops(stops []ui.GradientStop, t float32) sty.Color {
	if len(stops) == 0 {
		return sty.RGB(255, 255, 255)
	}
	t = max(0, min(1, t))
	if t <= stops[0].At || len(stops) == 1 {
		return stops[0].Color
	}
	last := stops[len(stops)-1]
	if t >= last.At {
		return last.Color
	}
	for i := 0; i < len(stops)-1; i++ {
		a, b := stops[i], stops[i+1]
		if t >= a.At && t <= b.At {
			span := b.At - a.At
			if span <= 0 {
				return b.Color
			}
			u := float64((t - a.At) / span)
			lerp := func(x, y uint8) uint8 {
				return uint8(math.Round(float64(x) + (float64(y)-float64(x))*u))
			}
			return sty.Color{
				R: lerp(a.Color.R, b.Color.R),
				G: lerp(a.Color.G, b.Color.G),
				B: lerp(a.Color.B, b.Color.B),
				A: lerp(a.Color.A, b.Color.A),
			}
		}
	}
	return last.Color
}

// drawCyberStageBackdrop puts broad blue and violet light behind the glass so
// the enclosure can pick up distinct colors along its beveled edges.
func drawCyberStageBackdrop(p *ui.Painter, r ui.Rect) {
	p.FillGradient(r, ui.LinearGradient{Angle: 155, From: sty.Hex("#101B31"), To: sty.Hex("#080E20")}, 0)

	for _, light := range []struct {
		x, y, radius float32
		color        sty.Color
	}{
		{0.14, 0.12, 0.49, sty.Hex("#3B86D9").Alpha(0.58)},
		{0.94, 0.79, 0.60, sty.Hex("#6856C6").Alpha(0.52)},
	} {
		d := light.radius * r.W
		box := ui.Rect{X: r.X + light.x*r.W - d, Y: r.Y + light.y*r.H - d, W: 2 * d, H: 2 * d}
		p.FillRadialGradient(box, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: d,
			Stops: []ui.GradientStop{
				{Color: light.color, At: 0},
				{Color: light.color, At: 0.10},
				{Color: sty.Transparent, At: 1},
			},
		}, 0)
	}

	var reflection ui.Path
	reflection.MoveTo(r.X-r.W*0.12, r.Y+r.H*0.74).
		CubeTo(r.X+r.W*0.26, r.Y+r.H*0.83, r.X+r.W*0.70, r.Y+r.H*0.23, r.X+r.W*1.12, r.Y+r.H*0.20)
	p.StrokePathGradient(&reflection, 2, ui.LinearGradient{
		Angle: 90, From: dashboardBlue.Alpha(0.08), To: dashboardViolet.Alpha(0.36),
	})
}
