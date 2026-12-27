package main

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/theme"
)

// The optics demos also paint some raw MyGo materials outside GoGlass
// components. The dark stage needs its own fill to keep white text legible.
func labSurface(c *ui.Context, material ui.Material, nested bool, fill sty.Color) func() ui.Material {
	ancestor := face.GlassAncestor(c)
	if nested {
		ancestor = func() bool { return true }
	}
	flat := face.FlatSurface(c, nil, ancestor, false)
	return func() ui.Material {
		prefs := c.Preferences()
		if prefs.ReduceTransparency || prefs.HighContrast || flat != nil && flat() {
			return face.Pane(0, fill)
		}
		return material
	}
}

func previewTheme(c *ui.Context) func() theme.Theme {
	var policy face.SurfacePolicy
	return policy.Track(c, face.InlineSurface, false)
}
