package morph

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

const (
	DropDuration  = 560 * time.Millisecond
	pullThickness = 44
)
const (
	pullLong = iota
	pullShort
	pullCircle
)

// Measurements in the opening direction. The first 80 ms replace the
// recorded finger pull. The recording starts with the lip already extended.
// All widths are full spans, end is the leading edge measured from the button.
type pullFrame struct {
	ms, bar, Neck, width, end, Radius, gap float32
}

// DropFrame resolves both the standard overlay and custom inline previews.
// Bar and Body are in screen coordinates. The contour is built facing down.
type DropFrame struct {
	pullFrame
	Bar, Body                      ui.Rect
	Content, Scale, Label, Chevron float32
	shape                          int
	dir                            Direction
	thickness, cap, offset         float32
}

var pullTrack = [...]pullFrame{
	// ms   bar  Neck body  end   Radius gap
	{0, 252, 162, 162, 44, 0, 0},
	{36, 256, 162, 162, 62, 9, 0},
	{80, 252, 160, 162, 102, 34, 0},
	{130, 244, 156, 170, 148, 52, 0},
	{147, 233, 131, 172, 167, 62, 0},
	{180, 220, 119, 190, 231, 94, 0},
	{213, 198, 116, 226, 288, 112, 0},
	{247, 184, 132, 242, 321, 111, 0},
	{280, 166, 129, 267, 343, 92, 4},
	{298, 157, 106, 277, 350, 80, 8},
	{307, 153, 6, 282, 353, 75, 10},
	{313, 151, 6, 285, 355, 71, 11},
	{347, 144, 0, 294, 362, 57, 13},
	{397, 138, 0, 302, 367, 41, 19},
	{460, 135, 0, 305, 369, 32, 21},
	{560, 136, 0, 304, 368, 31, 20},
}

// ResolveDrop maps the recorded 252×44 to 304×304 motion onto measured
// endpoints. Buttons contract with the bar. Custom anchors can keep
// their own surface and layout throughout the transition.
func ResolveDrop(from, to Endpoint, dir Direction, progress float32, contract bool) DropFrame {
	a, b := dir.local(from.Bounds), dir.local(to.Bounds)
	if min(a.W, a.H, b.W, b.H) <= 0 {
		return DropFrame{}
	}
	ms := progress * 560
	f := DropFrame{pullFrame: pullKeyframe(ms), dir: dir, thickness: a.H, cap: min(a.W/2, a.H/2, from.Radius), shape: pullLong}
	unit := min(a.H, a.W) / pullThickness
	span := a.W / unit
	depth := f.end - pullThickness
	straight := (span - pullThickness) * (f.bar - pullThickness) / (252 - pullThickness)
	f.bar = pullThickness + straight
	switch {
	case span <= 44.5:
		f.shape = pullShort
		if a.W == a.H && f.cap >= a.W/2 {
			f.shape = pullCircle
		}
		f.width = min(f.width, float32(math.Sqrt(float64(depth*(depth+pullThickness)))))
		f.Neck = min(f.width, 32)
	case span < 180:
		f.shape = pullShort
		f.width = min(f.width, straight+depth*1.1)
		f.Neck = straight + min(16, depth*.5)
	}
	if f.shape != pullLong {
		f.Neck *= 1 - .45*smooth(36, 180, ms)
	}
	rawGap := b.Y - a.Y - a.H
	gap := max(0, rawGap)
	f.bar *= unit
	if !contract {
		f.bar = a.W
	}
	f.width *= b.W / 304
	f.Neck = min(f.Neck*unit, f.width, f.bar*.94)
	// Start drawing out the filament several frames before separation.
	// The final few DIPs stay visible while the shoulders roll back.
	f.Neck = mix(f.Neck, min(6*unit, f.Neck), smooth(247, 302, ms)) * (1 - smooth(302, 313, ms))
	f.gap *= gap / 20
	f.end = a.H + depth*((b.H+gap)/324)
	h := max(0, f.end-a.H-f.gap)
	f.Radius = min(f.width/2, h/2, max(0, f.Radius+(to.Radius-31)*smooth(307, 560, ms)))
	cx := a.X + a.W/2
	f.offset = (b.X + b.W/2 - cx) * smooth(80, 347, ms)
	// If window-edge clamping pulls b back toward/over a (rawGap < 0), smoothly
	// shift the emerging body toward b.Y so progress -> 1 lands on to.Bounds
	// without jumping.
	yShift := min(0, rawGap) * smooth(80, 560, ms)
	f.Bar = dir.world(ui.Rect{X: cx - f.bar/2, Y: a.Y, W: f.bar, H: a.H})
	f.Body = dir.world(ui.Rect{X: cx + f.offset - f.width/2, Y: a.Y + a.H + f.gap + yShift, W: f.width, H: h})
	f.Label = 1 - smooth(108, 275, ms)
	if f.shape == pullShort {
		f.Label = 1 - smooth(36, 147, ms)
	}
	f.Chevron = smooth(285, 360, ms)
	f.Content = smooth(190, 346, ms)
	f.Scale = min(f.width/b.W, h/b.H) * (.74 + .26*smooth(226, 358, ms))
	if progress >= 1 {
		f.Body = to.Bounds
		f.Scale = 1
	}
	return f
}

func pullKeyframe(ms float32) pullFrame {
	for i := 1; i < len(pullTrack); i++ {
		a, b := pullTrack[i-1], pullTrack[i]
		if ms <= b.ms {
			p, q := pullTrack[max(0, i-2)], pullTrack[min(len(pullTrack)-1, i+1)]
			at := interpolator(ms, p.ms, a.ms, b.ms, q.ms)
			return pullFrame{ms, at(p.bar, a.bar, b.bar, q.bar), at(p.Neck, a.Neck, b.Neck, q.Neck),
				at(p.width, a.width, b.width, q.width), at(p.end, a.end, b.end, q.end),
				at(p.Radius, a.Radius, b.Radius, q.Radius), at(p.gap, a.gap, b.gap, q.gap)}
		}
	}
	return pullTrack[len(pullTrack)-1]
}

// Use the same panes as Gallery cards, including the software Lens used for snapshots.
type DropSurface struct {
	t        theme.Theme
	material ui.Material
	solid    bool
}

func NewDropSurface(c *ui.Context, t theme.Theme, skin Skin, lens liquid.Material) DropSurface {
	s := DropSurface{t: t, solid: skin == Solid}
	if t.FlatSurface || c.Preferences().ReduceTransparency {
		s.t.Card = face.FlatFill(c, t.Card)
		return s
	}
	switch skin {
	case Liquid:
		s.material = face.Liquid{}
	case Solid:
		s.material = card.Pane(t)
	default:
		s.material = lens
	}
	return s
}

func (s DropSurface) pane(p *ui.Painter, box ui.Rect, radius float32) {
	if s.material != nil {
		s.material.PaintMaterial(p, box, corner.Uniform(radius))
	} else {
		corner.Fill(p, box, corner.Uniform(radius), s.t.Card)
	}
}

func (s DropSurface) Paint(p *ui.Painter, r ui.Rect, radius float32) {
	s.pane(p, r, radius)
	if s.solid || s.material == nil {
		card.Edge(s.t, radius)(p, r)
	}
}

// Keep the glass, light and content in the same local coordinate space.
func (s DropSurface) Control(c *ui.Context, el, source ui.Element, cornerRadius float32) {
	follow.Apply(c, el, source, follow.Options{Max: 1.8})
	light := glow.Track(el)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		strength, x, y := light()
		radius := min(cornerRadius, r.W/2, r.H/2)
		s.Paint(p, r, radius)
		glow.Draw(p, r, radius, r.X+x, r.Y+y, strength, s.t.Dark)
	})
}

// Depth measures the leading edge from the lip of the button.
func (f DropFrame) Depth() float32 { return f.end - f.thickness }

func (f DropFrame) Joined() bool {
	return f.end > f.thickness && f.Neck > 0
}

// PaintJoined paints a single outline, including the source capsule.
func (f DropFrame) PaintJoined(p *ui.Painter, s DropSurface, x, y float32) {
	cx, cy := x+f.Bar.X+f.Bar.W/2, y+f.Bar.Y+f.Bar.H/2
	angle := [...]float32{0, 180, -90, 90}[f.dir]
	p.Transform(ui.Rotation(angle).Around(cx, cy), func() {
		if f.dir == Up || f.dir == Right {
			f.offset = -f.offset
		}
		f.paintJoined(p, cx, cy-f.thickness/2, s)
	})
}

func (f DropFrame) paintJoined(p *ui.Painter, cx, top float32, s DropSurface) {
	bar := ui.Rect{X: cx - f.bar/2, Y: top, W: f.bar, H: f.thickness}
	body := ui.Rect{X: cx + f.offset - f.width/2, Y: top + f.thickness + f.gap, W: f.width, H: f.end - f.thickness - f.gap}
	p.Shadow(bar, f.cap, 0, 3, 9, -2, s.t.Lift)
	p.Shadow(body, f.Radius, 0, 6, 18, -4, s.t.Lift)

	// Sample the backdrop once inside the continuous outline. Painting
	// overlapping panes would double the tint and leave a rim across the neck.
	path := f.contour(cx, top)
	p.ClipPath(path, func() {
		box := path.Bounds()
		s.pane(p, box, 0)
	})
	face.PathEdge(p, path, s.t, s.t.Edge, 1)
}

// Trace a single silhouette while attached. Both tangents at the waist
// point down, so the cap flows into the drop without a corner or a seam.
func (f DropFrame) contour(cx, top float32) *ui.Path {
	const quarter = .55228475 // cubic approximation of a quarter circle
	cap := f.cap
	outer, neck, head := f.bar/2, f.Neck/2, f.width/2
	lip := top + f.thickness
	end := top + f.end
	bodyTop := lip + f.gap
	radius := min(f.Radius, (end-bodyTop)/2, head)
	// The shoulders round off as the two faces peel apart. Reach zero
	// height at separation, leaving two level, tangent surfaces.
	curl := min(8, (end-lip)*.3, neck*.25)
	join := lip + curl + .42*f.gap
	capInset := min(cap, (outer-neck)*.67)
	shoulder := outer - capInset
	shoulderY, capHandle := lip, float32(cap*quarter)
	shoulderX, shoulderDY := capInset*quarter, float32(0)
	bendX, bendY := (shoulder-neck)*(.65+.35*smooth(247, 307, f.ms)), float32(0)
	// The circle has no flat underside. Stop on the cap arc
	// and continue along its tangent into the narrowing neck.
	if f.shape == pullCircle {
		shoulder = neck + min(6, (outer-neck)*.45, neck*.5)
		cos := shoulder / cap
		sin := float32(math.Sqrt(float64(1 - cos*cos)))
		shoulderY = top + cap + cap*sin
		// Cubic handle for the remaining circular arc, 4r/3 tan(θ/4).
		capHandle = 4 * cap / 3 * float32(math.Tan(math.Acos(float64(cos))/4))
		shoulderX, shoulderDY = capHandle*sin, capHandle*cos
		bendX = (shoulder - neck) * .65
		bendY = bendX * cos / sin
	}
	// As the neck recedes, the shoulder of the drop becomes the flat
	// top and rounded corner of the detached panel.
	peel := smooth(232, 307, f.ms)
	dx := min(8, (head-neck)*.32)
	dy := min(8, (radius-curl)*.3)
	flare := float32(1)
	if f.shape != pullLong {
		dx = min(10, (head-neck)*.32)
		flare = .32
		dy *= .7
	}
	crown := neck + dx + max(0, head-radius-neck-dx)*peel
	turn := bodyTop + curl + dy*(1-peel)
	// Match the tangent across the small fillet and the larger arc.
	handleX := (head - crown) * quarter
	handleY := min((bodyTop+radius-turn)*.6, handleX) * (1 - peel) * flare
	// Construct one half from the flat top to the flat bottom. Mirror it
	// in reverse order so antialiasing never draws a center seam.
	type segment struct{ x1, y1, x2, y2, x, y float32 }
	half := [...]segment{
		{outer - cap + cap*quarter, top, outer, top + cap - cap*quarter, outer, top + cap},
		{outer, lip - cap + capHandle, shoulder + shoulderX, shoulderY - shoulderDY, shoulder, shoulderY},
		{shoulder - bendX, shoulderY + bendY, neck, join - curl*quarter - .24*f.gap, neck, join},
		{neck, join + dy*.7*(1-peel) + .36*f.gap, crown - mix(handleX*.14, crown-neck, peel), turn - handleY*.14, crown, turn},
		{crown + handleX, turn + handleY, head, bodyTop + radius - (bodyTop+radius-turn)*quarter, head, bodyTop + radius},
		{head, bodyTop + radius, head, end - radius, head, end - radius},
		{head, end - radius + radius*quarter, head - radius + radius*quarter, end, head - radius, end},
	}
	path := new(ui.Path).MoveTo(cx-outer+cap, top).LineTo(cx+outer-cap, top)
	// Shift only the body side of the fillet when the panel is off-center.
	shift := func(i int) float32 {
		if i >= 3 {
			return f.offset
		}
		return 0
	}
	for i, s := range half {
		path.CubeTo(cx+shift(i-1)+s.x1, s.y1, cx+shift(i)+s.x2, s.y2, cx+shift(i)+s.x, s.y)
	}
	path.LineTo(cx+f.offset-head+radius, end)
	for i := len(half) - 1; i >= 0; i-- {
		s := half[i]
		x, y := outer-cap, top
		if i > 0 {
			x, y = half[i-1].x, half[i-1].y
		}
		path.CubeTo(cx+shift(i)-s.x2, s.y2, cx+shift(i-1)-s.x1, s.y1, cx+shift(i-1)-x, y)
	}
	return path.Close()
}
