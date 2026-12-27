package face

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/light"
	"github.com/kevintao/goglass/theme"
)

// Keep explicit heavyweight outlines, snap standard hairlines to one pixel.
func hairline(p *ui.Painter, w float32) float32 {
	if w > 0 && w <= .5 {
		return 1 / p.Scale()
	}
	return w
}

// SolidRimEnabled also lets interactive panes skip pointer-driven repaints.
func SolidRimEnabled(t theme.Theme, prefs ui.Preferences) bool {
	return t.Blur > 0 && t.Hairline > 0 && t.Rim.A > 0 && !prefs.HighContrast && !prefs.ReduceTransparency
}

// A second white contour makes a grey band on dark glass. Keep tinted
// edges, focus indicators and opaque outlines in their original colors.
func contactEdge(t theme.Theme, edge sty.Color) sty.Color {
	if t.Dark && edge.R == 255 && edge.G == 255 && edge.B == 255 && edge.A <= t.Edge.A && edge.A != 0 && edge != t.FocusLine && edge != t.Ring {
		seam := t.Shade
		seam.A = edge.A
		return seam
	}
	return edge
}

// PanelEdge paints an elevated pane or navigation tray. A caller supplying
// its own light can keep just the hairlines by setting reflect to false.
func PanelEdge(p *ui.Painter, r ui.Rect, radii [4]float32, t theme.Theme, reflect bool, pointer light.PointerState) {
	paneEdge(p, r, radii, t, reflect, pointer, t.Edge, Line{Spread: t.Hairline, C: t.Inner}, 1)
}

// TrayEdge keeps scrolling navigation responsive on software renderers:
// use a vector reflection instead of interpreting a full-panel
// backdrop shader on each frame of a moving selection.
func TrayEdge(p *ui.Painter, r ui.Rect, radii [4]float32, t theme.Theme) {
	if p.Accelerated() || !SolidRimEnabled(t, p.Preferences()) {
		PanelEdge(p, r, radii, t, true, light.PointerState{})
		return
	}
	ControlRadii(p, r, radii, 0, sty.Transparent, sty.Transparent, []Line{
		{Y: t.Hairline, C: t.Rim},
	}, t)
	RingRadii(p, r, radii, hairline(p, t.Hairline), contactEdge(t, t.Edge))
}

// FrameEdge keeps both contours inside the clip of a scrolling frame.
func FrameEdge(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme) {
	if !p.Accelerated() || !SolidRimEnabled(t, p.Preferences()) {
		Control(p, r, radius, t.Hairline, sty.Transparent, t.Border, []Line{{Y: t.Hairline, C: t.Rim}}, t)
		return
	}
	box, radii := insetBox(r, corner.Uniform(radius), hairline(p, t.Hairline))
	paneEdge(p, box, radii, t, true, light.PointerState{}, t.Border, Line{}, 1)
}

// PopoverEdge draws the shared Solid overlay finish. Toasts can tint the edge.
func PopoverEdge(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme, edge sty.Color) {
	PopoverEdgeAlpha(p, r, radius, t, edge, 1)
}

// PopoverEdgeAlpha fades the entire finish as a popup leaves its anchor.
func PopoverEdgeAlpha(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme, edge sty.Color, alpha float32) {
	paneEdge(p, r, corner.Uniform(radius), t, true, light.PointerState{}, edge, Line{Y: -t.Hairline, C: t.PopoverUnder}, alpha)
}

func paneEdge(p *ui.Painter, r ui.Rect, radii [4]float32, t theme.Theme, reflect bool, pointer light.PointerState, edge sty.Color, inner Line, alpha float32) {
	if alpha <= 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	prefs := p.Preferences()
	if reflect && SolidRimEnabled(t, prefs) {
		strength := float32(.91)
		if t.Dark {
			strength = .27
		}
		if prefs.ReduceMotion {
			pointer.Strength = 0
		}
		light.DrawRectRadii(p, r, radii, light.Spec{
			Mode: light.Specular, Angle: -90, Width: 1 / p.Scale(), SharpRim: true, Intensity: strength * alpha,
			Dark: t.Dark, AdaptiveRim: true, Pointer: pointer,
		})
		edge = contactEdge(t, edge)
	} else if !t.FlatSurface {
		inner.C = inner.C.Alpha(alpha)
		DrawRadii(p, r, radii, 0, sty.Color{}, sty.Color{}, []Line{
			{Y: t.Hairline, C: t.Rim.Alpha(alpha)}, inner,
		}, 1)
	}
	RingRadii(p, r, radii, hairline(p, t.Hairline), edge.Alpha(alpha))
}
