package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLightingPage(t *testing.T) {
	for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
		app := newDemo()
		app.appearance.Set(appearanceDark)
		app.skin.Set(skin)
		app.page.Set(pageLighting)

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
			"Before",
			"After",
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
		before, left := tt.Find("Before")
		after, right := tt.Find("After")
		if !left || !right || before.Y != after.Y || before.X+before.W > after.X || before.W != after.W {
			t.Errorf("skin=%s: expected equal columns side by side, got Before=%+v After=%+v", skinNames[skin], before, after)
		}
		for _, label := range []string{"Glow halo", "Sweep halo", "Incidence angle"} {
			if _, ok := tt.AccessByRole(ui.RoleSlider, label); !ok {
				t.Errorf("skin=%s: Lighting page missing the %q slider", skinNames[skin], label)
			}
		}
	}
}

func TestLineLightingComparisonUpdatesBothColumnsDuringDrag(t *testing.T) {
	app := newDemo()
	settings := &app.lineLighting
	tt := ui.NewTester(func() {
		c := ui.Current()

		lineLightingComparison(c, settings)
	}, 490, 280)
	tt.SetScale(1)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()

	readSamples := func(t *testing.T, mode string) [2]*image.RGBA {
		t.Helper()
		label, ok := tt.Find(mode)
		if !ok {
			t.Fatalf("missing %q preview", mode)
		}
		src := tt.Image()
		var samples [2]*image.RGBA
		for i, name := range []string{"Before", "After"} {
			header, ok := tt.Find(name)
			if !ok {
				t.Fatalf("missing %q column", name)
			}
			y := int(label.Y + label.H/2)
			sample := image.NewRGBA(image.Rect(0, 0, int(header.W), 32))
			draw.Draw(sample, sample.Bounds(), src, image.Pt(int(header.X), y-16), draw.Src)
			samples[i] = sample
		}
		return samples
	}

	for _, control := range []struct {
		name, mode, unit string
		value            *ui.Signal[float64]
	}{
		{"Glow halo", "Glow", "%", settings.glowHalo},
		{"Sweep halo", "Sweep", "%", settings.sweepHalo},
		{"Incidence angle", "Specular", "°", settings.incidence},
	} {
		t.Run(control.name, func(t *testing.T) {
			info, ok := tt.AccessByRole(ui.RoleSlider, control.name)
			if !ok {
				t.Fatal("missing slider")
			}
			r := info.Bounds
			old := control.value.Peek()
			initial := readSamples(t, control.mode)
			const pad = 8.5 // SM slider knob radius.
			y := r.Y + r.H/2
			fraction := float32((old - info.Min) / (info.Max - info.Min))
			tt.Press(ui.Point{X: r.X + pad + (r.W-2*pad)*fraction, Y: y}, 0)
			x := r.X + r.W - pad - 1
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.Frame()
			defer tt.Release(ui.Point{X: x, Y: y})
			if control.value.Peek() <= old {
				t.Fatalf("drag to (%.1f, %.1f) in %+v left the setting at %.0f", x, y, r, control.value.Peek())
			}
			if _, ok := tt.Find(fmt.Sprintf("%.0f%s", control.value.Peek(), control.unit)); !ok {
				t.Error("readout did not update during the drag")
			}
			updated := readSamples(t, control.mode)
			for i, name := range []string{"Before", "After"} {
				if bytes.Equal(initial[i].Pix, updated[i].Pix) {
					t.Errorf("%s preview did not update during the drag", name)
				}
			}
		})
	}
}

func TestGalleryArcGaugesShareGlowWidth(t *testing.T) {
	for _, sample := range []struct {
		page  int
		role  ui.AccessRole
		dials []string
	}{
		{pageGauge, ui.RoleProgress, []string{"Low", "Mid", "Critical"}},
		{pageShowcase, ui.RoleSlider, []string{"Mood rating", "Energy rating", "Sleep rating"}},
	} {
		t.Run(pageNames[sample.page], func(t *testing.T) {
			app := newDemo()
			app.page.Set(sample.page)
			app.appearance.Set(appearanceDark)
			tt := ui.NewTester(app.view, width, height+160)
			tt.SetScale(1)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			app.lineLighting.glowHalo.Set(50)
			tt.Advance(450 * time.Millisecond)

			beforeFrame := tt.Image()
			area := make([]image.Rectangle, len(sample.dials))
			before := make([]*image.RGBA, len(sample.dials))
			for i, name := range sample.dials {
				dial, ok := tt.AccessByRole(sample.role, name)
				if !ok {
					t.Fatalf("missing dial %q", name)
				}
				r := dial.Bounds
				area[i] = image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H)).Intersect(beforeFrame.Bounds())
				if area[i].Empty() {
					t.Fatalf("dial %q is outside the viewport", name)
				}
				before[i] = image.NewRGBA(area[i])
				draw.Draw(before[i], area[i], beforeFrame, area[i].Min, draw.Src)
			}

			app.lineLighting.glowHalo.Set(200)
			tt.Frame()
			afterFrame := tt.Image()
			for i, name := range sample.dials {
				after := image.NewRGBA(area[i])
				draw.Draw(after, area[i], afterFrame, area[i].Min, draw.Src)
				if bytes.Equal(before[i].Pix, after.Pix) {
					t.Errorf("dial %q did not respond to the shared Glow halo setting", name)
				}
			}
		})
	}
}
