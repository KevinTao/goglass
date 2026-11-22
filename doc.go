// Package goglass is Solid Glass for mygo's native UI: the design system of
// https://deeplethe.github.io/solid-glass, drawn in Go.
//
// The repository holds these packages:
//
//   - theme: solid-glass's design tokens — its panes, its finish and the
//     distances its controls are laid out by — as mygo colors, in the two
//     appearances the desktop asks for.
//   - button: the design system's button, one component for its seven
//     variants and eight sizes, built on ui.ButtonBase.
//   - card: the design system's card, a pane of its thickness, with sections.
//   - input: its field, a pane of clear glass to type on, on ui.TextInputBase.
//   - tabs: its tab bar, a tray with a pane that slides to the tab chosen,
//     built on ui.TabsBase, on the stylesheet's glass, mygo's glass plugin or
//     goglass's Liquid Glass.
//   - liquid: Liquid Glass's optics, as a ui.Material for any element.
//
// A window draws its page with the tokens and its controls with the
// components:
//
//	t := theme.Resolve(c)
//	ui.Column(c).Fill().Background(t.Background).Padding(16).Gap(8).Children(func() {
//		ui.Text(c, "Glass")
//		if button.New(c, "Save", button.Primary, button.MD).Clicked() {
//			app.save()
//		}
//	})
//
// Every component grows a little when it is pressed, its content with it, and
// follows the pointer while it is held and moved, as the reference's
// interactive glass does; it wears a light where the pointer is, and springs
// back when let go.
//
// See examples/demo for the gallery, and README.md for the component API.
package goglass
