package lifted_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/sidebar"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// TestLiftedInteractionMotionMatrix replays 30 ms short press, 300 ms long
// press, drag reversal, cancellation, rapid clicks, and keyboard choice in
// Tabs, Segmented and Sidebar without losing selection or panicking. Segmented
// also exercises Pending/Rejected and ReduceMotion; the ReduceTransparency
// label check lives in examples/gallery/nav_test.go.
func TestLiftedInteractionMotionMatrix(t *testing.T) {
	t.Run("tabs_short_long_drag_reverse", func(t *testing.T) {
		active := 0
		items := []tabs.Item{{Label: "One"}, {Label: "Two"}, {Label: "Three"}}
		face := func(theme.Theme) (ui.Material, ui.Material) {
			return liquid.Material{Style: liquid.Regular, Refraction: 24, Bezel: 12, Specular: true, SoftwareLens: true},
				liquid.Material{Style: liquid.Regular, Refraction: 18, Bezel: 10, Specular: true, Nested: true, SoftwareLens: true}
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(20).Children(func() {
				tabs.New(c, &active, items, tabs.LiquidWith(face))
			})
		}, 360, 100)
		one, _ := tt.AccessByRole(ui.RoleTab, "One")
		two, _ := tt.AccessByRole(ui.RoleTab, "Two")
		three, _ := tt.AccessByRole(ui.RoleTab, "Three")

		// 30 ms short press on Two.
		tt.Press(two.Bounds.X+two.Bounds.W/2, two.Bounds.Y+two.Bounds.H/2)
		tt.Advance(30 * time.Millisecond)
		tt.Release(two.Bounds.X+two.Bounds.W/2, two.Bounds.Y+two.Bounds.H/2)
		tt.Advance(200 * time.Millisecond)
		if active != 1 {
			t.Fatalf("short press selected %d; want 1", active)
		}

		// 300 ms long press + drag to Three then reverse back to One.
		tt.Press(two.Bounds.X+two.Bounds.W/2, two.Bounds.Y+two.Bounds.H/2)
		tt.Advance(300 * time.Millisecond)
		tt.Move(three.Bounds.X+three.Bounds.W/2, three.Bounds.Y+three.Bounds.H/2)
		tt.Advance(80 * time.Millisecond)
		tt.Move(one.Bounds.X+one.Bounds.W/2, one.Bounds.Y+one.Bounds.H/2)
		tt.Advance(80 * time.Millisecond)
		tt.Release(one.Bounds.X+one.Bounds.W/2, one.Bounds.Y+one.Bounds.H/2)
		tt.Advance(400 * time.Millisecond)
		if active != 0 {
			t.Fatalf("reversed drag selected %d; want 0", active)
		}
		if tt.Image() == nil {
			t.Fatal("rendered nil image after motion matrix")
		}

		// A held press that the system cancels chooses nothing.
		tt.Press(three.Bounds.X+three.Bounds.W/2, three.Bounds.Y+three.Bounds.H/2)
		tt.Advance(250 * time.Millisecond)
		tt.CancelPress()
		tt.Advance(200 * time.Millisecond)
		if active != 0 {
			t.Fatalf("cancelled press selected %d; want 0", active)
		}

		// Rapid repeated clicks on different tabs each land once, and the
		// final one remains selected.
		for _, want := range []int{2, 0, 1, 2} {
			label := []string{"One", "Two", "Three"}[want]
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Advance(20 * time.Millisecond)
			if active != want {
				t.Fatalf("rapid click on %s selected %d; want %d", label, active, want)
			}
		}
		tt.Advance(400 * time.Millisecond)

		// Keyboard choice moves selection and focus one step at a time; Home
		// and End reach the ends.
		tt.Key(0, ui.KeyHome)
		if active != 0 {
			t.Fatalf("Home selected %d; want 0", active)
		}
		tt.Key(0, ui.KeyRight)
		if active != 1 {
			t.Fatalf("Right selected %d; want 1", active)
		}
		tt.Key(0, ui.KeyEnd)
		if active != 2 {
			t.Fatalf("End selected %d; want 2", active)
		}
	})

	t.Run("segmented_pending_rejected_and_reduce_motion", func(t *testing.T) {
		active := 0
		pending := 1
		rejectSeq := 0
		items := []segmented.Item{{Label: "Alpha"}, {Label: "Beta"}}
		face := func(_ theme.Theme, _ ui.Color) (ui.Material, ui.Material) {
			return liquid.Material{Style: liquid.Regular, Refraction: 24, Bezel: 12, Specular: true, SoftwareLens: true},
				liquid.Material{Style: liquid.Clear, Refraction: 18, Bezel: 10, Specular: true, SoftwareLens: true}
		}
		tt := ui.NewTesterWith(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(20).Children(func() {
				segmented.New(c, active, items,
					segmented.Pending(pending),
					segmented.Rejected(rejectSeq),
					segmented.LiquidWith(face),
				)
			})
		}, 320, 100, ui.TesterOptions{
			Preferences: ui.Preferences{ReduceMotion: true},
		})
		tt.Advance(100 * time.Millisecond)
		if active != 0 {
			t.Fatalf("Pending should not overwrite active: got %d", active)
		}
		pending = -1
		rejectSeq = 1
		tt.Advance(200 * time.Millisecond)
		if active != 0 || tt.Image() == nil {
			t.Fatalf("Rejected should keep active=0 and render cleanly, got %d", active)
		}
	})

	t.Run("sidebar_short_long_drag_reverse", func(t *testing.T) {
		active := 0
		items := []sidebar.Item{{Label: "Inbox"}, {Label: "Drafts"}, {Label: "Sent"}}
		face := func(theme.Theme) (ui.Material, ui.Material) {
			return liquid.Material{Style: liquid.Regular, Refraction: 24, Bezel: 12, Specular: true, SoftwareLens: true},
				liquid.Material{Style: liquid.Regular, Refraction: 18, Bezel: 10, Specular: true, Nested: true, SoftwareLens: true}
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(20).Children(func() {
				sidebar.New(c, &active, items, sidebar.LiquidWith(face)).Width(180)
			})
		}, 240, 220)
		inbox, _ := tt.AccessByRole(ui.RoleTreeItem, "Inbox")
		drafts, _ := tt.AccessByRole(ui.RoleTreeItem, "Drafts")
		sent, _ := tt.AccessByRole(ui.RoleTreeItem, "Sent")

		// 30 ms short press on Drafts.
		tt.Press(drafts.Bounds.X+drafts.Bounds.W/2, drafts.Bounds.Y+drafts.Bounds.H/2)
		tt.Advance(30 * time.Millisecond)
		tt.Release(drafts.Bounds.X+drafts.Bounds.W/2, drafts.Bounds.Y+drafts.Bounds.H/2)
		tt.Advance(200 * time.Millisecond)
		if active != 1 {
			t.Fatalf("sidebar short press selected %d; want 1", active)
		}

		// 300 ms long press + drag to Sent then reverse back to Inbox.
		tt.Press(drafts.Bounds.X+drafts.Bounds.W/2, drafts.Bounds.Y+drafts.Bounds.H/2)
		tt.Advance(300 * time.Millisecond)
		tt.Move(sent.Bounds.X+sent.Bounds.W/2, sent.Bounds.Y+sent.Bounds.H/2)
		tt.Advance(80 * time.Millisecond)
		tt.Move(inbox.Bounds.X+inbox.Bounds.W/2, inbox.Bounds.Y+inbox.Bounds.H/2)
		tt.Advance(80 * time.Millisecond)
		tt.Release(inbox.Bounds.X+inbox.Bounds.W/2, inbox.Bounds.Y+inbox.Bounds.H/2)
		tt.Advance(400 * time.Millisecond)
		if active != 0 || tt.Image() == nil {
			t.Fatalf("sidebar reversed drag selected %d; want 0", active)
		}

		tt.Press(sent.Bounds.X+sent.Bounds.W/2, sent.Bounds.Y+sent.Bounds.H/2)
		tt.Advance(250 * time.Millisecond)
		tt.CancelPress()
		tt.Advance(200 * time.Millisecond)
		if active != 0 {
			t.Fatalf("sidebar cancelled press selected %d; want 0", active)
		}

		for _, want := range []int{2, 0, 1, 2} {
			label := []string{"Inbox", "Drafts", "Sent"}[want]
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Advance(20 * time.Millisecond)
			if active != want {
				t.Fatalf("sidebar rapid click on %s selected %d; want %d", label, active, want)
			}
		}
		tt.Advance(400 * time.Millisecond)
		tt.Key(0, ui.KeyHome)
		if active != 0 {
			t.Fatalf("sidebar Home selected %d; want 0", active)
		}
		tt.Key(0, ui.KeyDown)
		if active != 1 {
			t.Fatalf("sidebar Down selected %d; want 1", active)
		}
		tt.Key(0, ui.KeyEnd)
		if active != 2 {
			t.Fatalf("sidebar End selected %d; want 2", active)
		}
	})

	t.Run("segmented_short_long_drag_cancel_rapid_and_keyboard", func(t *testing.T) {
		active, calls := 0, 0
		items := []segmented.Item{{Label: "Alpha"}, {Label: "Beta"}, {Label: "Gamma"}}
		face := func(_ theme.Theme, _ ui.Color) (ui.Material, ui.Material) {
			return liquid.Material{Style: liquid.Regular, Refraction: 24, Bezel: 12, Specular: true, SoftwareLens: true},
				liquid.Material{Style: liquid.Clear, Refraction: 18, Bezel: 10, Specular: true, SoftwareLens: true}
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(20).Children(func() {
				segmented.New(c, active, items, segmented.Equal(true), segmented.LiquidWith(face),
					segmented.OnSelect(func(i int) { calls++; active = i }))
			})
		}, 360, 100)
		alpha, _ := tt.AccessByRole(ui.RoleRadio, "Alpha")
		beta, _ := tt.AccessByRole(ui.RoleRadio, "Beta")
		gamma, _ := tt.AccessByRole(ui.RoleRadio, "Gamma")
		center := func(r ui.Rect) (float32, float32) { return r.X + r.W/2, r.Y + r.H/2 }
		bx, by := center(beta.Bounds)
		ax, ay := center(alpha.Bounds)
		gx, gy := center(gamma.Bounds)

		// 30 ms short press.
		tt.Press(bx, by)
		tt.Advance(30 * time.Millisecond)
		tt.Release(bx, by)
		tt.Advance(200 * time.Millisecond)
		if active != 1 || calls != 1 {
			t.Fatalf("segmented short press active=%d calls=%d; want 1, 1", active, calls)
		}

		// 300 ms long press, drag to Gamma then reverse to Alpha.
		tt.Press(bx, by)
		tt.Advance(300 * time.Millisecond)
		tt.Move(gx, gy)
		tt.Advance(80 * time.Millisecond)
		tt.Move(ax, ay)
		tt.Advance(80 * time.Millisecond)
		tt.Release(ax, ay)
		tt.Advance(400 * time.Millisecond)
		if active != 0 {
			t.Fatalf("segmented reversed drag selected %d; want 0", active)
		}

		cancelled := calls
		tt.Press(gx, gy)
		tt.Advance(250 * time.Millisecond)
		tt.CancelPress()
		tt.Advance(200 * time.Millisecond)
		if active != 0 || calls != cancelled {
			t.Fatalf("segmented cancelled press active=%d calls=%d; want 0, %d", active, calls, cancelled)
		}

		for _, want := range []int{2, 0, 1, 2} {
			label := []string{"Alpha", "Beta", "Gamma"}[want]
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Advance(20 * time.Millisecond)
			if active != want {
				t.Fatalf("segmented rapid click on %s selected %d; want %d", label, active, want)
			}
		}
		tt.Advance(400 * time.Millisecond)

		// A radio group moves focus with the keys and commits with Space or
		// Enter; only the explicit commit changes the controlled selection.
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeySpace)
		if active != 0 {
			t.Fatalf("segmented Home+Space selected %d; want 0", active)
		}
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeySpace)
		if active != 1 {
			t.Fatalf("segmented Right+Space selected %d; want 1", active)
		}
		tt.Key(0, ui.KeyEnd)
		tt.Key(0, ui.KeyEnter)
		if active != 2 {
			t.Fatalf("segmented End+Enter selected %d; want 2", active)
		}
		if tt.Image() == nil {
			t.Fatal("segmented matrix rendered a nil image")
		}
	})

	t.Run("reduce_motion_keeps_pointer_selection", func(t *testing.T) {
		// Press feedback may be skipped, but the pointer must still choose.
		tabsActive, sidebarActive, segActive := 0, 0, 0
		tt := ui.NewTesterWith(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(20).Gap(8).Children(func() {
				tabs.New(c, &tabsActive, []tabs.Item{{Label: "Tab one"}, {Label: "Tab two"}}, tabs.Lens(true))
				segmented.New(c, segActive, []segmented.Item{{Label: "Seg one"}, {Label: "Seg two"}},
					segmented.Lens(true), segmented.OnSelect(func(i int) { segActive = i }))
				sidebar.New(c, &sidebarActive, []sidebar.Item{{Label: "Side one"}, {Label: "Side two"}}, sidebar.Lens(true)).Width(180)
			})
		}, 360, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		for label, check := range map[string]func() int{
			"Tab two":  func() int { return tabsActive },
			"Seg two":  func() int { return segActive },
			"Side two": func() int { return sidebarActive },
		} {
			if err := tt.Click(label); err != nil {
				t.Fatalf("reduce-motion click on %q: %v", label, err)
			}
			tt.Frame()
			if got := check(); got != 1 {
				t.Fatalf("reduce-motion click on %q selected %d; want 1", label, got)
			}
			if tt.Image() == nil {
				t.Fatalf("reduce-motion click on %q rendered a nil image", label)
			}
		}
	})
}
