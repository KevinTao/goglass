package lifted_test

import (
	"bytes"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/slider"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/theme"
)

func TestKnobHighlight(t *testing.T) {
	for name, role := range map[string]ui.AccessRole{"slider": ui.RoleSlider, "toggle": ui.RoleSwitch} {
		t.Run(name, func(t *testing.T) {
			mode := ui.NewSignal(theme.HighlightDefault)
			skin := ui.NewSignal(theme.SkinLens)
			value, on := ui.NewSignal(0.), ui.NewSignal(false)
			tint := sty.RGB(210, 35, 60)
			calls := 0
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24), sty.Background(sty.RGB(130, 140, 150))).Children(func() {
					if role == ui.RoleSlider {
						slider.New(value, 0, 1, slider.Label("Control"), slider.Highlight(mode), slider.Skin(skin), slider.Tint(tint),
							slider.OnChange(func(float64) { calls++ })).Style(sty.Width(180))
					} else {
						toggle.New(on, toggle.Label("Control"), toggle.Skin(skin), toggle.Highlight(mode.Get), toggle.Tint(tint),
							toggle.OnChange(func(bool) { calls++ }))
					}
				})
			}, 240, 90)
			defer tt.Close()
			tt.SetScale(2)
			tt.Advance(time.Second)
			it, ok := tt.AccessByRole(role, "Control")
			if !ok {
				t.Fatal("missing control")
			}
			r := it.Bounds
			for _, dark := range []bool{false, true} {
				tt.SetDark(dark)
				for _, sk := range []theme.Skin{theme.SkinSolid, theme.SkinLiquid, theme.SkinLens} {
					skin.Set(sk)
					for end := range 2 {
						on.Set(end == 1)
						value.Set(float64(end))
						mode.Set(theme.HighlightDefault)
						tt.Advance(time.Second)
						original := tt.Image()
						made := tt.Stats().Made
						mode.Set(toggle.Flat)
						tt.Frame()
						flat := tt.Image()
						if bytes.Equal(original.Pix, flat.Pix) != (sk != theme.SkinSolid) {
							t.Fatalf("unexpected default for %v, dark=%t, end=%d", sk, dark, end)
						}
						// The MD thumb center is 11 DIP inside a slider, 13 inside a switch.
						pad := float32(11)
						if role == ui.RoleSwitch {
							pad = 13
						}
						x := int(2 * (r.X + pad + float32(end)*(r.W-2*pad)))
						y := int(2 * r.Center().Y)
						c := flat.RGBAAt(x, y)
						if role == ui.RoleSlider && (c.R < 190 || c.G > 55) || role == ui.RoleSwitch && min(c.R, c.G, c.B) < 250 {
							t.Fatalf("missing knob at endpoint %d: %v dark=%v color=%v", end, sk, dark, c)
						}
						if flat.RGBAAt(x, y-8) != c || flat.RGBAAt(x, y-17) == c {
							t.Fatalf("%v: expected uniform body and a visible edge at end %d", sk, end)
						}
						mode.Set(slider.Glass)
						tt.Frame()
						glass := tt.Image()
						mode.Set(slider.Flat)
						tt.Frame()
						if bytes.Equal(flat.Pix, glass.Pix) || !bytes.Equal(flat.Pix, tt.Image().Pix) {
							t.Fatalf("%v: failed flat to glass round trip at end %d", sk, end)
						}
						if made != tt.Stats().Made || calls != 0 || value.Peek() != float64(end) || on.Peek() != (end == 1) {
							t.Fatal("mode changed value or rebuilt control")
						}
					}
				}
			}
			for _, prefs := range []ui.Preferences{{ReduceTransparency: true}, {HighContrast: true}} {
				tt.SetPreferences(prefs)
				mode.Set(slider.Flat)
				tt.Advance(time.Second)
				flat := tt.Image()
				mode.Set(toggle.Glass)
				tt.Frame()
				if !bytes.Equal(flat.Pix, tt.Image().Pix) {
					t.Errorf("ignored %+v", prefs)
				}
			}
			if len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites()) != 0 {
				t.Errorf("untracked=%v static=%v writes=%v", tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites())
			}
		})
	}
}

// Material counters isolate the resting knob from the track and progress fill.
func TestKnobHighlightCustomMaterial(t *testing.T) {
	var a, b highlightPane
	builds := 0
	mode := ui.NewSignal("flat")
	value, on := ui.NewSignal(.5), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Padding(20), sty.Gap(12)).Children(func() {
			slider.New(value, 0, 1, slider.LiquidWith(func(theme.Theme) (ui.Material, ui.Material, ui.Material) {
				builds++
				return nil, nil, &a
			}), slider.Highlight(mode)).Style(sty.Width(180))
			toggle.New(on, toggle.Highlight(mode.Get), toggle.LiquidWith(func(theme.Theme, bool) (ui.Material, ui.Material) {
				builds++
				return nil, &b
			}))
		})
	}, 240, 150)
	defer tt.Close()
	tt.Advance(time.Second)
	if a.paints != 0 || b.paints != 0 {
		t.Fatal("flat knob sampled the supplied material at rest")
	}
	initial := builds
	for _, v := range []string{"glass", "flat", "unknown", "flat", ""} {
		a.paints, b.paints = 0, 0
		mode.Set(v)
		tt.Frame()
		if (a.paints > 0) != (v != "flat") || (b.paints > 0) != (v != "flat") || builds != initial {
			t.Fatalf("mode %q paints=%d/%d factory calls=%d", v, a.paints, b.paints, builds-initial)
		}
	}
}

func TestKnobHighlightDuringDrag(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		mode := ui.NewSignal(slider.Flat)
		value, on := ui.NewSignal(0.), ui.NewSignal(false)
		slides, changes := 0, 0
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Padding(24), sty.Gap(20)).Children(func() {
				slider.New(value, 0, 1, slider.Label("Level"), slider.Lens(true), slider.Step(.1), slider.Highlight(mode),
					slider.OnChange(func(float64) { slides++ })).Style(sty.Width(200))
				toggle.New(on, toggle.Label("Power"), toggle.Lens(true), toggle.Highlight(mode),
					toggle.OnChange(func(bool) { changes++ }))
			})
		}, 280, 160)
		defer tt.Close()
		tt.SetDirection(dir)
		tt.Advance(time.Second)
		sl, ok := tt.AccessByRole(ui.RoleSlider, "Level")
		sw, found := tt.AccessByRole(ui.RoleSwitch, "Power")
		if !ok || !found {
			t.Fatal("missing knob controls")
		}
		sign := float32(1)
		if dir == ui.RightToLeft {
			sign = -1
		}
		a, b := sl.Bounds.Center(), sl.Bounds.Center()
		a.X -= sign * (sl.Bounds.W/2 - 11)
		b.X += sign * (sl.Bounds.W/2 - 11)
		tt.Press(a, 0)
		tt.MoveTo(sl.Bounds.Center())
		tt.Advance(300 * time.Millisecond)
		before := slides
		mode.Set(toggle.Glass)
		tt.Frame()
		if value.Peek() != .5 || before != slides {
			t.Fatalf("mode moved slider to %g or fired a change", value.Peek())
		}
		tt.MoveTo(b)
		tt.Release(b)
		tt.Advance(time.Second)
		if value.Peek() != 1 {
			t.Fatalf("slider did not reach end in direction %v", dir)
		}

		// Grab five DIP off-center, then move just short of the midpoint.
		// Let the flick history expire. The grab offset must not be lost.
		start := sw.Bounds.Center()
		start.X -= 4 * sign
		end := start
		end.X += 7 * sign
		tt.Press(start, 0)
		tt.MoveTo(end)
		tt.Advance(350 * time.Millisecond)
		mode.Set(slider.Flat)
		tt.Frame()
		tt.Release(end)
		tt.Advance(time.Second)
		if on.Peek() || changes != 0 {
			t.Fatal("toggle lost the grab offset")
		}
		end.X += 9 * sign
		tt.Press(start, 0)
		tt.MoveTo(end)
		tt.Advance(300 * time.Millisecond)
		mode.Set(toggle.Glass)
		tt.Frame()
		tt.Release(end)
		tt.MoveTo(ui.Point{})
		tt.Advance(2 * time.Second)
		if !on.Peek() || changes != 1 || tt.FrameRequested() {
			t.Fatalf("direction %v: on=%v changes=%d pending frame=%v", dir, on.Peek(), changes, tt.FrameRequested())
		}
	}
}

// Count only the knob material. A hover, keyboard activation or an
// interrupted press must never leave the switch sampling the track.
func TestKnobHighlightLiftGate(t *testing.T) {
	on := ui.NewSignal(false)
	var knob highlightPane
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Padding(24)).Children(func() {
			toggle.New(on, toggle.Label("Power"), toggle.Highlight("flat"), toggle.LiquidWith(func(theme.Theme, bool) (ui.Material, ui.Material) {
				return nil, &knob
			}))
		})
	}, 140, 88)
	defer tt.Close()
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	if !on.Peek() || knob.paints != 0 {
		t.Fatal("keyboard did not switch cleanly")
	}
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "Power")
	if !ok {
		t.Fatal("missing switch")
	}
	point := sw.Bounds.Center()
	restImg := tt.Image()
	tt.MoveTo(point)
	tt.Advance(400 * time.Millisecond)
	tt.Press(point, 0)
	if knob.paints != 0 {
		t.Fatal("knob material painted before the hold threshold")
	}
	tt.Advance(320 * time.Millisecond)
	// Pressed/dragged knobs always lift into the forced Lens (never switching
	// to custom or non-Lens materials).
	if bytes.Equal(restImg.Pix, tt.Image().Pix) {
		t.Fatal("hold did not raise knob into lifted lens")
	}
	tt.CancelPress()
	tt.MoveTo(ui.Point{})
	tt.Advance(time.Second)
	knob.paints = 0
	tt.MoveTo(point)
	tt.Advance(time.Second)
	if knob.paints != 0 || !on.Peek() || tt.FrameRequested() {
		t.Fatal("cancel did not settle back to flat")
	}
	for _, prefs := range []ui.Preferences{{ReduceMotion: true}, {HighContrast: true}, {ReduceTransparency: true}} {
		tt.SetPreferences(prefs)
		tt.Press(point, 0)
		tt.Advance(400 * time.Millisecond)
		if knob.paints != 0 {
			t.Fatalf("unexpected glass under %+v", prefs)
		}
		tt.CancelPress()
		tt.Advance(time.Second)
	}
}
