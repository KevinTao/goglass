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
	ui.Column(c).Fill().Background(t.Background).Clip().Children(func() {
		lights(c, t)
		ui.Column(c).Fill().Padding(38, 44, 32, 44).Gap(24).Children(func() {
			app.header(c, t)
			app.variants(c, t)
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

// lights paints the page's three sources of ambient light, as the design
// system's stylesheet does: kept faint enough that the page still reads as one
// even surface. The dark theme has none.
func lights(c *ui.Context, t theme.Theme) {
	if t.Dark {
		return
	}
	glow(c, ui.Oklch(0.68, 0.13, 165).Alpha(0.07), 40, -70, 520, 360)
	glow(c, ui.Oklch(0.75, 0.08, 240).Alpha(0.11), 470, 10, 460, 330)
	glow(c, ui.Oklch(0.68, 0.13, 165).Alpha(0.04), 220, 430, 520, 380)
}

func glow(c *ui.Context, color ui.Color, x, y, w, h float32) {
	ui.Box(c).Absolute().Left(x).Top(y).Size(w, h).PassThrough().
		RadialGradient(ui.RadialGradient{
			Stops: []ui.GradientStop{{Color: color, At: 0}, {Color: ui.Transparent, At: 1}},
			Oklab: true,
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
