// Package callout provides the shared floating glass callout engine used by
// components/contextmenu and components/bubble:
//
//   - Unified rounded-rectangle + smooth rounded pointer triangle (beak) in all
//     four orientations (Top, Bottom, Left, Right), rendered seamlessly with a
//     single Kage liquid-glass SDF shader on the GPU (zero mask-atlas overhead)
//     and an identical smooth vector Path fallback on software/high-contrast.
//   - Anchor-to-window placement with automatic edge flipping and tip clamping so
//     the pointer triangle always aims accurately at the origin point.
//   - Liquid Popover-inspired dual-channel spring emergence animation (travel +
//     size) that grows elastically out of the origin point and retracts cleanly
//     back into it on dismissal.
package callout

import (
	"math"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Side controls which side of the origin/anchor the callout panel appears on.
// For example, SideTop places the panel above the origin with its pointer
// triangle on the bottom edge pointing down toward the origin (like a macOS
// Dock context menu).
type Side int

const (
	// SideAuto chooses the side with the most room, preferring preferredSide
	// and flipping to the opposite side if the panel would clip the viewport.
	SideAuto Side = iota
	// SideTop places the panel above the origin (triangle on bottom edge).
	SideTop
	// SideBottom places the panel below the origin (triangle on top edge).
	SideBottom
	// SideLeft places the panel to the left of the origin (triangle on right edge).
	SideLeft
	// SideRight places the panel to the right of the origin (triangle on left edge).
	SideRight
)

// Align controls how the panel aligns along the cross-axis relative to the
// origin point or anchor rect.
type Align int

const (
	AlignCenter Align = iota
	AlignStart
	AlignEnd
)

// Skin selects the glass surface treatment of the callout.
type Skin uint8

const (
	SkinSolid Skin = iota
	SkinLiquid
	SkinLens
	SkinCustom
)

// Defaults shared across contextmenu and bubble.
const (
	DefaultArrowW        = float32(20)
	DefaultArrowH        = float32(9)
	DefaultGap           = float32(4)
	DefaultWindowMargin  = float32(10)
	DefaultOpenDuration  = 460 * time.Millisecond
	DefaultCloseDuration = 260 * time.Millisecond
	DefaultBounce        = 0.24
)

// Placement is the resolved geometry of a callout panel in window DIPs.
type Placement struct {
	// Side is the concrete resolved side (never SideAuto).
	Side Side
	// Body is the resting rectangle of the callout body (excluding the arrow).
	Body ui.Rect
	// AnchorX, AnchorY is the origin point the arrow points toward.
	AnchorX, AnchorY float32
	// TipPos is the position of the arrow tip along the panel's attaching edge:
	// an X coordinate in window DIPs for SideTop/SideBottom, or a Y coordinate
	// in window DIPs for SideLeft/SideRight.
	TipPos float32
	// ArrowW, ArrowH are the base width and protrusion height of the triangle.
	ArrowW, ArrowH float32
}

// ResolvePlacement computes the resting Body rect, resolved Side, and clamped
// arrow TipPos for a panel of size (panelW, panelH) anchored to anchorRect
// inside a viewport of (winW, winH). When anchorRect has zero W/H, it behaves
// as a point origin at (anchorRect.X, anchorRect.Y).
func ResolvePlacement(
	anchorRect ui.Rect,
	panelW, panelH float32,
	winW, winH float32,
	side, preferred Side,
	align Align,
	gap, arrowW, arrowH, radius, margin float32,
) Placement {
	if preferred == SideAuto {
		preferred = SideTop
	}
	resolved := side
	if resolved == SideAuto {
		resolved = preferred
	}

	ax := anchorRect.X + anchorRect.W/2
	ay := anchorRect.Y + anchorRect.H/2
	needV := panelH + arrowH + gap + margin
	needH := panelW + arrowH + gap + margin

	// Flip if the chosen side overflows the viewport while the opposite fits better.
	if winW > 0 && winH > 0 {
		switch resolved {
		case SideTop:
			spaceAbove := anchorRect.Y
			spaceBelow := winH - (anchorRect.Y + anchorRect.H)
			if spaceAbove < needV && spaceBelow > spaceAbove {
				resolved = SideBottom
			}
		case SideBottom:
			spaceBelow := winH - (anchorRect.Y + anchorRect.H)
			spaceAbove := anchorRect.Y
			if spaceBelow < needV && spaceAbove > spaceBelow {
				resolved = SideTop
			}
		case SideLeft:
			spaceLeft := anchorRect.X
			spaceRight := winW - (anchorRect.X + anchorRect.W)
			if spaceLeft < needH && spaceRight > spaceLeft {
				resolved = SideRight
			}
		case SideRight:
			spaceRight := winW - (anchorRect.X + anchorRect.W)
			spaceLeft := anchorRect.X
			if spaceRight < needH && spaceLeft > spaceRight {
				resolved = SideLeft
			}
		}
	}

	var body ui.Rect
	body.W = panelW
	body.H = panelH
	var origX, origY float32

	switch resolved {
	case SideTop:
		origX = ax
		origY = anchorRect.Y
		body.Y = origY - gap - arrowH - panelH
		body.X = crossAxisPos(anchorRect.X, anchorRect.W, panelW, align, radius, arrowW)
	case SideBottom:
		origX = ax
		origY = anchorRect.Y + anchorRect.H
		body.Y = origY + gap + arrowH
		body.X = crossAxisPos(anchorRect.X, anchorRect.W, panelW, align, radius, arrowW)
	case SideLeft:
		origX = anchorRect.X
		origY = ay
		body.X = origX - gap - arrowH - panelW
		body.Y = crossAxisPos(anchorRect.Y, anchorRect.H, panelH, align, radius, arrowW)
	case SideRight:
		origX = anchorRect.X + anchorRect.W
		origY = ay
		body.X = origX + gap + arrowH
		body.Y = crossAxisPos(anchorRect.Y, anchorRect.H, panelH, align, radius, arrowW)
	}

	// Clamp body inside viewport margins while keeping room for the arrow.
	if winW > 0 && winH > 0 {
		minX, maxX := margin, winW-margin-panelW
		minY, maxY := margin, winH-margin-panelH
		switch resolved {
		case SideTop:
			maxY = winH - margin - panelH - arrowH
		case SideBottom:
			minY = margin + arrowH
		case SideLeft:
			maxX = winW - margin - panelW - arrowH
		case SideRight:
			minX = margin + arrowH
		}
		if maxX < minX {
			body.X = margin
		} else {
			body.X = clamp(body.X, minX, maxX)
		}
		if maxY < minY {
			body.Y = margin
		} else {
			body.Y = clamp(body.Y, minY, maxY)
		}
	}

	// Compute clamped arrow tip coordinate along the attaching edge.
	edgeInset := radius + arrowW/2 + 4
	var tipPos float32
	switch resolved {
	case SideTop, SideBottom:
		lo := body.X + edgeInset
		hi := body.X + body.W - edgeInset
		if lo > hi {
			tipPos = body.X + body.W/2
		} else {
			tipPos = clamp(origX, lo, hi)
		}
	case SideLeft, SideRight:
		lo := body.Y + edgeInset
		hi := body.Y + body.H - edgeInset
		if lo > hi {
			tipPos = body.Y + body.H/2
		} else {
			tipPos = clamp(origY, lo, hi)
		}
	}

	return Placement{
		Side:    resolved,
		Body:    body,
		AnchorX: origX,
		AnchorY: origY,
		TipPos:  tipPos,
		ArrowW:  arrowW,
		ArrowH:  arrowH,
	}
}

func crossAxisPos(anchorStart, anchorLen, panelLen float32, align Align, radius, arrowW float32) float32 {
	center := anchorStart + anchorLen/2
	// Place the tip nicely near the start/end corner (like macOS Dock menus
	// where the arrow sits near the left edge rather than dead-center).
	tipInset := radius + arrowW/2 + 10
	if tipInset > panelLen/2 {
		tipInset = panelLen / 2
	}
	switch align {
	case AlignStart:
		if anchorLen <= 1 {
			return center - tipInset
		}
		return anchorStart
	case AlignEnd:
		if anchorLen <= 1 {
			return center - (panelLen - tipInset)
		}
		return anchorStart + anchorLen - panelLen
	default: // AlignCenter
		return center - panelLen/2
	}
}

// Motion holds the dual-channel spring progress (inspired by components/popup)
// for a single frame of a callout's open/close transition.
type Motion struct {
	Travel       float32
	Size         float32
	Bloom        float32
	ContentAlpha float32
	ShadowAlpha  float32
	ArrowScale   float32
}

// Animation owns both springs for the lifetime of a callout.
type Animation struct {
	open         *ui.Signal[bool]
	travel, size *ui.Animated
}

func Animate(visible *ui.Signal[bool], openDur, closeDur time.Duration, bounce float64) *Animation {
	a := &Animation{visible, ui.NewAnimated(0, ui.Animation{}), ui.NewAnimated(0, ui.Animation{})}
	if openDur <= 0 {
		openDur = DefaultOpenDuration
	}
	if closeDur <= 0 {
		closeDur = DefaultCloseDuration
	}

	ui.Watch(visible.Get, func(open, _ bool) {
		travelAnim := ui.Animation{Spring: ui.SpringOptions{Duration: closeDur}}
		sizeAnim := ui.Animation{Spring: ui.SpringOptions{Duration: max(1, closeDur-closeDur/4)}}
		if open {
			travelAnim.Spring = ui.SpringOptions{Duration: openDur, Bounce: bounce}
			sizeAnim.Spring = ui.SpringOptions{Duration: openDur, Bounce: bounce * 0.65}
		}

		target := motion.Bool(open)
		a.travel.Animate(target, travelAnim)
		a.size.Animate(target, sizeAnim)
	})
	return a
}
func (a *Animation) Visible() bool {
	return a.open.Get() || a.travel.Get() > .008 || a.size.Get() > .008
}
func (a *Animation) Progress() float32 {
	if a == nil {
		return 0
	}
	return a.travel.Get()
}
func (a *Animation) Motion() Motion {
	travel, size := a.travel.Get(), a.size.Get()
	bloom := smoothstep(0.06, 1.0, size)
	contentAlpha := smoothstep(0.58, 0.96, bloom)
	shadowAlpha := smoothstep(0.50, 1.0, size)
	arrowScale := smoothstep(0.22, 0.85, size)

	return Motion{
		Travel:       travel,
		Size:         size,
		Bloom:        bloom,
		ContentAlpha: contentAlpha,
		ShadowAlpha:  shadowAlpha,
		ArrowScale:   arrowScale,
	}
}

// Frame is the animated geometry for the current frame.
type Frame struct {
	Body       ui.Rect
	Radius     float32
	TipPos     float32
	ArrowW     float32
	ArrowH     float32
	OuterAlpha float32
}

// MorphFrame interpolates the callout from a compact liquid droplet at the
// origin point (AnchorX, AnchorY) to its full resting Placement.
func MorphFrame(pl Placement, targetRadius float32, m Motion) Frame {
	// Clamp spring overshoot softly so dimensions stay positive and natural.
	s := max(0, m.Size)
	t := m.Travel

	// Starting droplet dimensions at the origin point.
	dropW := min(float32(24), pl.Body.W)
	dropH := min(float32(24), pl.Body.H)

	w := dropW + (pl.Body.W-dropW)*s
	h := dropH + (pl.Body.H-dropH)*s
	w = max(8, w)
	h = max(8, h)

	// Origin center for the droplet right at the tip point.
	originX := pl.TipPos
	originY := pl.AnchorY
	switch pl.Side {
	case SideLeft, SideRight:
		originX = pl.AnchorX
		originY = pl.TipPos
	}

	targetCX := pl.Body.X + pl.Body.W/2
	targetCY := pl.Body.Y + pl.Body.H/2

	// Travel drives the center from the origin point to the resting center.
	cx := originX + (targetCX-originX)*t
	cy := originY + (targetCY-originY)*t

	body := ui.Rect{
		X: cx - w/2,
		Y: cy - h/2,
		W: w,
		H: h,
	}

	// Radius morphs smoothly from a circular droplet to the resting corner radius.
	dropR := min(w, h) / 2
	r := dropR + (targetRadius-dropR)*motion.Clamp01(m.Bloom)
	r = min(r, min(w, h)/2)

	// Arrow grows smoothly out of the body once the droplet expands.
	arrowW := pl.ArrowW * m.ArrowScale
	arrowH := pl.ArrowH * m.ArrowScale

	// Keep the arrow tip anchored along the growing edge.
	var tipPos float32
	edgeInset := r + arrowW/2 + 2
	switch pl.Side {
	case SideTop, SideBottom:
		lo := body.X + edgeInset
		hi := body.X + body.W - edgeInset
		if lo > hi {
			tipPos = body.X + body.W/2
		} else {
			tipPos = clamp(pl.TipPos, lo, hi)
		}
	case SideLeft, SideRight:
		lo := body.Y + edgeInset
		hi := body.Y + body.H - edgeInset
		if lo > hi {
			tipPos = body.Y + body.H/2
		} else {
			tipPos = clamp(pl.TipPos, lo, hi)
		}
	}

	return Frame{
		Body:       body,
		Radius:     r,
		TipPos:     tipPos,
		ArrowW:     arrowW,
		ArrowH:     arrowH,
		OuterAlpha: smoothstep(0.02, 0.25, m.Size),
	}
}

// SurfaceOptions configures how Paint draws the unified callout surface.
type SurfaceOptions struct {
	Skin         Skin
	CustomMat    liquid.Material
	HasCustomMat bool
	Tint         sty.Color
	SoftwareLens bool
	ShadowAlpha  float32
	Opacity      float32
}

// Paint draws the complete callout (shadow + unified glass body with pointer
// triangle + rim highlight) in window coordinates.
func Paint(p *ui.Painter, t theme.Theme, side Side, fr Frame, opts SurfaceOptions) {
	if fr.Body.W <= 1 || fr.Body.H <= 1 || fr.OuterAlpha <= 0.005 {
		return
	}
	alpha := fr.OuterAlpha
	if opts.Opacity > 0 && opts.Opacity < 1 {
		alpha *= opts.Opacity
	}

	// Soft elevation shadow under the glass body.
	if sa := opts.ShadowAlpha * alpha; sa > 0.01 {
		p.Shadow(fr.Body, fr.Radius, 0, 18*sa, 44*sa, -12*sa, t.Shade.Alpha(sa))
		p.Shadow(fr.Body, fr.Radius, 0, 4*sa, 14*sa, -4*sa, t.Lift.Alpha(sa))
	}

	reduceTrans := p.Preferences().ReduceTransparency
	if reduceTrans {
		paintOpaque(p, t, side, fr, opts.Tint, alpha)
		return
	}

	// On GPU (or when SoftwareLens is explicitly requested), render the entire
	// rounded-rect + smooth pointer triangle with our unified Kage liquid-glass
	// SDF shader so backdrop blur, edge refraction, and specular rim flow
	// seamlessly across the triangle with zero mask-atlas overhead.
	if (p.Accelerated() || opts.SoftwareLens) && (opts.Skin != SkinSolid || face.SolidRimEnabled(t, p.Preferences())) {
		if paintShader(p, t, side, fr, opts, alpha) {
			return
		}
	}

	// Clean software fallback using a single seamless vector Path.
	paintSoftware(p, t, side, fr, opts, alpha)
}

func paintOpaque(p *ui.Painter, t theme.Theme, side Side, fr Frame, tint sty.Color, alpha float32) {
	bg := t.Background
	bg.A = 255
	c := t.Popover.Over(bg)
	if tint.A > 0 {
		c = c.MixOklab(tint, float32(tint.A)/255*0.35)
	}
	c.A = 255
	path := Path(fr.Body, fr.Radius, side, fr.TipPos, fr.ArrowW, fr.ArrowH)
	p.FillPath(path, c.Alpha(alpha))
	borderW := t.Hairline
	if p.Preferences().HighContrast {
		borderW = 2
	}
	p.StrokePath(path, borderW, t.Border.Alpha(alpha))
}

func paintSoftware(p *ui.Painter, t theme.Theme, side Side, fr Frame, opts SurfaceOptions, alpha float32) {
	path := Path(fr.Body, fr.Radius, side, fr.TipPos, fr.ArrowW, fr.ArrowH)

	var fill sty.Color
	switch opts.Skin {
	case SkinLiquid:
		if t.Dark {
			fill = sty.Oklch(0.24, 0.004, 260).Alpha(0.76)
		} else {
			fill = sty.Oklch(0.985, 0.002, 265).Alpha(0.80)
		}
	case SkinLens, SkinCustom:
		if t.Dark {
			fill = sty.Oklch(0.22, 0.004, 260).Alpha(0.78)
		} else {
			fill = sty.Oklch(0.985, 0.002, 265).Alpha(0.84)
		}
	default: // SkinSolid
		fill = t.Popover
	}
	if opts.Tint.A > 0 {
		fill = fill.MixOklab(opts.Tint, float32(opts.Tint.A)/255*0.32)
	}
	p.FillPath(path, fill.Alpha(alpha))
	if opts.Skin == SkinSolid {
		face.PathEdge(p, path, t, t.PopoverEdge, alpha)
		return
	}

	// Specular top rim clipped to the unified callout contour.
	p.ClipPath(path, func() {
		topY := fr.Body.Y
		if side == SideBottom {
			topY -= fr.ArrowH
		}
		p.Fill(ui.Rect{X: fr.Body.X - fr.ArrowH, Y: topY, W: fr.Body.W + 2*fr.ArrowH, H: max(1, t.Hairline*2)}, t.Rim.Alpha(0.75*alpha), 0)
	})

	// Single continuous hairline border around the entire body + triangle.
	borderW := max(t.Hairline, 1/max(p.Scale(), 1))
	borderCol := t.PopoverEdge
	if opts.Skin == SkinLens || opts.Skin == SkinLiquid {
		if t.Dark {
			borderCol = sty.RGB(255, 255, 255).Alpha(0.22)
		} else {
			borderCol = sty.RGB(0, 0, 0).Alpha(0.14)
		}
	}
	p.StrokePath(path, borderW, borderCol.Alpha(alpha))
}

// Path builds a single unified rounded-rectangle path with a smooth rounded
// pointer triangle protruding from the edge facing the origin.
func Path(r ui.Rect, radius float32, side Side, tipPos, arrowW, arrowH float32) *ui.Path {
	rad := min(radius, min(r.W/2, r.H/2))
	if arrowW <= 0.5 || arrowH <= 0.5 {
		return corner.Path(r, corner.Uniform(rad), corner.DefaultSmoothing)
	}

	k := float32(0.55228475) * rad
	halfW := arrowW / 2
	fillet := min(halfW*0.35, 5)
	apexSpread := min(halfW*0.24, 3.2)

	x0, y0 := r.X, r.Y
	x1, y1 := r.X+r.W, r.Y+r.H

	var path ui.Path
	path.MoveTo(x0+rad, y0)

	// Top edge (arrow points UP when panel is SideBottom).
	if side == SideBottom {
		tipX := clamp(tipPos, x0+rad+halfW+fillet, x1-rad-halfW-fillet)
		leftBase := tipX - halfW
		rightBase := tipX + halfW
		apexY := y0 - arrowH
		path.LineTo(leftBase-fillet, y0)
		path.QuadTo(leftBase+fillet*0.3, y0, tipX-apexSpread, apexY+apexSpread*0.6)
		path.QuadTo(tipX, apexY-apexSpread*0.3, tipX+apexSpread, apexY+apexSpread*0.6)
		path.QuadTo(rightBase-fillet*0.3, y0, rightBase+fillet, y0)
	}
	path.LineTo(x1-rad, y0)
	path.CubeTo(x1-rad+k, y0, x1, y0+rad-k, x1, y0+rad)

	// Right edge (arrow points RIGHT when panel is SideLeft).
	if side == SideLeft {
		tipY := clamp(tipPos, y0+rad+halfW+fillet, y1-rad-halfW-fillet)
		topBase := tipY - halfW
		botBase := tipY + halfW
		apexX := x1 + arrowH
		path.LineTo(x1, topBase-fillet)
		path.QuadTo(x1, topBase+fillet*0.3, apexX-apexSpread*0.6, tipY-apexSpread)
		path.QuadTo(apexX+apexSpread*0.3, tipY, apexX-apexSpread*0.6, tipY+apexSpread)
		path.QuadTo(x1, botBase-fillet*0.3, x1, botBase+fillet)
	}
	path.LineTo(x1, y1-rad)
	path.CubeTo(x1, y1-rad+k, x1-rad+k, y1, x1-rad, y1)

	// Bottom edge (arrow points DOWN when panel is SideTop).
	if side == SideTop {
		tipX := clamp(tipPos, x0+rad+halfW+fillet, x1-rad-halfW-fillet)
		rightBase := tipX + halfW
		leftBase := tipX - halfW
		apexY := y1 + arrowH
		path.LineTo(rightBase+fillet, y1)
		path.QuadTo(rightBase-fillet*0.3, y1, tipX+apexSpread, apexY-apexSpread*0.6)
		path.QuadTo(tipX, apexY+apexSpread*0.3, tipX-apexSpread, apexY-apexSpread*0.6)
		path.QuadTo(leftBase+fillet*0.3, y1, leftBase-fillet, y1)
	}
	path.LineTo(x0+rad, y1)
	path.CubeTo(x0+rad-k, y1, x0, y1-rad+k, x0, y1-rad)

	// Left edge (arrow points LEFT when panel is SideRight).
	if side == SideRight {
		tipY := clamp(tipPos, y0+rad+halfW+fillet, y1-rad-halfW-fillet)
		botBase := tipY + halfW
		topBase := tipY - halfW
		apexX := x0 - arrowH
		path.LineTo(x0, botBase+fillet)
		path.QuadTo(x0, botBase-fillet*0.3, apexX+apexSpread*0.6, tipY+apexSpread)
		path.QuadTo(apexX-apexSpread*0.3, tipY, apexX+apexSpread*0.6, tipY-apexSpread)
		path.QuadTo(x0, topBase+fillet*0.3, x0, topBase-fillet)
	}
	path.LineTo(x0, y0+rad)
	path.CubeTo(x0, y0+rad-k, x0+rad-k, y0, x0+rad, y0)
	path.Close()
	return &path
}

func smoothstep(edge0, edge1, x float32) float32 {
	if edge1 <= edge0 {
		if x >= edge1 {
			return 1
		}
		return 0
	}
	u := clamp((x-edge0)/(edge1-edge0), 0, 1)
	return u * u * (3 - 2*u)
}

func clamp(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Abs returns the absolute value of v.
func Abs(v float32) float32 {
	return float32(math.Abs(float64(v)))
}

// Bind keeps placement, hit testing, and the material synchronized with the
// measured content. The tree stays mounted while the springs retract.
func (a *Animation) Bind(c *ui.Context, readTheme func() theme.Theme, panel, canvas ui.Element, anchor func() ui.Rect, side Side, align Align, gap, arrowW, arrowH float32, radiusFor func(theme.Theme) float32, surface func() SurfaceOptions) {
	type pose struct {
		placement Placement
		frame     Frame
		motion    Motion
	}
	state := ui.NewMemo(func() pose {
		radius := radiusFor(readTheme())
		win, box := c.Size().Get(), panel.Size().Get()
		p := ResolvePlacement(anchor(), box.Width, box.Height, win.Width, win.Height, side, SideTop, align, gap, arrowW, arrowH, radius, DefaultWindowMargin)
		m := a.Motion()
		return pose{p, MorphFrame(p, radius, m), m}
	})
	panel.Style(sty.Dynamic(func() sty.Attr {
		v := state.Get()
		box, fr := v.placement.Body, v.frame
		dx := (fr.Body.X + fr.Body.W/2) - (box.X + box.W/2)
		dy := (fr.Body.Y + fr.Body.H/2) - (box.Y + box.H/2)
		insetX, insetY := max(0, (box.W-fr.Body.W)/2), max(0, (box.H-fr.Body.H)/2)
		base := sty.Of(sty.Left(box.X), sty.Top(box.Y), sty.Translate(dx, dy), sty.Opacity(v.motion.ContentAlpha))
		if fr.Body == box {
			return base
		}
		return sty.Of(base, sty.ClipInset(sty.Inset{Top: insetY, Right: insetX, Bottom: insetY, Left: insetX, Radius: fr.Radius}))
	}))
	inert := func() bool { return !a.open.Get() || state.Get().motion.ContentAlpha < .45 }
	panel.IgnoreInput(inert).AccessHidden(inert)
	var opts SurfaceOptions
	ui.Effect(func() { readTheme(); opts = surface(); canvas.Repaint() })
	ui.Effect(func() { state.Get(); canvas.Repaint() })
	canvas.Draw(func(p *ui.Painter, _ ui.Rect) {
		v := state.Get()
		opts.ShadowAlpha = v.motion.ShadowAlpha
		Paint(p, ui.Untrack(readTheme), v.placement.Side, v.frame, opts)
	})
}
