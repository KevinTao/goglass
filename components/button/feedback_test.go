package button_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/slider"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/feedback"
)

func TestFeedbackDynamicPolicyAndWindowIsolation(t *testing.T) {
	winA := ui.NewSignal(feedback.Policy{Hover: feedback.Strong, Accent: feedback.Strong})
	winB := ui.NewSignal(feedback.Policy{Hover: feedback.Medium, Accent: feedback.Medium})
	clicks := 0
	var elA, elB ui.Element

	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(16), sty.Gap(12)).Children(func() {
			elA = button.New("Save", button.Primary,
				button.Feedback(feedback.With(winA.Get, feedback.Policy{Hover: feedback.Strong})),
				button.OnClick(func() { clicks++ }),
			).Element
			elB = button.New("Preview", button.Outline,
				button.Feedback(winB.Get),
			).Element
		})
	}, 320, 100)
	defer tt.Close()

	tt.Advance(200 * time.Millisecond)
	origA, origB := elA, elB

	// Dynamically switch Window A to None: nodes must stay mounted and clickable.
	winA.Set(feedback.Policy{Hover: feedback.None, Accent: feedback.None})
	tt.Advance(200 * time.Millisecond)

	if elA != origA || elB != origB {
		t.Fatal("changing feedback.Policy rebuilt button elements")
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("click Save under Accent=None failed: %v", err)
	}
	if clicks != 1 {
		t.Fatalf("clicks = %d; want 1", clicks)
	}
}

func TestFeedbackChangesWhileHovered(t *testing.T) {
	policy := ui.NewSignal(feedback.Full)
	var btn button.Button
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(16)).Children(func() {
			btn = button.New("Preview", button.Ghost, button.Feedback(policy.Get))
		})
	}, 200, 100)
	defer tt.Close()

	rest := btn.SurfaceTint()
	tt.MoveTo(btn.LayoutBounds().Center())
	tt.Advance(300 * time.Millisecond)
	hovered := btn.SurfaceTint()
	if hovered == rest {
		t.Fatal("hover did not change the button tint")
	}
	policy.Set(feedback.Off)
	tt.Advance(300 * time.Millisecond)
	if btn.SurfaceTint() != rest {
		t.Fatal("turning feedback off left the hover tint visible")
	}
	policy.Set(feedback.Full)
	tt.Advance(300 * time.Millisecond)
	if btn.SurfaceTint() != hovered {
		t.Fatal("turning feedback back on did not restore the hover tint")
	}
}

func TestHoverUnhoverDuringScrollHasNoReactiveCycle(t *testing.T) {
	scroll := ui.NewScrollState()
	val := ui.NewSignal(0.5)
	on := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		ui.ScrollView().Style(sty.Width(320), sty.Height(160)).TrackScroll(scroll).Children(func() {
			ui.Column().Style(sty.Padding(16), sty.Gap(16)).Children(func() {
				button.New("HoverBtn", button.Primary)
				slider.New(val, 0, 1, slider.Label("HoverSlider")).Style(sty.Width(200))
				toggle.New(on, toggle.Label("HoverToggle"))
				ui.Box().Style(sty.Height(400))
			})
		})
	}, 320, 160)
	defer tt.Close()

	tt.Advance(100 * time.Millisecond)
	for _, tc := range []struct {
		role ui.AccessRole
		name string
	}{
		{ui.RoleButton, "HoverBtn"},
		{ui.RoleSlider, "HoverSlider"},
		{ui.RoleSwitch, "HoverToggle"},
	} {
		scroll.ScrollTo(0, 0)
		tt.Frame()
		info, ok := tt.AccessByRole(tc.role, tc.name)
		if !ok {
			t.Fatalf("missing %s", tc.name)
		}
		pt := info.Bounds.Center()
		tt.MoveTo(pt)
		tt.Advance(80 * time.Millisecond) // past 50ms dwell
		// Scroll away under stationary pointer to trigger rehover -> moveHover(false).
		tt.Wheel(pt, 0, -120, false, 0)
		tt.Advance(200 * time.Millisecond)
	}
}

func TestHoverSwellNeedsContinuousDwell(t *testing.T) {
	policy := ui.NewSignal(feedback.Full)
	var btn button.Button
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(16)).Children(func() {
			btn = button.New("Preview", button.Primary, button.Feedback(policy.Get))
		})
	}, 200, 100)
	defer tt.Close()
	tt.Advance(time.Second)
	rest := btn.Bounds()
	tt.MoveTo(rest.Center())
	tt.Frame()
	if btn.Bounds() != rest {
		t.Errorf("quick fly-over changed bounds %v -> %v", rest, btn.Bounds())
	}
	tt.MoveTo(ui.Point{})
	tt.Advance(90 * time.Millisecond)
	if btn.Bounds() != rest {
		t.Error("stale dwell after leaving button")
	}
	tt.MoveTo(rest.Center())
	policy.Set(feedback.Off)
	tt.Advance(100 * time.Millisecond)
	if btn.Bounds() != rest {
		t.Error("disabled feedback still expanded button")
	}
	policy.Set(feedback.Full)
	tt.Advance(150 * time.Millisecond)
	if btn.Bounds().W <= rest.W {
		t.Error("sustained hover did not expand button")
	}
}

func TestFeedbackOffKeepsPressGeometry(t *testing.T) {
	policy := ui.NewSignal(feedback.Off)
	var btn button.Button
	var clicks int
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(16)).Children(func() {
			btn = button.New("Save", button.Primary, button.PressScale(.92),
				button.Feedback(policy.Get), button.OnClick(func() { clicks++ }))
		})
	}, 200, 100)
	defer tt.Close()
	tt.Advance(time.Second)
	rest := btn.Bounds()
	pt := rest.Center()
	tt.Press(pt, 0)
	tt.Advance(250 * time.Millisecond)
	if btn.Bounds() != rest {
		t.Errorf("feedback off moved button %v -> %v", rest, btn.Bounds())
	}
	policy.Set(feedback.Full)
	tt.Advance(300 * time.Millisecond)
	if btn.Bounds().W >= rest.W {
		t.Error("restoring feedback while held did not restore press scale")
	}
	tt.Release(pt)
	if clicks != 1 {
		t.Fatalf("got %d clicks, want 1", clicks)
	}
}
