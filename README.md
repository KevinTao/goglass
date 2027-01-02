# <img src="docs/logo.svg" width="48" height="48" align="absmiddle" alt=""> goglass

[![Go Reference](https://pkg.go.dev/badge/github.com/kevintao/goglass.svg)](https://pkg.go.dev/github.com/kevintao/goglass)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**English** | [简体中文](README.zh-CN.md) | [日本語](README.ja.md)

**Solid Glass & Liquid Glass UI component library for [mygo](https://github.com/egoist/mygo) native desktop apps.**

`goglass` brings the tactile glass aesthetic of [solid-glass](https://deeplethe.github.io/solid-glass) and Apple-style Liquid Glass optics to pure Go native interfaces — **no HTML, no JavaScript, no WebView**. MyGo renders natively on the GPU, and `goglass` provides 57 ready-to-use components, a unified light/dark token system, optical refraction materials, and spring-based pointer physics.

| Light | Dark |
| --- | --- |
| ![Light](docs/light.jpg) | ![Dark](docs/dark.jpg) |

| Liquid (Glass Plugin) | Lens (Liquid Glass Optics) |
| --- | --- |
| ![Liquid](docs/liquid.jpg) | ![Lens](docs/lens.jpg) |

### Interactive Motion & Liquid Glass Physics

| Slider (Lens Drag & Tooltip) | Tabs (Spring Glide & Lockstep) |
| --- | --- |
| ![Slider Motion](docs/motion-slider.webp) | ![Tabs Motion](docs/motion-tabs.webp) |

| Buttons (Dual-Axis Swell & Press) | Capsule (Sloshing Liquid Waves) |
| --- | --- |
| ![Buttons Motion](docs/motion-buttons.webp) | ![Capsule Motion](docs/motion-capsule.webp) |

---

## Features

- **57 Native Components** — Forms, buttons, cards, overlays, navigation, data tables, interactive charts, gauges, liquid capsule meters, and edge date scrubbers.
- **Three Unified Glass Faces** — Every component supports:
  - **Solid** (default): smoked translucent panes with crisp top rim light, outer hairline, and soft depth shadow.
  - **Liquid**: frosted backdrop glass powered by `mygo/plugins/glass`.
  - **Lens**: real-time optical edge refraction, continuous squircle corners, and specular highlights via `goglass/liquid`.
  - **Custom (`LiquidWith`)**: plug in your own `ui.Material`.
- **Tactile Spring Physics** — Press-to-grow, soft-body drag follow & deformation, pointer-tracking glass glow, spring-animated sliders/tabs/needles, and sloshing liquid waves.
- **Accessible & Adaptive** — Automatic Light/Dark theme resolution, assistive roles/ranges/labels, keyboard navigation, and full support for `ReduceMotion` and `ReduceTransparency`.

---

## Installation

Requires **Go 1.27.4+** and [mygo v1.0.0-beta.16](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.16).

```bash
go get github.com/kevintao/goglass
```

---

## Quick Start

Use the native MyGo Go DSL. Pass a zero-argument view to `ui.View`. Each component mounts once. Bind values with `ui.Signal`, style elements with `Element.Style` and handle actions in callbacks. When migrating, remove the context argument from constructors and pass signals directly to interactive controls.

```go
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/input"
	"github.com/kevintao/goglass/theme"
)

func view() {
	email := ui.NewSignal("")
	saved := ui.NewSignal("")
	t := theme.Resolve(ui.Current())
	ui.Column().Style(
		style.Width(style.Fill), style.Height(style.Fill),
		style.Background(t.Background), style.Padding(24),
		style.Align(style.Center), style.Justify(style.Center),
	).Children(func() {
		card.New(
			card.Title("Contact"),
			card.Content(func() {
				input.New(email, input.Name("Email"),
					input.Placeholder("you@example.com"),
					input.Clearable(true)).Style(style.Width(260))
				ui.Text(saved)
			}),
			card.Footer(func() {
				ui.Spacer()
				button.New("Save", button.Primary,
					button.Disabled(func() bool { return email.Get() == "" }),
				).OnClick(func() { saved.Set("Saved " + email.Get()) })
			}),
		).Style(style.Width(320))
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "goglass",
			Width: 640, Height: 420,
			Content: ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		panic(err)
	}
}
```

---

## Interactive Gallery Example

The repository includes a full interactive showcase of all 57 components under [`examples/gallery`](examples/gallery):

```bash
go run ./examples/gallery
```

Useful CLI flags:

```bash
# Start directly on a specific skin, backdrop, or component page
go run ./examples/gallery -skin lens -backdrop photo -page "Capsule"
go run ./examples/gallery -skin lens -backdrop mesh -page Picker
go run ./examples/gallery -skin lens -backdrop mesh -page "Tag Bar"
go run ./examples/gallery -skin lens -backdrop mesh -page "Vertical Text"
go run ./examples/gallery -skin lens -backdrop mesh -page Typography
go run ./examples/gallery -skin lens -backdrop mesh -page Filmstrip
go run ./examples/gallery -skin lens -backdrop mesh -page Transitions
go run ./examples/gallery -skin lens -backdrop mesh -page "Photo Gallery"
go run ./examples/gallery -skin lens -backdrop mesh -page "Date Picker"
go run ./examples/gallery -skin liquid -backdrop prism -page "Gauge"

# Use your own photo as the backdrop
go run ./examples/gallery -photo /path/to/wallpaper.jpg

# Generate headless PNG/JPG snapshots without opening a window
go run ./examples/gallery -shot ./out
```

| Progress & Sliders | Gauges & Timebar |
| --- | --- |
| ![Sliders](docs/sliders.jpg) | ![Gauge](docs/gauge-lens.jpg) |

| Tabs (Docked) | Sidebar |
| --- | --- |
| ![Tabs](docs/tabs-docked.jpg) | ![Sidebar](docs/sidebar-lens.jpg) |

---

## Component Screenshots

### Controls & Surfaces

| Buttons | Cards |
| --- | --- |
| ![Buttons](docs/buttons.jpg) | ![Cards](docs/cards.jpg) |

| Round Glass Buttons | Dropdown / Select |
| --- | --- |
| ![Round Buttons](docs/rounds.jpg) | ![Selects](docs/selects.jpg) |

### Progress, Capsule & Sliders

| Capsule (Light) | Capsule (Dark) |
| --- | --- |
| ![Capsule](docs/capsule.jpg) | ![Capsule Dark](docs/capsule-dark.jpg) |

| Progress Bar | Slider (Pressed) |
| --- | --- |
| ![Progress](docs/progress.jpg) | ![Sliders Pressed](docs/sliders-pressed.jpg) |

### Navigation & Layout

| Segmented Control | Module Navigator (Stacked) |
| --- | --- |
| ![Segmented](docs/segmented.jpg) | ![Modules](docs/modules-stacked.jpg) |

| Timebar (Four Edges) | Prism Backdrop |
| --- | --- |
| ![Timebar](docs/timebar.jpg) | ![Prism](docs/prism.jpg) |

| Compact tag bar | Floating tag picker |
| --- | --- |
| ![Tag Bar](docs/tagbar.jpg) | ![Tag Bar Open](docs/tagbar-open.jpg) |

| Vertical Text | Empty |
| --- | --- |
| ![Vertical Text](docs/verticaltext.jpg) | ![Empty](docs/empty-illustration.jpg) |

| Time bar | Photo Card |
| --- | --- |
| ![Time bar](docs/timebar-seasons.jpg) | ![Photo Card](docs/photocard-favorites.jpg) |

[Album examples and API notes](docs/photo-components.zh-CN.md)

| Typography | Filmstrip | Transitions |
| --- | --- | --- |
| ![Typography](docs/typography.jpg) | ![Filmstrip](docs/filmstrip-chapters.jpg) | ![Transitions](docs/transitions.jpg) |

[Text roles, chapters and transitions (Chinese)](docs/album-tools.zh-CN.md)

| Photo Gallery | Grouped color palette | Date Picker |
| --- | --- | --- |
| ![Photo Gallery](docs/photo-gallery.jpg) | ![Picker](docs/picker-grid.jpg) | ![Date Picker](docs/datepicker-meta.jpg) |

[Photo library examples, keyboard controls and performance measurements (Chinese)](docs/photo-library.zh-CN.md)

### Charts & Data Tables

| Line Chart | Bar Chart |
| --- | --- |
| ![Line Chart](docs/linechart.jpg) | ![Bar Chart](docs/barchart.jpg) |

| Pie / Donut / Rose Chart | Data Table |
| --- | --- |
| ![Pie Chart](docs/piechart.jpg) | ![Table](docs/table.jpg) |

---

## Component Catalog

All UI components live under `github.com/kevintao/goglass/components/<name>` and share consistent `Option`, `Size`, `Solid`/`Liquid`/`Lens`/`LiquidWith`, and `ui.Element` embedding conventions.

### Actions & Layout
| Package | Description |
| --- | --- |
| `components/button` | 7 variants (`Primary`, `Outline`, `Secondary`, `Ghost`, `Destructive`, `Glass`, `Link`), 8 sizes, round icon buttons, loading state, press-grow & drag follow |
| `components/glasspair` | Two adjacent action buttons with a shared liquid glass edge |
| `components/toolbar` | Keyboard-navigable action groups with labeled buttons and a native overflow menu |
| `components/card` | Smoked glass panel with header, description, action, content & footer sections |
| `components/separator` | Horizontal, labeled & vertical glass hairline dividers |

### Form & Inputs
| Package | Description |
| --- | --- |
| `components/form` | Responsive form sections with labels, help text, errors and focus on the first invalid field |
| `components/input` | Single-line glass text input with icons, clearable, password toggle, validation & read-only states |
| `components/textarea` | Multiline glass text area with configurable rows, character counter & validation |
| `components/checkbox` | Glass checkbox with indeterminate state, descriptions, tint & validation |
| `components/radio` | Vertical/horizontal radio groups with animated glass indicator & descriptions |
| `components/choicecard` | Single-select cards with a draggable row highlight and reactive options |
| `components/toggle` | Spring-animated glass toggle switch with sizes & custom tint |
| `components/slider` | Glass track with blooming, stretching knob, step ticks & value tooltip |
| `components/stepper` | Numeric stepper with linked glass buttons, decimal steps, bounds and customizable button and readout content |
| `components/dropdown` | Glass select trigger and animated popup menu with search, groups, dividers & checkmarks |
| `components/datepicker` | Single-day calendar popover with inclusive bounds, keyboard navigation, a configurable time zone and optional per-day counts, dots and descriptions |
| `components/picker` | Star ratings, draggable color tags and custom items, plus an optional grouped color grid with labels and hex codes |

### Navigation & Filtering
| Package | Description |
| --- | --- |
| `components/tabs` | Floating or edge-docked (`Top`/`Bottom`) tab bar with a sliding Flat or Glass selection |
| `components/segmented` | Controlled 2–4 mode segmented control with async pending preview & rejection shake |
| `components/sidebar` | Collapsible navigation rail with sections, badges, submenus & sliding active pane |
| `components/navigator` | Fold-to-spine module deck navigator with spring width transitions |
| `components/breadcrumb` | Glass pill or bare breadcrumb trail with icons & custom separators |
| `components/pagination` | Smart ellipsis pagination bar with configurable sizes |
| `components/command` | `⌘K` command palette with live search filtering, groups & shortcut hints |
| `components/tagbar` | Single-row tag filter with a searchable, wrapping overlay, multi-selection and optional tag management |
| `components/steps` | Multi-step glass progress indicator with glowing active ring, luminous connectors & gliding callout card |

### Overlays & Menus
| Package | Description |
| --- | --- |
| `components/dialog` | Modal & alert confirmation glass dialogs |
| `components/drawer` | Left/right slide-over glass sheets with scrollable content |
| `components/popover` | Floating glass popover anchored to any trigger with configurable placement |
| `components/popup` | Liquid Glass popup that morphs out of its trigger and merges back into it on dismissal |
| `components/bubble` | Speech bubble anchored to an element or a window point, with an optional footer |
| `components/menu` | Button menu with icons, shortcut hints, checkable items, groups and destructive actions |
| `components/contextmenu` | Right-click or coordinate-anchored menu with nested submenus |

### Display & Feedback
| Package | Description |
| --- | --- |
| `components/accordion` | Single- or multi-open collapsible glass panels |
| `components/alert` | Persistent inline semantic callouts with actions & dismissal |
| `components/toast` | Auto-dismissing overlay toast stack & inline notification banners |
| `components/badge` | Semantic status pills & dismissible tags |
| `components/avatar` | Photo & initials avatars with presence dots & overlapping groups |
| `components/skeleton` | Glass shimmer loading placeholders |
| `components/empty` | Responsive illustration or icon, locally styled title and description, optional action |
| `components/progress` | Determinate animated & indeterminate glass progress bars |

### Data & Visualization
| Package | Description |
| --- | --- |
| `components/table` | Sortable, selectable glass data tables with fixed-height virtualization, striped & compact modes |
| `components/listbox` | High-density multi-column selectable grid with responsive columns, live filtering & virtualized scrolling |
| `components/linechart` | Smooth, linear & stepped line/area charts with tooltips, reference lines & legends |
| `components/barchart` | Grouped, stacked, percent-stacked & horizontal bar charts |
| `components/piechart` | Pie, donut & rose charts with radial explode & smooth morphing |
| `components/gauge` | Dashboard dial with color zones, redline, spring needle & interactive drag/keyboard control |
| `components/capsule` | Liquid-glass vertical capsule meter with undulating wave, hover/press/drag physics & auto-tint |
| `components/route` | Hop-by-hop route & chain visualizer with flowing pulse connectors, responsive orientation & collapsible middle hops |

### Media & Photo Library
| Package | Description |
| --- | --- |
| `components/photocard` | Composable darkroom micro-glass photo card (`Frame`, `Viewport`, `Info`) with repeatable state-linked `Layer`/`OverlaySlot` overlays, custom `Media`/`Bottom` slots, and skin-aware `Scrim`, `Pill`, and `IconButton` primitives |
| `components/filmstrip` | Virtualized strip for 2,400+ photos with a curved or flat track, adaptive arrows, a scrubbing lens, chapter marks and visible-only overlays |
| `components/gallery` | Virtualized horizontal gallery with variable image widths, optional snapping and a shared Filmstrip index |
| `components/timebar` | Edge-docked date scrubber with ranges, controlled discrete ticks, per-ID styling, frosted previews, drag scrolling and auto-hide |

### Icons & Typography
| Package | Description |
| --- | --- |
| `components/sfsymbol` | Native Apple symbols with theme tint and SVG fallback |
| `components/pulsoicon` | 10,380 micro-animated vector icons powered by `mygo-pulsoicon`, with Outline/Solid, `Within` hover coordination, and reactive options |
| `components/verticaltext` | Single-column labels with grapheme-safe truncation, digit pairing and one accessible name |

### Domain Presets
| Package | Description |
| --- | --- |
| `components/diagnostics` | Independently placeable public IP, location, site checks, refresh, and details views |
| `components/sitecheck` | Two-line result tile and composable glass surface, status dot, and latency text |

### Core Foundation
| Package | Description |
| --- | --- |
| `theme` | Design tokens (`theme.Light()`, `theme.Dark()`, `theme.Resolve(c)`) and skin/surface/highlight policies |
| `liquid` | Reusable Liquid Glass optical `ui.Material` (refraction, bezel, specular rim, etching, continuous squircle corners) |
| `motion` | Spring & duration presets, interruptible drivers and `motion/fx` animation primitives |
| `transition` | Reversible same-window effects, shared photo bounds, focus handoff and reduced motion |
| `feedback` | Interaction feedback intensity policies and context propagation (`Off`/`Subtle`/`Balanced`/`Full`) |
| `curve` | Continuous corner and easing curve utilities |
| `typography` | Nine opt-in text roles with scoped theme and local overrides |
| `icon` | Unified icon descriptors bridging SVG, SF Symbols and PulsoIcon animations |

---

## Picker with custom content

[Flat and Glass](docs/picker.jpg) share the same gestures. Switch the layout in place with `variant.Set(picker.Glass)`. `Item.Active()` includes the hover or drag preview. `Item.Selected()` tracks the committed value.

`Item.Highlight()` returns a continuous value from 0 to 1 for blending colors or icons. Ratings highlight every star through the current score, with one circular marker under the last star.

```go
variant := ui.NewSignal(picker.Flat)
picker.Rating(ui.NewSignal(4), 5, picker.Variant(variant))
picker.ColorTag(ui.NewSignal(4), nil, picker.Variant(variant), picker.Clearable(true))
picker.New(ui.NewSignal(1), []string{"S", "M", "L"}, picker.Variant(variant),
    picker.Content(func(item picker.Item) {
        ui.Text(item.Label).Style(style.Opacity(func() float32 {
            return .55 + .45*item.Highlight()
        }))
    }))
```

`Rating` uses 1 through the star count and clears to 0. `ColorTag` and `New` use zero-based indices and clear to -1. Pass `Clearable(true)` to allow a second click to clear. See the [Gallery example](examples/gallery/picker.go) and [dark preview](docs/picker-dark.jpg).

## Floating tag bar

The bar reserves one 52 DIP row. Open **All tags** to search and scroll without moving the content below. **Combine** applies the draft only when you choose **Apply**. `selection.Get().Any` switches between matching any and all selected IDs.

```go
selection := tagbar.NewSelection("mist")
tagbar.New(selection, []tagbar.Item{
    {ID: "mist", Name: "Mist", Group: "Light", Count: 4},
    {ID: "dunes", Name: "Dunes", Group: "Places", Count: 3},
}, tagbar.Lens(true), tagbar.Rows(4))
```

Pass a list signal and `tagbar.Management` to enable editing. Callbacks update the list synchronously. `Merge` receives the ID to keep and the IDs to remove. `UnionCount` supplies the distinct count for the preview. The [Gallery example](examples/gallery/tagbar_page.go) also shows photo assignment and undo.

---

## Switching Glass Faces

Each component has a default skin. Buttons default to **Solid**. Tabs and Segmented use a frosted tray.

```go
// Solid (default)
button.New("Save", button.Primary)

// Liquid (mygo glass plugin)
button.New("Save", button.Primary, button.Liquid(true))

// Lens (goglass Liquid Glass optics)
button.New("Save", button.Primary, button.Lens(true))

// Custom material
capsule.New(0.83, capsule.LiquidWith(func(t theme.Theme) ui.Material {
	return liquid.Material{
		Style:      liquid.Clear,
		Refraction: 16,
		Bezel:      11,
		Specular:   true,
	}
}))
```

### Glass etching

Try **Experiments → Glass Etching** in the gallery. Reuse a `*ui.Bitmap` as the mask. Alpha sets the height by default. Set `UseLuminance: true` for an opaque grayscale image.

```go
card.New(card.Lens(true), card.Etching(&liquid.Etching{
    Mask: mask, Mode: liquid.EtchingEtched,
    Placement: liquid.EtchingBottom, Opacity: 0.08,
    FollowLight: true,
}), card.Title("Album"))
```

Choose `EtchingWatermark` for a flat tint or `EtchingEmbossed` for raised edges. Use `card.LiquidWithFunc` to update a custom `liquid.Material` from signals while keeping the card mounted. High contrast, reduced transparency and the fast software renderer omit the mask. Set `SoftwareLens: true` for full software snapshots.

### Sharing a glass surface

Use **Surface** below the skin picker in [Gallery](docs/surface-gallery.png). **Auto** flattens built-in faces inside a glass container. **Flat** skips backdrop sampling on the face, including custom materials. **Glass** keeps the chosen skin even inside glass. The selection highlight remains independent.

Set a shared default with `theme.WithSurface`. An explicit component option takes priority. Here, Cancel stays flat when Save switches back to Lens.

```go
mode := ui.NewSignal(theme.SurfaceAuto)
ui.Themed(theme.WithSurface(theme.Light().UI(), mode.Get)).Children(func() {
    card.New(card.Lens(true), card.Content(func() {
        button.New("Save", button.Secondary, button.Lens(true))
        button.New("Cancel", button.Surface(theme.SurfaceFlat))
    }))
})
```

### Tabs and Segmented highlights

Use `tabs.Highlight(tabs.Flat)` or `segmented.Highlight(segmented.Glass)` to set the resting selection independently of the tray and press animation. Both options accept `"flat"`, `"glass"` or a shared signal. Built-in glass trays default to Flat. Omit the option to preserve Solid or custom `LiquidWith` styling.

```go
mode := ui.NewSignal(tabs.Flat)
page, period := ui.NewSignal(0), ui.NewSignal(0)

tabs.New(page, tabs.Labels("Inbox", "Sent"), tabs.Lens(true), tabs.Highlight(mode))
segmented.New(period, segmented.Labels("Day", "Week"), segmented.Highlight(mode),
	segmented.OnSelect(period.Set))

button.New("Glass").OnClick(func() { mode.Set(tabs.Glass) })
button.New("Flat").OnClick(func() { mode.Set(tabs.Flat) })
```

### Sidebar, Pagination and Table highlights

[Sidebar](docs/sidebar-lens.jpg), [Pagination](docs/pagination.jpg) and [Table](docs/table.jpg) accept the same `mode` signal. Use `sidebar.Highlight(mode)`, `pagination.Highlight(mode)` or `table.Highlight(mode)`. Liquid and Lens default to Flat. Solid and `LiquidWith` keep their original styling when omitted. Flat rows use `Row.Tint` or the theme accent. Only dragging a reorder handle raises a row lens.

### Slider and Toggle knobs

The [slider](docs/sliders.jpg) and [switch](docs/switches-dark.jpg) accept the same signal, typed constants or the strings `"flat"` and `"glass"`. Liquid and Lens default to Flat. The slider knob follows the progress tint. The switch keeps a white knob and shows its state on the track. Omit `Highlight` to preserve the Solid or custom `LiquidWith` style.

Raised highlights use a [shared aspheric lens](docs/lens-components-light.png) with a 3.0 DIP optical gap, 0.96× centre magnification and a soft shadow that follows the outline. Tabs and Segmented expand equally on all four sides of the current slot. Knobs, [navigation controls and draggable rows](docs/lens-navigation-light.png) retain their own geometry.

```go
mode := ui.NewSignal(theme.HighlightFlat)
level, enabled := ui.NewSignal(0.6), ui.NewSignal(true)

slider.New(level, 0, 1, slider.Lens(true), slider.Highlight(mode), slider.Label("Volume"))
toggle.New(enabled, toggle.Lens(true), toggle.Highlight(mode), toggle.Label("Audio"))

button.New("Glass").OnClick(func() { mode.Set(theme.HighlightGlass) })
button.New("Flat").OnClick(func() { mode.Set(theme.HighlightFlat) })
```

### Popup, list and meter highlights

Dropdown, Command, Progress and Capsule take `Highlight(mode)`. Listbox takes `SelectionHighlight(mode)` and keeps `Highlight(false)` for hiding its built-in highlight. All five accept the same `theme.HighlightMode` signal and default to Flat on Liquid and Lens.

Framed bar charts and gauges share the glass card by default. Use `barchart.GlassBars(true)` or `gauge.GlassDetails(true)` for separate optical layers.

---

## Project Structure

```text
goglass/
├── components/         # 57 native UI component packages
│   ├── accordion/
│   ├── button/
│   ├── capsule/
│   ├── card/
│   ├── gauge/
│   ├── ...
│   └── toggle/
├── examples/
│   └── gallery/        # Interactive gallery showcasing all components
├── theme/              # Light & Dark design tokens
├── liquid/             # Liquid Glass optical ui.Material
├── internal/           # Shared rendering & physics helpers
│   ├── chart/          # Chart scales, palettes & axes
│   ├── corner/         # Continuous squircle corner paths & clipping
│   ├── face/           # Solid Glass edge, rim & hairline renderer
│   ├── follow/         # Press-to-grow & soft-body drag deformation
│   ├── glow/           # Pointer-following radial glass highlight
│   └── motion/         # Shared spring/easing presets & helpers
├── docs/               # Screenshots & optical design notes
├── doc.go
├── CONTRIBUTING.md
├── LICENSE
└── README.md
```

---

## Performance & Best Practices

See the [GPU Rendering & Glass Performance Guide](docs/glass-performance-guide.md) for iOS Liquid Glass-inspired layering rules, GPU cost tiers (`Solid` vs. `Liquid` vs. `Lens`), scrollable list virtualization patterns, and zero-blur high-throughput mode.

---

## Testing

```bash
go test ./...
go vet ./...
```

---

## Contributing

Contributions, bug reports, and new glass components are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.

## Acknowledgements

- [mygo](https://github.com/egoist/mygo) — Native GPU-accelerated Go UI framework.
- [solid-glass](https://deeplethe.github.io/solid-glass) — Design language inspiration for Solid Glass surfaces and tokens.
- [Glass-HQ/liquid-glass](https://github.com/Glass-HQ/liquid-glass) — Reference optics for continuous squircle refraction and specular rims.

## License

Licensed under the [MIT License](LICENSE).
