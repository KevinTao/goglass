package lifted_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/internal/lifted"
)

// Read the actual rendered text so a stale selection binding or cached
// foreground cannot silently break preview while the pane moves correctly.
func TestPreviewFollowsTheLensBeforeCommit(t *testing.T) {
	for _, kind := range []string{"tabs", "segmented"} {
		t.Run(kind, func(t *testing.T) {
			active := ui.NewSignal(0)
			changes := 0
			role := ui.RoleTab
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Padding(24), sty.Background(sty.RGB(220, 230, 240))).Children(func() {
					if kind == "tabs" {
						tabs.New(active, tabs.Labels("First", "Second", "Third"), tabs.Solid(true), tabs.OnChange(func(int) { changes++ }))
					} else {
						role = ui.RoleRadio
						segmented.New(active, segmented.Labels("First", "Second", "Third"), segmented.Solid(true), segmented.OnSelect(func(int) { changes++ }))
					}
				})
			}, 340, 100)
			defer tt.Close()
			tt.SetScale(2)
			tt.Advance(time.Second)
			bounds := func(name string) ui.Rect {
				item, ok := tt.AccessByRole(role, name)
				if !ok {
					t.Fatal("missing", name)
				}
				return item.Bounds
			}
			ink := func(label string) uint8 {
				r := bounds(label)
				img := tt.Image()
				darkest := uint8(255)
				for y := int(2*r.Y) + 10; y < int(2*(r.Y+r.H))-10; y++ {
					for x := int(2*r.X) + 8; x < int(2*(r.X+r.W))-8; x++ {
						darkest = min(darkest, img.RGBAAt(x, y).R)
					}
				}
				return darkest
			}
			tt.Press(bounds("First").Center(), 0)
			tt.Advance(300 * time.Millisecond)
			for _, label := range []string{"Third", "Second"} {
				tt.MoveTo(bounds(label).Center())
				tt.Advance(350 * time.Millisecond)
				if a, b := ink("First"), ink(label); int(a)-int(b) < 30 || active.Peek() != 0 || changes != 0 {
					t.Fatalf("preview %s: first=%d preview=%d selected=%d changes=%d", label, a, b, active.Peek(), changes)
				}
			}
			tt.CancelPress()
			tt.MoveTo(ui.Point{})
			tt.Advance(time.Second)
			if ink("First") >= ink("Second") || changes != 0 || active.Peek() != 0 {
				t.Fatal("cancel did not restore the committed item")
			}
		})
	}
}

func TestProgrammaticChoiceDoesNotLiftTray(t *testing.T) {
	active := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Padding(20)).Children(func() {
			tabs.New(active, tabs.Labels("First", "Second"))
		})
	}, 300, 100)
	defer tt.Close()
	width := func() float32 {
		list, ok := tt.AccessByRole(ui.RoleTabList, "Sections")
		if !ok {
			t.Fatal("missing tab list")
		}
		return list.Bounds.W
	}
	tt.Advance(time.Second)
	before := width()
	active.Set(1)
	for range 24 {
		tt.Frame()
		if w := width(); w != before {
			t.Fatalf("selection alone grew the tray from %g to %g", before, w)
		}
	}
}

func TestLiftGateAcceptance(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// 1. Quick 32ms tap on the already-selected tab (Near: true) must not bloom.
	var g lifted.LiftGate
	open, waiting := g.Step(t0, lifted.LiftInput{Down: true, Held: true})
	if open || !waiting {
		t.Fatalf("at 0ms: open=%v waiting=%v; want false, true", open, waiting)
	}
	open, waiting = g.Step(t0.Add(32*time.Millisecond), lifted.LiftInput{Up: true, Near: true})
	if open || waiting {
		t.Fatalf("32ms quick tap on current tab: open=%v waiting=%v; want false, false", open, waiting)
	}

	// 1b. Quick 32ms click on a different tab (Near: false) blooms into clear glass during travel.
	g.Reset()
	g.Step(t0, lifted.LiftInput{Down: true, Held: true})
	open, waiting = g.Step(t0.Add(32*time.Millisecond), lifted.LiftInput{Up: true, Near: false})
	if !open || !waiting {
		t.Fatalf("32ms click on far tab: open=%v waiting=%v; want true, true", open, waiting)
	}

	// 2. Released at 80ms while far; nears target at 240ms -> stays open until 240ms.
	g.Reset()
	g.Step(t0, lifted.LiftInput{Down: true, Held: true})
	open, _ = g.Step(t0.Add(50*time.Millisecond), lifted.LiftInput{Held: true})
	if !open {
		t.Fatal("expected open after 50ms hold")
	}
	open, waiting = g.Step(t0.Add(80*time.Millisecond), lifted.LiftInput{Up: true, Near: false})
	if !open || !waiting {
		t.Fatalf("80ms far release: open=%v waiting=%v; want true, true", open, waiting)
	}
	open, _ = g.Step(t0.Add(160*time.Millisecond), lifted.LiftInput{Near: true})
	if !open {
		t.Fatal("expected open before 180ms minimum hang even when near")
	}
	open, waiting = g.Step(t0.Add(240*time.Millisecond), lifted.LiftInput{Near: true})
	if open || waiting {
		t.Fatalf("240ms near target: open=%v waiting=%v; want false, false", open, waiting)
	}

	// 3. Held 550ms and already near target -> drops immediately on release.
	g.Reset()
	g.Step(t0, lifted.LiftInput{Down: true, Held: true})
	g.Step(t0.Add(550*time.Millisecond), lifted.LiftInput{Held: true, Near: true})
	open, waiting = g.Step(t0.Add(550*time.Millisecond), lifted.LiftInput{Up: true, Near: true})
	if open || waiting {
		t.Fatalf("550ms near release: open=%v waiting=%v; want false, false", open, waiting)
	}

	// 4. Abort resets immediately.
	g.Reset()
	g.Step(t0, lifted.LiftInput{Down: true, Held: true})
	g.Step(t0.Add(60*time.Millisecond), lifted.LiftInput{Held: true})
	open, waiting = g.Step(t0.Add(70*time.Millisecond), lifted.LiftInput{Abort: true})
	if open || waiting {
		t.Fatalf("abort: open=%v waiting=%v; want false, false", open, waiting)
	}
}
