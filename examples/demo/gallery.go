package main

import (
	_ "embed"
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/button"
	"github.com/kevintao/goglass/card"
	"github.com/kevintao/goglass/input"
	"github.com/kevintao/goglass/theme"
)

// The appearances the gallery offers. Auto follows the desktop.
const (
	appearanceAuto = iota
	appearanceLight
	appearanceDark
)

var appearanceNames = []string{"Auto", "Light", "Dark"}

// The backdrops the gallery offers: what the panes stand on.
const (
	backdropMesh = iota
	backdropGrid
	backdropPhoto
)

var backdropNames = []string{"Mesh", "Grid", "Photo"}

// The faces the gallery offers: the stylesheet's panes, or mygo's glass plugin.
const (
	skinSolid = iota
	skinLiquid
)

var skinNames = []string{"Solid", "Liquid"}

// backdropJPEG is the sample photograph of the Photo backdrop: a lake at dusk,
// drawn by assets/backdrop.py so the repository carries no one else's picture.
// `-photo` shows one of your own instead.
//
//go:embed assets/backdrop.jpg
var backdropJPEG []byte

// demo is the app's state: what the gallery shows and what it counts.
type demo struct {
	appearance int
	backdrop   int
	skin       int
	clicks     int
	email      string
	name       string
	bad        string
	photo      *ui.Bitmap

	light, dark *ui.Theme
}

func newDemo() *demo {
	d := &demo{
		appearance: appearanceAuto,
		backdrop:   backdropPhoto,
		light:      theme.Light().UI(),
		dark:       theme.Dark().UI(),
	}
	if photo, err := ui.DecodeBitmap(backdropJPEG); err == nil {
		d.photo = photo
	}
	return d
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
	mode, photo := app.backdrop, app.photo
	ui.Column(c).Fill().Background(t.Background).
		Draw(func(p *ui.Painter, r ui.Rect) { backdrop(p, r, t, mode, photo) }).
		Clip().Children(func() {
		ui.Column(c).Padding(38, 44, 0, 44).Children(func() { app.header(c, t) })
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).Padding(24, 44, 32, 44).Gap(24).Children(func() {
				app.variants(c, t)
				app.finish(c, t)
				app.sizes(c, t)
				app.icons(c, t)
				app.states(c, t)
				app.panels(c, t)
				app.fields(c, t)
				app.live(c, t)
			})
		})
	})
}

func (app *demo) header(c *ui.Context, t theme.Theme) {
	ui.Row(c).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, "Solid Glass").FontSize(26).FontWeight(600).TextColor(t.Foreground)
			ui.Text(c, "Buttons for mygo's native UI.").FontSize(13).
				TextColor(app.note(t)).SingleLine()
		})
		ui.Spacer(c)
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			app.switcher(c, skinNames, app.skin, func(i int) { app.skin = i })
			app.switcher(c, backdropNames, app.backdrop, func(i int) { app.backdrop = i })
			app.switcher(c, appearanceNames, app.appearance, func(i int) { app.appearance = i })
		})
	})
}

// button builds a gallery button with the face the switcher chose. The
// switchers themselves stay in the stylesheet's look: they are the demo's
// chrome, not what it shows.
func (app *demo) button(c *ui.Context, label string, opts ...button.Option) button.Button {
	if app.skin == skinLiquid {
		opts = append(opts, button.Liquid(true))
	} else {
		// The stylesheet does not shrink a pressed button; the gallery does,
		// a little, to show the option.
		opts = append(opts, button.PressScale(0.97))
	}
	return button.New(c, label, opts...)
}

// card builds a card with the pane the switcher chose.
func (app *demo) card(c *ui.Context, opts ...card.Option) card.Card {
	if app.skin == skinLiquid {
		opts = append(opts, card.Liquid(true))
	}
	return card.New(c, opts...)
}

// field builds a text field with the pane the switcher chose.
func (app *demo) field(c *ui.Context, value *string, opts ...input.Option) input.Input {
	if app.skin == skinLiquid {
		opts = append(opts, input.Liquid(true))
	}
	return input.New(c, value, opts...)
}

// panels shows the card the design system builds panels, dialogs and menus
// from, with a field and a footer on it.
func (app *demo) panels(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Card", "The thicker pane: a rim on top, a hairline inside the edge, and a shadow gathered underneath.", func() {
		ui.Row(c).Gap(16).AlignItems(ui.Start).Children(func() {
			app.card(c,
				card.Title("Deploy"),
				card.Description("Ship the build to everyone on the channel."),
				card.Content(func() {
					ui.Column(c).Gap(8).Children(func() {
						app.field(c, &app.email, input.Placeholder("you@example.com"), input.Name("Email"))
						app.field(c, &app.name, input.Placeholder("Release name"), input.Name("Release name"))
					})
				}),
				card.Footer(func() {
					ui.Spacer(c)
					app.button(c, "Cancel", button.Ghost, button.SM)
					app.button(c, "Deploy", button.Primary, button.SM)
				}),
			).Width(380)
			app.card(c,
				card.Title("Storage"),
				card.Description("12 GB of 50 GB used."),
				card.Small(true),
				card.Content(func() {
					ui.Text(c, "Releases older than ninety days are dropped.").FontSize(14).TextColor(t.MutedText)
				}),
				card.Footer(func() {
					app.button(c, "Manage", button.Secondary, button.SM)
				}),
			).Width(240)
		})
	})
}

// fields shows the field on its own: the pane of clear glass to type on.
func (app *demo) fields(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Field", "A field lights only its hairline while it is typed into; the design system draws no ring round it.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			app.field(c, &app.name, input.Placeholder("Name"), input.Name("Name")).Width(200)
			app.field(c, &app.email, input.Placeholder("you@example.com"), input.Name("Email")).Width(240)
			app.field(c, &app.bad, input.Placeholder("you@example"), input.Name("Invalid"), input.Invalid(true)).Width(200)
			app.field(c, &app.email, input.Name("Disabled"), input.Disabled(true)).Width(160)
		})
	})
}

// switcher builds a row of small buttons choosing one of names.
func (app *demo) switcher(c *ui.Context, names []string, chosen int, set func(int)) {
	ui.Row(c).Gap(2).Children(func() {
		for i, name := range names {
			variant := button.Ghost
			if chosen == i {
				variant = button.Secondary
			}
			if button.New(c, name, variant, button.SM).Clicked() {
				set(i)
			}
		}
	})
}

func (app *demo) variants(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Variants", "Every look is one pane: the finish is at the edge, never across the face.", func() {
		ui.Row(c).Wrap().Gap(8).Children(func() {
			for _, v := range button.Variants {
				app.button(c, title(v.String()), v, button.MD)
			}
		})
	})
}

func (app *demo) finish(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Edge light", "A line of light gathers in the middle of an edge and fades where the corners turn away; Edge scales it.", func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			app.button(c, "Flat", button.Primary, button.MD, button.EdgeEnds(1))
			app.button(c, "100", button.Primary, button.MD)
			app.button(c, "75", button.Primary, button.MD, button.Edge(0.75))
			app.button(c, "40", button.Primary, button.MD, button.Edge(0.4))
			app.button(c, "Glass", button.Glass, button.MD)
			app.button(c, "Outline", button.Outline, button.MD)
		})
	})
}

func (app *demo) sizes(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Sizes", "24, 28, 32 and 36 DIPs tall; the radius follows the size.", func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			for _, s := range button.Sizes {
				app.button(c, upper(s.String()), button.Outline, s)
			}
			ui.Spacer(c)
			for _, s := range button.IconSizes {
				app.button(c, "", s, button.Outline, button.Name("Settings"), button.Leading(iconSettings))
			}
		})
	})
}

func (app *demo) icons(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Icons", "The padding narrows on the side an icon sits on, as the stylesheet does.", func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			app.button(c, "New file", button.Primary, button.MD, button.Leading(iconPlus))
			app.button(c, "Continue", button.Secondary, button.MD, button.Trailing(iconChevron))
			app.button(c, "Move up", button.Outline, button.MD, button.Leading(iconArrowUp))
			app.button(c, "Delete", button.Destructive, button.MD, button.Leading(iconTrash))
			app.button(c, "Add", button.Glass, button.Icon, button.Name("Add"), button.Leading(iconPlus))
			app.button(c, "Settings", button.Ghost, button.IconSM, button.Name("Settings"), button.Leading(iconSettings))
		})
	})
}

func (app *demo) states(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "States", "Disabled halves the opacity, as the design system does; the pointer lights the rest.", func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			app.button(c, "Disabled", button.Primary, button.MD, button.Disabled(true))
			app.button(c, "Disabled", button.Outline, button.MD, button.Disabled(true))
			app.button(c, "Strong glass", button.Glass, button.MD, button.Strong(true))
			app.button(c, "Read the docs", button.Link, button.MD, button.Trailing(iconChevron))
			ui.Spacer(c)
			ui.Text(c, "Tab to see the 3 DIP focus ring").FontSize(12).TextColor(app.note(t))
		})
	})
}

func (app *demo) live(c *ui.Context, t theme.Theme) {
	ui.Box(c).Height(1).FillWidth().Background(t.Border)
	ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
		if app.button(c, fmt.Sprintf("Clicked %d times", app.clicks), button.Primary, button.MD,
			button.Leading(iconPlus)).Clicked() {
			app.clicks++
		}
		if app.button(c, "Reset", button.Ghost, button.MD, button.Disabled(app.clicks == 0)).Clicked() {
			app.clicks = 0
		}
		ui.Spacer(c)
		ui.Text(c, "goglass · MIT").FontSize(12).TextColor(app.note(t))
	})
}

// section builds a titled group of controls.
func section(c *ui.Context, t theme.Theme, noteColor ui.Color, title, note string, body func()) {
	ui.Column(c).Gap(10).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(t.Foreground)
			ui.Text(c, note).FontSize(12).TextColor(noteColor).SingleLine()
		})
		body()
	})
}

// note is the color of the small hints: the theme's muted text, but firmer over
// a photograph, where a pale grey would sink into it.
func (app *demo) note(t theme.Theme) ui.Color {
	if app.backdrop == backdropPhoto {
		return t.MutedText.MixOklab(t.Foreground, 0.45)
	}
	return t.MutedText
}

// backdrop paints what is behind the glass: a mesh of colored light, a grid, or
// a photograph. Over a flat page a glass button reads as a plain tinted
// rectangle: the blur only tells from what it bends, and the tint from what it
// lets through.
func backdrop(p *ui.Painter, r ui.Rect, t theme.Theme, mode int, photo *ui.Bitmap) {
	switch mode {
	case backdropPhoto:
		if photo != nil {
			p.Image(photo, r, ui.Cover)
			// A veil of the page's own color, so text over the picture reads
			// and the panes keep the theme's tone.
			veil := float32(0.55)
			if t.Dark {
				veil = 0.62
			}
			p.Fill(r, t.Background.Alpha(veil), 0)
			return
		}
		fallthrough
	case backdropGrid:
		grid(p, r, t)
		return
	}
	mesh(p, r, t)
}

// mesh paints four sources of light in the design system's own hues: brand
// green, the blue of its links, a violet and a warm one.
func mesh(p *ui.Painter, r ui.Rect, t theme.Theme) {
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
}

// grid paints lines 32 DIPs apart, which the backdrop blur of a pane smears.
func grid(p *ui.Painter, r ui.Rect, t theme.Theme) {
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
