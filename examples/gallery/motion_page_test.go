package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMotionGalleryPage(t *testing.T) {
	app := newDemo()
	app.page.Set(pageMotion)

	tt := ui.NewTester(func() {
		app.view()
	}, 1180, 900)
	defer tt.Close()

	tt.Frame()

	// Exercise Spring Presets race toggle.
	app.motionLab.raceTarget.Set(true)
	tt.Advance(120 * time.Millisecond)

	// Exercise PhaseAnimator trigger.
	app.motionLab.shakeCount.Set(1)
	app.motionLab.favCount.Set(1)
	tt.Advance(180 * time.Millisecond)

	// Exercise NumericText rolling counter across digit boundary.
	app.motionLab.balance.Set(99)
	tt.Frame()
	app.motionLab.balance.Set(100)
	tt.Advance(120 * time.Millisecond)

	// Exercise fx.Show and fx.Switch.
	app.motionLab.fxOpen.Set(false)
	app.motionLab.fxTab.Set(1)
	tt.Advance(240 * time.Millisecond)
	app.motionLab.fxOpen.Set(true)
	app.motionLab.fxTab.Set(2)
	tt.Advance(300 * time.Millisecond)

	// Exercise NavigationStack push/pop.
	app.motionLab.navStack.Push("Detail #1")
	tt.Advance(180 * time.Millisecond)
	app.motionLab.navStack.Pop()
	tt.Advance(300 * time.Millisecond)

	// Exercise Multi-Detent Sheet open, expand, and close.
	app.motionLab.sheetOpen.Set(true)
	tt.Advance(180 * time.Millisecond)
	app.motionLab.sheetDetent.Set(1)
	tt.Advance(180 * time.Millisecond)
	app.motionLab.sheetOpen.Set(false)
	tt.Advance(300 * time.Millisecond)

	// Exercise ZoomRoute Hero transition.
	app.motionLab.zoomSel.Set("Aurora")
	tt.Advance(180 * time.Millisecond)
	app.motionLab.zoomSel.Set("")
	tt.Advance(180 * time.Millisecond)

	// Exercise LiquidContainer morph.
	app.motionLab.liquidOpen.Set(true)
	tt.Advance(180 * time.Millisecond)
	app.motionLab.liquidOpen.Set(false)
	tt.Advance(240 * time.Millisecond)

	// Exercise BlurFade preset and Glare sweep.
	app.motionLab.fxPreset.Set(1)
	app.motionLab.fxOpen.Set(false)
	tt.Advance(160 * time.Millisecond)
	app.motionLab.fxOpen.Set(true)
	tt.Advance(240 * time.Millisecond)

	app.motionLab.glareCount.Set(1)
	tt.Advance(160 * time.Millisecond)

	// Exercise promoted Ripple, RadialReveal, and TextSwap demos.
	app.motionLab.rippleCount.Set(1)
	tt.Advance(120 * time.Millisecond)
	app.motionLab.revealCtrl.TransitionCenter(true)
	tt.Advance(360 * time.Millisecond)
	app.motionLab.statusIdx.Set(1)
	tt.Advance(160 * time.Millisecond)

	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
		t.Fatalf("reactive hygiene violations on Motion page: untracked=%v owned=%v static=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

// Use actual input here. Setting demo signals alone bypasses pointer capture,
// wheel routing and keyboard focus in the surrounding gallery.
func TestMotionGalleryInput(t *testing.T) {
	app := newDemo()
	app.page.Set(pageMotion)
	app.skin.Set(skinLens)
	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()
	lab := &app.motionLab
	find := func(label string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		return r
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	show := func(label string) {
		t.Helper()
		tt.Scroll(ui.Point{X: width - 80, Y: height / 2}, 0, find(label).Y-160)
		tt.Advance(300 * time.Millisecond)
	}
	tt.Advance(time.Second)
	idle := tt.Stats()
	tt.Advance(1400 * time.Millisecond)
	if n := tt.Stats().Painted - idle.Painted; n != 0 {
		t.Errorf("offscreen pulse repainted %d nodes", n)
	}

	show("Fling Left")
	rail := find("Fling Left")
	start := ui.Point{X: rail.X + 30, Y: rail.Y + 60}
	end := ui.Point{X: start.X + 163, Y: start.Y}
	tt.Press(start, 0)
	tt.MoveTo(end)
	tt.Advance(250 * time.Millisecond)
	tt.Release(end)
	tt.Advance(time.Second)
	if got := lab.detentIdx.Peek(); got != 1 {
		t.Errorf("paused drag landed on stop %d", got)
	}
	tt.Press(end, 0)
	tt.MoveTo(start)
	tt.CancelPress()
	tt.Advance(time.Second)
	if got := lab.detentIdx.Peek(); got != 1 {
		t.Errorf("canceled drag committed stop %d", got)
	}

	show("Open Sheet")
	click("Open Sheet")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if lab.sheetOpen.Peek() {
		t.Fatal("Escape did not dismiss sheet from external launcher")
	}

	show("Hero zoom")
	click("Glacier")
	tt.Frame()
	if lab.zoomSel.Peek() != "Glacier" {
		t.Fatal("hero did not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if lab.zoomSel.Peek() != "" {
		t.Fatal("Escape did not dismiss hero")
	}

	show("Scroll transition")
	center := find("01 · Dawn").Center()
	tt.Scroll(center, 190, 0)
	tt.Advance(time.Second)
	if x := find("02 · Mist").Center().X - center.X; x < -1 || x > 1 {
		t.Errorf("wheel missed center by %v", x)
	}
	click("03 · Glass")
	tt.Advance(time.Second)
	if x := find("03 · Glass").Center().X - center.X; x < -1 || x > 1 {
		t.Errorf("click missed center by %v", x)
	}
	click("Liquid Pill")
	tt.Advance(time.Second)
	if !lab.liquidOpen.Peek() {
		t.Error("pill did not open")
	}
	y := find("Trailing").Y
	click("Trailing")
	tt.Advance(time.Second)
	if diff := find("Trailing").Y - y; diff < -1 || diff > 1 {
		t.Errorf("switching morph direction shifted the page by %v", diff)
	}
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
		t.Fatalf("untracked=%v owned=%v static=%v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}
