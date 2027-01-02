package photocard_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/photocard"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

func sampleBitmap(r, g, b uint8) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 120, 90))
	for y := 0; y < 90; y++ {
		for x := 0; x < 120; x++ {
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return ui.NewBitmap(img)
}

func TestBasicRenderAndTexts(t *testing.T) {
	bmp := sampleBitmap(48, 92, 148)
	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			photocard.New(bmp,
				photocard.Title("DSC04821.ARW"),
				photocard.Subtitle("4000 × 6000 · f/1.8"),
				photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) { photocard.Pill("RAW") }),
				photocard.Layer(photocard.AnchorBottomRight, func(*photocard.State) { photocard.Pill("24 MP", photocard.PillNumeric(true)) }),
				photocard.Selected(true),
				photocard.Trailing(func() {
					ui.Text("5★").Style(sty.FontSize(11))
				}),
			).Style(sty.Width(220))
		})
	}
	tt := ui.NewTester(view, 300, 280)
	if tt.Image() == nil {
		t.Fatal("photocard rendered nil image")
	}
	for _, want := range []string{"DSC04821.ARW", "4000 × 6000 · f/1.8", "RAW", "24 MP", "5★"} {
		if !tt.HasText(want) {
			t.Errorf("missing text %q in %v", want, tt.Texts())
		}
	}
}

func TestNilImagePlaceholder(t *testing.T) {
	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			photocard.New(nil, photocard.Title("Loading...")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 260, 240)
	if tt.Image() == nil {
		t.Fatal("nil image placeholder rendered nothing")
	}
	if !tt.HasText("Loading...") {
		t.Errorf("missing title text in %v", tt.Texts())
	}
}

func TestSkinsSizesAndThemes(t *testing.T) {
	bmp := sampleBitmap(90, 120, 80)
	skins := []struct {
		name string
		opt  photocard.Option
	}{
		{"solid", photocard.Solid(true)},
		{"liquid", photocard.Liquid(true)},
		{"lens", photocard.Lens(true)},
		{"custom", photocard.LiquidWith(liquid.Material{Style: liquid.Clear, Refraction: 12, Bezel: 6, Specular: true})},
	}
	themes := []struct {
		name string
		th   *ui.Theme
	}{
		{"light", theme.Light().UI()},
		{"dark", theme.Dark().UI()},
	}

	for _, th := range themes {
		for _, sk := range skins {
			for _, sz := range photocard.Sizes {
				t.Run(th.name+"/"+sk.name+"/"+sz.String(), func(t *testing.T) {
					view := func() {
						ui.Themed(th.th).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
							photocard.New(bmp,
								sz,
								sk.opt,
								photocard.Title("Frame"),
								photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) { photocard.Pill("HEIC") }),
								photocard.Selected(true),
							).Style(sty.Width(200))
						})
					}
					tt := ui.NewTester(view, 240, 240)
					if tt.Image() == nil {
						t.Fatalf("nil image for %s/%s/%s", th.name, sk.name, sz.String())
					}
				})
			}
		}
	}
}

func TestInteractionsAndOverlayIsolation(t *testing.T) {
	bmp := sampleBitmap(60, 80, 110)
	clicks := 0
	selected := ui.NewSignal(true)
	pinned := ui.NewSignal(true)

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			photocard.New(bmp,
				photocard.Title("Kyoto Dusk"),
				photocard.Selected(selected),
				photocard.OnClick(func() { clicks++ }),
				photocard.Layer(photocard.AnchorTopRight, func(s *photocard.State) {
					photocard.IconButton(icon.SVG(testPlaySVG),
						photocard.IconButtonLabel("Toggle pin"),
						photocard.IconButtonActive(pinned),
						photocard.IconButtonOnClick(func() { pinned.Set(!pinned.Peek()) }),
					)
				}, photocard.LayerInteractive(true)),
				photocard.Layer(photocard.AnchorTopLeft, func(s *photocard.State) {
					photocard.IconButton(icon.SVG(testPlaySVG),
						photocard.IconButtonLabel("Toggle select"),
						photocard.IconButtonActive(selected),
						photocard.IconButtonOnClick(func() { selected.Set(!selected.Peek()) }),
					)
				}, photocard.LayerInteractive(true)),
			).Style(sty.Width(220))
		})
	}
	tt := ui.NewTester(view, 300, 280)

	// Accessibility roles and labels.
	cardNode, ok := tt.AccessByRole(ui.RoleCell, "Kyoto Dusk")
	if !ok {
		t.Fatal("missing cell role for interactive photocard with overlay controls")
	}
	if !cardNode.Selected {
		t.Error("expected AccessSelected=true on selected photocard")
	}

	// Clicking top-right IconButton toggles pinned without firing card OnClick.
	pinNode, ok := tt.AccessByRole(ui.RoleButton, "Toggle pin")
	if !ok {
		t.Fatal("missing Toggle pin button")
	}
	tt.ClickAt(ui.Point{X: pinNode.Bounds.X + pinNode.Bounds.W/2, Y: pinNode.Bounds.Y + pinNode.Bounds.H/2})
	if pinned.Peek() {
		t.Error("clicking pin button did not toggle pinned to false")
	}
	if clicks != 0 {
		t.Errorf("clicking pin button fired card OnClick %d times; want 0", clicks)
	}

	// Clicking top-left IconButton toggles selection without firing card OnClick.
	selNode, ok := tt.AccessByRole(ui.RoleButton, "Toggle select")
	if !ok {
		t.Fatal("missing Toggle select button")
	}
	tt.ClickAt(ui.Point{X: selNode.Bounds.X + selNode.Bounds.W/2, Y: selNode.Bounds.Y + selNode.Bounds.H/2})
	if selected.Peek() {
		t.Error("clicking select overlay did not toggle selected to false")
	}
	if clicks != 0 {
		t.Errorf("clicking select overlay fired card OnClick %d times; want 0", clicks)
	}

	// Clicking the card body fires OnClick.
	tt.ClickAt(ui.Point{X: cardNode.Bounds.X + cardNode.Bounds.W/2, Y: cardNode.Bounds.Y + cardNode.Bounds.H/2})
	if clicks != 1 {
		t.Errorf("card OnClick count = %d; want 1", clicks)
	}
}

func TestDisabledSuppressesClicks(t *testing.T) {
	bmp := sampleBitmap(70, 70, 70)
	clicks := 0
	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			photocard.New(bmp,
				photocard.Title("Locked"),
				photocard.Disabled(true),
				photocard.OnClick(func() { clicks++ }),
			).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 260, 240)
	node, ok := tt.AccessByRole(ui.RoleGroup, "Locked")
	if !ok {
		t.Fatal("expected disabled photocard to downgrade to RoleGroup")
	}
	tt.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
	if clicks != 0 {
		t.Errorf("disabled photocard fired OnClick %d times; want 0", clicks)
	}
}

func TestHoverKeepsPhotoPixelsCrispAndUntouched(t *testing.T) {
	// Solid pure green photo so any unintended blur, filter, or overlay on the
	// photo center would alter the RGB values immediately.
	bmp := sampleBitmap(30, 180, 75)
	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(11, 11, 18)), sty.Padding(20)).Children(func() {
			photocard.New(bmp,
				photocard.Title("Sharpness Check"),
				photocard.Interactive(true),
				photocard.PhotoHeight(120),
			).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 260, 220)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)

	// Center of photo: card starts at (20,20), framePad=4, photo is (24,24,192,120).
	px, py := 120, 84
	before := tt.Image().RGBAAt(px, py)
	if before.R != 30 || before.G != 180 || before.B != 75 {
		t.Fatalf("unexpected base photo pixel at (%d,%d): got %v, want (30,180,75)", px, py, before)
	}

	// Hover over the card and advance hover glow animation.
	tt.MoveTo(ui.Point{X: 120, Y: 155}) // over the bottom .photo-info area
	tt.Advance(200 * time.Millisecond)
	after := tt.Image().RGBAAt(px, py)
	if after != before {
		t.Errorf("photo center pixel changed on hover: before %v, after %v (photo must stay zero-scale, zero-filter, zero-blur)", before, after)
	}
}

func TestReduceMotionAndReduceTransparency(t *testing.T) {
	bmp := sampleBitmap(100, 100, 100)
	backdrop := sty.RGB(0, 0, 0)
	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(backdrop), sty.Padding(20)).Children(func() {
			photocard.New(bmp,
				photocard.Title("Access Prefs"),
				photocard.PhotoHeight(100),
				photocard.Selected(true),
			).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 260, 220)
	tt.SetScale(1)

	tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
	tt.Frame()
	// Sample the bottom info area (card bottom strip, clear of text).
	sampleX, sampleY := 205, 138
	onBlack := tt.Image().RGBAAt(sampleX, sampleY)

	backdrop = sty.RGB(255, 255, 255)
	tt.Frame()
	onWhite := tt.Image().RGBAAt(sampleX, sampleY)
	if onBlack != onWhite {
		t.Errorf("with ReduceTransparency, card frame should be opaque: onBlack=%v onWhite=%v", onBlack, onWhite)
	}
}

func TestLightEffects(t *testing.T) {
	bmp := sampleBitmap(52, 88, 134)
	effects := []photocard.LightEffect{
		photocard.LightAuto,
		photocard.LightNone,
		photocard.LightGlow,
		photocard.LightSweep,
		photocard.LightPointer,
		photocard.LightIridescent,
		photocard.LightSpecular,
	}
	for _, ef := range effects {
		t.Run(ef.String(), func(t *testing.T) {
			view := func() {
				ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					photocard.New(bmp,
						photocard.Title(ef.String()),
						photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) { photocard.Pill("RAW") }),
						photocard.Light(ef),
						photocard.LightIntensity(1.1),
						photocard.LightAngle(-135),
						photocard.LightSpread(12),
						photocard.LightBloomWidth(1.0),
						photocard.Selected(ef == photocard.LightAuto),
						photocard.Interactive(true),
					).Style(sty.Width(200))
				})
			}
			tt := ui.NewTester(view, 260, 240)
			tt.MoveTo(ui.Point{X: 120, Y: 60})
			tt.Advance(120 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("nil image for light effect %s", ef.String())
			}
			if !tt.HasText(ef.String()) {
				t.Errorf("missing title %q", ef.String())
			}
		})
	}
}

func TestOverlayButtonMotion(t *testing.T) {
	bmp := sampleBitmap(44, 72, 108)
	active := ui.NewSignal(false)

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			photocard.New(bmp,
				photocard.Title("Motion Check"),
				photocard.Interactive(true),
				photocard.Layer(photocard.AnchorTopRight, func(s *photocard.State) {
					photocard.IconButton(icon.SVG(testPlaySVG),
						photocard.IconButtonLabel(func() string {
							if active.Get() {
								return "Active action"
							}
							return "Idle action"
						}),
						photocard.IconButtonActive(active),
						photocard.IconButtonOnClick(func() { active.Set(!active.Peek()) }),
					)
				}, photocard.LayerVisibility(photocard.OnHover), photocard.LayerInteractive(true)),
			).Style(sty.Width(220))
		})
	}
	tt := ui.NewTester(view, 300, 280)
	cardNode, ok := tt.AccessByRole(ui.RoleCell, "Motion Check")
	if !ok {
		t.Fatal("missing photocard")
	}
	tt.MoveTo(ui.Point{X: cardNode.Bounds.X + cardNode.Bounds.W/2, Y: cardNode.Bounds.Y + cardNode.Bounds.H/2})
	tt.Advance(160 * time.Millisecond)

	btnNode, ok := tt.AccessByRole(ui.RoleButton, "Idle action")
	if !ok {
		t.Fatal("missing Idle action button on hover")
	}
	fx, fy := btnNode.Bounds.X+btnNode.Bounds.W/2, btnNode.Bounds.Y+btnNode.Bounds.H/2
	tt.Press(ui.Point{X: fx, Y: fy}, 0)
	tt.Advance(60 * time.Millisecond)
	tt.Release(ui.Point{X: fx, Y: fy})
	tt.Advance(50 * time.Millisecond)
	if !active.Peek() {
		t.Fatal("expected active to toggle true")
	}
	if tt.Image() == nil {
		t.Fatal("nil image during overlay button press animation")
	}
	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Active action"); !ok {
		t.Fatal("expected Active action button after toggling")
	}
}

func TestLightingToggleOption(t *testing.T) {
	bmp := sampleBitmap(40, 80, 120)
	for _, enabled := range []bool{true, false} {
		view := func() {
			ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
				photocard.New(bmp,
					photocard.Title("Light Switch"),
					photocard.Lighting(enabled),
					photocard.Light(photocard.LightGlow),
					photocard.Selected(true),
				).Style(sty.Width(200))
			})
		}
		tt := ui.NewTester(view, 260, 240)
		if tt.Image() == nil {
			t.Fatalf("nil image with Lighting(%v)", enabled)
		}
	}
}

func TestCustomSlotsAndOpticsConfig(t *testing.T) {
	bmp := sampleBitmap(48, 92, 136)
	opt := photocard.DefaultOptics()
	opt.Bezel = 12
	opt.Refraction = 20
	opt.Dispersion = 0.10
	opt.Fresnel = 0.65

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			ui.Row().Style(sty.Gap(12)).Children(func() {
				photocard.New(bmp,
					photocard.Radius(16),
					photocard.FramePadding(6),
					photocard.HoverGlow(false),
					photocard.Optics(opt),
					photocard.Selected(true),
					photocard.Title("Custom Frame"),
					photocard.Layer(photocard.AnchorFill, func(*photocard.State) {
						ui.Text("OVERLAY_SLOT").Style(sty.FontSize(10), sty.Position(sty.Absolute), sty.Top(8), sty.Right(34))
					}),
					photocard.Footer(func() {
						ui.Text("EXIF_FOOTER").Style(sty.FontSize(10))
					}),
				).Style(sty.Width(200))

				photocard.New(nil,
					photocard.Title("Custom Placeholder"),
					photocard.Placeholder(func() {
						ui.Text("LOADING_SLOT").Style(sty.FontSize(11))
					}),
				).Style(sty.Width(180))
			})
		})
	}
	tt := ui.NewTester(view, 460, 260)
	if tt.Image() == nil {
		t.Fatal("nil image for custom slots and optics config")
	}
	for _, want := range []string{"Custom Frame", "OVERLAY_SLOT", "EXIF_FOOTER", "Custom Placeholder", "LOADING_SLOT"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %v", want, tt.Texts())
		}
	}
}

func TestCustomCornerLayersAndIsolation(t *testing.T) {
	bmp := sampleBitmap(55, 85, 115)
	cardClicks := 0
	customClicks := 0

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			photocard.New(bmp,
				photocard.Title("Corner Layers"),
				photocard.Selected(true),
				photocard.OnClick(func() { cardClicks++ }),
				photocard.Layer(photocard.AnchorTopLeft, func(*photocard.State) {
					ui.Text("TL_CUSTOM").Style(sty.FontSize(10))
				}),
				photocard.Layer(photocard.AnchorTopRight, func(*photocard.State) {
					btn := ui.ButtonBase().Style(sty.Padding(2, 6), sty.Radius(8)).Label("Custom action")
					btn.Children(func() { ui.Text("TR_BTN").Style(sty.FontSize(10)) })
					btn.OnClick(func() { customClicks++ })
				}, photocard.LayerInteractive(true)),
				photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) {
					ui.Text("BL_CUSTOM").Style(sty.FontSize(10))
				}),
				photocard.Layer(photocard.AnchorBottomRight, func(*photocard.State) {
					ui.Text("BR_CUSTOM").Style(sty.FontSize(10))
				}),
			).Style(sty.Width(220))
		})
	}
	tt := ui.NewTester(view, 280, 260)
	for _, want := range []string{"TL_CUSTOM", "TR_BTN", "BL_CUSTOM", "BR_CUSTOM"} {
		if !tt.HasText(want) {
			t.Errorf("missing custom corner text %q in %v", want, tt.Texts())
		}
	}
	// Clicking custom button in AnchorTopRight should not fire parent card OnClick.
	btnNode, ok := tt.AccessByRole(ui.RoleButton, "Custom action")
	if !ok {
		t.Fatal("missing Custom action button in AnchorTopRight layer")
	}
	tt.ClickAt(ui.Point{X: btnNode.Bounds.X + btnNode.Bounds.W/2, Y: btnNode.Bounds.Y + btnNode.Bounds.H/2})
	if customClicks != 1 {
		t.Errorf("custom AnchorTopRight button clicks = %d; want 1", customClicks)
	}
	if cardClicks != 0 {
		t.Errorf("clicking custom AnchorTopRight button fired card OnClick %d times; want 0", cardClicks)
	}
}

func TestDarkImageFollowsLocalTheme(t *testing.T) {
	local := ui.NewSignal(theme.Light().UI())
	light, dark := sampleBitmap(240, 20, 10), sampleBitmap(10, 20, 240)
	mounts := 0
	tt := ui.NewTester(func() {
		ui.Themed(local).Children(func() {
			photocard.New(light, photocard.DarkImage(dark), photocard.Layer(photocard.AnchorTopRight, func(*photocard.State) { mounts++ })).Style(sty.Width(160))
		})
	}, 200, 180)
	defer tt.Close()
	for _, th := range []*ui.Theme{theme.Light().UI(), theme.Dark().UI(), theme.Light().UI()} {
		local.Set(th)
		tt.Frame()
		p := tt.Image().RGBAAt(70, 50)
		if p.R == p.B || (p.B > p.R) != th.Dark || mounts != 1 {
			t.Fatalf("dark=%t, center=%v, overlay mounts=%d", th.Dark, p, mounts)
		}
	}
}

func TestOverlayActionAfterReenable(t *testing.T) {
	called := false
	off := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		photocard.New(nil,
			photocard.Interactive(true),
			photocard.Disabled(off),
			photocard.Layer(photocard.AnchorTopRight, func(s *photocard.State) {
				photocard.IconButton(icon.SVG(testPlaySVG),
					photocard.IconButtonLabel("Quick action"),
					photocard.IconButtonOnClick(func() { called = true }),
				)
			}, photocard.LayerInteractive(true)),
		).Style(sty.Width(220))
	}, 300, 300)
	defer tt.Close()
	tt.Frame()
	off.Set(false)
	tt.Advance(time.Second)
	node, ok := tt.AccessByRole(ui.RoleButton, "Quick action")
	if !ok {
		t.Fatal("missing Quick action button after enable")
	}
	r := node.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if !called {
		t.Fatal("overlay action was not restored after re-enable")
	}
}
