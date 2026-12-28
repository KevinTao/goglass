package stepper_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/stepper"
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

func TestIncrementDecrementAndBounds(t *testing.T) {
	val := ui.NewSignal(2.0)
	changes := 0
	var last float64

	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(20)).Children(func() {
			stepper.New(val, 1, 3, stepper.OnChange(func(v float64) {
				changes++
				last = v
			}))
		})
	}, 400, 120)
	defer tt.Close()

	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if val.Peek() != 3 || changes != 1 || last != 3 {
		t.Fatalf("expected val=3 changes=1 last=3, got %v %d %v", val.Peek(), changes, last)
	}

	// Clicking Increase again at upper bound should not change value.
	_ = tt.Click("Increase")
	if val.Peek() != 3 || changes != 1 {
		t.Fatalf("expected clamped at 3, got val=%v changes=%d", val.Peek(), changes)
	}

	if err := tt.Click("Decrease"); err != nil {
		t.Fatal(err)
	}
	if val.Peek() != 2 || changes != 2 {
		t.Fatalf("expected val=2 changes=2, got %v %d", val.Peek(), changes)
	}
}

func TestDecimalStepAndFormat(t *testing.T) {
	val := ui.NewSignal(0.1)
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(20)).Children(func() {
			stepper.New(val, 0, 1, stepper.Step(0.2), stepper.Format(func(v float64) string {
				return fmt.Sprintf("%.0f%%", v*100)
			}))
		})
	}, 400, 120)
	defer tt.Close()

	if !tt.HasText("10%") {
		t.Fatalf("expected formatted 10%%: %v", tt.Texts())
	}
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if math.Abs(val.Peek()-0.3) > 1e-9 {
		t.Fatalf("expected 0.3 without float drift, got %v", val.Peek())
	}
	if !tt.HasText("30%") {
		t.Fatalf("expected formatted 30%%: %v", tt.Texts())
	}
}

func TestDisabledAndSkins(t *testing.T) {
	val := ui.NewSignal(5.0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Padding(16), sty.Gap(8)).Children(func() {
			stepper.New(val, 0, 10, stepper.SM, stepper.Disabled(true), stepper.Solid(true))
			stepper.New(val, 0, 10, stepper.MD, stepper.Liquid(true))
			stepper.New(val, 0, 10, stepper.LG, stepper.Lens(true))
		})
	}, 400, 200)
	defer tt.Close()

	if !tt.HasText("5") || tt.Image() == nil {
		t.Fatal("expected stepper rendered")
	}
}

func TestPill(t *testing.T) {
	val := ui.NewSignal(3.0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(8)).Children(func() {
			stepper.New(val, 0, 10, stepper.MD, stepper.Pill(true), stepper.Solid(true))
			stepper.New(val, 0, 10, stepper.LG, stepper.Pill(true), stepper.Lens(true))
			stepper.New(val, 0, 10, stepper.MD, stepper.Pill(false))
		})
	}, 360, 180)
	defer tt.Close()
	if tt.Image() == nil || !tt.HasText("3") {
		t.Fatal("expected pill stepper rendered")
	}
}

func TestFractionalOriginWithIntegerStep(t *testing.T) {
	v := ui.NewSignal(0.5)
	tt := ui.NewTester(func() { stepper.New(v, 0.5, 5.5, stepper.Step(1)) }, 400, 120)
	defer tt.Close()
	if !tt.HasText("0.5") {
		t.Fatalf("expected 0.5, got %v", tt.Texts())
	}
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if v.Peek() != 1.5 {
		t.Errorf("0.5 + 1 = %v, want 1.5", v.Peek())
	}
}

func TestRoundButtonsAndReactiveBridges(t *testing.T) {
	height, gap, merge := ui.NewSignal(34.0), ui.NewSignal(5.0), ui.NewSignal(14.0)
	skin, mode := ui.NewSignal(theme.SkinSolid), ui.NewSignal(theme.SurfaceGlass)
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(40, 56, 74)), sty.Padding(16)).Children(func() {
			stepper.New(ui.NewSignal(3.0), 0, 10, stepper.Height(height), stepper.Gap(gap), stepper.Merge(merge),
				stepper.Skin(skin), stepper.Surface(mode), stepper.Readout(stepper.Part{Style: []sty.Attr{sty.MinWidth(80)}}))
		})
	}, 320, 100)
	defer tt.Close()
	tt.SetScale(1)
	button := func(label string) ui.AccessInfo {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		return info
	}
	l, r := button("Decrease"), button("Increase")
	if err := tt.Focus("Increase"); err != nil {
		t.Fatal(err)
	}
	check := func(h, spacing float32) {
		t.Helper()
		tt.Frame()
		a, b := button("Decrease"), button("Increase")
		if !tt.Focused("Increase") {
			t.Fatal("lost focus after changing the surface")
		}
		if a.Bounds.W != h || b.Bounds.W != h || a.Bounds.H != h || b.Bounds.H != h || b.Bounds.X-a.Bounds.X-h != 80+spacing*2 {
			t.Fatalf("unexpected button geometry: %+v %+v", a, b)
		}
	}
	check(34, 5)
	for _, sk := range []theme.Skin{theme.SkinSolid, theme.SkinLens, theme.SkinLiquid} {
		skin.Set(sk)
		merge.Set(14)
		tt.Frame()
		joined := tt.Image()
		merge.Set(0)
		tt.Frame()
		separate := tt.Image()
		y := int(l.Bounds.Y + 17)
		for _, x := range []int{int(l.Bounds.X + 36), int(r.Bounds.X - 3)} {
			if joined.RGBAAt(x, y) == separate.RGBAAt(x, y) {
				t.Errorf("%v: missing bridge at %d,%d", sk, x, y)
			}
		}
		check(34, 5)
	}
	height.Set(44)
	gap.Set(9)
	merge.Set(26)
	check(44, 9)
	mode.Set(theme.SurfaceFlat)
	check(44, 9)
	if len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites()) > 0 {
		t.Fatalf("reactivity diagnostics: %v %v %v", tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites())
	}
}

func TestCustomPartsKeepStepperBehavior(t *testing.T) {
	value, disabled := ui.NewSignal(1.0), ui.NewSignal(false)
	label := ui.NewSignal("Zoom")
	builds, changes := 0, 0
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(12)).Children(func() {
			stepper.New(value, .5, 1.5, stepper.Label(label), stepper.Step(.5), stepper.Disabled(disabled),
				stepper.Format(func(v float64) string { return fmt.Sprintf("%.0f%%", 100*v) }),
				stepper.Feedback(feedback.Static(feedback.Off)),
				stepper.Decrease(stepper.Part{Label: "Zoom out", Content: func(state stepper.State) {
					ui.Text(func() string {
						if state.Disabled() {
							return "Min"
						}
						return "−"
					})
				}}),
				stepper.Readout(stepper.Part{Content: func(state stepper.State) {
					builds++
					ui.Text(func() string { return "Scale " + state.Text() })
				}}),
				stepper.Increase(stepper.Part{Label: "Zoom in", Tooltip: "Enlarge", Tint: sty.RGB(20, 80, 192)}),
				stepper.OnChange(func(v float64) {
					changes++
					if v != value.Peek() {
						t.Error("OnChange ran before signal write")
					}
				}))
		})
	}, 340, 100)
	defer tt.Close()
	if err := tt.Focus("Zoom in"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Scale 150%") || changes != 1 {
		t.Fatalf("keyboard increment: %v, changes=%d", tt.Texts(), changes)
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "Zoom in"); !ok || !info.Disabled {
		t.Fatal("upper bound did not disable custom button")
	}
	disabled.Set(true)
	tt.Frame()
	if err := tt.Click("Zoom out"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != 1.5 || changes != 1 {
		t.Fatal("disabled button changed value")
	}
	disabled.Set(false)
	label.Set("Page zoom")
	value.Set(1)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleGroup, "Page zoom"); !ok || info.Value != "100%" {
		t.Fatalf("unexpected accessible readout: %+v", info)
	}
	if err := tt.Click("Zoom out"); err != nil {
		t.Fatal(err)
	}
	if builds != 1 || changes != 2 || !tt.HasText("Min") || !tt.HasText("Scale 50%") {
		t.Fatalf("builds=%d changes=%d texts=%v", builds, changes, tt.Texts())
	}
}

type countingMaterial struct{ paints int }

func (m *countingMaterial) PaintMaterial(_ *ui.Painter, _ ui.Rect, _ [4]float32) { m.paints++ }

func TestCustomMaterialAndAccessibility(t *testing.T) {
	mat := new(countingMaterial)
	mode := ui.NewSignal(theme.SurfaceGlass)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Padding(12), sty.Gap(10)).Children(func() {
			stepper.New(ui.NewSignal(2.0), 0, 5, stepper.LiquidWith(mat), stepper.Surface(mode))
			stepper.New(nil, 0, 5, stepper.LiquidWith(liquid.Material{Style: liquid.Clear, Bezel: 12}), stepper.GroupBlend(false))
		})
	}, 300, 140)
	defer tt.Close()
	check := func(want bool) {
		t.Helper()
		mat.paints = 0
		tt.Frame()
		tt.Image()
		if (mat.paints > 0) != want {
			t.Fatalf("custom material painted %d times, want enabled=%t", mat.paints, want)
		}
	}
	check(true)
	mode.Set(theme.SurfaceFlat)
	check(false)
	mode.Set(theme.SurfaceGlass)
	tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
	check(false)
	tt.SetPreferences(ui.Preferences{HighContrast: true})
	check(false)
	tt.SetPreferences(ui.Preferences{})
	check(true)
}

func TestUnmountDuringDrag(t *testing.T) {
	visible := ui.NewSignal(true)
	value := ui.NewSignal(1.0)
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(20)).Children(func() {
			ui.Show(visible, func() { stepper.New(value, 0, 3, stepper.Lens(true)) })
		})
	}, 300, 120)
	defer tt.Close()
	info, ok := tt.AccessByRole(ui.RoleButton, "Increase")
	if !ok {
		t.Fatal("missing button")
	}
	at := ui.Point{X: info.Bounds.X + 17, Y: info.Bounds.Y + 17}
	tt.Press(at, 0)
	at.X -= 10
	tt.MoveTo(at)
	tt.Advance(100 * time.Millisecond)
	if btn, _ := tt.AccessByRole(ui.RoleButton, "Increase"); btn.Bounds.W <= info.Bounds.W {
		t.Fatalf("pressed button did not grow: %+v", btn.Bounds)
	}
	visible.Set(false)
	tt.Frame()
	tt.Release(at)
	visible.Set(true)
	tt.Frame()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Press(at, 0)
	tt.Advance(100 * time.Millisecond)
	if btn, _ := tt.AccessByRole(ui.RoleButton, "Increase"); btn.Bounds != info.Bounds {
		t.Fatalf("motion under ReduceMotion: %+v", btn.Bounds)
	}
	tt.Release(at)
	if value.Peek() != 2 {
		t.Fatalf("unexpected value after remount: %v", value.Peek())
	}
}
