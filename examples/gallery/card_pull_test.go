package main

import (
	"image/color"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestCardPullClick(t *testing.T) {
	app := newDemo()
	app.page.Set(pagePopup)
	app.popupMode.Set(popupDrop)
	tt := ui.NewTester(app.view, minWidth, minHeight)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	for shape, label := range []string{"Long", "Short", "Circle"} {
		click(label)
		for edge, name := range []string{"Top", "Bottom", "Left", "Right"} {
			click(name)
			tt.Advance(300 * time.Millisecond)
			bar, ok := tt.AccessByRole(ui.RoleButton, "Quick transfer")
			if !ok || app.cardPull.edge.Peek() != edge || app.cardPull.shape.Peek() != shape {
				t.Fatalf("missing %s %s button", name, label)
			}
			w, h := bar.Bounds.W, bar.Bounds.H
			ratio := max(w, h) / min(w, h)
			want := [...]float32{252.0 / 44, 112.0 / 44, 1}[shape]
			if ratio < want-.05 || ratio > want+.05 {
				t.Fatalf("%s %s trigger bounds: %+v", name, label, bar.Bounds)
			}
			x, y := bar.Bounds.X+bar.Bounds.W/2, bar.Bounds.Y+bar.Bounds.H/2
			tt.ClickAt(ui.Point{X: x, Y: y})
			tt.Advance(180 * time.Millisecond)
			if !app.cardPull.Open || !app.cardPull.Running() {
				t.Fatalf("%s did not start", name)
			}
			if _, ok := tt.AccessNamed("Close transfer"); ok {
				t.Fatal("panel active before separation")
			}
			tt.Advance(time.Second)
			person, ok := tt.AccessNamed("Sam Ortiz")
			if !ok {
				t.Fatalf("%s did not open", name)
			}
			rect := person.Bounds
			if !([...]bool{rect.Y > y, rect.Y < y, rect.X > x, rect.X < x}[edge]) {
				t.Fatalf("panel opened on wrong side from %s: %+v, %+v", name, bar.Bounds, rect)
			}
			click("Sam Ortiz")
			if app.cardPull.recipient.Peek() != 2 {
				t.Fatal("selection failed")
			}
			click([]string{"Close transfer", "Done", "Quick transfer", "Close transfer"}[edge])
			tt.Advance(time.Second)
			if app.cardPull.Open || app.cardPull.Progress() != 0 {
				t.Fatalf("%s failed to close", name)
			}
		}
	}
}

func TestCardPullReversalAndReducedMotion(t *testing.T) {
	app := newDemo()
	app.page.Set(pagePopup)
	app.popupMode.Set(popupDrop)
	tt := ui.NewTester(app.view, width, height)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("0.25×")
	click("Quick transfer")
	tt.Advance(400 * time.Millisecond)
	before := app.cardPull.Progress()
	if before < .16 || before > .21 {
		t.Fatalf("wrong speed %f", before)
	}
	click("Quick transfer")
	tt.Advance(100 * time.Millisecond)
	if now := app.cardPull.Progress(); now <= 0 || now >= before {
		t.Fatalf("reversal jumped from %f to %f", before, now)
	}
	tt.Advance(time.Second)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	click("Quick transfer")
	tt.Advance(20 * time.Millisecond)
	if _, ok := tt.AccessNamed("Close transfer"); !ok {
		t.Fatal("reduced motion should open immediately")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(20 * time.Millisecond)
	if app.cardPull.Progress() != 0 {
		t.Fatal("Escape should close immediately")
	}
}

func TestCardPullSilhouette(t *testing.T) {
	app := newDemo()
	tokens := theme.Dark()
	tt := ui.NewTesterWith(func() {
		ui.Box().Style(sty.Width(pullSize), sty.Height(pullSize), sty.Background(tokens.Foreground)).Children(func() {
			app.pullScene(ui.Current())
		})
	}, pullSize, pullSize, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: true}, Dark: true})
	tt.SetScale(1)
	for _, shape := range []int{pullLong, pullShort, pullCircle} {
		for _, ms := range []float32{80, 180, 280, 303, 347} {
			app.cardPull.shape.Set(shape)
			app.cardPull.Seek(float64(ms) / float64(pullDuration.Milliseconds()))
			pose := app.cardPull.frame()
			tt.Frame()
			img := tt.Image()
			ink := func(dx, y int) bool { return img.RGBAAt(pullSize/2+dx, y).R < 64 }
			if ms == 347 {
				if !ink(0, 40) || ink(0, 50) || !ink(0, 64) {
					t.Fatal("expected a clear gap between the capsule and the panel")
				}
				continue
			}
			// Check the join, clear of the opening arrow and the emerging content.
			for y := 46; y < 68; y++ {
				if !ink(0, y) {
					t.Fatalf("seam at %v ms, y=%d", ms, y)
				}
			}
			if ms == 180 || ms == 280 {
				flank := [...]int{73, 34, 14}[shape]
				waist := pullThickness + int(min(8, pose.Neck/8))
				for _, dx := range []int{-flank, flank} {
					if !ink(dx, 9) || ink(dx, waist) || !ink(dx, 92) {
						t.Fatalf("missing inward curve for shape %d at %v ms, dx=%d, ink=%v/%v/%v", shape, ms, dx, ink(dx, 9), ink(dx, waist), ink(dx, 92))
					}
				}
			}
		}
	}
}

func TestCardPullFollowsGallerySkin(t *testing.T) {
	app := newDemo()
	app.page.Set(pagePopup)
	app.popupMode.Set(popupDrop)
	app.appearance.Set(appearanceLight)
	tt := ui.NewTester(app.view, width, height)
	tt.SetScale(1)
	bar, ok := tt.Find("Quick transfer")
	if !ok {
		t.Fatal("missing trigger")
	}
	x, y := int(bar.X+bar.W/2), int(bar.Y)
	app.cardPull.recipient.Set(2)
	// Sample the capsule, neck and body away from text, icons and avatars.
	for _, frame := range []struct {
		ms      int
		offsets []int
	}{
		{0, []int{22}},
		{180, []int{22, 51, 150}},
		{560, []int{22, 180}},
	} {
		app.cardPull.Seek(float64(frame.ms) / float64(pullDuration.Milliseconds()))
		tt.Frame()
		before := app.cardPull
		samples := make([][3]color.RGBA, len(frame.offsets))
		for _, skin := range []int{skinLiquid, skinLens, skinSolid} {
			name := skinNames[skin]
			if err := tt.Click(name); err != nil {
				t.Fatal(err)
			}
			if app.skin.Peek() != skin || app.cardPull != before {
				t.Fatalf("switching to %s at %dms changed the animation or selection", name, frame.ms)
			}
			for i, dy := range frame.offsets {
				samples[i][skin] = tt.Image().RGBAAt(x-28, y+dy)
			}
		}
		for i, px := range samples {
			if px[0] == px[1] || px[1] == px[2] || px[0] == px[2] {
				t.Fatalf("expected distinct materials at %dms, offset %d, got %v", frame.ms, frame.offsets[i], px)
			}
		}
	}
}

func TestCardPullPressAndDrag(t *testing.T) {
	app := newDemo()
	app.page.Set(pagePopup)
	app.popupMode.Set(popupDrop)
	app.cardPull.shape.Set(pullShort)
	tt := ui.NewTester(app.view, width, height)
	tt.Advance(300 * time.Millisecond)
	bounds := func(label string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		return r
	}
	check := func(label string, yOffset float32) {
		t.Helper()
		before := bounds(label)
		x, y := before.X+before.W/2, before.Y+yOffset
		tt.Press(ui.Point{X: x, Y: y}, 0)
		tt.Advance(200 * time.Millisecond)
		pressed := bounds(label)
		if pressed.W <= before.W+1 || pressed.H <= before.H+1 {
			t.Fatalf("%s did not grow: %v -> %v", label, before, pressed)
		}
		for i := 1; i <= 6; i++ {
			tt.MoveTo(ui.Point{X: x + float32(i)*6, Y: y})
			tt.Advance(16 * time.Millisecond)
		}
		dragged := bounds(label)
		if dragged.X+dragged.W/2 <= x+1 || dragged.W <= pressed.W || dragged.H >= pressed.H {
			t.Fatalf("%s did not follow and stretch: %v -> %v", label, pressed, dragged)
		}
		tt.Release(ui.Point{X: x + 36, Y: y})
		tt.Advance(700 * time.Millisecond)
		got := bounds(label)
		if math.Hypot(float64(got.X-before.X), float64(got.Y-before.Y)) > .1 ||
			math.Hypot(float64(got.W-before.W), float64(got.H-before.H)) > .1 {
			t.Fatalf("%s did not settle: %v -> %v", label, before, got)
		}
	}
	check("Quick transfer", 22)
	if app.cardPull.Open {
		t.Fatal("drag opened the panel")
	}
	if err := tt.Click("Quick transfer"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(700 * time.Millisecond)
	check("Transfer panel", 35)
	check("Transfer panel", 152)
	if app.cardPull.recipient.Peek() != 0 {
		t.Fatal("drag selected a recipient")
	}
	if err := tt.Click("Sam Ortiz"); err != nil || app.cardPull.recipient.Peek() != 2 {
		t.Fatalf("row click should select a contact: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	pane := bounds("Transfer panel")
	done := bounds("Done")
	tt.Press(ui.Point{X: done.X + done.W/2, Y: done.Y + done.H/2}, 0)
	tt.Advance(180 * time.Millisecond)
	if bounds("Transfer panel") != pane {
		t.Fatal("pressing Done should not move the panel")
	}
	tt.Release(ui.Point{X: 0, Y: 0})
	if !app.cardPull.Open {
		t.Fatal("drag closed the panel")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	for _, label := range []string{"Quick transfer", "Transfer panel"} {
		before := bounds(label)
		x, y := before.X+before.W/2, before.Y+before.H/2
		tt.Press(ui.Point{X: x, Y: y}, 0)
		tt.MoveTo(ui.Point{X: x + 25, Y: y})
		tt.Advance(180 * time.Millisecond)
		if bounds(label) != before {
			t.Fatalf("%s moved with reduced motion", label)
		}
		tt.Release(ui.Point{X: x + 25, Y: y})
	}
}
