package light

import (
	"math"

	"github.com/egoist/mygo/ui"
)

type pt struct{ x, y float32 }

// sampleLine builds a lightweight 2-point polyline for straight segments.
func sampleLine(x0, y0, x1, y1 float32) []pt {
	return []pt{{x: x0, y: y0}, {x: x1, y: y1}}
}

// sampleArc samples a circular arc from startRad to endRad into a smooth
// polyline.
func sampleArc(cx, cy, rad, startRad, endRad float32) []pt {
	span := float64(endRad - startRad)
	arcLen := math.Abs(span) * float64(rad)
	steps := int(math.Ceil(arcLen / 6.0))
	steps = max(16, min(64, steps))
	pts := make([]pt, steps+1)
	for i := 0; i <= steps; i++ {
		a := float64(startRad) + span*float64(i)/float64(steps)
		pts[i] = pt{
			x: cx + rad*float32(math.Cos(a)),
			y: cy + rad*float32(math.Sin(a)),
		}
	}
	return pts
}

// polylineCumLen returns cumulative arc lengths for pts (len == len(pts)).
func polylineCumLen(pts []pt) ([]float32, float32) {
	cum := make([]float32, len(pts))
	var total float32
	for i := 1; i < len(pts); i++ {
		total += float32(math.Hypot(float64(pts[i].x-pts[i-1].x), float64(pts[i].y-pts[i-1].y)))
		cum[i] = total
	}
	return cum, total
}

// pointAtDist returns the interpolated point at arc-length distance d along pts.
func pointAtDist(pts []pt, cum []float32, d float32) pt {
	n := len(pts)
	if n == 0 {
		return pt{}
	}
	if d <= 0 || n == 1 {
		return pts[0]
	}
	total := cum[n-1]
	if d >= total {
		return pts[n-1]
	}
	lo, hi := 0, n-1
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if cum[mid] <= d {
			lo = mid
		} else {
			hi = mid
		}
	}
	seg := cum[hi] - cum[lo]
	if seg <= 1e-6 {
		return pts[lo]
	}
	u := (d - cum[lo]) / seg
	return pt{
		x: pts[lo].x + (pts[hi].x-pts[lo].x)*u,
		y: pts[lo].y + (pts[hi].y-pts[lo].y)*u,
	}
}

func pathFromPoints(pts []pt, closed bool) *ui.Path {
	if len(pts) < 2 {
		return nil
	}
	var path ui.Path
	path.MoveTo(pts[0].x, pts[0].y)
	for i := 1; i < len(pts); i++ {
		path.LineTo(pts[i].x, pts[i].y)
	}
	if closed {
		path.Close()
		path.Join(ui.RoundJoin)
	} else {
		path.Cap(ui.RoundCap).Join(ui.RoundJoin)
	}
	return &path
}

// segmentAngle returns the CSS linear-gradient angle (in degrees) pointing
// from a to b.
func segmentAngle(a, b pt) float32 {
	return float32(math.Atan2(float64(b.y-a.y), float64(b.x-a.x))*180/math.Pi) + 90
}

// drawPolylineGlow renders a soft bloom and smooth tail-to-head saturated
// gradient along an open polyline using minimal path masks (1 path for lines,
// 3-4 gradient chunks for long curved arcs).
func drawPolylineGlow(p *ui.Painter, pts []pt, closed bool, w float32, spec Spec, haloWidth float32, gaussian *strokeShape) {
	fullPath := pathFromPoints(pts, closed)
	if fullPath == nil {
		return
	}
	col := spec.resolvedColor()
	sec := spec.Secondary
	hasSec := sec.A > 0
	intensity := spec.resolvedIntensity()
	scale := spec.bloomScale() * intensity
	reduceTrans := p.Preferences().ReduceTransparency || p.Preferences().HighContrast

	if !reduceTrans {
		if gaussian != nil {
			start := scaleAlpha(col, 0.22*scale)
			end := start
			if hasSec {
				end = scaleAlpha(sec, 0.22*scale)
			}
			drawGaussianStroke(p, *gaussian, w*1.05*haloWidth, start, end)
		} else {
			p.StrokePath(fullPath, w*(1+1.4*haloWidth), scaleAlpha(col, 0.10*scale))
			p.StrokePath(fullPath, w*(1+0.5*haloWidth), scaleAlpha(col, 0.20*scale))
		}
	}

	cum, total := polylineCumLen(pts)
	if total <= 1e-3 {
		return
	}

	// Straight lines need only 1 gradient stroke; curved arcs use 4 smooth
	// gradient chunks so the ramp stays monotonic even past 180 degrees while
	// keeping GPU mask-atlas usage tiny.
	chunks := 4
	if len(pts) == 2 {
		chunks = 1
	}
	for i := 0; i < chunks; i++ {
		t0 := float32(i) / float32(chunks)
		t1 := float32(i+1) / float32(chunks)
		segPts := slicePolyline(pts, cum, total*t0, total*min(1, t1+0.015))
		segPath := pathFromPoints(segPts, false)
		if segPath == nil {
			continue
		}
		if i > 0 && i < chunks-1 {
			segPath.Cap(ui.ButtCap)
		}
		c0 := glowColorAt(col, sec, hasSec, t0, intensity)
		cMid := glowColorAt(col, sec, hasSec, (t0+t1)*0.5, intensity)
		c1 := glowColorAt(col, sec, hasSec, t1, intensity)
		angle := segmentAngle(segPts[0], segPts[len(segPts)-1])
		p.StrokePathGradient(segPath, w, ui.LinearGradient{
			Angle: angle,
			Oklab: true,
			Stops: []ui.GradientStop{
				{Color: c0, At: 0},
				{Color: cMid, At: 0.5},
				{Color: c1, At: 1},
			},
		})
	}

	if spec.TipFlare && !closed {
		tip := pts[len(pts)-1]
		outerR := spec.Spread
		if outerR <= 0 {
			outerR = clampF32(w*6.5, 14, 44)
		}
		drawPolylineTip(p, tip, w, outerR*haloWidth, col, intensity, spec, gaussian != nil)
	}
}

func glowColorAt(col, sec ui.Color, hasSec bool, t, intensity float32) ui.Color {
	base := col
	if hasSec {
		base = mixColor(col, sec, t)
	}
	ramp := float32(0.14 + 0.86*math.Pow(float64(t), 0.72))
	c := scaleAlpha(base, ramp*min(1, intensity))
	if t > 0.78 {
		lead := (t - 0.78) / 0.22
		c = mixColor(c, mixColor(base, ui.RGB(255, 255, 255), 0.22), lead*0.55)
	}
	return c
}

// drawPolylineSweep renders a traveling tapered light beam along an open
// polyline using a single moving gradient sub-path per frame (1 path instead
// of 14+ segmented paths, keeping GPU mask-atlas usage minimal).
func drawPolylineSweep(p *ui.Painter, pts []pt, closed bool, w, phase float32, spec Spec, haloWidth float32, gaussian *strokeShape) {
	cum, total := polylineCumLen(pts)
	if total <= 1e-3 {
		return
	}
	col := spec.resolvedColor()
	sec := spec.Secondary
	if sec.A == 0 {
		sec = col
	}
	intensity := spec.resolvedIntensity()
	scale := spec.bloomScale() * intensity
	reduceTrans := p.Preferences().ReduceTransparency || p.Preferences().HighContrast

	// Static ambient base line (cached in mask atlas across frames).
	if full := pathFromPoints(pts, closed); full != nil {
		baseAlpha := float32(0.14)
		if spec.Dark {
			baseAlpha = 0.20
		}
		p.StrokePath(full, max(0.75, w*0.75), scaleAlpha(col, baseAlpha*intensity))
	}

	span := spec.resolvedSpan()
	beamLen := total * span
	headDist := phase * (total + beamLen)
	d0 := max(0, headDist-beamLen)
	d1 := min(total, headDist)
	if d1 <= d0+0.5 {
		return
	}

	beamPts := slicePolyline(pts, cum, d0, d1)
	beamPath := pathFromPoints(beamPts, false)
	if beamPath == nil {
		return
	}
	angle := segmentAngle(beamPts[0], beamPts[len(beamPts)-1])
	hot := mixColor(col, ui.RGB(255, 255, 255), 0.58)

	if !reduceTrans {
		if gaussian != nil {
			drawGaussianStroke(p, gaussian.portion(d0/total, d1/total), w*1.2*haloWidth,
				scaleAlpha(sec, 0.03*scale), scaleAlpha(col, 0.36*scale))
		} else {
			p.StrokePathGradient(beamPath, w*(1+1.6*haloWidth), ui.LinearGradient{
				Angle: angle,
				Oklab: true,
				Stops: []ui.GradientStop{
					{Color: ui.Transparent, At: 0},
					{Color: scaleAlpha(sec, 0.16*scale), At: 0.45},
					{Color: scaleAlpha(col, 0.34*scale), At: 0.90},
					{Color: scaleAlpha(col, 0.18*scale), At: 1},
				},
			})
		}
	}
	p.StrokePathGradient(beamPath, max(0.95, w*1.12), ui.LinearGradient{
		Angle: angle,
		Oklab: true,
		Stops: []ui.GradientStop{
			{Color: ui.Transparent, At: 0},
			{Color: scaleAlpha(sec, 0.42*intensity), At: 0.45},
			{Color: scaleAlpha(hot, min(1, 0.95*intensity)), At: 0.92},
			{Color: scaleAlpha(hot, min(1, 0.72*intensity)), At: 1},
		},
	})

	if spec.TipFlare && headDist >= 0 && headDist <= total {
		tip := pointAtDist(pts, cum, headDist)
		outerR := spec.Spread
		if outerR <= 0 {
			outerR = clampF32(w*5.5, 10, 32)
		}
		drawPolylineTip(p, tip, w, outerR*haloWidth, col, intensity*0.85, spec, gaussian != nil)
	}
}

func drawPolylineTip(p *ui.Painter, tip pt, w, radius float32, tint ui.Color, intensity float32, spec Spec, gaussianBloom bool) {
	if intensity <= 0.004 {
		return
	}
	if !gaussianBloom {
		DrawTipFlare(p, tip.x, tip.y, w, radius, tint, intensity, spec.Dark)
		return
	}
	if !p.Preferences().ReduceTransparency && !p.Preferences().HighContrast {
		strength := spec.bloomScale() * min(intensity, 2)
		col := scaleAlpha(tint, 0.52*strength)
		drawGaussianStroke(p, strokeShape{a: tip, b: tip}, max(0.5, radius*0.28), col, col)
	}
	drawTipCore(p, tip.x, tip.y, w, tint, intensity)
}

// drawPolylinePointer illuminates the local region of an open polyline nearest
// to (px, py) using a single localized gradient sub-path (2 paths total).
func drawPolylinePointer(p *ui.Painter, pts []pt, closed bool, w, px, py float32, spec Spec) {
	col := spec.resolvedColor()
	intensity := spec.resolvedIntensity()
	scale := spec.bloomScale() * intensity
	reduceTrans := p.Preferences().ReduceTransparency || p.Preferences().HighContrast

	if full := pathFromPoints(pts, closed); full != nil {
		baseAlpha := float32(0.12)
		if spec.Dark {
			baseAlpha = 0.18
		}
		p.StrokePath(full, max(0.75, w*0.7), scaleAlpha(col, baseAlpha*intensity))
	}

	strength := clampF32(spec.Pointer.Strength, 0, 1)
	if strength <= 0.004 {
		return
	}
	cum, total := polylineCumLen(pts)
	if total <= 1e-3 {
		return
	}

	// Find closest distance along the polyline to (px, py).
	bestDistSq := float32(math.MaxFloat32)
	bestArc := float32(0)
	for i := 0; i < len(pts)-1; i++ {
		a, b := pts[i], pts[i+1]
		vx, vy := b.x-a.x, b.y-a.y
		segLenSq := vx*vx + vy*vy
		var u float32
		if segLenSq > 1e-6 {
			u = clampF32(((px-a.x)*vx+(py-a.y)*vy)/segLenSq, 0, 1)
		}
		cx, cy := a.x+vx*u, a.y+vy*u
		dx, dy := cx-px, cy-py
		dSq := dx*dx + dy*dy
		if dSq < bestDistSq {
			bestDistSq = dSq
			bestArc = cum[i] + (cum[i+1]-cum[i])*u
		}
	}

	radius := spec.resolvedSpread(96)
	sigma := max(8, radius*0.45)
	peakWeight := float32(math.Exp(-float64(bestDistSq)/(2.0*float64(sigma*sigma)))) * strength
	if peakWeight <= 0.02 {
		return
	}

	d0 := max(0, bestArc-radius*0.75)
	d1 := min(total, bestArc+radius*0.75)
	if d1 <= d0+0.5 {
		return
	}
	litPts := slicePolyline(pts, cum, d0, d1)
	litPath := pathFromPoints(litPts, false)
	if litPath == nil {
		return
	}
	angle := segmentAngle(litPts[0], litPts[len(litPts)-1])
	peakStop := clampF32((bestArc-d0)/(d1-d0), 0.1, 0.9)
	hot := mixColor(col, ui.RGB(255, 255, 255), peakWeight*0.65)

	if !reduceTrans {
		p.StrokePathGradient(litPath, w*2.8, ui.LinearGradient{
			Angle: angle,
			Oklab: true,
			Stops: []ui.GradientStop{
				{Color: ui.Transparent, At: 0},
				{Color: scaleAlpha(col, 0.34*peakWeight*scale), At: peakStop},
				{Color: ui.Transparent, At: 1},
			},
		})
	}
	p.StrokePathGradient(litPath, max(1.0, w*(0.9+0.3*peakWeight)), ui.LinearGradient{
		Angle: angle,
		Oklab: true,
		Stops: []ui.GradientStop{
			{Color: ui.Transparent, At: 0},
			{Color: scaleAlpha(hot, min(1, 0.96*peakWeight*intensity)), At: peakStop},
			{Color: ui.Transparent, At: 1},
		},
	})
}

// drawPolylineIridescent renders a multi-stop chromatic iridescent spectrum
// along an open polyline using a single gradient path (1 path instead of 16).
func drawPolylineIridescent(p *ui.Painter, pts []pt, closed bool, w, phase float32, spec Spec) {
	fullPath := pathFromPoints(pts, closed)
	if fullPath == nil {
		return
	}
	intensity := spec.resolvedIntensity()
	scale := spec.bloomScale() * intensity
	reduceTrans := p.Preferences().ReduceTransparency || p.Preferences().HighContrast
	angle := segmentAngle(pts[0], pts[len(pts)-1]) + spec.Angle + phase*360

	if !reduceTrans {
		p.StrokePathGradient(fullPath, w*2.4, iridescentLinearGradient(angle, 0.18*scale))
	}
	p.StrokePathGradient(fullPath, w, iridescentLinearGradient(angle, min(1, 0.94*intensity)))

	if spec.TipFlare && !closed {
		tip := pts[len(pts)-1]
		tipCol := iridescentPalette(1.0 + phase + spec.Angle/360.0)
		outerR := spec.Spread
		if outerR <= 0 {
			outerR = clampF32(w*6.0, 14, 40)
		}
		DrawTipFlare(p, tip.x, tip.y, w, outerR, tipCol, intensity, spec.Dark)
	}
}

// drawPolylineSpecular renders a restrained, tinted translucent glass catch-
// light along an arc or open polyline using a single gradient path.
func drawPolylineSpecular(p *ui.Painter, pts []pt, w float32, spec Spec) {
	fullPath := pathFromPoints(pts, false)
	if fullPath == nil {
		return
	}
	tint := spec.Color
	if tint.A == 0 {
		tint = ui.RGB(244, 248, 255)
	}
	sec := spec.Secondary
	if sec.A == 0 {
		sec = tint
	}
	intensity := clampF32(spec.resolvedIntensity(), 0, 2.0)
	scale := float32(0.76)
	if spec.Dark {
		scale = 1.0
	}
	reduceTrans := p.Preferences().ReduceTransparency || p.Preferences().HighContrast

	if !reduceTrans {
		spreadRatio := clampF32(spec.resolvedSpread(12)/8.0, 1.2, 2.6)
		p.StrokePath(fullPath, w*spreadRatio, scaleAlpha(tint, 0.16*scale*intensity))
	}

	peakPos := float32(0.72)
	if spec.Angle != 0 {
		peakPos = clampF32(0.5+0.4*float32(math.Cos(float64(spec.Angle)*math.Pi/180)), 0.15, 0.85)
	}
	angle := segmentAngle(pts[0], pts[len(pts)-1])
	peakCol := mixColor(tint, ui.RGB(255, 255, 255), 0.45)

	p.StrokePathGradient(fullPath, w, ui.LinearGradient{
		Angle: angle,
		Oklab: true,
		Stops: []ui.GradientStop{
			{Color: scaleAlpha(tint, 0.28*scale*intensity), At: 0},
			{Color: scaleAlpha(peakCol, 0.82*scale*intensity), At: peakPos},
			{Color: scaleAlpha(sec, 0.46*scale*intensity), At: 1},
		},
	})
}

func slicePolyline(pts []pt, cum []float32, d0, d1 float32) []pt {
	if len(pts) < 2 || d1 <= d0 {
		return nil
	}
	out := make([]pt, 0, 8)
	out = append(out, pointAtDist(pts, cum, d0))
	for i := 1; i < len(pts)-1; i++ {
		if cum[i] > d0 && cum[i] < d1 {
			out = append(out, pts[i])
		}
	}
	out = append(out, pointAtDist(pts, cum, d1))
	return out
}
