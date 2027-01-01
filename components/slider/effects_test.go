package slider

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestKnobBloomsStretchesAndSettles checks the knob's press, as the tab bar's
// pane has one: held, it blooms; dragged, it stretches and leans after the
// pointer; let go, it settles on the value with no stretch left.
func TestKnobBloomsStretchesAndSettles(t *testing.T) {
	v := ui.NewSignal(0.0)
	var st *state
	view := func() {
		s := New(v, 0, 100, Label("Volume"))
		st = s.st
	}
	tt := ui.NewTester(view, 300, 64)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("no slider")
	}
	r := info.Bounds
	pad := metricsFor(MD).pad
	y := r.Y + r.H/2
	left, right := r.X+pad, r.X+r.W-pad

	if st.opaque < 0.95 {
		t.Errorf("the knob's base is %v at rest; want it solid", st.opaque)
	}
	restFill := st.fill.A

	tt.Press(ui.Point{X: left, Y: y}, 0)
	if !st.held {
		t.Fatal("the slider did not take the press")
	}
	tt.Advance(140 * time.Millisecond)
	if st.bloom <= 0.05 {
		t.Errorf("the knob's bloom is %v after 140ms; want it grown", st.bloom)
	}
	if st.opaque > 0.5 {
		t.Errorf("the knob's base is %v under the press; want it clearing", st.opaque)
	}
	if st.fill.A >= restFill {
		t.Errorf("the knob's fill is %v under the press, from %v at rest; want it thinner", st.fill.A, restFill)
	}

	tt.MoveTo(ui.Point{X: right, Y: y})
	tt.Advance(48 * time.Millisecond)
	if st.stretch <= 0 {
		t.Errorf("the dragged knob is not stretched: %v", st.stretch)
	}
	if st.lead <= 0 {
		t.Errorf("the dragged knob does not lean after the pointer: %v", st.lead)
	}

	tt.Release(ui.Point{X: right, Y: y})
	tt.Advance(time.Second)
	if st.bloom > 0.01 || st.stretch > 0.01 || abs(st.lead) > 0.05 {
		t.Errorf("the released knob has bloom %v, stretch %v and lead %v; want it still",
			st.bloom, st.stretch, st.lead)
	}
	if st.opaque < 0.95 {
		t.Errorf("the released knob's base is %v; want it solid again", st.opaque)
	}
	if st.frac < 0.99 {
		t.Errorf("the knob settled at %v; want the end of the track", st.frac)
	}
}

// TestKnobTracksTheValue checks that the animated place matches the value, in
// both directions of the layout.
func TestKnobTracksTheValue(t *testing.T) {
	for _, tc := range []struct {
		name      string
		fromRight bool
	}{
		{"left to right", false},
		{"right to left", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := fraction(0.25, 0, 1, tc.fromRight); tc.fromRight && got != 0.75 {
				t.Errorf("a quarter from the right is %v; want 0.75", got)
			} else if !tc.fromRight && got != 0.25 {
				t.Errorf("a quarter from the left is %v; want 0.25", got)
			}
			if got := fraction(2, 0, 1, false); got != 1 {
				t.Errorf("past the end is %v; want 1", got)
			}
			if got := fraction(-1, 0, 1, false); got != 0 {
				t.Errorf("before the start is %v; want 0", got)
			}
		})
	}
}

func TestSliderDwellAndDirectDrag(t *testing.T) {
	v := ui.NewSignal(0.5)
	var s Slider
	tt := ui.NewTester(func() { s = New(v, 0, 1) }, 300, 64)
	defer tt.Close()
	tt.Advance(time.Second)
	pt := s.Bounds().Center()
	tt.MoveTo(pt)
	tt.Frame()
	if s.st.hoverSX != 1 || s.st.hoverSY != 1 {
		t.Errorf("thumb expanded on entry: %v %v", s.st.hoverSX, s.st.hoverSY)
	}
	tt.Advance(150 * time.Millisecond)
	if s.st.hoverSX <= 1 || s.st.hoverSY <= 1 {
		t.Error("missing sustained hover feedback")
	}
	v.Set(.1)
	tt.Advance(time.Second)
	if s.st.hoverSX != 1 || s.st.hoverSY != 1 {
		t.Error("hover followed the thumb away from a stationary pointer")
	}
	v.Set(.5)
	tt.Advance(time.Second)
	tt.Press(pt, 0)
	pt.X += 65
	tt.MoveTo(pt)
	if got, want := s.st.frac, float32(v.Peek()); got != want {
		t.Errorf("drag trails the input: got %v, want %v", got, want)
	}
	tt.Release(pt)
	tt.Advance(time.Second)
	if s.st.stretch != 0 || s.st.lead != 0 {
		t.Error("drag deformation did not settle")
	}
}

func TestSliderDirectDragRTL(t *testing.T) {
	v := ui.NewSignal(.5)
	var s Slider
	tt := ui.NewTester(func() { s = New(v, 0, 1) }, 300, 64)
	defer tt.Close()
	tt.SetDirection(ui.RightToLeft)
	tt.Advance(time.Second)
	pt := s.Bounds().Center()
	tt.Press(pt, 0)
	for _, delta := range []float32{65, -125, 40} {
		pt.X += delta
		tt.MoveTo(pt)
		if got, want := s.st.frac, fraction(v.Peek(), 0, 1, true); got != want {
			t.Errorf("RTL drag trails input: got %v, want %v", got, want)
		}
	}
	tt.Release(pt)
	tt.Advance(time.Second)
	if s.st.frac != fraction(v.Peek(), 0, 1, true) || s.st.stretch != 0 || s.st.lead != 0 {
		t.Error("RTL release did not settle at the input")
	}
}
