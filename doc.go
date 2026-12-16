// Package goglass provides a Solid Glass & Liquid Glass component library for
// mygo's native UI, bringing the material and tactile design language of
// https://deeplethe.github.io/solid-glass to native Go desktop applications.
//
// The repository is organized into:
//
//   - theme: design tokens (panes, rims, shadows, radii, semantic colors) for
//     Light and Dark appearances.
//   - curve: reusable animation timing (easing) functions ported from
//     liquid_glass_widgets and liquidum (EaseOutCubic, EaseInCubic,
//     EaseInOutCubic, BackOut, Interval, Flipped, etc.).
//   - liquid: Liquid Glass optical refraction, continuous squircle corners and
//     specular rim lighting as a reusable ui.Material.
//   - components/*: native UI component packages for buttons, cards, forms,
//     overlays, navigation, charts, gauges, capsules, timebars and more.
//   - examples/gallery: interactive showcase of every component across skins,
//     appearances and backdrops.
//
// Quick start:
//
//	import (
//		"github.com/egoist/mygo/ui"
//		"github.com/kevintao/goglass/components/button"
//		"github.com/kevintao/goglass/theme"
//	)
//
//	func view(c *ui.Context) {
//		t := theme.Resolve(c)
//		ui.Column(c).Fill().Background(t.Background).Padding(16).Gap(8).Children(func() {
//			ui.Text(c, "Glass")
//			if button.New(c, "Save", button.Primary, button.MD).Clicked() {
//				save()
//			}
//		})
//	}
//
// See README.md for the full component catalog and examples/gallery for live demos.
package goglass
