package lifted

import (
	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/theme"
)

// PaintHighlight draws the built-in underlay only. The raised lens keeps
// its own material and weight when the resting mode changes.
func PaintHighlight(p *ui.Painter, box ui.Rect, radii [4]float32, mode theme.HighlightMode, pane ui.Material, tint sty.Color, weight float32) {
	prefs := p.Preferences()
	if mode != theme.HighlightGlass || prefs.ReduceTransparency || prefs.HighContrast {
		face.FlatSelection(p, box, radii, tint, weight)
		return
	}
	if pane == nil {
		// Solid trays have no glass seed of their own.
		pane = face.Liquid{Style: glass.Regular, Tint: tint.Alpha(.24)}
	}
	PaintBase(p, pane, box, radii, weight)
}
