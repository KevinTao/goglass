package tabs

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/motion"
)

// TestSlideSpringGrowsWithDistance checks that a choice across the bar takes
// longer than a step next door: the pane's spring follows the distance, up to a
// cap, so a far tab does not whip past the tabs between.
func TestSlideSpringGrowsWithDistance(t *testing.T) {
	step := motion.SlideSpring(87).Spring
	far := motion.SlideSpring(260).Spring
	if far.Duration <= step.Duration {
		t.Errorf("a long slide takes %v, an adjacent slide %v", far.Duration, step.Duration)
	}
	for _, distance := range []float32{87, 260, 2000} {
		spring := motion.SlideSpring(distance).Spring
		if progress := spring.Progress(600 * time.Millisecond); progress < 0.98 || progress > 1.02 {
			t.Errorf("slide of %v DIPs is %.1f%% complete after 600ms", distance, 100*progress)
		}
		if spring.Bounce <= 0 || spring.Bounce > 0.25 {
			t.Errorf("slide of %v DIPs has bounce %v; want subtle settle bounce", distance, spring.Bounce)
		}
	}
}

// Changing destination between clock ticks must preserve the visible pose.
func TestSlideRetargetKeepsPaneContinuous(t *testing.T) {
	selected := ui.NewSignal(0)
	var pane *state
	view := func() {
		ui.Row().Children(func() {
			bar := New(selected, Labels("One", "A much wider tab", "Three"))
			pane = bar.pane
		})
	}
	// A Tester advances by a refresh on every Frame in MyGo 1.0.
	// Record both sides of a retarget at exactly the same time.
	rec := ui.NewRecorder(view, ui.RecorderOptions{Width: 420, Height: 100})
	defer rec.Close()
	var clock time.Duration
	frame := func() { rec.Frame(clock, nil) }
	advance := func(d time.Duration) { clock += d; frame() }
	frame()
	advance(100 * time.Millisecond)
	if !pane.started {
		t.Fatal("pane has not been laid out")
	}
	retarget := func(to int) {
		t.Helper()
		frame()
		x, w, stretch, lead := pane.x, pane.w, pane.stretch, pane.lead
		selected.Set(to)
		frame()
		if pane.x != x || pane.w != w || pane.stretch != stretch || pane.lead != lead {
			t.Fatalf("retarget to %d changed pose without elapsed time: (%v %v %v %v) -> (%v %v %v %v)",
				to, x, w, stretch, lead, pane.x, pane.w, pane.stretch, pane.lead)
		}
	}
	retarget(2)
	advance(48 * time.Millisecond)
	if pane.stretch <= 0 || pane.lead <= 0 {
		t.Fatal("expected the pane to be moving right before reversal")
	}
	retarget(0)
	advance(16 * time.Millisecond)
	retarget(1)
	advance(time.Second)
	target := pane.rects[1]
	if abs(pane.x-target.X) > 0.1 || abs(pane.w-target.W) > 0.1 || pane.stretch > 0.001 || abs(pane.lead) > 0.01 {
		t.Errorf("pane failed to settle on the final tab: x=%v width=%v stretch=%v lead=%v", pane.x, pane.w, pane.stretch, pane.lead)
	}
}

func TestPaneSlidesOnPress(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		selected, changes := ui.NewSignal(0), 0
		var pane *state
		view := func() {
			ui.Row().Children(func() {
				bar := New(selected, Labels("One", "Second tab"), OnChange(func(int) { changes++ }))
				pane = bar.pane
			})
		}
		tt := ui.NewTester(view, 320, 80)
		tab, ok := tt.AccessByRole(ui.RoleTab, "Second tab")
		if !ok {
			t.Fatal("missing second tab")
		}
		x, y := tab.Bounds.X+tab.Bounds.W/2, tab.Bounds.Y+tab.Bounds.H/2
		tt.Press(ui.Point{X: x, Y: y}, 0)
		tt.Advance(20 * time.Millisecond)
		if pane.x <= pane.rects[0].X || pane.x >= pane.rects[1].X || changes != 0 || selected.Peek() != 0 {
			t.Fatalf("while held: x=%v, want between %v and %v; selected=%d changes=%d", pane.x, pane.rects[0].X, pane.rects[1].X, selected.Peek(), changes)
		}
		want := 1
		if cancel {
			tt.CancelPress()
			want = 0
		} else {
			tt.Release(ui.Point{X: x, Y: y})
		}
		tt.Advance(time.Second)
		if selected.Peek() != want || changes != want || abs(pane.x-pane.rects[want].X) > 0.1 {
			t.Errorf("cancel=%v: selected=%d changes=%d x=%v, want tab %d at %v", cancel, selected.Peek(), changes, pane.x, want, pane.rects[want].X)
		}
	}
}

func TestFirstAppearanceStartsAtRestPosition(t *testing.T) {
	selected := ui.NewSignal(1)
	var pane *state
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			bar := New(selected, Labels("One", "Two", "Three"), Equal(true))
			bar.Style(sty.Width(360))
			pane = bar.pane
		})
	}
	tt := ui.NewTester(view, 420, 100)
	for frame := range 10 {
		tt.Advance(16 * time.Millisecond)
		if pane != nil && pane.ready {
			want := pane.rects[selected.Peek()]
			if abs(pane.x-want.X) > 0.01 || abs(pane.w-want.W) > 0.01 || abs(pane.bloom) > 0.001 || abs(pane.stretch) > 0.001 {
				t.Errorf("frame %d: pane=(x=%.2f w=%.2f bloom=%.3f stretch=%.3f), want=(x=%.2f w=%.2f 0 0)",
					frame, pane.x, pane.w, pane.bloom, pane.stretch, want.X, want.W)
			}
		}
	}
}

// TestCenterTrajectorySymmetricAcrossWidths checks that switching between
// narrow and wide tabs covers the same center distance in both directions at
// the same elapsed timestamp.
func TestCenterTrajectorySymmetricAcrossWidths(t *testing.T) {
	measure := func(from, to int) float32 {
		selected := ui.NewSignal(from)
		var pane *state
		view := func() {
			ui.Row().Children(func() {
				bar := New(selected, Labels("One", "A much wider tab"))
				pane = bar.pane
			})
		}
		rec := ui.NewRecorder(view, ui.RecorderOptions{Width: 420, Height: 100})
		defer rec.Close()
		var clock time.Duration
		step := func(d time.Duration) { clock += d; rec.Frame(clock, nil) }
		step(0)
		step(100 * time.Millisecond)
		startCenter := pane.x + pane.w/2
		selected.Set(to)
		step(0)
		for range 5 {
			step(16 * time.Millisecond)
		}
		return abs((pane.x + pane.w/2) - startCenter)
	}
	fwd := measure(0, 1)
	rev := measure(1, 0)
	if abs(fwd-rev) > 0.5 {
		t.Fatalf("asymmetric center travel at 80ms: narrow->wide=%.2f DIP, wide->narrow=%.2f DIP", fwd, rev)
	}
}
