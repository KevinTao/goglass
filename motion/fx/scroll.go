package fx

import (
	"math"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/motion"
)

// ScrollAxis selects the scrolling axis for ScrollPhase and ScrollStyle.
type ScrollAxis uint8

const (
	ScrollVertical ScrollAxis = iota
	ScrollHorizontal
)

// ScrollPhase computes an item's normalized viewport phase in [-1, 1] from
// scroll's current offset along axis:
//
//   - -1.0: item center is at or past the leading/top viewport edge
//   - 0.0: item center is aligned with the viewport center (identity)
//   - +1.0: item center is at or past the trailing/bottom viewport edge
func ScrollPhase(scroll *ui.ScrollState, itemStart, itemSize, viewportSize float32, axis ScrollAxis) float32 {
	if scroll == nil || viewportSize <= 0 {
		return 0
	}
	var offset float32
	if axis == ScrollHorizontal {
		offset = scroll.X()
	} else {
		offset = scroll.Y()
	}
	itemCenter := itemStart + itemSize*0.5 - offset
	viewCenter := viewportSize * 0.5
	phase := (itemCenter - viewCenter) / viewCenter
	if phase < -1 {
		return -1
	}
	if phase > 1 {
		return 1
	}
	return phase
}

// ScrollEffect describes visual transforms driven by a viewport ScrollPhase in
// [-1, 1], inspired by SwiftUI's .scrollTransition modifier.
type ScrollEffect struct {
	hasOpacity bool
	edgeAlpha  float32
	hasScale   bool
	edgeScale  float32
	edgeX      float32
	edgeY      float32
	edgeRotate float32
}

// ScrollOpacity fades items from 1.0 at the viewport center toward edgeOpacity
// near the leading and trailing edges.
func ScrollOpacity(edgeOpacity float32) ScrollEffect {
	return ScrollEffect{hasOpacity: true, edgeAlpha: motion.Clamp01(edgeOpacity)}
}

// ScrollScale scales items from 1.0 at the viewport center toward edgeScale
// near the leading and trailing edges.
func ScrollScale(edgeScale float32) ScrollEffect {
	return ScrollEffect{hasScale: true, edgeScale: max(0.05, edgeScale)}
}

// ScrollOffset shifts items by (edgeX*phase, edgeY*phase) DIPs relative to
// their distance from the viewport center.
func ScrollOffset(edgeX, edgeY float32) ScrollEffect {
	return ScrollEffect{edgeX: edgeX, edgeY: edgeY}
}

// ScrollRotate tilts items by edgeDegrees*phase around their center.
func ScrollRotate(edgeDegrees float32) ScrollEffect {
	return ScrollEffect{edgeRotate: edgeDegrees}
}

// ScrollCombine merges multiple ScrollEffects so all run together.
func ScrollCombine(effects ...ScrollEffect) ScrollEffect {
	var out ScrollEffect
	for _, e := range effects {
		if e.hasOpacity {
			out.hasOpacity = true
			out.edgeAlpha = e.edgeAlpha
		}
		if e.hasScale {
			if out.hasScale {
				out.edgeScale *= e.edgeScale
			} else {
				out.hasScale = true
				out.edgeScale = e.edgeScale
			}
		}
		out.edgeX += e.edgeX
		out.edgeY += e.edgeY
		out.edgeRotate += e.edgeRotate
	}
	return out
}

// ScrollCardDeck is goglass's signature vertical scroll preset: gentle edge
// scale-down, opacity softening, and subtle depth offset.
func ScrollCardDeck() ScrollEffect {
	return ScrollCombine(
		ScrollOpacity(0.50),
		ScrollScale(0.88),
		ScrollOffset(0, 12),
	)
}

// ScrollCarousel is goglass's horizontal carousel scroll preset: focal center
// scale, soft edge fade, and slight perspective tilt.
func ScrollCarousel() ScrollEffect {
	return ScrollCombine(
		ScrollOpacity(0.45),
		ScrollScale(0.86),
		ScrollRotate(6),
	)
}

// Eval evaluates e at a signed viewport phase in [-1, 1]. Under reduceMotion,
// spatial transforms (scale, offset, rotation) are suppressed while gentle
// opacity transitions remain active.
func (e ScrollEffect) Eval(phase float32, reduceMotion bool) sty.Attr {
	if phase < -1 {
		phase = -1
	} else if phase > 1 {
		phase = 1
	}
	absP := float32(math.Abs(float64(phase)))
	// Smoothstep weight keeps items crisp near the viewport center.
	w := absP * absP * (3 - 2*absP)

	var buf [5]sty.Attr
	attrs := buf[:0]
	if e.hasOpacity {
		a := 1 - (1-e.edgeAlpha)*w
		attrs = append(attrs, sty.Opacity(motion.Clamp01(a)))
	}
	if !reduceMotion {
		if e.hasScale {
			s := 1 - (1-e.edgeScale)*w
			attrs = append(attrs, sty.Scale(max(0.05, s)))
		}
		if e.edgeX != 0 {
			attrs = append(attrs, sty.X(e.edgeX*phase))
		}
		if e.edgeY != 0 {
			attrs = append(attrs, sty.Y(e.edgeY*phase))
		}
		if e.edgeRotate != 0 {
			attrs = append(attrs, sty.Rotate(e.edgeRotate*phase))
		}
	}
	if len(attrs) == 0 {
		return sty.Attr{}
	}
	return sty.Of(attrs...)
}

// ScrollStyle returns a reactive style attribute that updates an item's
// appearance continuously as scroll moves, honoring ReduceMotion automatically.
func ScrollStyle(scroll *ui.ScrollState, itemStart, itemSize, viewportSize float32, axis ScrollAxis, effect ScrollEffect) sty.Attr {
	ctx := ui.Current()
	return sty.Dynamic(func() sty.Attr {
		p := ScrollPhase(scroll, itemStart, itemSize, viewportSize, axis)
		reduce := ctx != nil && ctx.Preferences().ReduceMotion
		return effect.Eval(p, reduce)
	})
}
