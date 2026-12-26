package toggle_test

import (
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/theme"
)

func TestHoverFramesOnlyRepaint(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Padding(20)).Children(func() {
			toggle.New(on, toggle.Label("Wi-Fi"))
		})
	}, 200, 100)
	defer tt.Close()

	sw, ok := tt.AccessByRole(ui.RoleSwitch, "Wi-Fi")
	if !ok {
		t.Fatal("missing switch")
	}
	// The tester freezes time within a flush. A second effect that reads
	// and retargets the animation can loop on a live clock but looks like
	// just one extra binding here. Only the paint effect should run.
	checkFrame := func() {
		t.Helper()
		before := tt.Stats().Bindings
		tt.Frame()
		if n := tt.Stats().Bindings - before; n != 1 {
			t.Fatalf("hover frame ran %d bindings, want only the paint effect", n)
		}
	}
	tt.MoveTo(sw.Bounds.Center())
	checkFrame()
	tt.Advance(40 * time.Millisecond) // past the 50 ms dwell, while still swelling
	checkFrame()
	tt.MoveTo(ui.Point{})
	checkFrame()
	tt.MoveTo(sw.Bounds.Center()) // interrupt the fade-out
	checkFrame()
	tt.MoveTo(ui.Point{})
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 || on.Peek() {
		t.Fatal("hover should settle without toggling the switch or leaving work pending")
	}
}

func TestClickAndOnChange(t *testing.T) {
	on := ui.NewSignal(false)
	changes := 0
	last := false
	reported := false
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			sw := toggle.New(on, toggle.Label("Wi-Fi"), toggle.OnChange(func(v bool) {
				changes++
				last = v
			}))
			sw.OnChange(func() { reported = true })
		})
	}, 200, 100)

	info, ok := tt.AccessByRole(ui.RoleSwitch, "Wi-Fi")
	if !ok {
		t.Fatal("no switch named Wi-Fi")
	}
	if info.Checked {
		t.Error("switch should start unchecked")
	}

	if err := tt.Click("Wi-Fi"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !on.Peek() || !last || changes != 1 || !reported {
		t.Errorf("after click: on=%v last=%v changes=%d reported=%v; want true, true, 1, true", on.Peek(), last, changes, reported)
	}
	info, _ = tt.AccessByRole(ui.RoleSwitch, "Wi-Fi")
	if !info.Checked {
		t.Error("switch should read checked after click")
	}
}

func TestKeyboardToggle(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			toggle.New(on, toggle.Label("Bluetooth"))
		})
	}, 200, 100)

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Bluetooth") {
		t.Fatal("switch did not take keyboard focus")
	}
	tt.Key(0, ui.KeySpace)
	if !on.Peek() {
		t.Error("Space did not toggle switch on")
	}
	tt.Key(0, ui.KeySpace)
	if on.Peek() {
		t.Error("second Space did not toggle switch off")
	}
}

func TestDragToggle(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			toggle.New(on, toggle.Label("Airplane"))
		})
	}, 200, 100)
	info, ok := tt.AccessByRole(ui.RoleSwitch, "Airplane")
	if !ok {
		t.Fatal("no switch")
	}
	r := info.Bounds
	y := r.Y + r.H/2
	tt.Press(ui.Point{X: r.X + 8, Y: y}, 0)
	tt.Advance(40 * time.Millisecond)
	tt.MoveTo(ui.Point{X: r.X + r.W - 6, Y: y})
	tt.Advance(60 * time.Millisecond)
	tt.Release(ui.Point{X: r.X + r.W - 6, Y: y})
	tt.Advance(300 * time.Millisecond)
	if !on.Peek() {
		t.Error("dragging knob to right end did not turn switch on")
	}
}

func TestDisabled(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			toggle.New(on, toggle.Label("Locked"), toggle.Disabled(true))
		})
	}, 200, 100)
	info, ok := tt.AccessByRole(ui.RoleSwitch, "Locked")
	if !ok || !info.Disabled {
		t.Fatalf("expected disabled switch, got %+v, found=%v", info, ok)
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	if on.Peek() {
		t.Error("disabled switch should not toggle on click")
	}
}

func TestSizes(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(8)).Children(func() {
			for i, size := range toggle.Sizes {
				v := ui.NewSignal(true)
				name := []string{"SM", "MD", "LG"}[i]
				toggle.New(v, size, toggle.Label(name))
			}
		})
	}, 200, 160)
	for _, want := range []struct {
		name string
		w, h float32
	}{
		{"SM", 36, 20},
		{"MD", 44, 24},
		{"LG", 52, 28},
	} {
		info, ok := tt.AccessByRole(ui.RoleSwitch, want.name)
		if !ok {
			t.Fatalf("missing %s switch", want.name)
		}
		if math.Abs(float64(info.Bounds.W-want.w)) > 0.5 || math.Abs(float64(info.Bounds.H-want.h)) > 0.5 {
			t.Errorf("%s is %vx%v; want %vx%v", want.name, info.Bounds.W, info.Bounds.H, want.w, want.h)
		}
	}
}

func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []toggle.Option
	}{
		{"solid", []toggle.Option{toggle.Lens(true), toggle.Solid(true)}},
		{"liquid", []toggle.Option{toggle.Liquid(true)}},
		{"lens", []toggle.Option{toggle.Lens(true)}},
		{"custom", []toggle.Option{toggle.LiquidWith(func(t theme.Theme, on bool) (ui.Material, ui.Material) {
			return nil, nil
		})}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			on := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					opts := append([]toggle.Option{toggle.Label(tc.name)}, tc.opts...)
					toggle.New(on, opts...)
				})
			}, 200, 100)
			tt.Advance(200 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s switch drew nothing", tc.name)
			}
		})
	}
}

func TestProgrammaticUpdateDoesNotFireOnChange(t *testing.T) {
	on := ui.NewSignal(false)
	changes := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			toggle.New(on, toggle.Label("Sync"), toggle.OnChange(func(bool) { changes++ }))
		})
	}, 200, 100)
	on.Set(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if changes != 0 {
		t.Errorf("programmatic update fired OnChange %d times; want 0", changes)
	}
}

func TestKeyboardActivationAfterDragOutside(t *testing.T) {
	v := ui.NewSignal(false)
	tt := ui.NewTester(func() { ui.Row().Style(sty.Padding(30)).Children(func() { toggle.New(v, toggle.Label("Power")) }) }, 350, 160)
	defer tt.Close()
	tt.Advance(time.Second)
	a, ok := tt.AccessByRole(ui.RoleSwitch, "Power")
	if !ok {
		t.Fatal("no switch")
	}
	b := a.Bounds
	x := ui.Point{X: b.X + 8, Y: b.Y + b.H/2}
	y := ui.Point{X: b.X + b.W + 30, Y: x.Y}
	tt.Press(x, 0)
	tt.MoveTo(y)
	tt.Release(y)
	tt.Advance(time.Second)
	if !v.Peek() {
		t.Fatal("drag failed")
	}
	if err := tt.Focus("Power"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	if v.Peek() {
		t.Error("space after drag did not toggle off")
	}
}
