package popup_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/theme"
)

func TestMatchWidthAndLiveSkin(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode popup.Option
	}{
		{"liquid", popup.LiquidMorph()},
		{"ios", popup.IOSMorph()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			skin := ui.NewSignal(theme.SkinSolid)
			mounts := 0
			var panel *popup.Popup
			var anchor ui.Element
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					btn := button.New("Open", button.Glass, button.OnClick(func() { open.Set(true) }))
					anchor = btn.Element.Style(sty.Width(sty.Fill))
					panel = popup.New(btn, open, func() {
						mounts++
						ui.Text("Contents")
					}, tc.mode, popup.MatchWidth(), popup.Skin(skin))
				})
			}, 600, 360)
			defer tt.Close()
			tt.Frame()
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			// Measure the resting button, without its hover transform.
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			for _, w := range []int{600, 320} {
				tt.Advance(time.Second)
				if got, want := panel.LayoutBounds().W, anchor.LayoutBounds().W; got != want || want != float32(w-40) {
					t.Fatalf("panel width %v, anchor %v at %d", got, want, w)
				}
				if w == 600 {
					skin.Set(theme.SkinLens)
					tt.Resize(320, 360)
				}
			}
			if mounts != 1 {
				t.Fatalf("mounted content %d times", mounts)
			}
		})
	}
}

func TestOpenDismissAndRetract(t *testing.T) {
	open := ui.NewSignal(false)
	dismissedCount := 0
	var lastPopup *popup.Popup

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			btn := button.New("Share", button.Glass, button.MD)
			btn.OnClick(func() {
				open.Set(!open.Peek())
			})
			lastPopup = popup.New(btn, open, func() {
				ui.Text("Liquid popup body")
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
	if !open.Peek() {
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
	if open.Peek() {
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
	open := ui.NewSignal(false)
	dismissals := 0
	var pop *popup.Popup
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			trigger := button.New("Share", button.Glass)
			trigger.OnClick(func() {
				open.Set(!open.Peek())
			})
			pop = popup.New(trigger, open, func() { ui.Text("Shared links") },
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
	if !open.Peek() || opening <= 0 || opening >= 1 {
		t.Fatalf("expected partial opening, got open=%t progress=%g", open.Peek(), opening)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(80 * time.Millisecond)
	closing := pop.Progress()
	if open.Peek() || closing <= 0 || closing >= opening || dismissals != 1 {
		t.Fatalf("expected retraction after Escape, got open=%t progress=%g dismissals=%d", open.Peek(), closing, dismissals)
	}
	click()
	tt.Advance(160 * time.Millisecond)
	if !open.Peek() || pop.Progress() <= closing {
		t.Fatalf("expected opening from retraction, got open=%t progress=%g", open.Peek(), pop.Progress())
	}
	tt.Advance(time.Second)
	if !tt.HasText("Shared links") {
		t.Fatal("reopened popup did not settle with its content")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open.Peek() || pop.Valid() || dismissals != 2 || !tt.Focused("Share") {
		t.Errorf("after second Escape: open=%t mounted=%t dismissals=%d triggerFocused=%t", open.Peek(), pop.Valid(), dismissals, tt.Focused("Share"))
	}
}

func TestContentAcceptsInputBeforePopupSettles(t *testing.T) {
	open := ui.NewSignal(false)
	var pop *popup.Popup
	accepted := false
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			trigger := button.New("Share", button.Primary)
			trigger.OnClick(func() {
				open.Set(true)
			})
			pop = popup.New(trigger, open, func() {
				ui.Text("Anyone with the link can view")
			}, popup.Title("Share document"), popup.Footer(func() {
				button.New("Copy link", button.Primary).OnClick(func() {
					accepted = true
					open.Set(false)
				})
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
	if !accepted || open.Peek() {
		t.Fatal("the popup action should respond to a click during opening")
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, "Share document"); ok {
		t.Fatal("popup should leave the accessibility tree as soon as it closes")
	}
}

func TestReduceMotionDismissalUnmountsImmediately(t *testing.T) {
	open := ui.NewSignal(false)
	var pop *popup.Popup
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			btn := button.New("Share", button.Glass, button.MD)
			btn.OnClick(func() {
				open.Set(!open.Peek())
			})
			pop = popup.New(btn, open, func() {
				ui.Text("Options")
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
	if open.Peek() || tt.HasText("Options") {
		t.Fatalf("expected immediate dismissal, open=%v, content visible=%v", open.Peek(), tt.HasText("Options"))
	}
}

func TestBridgeTimingIsIndependentOfPanelTravel(t *testing.T) {
	open := ui.NewSignal(false)
	var pop *popup.Popup
	var content ui.Element
	rec := ui.NewRecorder(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			btn := button.New("Share", button.Glass, button.MD)
			pop = popup.New(btn, open, func() {
				content = ui.Text("Options")
			}, popup.Gap(32))
		})
	}, ui.RecorderOptions{Width: 380, Height: 260})
	defer rec.Close()
	// Compare both sides of the reversal at the same instant.
	var clock time.Duration
	frame := func() { rec.Frame(clock, nil) }
	advance := func(d time.Duration) { clock += d; frame() }
	frame()
	open.Set(true)
	frame()
	advance(150 * time.Millisecond)
	if merge := pop.MergeRadius(); merge <= 0 {
		t.Fatalf("expected an attached bridge during opening, got merge %v", merge)
	}
	advance(115 * time.Millisecond)
	frame()
	if travel, merge := pop.Progress(), pop.MergeRadius(); travel < 0.85 || travel >= 0.99 || merge != 0 {
		t.Fatalf("expected the bridge to finish before the panel arrives, got travel %v and merge %v", travel, merge)
	}
	advance(time.Second)

	open.Set(false)
	frame()
	advance(50 * time.Millisecond)
	if travel, merge := pop.Progress(), pop.MergeRadius(); travel >= 0.95 || merge != 0 {
		t.Fatalf("expected the panel to start its return before rejoining, got travel %v and merge %v", travel, merge)
	}
	advance(55 * time.Millisecond)
	travel, merge := pop.Progress(), pop.MergeRadius()
	if travel <= 0 || merge <= 0 {
		t.Fatalf("expected the bridge to reform during the return, got travel %v and merge %v", travel, merge)
	}

	open.Set(true)
	frame()
	if pop.Progress() != travel || pop.MergeRadius() != merge {
		t.Fatalf("reopening jumped from (%v, %v) to (%v, %v)", travel, merge, pop.Progress(), pop.MergeRadius())
	}
	advance(1500 * time.Millisecond)
	frame()
	if pop.Progress() != 1 || !content.Valid() || content.LayoutBounds().W <= 0 {
		t.Fatalf("reopened popup did not settle: travel %v, content visible %v", pop.Progress(), content.Valid() && content.LayoutBounds().W > 0)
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
			progress := ui.NewSignal(float64(0))
			open := ui.NewSignal(true)
			tt := ui.NewTesterWith(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(18, 18, 22))).Children(func() {
					btn := button.New("Tools", button.Primary, button.MD)
					btn.Style(sty.Position(sty.Absolute), sty.Left(left), sty.Top(top), sty.Width(width))
					popup.New(btn, open, func() { ui.Text("Controls") },
						popup.Width(190), popup.BottomCenter, popup.ManualProgress(progress),
						popup.Tint(sty.RGB(40, 120, 235)), popup.SoftwareLens(tc.lens))
					// This sibling paints after the trigger. The drop still
					// belongs to the overlay above it.
					ui.Box().Style(sty.Position(sty.Absolute), sty.Left(center-9), sty.Top(edge+23), sty.Width(18), sty.Height(12), sty.Background(sty.RGB(240, 20, 20)))
				})
			}, 330, 260, ui.TesterOptions{Dark: true})
			original := tt.Image()
			label, ok := tt.Find("Tools")
			if !ok {
				t.Fatal("missing trigger label")
			}
			progress.Set(0.55)
			tt.Frame() // measure the attached layer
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

			progress.Set(1)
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
			progress := ui.NewSignal(float64(0))
			open := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(18, 18, 22))).Children(func() {
					btn := button.New("", button.Glass, button.IconLG, button.Circle(true), button.Name("Tools"))
					btn.Style(sty.Position(sty.Absolute), sty.Left(left), sty.Top(top))
					popup.New(btn, open, func() { ui.Text("Controls") },
						popup.Width(190), popup.BottomCenter, popup.ManualProgress(progress),
						popup.Tint(sty.RGB(40, 120, 235)), popup.SoftwareLens(tc.lens))
				})
			}, 280, 240)
			original := tt.Image()
			progress.Set(0.55)
			tt.Frame() // measure the attached layer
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
			progress.Set(1)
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
	open := ui.NewSignal(false)
	var btnRect ui.Rect

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(18, 18, 22)), sty.Padding(30)).Children(func() {
			btn := button.New("Tools", button.Primary, button.MD)
			ui.Effect(func() { btn.Size().Get(); btnRect = btn.Bounds() })
			btn.OnClick(func() {
				open.Set(!open.Peek())
			})
			popup.New(btn, open, func() {
				ui.Text("Tool controls")
			},
				popup.Width(200),
				popup.Gap(20),
				popup.Merge(56),
				popup.Tint(sty.RGBA(40, 140, 255, 220)),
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
	open := ui.NewSignal(true)
	var btnRect ui.Rect
	renderAt := func(prog float32) (imgB uint8) {
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(18, 18, 22)), sty.Padding(30)).Children(func() {
				btn := button.New("WideGap", button.Primary, button.MD)
				ui.Effect(func() { btn.Size().Get(); btnRect = btn.Bounds() })
				popup.New(btn, open, func() {
					ui.Text("Far popup")
				},
					popup.Width(200),
					popup.Gap(60),
					popup.Merge(56),
					popup.ManualProgress(prog),
					popup.Tint(sty.RGBA(40, 140, 255, 220)),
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
				open := ui.NewSignal(true)
				tt := ui.NewTester(func() {
					ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
						btn := button.New("Go", button.Outline, button.Circle(true))
						popup.New(btn, open, func() {
							ui.Text("Body")
						},
							pl, s.opt,
							popup.Title("Title"),
							popup.Description("Desc"),
							popup.Closable(true),
							popup.Footer(func() {
								button.New("OK", button.Primary, button.XS)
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

func TestManualProgressFollowsThemeChange(t *testing.T) {
	a := theme.Light()
	a.ControlRadius = 3
	a.Primary = sty.RGB(255, 0, 0)
	b := theme.Light()
	b.ControlRadius = 6
	b.Primary = sty.RGB(0, 0, 255)

	open := ui.NewSignal(true)
	prog := ui.NewSignal(0.45)
	var ctx *ui.Context
	var btn button.Button
	var seenRadius float32
	var seenTint sty.Color

	tt := ui.NewTester(func() {
		ctx = ui.Current()
		ctx.SetTheme(a.UI())
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			btn = button.New("Go", button.Primary, button.Lens(true))
			readR := btn.TrackCornerRadius()
			readT := btn.TrackSurfaceTint()
			popup.NewAnchor(popup.Anchor{
				Element: btn.Element,
				CornerRadiusFunc: func() float32 {
					seenRadius = readR()
					return seenRadius
				},
				SurfaceTintFunc: func() sty.Color {
					seenTint = readT()
					return seenTint
				},
				ReplaceSurface: btn.ReplaceSurface,
			}, open, func() {
				ui.Text("Body")
			}, popup.Width(180), popup.ManualProgress(prog))
		})
	}, 320, 240)
	defer tt.Close()
	tt.Frame()
	if seenRadius != 3 || seenTint != a.Primary {
		t.Fatalf("initial popup anchor = (%v, %v), want (3, %v)", seenRadius, seenTint, a.Primary)
	}

	// Switch theme while manual progress remains fixed at 0.45.
	ctx.SetTheme(b.UI())
	tt.Frame()
	tt.Frame()
	if seenRadius != 6 || seenTint != b.Primary {
		t.Fatalf("popup with fixed progress did not react to theme change: got (%v, %v), want (6, %v)", seenRadius, seenTint, b.Primary)
	}
}

func TestReactiveBoolSkinSwitchesInPlace(t *testing.T) {
	open := ui.NewSignal(true)
	solid := ui.NewSignal(false)
	var builds int
	var pop *popup.Popup

	tt := ui.NewTester(func() {
		builds++
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			trig := button.New("Open", button.Secondary)
			pop = popup.New(trig, open, func() {
				ui.Text("Reactive body")
			}, popup.Width(180), popup.Solid(solid), popup.SoftwareLens(true))
		})
	}, 320, 240)
	defer tt.Close()

	tt.Advance(500 * time.Millisecond)
	if pop == nil || !pop.Valid() {
		t.Fatal("popup not mounted")
	}
	before := pop.Element

	solid.Set(true)
	tt.Frame()
	solid.Set(false)
	tt.Frame()

	if builds != 1 {
		t.Fatalf("popup rebuilt %d times on Solid signal toggle, want 1", builds)
	}
	if pop.Element != before {
		t.Fatal("popup element was recreated when toggling Solid signal")
	}
	if reads := tt.Untracked(); len(reads) > 0 {
		t.Errorf("untracked signal reads: %v", reads)
	}
	if writes := tt.OwnedWrites(); len(writes) > 0 {
		t.Errorf("writes in read-only scopes: %v", writes)
	}
	if effects := tt.StaticEffects(); len(effects) > 0 {
		t.Errorf("effects without dependencies: %v", effects)
	}
}

func TestMountInitiallyOpenAnimatesToOpen(t *testing.T) {
	open := ui.NewSignal(true)
	var pop *popup.Popup

	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			trig := button.New("Open", button.Secondary)
			pop = popup.New(trig, open, func() {
				ui.Text("Initially open")
			}, popup.Width(180))
		})
	}, 320, 240)
	defer tt.Close()

	tt.Advance(700 * time.Millisecond)
	if pop == nil || pop.Progress() < 0.9 {
		t.Fatalf("initially open popup did not animate open: progress=%v", pop.Progress())
	}
	if reads := tt.Untracked(); len(reads) > 0 {
		t.Errorf("untracked signal reads: %v", reads)
	}
	if writes := tt.OwnedWrites(); len(writes) > 0 {
		t.Errorf("writes in read-only scopes: %v", writes)
	}
	if effects := tt.StaticEffects(); len(effects) > 0 {
		t.Errorf("effects without dependencies: %v", effects)
	}
}
