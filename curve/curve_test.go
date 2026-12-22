package curve_test

import (
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/curve"
)

func TestAllCurvesEndpointsAndNames(t *testing.T) {
	seen := make(map[string]bool, len(curve.All))
	for _, k := range curve.All {
		name := k.String()
		if name == "" || seen[name] {
			t.Fatalf("invalid or duplicate curve name: %q", name)
		}
		seen[name] = true
		if got := k.Eval(0); got != 0 {
			t.Errorf("%s: Eval(0) = %g, want 0", name, got)
		}
		if got := k.Eval(-0.5); got != 0 {
			t.Errorf("%s: Eval(-0.5) = %g, want 0", name, got)
		}
		if got := k.Eval(1); got != 1 {
			t.Errorf("%s: Eval(1) = %g, want 1", name, got)
		}
		if got := k.Eval(1.5); got != 1 {
			t.Errorf("%s: Eval(1.5) = %g, want 1", name, got)
		}
		mid := k.Eval(0.5)
		if math.IsNaN(float64(mid)) || math.IsInf(float64(mid), 0) {
			t.Errorf("%s: Eval(0.5) = %g", name, mid)
		}
	}
}

func TestCubicAndAnalyticalShapes(t *testing.T) {
	// EaseOutCubic starts fast (> 0.5 at t=0.5); EaseInCubic starts slow (< 0.5 at t=0.5).
	if v := curve.EaseOutCubic.Eval(0.5); v <= 0.7 {
		t.Fatalf("EaseOutCubic(0.5) = %g, want > 0.7", v)
	}
	if v := curve.EaseInCubic.Eval(0.5); v >= 0.3 {
		t.Fatalf("EaseInCubic(0.5) = %g, want < 0.3", v)
	}
	if v := curve.EaseInOutCubic.Eval(0.5); math.Abs(float64(v-0.5)) > 0.02 {
		t.Fatalf("EaseInOutCubic(0.5) = %g, want ~0.5", v)
	}

	// Decelerate(0.5) = 1 - 0.5^2 = 0.75.
	if v := curve.Decelerate.Eval(0.5); math.Abs(float64(v-0.75)) > 1e-6 {
		t.Fatalf("Decelerate(0.5) = %g, want 0.75", v)
	}

	// Smoothstep(0.5) = 0.5, Smootherstep(0.5) = 0.5.
	if v := curve.Smoothstep.Eval(0.5); math.Abs(float64(v-0.5)) > 1e-6 {
		t.Fatalf("Smoothstep(0.5) = %g, want 0.5", v)
	}
	if v := curve.Smootherstep.Eval(0.5); math.Abs(float64(v-0.5)) > 1e-6 {
		t.Fatalf("Smootherstep(0.5) = %g, want 0.5", v)
	}

	// Overshoot curves must exceed 1.0 mid-flight.
	if v := curve.EaseOutBack.Eval(0.65); v <= 1.0 {
		t.Fatalf("EaseOutBack(0.65) = %g, want > 1.0", v)
	}
	back := curve.BackOut(2.5)
	if v := back(0.5); v <= 1.0 {
		t.Fatalf("BackOut(2.5)(0.5) = %g, want > 1.0", v)
	}
}

func TestIntervalAndFlipped(t *testing.T) {
	iv := curve.EaseOutCubic.Interval(0.2, 0.8)
	if iv(0.0) != 0 || iv(0.2) != 0 {
		t.Fatalf("Interval before begin should be 0, got %g %g", iv(0), iv(0.2))
	}
	if iv(0.8) != 1 || iv(1.0) != 1 {
		t.Fatalf("Interval after end should be 1, got %g %g", iv(0.8), iv(1))
	}
	if got, want := iv(0.5), curve.EaseOutCubic.Eval(0.5); math.Abs(float64(got-want)) > 1e-5 {
		t.Fatalf("Interval midpoint = %g, want %g", got, want)
	}

	flip := curve.EaseInCubic.Flipped()
	if got, want := flip(0.25), 1-curve.EaseInCubic.Eval(0.75); math.Abs(float64(got-want)) > 1e-5 {
		t.Fatalf("Flipped(0.25) = %g, want %g", got, want)
	}
}

func TestElementAnimationWithCurve(t *testing.T) {
	var target *ui.Signal[float32]
	var current float32
	tt := ui.NewTester(func() {

		target = ui.NewSignal(float32(0))
		x := ui.AnimateTo(target.Get, curve.EaseOutCubic.Animation(200*time.Millisecond))
		ui.Box().Style(sty.Width(40), sty.Height(40), sty.Opacity(x.Get))
		ui.Effect(func() { current = x.Get() })
	}, 120, 120)
	tt.Frame()
	target.Set(1)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if current <= 0.65 || current >= 1.0 {
		t.Fatalf("EaseOutCubic midpoint value = %g, expected in (0.65, 1.0)", current)
	}
	tt.Advance(150 * time.Millisecond)
	if current != 1 {
		t.Fatalf("expected settled value 1, got %g", current)
	}
}
