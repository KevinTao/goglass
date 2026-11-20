// Package goglass is Solid Glass for mygo's native UI: the design system of
// https://deeplethe.github.io/solid-glass, drawn in Go.
//
// The repository holds two packages:
//
//   - theme: solid-glass's design tokens — its panes, its finish and the
//     distances its controls are laid out by — as mygo colors, in the two
//     appearances the desktop asks for.
//   - button: the design system's button, one component for its seven
//     variants and eight sizes, built on ui.ButtonBase.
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
// See examples/demo for the gallery, and README.md for the component API.
package goglass
