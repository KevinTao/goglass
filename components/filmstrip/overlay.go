package filmstrip

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/values"
)

// ItemOverlay decorates visible thumbnails before Badge, dimming and the
// focus rim. draw runs at paint time in the photo's rotated coordinate space,
// clipped to its rounded bounds. Use it for inert, flat marks. Read snapshots
// with Peek and request a repaint with ItemsVersion when data changes.
// No per-item elements, hit targets or accessibility nodes are created.
// A nil callback clears the option.
func ItemOverlay(draw func(p *ui.Painter, photo ui.Rect, index int)) Option {
	return optionFunc(func(c *config) { c.itemOverlay = draw })
}

// ChapterStart marks a chapter's first photo with a short leading rule,
// including index zero if requested. The caller can look up stable IDs in
// its current ordering. Like ItemOverlay, start runs during visible paints.
// No space or index is consumed. Nil disables the marks.
func ChapterStart(start func(index int) bool) Option {
	return optionFunc(func(c *config) { c.chapterStart = start })
}

// ItemsVersion observes a caller-owned revision for in-place changes to
// thumbnails, chapter boundaries or overlays (including same-length reorders).
// Repainting preserves the active index and scroll position. The caller
// remaps active separately to follow a particular photo across a reorder.
func ItemsVersion[V values.IntValue](version V) Option {
	return optionFunc(func(c *config) { c.itemsVersion = values.Int(version) })
}

func drawDecorations(p *ui.Painter, r ui.Rect, radius float32, index int, c config) {
	start := c.chapterStart != nil && c.chapterStart(index)
	if !start && c.itemOverlay == nil {
		return
	}
	p.Clip(r, radius, func() {
		if c.itemOverlay != nil {
			c.itemOverlay(p, r, index)
		}
		if start {
			rule := ui.Rect{X: r.X + 4, Y: r.Y + r.H*.2, W: 2, H: r.H * .38}
			p.Fill(ui.Rect{X: rule.X - 1, Y: rule.Y - 1, W: rule.W + 2, H: rule.H + 2}, sty.RGB(0, 0, 0).Alpha(.6), 2)
			p.Fill(rule, sty.RGB(255, 255, 255), 1)
		}
	})
}
