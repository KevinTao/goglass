package popup_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/popup"
)

func TestOpenDismissAndRetract(t *testing.T) {
	open := false
	dismissedCount := 0
	var lastPopup popup.Popup

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			btn := button.New(c, "Share", button.Glass, button.MD)
			if btn.Clicked() {
				open = !open
			}
			lastPopup = popup.New(c, btn, &open, func() {
				ui.Text(c, "Liquid popup body")
			},
				popup.Title("Share document"),
				popup.Width(240),
				popup.OnDismiss(func() { dismissedCount++ }),
			)
		})
	}, 420, 320)

	// Closed initially.
	tt.Frame()
	if tt.HasText("Liquid popup body") {
		t.Fatal("popup should not be visible while closed")
	}

	// Click trigger button to open.
	if err := tt.Click("Share"); err != nil {
		t.Fatal(err)
	}
	// Mid-flight: should be separating (0 < progress < 1).
	tt.Advance(90 * time.Millisecond)
	tt.Frame()
	if !open {
		t.Fatal("popup should be open after clicking button")
	}
	if p := lastPopup.Progress(); p <= 0.05 || p >= 0.99 {
		t.Errorf("expected mid-separation progress at 90ms, got %v", p)
	}

	// Settled open.
	tt.Advance(1100 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Liquid popup body") {
		t.Fatalf("popup content not visible after settling: texts=%v", tt.Texts())
	}

	// Escape dismisses and starts retraction animation.
	tt.Key(0, ui.KeyEscape)
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if open {
		t.Fatal("Escape did not set open=false")
	}
	if dismissedCount != 1 {
		t.Errorf("OnDismiss count = %d; want 1", dismissedCount)
	}
	// Still retracting into the button at 100ms.
	if p := lastPopup.Progress(); p <= 0.05 {
		t.Errorf("expected popup to still be retracting at 100ms, got progress=%v", p)
	}

	// After settling, popup unmounts cleanly.
	tt.Advance(900 * time.Millisecond)
	tt.Frame()
	if lastPopup.Valid() {
		t.Error("expected popup to unmount after closing animation settles")
	}
}

func TestPopupReversesBeforeSettling(t *testing.T) {
	open, dismissals := false, 0
	var pop popup.Popup
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			trigger := button.New(c, "Share", button.Glass)
			if trigger.Clicked() {
				open = !open
			}
			pop = popup.New(c, trigger, &open, func() { ui.Text(c, "Shared links") },
				popup.Lens(true), popup.OnDismiss(func() { dismissals++ }))
		})
	}, 420, 320)
	click := func() {
		t.Helper()
		if err := tt.Click("Share"); err != nil {
			t.Fatal(err)
		}
	}
	click()
	tt.Advance(180 * time.Millisecond)
	opening := pop.Progress()
	if !open || opening <= 0 || opening >= 1 {
		t.Fatalf("expected partial opening, got open=%t progress=%g", open, opening)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(80 * time.Millisecond)
	closing := pop.Progress()
	if open || closing <= 0 || closing >= opening || dismissals != 1 {
		t.Fatalf("expected retraction after Escape, got open=%t progress=%g dismissals=%d", open, closing, dismissals)
	}
	click()
	tt.Advance(160 * time.Millisecond)
	if !open || pop.Progress() <= closing {
		t.Fatalf("expected opening from retraction, got open=%t progress=%g", open, pop.Progress())
	}
	tt.Advance(time.Second)
	if !tt.HasText("Shared links") {
		t.Fatal("reopened popup did not settle with its content")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open || pop.Valid() || dismissals != 2 || !tt.Focused("Share") {
		t.Errorf("after second Escape: open=%t mounted=%t dismissals=%d triggerFocused=%t", open, pop.Valid(), dismissals, tt.Focused("Share"))
	}
}

func TestContentAcceptsInputBeforePopupSettles(t *testing.T) {
	var open bool
	var pop popup.Popup
	accepted := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			trigger := button.New(c, "Share", button.Primary)
			if trigger.Clicked() {
				open = true
			}
			pop = popup.New(c, trigger, &open, func() {
				ui.Text(c, "Anyone with the link can view")
			}, popup.Title("Share document"), popup.Footer(func() {
				if button.New(c, "Copy link", button.Primary).Clicked() {
					accepted = true
					open = false
				}
			}))
		})
	}, 420, 320)
	if err := tt.Click("Share"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, "Share document"); ok {
		t.Fatal("popup should be hidden from accessibility while the content is clipped")
	}

	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if progress := pop.Progress(); progress <= 0 || progress >= 1 {
		t.Fatalf("expected the glass to still be opening, got progress %v", progress)
	}
	if action, ok := tt.AccessByRole(ui.RoleButton, "Copy link"); !ok || !action.Focusable {
		t.Fatal("popup action should be accessible during the opening motion")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Copy link") {
		t.Fatal("Tab should reach the action while the popup is opening")
	}
	if err := tt.Click("Copy link"); err != nil {
		t.Fatal(err)
	}
	if !accepted || open {
		t.Fatal("the popup action should respond to a click during opening")
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, "Share document"); ok {
		t.Fatal("popup should leave the accessibility tree as soon as it closes")
	}
}

func TestReduceMotionDismissalUnmountsImmediately(t *testing.T) {
	open := false
	var pop popup.Popup
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			btn := button.New(c, "Share", button.Glass, button.MD)
			if btn.Clicked() {
				open = !open
			}
			pop = popup.New(c, btn, &open, func() {
				ui.Text(c, "Options")
			})
		})
	}, 380, 260)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := tt.Click("Share"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Options") || pop.Progress() != 1 {
		t.Fatalf("expected an immediately open popup, got progress %v", pop.Progress())
	}
	tt.Key(0, ui.KeyEscape)
	if open || tt.HasText("Options") {
		t.Fatalf("expected immediate dismissal, open=%v, content visible=%v", open, tt.HasText("Options"))
	}
}

func TestBridgeTimingIsIndependentOfPanelTravel(t *testing.T) {
	var open bool
	var pop popup.Popup
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			btn := button.New(c, "Share", button.Glass, button.MD)
			pop = popup.New(c, btn, &open, func() {
				ui.Text(c, "Options")
			}, popup.Gap(32))
		})
	}, 380, 260)
	tt.Frame()
	open = true
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	if merge := pop.MergeRadius(); merge <= 0 {
		t.Fatalf("expected an attached bridge during opening, got merge %v", merge)
	}
	tt.Advance(115 * time.Millisecond)
	tt.Frame()
	if travel, merge := pop.Progress(), pop.MergeRadius(); travel < 0.85 || travel >= 0.99 || merge != 0 {
		t.Fatalf("expected the bridge to finish before the panel arrives, got travel %v and merge %v", travel, merge)
	}
	tt.Advance(time.Second)

	open = false
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if travel, merge := pop.Progress(), pop.MergeRadius(); travel >= 0.95 || merge != 0 {
		t.Fatalf("expected the panel to start its return before rejoining, got travel %v and merge %v", travel, merge)
	}
	tt.Advance(55 * time.Millisecond)
	tt.Frame()
	travel, merge := pop.Progress(), pop.MergeRadius()
	if travel <= 0 || merge <= 0 {
		t.Fatalf("expected the bridge to reform during the return, got travel %v and merge %v", travel, merge)
	}

	open = true
	tt.Frame()
	if pop.Progress() != travel || pop.MergeRadius() != merge {
		t.Fatalf("reopening jumped from (%v, %v) to (%v, %v)", travel, merge, pop.Progress(), pop.MergeRadius())
	}
	tt.Advance(1500 * time.Millisecond)
	tt.Frame()
	if pop.Progress() != 1 || !tt.HasText("Options") {
		t.Fatalf("reopened popup did not settle: travel %v, content visible %v", pop.Progress(), tt.HasText("Options"))
	}
}

func TestAttachedSurfaceStretchesAndRestoresTrigger(t *testing.T) {
	for _, tc := range []struct {
		name string
		lens bool
	}{
		{name: "lens", lens: true},
		{name: "software"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const left, top, width, height = 52, 24, 120, 32
			const center, edge = left + width/2, top + height
			var progress float32
			open := true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Background(ui.RGB(18, 18, 22)).Children(func() {
					btn := button.New(c, "Tools", button.Primary, button.MD)
					btn.Absolute().Left(left).Top(top).Width(width)
					popup.New(c, btn, &open, func() { ui.Text(c, "Controls") },
						popup.Width(190), popup.BottomCenter, popup.ManualProgress(progress),
						popup.Tint(ui.RGB(40, 120, 235)), popup.SoftwareLens(tc.lens))
					// This sibling paints after the trigger. The drop still
					// belongs to the overlay above it.
					ui.Box(c).Absolute().Left(center-9).Top(edge+23).Size(18, 12).
						Background(ui.RGB(240, 20, 20))
				})
			}, 330, 260)
			original := tt.Image()
			label, ok := tt.Find("Tools")
			if !ok {
				t.Fatal("missing trigger label")
			}
			progress = 0.55
			tt.Frame()
			attached := tt.Image()
			if current, ok := tt.Find("Tools"); !ok || current != label {
				t.Fatalf("trigger label moved with the glass: before %v, during %v", label, current)
			}
			if before, after := original.RGBAAt(center+31, edge+2), attached.RGBAAt(center+31, edge+2); int(after.B) <= int(before.B)+15 {
				t.Errorf("button face failed to stretch past the old edge: before %v, during %v", before, after)
			}
			if p := attached.RGBAAt(center, edge+27); p.B <= p.R {
				t.Errorf("the droplet did not paint above the later sibling: %v", p)
			}
			if back, front := attached.RGBAAt(center, edge-1), attached.RGBAAt(center, edge); int(front.B)-int(back.B) > 45 || int(back.B)-int(front.B) > 45 {
				t.Errorf("a visible band remains at the old edge: %v, %v", back, front)
			}

			progress = 1
			tt.Frame()
			restored := tt.Image()
			for y := top; y < edge; y++ {
				for x := left; x < left+width; x++ {
					if restored.RGBAAt(x, y) != original.RGBAAt(x, y) {
						t.Fatalf("original button face did not return at (%d, %d)", x, y)
					}
				}
			}
		})
	}
}

func TestCircularTriggerKeepsCurvedShouldersDuringStretch(t *testing.T) {
	for _, tc := range []struct {
		name string
		lens bool
	}{
		{name: "lens", lens: true},
		{name: "software"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const left, top, size = 52, 24, 36
			var progress float32
			open := true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Background(ui.RGB(18, 18, 22)).Children(func() {
					btn := button.New(c, "", button.Glass, button.IconLG, button.Circle(true), button.Name("Tools"))
					btn.Absolute().Left(left).Top(top)
					popup.New(c, btn, &open, func() { ui.Text(c, "Controls") },
						popup.Width(190), popup.BottomCenter, popup.ManualProgress(progress),
						popup.Tint(ui.RGB(40, 120, 235)), popup.SoftwareLens(tc.lens))
				})
			}, 280, 240)
			original := tt.Image()
			progress = 0.55
			tt.Frame()
			attached := tt.Image()
			for _, x := range []int{left + 6, left + size - 7} {
				if px := attached.RGBAAt(x, top+3); px.B > 28 {
					t.Errorf("an ellipse leaves this shoulder outside the glass at x=%d, got %v", x, px)
				}
			}
			if px := attached.RGBAAt(left+size/2, top+6); px.B <= 38 {
				t.Errorf("the rounded anchor disappeared during the stretch: %v", px)
			}
			progress = 1
			tt.Frame()
			restored := tt.Image()
			for y := top; y < top+size; y++ {
				for x := left; x < left+size; x++ {
					if restored.RGBAAt(x, y) != original.RGBAAt(x, y) {
						t.Fatalf("original circle did not return at (%d, %d)", x, y)
					}
				}
			}
		})
	}
}

func TestLiquidSeparationBridgeRendersMidFlight(t *testing.T) {
	open := false
	var btnRect ui.Rect

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(18, 18, 22)).Padding(30).Children(func() {
			btn := button.New(c, "Tools", button.Primary, button.MD)
			btnRect = btn.Bounds()
			if btn.Clicked() {
				open = !open
			}
			popup.New(c, btn, &open, func() {
				ui.Text(c, "Tool controls")
			},
				popup.Width(200),
				popup.Gap(20),
				popup.Merge(56),
				popup.Tint(ui.RGBA(40, 140, 255, 220)),
				popup.SoftwareLens(true),
			)
		})
	}, 360, 280)
	tt.SetScale(1)
	tt.Frame()

	// Sample the button's top-center interior before opening.
	bx := int(btnRect.X + btnRect.W/2)
	by := int(btnRect.Y + 4)
	beforeBtn := tt.Image().RGBAAt(bx, by)

	if err := tt.Click("Tools"); err != nil {
		t.Fatal(err)
	}
	// Capture mid-separation frame where the liquid bridge connects button and popup.
	tt.Advance(170 * time.Millisecond)
	img := tt.Image()
	if img == nil {
		t.Fatal("no mid-flight frame rendered")
	}

	// Verify the button itself is NOT covered by the blue-tinted popup overlay.
	duringBtn := img.RGBAAt(bx, by)
	if int(duringBtn.B)-int(beforeBtn.B) > 40 {
		t.Errorf("popup overlay covered button interior at (%d,%d): before=%v during=%v", bx, by, beforeBtn, duringBtn)
	}

	// Sample right below the trigger button center (inside the 20 DIP separation gap).
	gx := int(btnRect.X + btnRect.W/2)
	gy := int(btnRect.Y + btnRect.H + 6)
	mid := img.RGBAAt(gx, gy)
	if mid.B <= 40 {
		t.Errorf("expected tinted liquid bridge below button at (%d,%d), got %v", gx, gy, mid)
	}
}

func TestLargeGapScalesAdhesionUntilNearTarget(t *testing.T) {
	open := true
	var btnRect ui.Rect
	renderAt := func(prog float32) (imgB uint8) {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Background(ui.RGB(18, 18, 22)).Padding(30).Children(func() {
				btn := button.New(c, "WideGap", button.Primary, button.MD)
				btnRect = btn.Bounds()
				popup.New(c, btn, &open, func() {
					ui.Text(c, "Far popup")
				},
					popup.Width(200),
					popup.Gap(60),
					popup.Merge(56),
					popup.ManualProgress(prog),
					popup.Tint(ui.RGBA(40, 140, 255, 220)),
					popup.SoftwareLens(true),
				)
			})
		}, 360, 320)
		tt.SetScale(1)
		tt.Frame()
		img := tt.Image()
		// Midpoint of the 60 DIP gap below the button.
		gx := int(btnRect.X + btnRect.W/2)
		gy := int(btnRect.Y + btnRect.H + 25)
		return img.RGBAAt(gx, gy).B
	}

	// At progress=0.75 (before pinch-off), the bridge must still span the gap.
	if b := renderAt(0.75); b <= 40 {
		t.Errorf("expected liquid bridge across 60 DIP gap at progress=0.75, got B=%d", b)
	}
	// At progress=1.0 (settled), the bridge must be cleanly snapped.
	if b := renderAt(1.0); b > 35 {
		t.Errorf("expected clean gap at progress=1.0, got B=%d", b)
	}
}

func TestPlacementsAndSkins(t *testing.T) {
	placements := []popup.Placement{
		popup.BottomStart, popup.BottomCenter, popup.BottomEnd,
		popup.TopStart, popup.TopCenter, popup.TopEnd,
		popup.RightStart, popup.LeftStart,
	}
	skins := []struct {
		name string
		opt  popup.Option
	}{
		{"lens", popup.Lens(true)},
		{"liquid", popup.Liquid(true)},
		{"solid", popup.Solid(true)},
	}
	for _, s := range skins {
		t.Run(s.name, func(t *testing.T) {
			for _, pl := range placements {
				open := true
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Box(c).Fill().Center().Children(func() {
						btn := button.New(c, "Go", button.Outline, button.Circle(true))
						popup.New(c, btn, &open, func() {
							ui.Text(c, "Body")
						},
							pl, s.opt,
							popup.Title("Title"),
							popup.Description("Desc"),
							popup.Closable(true),
							popup.Footer(func() {
								button.New(c, "OK", button.Primary, button.XS)
							}),
							popup.Width(180),
						)
					})
				}, 440, 340)
				tt.Advance(400 * time.Millisecond)
				if tt.Image() == nil {
					t.Fatalf("skin=%s placement=%v rendered nil image", s.name, pl)
				}
			}
		})
	}
}
