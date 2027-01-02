package fx

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestRipplePressMultiTapAndReduceMotion(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		Ripple(func() {
			ui.ButtonBase().Label("Wave").Style(sty.Width(160), sty.Height(56)).OnClick(func() { clicks++ })
		},
			RippleRadius(14),
			RippleDuration(400*time.Millisecond),
		)
	}, 200, 100)
	defer tt.Close()

	// Multiple rapid clicks on nested button emit overlapping ripples without blocking button clicks.
	before := tt.Stats().Painted
	tt.MoveTo(ui.Point{X: 40, Y: 28})
	tt.ClickAt(ui.Point{X: 40, Y: 28})
	tt.Advance(80 * time.Millisecond)
	if tt.Stats().Painted <= before+1 {
		t.Fatalf("expected active ripple frames after clicking nested button, painted delta=%d", tt.Stats().Painted-before)
	}
	tt.MoveTo(ui.Point{X: 110, Y: 28})
	tt.ClickAt(ui.Point{X: 110, Y: 28})
	tt.Advance(120 * time.Millisecond)
	if clicks != 2 {
		t.Fatalf("clicks = %d, want 2", clicks)
	}

	// Waves expire and stop requesting frames.
	tt.Advance(500 * time.Millisecond)
	idle := tt.Stats()
	tt.Advance(300 * time.Millisecond)
	if n := tt.Stats().Painted - idle.Painted; n != 0 {
		t.Fatalf("expired ripple repainted %d nodes", n)
	}

	// ReduceMotion suppresses waves cleanly.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.ClickAt(ui.Point{X: 80, Y: 28})
	tt.Frame()
	if clicks != 3 {
		t.Fatalf("clicks under ReduceMotion = %d, want 3", clicks)
	}

	assertClean(t, tt)
}

func TestDockProximityMagnificationAndClick(t *testing.T) {
	clicked := ""
	tt := ui.NewTester(func() {
		Dock([]DockItem{
			{Label: "Finder", OnClick: func() { clicked = "Finder" }},
			{Label: "Photos", OnClick: func() { clicked = "Photos" }},
			{Label: "Notes", OnClick: func() { clicked = "Notes" }},
		},
			DockIconSize(40),
			DockMagnification(60),
			DockDistance(120),
			DockLens(false),
		)
	}, 320, 140)
	defer tt.Close()

	r, ok := tt.Find("Photos")
	if !ok {
		t.Fatal("missing Photos dock item")
	}
	baseW := r.W

	// Hovering directly over Photos magnifies it beyond its resting size.
	tt.MoveTo(r.Center())
	tt.Advance(240 * time.Millisecond)
	magR, _ := tt.Find("Photos")
	if magR.W <= baseW+4 {
		t.Fatalf("expected magnification: base=%v hovered=%v", baseW, magR.W)
	}

	// Click triggers item callback.
	if err := tt.Click("Photos"); err != nil {
		t.Fatal(err)
	}
	if clicked != "Photos" {
		t.Fatalf("clicked = %q, want Photos", clicked)
	}

	// Leaving the tray returns the icon to resting size.
	tt.MoveTo(ui.Point{X: 300, Y: 5})
	tt.Advance(360 * time.Millisecond)
	restR, _ := tt.Find("Photos")
	if restR.W > baseW+1 {
		t.Fatalf("expected return to resting size: base=%v rest=%v", baseW, restR.W)
	}

	// ReduceMotion suppresses magnification.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.MoveTo(restR.Center())
	tt.Frame()
	rmR, _ := tt.Find("Photos")
	if rmR.W > baseW+1 {
		t.Fatalf("ReduceMotion magnified dock item: base=%v got=%v", baseW, rmR.W)
	}

	assertClean(t, tt)
}

func TestRadialRevealTransitionAndReduceMotion(t *testing.T) {
	ctrl := NewRadialReveal(false)
	tt := ui.NewTester(func() {
		RadialReveal(ctrl, func(dark bool) {
			lbl := "Light Mode"
			if dark {
				lbl = "Dark Mode"
			}
			ui.Box().Style(sty.Width(240), sty.Height(140)).Children(func() {
				ui.ButtonBase().Label(lbl).Style(sty.Width(120), sty.Height(36))
			})
		}, RadialRevealAnimation(ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.Linear}))
	}, 260, 160)
	defer tt.Close()

	if _, ok := tt.AccessNamed("Light Mode"); !ok {
		t.Fatal("initial Light Mode missing")
	}

	// Trigger radial reveal from a corner point.
	ctrl.Transition(true, ui.Point{X: 200, Y: 30})
	tt.Advance(100 * time.Millisecond)
	tt.Advance(260 * time.Millisecond)
	tt.Frame()

	if !ctrl.Peek() {
		t.Fatal("expected controller at true")
	}
	if _, ok := tt.AccessNamed("Dark Mode"); !ok {
		t.Fatal("settled Dark Mode missing")
	}

	// ReduceMotion swaps immediately.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	ctrl.TransitionCenter(false)
	tt.Frame()
	if _, ok := tt.AccessNamed("Light Mode"); !ok {
		t.Fatal("ReduceMotion Light Mode missing")
	}

	assertClean(t, tt)
}

func TestTextSwapTransitionsAndReduceMotion(t *testing.T) {
	status := ui.NewSignal("Connecting...")
	tt := ui.NewTester(func() {
		TextSwap(status.Get, TextSwapTravel(10), TextSwapBlur(3))
	}, 200, 60)
	defer tt.Close()

	if _, ok := tt.AccessNamed("Connecting..."); !ok {
		t.Fatal("initial accessible text missing")
	}

	status.Set("Syncing...")
	tt.Advance(100 * time.Millisecond)
	if _, ok := tt.AccessNamed("Syncing..."); !ok {
		t.Fatal("updated accessible text missing mid-swap")
	}
	tt.Advance(400 * time.Millisecond)

	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	status.Set("Ready")
	tt.Frame()
	if _, ok := tt.AccessNamed("Ready"); !ok {
		t.Fatal("ReduceMotion accessible text missing")
	}

	assertClean(t, tt)
}

func TestAnimatedListPrependReflowAndReduceMotion(t *testing.T) {
	type entry struct{ id, title string }
	items := []entry{
		{id: "a", title: "First"},
		{id: "b", title: "Second"},
	}
	rev := ui.NewSignal(0)
	setFeed := func(next []entry) {
		items = next
		rev.Set(rev.Peek() + 1)
	}

	tt := ui.NewTester(func() {
		AnimatedList(func() []entry {
			rev.Get()
			return items
		}, func(e entry) string { return e.id }, func(e entry) {
			ui.ButtonBase().Label(e.title).Style(sty.Width(200), sty.Height(48))
		}, ListRowHeight(48), ListGap(8))
	}, 240, 260)
	defer tt.Close()

	rBefore, ok := tt.Find("First")
	if !ok {
		t.Fatal("missing First row")
	}

	// Prepend multiple consecutive items (evicting oldest past cap) and verify
	// every row lands at its exact distinct slot with zero overlap.
	setFeed([]entry{
		{id: "c", title: "Event 3"},
		{id: "a", title: "First"},
		{id: "b", title: "Second"},
	})
	tt.Advance(120 * time.Millisecond)
	setFeed([]entry{
		{id: "d", title: "Event 4"},
		{id: "c", title: "Event 3"},
		{id: "a", title: "First"},
	})
	tt.Advance(120 * time.Millisecond)
	setFeed([]entry{
		{id: "e", title: "Event 5"},
		{id: "d", title: "Event 4"},
		{id: "c", title: "Event 3"},
	})
	tt.Advance(600 * time.Millisecond)

	for i, lbl := range []string{"Event 5", "Event 4", "Event 3"} {
		r, ok := tt.Find(lbl)
		if !ok {
			t.Fatalf("missing row %q after consecutive prepends", lbl)
		}
		wantY := rBefore.Y + float32(i)*56
		if diff := r.Y - wantY; diff < -1 || diff > 1 {
			t.Fatalf("row %q Y=%v, want %v (overlap regression)", lbl, r.Y, wantY)
		}
	}

	// ReduceMotion snaps immediately on reset.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	setFeed([]entry{
		{id: "a", title: "First"},
		{id: "b", title: "Second"},
	})
	tt.Frame()
	rSnapped, _ := tt.Find("First")
	if diff := rSnapped.Y - rBefore.Y; diff < -1 || diff > 1 {
		t.Fatalf("ReduceMotion snap y=%v, want %v", rSnapped.Y, rBefore.Y)
	}

	assertClean(t, tt)
}
