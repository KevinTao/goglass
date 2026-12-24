package follow

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/motion"
)

func TestSoftEasesTowardTheLimit(t *testing.T) {
	for _, limit := range []float32{4, 8.8, 10} {
		if got := motion.Soft(0, limit); got != 0 {
			t.Errorf("motion.Soft(0, %v) = %v; want 0", limit, got)
		}
		if got := motion.Soft(limit, limit); got <= 0 || got >= limit {
			t.Errorf("motion.Soft(%v, %v) = %v; want between 0 and the limit", limit, limit, got)
		}
		if got := motion.Soft(1000, limit); got <= limit*0.9 || got >= limit {
			t.Errorf("motion.Soft(1000, %v) = %v; want it to approach but not reach the limit", limit, got)
		}
		if got := motion.Soft(-30, limit); got >= 0 || -got >= limit {
			t.Errorf("motion.Soft(-30, %v) = %v; want it negative and short of the limit", limit, got)
		}
	}
}

func TestReboundHasSlightBounce(t *testing.T) {
	if backSpring.Spring.Bounce <= 0 {
		t.Fatalf("backSpring bounce = %v; want > 0", backSpring.Spring.Bounce)
	}
	if growBackSpring.Spring.Bounce <= 0 {
		t.Fatalf("growBackSpring bounce = %v; want > 0", growBackSpring.Spring.Bounce)
	}

	var box ui.Rect
	var lastX, lastGrow float32

	tt := ui.NewTester(func() {
		c := ui.Current()

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			el := ui.ButtonBase().Style(sty.Width(60), sty.Height(36))
			el.Label("Spring")
			Apply(c, el, el, Options{})
		})
	}, 200, 120)
	sample := func() {
		a, _ := tt.AccessNamed("Spring")
		lastX = a.Bounds.X + a.Bounds.W/2 - box.X - box.W/2
		lastGrow = a.Bounds.H - box.H
	}
	a, _ := tt.AccessNamed("Spring")
	box = a.Bounds
	// Warm up layout.
	tt.Frame()
	if box.W <= 0 {
		t.Fatalf("no layout bounds: %v", box)
	}

	// Press and drag right, letting the follow and grow reach steady state.
	cx, cy := box.X+box.W/2, box.Y+box.H/2
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.MoveTo(ui.Point{X: cx + 24, Y: cy})
	for range 20 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}

	// Release and sample the rebound: both follow-x and follow-grow should
	// slightly overshoot past 0 before settling back to 0.

	tt.Release(ui.Point{X: cx + 24, Y: cy})
	minX, minGrow := float32(0), float32(0)
	for range 40 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		sample()
		if lastX < minX {
			minX = lastX
		}
		if lastGrow < minGrow {
			minGrow = lastGrow
		}
	}
	if minX >= 0 {
		t.Errorf("rebound follow-x min = %v; want slight negative overshoot", minX)
	}
	if minGrow >= 0 {
		t.Errorf("rebound follow-grow min = %v; want slight negative overshoot", minGrow)
	}
	// After settling, both return to 0.
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	sample()
	if abs(lastX) > 0.01 || abs(lastGrow) > 0.01 {
		t.Errorf("rebound did not settle: x=%v grow=%v", lastX, lastGrow)
	}
}

func TestDeformAnchorsAtFarthestEdge(t *testing.T) {
	tt := ui.NewTester(func() {
		c := ui.Current()

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(40)).Children(func() {
			el := ui.ButtonBase().Style(sty.Width(100), sty.Height(40)).Label("Anchor")
			Apply(c, el, el, Options{NoGrow: true})
		})
	}, 240, 140)
	tt.SetScale(1)
	tt.Frame()

	rest, ok := tt.AccessByRole(ui.RoleButton, "Anchor")
	if !ok {
		t.Fatal("missing Anchor button")
	}
	cx, cy := rest.Bounds.X+rest.Bounds.W/2, rest.Bounds.Y+rest.Bounds.H/2

	// Drag right: left (farthest) edge must not pull backward, right edge stretches forward.
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.MoveTo(ui.Point{X: cx + 80, Y: cy})
	for range 12 {
		tt.Advance(16 * time.Millisecond)
	}
	rightDrag, _ := tt.AccessByRole(ui.RoleButton, "Anchor")
	if rightDrag.Bounds.X < rest.Bounds.X-0.05 {
		t.Errorf("dragging right pulled left edge backward: got X=%.2f, rest=%.2f", rightDrag.Bounds.X, rest.Bounds.X)
	}
	rightDelta := (rightDrag.Bounds.X + rightDrag.Bounds.W) - (rest.Bounds.X + rest.Bounds.W)
	leftDelta := rightDrag.Bounds.X - rest.Bounds.X
	if rightDelta <= leftDelta+1 {
		t.Errorf("dragging right should stretch right edge (delta=%.2f) clearly past left edge (delta=%.2f)", rightDelta, leftDelta)
	}
	tt.Release(ui.Point{X: cx + 80, Y: cy})
	tt.Advance(600 * time.Millisecond)

	// Drag left: right (farthest) edge must not pull rightward, left edge stretches leftward.
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.MoveTo(ui.Point{X: cx - 80, Y: cy})
	for range 12 {
		tt.Advance(16 * time.Millisecond)
	}
	leftDrag, _ := tt.AccessByRole(ui.RoleButton, "Anchor")
	restRight := rest.Bounds.X + rest.Bounds.W
	dragRight := leftDrag.Bounds.X + leftDrag.Bounds.W
	if dragRight > restRight+0.05 {
		t.Errorf("dragging left pulled right edge rightward: got right=%.2f, rest=%.2f", dragRight, restRight)
	}
	tt.Release(ui.Point{X: cx - 80, Y: cy})
}

func TestStrainOnlyAddsSpeedOnOutwardPull(t *testing.T) {
	for _, x := range []float32{-.5, .5} {
		rest := strain(x, 0, 1, .1)
		if strain(x, -20*x, 1, .1) != rest || strain(x, 20*x, 1, .1) <= rest {
			t.Errorf("velocity kick should act only away from the center at %g", x)
		}
	}
	_, a, _ := parameters(Options{}, 72)
	_, b, _ := parameters(Options{}, 73)
	_, wide, _ := parameters(Options{}, 900)
	if abs(a-b) > .002 || wide*900 > 12.01 {
		t.Fatalf("deformation steps at 72 DIPs or stretches a wide panel too far: %g %g %g", a, b, wide)
	}
}
