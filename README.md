# goglass

**Solid Glass, for mygo's native UI.** A component library that brings the
look of [solid-glass](https://deeplethe.github.io/solid-glass) — a design
system for AI applications, material and tactile — to desktop apps written in
Go with [mygo](https://github.com/egoist/mygo): no HTML, no JavaScript, no
webview. MyGo draws the interface itself, and `goglass` draws it in glass.

So far: `button`, `card`, `input` and `tabs`, each with a face of the
stylesheet's panes and a face of mygo's glass plugin; the tab bar has a third
face, goglass's own Liquid Glass. Every one of them grows a little when pressed,
its content with it, follows the pointer while it is held and moved, and wears a
light where the pointer is.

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

## The tab bar, sliding

`tabs.New` draws the tab bar Liquid Glass draws: a tray of glass, and a pane of
glass that slides to the tab chosen. The whole bar grows 6% under a press,
catching a highlight at the pointer that follows it across the bar, and leans
after the pointer by up to 8 DIPs; it settles back without a bounce, and a click
gives it the same bump for a moment. Reduce Motion leaves the growth and the
lean out.

Pressed and dragged across the tabs, the pane becomes a band from the tab it
started on; let go, it settles on the nearest enabled tab — a disabled one it
passes is stepped over — and that tab takes the focus.

Behaviour — the pointer, the arrows, Home and End, and assistive technology's
tab list — comes from `ui.TabsBase`.

```go
tab := 0
tabs.New(c, &tab, []tabs.Item{
	{Label: "Overview", Leading: iconGrid},
	{Label: "Analytics", Leading: iconChart},
	{Label: "Reports", Disabled: true},
	{Label: "Settings", Leading: iconSettings},
}, tabs.LG)
switch tab {
case 0:
	app.overview(c)
…
}
```

`tabs.Labels("Overview", "Analytics")` is a bar of labels alone. An item shown
as an icon alone names itself with `Name`. The bar has the gallery's three
faces:

| Option | The tray | The tab chosen |
| --- | --- | --- |
| the default, `tabs.Solid(true)` | the stylesheet's muted tray, shaded under its upper lip and lit along its lower one | clear glass, 55% white in a hairline, with the line of light along its top edge |
| `tabs.Liquid(true)` | `glass.Glass{Style: glass.Clear}`, mygo's glass plugin | clear glass on the plugin, nesting its lens in the tray's |
| `tabs.Lens(true)` | `liquid.Material{Style: liquid.Regular}`, goglass's Liquid Glass | a clearer `liquid.Material` on it |
| `tabs.LiquidWith(face)` | materials of your own for both: `func(theme.Theme) (bar, pane ui.Material)` | — |

The Solid tray is the one pane the stylesheet draws without a backdrop filter:
its muted fill sits in the groove, and the tab chosen is clear glass over it.
Sizes are `SM` (28 DIPs), `MD` (32, the default) and `LG` (36). The tray keeps
its 3 DIP padding, so its tabs are 22, 26 and 30 DIPs tall. The pane is painted
in the tray's draw pass, under the labels: the type stays sharp while the glass
slides beneath it, and an offscreen renderer draws the same. `tabs.Lens(true)`
draws the reference optics on an accelerated renderer; an offline snapshot that
needs them on a software renderer passes `tabs.LiquidWith` with
`liquid.Material{SoftwareLens: true}`, as the gallery does.

| Daylight | Dark |
| --- | --- |
| ![Solid, Liquid and Lens tab bars](docs/tabs.jpg) | ![The same in the dark](docs/tabs-dark.jpg) |

## Following the pointer

Pressed and moved, every component follows the pointer a little until it is let
go: a button, a card and a field lean toward it by a few DIPs and stretch along
the drag, then spring back. A card follows a press on a part of its own, not one
on a control inside it, and a field keeps the movement small so selecting text
still reads as selecting text. The tab bar does the same through its pane, which
leads and stretches, and its bar, which leans and widens with it.

The press also grows the control, as the reference's interactive glass does, and
the scale carries the content with it: a button's label and icons, a card's
title, a field's text and a tab bar's tabs all grow with the pane. The step
follows the control's size — about 15% for a button, 3–4% for a card or a field,
and 3% on a tab bar that already grows 6% of its own. The growth eases without a
bounce.

The same press lights the control: a soft white glow at the pointer, which
follows the pointer as the component is moved and fades when it is let go. It is
the reference's interactive glass highlight — faint on a pale card, clear on the
ink of a primary button and on a tab bar's tray.

```go
button.New(c, "Save", button.Primary)   // press and move: it follows
card.New(c, card.Title("Deploy"))       // press its own surface: it follows
input.New(c, &app.email)                // press and drag: it follows, quietly
tabs.New(c, &tab, items)                // drag a tab: the bar and pane follow
```

Nothing is copied and no drag source is started: the control stays live, keeps
the press, and returns of its own accord. A press without movement does not
follow: only the control's own press state, or a tab bar's pane, moves.

## Use

Needs Go 1.27.4 or later and mygo v0.10.0, whose native UI and glass plugin it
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
| `button.EdgeEnds(brightness)` | how much of a line's light its ends keep, from 0 to 1; 1 (default) is the stylesheet's flat line |
| `button.PressScale(scale)` | below 1, replace the default press growth with a shrink to this factor, easing with it |
| `button.Liquid(bool)` | draw the face with mygo's glass plugin (Liquid Glass) instead of the stylesheet's pane |

The returned button embeds the interactive `ui.Element`. Layout methods such as
`Grow` and `Width` apply to that element in every variant and skin. For a
button in a keyed list, use `button.New(c.Key(id), label, opts...)` so its
identity is set before it reads focus, hover and animation state.

`tabs.New(c, &tab, items, opts...)` takes the same shape: a `Size` is an option
itself, and `tabs.Changed()` reports the choice as `button.Clicked()` reports a
click.

| Option | Effect |
| --- | --- |
| `tabs.SM`, `MD`, `LG` | the size |
| `tabs.Solid(bool)` | the stylesheet's tray and pane: the default |
| `tabs.Liquid(bool)` | draw the tray and pane on mygo's glass plugin |
| `tabs.Lens(bool)` | draw them with goglass's own Liquid Glass |
| `tabs.LiquidWith(face)` | materials of the caller's for the tray and the pane |
| `tabs.Name(name)` | the accessible name of the tab list, "Sections" by default |
| `tabs.OnChange(func(index))` | run with the tab chosen, as it changes |

A bar starts on the tab `*tab` names, slides its pane when the app sets
another, and marks `Changed` when the pointer or the keys choose one. The
returned `Tabs` is the tab list element, and `Selected` reads the choice.

## How the glass is composed

The button paints its backdrop blur as a material on the interactive element.
Its draw callback then paints the fill inside the border, the lines of light
and shade, and the hairline. The label and icons are children drawn over the
finished face. Changing variant or skin keeps the same layout and focus node.

`internal/face` draws the edges of Solid buttons and fields. The Solid card
composes its blur and tint in one material beneath its inset shadows. The tab
bar paints its sliding pane in the list's draw callback, between the tray and
the labels, so a glass pane reads the tray below it as the reference's nested
surface does.

`internal/follow` is the one reaction every component shares while it is pressed
and moved: it reads the pointer's movement from the element that took the press,
eases the component after it with a soft limit, and stretches the component
along the drag. It draws nothing; each component keeps its own face.
`internal/glow` is the light the press leaves: it reads where the pointer is
while the press lasts, eases the light in and out, and draws a soft radial white
over the component's face, under its content.

To turn off backdrop blur for Solid buttons in a subtree, pass the customized
tokens through `Theme.UI()`:

```go
t := theme.Resolve(c)
t.ControlBlur = 0
ui.Themed(c, t.UI()).Children(func() {
    button.New(c, "Save", button.Primary)
})
```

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

The tab bar has its own two glass faces: `tabs.Liquid(true)` draws the tray and
its pane on the plugin, and `tabs.Lens(true)` on goglass's Liquid Glass — a
Regular tray with a Clear pane on it. `tabs.LiquidWith` takes the two materials
apart, for a face that tunes each.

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
- **The line of light is uniform by default.** A Solid button draws a 1 DIP
  highlight along its top edge. `button.EdgeEnds(0.45)` keeps 45% of the light
  at the ends, and `button.Edge(0.75)` scales the strength of the whole rim.

![Tapered edge beside uniform rims at 100%, 75% and 40% strength](docs/edge.png)

- **Everything eases.** The stylesheet's `transition-all` 150 ms is kept: the
  fill, the border and the text ease between states, and pressing settles the
  button a DIP onto the page while the shadow under it gathers and the shade it
  stands on fades. Keyboard focus fades in with a 1 DIP band of the page color and a
  2 DIP outer stroke in the theme's focus-line color. Disabled buttons fade to
  half opacity. The gallery's **Press feedback** example demonstrates the
  optional `button.PressScale(0.97)` alongside the default press.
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
alpha included. Both return independent copies of the cached tokens.
`theme.Resolve(c)` reads custom tokens from the `*ui.Theme` returned by
`Theme.UI()`, or uses the current light or dark defaults for other mygo themes.

| CSS | Go |
| --- | --- |
| `--background`, `--foreground` | `Background`, `Foreground` |
| `--panel`, `--card`, `--popover` | `Panel`, `Card`, `Popover` |
| `--primary`, `--primary-foreground` | `Primary`, `PrimaryText` |
| `--glass-rim`, `--glass-inner`, `--glass-edge` | `Rim`, `Inner`, `Edge` |
| `--glass-shade`, `--glass-contact` | `Shade`, `Contact` |
| `--well-shade`, `--well-rim` | `WellShade`, `WellRim` |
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
go run ./examples/demo -skin lens            # goglass's own Liquid Glass
go run ./examples/demo -backdrop grid        # start on a backdrop
go run ./examples/demo -photo garden.jpg     # your picture in Photo
go run ./examples/demo -shot docs            # PNGs of every state, no window
```

`-shot` draws the gallery in `ui.NewTester` — no window, no display — and
writes `light.jpg`, `dark.jpg`, `hover.jpg`, `pressed.jpg`, `focus.jpg`,
`components.jpg` (scrolled to the card and the field), `tabs.jpg` (the three
faces of the tab bar) and the same in Liquid and Lens into `docs/`. That is also
how the pictures at the top of this file are made.

The gallery scrolls: its header stays, and the sections below it — buttons, the
card, the field — run past the bottom of the window.

The gallery has three switchers in its header: the face (**Solid** for the
stylesheet's panes, **Liquid** for the glass plugin's, **Lens** for goglass's
own Liquid Glass), the backdrop and the appearance. The tab bar section shows
all three faces at once, sharing a choice.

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
content causes. The tab bar's pane is checked against its tray, moved by a
click, a key and a drag, stretched and leaned on its way, and drawn on all three
faces. Every component is held and dragged in a test too, and checked to follow
the pointer, light where it is, grow its content with it, and settle back. The transitions are held
to it too: part way through a press or a fade, the value is between the two.

## What is next

The rest of the design system, one component at a time: `Badge`, `Switch`,
`Dialog`, `Menu`, `Tooltip`. Each one keeps the same shape: tokens in
`theme`, behaviour from a `ui.*Base`, the material composed from the tokens, and
`Liquid(true)` for the plugin's pane.

## License

MIT. The design is [solid-glass](https://github.com/deeplethe/solid-glass) by
Deeplethe, also MIT; the framework is [mygo](https://github.com/egoist/mygo).
