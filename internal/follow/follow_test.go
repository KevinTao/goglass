package follow

import (
	"testing"
	"time"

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
	released := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			el := ui.ButtonBase(c).Size(60, 36)
			Apply(c, el, el, Options{})
			box = el.LayoutBounds()
			if released {
				lastX = el.AnimateTo("gg:follow-x", 0, backSpring)
				lastGrow = el.AnimateTo("gg:follow-grow", 0, growBackSpring)
			}
		})
	}, 200, 120)
	// Warm up layout.
	tt.Frame()
	if box.W <= 0 {
		t.Fatalf("no layout bounds: %v", box)
	}

	// Press and drag right, letting the follow and grow reach steady state.
	cx, cy := box.X+box.W/2, box.Y+box.H/2
	tt.Press(cx, cy)
	tt.Move(cx+24, cy)
	for range 20 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}

	// Release and sample the rebound: both follow-x and follow-grow should
	// slightly overshoot past 0 before settling back to 0.
	released = true
	tt.Release(cx+24, cy)
	minX, minGrow := float32(0), float32(0)
	for range 40 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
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
	if abs(lastX) > 0.01 || abs(lastGrow) > 0.01 {
		t.Errorf("rebound did not settle: x=%v grow=%v", lastX, lastGrow)
	}
}

func TestDeformAnchorsAtFarthestEdge(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(40).Children(func() {
			el := ui.ButtonBase(c).Size(100, 40).Label("Anchor")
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
	tt.Press(cx, cy)
	tt.Move(cx+80, cy)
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
	tt.Release(cx+80, cy)
	tt.Advance(600 * time.Millisecond)

	// Drag left: right (farthest) edge must not pull rightward, left edge stretches leftward.
	tt.Press(cx, cy)
	tt.Move(cx-80, cy)
	for range 12 {
		tt.Advance(16 * time.Millisecond)
	}
	leftDrag, _ := tt.AccessByRole(ui.RoleButton, "Anchor")
	restRight := rest.Bounds.X + rest.Bounds.W
	dragRight := leftDrag.Bounds.X + leftDrag.Bounds.W
	if dragRight > restRight+0.05 {
		t.Errorf("dragging left pulled right edge rightward: got right=%.2f, rest=%.2f", dragRight, restRight)
	}
	tt.Release(cx-80, cy)
}
