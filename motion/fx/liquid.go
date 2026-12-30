package fx

import (
	"math"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/motion"
)

// LiquidOption configures LiquidContainer.
type LiquidOption interface{ applyLiquid(*liquidConfig) }

type liquidOptionFunc func(*liquidConfig)

func (f liquidOptionFunc) applyLiquid(c *liquidConfig) { f(c) }

type liquidConfig struct {
	edge         Edge
	gap          float32
	merge        float32
	anchorRadius float32
	panelRadius  float32
	panelW       float32
	panelH       float32
	dispersion   float32
	anim         ui.Animation
	material     liquid.Material
}

// LiquidDirection selects the edge toward which the glass panel emerges from
// the trigger (default Bottom).
func LiquidDirection(edge Edge) LiquidOption {
	return liquidOptionFunc(func(c *liquidConfig) { c.edge = edge })
}

// LiquidGap sets the resting separation gap in DIPs between trigger and panel
// (default 16).
func LiquidGap(dips float32) LiquidOption {
	return liquidOptionFunc(func(c *liquidConfig) { c.gap = max(0, dips) })
}

// LiquidMerge sets the peak polynomial smooth-minimum bridge radius in DIPs
// during separation (default 44).
func LiquidMerge(dips float32) LiquidOption {
	return liquidOptionFunc(func(c *liquidConfig) { c.merge = max(0, dips) })
}

// LiquidAnchorRadius sets the trigger's corner radius in DIPs (default 18).
func LiquidAnchorRadius(r float32) LiquidOption {
	return liquidOptionFunc(func(c *liquidConfig) { c.anchorRadius = max(0, r) })
}

// LiquidPanelRadius sets the emerging panel's corner radius in DIPs (default 20).
func LiquidPanelRadius(r float32) LiquidOption {
	return liquidOptionFunc(func(c *liquidConfig) { c.panelRadius = max(0, r) })
}

// LiquidPanelSize sets the resting width and height of the emerging panel in
// DIPs (default 240 × 116).
func LiquidPanelSize(w, h float32) LiquidOption {
	return liquidOptionFunc(func(c *liquidConfig) {
		if w > 0 {
			c.panelW = w
		}
		if h > 0 {
			c.panelH = h
		}
	})
}

// LiquidDispersion sets chromatic dispersion along the curved liquid meniscus
// (default 0.14).
func LiquidDispersion(d float32) LiquidOption {
	return liquidOptionFunc(func(c *liquidConfig) { c.dispersion = max(0, d) })
}

// LiquidAnimation sets the spring driving the morph separation (default motion.Pop).
func LiquidAnimation(a ui.Animation) LiquidOption {
	return liquidOptionFunc(func(c *liquidConfig) { c.anim = a })
}

// LiquidMaterial overrides the Liquid Glass optical material.
func LiquidMaterial(m liquid.Material) LiquidOption {
	return liquidOptionFunc(func(c *liquidConfig) {
		c.material = m
	})
}

// LiquidContainer pairs a trigger surface and an emerging panel inside a single
// continuous liquid.Morph SDF glass pass, inspired by iOS 26's
// GlassEffectContainer + glassEffectID. As open toggles, a glossy meniscus
// bridge stretches between the trigger and panel before snapping cleanly apart
// (and coalescing back on close).
func LiquidContainer(open *ui.Signal[bool], trigger func(), panel func(), opts ...LiquidOption) ui.Element {
	cfg := liquidConfig{
		edge:         Bottom,
		gap:          16,
		merge:        44,
		anchorRadius: 18,
		panelRadius:  20,
		panelW:       240,
		panelH:       116,
		dispersion:   0.14,
		anim:         motion.Pop,
		material: liquid.Material{
			Style:      liquid.Regular,
			Refraction: 60,
			Bezel:      20,
			Specular:   true,
		},
	}
	for _, o := range opts {
		if o != nil {
			o.applyLiquid(&cfg)
		}
	}

	isOpen := func() bool {
		if open == nil {
			return false
		}
		return open.Get()
	}

	ctx := ui.Current()
	phase := ui.NewAnimated(motion.Bool(ui.Untrack(isOpen)), cfg.anim)
	first := true
	ui.Watch(isOpen, func(on, _ bool) {
		if first {
			first = false
			return
		}
		if ctx != nil && ctx.Preferences().ReduceMotion {
			phase.Jump(motion.Bool(on))
			return
		}
		phase.Animate(motion.Bool(on), cfg.anim)
	})

	dirVec := func() ui.Point {
		switch cfg.edge {
		case Top:
			return ui.Point{Y: -1}
		case Leading:
			return ui.Point{X: -1}
		case Trailing:
			return ui.Point{X: 1}
		default:
			return ui.Point{Y: 1}
		}
	}()

	var triggerEl ui.Element

	// Compute the same local geometry for the glass pass and the content.
	geometry := func(box ui.Rect, tw, th, t float32) (from, to ui.Rect) {
		tw, th = max(112, tw), max(38, th)
		switch cfg.edge {
		case Top:
			from = ui.Rect{X: (box.W - tw) / 2, Y: box.H - th, W: tw, H: th}
			end := ui.Rect{X: (box.W - cfg.panelW) / 2, Y: from.Y - cfg.gap - cfg.panelH, W: cfg.panelW, H: cfg.panelH}
			to = lerpRect(from, end, t)
		case Leading:
			from = ui.Rect{X: box.W - tw, Y: (box.H - th) / 2, W: tw, H: th}
			end := ui.Rect{X: from.X - cfg.gap - cfg.panelW, Y: (box.H - cfg.panelH) / 2, W: cfg.panelW, H: cfg.panelH}
			to = lerpRect(from, end, t)
		case Trailing:
			from = ui.Rect{X: 0, Y: (box.H - th) / 2, W: tw, H: th}
			end := ui.Rect{X: from.X + from.W + cfg.gap, Y: (box.H - cfg.panelH) / 2, W: cfg.panelW, H: cfg.panelH}
			to = lerpRect(from, end, t)
		default: // Bottom
			from = ui.Rect{X: (box.W - tw) / 2, Y: 0, W: tw, H: th}
			end := ui.Rect{X: (box.W - cfg.panelW) / 2, Y: from.Y + from.H + cfg.gap, W: cfg.panelW, H: cfg.panelH}
			to = lerpRect(from, end, t)
		}
		return from, to
	}

	totalW := max(cfg.panelW, 140)
	totalH := cfg.panelH + cfg.gap + 44
	if cfg.edge == Leading || cfg.edge == Trailing {
		totalW = cfg.panelW + cfg.gap + 128
		totalH = max(cfg.panelH, 48)
	}

	root := ui.Box().Style(sty.Width(totalW), sty.Height(totalH))
	ui.Effect(func() {
		phase.Get()
		root.Repaint()
	})

	root.Draw(func(p *ui.Painter, box ui.Rect) {
		t := phase.Peek()
		anchor := triggerEl.LayoutBounds()
		fromLocal, toLocal := geometry(box, anchor.W, anchor.H, t)
		fromWin := ui.Rect{X: box.X + fromLocal.X, Y: box.Y + fromLocal.Y, W: fromLocal.W, H: fromLocal.H}
		toWin := ui.Rect{X: box.X + toLocal.X, Y: box.Y + toLocal.Y, W: toLocal.W, H: toLocal.H}

		fromR := [4]float32{cfg.anchorRadius, cfg.anchorRadius, cfg.anchorRadius, cfg.anchorRadius}
		toR := [4]float32{cfg.panelRadius, cfg.panelRadius, cfg.panelRadius, cfg.panelRadius}

		if t <= 0.002 {
			cfg.material.PaintMaterial(p, fromWin, fromR)
			return
		}
		clamped := motion.Clamp01(t)
		bridgeWave := float32(math.Sin(math.Pi * float64(clamped)))
		reduce := p.ReduceMotion()
		mergeK := cfg.merge * bridgeWave
		pull := float32(3.5) * bridgeWave
		if reduce {
			mergeK, pull = 0, 0
		}

		morph := liquid.Morph{
			Material:    cfg.material,
			From:        fromWin,
			FromRadii:   fromR,
			To:          toWin,
			ToRadii:     toR,
			Direction:   dirVec,
			Merge:       mergeK,
			RootSpread:  0.75,
			NeckBias:    0.35,
			AnchorPull:  pull,
			AnchorAlpha: 1,
			Dispersion:  cfg.dispersion,
		}
		morph.Paint(p)
	})

	root.Children(func() {
		// Trigger slot positioned at the anchor end.
		trigStyle := sty.Of(sty.Position(sty.Absolute))
		switch cfg.edge {
		case Top:
			trigStyle = sty.Of(trigStyle, sty.Bottom(0), sty.Left(sty.Percent(50)), sty.TranslatePercent(-50, 0))
		case Leading:
			trigStyle = sty.Of(trigStyle, sty.Right(0), sty.Top(sty.Percent(50)), sty.TranslatePercent(0, -50))
		case Trailing:
			trigStyle = sty.Of(trigStyle, sty.Left(0), sty.Top(sty.Percent(50)), sty.TranslatePercent(0, -50))
		default:
			trigStyle = sty.Of(trigStyle, sty.Top(0), sty.Left(sty.Percent(50)), sty.TranslatePercent(-50, 0))
		}
		triggerEl = ui.Box().Style(trigStyle, sty.MinWidth(112), sty.MinHeight(38), sty.Align(sty.Center), sty.Justify(sty.Center))
		if trigger != nil {
			triggerEl.Children(trigger)
		}

		// Emerging panel content mounted while open or animating closed.
		if panel != nil {
			anchorSize, containerSize := triggerEl.Size(), root.Size()
			inactive := func() bool { return !isOpen() }
			ui.Show(func() bool { return isOpen() || !phase.Settled() || phase.Get() > 0.01 }, func() {
				panelBox := ui.Column().
					IgnoreInput(inactive).
					Disabled(inactive).
					DimDisabled(false).
					AccessHidden(inactive).
					Style(
						sty.Position(sty.Absolute),
						sty.Left(0), sty.Top(0),
						sty.Width(cfg.panelW),
						sty.Height(cfg.panelH),
						sty.Padding(12, 16),
						sty.Overflow(sty.Clip),
						sty.Dynamic(func() sty.Attr {
							t := phase.Get()
							anchor, size := anchorSize.Get(), containerSize.Get()
							w, h := size.Width, size.Height
							if w <= 0 || h <= 0 {
								w, h = totalW, totalH
							}
							_, to := geometry(ui.Rect{W: w, H: h}, anchor.Width, anchor.Height, t)
							// Keep the layout fixed. Center and clip the content to
							// the expanding glass surface at paint time.
							dx, dy := (cfg.panelW-to.W)/2, (cfg.panelH-to.H)/2
							move := sty.Translate(to.X-dx, to.Y-dy)
							// Reveal text as the surface reaches its readable width.
							alpha := sty.Opacity(motion.Clamp01((t - 0.65) / 0.35))
							if dx <= 0 && dy <= 0 {
								return sty.Of(move, alpha)
							}
							x, y := max(0, dx), max(0, dy)
							return sty.Of(move, alpha, sty.ClipInset(sty.Inset{Left: x, Right: x, Top: y, Bottom: y}))
						}),
					)
				panelBox.Children(panel)
			})
		}
	})

	return root
}

func lerpRect(a, b ui.Rect, t float32) ui.Rect {
	mix := func(x, y float32) float32 { return x + (y-x)*t }
	return ui.Rect{
		X: mix(a.X, b.X),
		Y: mix(a.Y, b.Y),
		W: max(1, mix(a.W, b.W)),
		H: max(1, mix(a.H, b.H)),
	}
}
