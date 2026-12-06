package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLightingPage(t *testing.T) {
	for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
		app := newDemo()
		app.appearance = appearanceDark
		app.skin = skin
		app.page = pageLighting

		tt := ui.NewTester(app.view, width, height)
		tt.Advance(200 * time.Millisecond)

		for _, want := range []string{
			"Tinted glass specular",
			"Live Specular Card",
			"Liquid Optics",
			"Nested Glass Pill",
			"Specular Controls",
			"Light Angle",
			"Spread",
			"Intensity",
			"Dispersion",
			"Fresnel",
			"Frosted · Tight",
			"Glacier Cyan",
			"Cyan · Rose",
			"Edge lighting modes",
			"Line lighting",
			"Arc light modes",
			"Component compositions",
			"Release v2.4",
			"Live Telemetry",
			"Quick Invite",
		} {
			if !tt.HasText(want) {
				t.Errorf("skin=%s: Lighting page missing text %q", skinNames[skin], want)
			}
		}
		if tt.Image() == nil {
			t.Fatalf("skin=%s: Lighting page rendered nil image", skinNames[skin])
		}
	}
}
