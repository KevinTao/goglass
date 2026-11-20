# goglass

**Solid Glass, for mygo's native UI.** A component library that brings the
look of [solid-glass](https://deeplethe.github.io/solid-glass) — a design
system for AI applications, material and tactile — to desktop apps written in
Go with [mygo](https://github.com/egoist/mygo): no HTML, no JavaScript, no
webview. MyGo draws the interface itself, and `goglass` draws it in glass.

So far: `button`, `card` and `input`, each with a face of the stylesheet's panes
and a face of mygo's glass plugin.

One pane, one material: a translucent fill, a backdrop blur, a line of light
along the top edge, a hairline all round and a shadow gathered underneath. The
finish is at the edge; the face stays flat.

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/button"
)

func (app *App) view(c *ui.Context) {
	if button.New(c, "Save", button.Primary, button.MD).Clicked() {
		app.save()
	}
}
```

| Daylight | Dark |
| --- | --- |
| ![Light](docs/light.jpg) | ![Dark](docs/dark.jpg) |

## The button, synced

Every look and every size of solid-glass's `Button` is here, including the
states the stylesheet draws with `:hover`, `:active`, `:focus-visible` and
`:disabled`, and the backdrop blur the CSS gives each pane.

| Variant | What it is | Glass |
| --- | --- | --- |
| `Primary` | the solid pane of ink, lit top, shaded bottom, standing on a shadow | blur + 88% ink |
| `Outline` | clear glass in the theme's border, fill stopping short of it | blur + 55% white |
| `Secondary` | outline in a fainter hairline | blur + 55% white |
| `Ghost` | no face until the pointer is over it, then a quiet tint | — |
| `Destructive` | glass tinted the colour of failure | 10% tint |
| `Glass` | the bare control pane: no border, the hairline a shadow | blur + 55% white |
| `Link` | text in the ink, underlined under the pointer | — |

Sizes are `XS` (24), `SM` (28), `MD` (32, the default) and `LG` (36) DIPs tall,
with `Icon`, `IconXS`, `IconSM` and `IconLG` square ones. The type is 12, 12.8
or 14 DIPs, medium; the radius is the control radius, 11.2, or 8.4 for the
small sizes.

## The card and the field

`card.New` builds the thicker pane the design system makes panels, dialogs and
menus from, with its sections in the order they are written:

```go
card.New(c,
	card.Title("Deploy"),
	card.Description("Ship the build to everyone on the channel."),
	card.Content(func() {
		input.New(c, &app.email, input.Placeholder("you@example.com"), input.Name("Email"))
	}),
	card.Footer(func() {
		button.New(c, "Deploy", button.Primary, button.SM)
	}),
)
```

`card.Liquid(true)` draws the same card on the glass plugin's pane, and
`card.Small(true)` tightens its spacing and its title. A card with no sections
is a bare pane: `card.New(c).Content(…).Width(320)`.

`input.New` builds the pane of clear glass to type on. Behaviour — the caret,
selection, undo, input methods and the clipboard — comes from
`ui.TextInputBase`, so a field behaves as mygo's own does:

```go
email := ""
field := input.New(c, &email, input.Placeholder("you@example.com"), input.Name("Email"))
if field.Submitted() { app.signIn() }
```

The design system lights only a field's hairline while it is being typed into,
with no ring; `input.Invalid(true)` draws it in the color of failure with the
quiet ring of an invalid field, `input.Disabled`, `input.ReadOnly`,
`input.Password` and `input.Liquid` do what they say.

![Card and field on the stylesheet's panes, and on the glass plugin's](docs/panes.jpg)

## Use

Needs Go 1.27.3 or later and mygo v0.10.0, whose native UI and glass plugin it
builds on.

```sh
go get github.com/kevintao/goglass
```

The module path is a placeholder: rename it to your repository's before you
tag a release.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/button"
	"github.com/kevintao/goglass/theme"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "goglass",
			Width:   360,
			Height:  200,
			Content: ui.View(func(c *ui.Context) {
				t := theme.Resolve(c)
				ui.Column(c).Fill().Background(t.Background).Center().Gap(12).Children(func() {
					ui.Text(c, "Hello, glass").FontSize(20).FontWeight(600)
					if button.New(c, "Continue", button.Primary, button.MD).Clicked() {
						log.Println("continue")
					}
				})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

A window keeps the desktop's appearance. To have mygo's own widgets and the
focus ring follow the same material, build the window's content in
`theme.UI()`:

```go
ui.Themed(c, theme.Resolve(c).UI()).Fill().Children(func() { /* the view */ })
```

## Options

`button.New(c, label, opts...)` builds the button once, so the look and the
content are applied in one pass. A `Variant` and a `Size` are options
themselves.

| Option | Effect |
| --- | --- |
| `button.Primary`, `Outline`, `Secondary`, `Ghost`, `Destructive`, `Glass`, `Link` | the look |
| `button.XS`, `SM`, `MD`, `LG`, `Icon`, `IconXS`, `IconSM`, `IconLG` | the size |
| `button.Leading(icon)`, `button.Trailing(icon)` | an icon before or after the label, narrowing that side's padding |
| `button.Name(name)` | the accessible name of an icon button |
| `button.Tooltip(text)` | the tip while the pointer rests on it |
| `button.Disabled(bool)` | no clicks, no focus, half opacity |
| `button.Strong(bool)` | lights a `Glass` button a step brighter |
| `button.Content(func())` | children of your own in place of the label |
| `button.OnClick(func())` | run the action after the view finishes building |
| `button.IconSize(dips)` | override the icons' size |
| `button.Edge(strength)` | scale the lines of light and shade along the edges: 1 is the stylesheet's, 0 a flat face |
| `button.EdgeEnds(brightness)` | how much of a line's light its ends keep, from 0 to 1; 1 is the stylesheet's flat line |
| `button.PressScale(scale)` | shrink the button to this factor while pressed, easing with it; 1 is the stylesheet's size |
| `button.Liquid(bool)` | draw the face with mygo's glass plugin (Liquid Glass) instead of the stylesheet's pane |

The result is a `ui.Element`: `Clicked`, `Hovered`, `Focused`, `Padding`,
`Grow`, `Key` and the rest of mygo's API still apply to it. Behaviour — the
pointer, Enter and Space, the focus, the role and the name — comes from
`ui.ButtonBase`, so it matches mygo's own button.

## How the glass is composed

A browser draws a glass control with `backdrop-filter: blur(14px)` under a
translucent `background-color`, and the line of light, the hairline and the
shadow with `box-shadow`. A mygo element fills its box with *either* a
background *or* a material, so a control is:

- a wrapper box painted with `glass.Blur{Radius: 14}`, the backdrop blur;
- the control on it, whose `Draw` paints what the stylesheet paints with
  `background-color`, `box-shadow` and `border`, in that order: the fill (stopping
  at the padding box, as `background-clip: padding-box` has it), the lines of
  light and shade inside it, then the border over both, and its outer shadow;
- the content inside the control.

All of it is in the flow, so a child never paints over the text its parent
holds. (Absolutely positioned layers do paint above the content: a blur layer
placed with `Absolute` would sample and blur the control's own label.)

`internal/face` paints that second part for the controls that need the
stylesheet's order — the button and the field; a card has no border, so its
lines are plain inner shadows on the element.

Set `theme.Theme.ControlBlur = 0` to draw no backdrop blur: a pane then shows
only its fill, which is cheaper and still reads as glass on a quiet page.

## Liquid Glass

The same button can be drawn on mygo's [`glass`](https://github.com/egoist/mygo/blob/main/docs/plugins/glass.md)
plugin instead of the stylesheet's pane — Liquid Glass, as macOS 26 draws it:
what is behind the button shows through, frosted and bent near its edges as
through the rim of a lens, lit along its hairline rim. Sizes, type, icons,
states, focus and accessibility are unchanged; only the face is the plugin's.

```go
button.New(c, "Save", button.Primary, button.MD, button.Liquid(true))
```

Each variant maps to a setting of the plugin's material:

| Variant | Liquid Glass |
| --- | --- |
| `Primary` | `glass.Glass{Tint: Primary}`, the ink tinting the glass |
| `Outline` | `glass.Glass{}`, the regular frost |
| `Secondary` | `glass.Glass{Clarity: 0.5}`, a clearer pane |
| `Destructive` | `glass.Glass{Tint: Destructive 12%}`, red text on it as in the stylesheet |
| `Glass` | `glass.Glass{Style: glass.Clear}`, barely frosted |
| `Ghost`, `Link` | no pane, as in the stylesheet |

Every pane is `Interactive`, so it grows by about a DIP while pressed, as
AppKit's does. `Edge` and `EdgeEnds` do nothing here: the rim and the hairline
are the plugin's.

![The stylesheet's panes and the glass plugin's, side by side](docs/skins.jpg)

## Where it differs, and why

- **The type is the desktop's.** solid-glass sets Geist; a mygo app draws in the
  system's UI font unless a theme names another, and Geist is not bundled. Where
  it is installed, name it: `u := theme.Light().UI(); u.Font = "Geist"`.
- **The pointer is a hand.** Tailwind v4 gives buttons the arrow cursor; mygo's
  buttons take the pointer, as desktop apps do. `Element.Cursor(ui.CursorDefault)`
  changes it on one button.
- **Corners are continuous on macOS.** mygo rounds corners as macOS does, a
  step closer to a squircle than the web's circular arcs; at these radii the two
  are a hair apart, and the line of light follows either.
- **The line of light tapers toward the ends.** The stylesheet draws a flat 1px
  line across the whole top edge (`inset 0 1px 0`). Here the light gathers in
  the middle and fades to 45% of it where the rounded corners turn away, with
  the falloff kept to the middle 70% of the edge so the light gathers there
  rather than ramping from corner to corner — `button.EdgeEnds(1)` restores the
  flat line, and `EdgeEnds(0)` fades it out entirely at the ends. `button.Edge(0.75)` then scales all of it, with the
  gallery showing flat, 100%, 75% and 40%. At `Edge(1)` and `EdgeEnds(1)` the
  edge is the stylesheet's own values, checked against Chromium: the top of a
  primary button is 87 at its border and 120 along its line of light, over a
  fill of 47, in both renderings.
![The line of light: flat, then at 100%, 75% and 40%, then a glass and an outline button](docs/edge.png)

- **Everything eases.** The stylesheet's `transition-all` 150 ms is kept: the
  fill, the border and the text ease between states, and pressing settles the
  button a DIP onto the page while the shadow under it gathers and the shade it
  stands on fades. The focus ring and a disabled button ease too: the button
  draws mygo's ring itself, so it fades in and out over the transition, and it
  fades its own opacity where mygo would dim it at once. A button can also
  settle by a few percent as it is pressed — `button.PressScale(0.97)`, which
  the gallery uses; the stylesheet only moves it a DIP.
- **The backdrop blur reaches past the edge.** CSS clips a backdrop filter to
  the element's border box, so a pane's blur never sees what lies beside it.
  The glass plugin's blur samples the backdrop around the box as a lens would,
  so a pane next to something dark picks up a little of it along its edge. It is
  a few units, and it is why a pane over a patterned page reads as glass rather
  than as a tinted rectangle.

The edge itself is not an approximation: its border, the line of light along the
top and the fill were checked pixel by pixel against the stylesheet rendered in
Chromium, in both appearances, and match within 1–2 units of 255.

## Tokens

`theme.Light()` and `theme.Dark()` hold solid-glass's CSS custom properties as
mygo colours, converted with `ui.Oklch` exactly as written in the stylesheet,
alpha included. `theme.Resolve(c)` picks one from `c.Theme().Dark`.

| CSS | Go |
| --- | --- |
| `--background`, `--foreground` | `Background`, `Foreground` |
| `--panel`, `--card`, `--popover` | `Panel`, `Card`, `Popover` |
| `--primary`, `--primary-foreground` | `Primary`, `PrimaryText` |
| `--glass-rim`, `--glass-inner`, `--glass-edge` | `Rim`, `Inner`, `Edge` |
| `--glass-shade`, `--glass-contact` | `Shade`, `Contact` |
| `--glass-control`, `--glass-control-rim` | `Control`, `ControlRim` |
| `--primary-solid`, `--primary-rim`, `--primary-under` | `PrimarySolid`, `PrimaryRim`, `PrimaryUnder` |
| `--radius`, `--radius-control` | `Radius`, `ControlRadius` |
| `--glass-blur`, `--glass-blur-control` | `Blur`, `ControlBlur` |

`theme.Solid(c, pct)` is CSS's `color-mix(in oklch, c pct%, transparent)` and
`theme.Mix(a, b, pctA)` its `color-mix(in oklab, a, b)`, alpha included.

## Demo

```sh
go run ./examples/demo                       # the window
go run ./examples/demo -skin liquid          # the glass plugin's faces
go run ./examples/demo -backdrop grid        # start on a backdrop
go run ./examples/demo -photo garden.jpg     # your picture in Photo
go run ./examples/demo -shot docs            # PNGs of every state, no window
```

`-shot` draws the gallery in `ui.NewTester` — no window, no display — and
writes `light.jpg`, `dark.jpg`, `hover.jpg`, `pressed.jpg`, `focus.jpg`,
`components.jpg` (scrolled to the card and the field) and the same in Liquid
into `docs/`. That is also how the pictures at the top of this file are made.

The gallery scrolls: its header stays, and the sections below it — buttons, the
card, the field — run past the bottom of the window.

The gallery has three switchers in its header: the face (**Solid** for the
stylesheet's panes, **Liquid** for the glass plugin's), the backdrop and the
appearance.

The gallery stands on a backdrop of its own, chosen by **Mesh** (four sources of coloured light in the design system's hues),
**Grid** (lines 32 DIPs apart) or **Photo** (a picture behind the panes, with a
veil of the page's colour so text still reads). A flat page hides what glass
does — a pane over it reads as a plain tint, and its blur has nothing to bend.

The photograph the demo ships is drawn by `examples/demo/assets/backdrop.py`, so
the repository carries no one else's picture; show your own with
`-photo garden.jpg`, or start on another backdrop with `-backdrop mesh`.

![Mesh, Grid and Photo: the same gallery on the three backdrops](docs/backdrops.jpg)

## Tests

```sh
go test ./...
```

Each component's tests click it, check what assistive technology reads, measure
its sizes, and read the pixels of its face back: clear glass is 55% white over
the page, the primary pane 88% ink, a hovered pane a 12% tint, a card is its
token over the page with a hairline outside its edge, a field the same inside
one — and the label stays sharp, which is the regression a paint layer above the
content causes. The transitions are held to it too: part way through a press or
a fade, the value is between the two.

## What is next

The rest of the design system, one component at a time: `Badge`, `Switch`,
`Tabs`, `Dialog`, `Menu`, `Tooltip`. Each one keeps the same shape: tokens in
`theme`, behaviour from a `ui.*Base`, the material composed from the tokens, and
`Liquid(true)` for the plugin's pane.

## License

MIT. The design is [solid-glass](https://github.com/deeplethe/solid-glass) by
Deeplethe, also MIT; the framework is [mygo](https://github.com/egoist/mygo).
