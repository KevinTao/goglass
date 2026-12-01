// Package separator draws Solid Glass's glass hairline divider — horizontal or
// vertical, with an optional centered label — for mygo's native UI.
//
//	separator.New(c)
//	separator.New(c, separator.Label("OR"))
//	separator.New(c, separator.Vertical(true), separator.Length(24))
package separator

import (
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

// Option configures a separator before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Vertical draws a vertical hairline instead of a horizontal one.
func Vertical(vertical bool) Option {
	return optionFunc(func(cfg *config) { cfg.vertical = vertical })
}

// Label places a centered muted label between two horizontal glass hairlines.
func Label(text string) Option {
	return optionFunc(func(cfg *config) { cfg.label = text })
}

// Length sets an explicit height (for Vertical) or width (for horizontal) in
// DIPs. Zero fills the available axis.
func Length(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.length = dips })
}

// Inset adds symmetric margin at both ends of the separator in DIPs.
func Inset(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.inset = dips })
}

type config struct {
	vertical bool
	label    string
	length   float32
	inset    float32
}

// Separator is a built separator element.
type Separator struct{ ui.Element }

// New builds a glass hairline separator.
func New(c *ui.Context, opts ...Option) Separator {
	cfg := config{}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	if cfg.vertical {
		el := ui.Box(c).Width(2 * t.Hairline).Shrink(0)
		if cfg.length > 0 {
			el.Height(cfg.length)
		} else {
			el.FillHeight()
		}
		if cfg.inset > 0 {
			el.Margin(cfg.inset, 0)
		}
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			w := max(t.Hairline, 1/p.Scale())
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, t.Border, 0)
			p.Fill(ui.Rect{X: r.X + w, Y: r.Y, W: w, H: r.H}, t.Rim.Alpha(0.5), 0)
		})
		return Separator{Element: el}
	}

	if cfg.label != "" {
		row := ui.Row(c).AlignItems(ui.Center).Gap(10)
		if cfg.length > 0 {
			row.Width(cfg.length)
		} else {
			row.FillWidth()
		}
		if cfg.inset > 0 {
			row.Padding(0, cfg.inset)
		}
		row.Children(func() {
			drawLine(c, t).Grow(1)
			ui.Text(c, cfg.label).FontSize(11.5).FontWeight(500).TextColor(t.MutedText).SingleLine()
			drawLine(c, t).Grow(1)
		})
		return Separator{Element: row}
	}

	el := drawLine(c, t)
	if cfg.length > 0 {
		el.Width(cfg.length)
	} else {
		el.FillWidth()
	}
	if cfg.inset > 0 {
		el.Margin(0, cfg.inset)
	}
	return Separator{Element: el}
}

func drawLine(c *ui.Context, t theme.Theme) ui.Element {
	el := ui.Box(c).Height(2 * t.Hairline).Shrink(0)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		h := max(t.Hairline, 1/p.Scale())
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: h}, t.Border, 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + h, W: r.W, H: h}, t.Rim.Alpha(0.5), 0)
	})
	return el
}
