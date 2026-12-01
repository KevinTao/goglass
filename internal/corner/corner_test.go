package corner

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestConcentricRadiiFollowsContainerCorners(t *testing.T) {
	// A 28-radius menu panel (200x160) with 4 DIP padding and 8 DIP own row radius.
	panelW, panelH := float32(200), float32(160)
	panelR := Uniform(28)
	ownR := Uniform(8)

	// First row at top: top-left and top-right follow 28 - 4 = 24;
	// bottom corners are far from the panel's bottom, so they keep own = 8.
	// Note: row height is 28, so left/right side sum 24 + 8 = 32 > 28;
	// following corner (24) takes priority and own corner gives way to 28 - 24 = 4.
	first := ui.Rect{X: 4, Y: 4, W: 192, H: 28}
	got := ConcentricRadii(first, panelW, panelH, panelR, ownR)
	want := [4]float32{24, 24, 4, 4}
	if got != want {
		t.Errorf("first row concentric radii = %v; want %v", got, want)
	}

	// Middle row far from top and bottom keeps own radius on all corners.
	mid := ui.Rect{X: 4, Y: 66, W: 192, H: 28}
	gotMid := ConcentricRadii(mid, panelW, panelH, panelR, ownR)
	if gotMid != ownR {
		t.Errorf("middle row concentric radii = %v; want %v", gotMid, ownR)
	}

	// Last row at bottom: bottom corners follow 24, top corners give way to 4.
	last := ui.Rect{X: 4, Y: 128, W: 192, H: 28}
	gotLast := ConcentricRadii(last, panelW, panelH, panelR, ownR)
	wantLast := [4]float32{4, 4, 24, 24}
	if gotLast != wantLast {
		t.Errorf("last row concentric radii = %v; want %v", gotLast, wantLast)
	}
}

func TestConcentricRadiiTallRowKeepsOwnCorner(t *testing.T) {
	// When row height is 40, 24 + 8 = 32 <= 40, so own corner stays 8.
	first := ui.Rect{X: 4, Y: 4, W: 192, H: 40}
	got := ConcentricRadii(first, 200, 200, Uniform(28), Uniform(8))
	want := [4]float32{24, 24, 8, 8}
	if got != want {
		t.Errorf("tall first row concentric radii = %v; want %v", got, want)
	}
}

func TestConcentricRadiiSingleRowFollowsAllFour(t *testing.T) {
	// A single pill inset by 3 DIPs inside a 40-tall capsule bar (radius 20).
	// Each corner follows 20 - 3 = 17, which fits the 34-tall pill (17 + 17 = 34).
	pill := ui.Rect{X: 3, Y: 3, W: 80, H: 34}
	got := ConcentricRadii(pill, 240, 40, Uniform(20), Uniform(10))
	want := [4]float32{17, 10, 10, 17}
	if got != want {
		t.Errorf("left tab pill concentric radii = %v; want %v", got, want)
	}
}

func TestTransitionMatchesSquircleEndpoints(t *testing.T) {
	// On the circular middle (psi <= pi/2 - pi/4*s), rho/r == 1 and slope == 0.
	v, d := Transition(Squircle, math.Pi/4)
	if v != 1 || d != 0 {
		t.Errorf("middle arc: got (%v, %v), want (1, 0)", v, d)
	}
	// At the straight edge (psi = pi/2 + atan(s)), rho/r == sqrt(1 + s^2).
	edgePsi := math.Pi/2 + math.Atan(Squircle)
	vEdge, _ := Transition(Squircle, edgePsi)
	wantEdge := math.Sqrt(1 + Squircle*Squircle)
	if math.Abs(vEdge-wantEdge) > 1e-5 {
		t.Errorf("edge transition: got %v, want %v", vEdge, wantEdge)
	}
}
