package feedback

import sty "github.com/egoist/mygo/style"

// Axis returns the absolute scale target for one axis given hover and press
// targets, dwell readiness, and pressed state.
func (r Result) Axis(hover, press float32, ready, down bool) float32 {
	if down {
		return 1 + (press-1)*r.Gain
	}
	if ready && r.Hover == Strong && !r.Static {
		return hover
	}
	return 1
}

// OutlineScale caps a button's hover growth so expansion never exceeds 3 DIP
// total (1.5 DIP per side) or twice the available clearance.
func OutlineScale(size, growth, clearance float32) float32 {
	if size <= 0 || clearance <= 0 {
		return 1
	}
	extra := min(size*max(float32(0), growth), float32(3), 2*clearance)
	return 1 + extra/size
}

// FieldInk computes the Solid border color for editable fields while preserving
// error and focus priority over hover tinting.
func FieldInk(edge, focus, invalid sty.Color, bad, focused, editable bool, h float32) sty.Color {
	switch {
	case bad:
		return invalid
	case focused:
		return focus
	case !editable:
		return edge
	default:
		return edge.MixOklab(focus, 0.35*min(float32(1), max(float32(0), h)))
	}
}
