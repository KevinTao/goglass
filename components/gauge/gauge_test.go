package gauge_test

import (
	"bytes"
	"image"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/gauge"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

func TestGaugeSkinsAndReadouts(t *testing.T) {
	speed, revs, fuel, load := 128.0, 4.6, 72.0, 64.0

	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(12)).Children(func() {
			gauge.New(ui.NewSignal(speed), 0, 240,
				gauge.Title("Solid Speed"),
				gauge.Description("Kilometres per hour"),
				gauge.Caption("SPEED"),
				gauge.Unit("km/h"),
				gauge.Zones(
					gauge.Zone{From: 0, To: 160, Color: sty.Oklch(0.62, 0.15, 160)},
					gauge.Zone{From: 160, To: 200, Color: sty.Oklch(0.72, 0.15, 70)},
					gauge.Zone{From: 200, To: 240, Color: sty.Oklch(0.60, 0.20, 25)},
				),
				gauge.Solid(true),
			)
			gauge.New(ui.NewSignal(revs), 0, 8,
				gauge.Title("Liquid Revs"),
				gauge.Caption("RPM"),
				gauge.Unit("×1000"),
				gauge.Redline(6.5),
				gauge.Liquid(true),
			)
			gauge.New(ui.NewSignal(fuel), 0, 100,
				gauge.Title("Lens Fuel"),
				gauge.Unit("%"),
				gauge.Ticks(5),
				gauge.MinorTicks(3),
				gauge.Lens(true),
			)
			gauge.New(ui.NewSignal(load), 0, 100,
				gauge.Title("Custom Load"),
				gauge.Progress(true),
				gauge.Tint(sty.Oklch(0.63, 0.19, 255)),
				gauge.LiquidWith(liquid.Material{Style: liquid.Regular, SoftwareLens: true}),
			)
		})
	}, 620, 1240)

	for _, want := range []string{"Solid Speed", "Kilometres per hour", "Liquid Revs", "Lens Fuel", "Custom Load"} {
		if !tt.HasText(want) {
			t.Fatalf("expected %q in %v", want, tt.Texts())
		}
	}
	if tt.Image() == nil {
		t.Fatal("the gauge drew nothing")
	}
}

func TestGaugeEmptyAndBounds(t *testing.T) {
	var held gauge.Gauge
	tt := ui.NewTester(func() {

		held = gauge.New(nil, 0, 100)
		v := 250.0
		gauge.New(ui.NewSignal(v), 0, 100,
			gauge.Title("Clamped"),
			gauge.Unit("%"),
			gauge.Animated(false),
		)
		same := 5.0
		gauge.New(ui.NewSignal(same), 5, 5, gauge.Title("One Value"), gauge.Animated(false))
		nan := math.NaN()
		gauge.New(ui.NewSignal(nan), 0, 1, gauge.Title("Not a Number"), gauge.Animated(false))
		half := 21.5
		gauge.New(ui.NewSignal(half), -10, 40,
			gauge.Title("Half Dial"),
			gauge.Angles(180, 180),
			gauge.Ticks(6),
			gauge.Readout(false),
			gauge.Animated(false),
		)
	}, 480, 1100)

	if held.Valid() {
		t.Error("a gauge without a value should be invalid")
	}
	info, ok := tt.AccessByRole(ui.RoleProgress, "Clamped")
	if !ok {
		t.Fatal("no accessible gauge named Clamped")
	}
	if info.Now != 100 {
		t.Errorf("the clamped gauge reads %v; want 100", info.Now)
	}
	if info.Value != "100 %" {
		t.Errorf("the accessible value is %q; want %q", info.Value, "100 %")
	}
	if _, ok := tt.AccessByRole(ui.RoleProgress, "One Value"); !ok {
		t.Error("a gauge whose bounds are equal did not build")
	}
	if !tt.HasText("Not a Number") {
		t.Error("a gauge of a NaN value did not build")
	}
	if info, ok := tt.AccessByRole(ui.RoleProgress, "Not a Number"); !ok || info.Now != 0 {
		t.Errorf("the NaN gauge reads %+v; want 0", info)
	}
	if _, ok := tt.AccessByRole(ui.RoleProgress, "Half Dial"); !ok {
		t.Error("a half dial did not build")
	}
}

func TestGaugeKeyboard(t *testing.T) {
	value := ui.NewSignal(float64(40.0))
	changes := []float64{}
	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			gauge.New(value, 0, 100,
				gauge.Title("Speed"),
				gauge.Interactive(true),
				gauge.Step(2),
				gauge.Animated(false),
				gauge.Height(300),
				gauge.OnChange(func(v float64) { changes = append(changes, v) }),
			)
		})
	}, 400, 400)

	info, ok := tt.AccessByRole(ui.RoleSlider, "Speed")
	if !ok {
		t.Fatal("no interactive gauge named Speed")
	}
	if !info.Focusable || info.Step != 2 || info.Min != 0 || info.Max != 100 || info.Now != 40 {
		t.Fatalf("the slider reads %+v", info)
	}

	// A click on the hub gives the gauge the focus and no value.
	r := info.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if value.Get() != 40 {
		t.Fatalf("a click on the hub set %v; want 40", value.Get())
	}
	if !tt.Focused("Speed") {
		t.Fatal("the gauge did not take the focus")
	}

	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if value.Get() != 100 {
		t.Errorf("End left %v; want 100", value.Get())
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if value.Get() != 0 {
		t.Errorf("Home left %v; want 0", value.Get())
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if value.Get() != 2 {
		t.Errorf("Right left %v; want 2", value.Get())
	}
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Frame()
	if value.Get() != 22 {
		t.Errorf("Shift+Right left %v; want 22", value.Get())
	}
	tt.Key(0, ui.KeyPageUp)
	tt.Frame()
	if value.Get() != 42 {
		t.Errorf("PageUp left %v; want 42", value.Get())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if value.Get() != 40 {
		t.Errorf("Left left %v; want 40", value.Get())
	}
	if len(changes) == 0 || changes[len(changes)-1] != 40 {
		t.Errorf("OnChange reported %v; want the last value 40", changes)
	}
}

func TestGaugePointer(t *testing.T) {
	value := ui.NewSignal(float64(50.0))
	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			gauge.New(value, 0, 100,
				gauge.Name("Dial"),
				gauge.Frameless(true),
				gauge.Interactive(true),
				gauge.Animated(false),
				gauge.Height(400),
			)
		})
	}, 420, 420)

	info, ok := tt.AccessByRole(ui.RoleSlider, "Dial")
	if !ok {
		t.Fatal("no interactive gauge named Dial")
	}
	r := info.Bounds
	cx, cy := r.X+r.W/2, r.Y+r.H/2

	// Three o'clock is 5/6 of a 270-degree sweep from 135 degrees.
	tt.ClickAt(ui.Point{X: cx + r.W*0.36, Y: cy})
	tt.Frame()
	if math.Abs(value.Get()-83.33) > 2 {
		t.Errorf("a click at three o'clock set %v; want about 83.3", value.Get())
	}

	// Twelve o'clock is the middle of the sweep.
	tt.ClickAt(ui.Point{X: cx, Y: cy - r.H*0.36})
	tt.Frame()
	if math.Abs(value.Get()-50) > 2 {
		t.Errorf("a click at twelve o'clock set %v; want about 50", value.Get())
	}

	// The opening below the scale takes no value.
	before := value.Get()
	tt.ClickAt(ui.Point{X: cx, Y: cy + r.H*0.30})
	tt.Frame()
	if value.Get() != before {
		t.Errorf("a click in the opening set %v; want %v", value.Get(), before)
	}

	// A drag round the dial sets the value as it goes.
	tt.Press(ui.Point{X: cx, Y: cy - r.H*0.30}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: cx + r.W*0.30, Y: cy})
	tt.Frame()
	tt.Release(ui.Point{X: cx + r.W*0.30, Y: cy})
	tt.Frame()
	if math.Abs(value.Get()-83.33) > 3 {
		t.Errorf("a drag from twelve to three o'clock set %v; want about 83.3", value.Get())
	}

	// A disabled gauge takes neither the pointer nor the keys.
	locked := ui.NewSignal(float64(40.0))
	tt3 := ui.NewTester(func() {

		gauge.New(locked, 0, 100,
			gauge.Name("Locked"),
			gauge.Frameless(true),
			gauge.Interactive(true),
			gauge.Disabled(true),
			gauge.Animated(false),
			gauge.Height(360),
		)
	}, 380, 380)
	info3, ok := tt3.AccessByRole(ui.RoleSlider, "Locked")
	if !ok || !info3.Disabled {
		t.Fatalf("the disabled gauge reads %+v", info3)
	}
	r3 := info3.Bounds
	tt3.ClickAt(ui.Point{X: r3.X + r3.W/2 + r3.W*0.36, Y: r3.Y + r3.H/2})
	tt3.Frame()
	if locked.Get() != 40 {
		t.Errorf("a disabled gauge set %v; want 40", locked.Get())
	}

	// A gauge that only reads takes no pointer.
	readonly := ui.NewSignal(float64(20.0))
	tt2 := ui.NewTester(func() {

		gauge.New(readonly, 0, 100, gauge.Name("Read Only"), gauge.Frameless(true), gauge.Height(360))
	}, 380, 380)
	info2, ok := tt2.AccessByRole(ui.RoleProgress, "Read Only")
	if !ok {
		t.Fatal("no reading gauge named Read Only")
	}
	r2 := info2.Bounds
	tt2.ClickAt(ui.Point{X: r2.X + r2.W/2 + r2.W*0.36, Y: r2.Y + r2.H/2})
	tt2.Frame()
	if readonly.Get() != 20 {
		t.Errorf("a gauge that only reads set %v; want 20", readonly.Get())
	}
}

func TestGaugePointerFeedbackFollowsTrack(t *testing.T) {
	for _, style := range []gauge.Style{gauge.Classic, gauge.Arc} {
		t.Run(style.String(), func(t *testing.T) {
			value := ui.NewSignal(float64(50.0))
			tt := ui.NewTester(func() {

				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(18, 22, 34))).Children(func() {
					gauge.New(value, 0, 100, style, gauge.Frameless(true), gauge.Interactive(true),
						gauge.Name("Dial"), gauge.Step(5), gauge.Height(240))
				})
			}, 240, 240)
			tt.SetScale(1)
			tt.Advance(time.Second)
			info, ok := tt.AccessByRole(ui.RoleSlider, "Dial")
			if !ok {
				t.Fatal("missing interactive dial")
			}
			r := info.Bounds
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			x, y := int(cx), int(cy)
			// Sample the track at twelve and three o'clock, outside the readout.
			top := image.Rect(x-8, y-104, x+9, y-75)
			right := image.Rect(x+75, y-8, x+104, y+9)
			difference := func(a, b *image.RGBA, area image.Rectangle) int {
				total := 0
				for y := area.Min.Y; y < area.Max.Y; y++ {
					for x := area.Min.X; x < area.Max.X; x++ {
						a, b := a.RGBAAt(x, y), b.RGBAAt(x, y)
						total += absInt(int(a.R)-int(b.R)) + absInt(int(a.G)-int(b.G)) + absInt(int(a.B)-int(b.B))
					}
				}
				return total
			}

			idle := tt.Image()
			topY := cy - r.H*0.35
			tt.MoveTo(ui.Point{X: cx, Y: topY})
			tt.Advance(200 * time.Millisecond)
			hover := tt.Image()
			if difference(idle, hover, top) < 250 || value.Get() != 50 {
				t.Fatalf("hover should highlight the track without committing a value, got value %v", value.Get())
			}
			tt.Press(ui.Point{X: cx, Y: topY}, 0)
			tt.Advance(220 * time.Millisecond)
			if difference(hover, tt.Image(), top) < 150 || value.Get() != 50 {
				t.Errorf("pressing the current value should change the highlight, got value %v", value.Get())
			}
			tt.Release(ui.Point{X: cx, Y: topY})
			tt.Advance(250 * time.Millisecond)
			if diff := difference(hover, tt.Image(), top); diff > 160 {
				t.Errorf("release should restore hover feedback, got pixel difference %d", diff)
			}

			tt.MoveTo(ui.Point{X: cx + r.W*0.35, Y: cy})
			tt.Advance(200 * time.Millisecond)
			moved := tt.Image()
			if difference(idle, moved, right) < 250 || difference(idle, moved, top) > 50 || value.Get() != 50 {
				t.Errorf("highlight should follow the pointer along the track, got value %v", value.Get())
			}
			tt.MoveTo(ui.Point{X: cx, Y: cy + r.H*0.35})
			tt.Advance(200 * time.Millisecond)
			if difference(idle, tt.Image(), right) > 50 || value.Get() != 50 {
				t.Errorf("the gap in the scale should let the highlight fade, got value %v", value.Get())
			}

			tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
			tt.Frame()
			idle = tt.Image()
			tt.MoveTo(ui.Point{X: cx + r.W*0.35, Y: cy})
			tt.Frame()
			if difference(idle, tt.Image(), right) < 80 || value.Get() != 50 {
				t.Errorf("the compact cue should appear immediately with reduced motion and transparency, got value %v", value.Get())
			}
		})
	}
}

func absInt(n int) int {
	return max(n, -n)
}

func TestGaugeChanged(t *testing.T) {
	value := ui.NewSignal(float64(50.0))
	changed := false
	tt := ui.NewTester(func() {

		g := gauge.New(value, 0, 100,
			gauge.Name("Changed Dial"),
			gauge.Frameless(true),
			gauge.Interactive(true),
			gauge.Animated(false),
			gauge.Height(360),
		)
		g.OnChange(func() { changed = true })
	}, 380, 380)

	info, ok := tt.AccessByRole(ui.RoleSlider, "Changed Dial")
	if !ok {
		t.Fatal("no interactive gauge named Changed Dial")
	}
	changed = false
	r := info.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2 + r.W*0.36, Y: r.Y + r.H/2})
	tt.Frame()
	if !changed {
		t.Error("Changed did not report the value the pointer chose")
	}
	if math.Abs(value.Get()-83.33) > 2 {
		t.Errorf("a click at three o'clock set %v; want about 83.3", value.Get())
	}

	changed = false
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if !changed {
		t.Error("Changed did not report the value a key chose")
	}
	if value.Get() != 100 {
		t.Errorf("End left %v; want 100", value.Get())
	}
}

func TestGaugeReduceTransparency(t *testing.T) {
	for _, skin := range []struct {
		name string
		opt  gauge.Option
	}{
		{"solid", gauge.Solid(true)},
		{"liquid", gauge.Liquid(true)},
		{"lens", gauge.Lens(true)},
	} {
		value := ui.NewSignal(float64(128.0))
		tt := ui.NewTester(func() {

			gauge.New(value, 0, 240,
				gauge.Name("Opaque Dial"),
				gauge.Frameless(true),
				gauge.Animated(false),
				gauge.Height(400),
				gauge.Zones(
					gauge.Zone{From: 0, To: 160, Color: sty.Oklch(0.56, 0.16, 158)},
					gauge.Zone{From: 160, To: 240, Color: sty.Oklch(0.54, 0.22, 25)},
				),
				skin.opt,
			)
		}, 420, 420)
		defer tt.Close()
		for _, prefs := range []ui.Preferences{{ReduceTransparency: true}, {HighContrast: true}} {
			tt.SetPreferences(prefs)
			tt.Frame()

			info, ok := tt.AccessByRole(ui.RoleProgress, "Opaque Dial")
			if !ok {
				t.Fatalf("%s: no gauge", skin.name)
			}
			r := info.Bounds
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			radius := min(r.W, r.H)/2 - 4
			bandW := max(7, min(16, radius*0.095))
			bandOuter := radius - max(9, min(21, radius*0.13))
			bandInner := bandOuter - bandW
			bandMid := (bandOuter + bandInner) / 2
			img := tt.Image()
			if img == nil {
				t.Fatalf("%s: no image", skin.name)
			}
			// The upper left of the band is green, away from the needle at the top.
			x := cx + bandMid*float32(math.Cos(225*math.Pi/180))
			y := cy + bandMid*float32(math.Sin(225*math.Pi/180))
			red, green, blue, _ := img.At(int(x), int(y)).RGBA()
			if green < 0x6000 || green <= red || green <= blue {
				t.Errorf("%s: the zone under the opaque cover at (%.0f, %.0f) reads r=%d g=%d b=%d; want its green",
					skin.name, x, y, red>>8, green>>8, blue>>8)
			}
		}
	}
}

func TestGaugeProgressCanBeHidden(t *testing.T) {
	value, show := 80.0, ui.NewSignal(true)
	tt := ui.NewTester(func() {

		ui.Dynamic(func() {
			gauge.New(ui.NewSignal(value), 0, 100,
				gauge.Frameless(true), gauge.Height(300), gauge.Animated(false),
				gauge.Readout(false), gauge.Ticks(0), gauge.Tint(sty.RGB(32, 100, 240)),
				gauge.Progress(show.Get()),
			)
		})
	}, 300, 300)

	blueContrast := func() int {
		// The groove at 225° falls inside the progress arc, away from the needle.
		const sample = 64
		red, _, blue, _ := tt.Image().At(sample, sample).RGBA()
		return int(blue) - int(red)
	}
	active := blueContrast()
	show.Set(false)
	tt.Frame()
	if hidden := blueContrast(); active-hidden < 0x4000 {
		t.Errorf("Progress(false) should remove the blue fill, got contrast %d with it on and %d with it off", active, hidden)
	}
}

func TestGaugeTicksFollowTheDialRadius(t *testing.T) {
	const size = 400
	value, ticks := 50.0, ui.NewSignal(0)
	tt := ui.NewTester(func() {

		ui.Dynamic(func() {
			gauge.New(ui.NewSignal(value), 0, 100,
				gauge.Frameless(true), gauge.Height(size), gauge.Animated(false),
				gauge.Angles(210, 120), gauge.Ticks(ticks.Get()), gauge.MinorTicks(1),
				gauge.TickLabels(false), gauge.Progress(false),
			)
		})
	}, size, size)
	tt.SetScale(2)
	withoutTicks := tt.Image()
	ticks.Set(3)
	tt.Frame()
	withTicks := tt.Image()

	radius := float64(size)/2 - 4
	bandInner := radius - min(21, radius*0.13) - min(16, radius*0.095)
	for _, mark := range []struct {
		angle, depth float64
	}{
		{210, 9}, {240, 5}, {300, 5}, {330, 9},
	} {
		// Sample inside the mark at a diagonal angle, where an axis-aligned
		// stroke would miss the radial line.
		angle := mark.angle * math.Pi / 180
		r := bandInner - mark.depth
		x := int(math.Floor(size + 2*r*math.Cos(angle)))
		y := int(math.Floor(size + 2*r*math.Sin(angle)))
		if withTicks.RGBAAt(x, y) == withoutTicks.RGBAAt(x, y) {
			t.Errorf("missing radial tick at %g° (pixel %d,%d)", mark.angle, x, y)
		}
	}
}

func TestGaugeReduceMotion(t *testing.T) {
	value := ui.NewSignal(float64(66.0))
	tt := ui.NewTesterWith(func() {

		gauge.New(value, 0, 100,
			gauge.Title("Still"),
			gauge.Interactive(true),
			gauge.Animated(true),
		)
	}, 420, 420, ui.TesterOptions{})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if tt.Image() == nil {
		t.Fatal("the gauge drew nothing with Reduce Motion")
	}
	if info, ok := tt.AccessByRole(ui.RoleSlider, "Still"); ok {
		r := info.Bounds
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Frame()
	} else {
		t.Fatal("no interactive gauge named Still")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if value.Get() != 100 {
		t.Errorf("End with Reduce Motion left %v; want 100", value.Get())
	}
}

func TestGaugeArcSkinsAndOptions(t *testing.T) {
	if got := gauge.Classic.String(); got != "Classic" {
		t.Errorf("Classic.String() = %q; want Classic", got)
	}
	if got := gauge.Arc.String(); got != "Arc" {
		t.Errorf("Arc.String() = %q; want Arc", got)
	}

	low, mid, critical, custom := 29.0, 51.0, 70.0, 82.0
	for _, tc := range []struct {
		name string
		th   theme.Theme
	}{
		{"light", theme.Light()},
		{"dark", theme.Dark()},
	} {
		tt := ui.NewTester(func() {

			ui.Themed(tc.th.UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
				ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(16)).Children(func() {
					ui.Column().Style(sty.Width(180)).Children(func() {
						gauge.New(ui.NewSignal(low), 0, 100,
							gauge.Arc,
							gauge.Label("Low"),
							gauge.Tint(sty.Oklch(0.75, 0.15, 220)),
							gauge.Solid(true),
							gauge.Height(180),
							gauge.Animated(false),
						)
					})
					ui.Column().Style(sty.Width(180)).Children(func() {
						gauge.New(ui.NewSignal(mid), 0, 100,
							gauge.Arc,
							gauge.Label("Mid"),
							gauge.Tint(sty.Oklch(0.76, 0.16, 75)),
							gauge.Liquid(true),
							gauge.Height(180),
							gauge.Animated(false),
						)
					})
					ui.Column().Style(sty.Width(180)).Children(func() {
						gauge.New(ui.NewSignal(critical), 0, 100,
							gauge.Arc,
							gauge.Label("Critical"),
							gauge.Tint(sty.Oklch(0.64, 0.23, 25)),
							gauge.Lens(true),
							gauge.Height(180),
							gauge.Animated(false),
						)
					})
					ui.Column().Style(sty.Width(180)).Children(func() {
						gauge.New(ui.NewSignal(custom), 0, 100,
							gauge.Arc,
							gauge.Caption("RISK"),
							gauge.Label("Peak"),
							gauge.Needle(true),
							gauge.Glow(false),
							gauge.BezelTicks(false),
							gauge.LiquidWith(liquid.Material{Style: liquid.Regular, SoftwareLens: true}),
							gauge.Height(180),
							gauge.Animated(false),
						)
					})
				})
			})
		}, 820, 240)

		if tt.Image() == nil {
			t.Fatalf("%s: arc gauges drew nothing", tc.name)
		}
		for _, want := range []string{"Low", "Mid", "Critical", "Peak"} {
			if _, ok := tt.AccessByRole(ui.RoleProgress, want); !ok {
				t.Errorf("%s: missing accessible arc gauge %q", tc.name, want)
			}
		}
	}
}

func TestGaugeArcInteractiveAndReducePreferences(t *testing.T) {
	value := ui.NewSignal(float64(30.0))
	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			gauge.New(value, 0, 100,
				gauge.Arc,
				gauge.Label("Risk"),
				gauge.Interactive(true),
				gauge.Step(5),
				gauge.Tint(sty.Oklch(0.64, 0.23, 25)),
				gauge.Lens(true),
				gauge.Height(260),
				gauge.Animated(true),
			)
		})
	}, 320, 320)

	tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
	tt.Frame()
	if tt.Image() == nil {
		t.Fatal("arc gauge drew nothing under ReduceMotion + ReduceTransparency")
	}

	info, ok := tt.AccessByRole(ui.RoleSlider, "Risk")
	if !ok {
		t.Fatal("missing interactive arc gauge named Risk")
	}
	r := info.Bounds
	// Click center to focus without changing value, then use keyboard.
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if value.Get() != 35 {
		t.Errorf("Right on Arc gauge left %v; want 35", value.Get())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if value.Get() != 100 {
		t.Errorf("End on Arc gauge left %v; want 100", value.Get())
	}
}

func TestGaugeArcReduceTransparencyOpaqueDisc(t *testing.T) {
	measure := func(bg sty.Color) (uint8, uint8, uint8) {
		v := 70.0
		tt := ui.NewTester(func() {

			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(bg)).Children(func() {
				gauge.New(ui.NewSignal(v), 0, 100,
					gauge.Arc,
					gauge.Label("Critical"),
					gauge.Readout(false),
					gauge.Tint(sty.Oklch(0.64, 0.23, 25)),
					gauge.Lens(true),
					gauge.Height(220),
					gauge.Animated(false),
				)
			})
		}, 240, 240)
		tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
		tt.Frame()
		c := tt.Image().RGBAAt(120, 120)
		return c.R, c.G, c.B
	}
	r1, g1, b1 := measure(sty.RGB(255, 0, 0))
	r2, g2, b2 := measure(sty.RGB(0, 0, 255))
	if r1 != r2 || g1 != g2 || b1 != b2 {
		t.Errorf("ReduceTransparency Arc disc leaked background: red-bg=(%d,%d,%d) blue-bg=(%d,%d,%d)",
			r1, g1, b1, r2, g2, b2)
	}
}

func TestGaugeLightEffects(t *testing.T) {
	effects := []gauge.LightEffect{
		gauge.LightNone,
		gauge.LightGlow,
		gauge.LightSweep,
		gauge.LightPointer,
		gauge.LightIridescent,
		gauge.LightSpecular,
	}
	for _, eff := range effects {
		t.Run(eff.String(), func(t *testing.T) {
			v := 68.0
			tt := ui.NewTester(func() {

				ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(12)).Children(func() {
					gauge.New(ui.NewSignal(v), 0, 100,
						gauge.Arc,
						gauge.Label(eff.String()),
						gauge.Light(eff),
						gauge.LightIntensity(1.1),
						gauge.Height(160),
						gauge.Animated(true),
					).Style(sty.Width(170))
					gauge.New(ui.NewSignal(v), 0, 100,
						gauge.Title("Classic"),
						gauge.Progress(true),
						eff,
						gauge.Height(160),
						gauge.Animated(true),
					).Style(sty.Width(200))
				})
			}, 420, 240)
			if eff == gauge.LightPointer {
				tt.MoveTo(ui.Point{X: 95, Y: 80})
			}
			tt.Frame()
			if !tt.HasText(eff.String()) || tt.Image() == nil {
				t.Fatalf("gauge with light %s drew nothing", eff)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
			tt.Frame()
		})
	}
}

func TestCaptionAloneRepaintsGauge(t *testing.T) {
	render := func(init, target string) []byte {
		caption := ui.NewSignal(init)
		tt := ui.NewTester(func() {
			gauge.New(ui.NewSignal(43.0), 0, 100, gauge.Frameless(true), gauge.Animated(false), gauge.Caption(caption))
		}, 420, 360)
		defer tt.Close()
		tt.Advance(time.Second)
		caption.Set(target)
		tt.Frame()
		return bytes.Clone(tt.Image().Pix)
	}
	a := render("BEFORE", "BEFORE")
	b := render("BEFORE", "AFTER")
	c := render("AFTER", "AFTER")
	if bytes.Equal(a, c) {
		t.Fatal("test cannot distinguish initial captions")
	}
	if !bytes.Equal(b, c) {
		t.Errorf("updated caption differs from fresh AFTER, identical to BEFORE=%v", bytes.Equal(a, b))
	}
}

func TestSteppedKeyboardPrecision(t *testing.T) {
	for _, tc := range []struct {
		hi, step, want float64
		key            ui.Key
	}{{.3, .1, .3, ui.KeyEnd}, {1000000, 1, 1, ui.KeyRight}} {
		v := ui.NewSignal(0.0)
		tt := ui.NewTester(func() { gauge.New(v, 0, tc.hi, gauge.Step(tc.step), gauge.Name("Gauge"), gauge.Interactive(true)) }, 400, 400)
		defer tt.Close()
		if err := tt.Focus("Gauge"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, tc.key)
		tt.Frame()
		if v.Peek() != tc.want {
			t.Errorf("hi=%v step=%v want=%v got %v", tc.hi, tc.step, tc.want, v.Peek())
		}
	}
}

func TestEnableAfterMount(t *testing.T) {
	off := ui.NewSignal(true)
	v := ui.NewSignal(10.0)
	tt := ui.NewTester(func() {
		gauge.New(v, 0, 100, gauge.Name("Gauge"), gauge.Interactive(true), gauge.Disabled(off), gauge.Step(1))
	}, 400, 400)
	defer tt.Close()
	off.Set(false)
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleSlider, "Gauge")
	if !ok || a.Disabled {
		t.Fatal("still disabled")
	}
	if err := tt.Focus("Gauge"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if v.Peek() != 11 {
		t.Errorf("enabled=%v value=%v", !a.Disabled, v.Peek())
	}
}
