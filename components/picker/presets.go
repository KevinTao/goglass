package picker

import (
	"fmt"
	"slices"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

// Rating builds a cumulative star picker. It writes 1..count back to value,
// or 0 on clear. A nonpositive count defaults to five stars.
func Rating(value *ui.Signal[int], count int, opts ...Option) Picker {
	if count <= 0 {
		count = 5
	}
	labels := make([]string, count)
	for i := range labels {
		labels[i] = fmt.Sprintf("%d of %d", i+1, count)
	}
	cfg := config{name: "Rating", content: star, cumulative: true, format: func(v int) string { return fmt.Sprintf("%d / %d", v, count) }}
	return build(value, labels, 1, cfg, opts)
}

var (
	filledStar = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="currentColor" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"><path d="M12 1.6 15.3 8.3 22.7 9.4 17.35 14.6 18.6 22 12 18.5 5.4 22 6.65 14.6 1.3 9.4 8.7 8.3Z"/></svg>`))
	emptyStar  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"><path d="M12 1.6 15.3 8.3 22.7 9.4 17.35 14.6 18.6 22 12 18.5 5.4 22 6.65 14.6 1.3 9.4 8.7 8.3Z"/></svg>`))
	gold       = sty.LightDark(sty.Hex("#D8840D"), sty.Hex("#FFCF67"))
)

func star(item Item) {
	el := ui.Box().Style(sty.Width(item.Size), sty.Height(item.Size))
	ui.Effect(func() { item.Highlight(); item.Glass(); el.Repaint() })
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		ink := theme.FromUI(p.Theme()).Foreground
		w := item.Highlight()
		if item.Glass() && !p.Preferences().HighContrast {
			p.Icon(filledStar, r, ink.Alpha(.22).Mix(p.Theme().Resolve(gold), w))
			return
		}
		if w < 1 {
			p.Icon(emptyStar, r, ink.Alpha(.78*(1-w)))
		}
		if w > 0 {
			p.Icon(filledStar, r, ink.Alpha(w))
		}
	})
}

// Color pairs an accessible name with a swatch. Color can be theme-aware.
type Color struct {
	Label string
	Color sty.Color
}

// DefaultColors returns a fresh, editable five-color palette.
func DefaultColors() []Color {
	return []Color{
		{"Gray", sty.LightDark(sty.Hex("#858CA5"), sty.Hex("#9EA3BC"))},
		{"Pink", sty.LightDark(sty.Hex("#E8627A"), sty.Hex("#F4899B"))},
		{"Amber", sty.LightDark(sty.Hex("#E39E42"), sty.Hex("#EDB975"))},
		{"Green", sty.LightDark(sty.Hex("#44AE82"), sty.Hex("#8CCFA8"))},
		{"Blue", sty.LightDark(sty.Hex("#4C8FED"), sty.Hex("#82B3FF"))},
	}
}

// ColorTag writes a zero-based palette index back to selected, or -1 on
// clear. A nil palette uses DefaultColors. An empty slice shows no items.
// Columns opts into grid navigation. Labeled "none" entries are ordinary
// indices including zero. A filtered palette never rewrites selected.
func ColorTag(selected *ui.Signal[int], palette []Color, opts ...Option) Picker {
	if palette == nil {
		palette = DefaultColors()
	} else {
		palette = slices.Clone(palette)
	}
	labels := make([]string, len(palette))
	for i, c := range palette {
		labels[i] = c.Label
	}
	cfg := config{name: "Color tag"}
	cfg.colors = func() []Color { return palette }
	return build(selected, labels, 0, cfg, opts)
}

func swatch(item Item, color sty.Color) {
	el := ui.Box().Style(sty.Width(item.Size), sty.Height(item.Size))
	ui.Effect(func() { item.Glass(); item.Highlight(); item.Lift(); el.Repaint() })
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		c := p.Theme().Resolve(color)
		center := r.Center()
		x, y := center.X, center.Y
		d := r.W
		w := item.Highlight()
		if !item.Glass() {
			d *= .82
			p.Fill(centered(x, y, d, d), c, d/2)
			if w > 0 {
				diam := r.W * 1.18
				p.Border(centered(x, y, diam, diam), theme.FromUI(p.Theme()).Foreground.Alpha(w*(1-item.Lift())), 1.5, diam/2)
			}
			return
		}
		p.Fill(r, c, d/3)
		if w > 0 {
			ink := sty.Hex("#14253A")
			if 299*int(c.R)+587*int(c.G)+114*int(c.B) < 140000 {
				ink = sty.RGB(255, 255, 255)
			}
			var path ui.Path
			path.MoveTo(x-.23*d, y).LineTo(x-.07*d, y+.17*d).LineTo(x+.24*d, y-.17*d)
			if !p.Preferences().ReduceMotion {
				path.Trim(0, w)
			}
			p.StrokePath(&path, d*.105, ink.Alpha(w))
		}
	})
}
