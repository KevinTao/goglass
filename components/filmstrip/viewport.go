package filmstrip

import "math"

const overscanThumbs = 6

// stripLayout computes horizontal positions and sizes for uniform-pitch
// thumbnails with smoothly animated enlargement and breathing gaps around the
// active (and closing previous) thumbnail so selection changes glide
// continuously without layout jumps.
type stripLayout struct {
	count         int
	thumbW        float32
	thumbH        float32
	gap           float32
	activeIdx     int
	activeWeight  float32 // [0, 1] opening weight for activeIdx
	prevActiveIdx int     // -1 when none
	prevWeight    float32 // [0, 1] closing weight for prevActiveIdx
	activeGap     float32 // max extra horizontal breathing space on each side
	activeScale   float32 // size multiplier for active thumbnail (>= 1)
	leadPad       float32 // leading/trailing inset inside the scroll track
	centerEnds    bool    // allow first/last thumbnails to scroll to exact viewport center
}

func (l stripLayout) pitch() float32 {
	return l.thumbW + l.gap
}

func (l stripLayout) extraScale() float32 {
	if l.activeScale <= 1 {
		return 0
	}
	return l.activeScale - 1
}

// itemActiveWeight returns the animated [0, 1] active emphasis weight for i.
func (l stripLayout) itemActiveWeight(i int) float32 {
	if i == l.activeIdx {
		return l.activeWeight
	}
	if i == l.prevActiveIdx && l.prevActiveIdx != l.activeIdx {
		return l.prevWeight
	}
	return 0
}

// itemW returns the animated width of thumbnail i.
func (l stripLayout) itemW(i int) float32 {
	return l.thumbW * (1 + l.extraScale()*l.itemActiveWeight(i))
}

// itemH returns the animated height of thumbnail i.
func (l stripLayout) itemH(i int) float32 {
	return l.thumbH * (1 + l.extraScale()*l.itemActiveWeight(i))
}

func (l stripLayout) targetTotalExtra(targetIdx int, weight float32) float32 {
	if targetIdx < 0 || targetIdx >= l.count || weight <= 0 {
		return 0
	}
	var extra float32
	if l.activeGap > 0 {
		g := l.activeGap * weight
		if targetIdx > 0 {
			extra += g
		}
		if targetIdx < l.count-1 {
			extra += g
		}
	}
	extra += l.thumbW * l.extraScale() * weight
	return extra
}

func (l stripLayout) targetShiftFor(targetIdx int, weight float32, i int) float32 {
	if targetIdx < 0 || targetIdx >= l.count || weight <= 0 {
		return 0
	}
	g := max(float32(0), l.activeGap) * weight
	dw := l.thumbW * l.extraScale() * weight
	if i == targetIdx {
		if targetIdx > 0 {
			return g
		}
		return 0
	}
	if i > targetIdx {
		shift := dw + g
		if targetIdx > 0 {
			shift += g
		}
		return shift
	}
	return 0
}

// totalWidth returns the full scrollable content width in DIPs.
func (l stripLayout) totalWidth() float32 {
	if l.count <= 0 {
		return 0
	}
	w := 2*l.leadPad + float32(l.count)*l.thumbW + float32(l.count-1)*l.gap
	w += l.targetTotalExtra(l.activeIdx, l.activeWeight)
	if l.prevActiveIdx != l.activeIdx {
		w += l.targetTotalExtra(l.prevActiveIdx, l.prevWeight)
	}
	return w
}

// minScroll returns the minimum horizontal scroll offset for a viewport of width viewW.
func (l stripLayout) minScroll(viewW float32) float32 {
	if l.count <= 0 || viewW <= 0 || !l.centerEnds {
		return 0
	}
	return l.itemCenterX(0) - viewW/2
}

// maxScroll returns the maximum horizontal scroll offset for a viewport of width viewW.
func (l stripLayout) maxScroll(viewW float32) float32 {
	if l.count <= 0 || viewW <= 0 {
		return 0
	}
	if l.centerEnds {
		return l.itemCenterX(l.count-1) - viewW/2
	}
	return max(float32(0), l.totalWidth()-viewW)
}

// itemX returns the content-space left X of thumbnail i.
func (l stripLayout) itemX(i int) float32 {
	x := l.leadPad + float32(i)*l.pitch()
	x += l.targetShiftFor(l.activeIdx, l.activeWeight, i)
	if l.prevActiveIdx != l.activeIdx {
		x += l.targetShiftFor(l.prevActiveIdx, l.prevWeight, i)
	}
	return x
}

// itemCenterX returns the content-space horizontal center of thumbnail i.
func (l stripLayout) itemCenterX(i int) float32 {
	return l.itemX(i) + l.itemW(i)/2
}

// centerScrollFor returns the clamped horizontal scroll offset that centers
// thumbnail i inside a viewport of width viewW.
func (l stripLayout) centerScrollFor(i int, viewW float32) float32 {
	if l.count <= 0 || viewW <= 0 {
		return 0
	}
	i = clampIndex(i, l.count)
	cx := l.itemCenterX(i)
	return clamp32(cx-viewW/2, l.minScroll(viewW), l.maxScroll(viewW))
}

// visibleWindow returns the half-open index range [start, end) of thumbnails
// that intersect [scrollX, scrollX+viewW], padded by overscanThumbs on each side.
func (l stripLayout) visibleWindow(scrollX, viewW float32) (start, end int) {
	if l.count <= 0 || viewW <= 0 || l.pitch() <= 0 {
		return 0, 0
	}
	// Account for activeGap + activeScale shift conservatively so we never clip an item early.
	maxExtra := 4*max(float32(0), l.activeGap) + 2*l.thumbW*l.extraScale()
	adjLeft := scrollX - l.leadPad - maxExtra
	adjRight := scrollX + viewW - l.leadPad
	p := l.pitch()
	start = max(0, int(math.Floor(float64(adjLeft/p)))-overscanThumbs)
	end = min(l.count, int(math.Ceil(float64(adjRight/p)))+1+overscanThumbs)
	if start > end {
		start = end
	}
	return start, end
}

// indexAtContentX returns the nearest thumbnail index for a content-space X
// coordinate. Returns -1 when count == 0.
func (l stripLayout) indexAtContentX(contentX float32) int {
	if l.count <= 0 {
		return -1
	}
	p := l.pitch()
	if p <= 0 {
		return 0
	}
	approx := int(math.Floor(float64((contentX - l.leadPad) / p)))
	lo := max(0, approx-3)
	hi := min(l.count-1, approx+3)
	best := clampIndex(approx, l.count)
	bestDist := float32(math.MaxFloat32)
	for i := lo; i <= hi; i++ {
		cx := l.itemCenterX(i)
		d := abs32(contentX - cx)
		if d < bestDist {
			bestDist = d
			best = i
		}
	}
	return best
}

// contentOffsetX returns the X translation applied to content-space coordinates
// inside a viewport of width viewW. When all items fit inside viewW (and
// centerEnds is false), the strip is centered; otherwise it scrolls by clamped scrollX.
func (l stripLayout) contentOffsetX(scrollX, viewW float32) float32 {
	if !l.centerEnds {
		if tw := l.totalWidth(); viewW > 0 && tw < viewW {
			return (viewW - tw) / 2
		}
	}
	return -clamp32(scrollX, l.minScroll(viewW), l.maxScroll(viewW))
}

func clampIndex(i, count int) int {
	if count <= 0 {
		return 0
	}
	if i < 0 {
		return 0
	}
	if i >= count {
		return count - 1
	}
	return i
}

func clamp32(v, lo, hi float32) float32 {
	if lo > hi {
		lo, hi = hi, lo
	}
	return min(max(v, lo), hi)
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// arcPose computes the vertical drop (dy >= 0) and clockwise tangent tilt angle
// in degrees for an item at horizontal offset dx from the track center along a
// circular wheel arc that drops by arcDrop DIPs at |dx| = halfW.
func arcPose(dx, halfW, arcDrop float32) (dy, angleDeg float32) {
	if arcDrop <= 0.01 || halfW <= 1 {
		return 0, 0
	}
	// Radius of the circle passing through (0, 0) and (±halfW, arcDrop).
	r := (halfW*halfW + arcDrop*arcDrop) / (2 * arcDrop)
	// Clamp dx inside 0.85*r so sqrt stays well-conditioned for overscanned items.
	clampedDX := clamp32(dx, -0.85*r, 0.85*r)
	dy = r - float32(math.Sqrt(float64(r*r-clampedDX*clampedDX)))
	sinTheta := clamp32(clampedDX/r, -0.6, 0.6)
	angleDeg = float32(math.Asin(float64(sinTheta)) * 180 / math.Pi)
	return dy, angleDeg
}
