package toggle_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
	"github.com/kevintao/goglass/components/toggle"
)

func TestClickAndOnChange(t *testing.T) {
	on := false
	changes := 0
	last := false
	reported := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			sw := toggle.New(c, &on, toggle.Label("Wi-Fi"), toggle.OnChange(func(v bool) {
				changes++
				last = v
			}))
			reported = reported || sw.Changed()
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
	if !on || !last || changes != 1 || !reported {
		t.Errorf("after click: on=%v last=%v changes=%d reported=%v; want true, true, 1, true", on, last, changes, reported)
	}
	info, _ = tt.AccessByRole(ui.RoleSwitch, "Wi-Fi")
	if !info.Checked {
		t.Error("switch should read checked after click")
	}
}

func TestKeyboardToggle(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			toggle.New(c, &on, toggle.Label("Bluetooth"))
		})
	}, 200, 100)

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Bluetooth") {
		t.Fatal("switch did not take keyboard focus")
	}
	tt.Key(0, ui.KeySpace)
	if !on {
		t.Error("Space did not toggle switch on")
	}
	tt.Key(0, ui.KeySpace)
	if on {
		t.Error("second Space did not toggle switch off")
	}
}

func TestDragToggle(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			toggle.New(c, &on, toggle.Label("Airplane"))
		})
	}, 200, 100)
	info, ok := tt.AccessByRole(ui.RoleSwitch, "Airplane")
	if !ok {
		t.Fatal("no switch")
	}
	r := info.Bounds
	y := r.Y + r.H/2
	tt.Press(r.X+8, y)
	tt.Advance(40 * time.Millisecond)
	tt.Move(r.X+r.W-6, y)
	tt.Advance(60 * time.Millisecond)
	tt.Release(r.X+r.W-6, y)
	tt.Advance(300 * time.Millisecond)
	if !on {
		t.Error("dragging knob to right end did not turn switch on")
	}
}

func TestDisabled(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			toggle.New(c, &on, toggle.Label("Locked"), toggle.Disabled(true))
		})
	}, 200, 100)
	info, ok := tt.AccessByRole(ui.RoleSwitch, "Locked")
	if !ok || !info.Disabled {
		t.Fatalf("expected disabled switch, got %+v, found=%v", info, ok)
	}
	tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	if on {
		t.Error("disabled switch should not toggle on click")
	}
}

func TestSizes(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Gap(8).Children(func() {
			for i, size := range toggle.Sizes {
				v := true
				name := []string{"SM", "MD", "LG"}[i]
				toggle.New(c, &v, size, toggle.Label(name))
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
			on := true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Children(func() {
					opts := append([]toggle.Option{toggle.Label(tc.name)}, tc.opts...)
					toggle.New(c, &on, opts...)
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
	on := false
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			toggle.New(c, &on, toggle.Label("Sync"), toggle.OnChange(func(bool) { changes++ }))
		})
	}, 200, 100)
	on = true
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if changes != 0 {
		t.Errorf("programmatic update fired OnChange %d times; want 0", changes)
	}
}
