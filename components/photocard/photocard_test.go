package photocard_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/photocard"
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
				photocard.Badge("RAW"),
				photocard.Meta("24 MP"),
				photocard.Selected(true),
				photocard.Favorite(true),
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
								photocard.Badge("HEIC"),
								photocard.Selected(true),
								photocard.Favorite(true),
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
	favorite := ui.NewSignal(true)

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			photocard.New(bmp,
				photocard.Title("Kyoto Dusk"),
				photocard.Selected(selected),
				photocard.Favorite(favorite),
				photocard.OnClick(func() { clicks++ }),
				photocard.OnSelect(func(v bool) { selected.Set(v) }),
				photocard.OnFavorite(func(v bool) { favorite.Set(v) }),
			).Style(sty.Width(220))
		})
	}
	tt := ui.NewTester(view, 300, 280)

	// Accessibility roles and labels.
	cardNode, ok := tt.AccessByRole(ui.RoleCell, "Kyoto Dusk")
	if !ok {
		t.Fatal("missing cell role for selectable photocard")
	}
	if !cardNode.Selected {
		t.Error("expected AccessSelected=true on selected photocard")
	}

	// Clicking favorite button toggles favorite without firing card OnClick.
	favNode, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite photo")
	if !ok {
		t.Fatal("missing Unfavorite photo button")
	}
	tt.ClickAt(ui.Point{X: favNode.Bounds.X + favNode.Bounds.W/2, Y: favNode.Bounds.Y + favNode.Bounds.H/2})
	if favorite.Peek() {
		t.Error("clicking favorite button did not toggle favorite to false")
	}
	if clicks != 0 {
		t.Errorf("clicking favorite button fired card OnClick %d times; want 0", clicks)
	}

	// Clicking selection check toggles selection without firing card OnClick.
	selNode, ok := tt.AccessByRole(ui.RoleButton, "Deselect photo")
	if !ok {
		t.Fatal("missing Deselect photo button")
	}
	tt.ClickAt(ui.Point{X: selNode.Bounds.X + selNode.Bounds.W/2, Y: selNode.Bounds.Y + selNode.Bounds.H/2})
	if selected.Peek() {
		t.Error("clicking check overlay did not toggle selected to false")
	}
	if clicks != 0 {
		t.Errorf("clicking check overlay fired card OnClick %d times; want 0", clicks)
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
						photocard.Badge("RAW"),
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
	selected := ui.NewSignal(true)
	favorite := ui.NewSignal(false)

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			photocard.New(bmp,
				photocard.Title("Motion Check"),
				photocard.Selected(selected),
				photocard.Favorite(favorite),
				photocard.OnSelect(func(v bool) { selected.Set(v) }),
				photocard.OnFavorite(func(v bool) { favorite.Set(v) }),
			).Style(sty.Width(220))
		})
	}
	tt := ui.NewTester(view, 300, 280)
	// Hover card so favorite button appears, then click it to trigger spring pop.
	cardNode, ok := tt.AccessByRole(ui.RoleCell, "Motion Check")
	if !ok {
		t.Fatal("missing photocard")
	}
	tt.MoveTo(ui.Point{X: cardNode.Bounds.X + cardNode.Bounds.W/2, Y: cardNode.Bounds.Y + cardNode.Bounds.H/2})
	tt.Advance(160 * time.Millisecond)

	favNode, ok := tt.AccessByRole(ui.RoleButton, "Favorite photo")
	if !ok {
		t.Fatal("missing Favorite photo button on hover")
	}
	fx, fy := favNode.Bounds.X+favNode.Bounds.W/2, favNode.Bounds.Y+favNode.Bounds.H/2
	tt.Press(ui.Point{X: fx, Y: fy}, 0)
	tt.Advance(60 * time.Millisecond)
	tt.Release(ui.Point{X: fx, Y: fy})
	tt.Advance(50 * time.Millisecond)
	if !favorite.Peek() {
		t.Fatal("expected favorite to toggle true")
	}
	if tt.Image() == nil {
		t.Fatal("nil image during favorite toggle animation")
	}
	// Let spring settle.
	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite photo"); !ok {
		t.Fatal("expected Unfavorite photo button after toggling")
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
					photocard.Favorite(true),
					photocard.FavoriteColor(sty.Oklch(0.76, 0.16, 80)),
					photocard.Title("Custom Frame"),
					photocard.Overlay(func() {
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

func TestCustomCornerSlotsReplaceDefaults(t *testing.T) {
	bmp := sampleBitmap(55, 85, 115)
	cardClicks := 0
	customClicks := 0

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			photocard.New(bmp,
				photocard.Title("Corner Override"),
				photocard.Selected(true),
				photocard.Favorite(true),
				photocard.Badge("IGNORED_BADGE"),
				photocard.Meta("IGNORED_META"),
				photocard.OnClick(func() { cardClicks++ }),
				photocard.TopLeft(func() {
					ui.Text("TL_CUSTOM").Style(sty.FontSize(10))
				}),
				photocard.TopRight(func() {
					btn := ui.ButtonBase().Style(sty.Padding(2, 6), sty.Radius(8)).Label("Custom action")
					btn.Children(func() { ui.Text("TR_BTN").Style(sty.FontSize(10)) })
					btn.OnClick(func() { customClicks++ })
				}),
				photocard.BottomLeft(func() {
					ui.Text("BL_CUSTOM").Style(sty.FontSize(10))
				}),
				photocard.BottomRight(func() {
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
	for _, unwanted := range []string{"IGNORED_BADGE", "IGNORED_META"} {
		if tt.HasText(unwanted) {
			t.Errorf("custom corner slot should have replaced %q", unwanted)
		}
	}
	// Clicking custom button in TopRight should not fire parent card OnClick.
	btnNode, ok := tt.AccessByRole(ui.RoleButton, "Custom action")
	if !ok {
		t.Fatal("missing Custom action button in TopRight slot")
	}
	tt.ClickAt(ui.Point{X: btnNode.Bounds.X + btnNode.Bounds.W/2, Y: btnNode.Bounds.Y + btnNode.Bounds.H/2})
	if customClicks != 1 {
		t.Errorf("custom TopRight button clicks = %d; want 1", customClicks)
	}
	if cardClicks != 0 {
		t.Errorf("clicking custom TopRight button fired card OnClick %d times; want 0", cardClicks)
	}
}

func TestDarkImageFollowsLocalTheme(t *testing.T) {
	local := ui.NewSignal(theme.Light().UI())
	light, dark := sampleBitmap(240, 20, 10), sampleBitmap(10, 20, 240)
	mounts := 0
	tt := ui.NewTester(func() {
		ui.Themed(local).Children(func() {
			photocard.New(light, photocard.DarkImage(dark), photocard.TopRight(func() { mounts++ })).Style(sty.Width(160))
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

func TestFavoriteAfterReenable(t *testing.T) {
	called := false
	off := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		photocard.New(nil, photocard.Interactive(true), photocard.Favorite(true), photocard.OnFavorite(func(next bool) { called = !next }), photocard.Disabled(off)).Style(sty.Width(220))
	}, 300, 300)
	defer tt.Close()
	tt.Frame()
	off.Set(false)
	tt.Advance(time.Second)
	node, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite photo")
	if !ok {
		t.Fatal("missing Unfavorite photo button after enable")
	}
	r := node.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if !called {
		t.Fatal("favorite action was not restored")
	}
}
