package main

import (
	_ "embed"
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/button"
	"github.com/kevintao/goglass/card"
	"github.com/kevintao/goglass/input"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/tabs"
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

// The faces the gallery offers: the stylesheet's panes, mygo's glass plugin, or
// goglass's own Liquid Glass, drawn with the reference implementation's optics.
const (
	skinSolid = iota
	skinLiquid
	skinLens
)

var skinNames = []string{"Solid", "Liquid", "Lens"}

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
	tab        int

	softwareLens bool // full optics for offline snapshots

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
				app.tabBars(c, t)
				app.states(c, t)
				if app.skin == skinSolid {
					app.pressExample(c, t)
				}
				app.panels(c, t)
				app.fields(c, t)
				app.live(c, t)
			})
		})
	})
}

func (app *demo) header(c *ui.Context, t theme.Theme) {
	header := ui.Row(c).AlignItems(ui.Center)
	width, _ := c.Size()
	compact := width < 740
	if compact {
		header.Column().AlignItems(ui.Start).Gap(8)
	}
	header.Children(func() {
		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, "Solid Glass").FontSize(26).FontWeight(600).TextColor(t.Foreground)
			ui.Text(c, "Glass for mygo's native UI.").FontSize(13).
				TextColor(app.note(t)).SingleLine()
		})
		if !compact {
			ui.Spacer(c)
		}
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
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
	switch app.skin {
	case skinLiquid:
		opts = append(opts, button.Liquid(true))
	case skinLens:
		opts = append(opts, button.LiquidWith(app.lensFace))
	}
	return button.New(c, label, opts...)
}

// card builds a card with the pane the switcher chose.
func (app *demo) card(c *ui.Context, opts ...card.Option) card.Card {
	switch app.skin {
	case skinLiquid:
		opts = append(opts, card.Liquid(true))
	case skinLens:
		opts = append(opts, card.LiquidWith(liquid.Material{
			SoftwareLens: app.softwareLens, Style: liquid.Regular, Refraction: 44, Bezel: 20, Specular: true,
		}))
	}
	return card.New(c, opts...)
}

// field builds a text field with the pane the switcher chose.
func (app *demo) field(c *ui.Context, value *string, opts ...input.Option) input.Input {
	switch app.skin {
	case skinLiquid:
		opts = append(opts, input.Liquid(true))
	case skinLens:
		opts = append(opts, input.LiquidWith(liquid.Material{
			SoftwareLens: app.softwareLens, Style: liquid.Clear, Refraction: 14, Bezel: 10, Specular: true,
		}))
	}
	return input.New(c, value, opts...)
}

// lensFace is the Liquid button's face for the Lens skin: a clear pane whose
// tint follows the variant, with the reference's specular rim and press growth.
func (app *demo) lensFace(t theme.Theme, v button.Variant, hovered bool) ui.Material {
	m := liquid.Material{
		SoftwareLens: app.softwareLens,
		Style:        liquid.Clear,
		Refraction:   30,
		Bezel:        16,
		Specular:     true,
		Interactive:  true,
	}
	switch v {
	case button.Primary:
		m.Tint = t.Primary
	case button.Destructive:
		m.Tint = t.Destructive.Alpha(0.12)
	case button.Secondary:
		m.Refraction = 24
	case button.Glass:
		m.Refraction = 20
	}
	return m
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
	ui.Row(c).Shrink(0).Gap(2).Children(func() {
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
	section(c, t, app.note(t), "Edge light", "Edge sets the strength of the rim. EdgeEnds can taper it toward the corners.", func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			app.button(c, "Tapered", button.Primary, button.MD, button.EdgeEnds(0.45))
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

// The tabs the gallery's bars show: an icon, a label, and one tab that cannot
// be chosen, so the disabled look is beside the others.
var tabLabels = []string{"Overview", "Analytics", "Reports", "Settings"}

var tabItems = []tabs.Item{
	{Label: tabLabels[0], Leading: iconGrid},
	{Label: tabLabels[1], Leading: iconChart},
	{Label: tabLabels[2], Disabled: true},
	{Label: tabLabels[3], Leading: iconSettings},
}

// tabBars shows the three faces of one tab bar side by side, sharing a choice:
// the stylesheet's tray and pane, mygo's glass plugin, and goglass's Liquid
// Glass. Each bar moves its pane to the tab clicked in any of them.
func (app *demo) tabBars(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Tab bar", "A tray and a pane that slides between tabs, on the stylesheet's glass, mygo's and goglass's.", func() {
		ui.Column(c).Gap(10).Children(func() {
			for _, face := range []struct {
				name string
				opts []tabs.Option
			}{
				{"Solid", []tabs.Option{tabs.Solid(true)}},
				{"Liquid", []tabs.Option{tabs.Liquid(true)}},
				{"Lens", []tabs.Option{tabs.LiquidWith(app.tabLensFace)}},
			} {
				app.tabRow(c, t, face.name, face.opts)
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Showing").FontSize(12).TextColor(app.note(t))
				ui.Text(c, tabLabels[app.tab]).FontSize(12).FontWeight(600).TextColor(t.Foreground)
			})
		})
	})
}

func (app *demo) tabRow(c *ui.Context, t theme.Theme, name string, opts []tabs.Option) {
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, name).FontSize(12).Width(48).TextColor(app.note(t))
		opts = append(append([]tabs.Option{}, opts...), tabs.Name(name+" tabs"))
		tabs.New(c, &app.tab, tabItems, opts...)
	})
}

// tabLensFace is the Lens bar's two materials: a frosted bar with a clearer
// pane lying on it, with the full optics an offline snapshot asks for.
func (app *demo) tabLensFace(t theme.Theme) (ui.Material, ui.Material) {
	bar := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Regular,
		Refraction: 30, Bezel: 16, Specular: true,
	}
	pane := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Clear,
		Refraction: 24, Bezel: 14, Specular: true,
	}
	return bar, pane
}

func (app *demo) states(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "States", "Disabled halves the opacity, as the design system does; the pointer lights the rest.", func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			app.button(c, "Disabled", button.Primary, button.MD, button.Disabled(true))
			app.button(c, "Disabled", button.Outline, button.MD, button.Disabled(true))
			app.button(c, "Strong glass", button.Glass, button.MD, button.Strong(true))
			app.button(c, "Read the docs", button.Link, button.MD, button.Trailing(iconChevron))
			ui.Spacer(c)
			ui.Text(c, "Tab to see the focus ring").FontSize(12).TextColor(app.note(t))
		})
	})
}

func (app *demo) pressExample(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Press feedback", "Hold either button to compare the default press growth with a 3% shrink.", func() {
		ui.Row(c).Gap(8).Children(func() {
			app.button(c, "Default press", button.Primary)
			app.button(c, "Press scale 97%", button.Primary, button.PressScale(0.97))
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
