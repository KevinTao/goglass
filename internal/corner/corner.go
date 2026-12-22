// Package corner implements Apple-style continuous corners (squircles) and
// dynamic concentric corner radii, matching Glass-HQ/liquid-glass's geometry
// and fragment shader math (SQUIRCLE = 0.8125, default smoothing = 1.0).
package corner

import (
	"math"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	// Squircle is the continuous-corner smoothing constant from
	// Glass-HQ/liquid-glass (glass.frag.glsl). A corner of radius r keeps a
	// circular arc around its middle and eases into each straight edge over a
	// transition reaching (1 + s) * r along the edge.
	Squircle = 0.8125

	// DefaultSmoothing is the default corner smoothing (1.0 = full Squircle).
	DefaultSmoothing = 1.0
)

// Uniform returns four equal corner radii (top-left, top-right, bottom-right,
// bottom-left).
func Uniform(r float32) [4]float32 {
	return [4]float32{r, r, r, r}
}

// Capsule returns fully rounded capsule radii for a box of size w by h.
func Capsule(w, h float32) [4]float32 {
	r := max(float32(0), min(w, h)/2)
	return Uniform(r)
}

// FitRadii scales corner radii down uniformly when two corners on any shared
// side ask for more than that side's length, matching CSS and liquid-glass's
// fitRadii.
func FitRadii(w, h float32, r [4]float32) [4]float32 {
	if w <= 0 || h <= 0 {
		return [4]float32{}
	}
	for i := range r {
		if r[i] < 0 {
			r[i] = 0
		}
	}
	width := max(w, r[0]+r[1], r[3]+r[2])
	height := max(h, r[0]+r[3], r[1]+r[2])
	scale := min(w/width, h/height)
	if scale < 1 {
		for i := range r {
			r[i] *= scale
		}
	}
	return r
}

// ConcentricRadii computes the four corner radii (TL, TR, BR, BL) of an inner
// rect nested inside a container of size (containerW, containerH) with
// containerRadii.
//
// This mirrors Glass-HQ/liquid-glass's concentricRadii() in src/core/geometry.ts:
// each corner of inner takes the container's radius at that corner minus the
// larger of its distances to the corner's two edges so the two curves run
// parallel; away from the container's corners it falls back to own. Adjacent
// corners on any side are fitted to that side's length, with container-following
// corners keeping priority over own corners.
func ConcentricRadii(inner ui.Rect, containerW, containerH float32, containerRadii, own [4]float32) [4]float32 {
	if inner.W <= 0 || inner.H <= 0 {
		return [4]float32{}
	}
	if containerW <= 0 || containerH <= 0 {
		return FitRadii(inner.W, inner.H, own)
	}
	left := inner.X
	top := inner.Y
	right := containerW - inner.X - inner.W
	bottom := containerH - inner.Y - inner.H

	followCorner := func(outer, a, b float32) float32 {
		inset := max(a, b, 0)
		return max(0, outer-inset)
	}
	follow := [4]float32{
		followCorner(containerRadii[0], top, left),
		followCorner(containerRadii[1], top, right),
		followCorner(containerRadii[2], bottom, right),
		followCorner(containerRadii[3], bottom, left),
	}
	var radii [4]float32
	for i := range radii {
		o := max(own[i], 0)
		own[i] = o
		radii[i] = max(follow[i], o)
	}

	fit := func(a, b int, length float32) {
		ra, rb := radii[a], radii[b]
		if ra+rb <= length {
			return
		}
		fa := follow[a] >= ra && ra > own[a]
		fb := follow[b] >= rb && rb > own[b]
		switch {
		case fa && !fb:
			radii[b] = max(0, length-min(ra, length))
		case fb && !fa:
			radii[a] = max(0, length-min(rb, length))
		default:
			if ra+rb > 0 {
				k := length / (ra + rb)
				radii[a] = ra * k
				radii[b] = rb * k
			}
		}
		radii[a] = min(radii[a], length)
		radii[b] = min(radii[b], length)
	}

	fit(0, 3, inner.H)
	fit(1, 2, inner.H)
	fit(0, 1, inner.W)
	fit(3, 2, inner.W)
	return radii
}

// Transition evaluates the polar continuous-corner transition from
// Glass-HQ/liquid-glass (glass.frag.glsl) for smoothing s in [0, Squircle] and
// polar angle psi from the edge's own axis.
//
// It returns rho/r and its derivative d(rho/r)/d(psi).
func Transition(s, psi float64) (value, slope float64) {
	const halfPi = math.Pi / 2
	pa := halfPi - (math.Pi/4)*s
	span := halfPi + math.Atan(s) - pa
	if s < 1e-3 || psi <= pa || span <= 1e-9 {
		return 1, 0
	}
	u := (psi - pa) / span
	if u < 0 {
		u = 0
	} else if u > 1 {
		u = 1
	}
	root := math.Sqrt(1 + s*s)
	m1 := s * root * span
	s2 := s * s
	k1 := s2 * (-0.76417 + s*(0.00658+s*(1.63745-0.77474*s)))
	k2 := s2 * (0.29963 + s*(-0.15395+s*(0.60184+0.57503*s)))
	u2 := u * u
	v := 1 - u
	hermite := (2*u2*u - 3*u2 + 1) + (3*u2-2*u2*u)*root + (u2*u-u2)*m1
	dHermite := (6*u2 - 6*u) + (6*u-6*u2)*root + (3*u2-2*u)*m1
	bump := u2 * v * v
	dBump := 2*u*v*v - 2*u2*v
	value = hermite + k1*bump + k2*bump*u
	slope = (dHermite + k1*dBump + k2*(dBump*u+bump)) / span
	return value, slope
}

// HasRadius reports whether any of the four corners is rounded.
func HasRadius(r [4]float32) bool {
	return r[0] > 0 || r[1] > 0 || r[2] > 0 || r[3] > 0
}

// Path builds a closed clockwise ui.Path for rect box with four corner radii
// (TL, TR, BR, BL) and continuous-corner smoothing in [0, 1] (0 = circular
// arcs, 1 = Apple squircle at Squircle = 0.8125).
func Path(box ui.Rect, radii [4]float32, smoothing float32) *ui.Path {
	var path ui.Path
	Trace(&path, box, radii, smoothing)
	return &path
}

// Trace appends a clockwise rounded rectangle to path.
func Trace(path *ui.Path, box ui.Rect, radii [4]float32, smoothing float32) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	r := FitRadii(box.W, box.H, radii)
	most := float64(Squircle) * math.Max(0, math.Min(1, float64(smoothing)))

	hx := float64(box.W) * 0.5
	hy := float64(box.H) * 0.5
	x0, y0 := float64(box.X), float64(box.Y)
	x1, y1 := x0+float64(box.W), y0+float64(box.H)

	// Proportional side splits matching glass.frag.glsl.
	share := func(a, b, half float64) (float64, float64) {
		sum := a + b
		if sum <= 1e-3 {
			return half, half
		}
		sa := 2 * half * a / sum
		return sa, 2*half - sa
	}
	shareTopL, shareTopR := share(float64(r[0]), float64(r[1]), hx)
	shareBotL, shareBotR := share(float64(r[3]), float64(r[2]), hx)
	shareLeftT, shareLeftB := share(float64(r[0]), float64(r[3]), hy)
	shareRightT, shareRightB := share(float64(r[1]), float64(r[2]), hy)

	type cornerSpec struct {
		vx, vy float64 // corner vertex
		sx, sy float64 // outward signs
		rad    float64
		sH, sV float64 // smoothing along horizontal and vertical edge
	}
	makeCorner := func(vx, vy, sx, sy, rad, shareX, shareY float64) cornerSpec {
		if rad > shareX {
			rad = shareX
		}
		if rad > shareY {
			rad = shareY
		}
		var sH, sV float64
		if rad > 1e-3 && most > 0 {
			sH = math.Max(0, math.Min(most, shareX/rad-1))
			sV = math.Max(0, math.Min(most, shareY/rad-1))
		}
		return cornerSpec{vx: vx, vy: vy, sx: sx, sy: sy, rad: rad, sH: sH, sV: sV}
	}

	cTL := makeCorner(x0, y0, -1, -1, float64(r[0]), shareTopL, shareLeftT)
	cTR := makeCorner(x1, y0, 1, -1, float64(r[1]), shareTopR, shareRightT)
	cBR := makeCorner(x1, y1, 1, 1, float64(r[2]), shareBotR, shareRightB)
	cBL := makeCorner(x0, y1, -1, 1, float64(r[3]), shareBotL, shareLeftB)

	pointAndTangent := func(c cornerSpec, phi float64) (px, py, tx, ty float64) {
		var val, dval float64
		if phi > math.Pi/4 {
			val, dval = Transition(c.sH, phi)
		} else {
			val, dval = Transition(c.sV, math.Pi/2-phi)
			dval = -dval
		}
		rho := c.rad * val
		drho := c.rad * dval
		cosP, sinP := math.Cos(phi), math.Sin(phi)
		cx := c.vx - c.sx*c.rad
		cy := c.vy - c.sy*c.rad
		px = cx + c.sx*rho*cosP
		py = cy + c.sy*rho*sinP
		tx = c.sx * (drho*cosP - rho*sinP)
		ty = c.sy * (drho*sinP + rho*cosP)
		return px, py, tx, ty
	}

	// Trace one corner from phiStart to phiEnd using C1-continuous cubic
	// Bézier segments fitted to the exact analytical position and tangent.
	addCorner := func(c cornerSpec, fromHToV bool) {
		if c.rad <= 1e-3 {
			path.LineTo(float32(c.vx), float32(c.vy))
			return
		}
		phiV := -math.Atan(c.sV)
		paV := (math.Pi / 4) * c.sV
		paH := math.Pi/2 - (math.Pi/4)*c.sH
		phiH := math.Pi/2 + math.Atan(c.sH)

		// Build ascending angle knots hitting the exact circular/transition
		// boundaries so each cubic span stays within one smooth piece.
		var knots [16]float64
		n := 0
		push := func(a float64) {
			if n == 0 || a-knots[n-1] > 1e-5 {
				knots[n] = a
				n++
			}
		}
		pushSpan := func(a, b float64, segs int) {
			if b-a <= 1e-5 {
				push(b)
				return
			}
			for i := 1; i <= segs; i++ {
				push(a + (b-a)*float64(i)/float64(segs))
			}
		}
		push(phiV)
		if c.sV > 1e-3 {
			pushSpan(phiV, paV, 4)
		}
		pushSpan(paV, math.Pi/4, 1)
		pushSpan(math.Pi/4, paH, 1)
		if c.sH > 1e-3 {
			pushSpan(paH, phiH, 4)
		}

		angles := knots[:n]
		if fromHToV {
			for i, j := 0, len(angles)-1; i < j; i, j = i+1, j-1 {
				angles[i], angles[j] = angles[j], angles[i]
			}
		}

		p0x, p0y, t0x, t0y := pointAndTangent(c, angles[0])
		path.LineTo(float32(p0x), float32(p0y))
		for i := 1; i < len(angles); i++ {
			p1x, p1y, t1x, t1y := pointAndTangent(c, angles[i])
			dphi := angles[i] - angles[i-1]
			c1x := p0x + (dphi/3)*t0x
			c1y := p0y + (dphi/3)*t0y
			c2x := p1x - (dphi/3)*t1x
			c2y := p1y - (dphi/3)*t1y
			path.CubeTo(float32(c1x), float32(c1y), float32(c2x), float32(c2y), float32(p1x), float32(p1y))
			p0x, p0y, t0x, t0y = p1x, p1y, t1x, t1y
		}
	}

	// Start on the top edge just after the top-left corner.
	startX := float32(x0 + (1+cTL.sH)*cTL.rad)
	startY := float32(y0)
	path.MoveTo(startX, startY)

	// Top edge -> TR corner (horizontal to vertical)
	addCorner(cTR, true)
	// Right edge -> BR corner (vertical to horizontal)
	addCorner(cBR, false)
	// Bottom edge -> BL corner (horizontal to vertical)
	addCorner(cBL, true)
	// Left edge -> TL corner (vertical to horizontal)
	addCorner(cTL, false)

	path.Close()
}

// snapRect rounds a rectangle's edges to whole device pixels, matching
// ui.Painter.Fill so fills inside a hairline border do not bleed half a pixel
// into the border at 1x scale.
func snapRect(p *ui.Painter, box ui.Rect) ui.Rect {
	s := float64(p.Scale())
	if s <= 0 {
		return box
	}
	x0 := math.Round(float64(box.X) * s)
	y0 := math.Round(float64(box.Y) * s)
	x1 := math.Round(float64(box.X+box.W) * s)
	y1 := math.Round(float64(box.Y+box.H) * s)
	if x1 <= x0 || y1 <= y0 {
		return ui.Rect{}
	}
	return ui.Rect{
		X: float32(x0 / s),
		Y: float32(y0 / s),
		W: float32((x1 - x0) / s),
		H: float32((y1 - y0) / s),
	}
}

// Fill paints box rounded with continuous corners (DefaultSmoothing).
func Fill(p *ui.Painter, box ui.Rect, radii [4]float32, c sty.Color) {
	if c.A == 0 || box.W <= 0 || box.H <= 0 {
		return
	}
	if !HasRadius(radii) {
		p.Fill(box, c, 0)
		return
	}
	box = snapRect(p, box)
	if box.W <= 0 || box.H <= 0 {
		return
	}
	p.FillPath(Path(box, radii, DefaultSmoothing), c)
}

// Stroke paints an inward stroke of width DIPs around box with continuous
// corners (DefaultSmoothing), matching ui.Painter.Stroke's inside-the-box
// geometry and minimum one-device-pixel hairline guarantee.
func Stroke(p *ui.Painter, box ui.Rect, radii [4]float32, width float32, c sty.Color) {
	if c.A == 0 || width <= 0 || box.W <= 0 || box.H <= 0 {
		return
	}
	if s := p.Scale(); s > 0 {
		width = max(width, 1/s)
	}
	if !HasRadius(radii) {
		p.Border(box, c, width, 0)
		return
	}
	if 2*width >= min(box.W, box.H) {
		Fill(p, box, radii, c)
		return
	}
	inset := width / 2
	inner := ui.Rect{
		X: box.X + inset,
		Y: box.Y + inset,
		W: box.W - 2*inset,
		H: box.H - 2*inset,
	}
	r := FitRadii(box.W, box.H, radii)
	for i := range r {
		r[i] = max(r[i]-inset, 0)
	}
	path := Path(inner, r, DefaultSmoothing)
	path.Join(ui.RoundJoin)
	p.StrokePath(path, width, c)
}

// Clip clips fn to box rounded with continuous corners (DefaultSmoothing).
func Clip(p *ui.Painter, box ui.Rect, radii [4]float32, fn func()) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	if !HasRadius(radii) {
		p.Clip(box, 0, fn)
		return
	}
	p.ClipPath(Path(box, radii, DefaultSmoothing), fn)
}
