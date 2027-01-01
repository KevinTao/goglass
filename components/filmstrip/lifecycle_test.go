package filmstrip_test

import (
	"bytes"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/filmstrip"
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/theme"
)

func TestLifecycleDynamicCountAndReactiveSkin(t *testing.T) {
	thumb := sampleThumb(55, 95, 135)
	active := ui.NewSignal(15)
	count := ui.NewSignal(20)
	skin := ui.NewSignal(theme.SkinLens)
	disabled := ui.NewSignal(false)
	autoHide := ui.NewSignal(false)
	frameless := ui.NewSignal(false)
	clearGlass := ui.NewSignal(true)
	visible := ui.NewSignal(true)

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			ui.Show(visible.Get, func() {
				filmstrip.New(active, count, func(i int) filmstrip.Item {
					return filmstrip.Item{Image: thumb}
				},
					filmstrip.Skin(skin),
					filmstrip.Frameless(frameless),
					filmstrip.ClearGlass(clearGlass),
					filmstrip.Disabled(disabled),
					filmstrip.AutoHide(autoHide),
				).Style(sty.Width(520))
			})
		})
	}
	tt := ui.NewTester(view, 560, 140)
	tt.Frame()

	// Shrink count below active: active must clamp cleanly.
	count.Set(5)
	tt.Frame()
	if active.Peek() != 4 {
		t.Fatalf("expected active to clamp to 4 when count=5, got %d", active.Peek())
	}

	// Shrink count to 0: active resets to 0 and renders cleanly without panic.
	count.Set(0)
	tt.Frame()
	if active.Peek() != 0 {
		t.Fatalf("expected active=0 when count=0, got %d", active.Peek())
	}
	if tt.Image() == nil {
		t.Fatal("nil image when count=0")
	}

	// Repopulate to 2400 and switch skins in place.
	count.Set(2400)
	active.Set(500)
	for _, sk := range []theme.Skin{theme.SkinSolid, theme.SkinLiquid, theme.SkinLens} {
		skin.Set(sk)
		tt.Advance(50 * time.Millisecond)
		if tt.Image() == nil {
			t.Fatalf("nil image after switching skin to %v", sk)
		}
	}

	// Toggle Frameless, ClearGlass, AutoHide and Disabled reactively.
	frameless.Set(true)
	clearGlass.Set(false)
	tt.Advance(50 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("nil image in frameless frosted mode")
	}
	clearGlass.Set(true)
	frameless.Set(false)
	autoHide.Set(true)
	disabled.Set(true)
	tt.Advance(100 * time.Millisecond)
	disabled.Set(false)
	autoHide.Set(false)
	tt.Advance(100 * time.Millisecond)

	// Unmount and remount cleanly.
	visible.Set(false)
	tt.Frame()
	visible.Set(true)
	tt.Frame()
	if tt.Image() == nil {
		t.Fatal("nil image after remount")
	}
}

func TestScrubInterruptedByDisableOrEmpty(t *testing.T) {
	for _, why := range []string{"disable", "empty"} {
		t.Run(why, func(t *testing.T) {
			active, count := ui.NewSignal(0), ui.NewSignal(50)
			disabled := ui.NewSignal(false)
			starts, ends := 0, 0
			tt := ui.NewTester(func() {
				ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
					filmstrip.New(active, count, nil, filmstrip.Disabled(disabled),
						filmstrip.OnScrubStart(func(int) { starts++ }),
						filmstrip.OnScrubEnd(func(int) { ends++ })).Style(sty.Width(520))
				})
			}, 560, 140)
			defer tt.Close()
			tt.Advance(time.Second)
			tt.Press(ui.Point{X: 100, Y: 50}, 0)
			pt := ui.Point{X: 380, Y: 50}
			tt.MoveTo(pt)
			tt.Advance(180 * time.Millisecond)
			if starts != 1 || ends != 0 {
				t.Fatalf("expected one active scrub, got %d/%d", starts, ends)
			}
			if why == "disable" {
				disabled.Set(true)
			} else {
				count.Set(0)
			}
			tt.Frame()
			if ends != 1 {
				t.Errorf("scrub still active after %s", why)
			}
			tt.Release(pt)
			tt.Advance(2 * time.Second)
			if ends != 1 || tt.FrameRequested() {
				t.Errorf("scrub ends %d, frame requested %t", ends, tt.FrameRequested())
			}
		})
	}
}

func TestScrubRestsAndWakesWithoutLosingCapture(t *testing.T) {
	active := ui.NewSignal(0)
	policy := ui.NewSignal(feedback.Full)
	thumb := sampleThumb(60, 115, 160)
	ends := 0
	tt := ui.NewTester(func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			filmstrip.New(active, 50, func(int) filmstrip.Item { return filmstrip.Item{Image: thumb} },
				filmstrip.Feedback(policy.Get), filmstrip.OnScrubEnd(func(int) { ends++ })).Style(sty.Width(520))
		})
	}, 560, 140)
	defer tt.Close()
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: 100, Y: 50}, 0)
	tt.MoveTo(ui.Point{X: 280, Y: 50})
	rest := func() []byte {
		tt.Advance(2 * time.Second)
		if tt.FrameRequested() {
			t.Error("still requesting frames with stationary pointer")
		}
		return tt.Image().Pix
	}
	full := rest()
	current := active.Peek()
	policy.Set(feedback.Off)
	off := rest()
	if bytes.Equal(full, off) {
		t.Error("disabling feedback left the loupe unchanged")
	}
	policy.Set(feedback.Full)
	if bytes.Equal(rest(), off) || active.Peek() != current || ends != 0 {
		t.Error("feedback change lost the lens or interrupted the drag")
	}
	tt.MoveTo(ui.Point{X: 550, Y: 50})
	edge := active.Peek()
	tt.Advance(450 * time.Millisecond)
	if active.Peek() <= edge {
		t.Errorf("edge scroll did not resume: %d -> %d", edge, active.Peek())
	}
	tt.CancelPress()
	tt.Advance(2 * time.Second)
	if ends != 1 || tt.FrameRequested() {
		t.Errorf("cancel left %d ends, frame requested %t", ends, tt.FrameRequested())
	}
}
