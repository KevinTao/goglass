package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/button"
	"github.com/kevintao/goglass/theme"
)

// Appearances the gallery offers. Auto follows the desktop.
const (
	appearanceAuto = iota
	appearanceLight
	appearanceDark
)

// demo is the app's state: what the gallery shows and what it counts.
type demo struct {
	appearance int
	clicks     int

	light, dark *ui.Theme
}

func newDemo() *demo {
	return &demo{
		appearance: appearanceAuto,
		light:      theme.Light().UI(),
		dark:       theme.Dark().UI(),
	}
}

// view builds the window: the page, and the gallery on it.
//
// The gallery always builds with goglass's theme, so mygo's own widgets and the
// focus ring match the design system; Auto follows the desktop's appearance.
func (app *demo) view(c *ui.Context) {
	var t *ui.Theme
	switch app.appearance {
	case appearanceLight:
		t = app.light
	case appearanceDark:
		t = app.dark
	default:
		t = app.light
		if c.Theme().Dark {
			t = app.dark
		}
	}
	ui.Themed(c, t).Fill().Children(func() { app.gallery(c) })
}

func (app *demo) gallery(c *ui.Context) {
	t := theme.Resolve(c)
	ui.Column(c).Fill().Background(t.Background).
		Draw(func(p *ui.Painter, r ui.Rect) { backdrop(p, r, t) }).
		Clip().Children(func() {
		ui.Column(c).Fill().Padding(38, 44, 32, 44).Gap(24).Children(func() {
			app.header(c, t)
			app.variants(c, t)
			app.finish(c, t)
			app.sizes(c, t)
			app.icons(c, t)
			app.states(c, t)
			app.live(c, t)
		})
	})
}

func (app *demo) header(c *ui.Context, t theme.Theme) {
	ui.Row(c).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, "Solid Glass").FontSize(26).FontWeight(600).TextColor(t.Foreground)
			ui.Text(c, "Buttons for mygo's native UI — one material, seven looks.").
				FontSize(13).TextColor(t.MutedText)
		})
		ui.Spacer(c)
		ui.Row(c).Gap(2).Children(func() {
			for i, name := range []string{"Auto", "Light", "Dark"} {
				v := button.Ghost
				if app.appearance == i {
					v = button.Secondary
				}
				if button.New(c, name, v, button.SM).Clicked() {
					app.appearance = i
				}
			}
		})
	})
}

func (app *demo) variants(c *ui.Context, t theme.Theme) {
	section(c, t, "Variants", "Every look is one pane: the finish is at the edge, never across the face.", func() {
		ui.Row(c).Wrap().Gap(8).Children(func() {
			for _, v := range button.Variants {
				button.New(c, title(v.String()), v, button.MD)
			}
		})
	})
}

func (app *demo) finish(c *ui.Context, t theme.Theme) {
	section(c, t, "Edge light", "The stylesheet's line of light and shade, then the same at 75% and at 40%: one option scales them.", func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			button.New(c, "Edge 100", button.Primary, button.MD)
			button.New(c, "Edge 75", button.Primary, button.MD, button.Edge(0.75))
			button.New(c, "Edge 40", button.Primary, button.MD, button.Edge(0.4))
			button.New(c, "100", button.Outline, button.MD)
			button.New(c, "75", button.Outline, button.MD, button.Edge(0.75))
			button.New(c, "40", button.Outline, button.MD, button.Edge(0.4))
		})
	})
}

func (app *demo) sizes(c *ui.Context, t theme.Theme) {
	section(c, t, "Sizes", "24, 28, 32 and 36 DIPs tall; the radius follows the size.", func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			for _, s := range button.Sizes {
				button.New(c, upper(s.String()), button.Outline, s)
			}
			ui.Spacer(c)
			for _, s := range button.IconSizes {
				button.New(c, "", s, button.Outline, button.Name("Settings"), button.Leading(iconSettings))
			}
		})
	})
}

func (app *demo) icons(c *ui.Context, t theme.Theme) {
	section(c, t, "Icons", "The padding narrows on the side an icon sits on, as the stylesheet does.", func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			button.New(c, "New file", button.Primary, button.MD, button.Leading(iconPlus))
			button.New(c, "Continue", button.Secondary, button.MD, button.Trailing(iconChevron))
			button.New(c, "Move up", button.Outline, button.MD, button.Leading(iconArrowUp))
			button.New(c, "Delete", button.Destructive, button.MD, button.Leading(iconTrash))
			button.New(c, "Add", button.Glass, button.Icon, button.Name("Add"), button.Leading(iconPlus))
			button.New(c, "Settings", button.Ghost, button.IconSM, button.Name("Settings"), button.Leading(iconSettings))
		})
	})
}

func (app *demo) states(c *ui.Context, t theme.Theme) {
	section(c, t, "States", "Disabled halves the opacity, as the design system does; the pointer lights the rest.", func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			button.New(c, "Disabled", button.Primary, button.MD, button.Disabled(true))
			button.New(c, "Disabled", button.Outline, button.MD, button.Disabled(true))
			button.New(c, "Strong glass", button.Glass, button.MD, button.Strong(true))
			button.New(c, "Read the docs", button.Link, button.MD, button.Trailing(iconChevron))
			ui.Spacer(c)
			ui.Text(c, "Tab to see the 3 DIP focus ring").FontSize(12).TextColor(t.MutedText)
		})
	})
}

func (app *demo) live(c *ui.Context, t theme.Theme) {
	ui.Box(c).Height(1).FillWidth().Background(t.Border)
	ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
		if button.New(c, fmt.Sprintf("Clicked %d times", app.clicks), button.Primary, button.MD,
			button.Leading(iconPlus)).Clicked() {
			app.clicks++
		}
		if button.New(c, "Reset", button.Ghost, button.MD, button.Disabled(app.clicks == 0)).Clicked() {
			app.clicks = 0
		}
		ui.Spacer(c)
		ui.Text(c, "goglass · MIT").FontSize(12).TextColor(t.MutedText)
	})
}

// section builds a titled group of controls.
func section(c *ui.Context, t theme.Theme, title, note string, body func()) {
	ui.Column(c).Gap(10).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(t.Foreground)
			ui.Text(c, note).FontSize(12).TextColor(t.MutedText).SingleLine()
		})
		body()
	})
}

// backdrop paints what is behind the glass: a mesh of colored light and a
// grid, so that a pane has something to show through it. Over a flat page a
// glass button reads as a plain tinted rectangle; the blur only tells from
// what it bends.
func backdrop(p *ui.Painter, r ui.Rect, t theme.Theme) {
	// Four sources of light, in the design system's own hues: brand green,
	// the blue of its links, a violet and a warm one. Faint enough that the
	// page still reads as one surface.
	lit := func(c ui.Color, x, y, radius float32) {
		box := ui.Rect{X: r.X + x - radius, Y: r.Y + y - radius, W: 2 * radius, H: 2 * radius}
		p.FillRadialGradient(box, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: radius,
			Oklab:  true,
			Stops:  []ui.GradientStop{{Color: c, At: 0}, {Color: ui.Transparent, At: 1}},
		}, 0)
	}
	light := float32(1)
	if t.Dark {
		light = 1.5 // the same pigments over a dark page need more of them
	}
	lit(ui.Oklch(0.68, 0.13, 165).Alpha(0.24*light), r.W*0.16, r.H*0.02, r.W*0.52)
	lit(ui.Oklch(0.62, 0.14, 252).Alpha(0.21*light), r.W*0.88, r.H*0.10, r.W*0.46)
	lit(ui.Oklch(0.66, 0.11, 305).Alpha(0.16*light), r.W*0.52, r.H*0.98, r.W*0.50)
	lit(ui.Oklch(0.75, 0.10, 70).Alpha(0.14*light), r.W*0.30, r.H*0.55, r.W*0.34)

	// A grid, 32 DIPs apart, that the backdrop blur smears under a pane.
	step := float32(32)
	line := t.Foreground.Alpha(0.075)
	if t.Dark {
		line = t.Foreground.Alpha(0.09)
	}
	start := func(v float32) float32 { return v - float32(int(v/step))*step }
	p.Clip(r, 0, func() {
		for x := start(r.X); x < r.W; x += step {
			p.Line(r.X+x, r.Y, r.X+x, r.Y+r.H, 1, line)
		}
		for y := start(r.Y); y < r.H; y += step {
			p.Line(r.X, r.Y+y, r.X+r.W, r.Y+y, 1, line)
		}
	})
}

// title upper-cases the first letter of a variant's name.
func title(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]-'a'+'A') + s[1:]
}

func upper(s string) string {
	out := []byte(s)
	for i := range out {
		if out[i] >= 'a' && out[i] <= 'z' {
			out[i] = out[i] - 'a' + 'A'
		}
	}
	return string(out)
}
