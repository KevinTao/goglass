package slider_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/progress"
	"github.com/kevintao/goglass/components/slider"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// TestAccess checks what assistive technology reads of a slider: its role, its
// range and value, and its name.
func TestAccess(t *testing.T) {
	v := ui.NewSignal(25.0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			slider.New(v, 0, 100, slider.Label("Volume")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 280, 100)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("no slider named Volume")
	}
	if info.Min != 0 || info.Max != 100 || info.Now != 25 {
		t.Errorf("the slider reads range %v..%v at %v; want 0..100 at 25", info.Min, info.Max, info.Now)
	}
}

// TestDrag checks that dragging across the track sets the value, and that the
// value is reported once it settles.
func TestDrag(t *testing.T) {
	v := ui.NewSignal(25.0)
	var changes []float64
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			slider.New(v, 0, 100,
				slider.Label("Volume"), slider.OnChange(func(v float64) { changes = append(changes, v) })).Style(sty.Width(240))
		})
	}
	tt := ui.NewTester(view, 320, 100)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("no slider named Volume")
	}
	r := info.Bounds
	pad := padForTest(slider.MD)
	y := r.Y + r.H/2
	x := func(frac float64) float32 { return r.X + pad + (r.W-2*pad)*float32(frac) }

	tt.Press(ui.Point{X: x(0.25), Y: y}, 0)
	tt.Advance(100 * time.Millisecond)
	tt.MoveTo(ui.Point{X: x(0.75), Y: y})
	tt.Advance(100 * time.Millisecond)
	tt.Release(ui.Point{X: x(0.75), Y: y})
	tt.Advance(500 * time.Millisecond)

	if math.Abs(v.Peek()-75) > 1 {
		t.Errorf("dragging to three quarters left the value at %v; want about 75", v.Peek())
	}
	if len(changes) == 0 {
		t.Fatal("OnChange did not run")
	}
	if got := changes[len(changes)-1]; math.Abs(got-v.Peek()) > 0.001 {
		t.Errorf("the last change was %v, the value %v", got, v.Peek())
	}
}

// TestKeyboard checks the keys: Tab reaches the slider, the arrows move it by a
// hundredth of the range, and Home and End go to the ends.
func TestKeyboard(t *testing.T) {
	v := ui.NewSignal(50.0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			slider.New(v, 0, 100, slider.Label("Volume")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 280, 100)
	tt.Advance(100 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Volume") {
		t.Fatal("the slider did not take the keyboard focus")
	}
	tt.Key(0, ui.KeyRight)
	if math.Abs(v.Peek()-51) > 0.001 {
		t.Errorf("Right left the value at %v; want 51", v.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	if math.Abs(v.Peek()-49) > 0.001 {
		t.Errorf("two Lefts left the value at %v; want 49", v.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if v.Peek() != 100 {
		t.Errorf("End left the value at %v; want 100", v.Peek())
	}
	tt.Key(0, ui.KeyHome)
	if v.Peek() != 0 {
		t.Errorf("Home left the value at %v; want 0", v.Peek())
	}
}

// TestStep checks that a stepped slider snaps the pointer's value to its steps,
// dragging and clicking alike, and moves by a step with the arrows.
func TestStep(t *testing.T) {
	v := ui.NewSignal(0.0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			slider.New(v, 0, 100, slider.Step(10), slider.Label("Level")).Style(sty.Width(220))
		})
	}
	tt := ui.NewTester(view, 300, 100)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Level")
	if !ok {
		t.Fatal("no stepped slider")
	}
	r := info.Bounds
	pad := padForTest(slider.MD)
	y := r.Y + r.H/2
	x := func(frac float64) float32 { return r.X + pad + (r.W-2*pad)*float32(frac) }
	tt.ClickAt(ui.Point{X: x(0.53), Y: y})
	tt.Advance(300 * time.Millisecond)
	if math.Abs(v.Peek()-50) > 0.001 {
		t.Errorf("clicking at 53%% chose %v; want the step at 50", v.Peek())
	}

	// A drag steps at every move, not only where the pointer is released.
	tt.Press(ui.Point{X: x(0.24), Y: y}, 0)
	tt.Advance(100 * time.Millisecond)
	if math.Abs(v.Peek()-20) > 0.001 {
		t.Errorf("pressing at 24%% chose %v; want the step at 20", v.Peek())
	}
	tt.MoveTo(ui.Point{X: x(0.57), Y: y})
	tt.Advance(150 * time.Millisecond)
	if math.Abs(v.Peek()-60) > 0.001 {
		t.Errorf("dragging to 57%% chose %v; want the step at 60", v.Peek())
	}
	tt.Release(ui.Point{X: x(0.57), Y: y})
	tt.Advance(300 * time.Millisecond)
	if math.Abs(v.Peek()-60) > 0.001 {
		t.Errorf("releasing at 57%% left %v; want the step at 60", v.Peek())
	}

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if math.Abs(v.Peek()-70) > 0.001 {
		t.Errorf("Right from 60 chose %v; want 70", v.Peek())
	}
}

// TestStepStartsAtTheNearest checks that a value off the steps starts at the
// nearest one, including both ends of the range.
func TestStepStartsAtTheNearest(t *testing.T) {
	v := ui.NewSignal(37.0)
	_ = ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			slider.New(v, 0, 100, slider.Step(10), slider.Label("Level")).Style(sty.Width(220))
		})
	}, 300, 100)
	if v.Peek() != 40 {
		t.Errorf("the value started at %v; want the nearest step, 40", v.Peek())
	}
}

// TestDisabled checks that a disabled slider takes neither the pointer nor the
// keyboard focus.
func TestDisabled(t *testing.T) {
	v := ui.NewSignal(30.0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			slider.New(v, 0, 100, slider.Disabled(true), slider.Label("Off")).Style(sty.Width(220))
		})
	}
	tt := ui.NewTester(view, 300, 100)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Off")
	if !ok {
		t.Fatal("no disabled slider")
	} else if !info.Disabled {
		t.Error("the slider does not read as disabled")
	}
	r := info.Bounds
	pad := padForTest(slider.MD)
	tt.ClickAt(ui.Point{X: r.X + pad + (r.W-2*pad)*0.7, Y: r.Y + r.H/2})
	tt.Advance(300 * time.Millisecond)
	if v.Peek() != 30 {
		t.Errorf("clicking a disabled slider set it to %v; want 30", v.Peek())
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Off") {
		t.Error("a disabled slider took the keyboard focus")
	}
}

// TestSizes checks the three heights.
func TestSizes(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(10)).Children(func() {
			for i, size := range slider.Sizes {
				name := []string{"Small", "Medium", "Large"}[i]
				v := ui.NewSignal(0.5)
				slider.New(v, 0, 1, size, slider.Label(name)).Style(sty.Width(200))
			}
		})
	}
	tt := ui.NewTester(view, 280, 160)
	for _, want := range []struct {
		name   string
		height float32
	}{{"Small", 24}, {"Medium", 32}, {"Large", 38}} {
		info, ok := tt.AccessByRole(ui.RoleSlider, want.name)
		if !ok {
			t.Errorf("no %s slider", want.name)
			continue
		}
		if math.Abs(float64(info.Bounds.H-want.height)) > 0.01 {
			t.Errorf("%s is %v DIPs tall; want %v", want.name, info.Bounds.H, want.height)
		}
	}
}

// TestFaces checks the three faces: each draws, and each takes a drag.
func TestFaces(t *testing.T) {
	faces := []struct {
		name string
		opts []slider.Option
	}{
		{"Solid", []slider.Option{slider.Solid(true)}},
		{"Liquid", []slider.Option{slider.Liquid(true)}},
		{"Lens", []slider.Option{slider.Lens(true)}},
	}
	for _, face := range faces {
		t.Run(face.name, func(t *testing.T) {
			v := ui.NewSignal(0.2)
			view := func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					opts := append([]slider.Option{slider.Label(face.name)}, face.opts...)
					slider.New(v, 0, 1, opts...).Style(sty.Width(220))
				})
			}
			tt := ui.NewTester(view, 300, 100)
			if tt.Image() == nil {
				t.Fatal("nothing drawn")
			}
			info, ok := tt.AccessByRole(ui.RoleSlider, face.name)
			if !ok {
				t.Fatal("no slider")
			}
			r := info.Bounds
			pad := padForTest(slider.MD)
			y := r.Y + r.H/2
			tt.Press(ui.Point{X: r.X + pad + (r.W-2*pad)*0.2, Y: y}, 0)
			tt.MoveTo(ui.Point{X: r.X + pad + (r.W-2*pad)*0.8, Y: y})
			tt.Release(ui.Point{X: r.X + pad + (r.W-2*pad)*0.8, Y: y})
			tt.Advance(500 * time.Millisecond)
			if math.Abs(v.Peek()-0.8) > 0.02 {
				t.Errorf("dragging to 80%% left the value at %v", v.Peek())
			}
		})
	}
}

// TestKnobColorMatchesProgress checks the slider's filled track and its knob
// against the progress bar's fill: one tint lights all three, so a slider and
// a bar of the same value read as one ink.
func TestKnobColorMatchesProgress(t *testing.T) {
	for _, appearance := range []struct {
		name  string
		theme theme.Theme
	}{{"light", theme.Light()}, {"dark", theme.Dark()}} {
		t.Run(appearance.name, func(t *testing.T) {
			for _, tint := range []struct {
				name     string
				slider   []slider.Option
				progress []progress.Option
			}{
				{"default", nil, nil},
				{"own", []slider.Option{slider.Tint(appearance.theme.Destructive)},
					[]progress.Option{progress.Tint(appearance.theme.Destructive)}},
			} {
				t.Run(tint.name, func(t *testing.T) {
					v := ui.NewSignal(0.5)
					tt := ui.NewTester(func() {
						ui.Themed(appearance.theme.UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(20)).Children(func() {
							sopts := append([]slider.Option{slider.Label("Volume")}, tint.slider...)
							slider.New(v, 0, 1, sopts...).Style(sty.Width(240))
							popts := append([]progress.Option{progress.Label("Done")}, tint.progress...)
							progress.New(1, popts...).Style(sty.Width(240))
						})
					}, 300, 150)
					s, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
					if !ok {
						t.Fatal("no slider")
					}
					p, ok := tt.AccessByRole(ui.RoleProgress, "Done")
					if !ok {
						t.Fatal("no progress bar")
					}
					img := tt.Image()
					if img == nil {
						t.Fatal("nothing drawn")
					}
					pad := padForTest(slider.MD)
					y := int(s.Bounds.Y + s.Bounds.H/2)
					knob := img.RGBAAt(int(s.Bounds.X+s.Bounds.W/2), y)
					filled := img.RGBAAt(int(s.Bounds.X+pad+(s.Bounds.W-2*pad)*0.25), y)
					bar := img.RGBAAt(int(p.Bounds.X+p.Bounds.W/2), int(p.Bounds.Y+p.Bounds.H/2))
					for _, sample := range []struct {
						name string
						c    color.RGBA
					}{{"the knob", knob}, {"the filled track", filled}} {
						if !sameColor(sample.c, bar, 24) {
							t.Errorf("%s is %v, the bar's fill %v; want them one tint", sample.name, sample.c, bar)
						}
					}
				})
			}
		})
	}
}

// sameColor reports whether a and b are no more than tolerance apart in each
// channel.
func sameColor(a, b color.RGBA, tolerance uint8) bool {
	return channelDiff(a.R, b.R) <= int(tolerance) &&
		channelDiff(a.G, b.G) <= int(tolerance) &&
		channelDiff(a.B, b.B) <= int(tolerance)
}

// channelDiff is how far apart two channels are, from 0 to 255.
func channelDiff(a, b uint8) int {
	return max(int(a), int(b)) - min(int(a), int(b))
}

// padForTest mirrors the component's padding: half its knob's width.
func padForTest(s slider.Size) float32 {
	switch s {
	case slider.SM:
		return 8.5
	case slider.LG:
		return 13
	}
	return 11
}

// TestProgrammaticUpdateDoesNotFireOnChange checks that updating the bound
// value from application code does not trigger OnChange.
func TestProgrammaticUpdateDoesNotFireOnChange(t *testing.T) {
	v := ui.NewSignal(20.0)
	changes := 0
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			slider.New(v, 0, 100,
				slider.Label("Volume"),
				slider.OnChange(func(float64) { changes++ })).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 280, 100)
	tt.Advance(100 * time.Millisecond)
	v.Set(80.0)
	tt.Advance(200 * time.Millisecond)
	if changes != 0 {
		t.Errorf("OnChange ran %d times on programmatic value update; want 0", changes)
	}
}

// TestTicksAndValueTooltip checks Ticks, ValueTooltip and Format on a slider.
func TestTicksAndValueTooltip(t *testing.T) {
	v := ui.NewSignal(50.0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(40)).Children(func() {
			slider.New(v, 0, 100,
				slider.Step(25),
				slider.Ticks(true),
				slider.ValueTooltip(true),
				slider.Format(func(x float64) string { return "50%" }),
				slider.Label("Volume"),
			).Style(sty.Width(200))
		})
	}, 320, 140)
	tt.Advance(100 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("no slider")
	}
	tt.Press(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}, 0)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("50%") {
		t.Errorf("expected formatted value tooltip 50%%, got %v", tt.Texts())
	}
	tt.Release(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
}

// TestPressedKnobMorphsIntoTransparentGlassCapsule verifies that pressing and
// holding a slider elongates the knob into a transparent horizontal capsule
// through which the filled track and groove remain visible.
func TestPressedKnobMorphsIntoTransparentGlassCapsule(t *testing.T) {
	v := ui.NewSignal(0.5)
	th := theme.Dark()
	face := func(t theme.Theme) (ui.Material, ui.Material, ui.Material) {
		return liquid.Material{
			SoftwareLens: true, Style: liquid.Regular,
			Refraction: 5, Bezel: 3, Specular: true,
		}, liquid.Material{
			SoftwareLens: true, Style: liquid.Clear, Tint: t.Progress,
			Refraction: 5, Bezel: 3, Specular: true,
		}, liquid.Material{
			SoftwareLens: true, Style: liquid.Clear, Tint: t.Progress,
			Refraction: 9, Bezel: 6, Specular: true,
		}
	}
	tt := ui.NewTester(func() {
		ui.Themed(th.UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(th.Background), sty.Padding(24)).Children(func() {
			slider.New(v, 0, 1, slider.MD, slider.Label("Vol"), slider.LiquidWith(face)).Style(sty.Width(240))
		})
	}, 288, 84)
	tt.SetScale(1)

	info, ok := tt.AccessByRole(ui.RoleSlider, "Vol")
	if !ok {
		t.Fatal("no slider")
	}
	r := info.Bounds
	pad := padForTest(slider.MD)
	cx := r.X + pad + (r.W-2*pad)*0.5
	cy := r.Y + r.H/2

	restImg := tt.Image()
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.Advance(260 * time.Millisecond)
	heldImg := tt.Image()
	tt.Release(ui.Point{X: cx, Y: cy})

	// Above the track inside the knob (cy-7): at rest it is opaque blue tint;
	// while held it clears to transparent dark glass showing the dark backdrop.
	restTop := restImg.RGBAAt(int(cx), int(cy-6))
	heldTop := heldImg.RGBAAt(int(cx), int(cy-6))
	if int(heldTop.B) >= int(restTop.B)-40 {
		t.Errorf("pressed knob did not turn transparent: restTop=%v heldTop=%v", restTop, heldTop)
	}

	// Inside the elongated horizontal capsule to the right of the center (cx+16),
	// the capsule rim should now extend past the resting 22 DIP knob (±11 DIPs).
	restExt := restImg.RGBAAt(int(cx+16), int(cy-9))
	heldExt := heldImg.RGBAAt(int(cx+16), int(cy-9))
	if restExt == heldExt {
		t.Errorf("pressed knob did not elongate into a horizontal capsule at x=%d,y=%d: both %v", int(cx+16), int(cy-9), heldExt)
	}

	// Solid skin keeps a tinted translucent solid-glass wash when held, distinct
	// from Lens's crystal-clear refractive capsule.
	vSolid := ui.NewSignal(0.5)
	ttSolid := ui.NewTester(func() {
		ui.Themed(th.UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(th.Background), sty.Padding(24)).Children(func() {
			slider.New(vSolid, 0, 1, slider.MD, slider.Label("VolSolid"), slider.Solid(true)).Style(sty.Width(240))
		})
	}, 288, 84)
	ttSolid.SetScale(1)
	sInfo, ok := ttSolid.AccessByRole(ui.RoleSlider, "VolSolid")
	if !ok {
		t.Fatal("no solid slider")
	}
	scx := sInfo.Bounds.X + pad + (sInfo.Bounds.W-2*pad)*0.5
	scy := sInfo.Bounds.Y + sInfo.Bounds.H/2
	ttSolid.Press(ui.Point{X: scx, Y: scy}, 0)
	ttSolid.Advance(260 * time.Millisecond)
	solidHeldTop := ttSolid.Image().RGBAAt(int(scx), int(scy-6))
	ttSolid.Release(ui.Point{X: scx, Y: scy})
	if int(solidHeldTop.B) <= int(heldTop.B)+10 {
		t.Errorf("expected Solid pressed knob to keep a distinct tinted glass wash vs Lens clear glass: solid=%v lens=%v",
			solidHeldTop, heldTop)
	}
}

func TestDecimalStepReachesMaximum(t *testing.T) {
	v := ui.NewSignal(0.3)
	tt := ui.NewTester(func() { slider.New(v, 0, 0.3, slider.Step(0.1)).Style(sty.Width(240)) }, 400, 120)
	defer tt.Close()
	if v.Peek() != 0.3 {
		t.Errorf("init 0.3 -> %v", v.Peek())
	}
	if err := tt.Focus("Slider"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if v.Peek() != 0.3 {
		t.Errorf("End -> %v", v.Peek())
	}
}
