package tabs

import (
	"testing"
	"time"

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
		if progress := spring.Progress(400 * time.Millisecond); progress < 0.98 || progress > 1 {
			t.Errorf("slide of %v DIPs is %.1f%% complete after 400ms", distance, 100*progress)
		}
		if spring.Bounce != 0 {
			t.Errorf("slide of %v DIPs has bounce %v", distance, spring.Bounce)
		}
	}
}

// Changing destination between clock ticks must preserve the visible pose.
func TestSlideRetargetKeepsPaneContinuous(t *testing.T) {
	selected := 0
	var pane *state
	view := func(c *ui.Context) {
		ui.Row(c).Children(func() {
			bar := New(c, &selected, Labels("One", "A much wider tab", "Three"))
			pane = ui.Local(bar.Element, "gg:tabs", func() state { return state{} })
		})
	}
	tt := ui.NewTester(view, 420, 100)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if !pane.started {
		t.Fatal("pane has not been laid out")
	}
	retarget := func(to int) {
		t.Helper()
		tt.Frame() // sample at the test clock, including a partial refresh interval
		x, w, stretch, lead := pane.x, pane.w, pane.stretch, pane.lead
		selected = to
		tt.Frame()
		if pane.x != x || pane.w != w || pane.stretch != stretch || pane.lead != lead {
			t.Fatalf("retarget to %d changed pose without elapsed time: (%v %v %v %v) -> (%v %v %v %v)",
				to, x, w, stretch, lead, pane.x, pane.w, pane.stretch, pane.lead)
		}
	}
	retarget(2)
	tt.Advance(48 * time.Millisecond)
	if pane.stretch <= 0 || pane.lead <= 0 {
		t.Fatal("expected the pane to be moving right before reversal")
	}
	retarget(0)
	tt.Advance(16 * time.Millisecond)
	retarget(1)
	tt.Advance(time.Second)
	target := pane.rects[1]
	if abs(pane.x-target.X) > 0.1 || abs(pane.w-target.W) > 0.1 || pane.stretch > 0.001 || abs(pane.lead) > 0.01 {
		t.Errorf("pane failed to settle on the final tab: x=%v width=%v stretch=%v lead=%v", pane.x, pane.w, pane.stretch, pane.lead)
	}
}

func TestPaneSlidesOnPress(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		selected, changes := 0, 0
		var pane *state
		view := func(c *ui.Context) {
			ui.Row(c).Children(func() {
				bar := New(c, &selected, Labels("One", "Second tab"), OnChange(func(int) { changes++ }))
				pane = ui.Local(bar.Element, "gg:tabs", func() state { return state{} })
			})
		}
		tt := ui.NewTester(view, 320, 80)
		tab, ok := tt.AccessByRole(ui.RoleTab, "Second tab")
		if !ok {
			t.Fatal("missing second tab")
		}
		x, y := tab.Bounds.X+tab.Bounds.W/2, tab.Bounds.Y+tab.Bounds.H/2
		tt.Press(x, y)
		tt.Advance(20 * time.Millisecond)
		if pane.x <= pane.rects[0].X || pane.x >= pane.rects[1].X || changes != 0 || selected != 0 {
			t.Fatalf("while held: x=%v, want between %v and %v; selected=%d changes=%d", pane.x, pane.rects[0].X, pane.rects[1].X, selected, changes)
		}
		want := 1
		if cancel {
			tt.CancelPress()
			want = 0
		} else {
			tt.Release(x, y)
		}
		tt.Advance(time.Second)
		if selected != want || changes != want || abs(pane.x-pane.rects[want].X) > 0.1 {
			t.Errorf("cancel=%v: selected=%d changes=%d x=%v, want tab %d at %v", cancel, selected, changes, pane.x, want, pane.rects[want].X)
		}
	}
}

func TestFirstAppearanceStartsAtRestPosition(t *testing.T) {
	selected := 1
	var pane *state
	view := func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			bar := New(c, &selected, Labels("One", "Two", "Three"), Equal(true))
			bar.Width(360)
			pane = ui.Local(bar.Element, "gg:tabs", func() state { return state{} })
		})
	}
	tt := ui.NewTester(view, 420, 100)
	for frame := range 10 {
		tt.Advance(16 * time.Millisecond)
		if pane != nil && pane.ready {
			want := pane.rects[selected]
			if abs(pane.x-want.X) > 0.01 || abs(pane.w-want.W) > 0.01 || abs(pane.bloom) > 0.001 || abs(pane.stretch) > 0.001 {
				t.Errorf("frame %d: pane=(x=%.2f w=%.2f bloom=%.3f stretch=%.3f), want=(x=%.2f w=%.2f 0 0)",
					frame, pane.x, pane.w, pane.bloom, pane.stretch, want.X, want.W)
			}
		}
	}
}
