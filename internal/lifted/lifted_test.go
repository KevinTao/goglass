package lifted_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/sidebar"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/internal/lifted"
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
		active := ui.NewSignal(0)
		items := []tabs.Item{{Label: "One"}, {Label: "Two"}, {Label: "Three"}}
		face := func(theme.Theme) (ui.Material, ui.Material) {
			return liquid.Material{Style: liquid.Regular, Refraction: 24, Bezel: 12, Specular: true, SoftwareLens: true},
				liquid.Material{Style: liquid.Regular, Refraction: 18, Bezel: 10, Specular: true, Nested: true, SoftwareLens: true}
		}
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
				tabs.New(active, items, tabs.LiquidWith(face))
			})
		}, 360, 100)
		one, _ := tt.AccessByRole(ui.RoleTab, "One")
		two, _ := tt.AccessByRole(ui.RoleTab, "Two")
		three, _ := tt.AccessByRole(ui.RoleTab, "Three")

		// 30 ms short press on Two.
		tt.Press(ui.Point{X: two.Bounds.X + two.Bounds.W/2, Y: two.Bounds.Y + two.Bounds.H/2}, 0)
		tt.Advance(30 * time.Millisecond)
		tt.Release(ui.Point{X: two.Bounds.X + two.Bounds.W/2, Y: two.Bounds.Y + two.Bounds.H/2})
		tt.Advance(200 * time.Millisecond)
		if active.Peek() != 1 {
			t.Fatalf("short press selected %d; want 1", active.Peek())
		}

		// 300 ms long press + drag to Three then reverse back to One.
		tt.Press(ui.Point{X: two.Bounds.X + two.Bounds.W/2, Y: two.Bounds.Y + two.Bounds.H/2}, 0)
		tt.Advance(300 * time.Millisecond)
		tt.MoveTo(ui.Point{X: three.Bounds.X + three.Bounds.W/2, Y: three.Bounds.Y + three.Bounds.H/2})
		tt.Advance(80 * time.Millisecond)
		tt.MoveTo(ui.Point{X: one.Bounds.X + one.Bounds.W/2, Y: one.Bounds.Y + one.Bounds.H/2})
		tt.Advance(80 * time.Millisecond)
		tt.Release(ui.Point{X: one.Bounds.X + one.Bounds.W/2, Y: one.Bounds.Y + one.Bounds.H/2})
		tt.Advance(400 * time.Millisecond)
		if active.Peek() != 0 {
			t.Fatalf("reversed drag selected %d; want 0", active.Peek())
		}
		if tt.Image() == nil {
			t.Fatal("rendered nil image after motion matrix")
		}

		// A held press that the system cancels chooses nothing.
		tt.Press(ui.Point{X: three.Bounds.X + three.Bounds.W/2, Y: three.Bounds.Y + three.Bounds.H/2}, 0)
		tt.Advance(250 * time.Millisecond)
		tt.CancelPress()
		tt.Advance(200 * time.Millisecond)
		if active.Peek() != 0 {
			t.Fatalf("cancelled press selected %d; want 0", active.Peek())
		}

		// Rapid repeated clicks on different tabs each land once, and the
		// final one remains selected.
		for _, want := range []int{2, 0, 1, 2} {
			label := []string{"One", "Two", "Three"}[want]
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Advance(20 * time.Millisecond)
			if active.Peek() != want {
				t.Fatalf("rapid click on %s selected %d; want %d", label, active.Peek(), want)
			}
		}
		tt.Advance(400 * time.Millisecond)

		// Keyboard choice moves selection and focus one step at a time; Home
		// and End reach the ends.
		tt.Key(0, ui.KeyHome)
		if active.Peek() != 0 {
			t.Fatalf("Home selected %d; want 0", active.Peek())
		}
		tt.Key(0, ui.KeyRight)
		if active.Peek() != 1 {
			t.Fatalf("Right selected %d; want 1", active.Peek())
		}
		tt.Key(0, ui.KeyEnd)
		if active.Peek() != 2 {
			t.Fatalf("End selected %d; want 2", active.Peek())
		}
	})

	t.Run("segmented_pending_rejected_and_reduce_motion", func(t *testing.T) {
		active := ui.NewSignal(0)
		pending := ui.NewSignal(1)
		rejectSeq := ui.NewSignal(0)
		items := []segmented.Item{{Label: "Alpha"}, {Label: "Beta"}}
		face := func(_ theme.Theme, _ sty.Color) (ui.Material, ui.Material) {
			return liquid.Material{Style: liquid.Regular, Refraction: 24, Bezel: 12, Specular: true, SoftwareLens: true},
				liquid.Material{Style: liquid.Clear, Refraction: 18, Bezel: 10, Specular: true, SoftwareLens: true}
		}
		tt := ui.NewTesterWith(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
				segmented.New(active, items,
					segmented.Pending(pending),
					segmented.Rejected(rejectSeq),
					segmented.LiquidWith(face),
				)
			})
		}, 320, 100, ui.TesterOptions{
			Preferences: ui.Preferences{ReduceMotion: true},
		})
		tt.Advance(100 * time.Millisecond)
		if active.Peek() != 0 {
			t.Fatalf("Pending should not overwrite active: got %d", active.Peek())
		}
		pending.Set(-1)
		rejectSeq.Set(1)
		tt.Advance(200 * time.Millisecond)
		if active.Peek() != 0 || tt.Image() == nil {
			t.Fatalf("Rejected should keep active=0 and render cleanly, got %d", active.Peek())
		}
	})

	t.Run("sidebar_short_long_drag_reverse", func(t *testing.T) {
		active := ui.NewSignal(0)
		items := []sidebar.Item{{Label: "Inbox"}, {Label: "Drafts"}, {Label: "Sent"}}
		face := func(theme.Theme) (ui.Material, ui.Material) {
			return liquid.Material{Style: liquid.Regular, Refraction: 24, Bezel: 12, Specular: true, SoftwareLens: true},
				liquid.Material{Style: liquid.Regular, Refraction: 18, Bezel: 10, Specular: true, Nested: true, SoftwareLens: true}
		}
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
				sidebar.New(active, items, sidebar.LiquidWith(face)).Style(sty.Width(180))
			})
		}, 240, 220)
		inbox, _ := tt.AccessByRole(ui.RoleTreeItem, "Inbox")
		drafts, _ := tt.AccessByRole(ui.RoleTreeItem, "Drafts")
		sent, _ := tt.AccessByRole(ui.RoleTreeItem, "Sent")

		// 30 ms short press on Drafts.
		tt.Press(ui.Point{X: drafts.Bounds.X + drafts.Bounds.W/2, Y: drafts.Bounds.Y + drafts.Bounds.H/2}, 0)
		tt.Advance(30 * time.Millisecond)
		tt.Release(ui.Point{X: drafts.Bounds.X + drafts.Bounds.W/2, Y: drafts.Bounds.Y + drafts.Bounds.H/2})
		tt.Advance(200 * time.Millisecond)
		if active.Peek() != 1 {
			t.Fatalf("sidebar short press selected %d; want 1", active.Peek())
		}

		// 300 ms long press + drag to Sent then reverse back to Inbox.
		tt.Press(ui.Point{X: drafts.Bounds.X + drafts.Bounds.W/2, Y: drafts.Bounds.Y + drafts.Bounds.H/2}, 0)
		tt.Advance(300 * time.Millisecond)
		tt.MoveTo(ui.Point{X: sent.Bounds.X + sent.Bounds.W/2, Y: sent.Bounds.Y + sent.Bounds.H/2})
		tt.Advance(80 * time.Millisecond)
		tt.MoveTo(ui.Point{X: inbox.Bounds.X + inbox.Bounds.W/2, Y: inbox.Bounds.Y + inbox.Bounds.H/2})
		tt.Advance(80 * time.Millisecond)
		tt.Release(ui.Point{X: inbox.Bounds.X + inbox.Bounds.W/2, Y: inbox.Bounds.Y + inbox.Bounds.H/2})
		tt.Advance(400 * time.Millisecond)
		if active.Peek() != 0 || tt.Image() == nil {
			t.Fatalf("sidebar reversed drag selected %d; want 0", active.Peek())
		}

		tt.Press(ui.Point{X: sent.Bounds.X + sent.Bounds.W/2, Y: sent.Bounds.Y + sent.Bounds.H/2}, 0)
		tt.Advance(250 * time.Millisecond)
		tt.CancelPress()
		tt.Advance(200 * time.Millisecond)
		if active.Peek() != 0 {
			t.Fatalf("sidebar cancelled press selected %d; want 0", active.Peek())
		}

		for _, want := range []int{2, 0, 1, 2} {
			label := []string{"Inbox", "Drafts", "Sent"}[want]
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Advance(20 * time.Millisecond)
			if active.Peek() != want {
				t.Fatalf("sidebar rapid click on %s selected %d; want %d", label, active.Peek(), want)
			}
		}
		tt.Advance(400 * time.Millisecond)
		tt.Key(0, ui.KeyHome)
		if active.Peek() != 0 {
			t.Fatalf("sidebar Home selected %d; want 0", active.Peek())
		}
		tt.Key(0, ui.KeyDown)
		if active.Peek() != 1 {
			t.Fatalf("sidebar Down selected %d; want 1", active.Peek())
		}
		tt.Key(0, ui.KeyEnd)
		if active.Peek() != 2 {
			t.Fatalf("sidebar End selected %d; want 2", active.Peek())
		}
	})

	t.Run("segmented_short_long_drag_cancel_rapid_and_keyboard", func(t *testing.T) {
		active, calls := ui.NewSignal(0), 0
		items := []segmented.Item{{Label: "Alpha"}, {Label: "Beta"}, {Label: "Gamma"}}
		face := func(_ theme.Theme, _ sty.Color) (ui.Material, ui.Material) {
			return liquid.Material{Style: liquid.Regular, Refraction: 24, Bezel: 12, Specular: true, SoftwareLens: true},
				liquid.Material{Style: liquid.Clear, Refraction: 18, Bezel: 10, Specular: true, SoftwareLens: true}
		}
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
				segmented.New(active, items, segmented.Equal(true), segmented.LiquidWith(face),
					segmented.OnSelect(func(i int) { calls++; active.Set(i) }))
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
		tt.Press(ui.Point{X: bx, Y: by}, 0)
		tt.Advance(30 * time.Millisecond)
		tt.Release(ui.Point{X: bx, Y: by})
		tt.Advance(200 * time.Millisecond)
		if active.Peek() != 1 || calls != 1 {
			t.Fatalf("segmented short press active=%d calls=%d; want 1, 1", active.Peek(), calls)
		}

		// 300 ms long press, drag to Gamma then reverse to Alpha.
		tt.Press(ui.Point{X: bx, Y: by}, 0)
		tt.Advance(300 * time.Millisecond)
		tt.MoveTo(ui.Point{X: gx, Y: gy})
		tt.Advance(80 * time.Millisecond)
		tt.MoveTo(ui.Point{X: ax, Y: ay})
		tt.Advance(80 * time.Millisecond)
		tt.Release(ui.Point{X: ax, Y: ay})
		tt.Advance(400 * time.Millisecond)
		if active.Peek() != 0 {
			t.Fatalf("segmented reversed drag selected %d; want 0", active.Peek())
		}

		cancelled := calls
		tt.Press(ui.Point{X: gx, Y: gy}, 0)
		tt.Advance(250 * time.Millisecond)
		tt.CancelPress()
		tt.Advance(200 * time.Millisecond)
		if active.Peek() != 0 || calls != cancelled {
			t.Fatalf("segmented cancelled press active=%d calls=%d; want 0, %d", active.Peek(), calls, cancelled)
		}

		for _, want := range []int{2, 0, 1, 2} {
			label := []string{"Alpha", "Beta", "Gamma"}[want]
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Advance(20 * time.Millisecond)
			if active.Peek() != want {
				t.Fatalf("segmented rapid click on %s selected %d; want %d", label, active.Peek(), want)
			}
		}
		tt.Advance(400 * time.Millisecond)

		// A radio group moves focus with the keys and commits with Space or
		// Enter; only the explicit commit changes the controlled selection.
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeySpace)
		if active.Peek() != 0 {
			t.Fatalf("segmented Home+Space selected %d; want 0", active.Peek())
		}
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeySpace)
		if active.Peek() != 1 {
			t.Fatalf("segmented Right+Space selected %d; want 1", active.Peek())
		}
		tt.Key(0, ui.KeyEnd)
		tt.Key(0, ui.KeyEnter)
		if active.Peek() != 2 {
			t.Fatalf("segmented End+Enter selected %d; want 2", active.Peek())
		}
		if tt.Image() == nil {
			t.Fatal("segmented matrix rendered a nil image")
		}
	})

	t.Run("reduce_motion_keeps_pointer_selection", func(t *testing.T) {
		// Press feedback may be skipped, but the pointer must still choose.
		tabsActive, sidebarActive, segActive := ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
		tt := ui.NewTesterWith(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(8)).Children(func() {
				tabs.New(tabsActive, []tabs.Item{{Label: "Tab one"}, {Label: "Tab two"}}, tabs.Lens(true))
				segmented.New(segActive, []segmented.Item{{Label: "Seg one"}, {Label: "Seg two"}},
					segmented.Lens(true), segmented.OnSelect(func(i int) { segActive.Set(i) }))
				sidebar.New(sidebarActive, []sidebar.Item{{Label: "Side one"}, {Label: "Side two"}}, sidebar.Lens(true)).Style(sty.Width(180))
			})
		}, 360, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		for label, check := range map[string]func() int{
			"Tab two":  func() int { return tabsActive.Peek() },
			"Seg two":  func() int { return segActive.Peek() },
			"Side two": func() int { return sidebarActive.Peek() },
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

// Release must decouple the lens from the elastic indicator even if another
// press interrupts the fade. Exercise the real frame loop, including the
// positive rebound that used to re-enable glass after it had disappeared.
func TestGlassFadesOnceWhilePaneBounces(t *testing.T) {
	var f *lifted.Feedback
	var pane *lifted.Pane
	var host ui.Element
	tt := ui.NewTester(func() {
		host = ui.Box()
		f = lifted.NewFeedback()
		pane = lifted.NewPane()
	}, 120, 40)
	defer tt.Close()
	tick := func(held bool) {
		f.Update(pane, host, nil, held, held, 1.03)
		tt.Frame()
	}
	for _, held := range []int{16, 5, 16} {
		for range held {
			tick(true)
		}
		if f.Glass.Peek() <= 0 {
			t.Fatal("press did not engage glass")
		}
		prev, prevLight := f.Glass.Peek(), f.Light.Peek()
		negative, rebounded := false, false
		frames := 48
		if held == 5 {
			frames = 4 // press again while the lens is fading
		}
		for i := range frames {
			tick(false)
			glass, light := f.Glass.Peek(), f.Light.Peek()
			if glass > prev || light > prevLight || glass < 0 || light < 0 {
				t.Fatalf("release frame %d: glass %g -> %g, light %g -> %g", i, prev, glass, prevLight, light)
			}
			prev, prevLight = glass, light
			if f.Bloom.Peek() < 0 {
				negative = true
			}
			if negative && f.Bloom.Peek() > .01 {
				rebounded = true
			}
		}
		if frames == 48 && (!rebounded || f.Moving() || prev != 0 || prevLight != 0) {
			t.Fatalf("rebound=%v moving=%v glass=%v light=%v", rebounded, f.Moving(), prev, prevLight)
		}
	}
}
