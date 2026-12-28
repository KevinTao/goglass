package filmstrip_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/filmstrip"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

func sampleThumb(r, g, b uint8) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 96, 72))
	for y := 0; y < 72; y++ {
		for x := 0; x < 96; x++ {
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return ui.NewBitmap(img)
}

func TestBasicRenderAndSlots(t *testing.T) {
	thumbs := []*ui.Bitmap{
		sampleThumb(40, 80, 140),
		sampleThumb(140, 90, 50),
		sampleThumb(50, 130, 95),
	}
	active := ui.NewSignal(0)
	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			filmstrip.New(active, len(thumbs), func(i int) filmstrip.Item {
				return filmstrip.Item{
					Image: thumbs[i],
					Badge: "RAW",
					Label: fmt.Sprintf("Photo %d", i+1),
				}
			},
				filmstrip.Header(func() {
					ui.Text("Sony A7R V · 35mm · f/5.6").Style(sty.FontSize(12))
				}),
				filmstrip.Footer(func() {
					ui.Text("当前范围 1 / 3").Style(sty.FontSize(11))
				}),
			).Style(sty.Width(640))
		})
	}
	tt := ui.NewTester(view, 700, 180)
	if tt.Image() == nil {
		t.Fatal("filmstrip rendered nil image")
	}
	for _, want := range []string{"Sony A7R V · 35mm · f/5.6", "当前范围 1 / 3"} {
		if !tt.HasText(want) {
			t.Errorf("missing text %q in %v", want, tt.Texts())
		}
	}
}

func TestSkinsSizesAndThemes(t *testing.T) {
	thumb := sampleThumb(70, 110, 150)
	skins := []struct {
		name string
		opt  filmstrip.Option
	}{
		{"solid", filmstrip.Solid(true)},
		{"liquid", filmstrip.Liquid(true)},
		{"lens", filmstrip.Lens(true)},
		{"lens-regular", filmstrip.ClearGlass(false)},
		{"custom", filmstrip.LiquidWith(liquid.Material{Style: liquid.Clear, Refraction: 16, Bezel: 10, Specular: true})},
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
			for _, sz := range filmstrip.Sizes {
				t.Run(th.name+"/"+sk.name+"/"+sz.String(), func(t *testing.T) {
					active := ui.NewSignal(2)
					view := func() {
						ui.Themed(th.th).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
							filmstrip.New(active, 12, func(i int) filmstrip.Item {
								if i == 0 {
									return filmstrip.Item{Label: "Placeholder"}
								}
								return filmstrip.Item{Image: thumb, Badge: "HEIC"}
							}, sz, sk.opt).Style(sty.Width(520))
						})
					}
					tt := ui.NewTester(view, 560, 140)
					if tt.Image() == nil {
						t.Fatalf("nil image for %s/%s/%s", th.name, sk.name, sz.String())
					}
				})
			}
		}
	}
}

func TestVirtualizationFor2400Items(t *testing.T) {
	thumb := sampleThumb(60, 90, 120)
	const total = 2400
	active := ui.NewSignal(1200)
	requested := make(map[int]bool)

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			filmstrip.New(active, total, func(i int) filmstrip.Item {
				requested[i] = true
				return filmstrip.Item{Image: thumb}
			}, filmstrip.Animated(false)).Style(sty.Width(640))
		})
	}
	tt := ui.NewTester(view, 700, 140)
	tt.Frame()

	if len(requested) == 0 {
		t.Fatal("expected visible thumbnails to be requested")
	}
	if len(requested) > 40 {
		t.Fatalf("virtualization failed: requested %d of %d items", len(requested), total)
	}
	if !requested[1200] {
		t.Fatalf("expected active item 1200 to be requested, got keys=%v", len(requested))
	}
}

func TestArrowButtonsAndKeyboardNavigation(t *testing.T) {
	thumb := sampleThumb(90, 70, 130)
	active := ui.NewSignal(1)
	changes := 0

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			filmstrip.New(active, 10, func(i int) filmstrip.Item {
				return filmstrip.Item{Image: thumb}
			},
				filmstrip.Animated(false),
				filmstrip.OnChange(func(int) { changes++ }),
			).Style(sty.Width(520))
		})
	}
	tt := ui.NewTester(view, 560, 140)

	// Click Next photo arrow.
	if err := tt.Click("Next photo"); err != nil {
		t.Fatalf("Click Next photo: %v", err)
	}
	if active.Peek() != 2 {
		t.Fatalf("after clicking Next photo, active = %d, want 2", active.Peek())
	}

	// Click Previous photo arrow.
	if err := tt.Click("Previous photo"); err != nil {
		t.Fatalf("Click Previous photo: %v", err)
	}
	if active.Peek() != 1 {
		t.Fatalf("after clicking Previous photo, active = %d, want 1", active.Peek())
	}

	// Focus tray and test Left / Right / Home / End keys.
	if err := tt.Focus("Filmstrip"); err != nil {
		t.Fatalf("Focus Filmstrip: %v", err)
	}
	before := active.Peek()
	tt.Key(0, ui.KeyRight)
	if active.Peek() != before+1 {
		t.Fatalf("KeyRight: active = %d, want %d", active.Peek(), before+1)
	}
	tt.Key(0, ui.KeyLeft)
	if active.Peek() != before {
		t.Fatalf("KeyLeft: active = %d, want %d", active.Peek(), before)
	}
	tt.Key(0, ui.KeyEnd)
	if active.Peek() != 9 {
		t.Fatalf("KeyEnd: active = %d, want 9", active.Peek())
	}
	tt.Key(0, ui.KeyHome)
	if active.Peek() != 0 {
		t.Fatalf("KeyHome: active = %d, want 0", active.Peek())
	}
	if changes == 0 {
		t.Fatal("expected OnChange to be invoked")
	}
}

func TestScrubbingDragAndWheelScroll(t *testing.T) {
	thumb := sampleThumb(110, 120, 80)
	active := ui.NewSignal(0)

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			filmstrip.New(active, 50, func(i int) filmstrip.Item {
				return filmstrip.Item{Image: thumb}
			}, filmstrip.ScrubLens(true)).Style(sty.Width(520))
		})
	}
	tt := ui.NewTester(view, 560, 140)
	tt.Frame()

	// Drag across the horizontal track to scrub active index and lift the lens.
	start := ui.Point{X: 100, Y: 50}
	end := ui.Point{X: 380, Y: 50}
	tt.Drag(start, end)
	tt.Advance(250 * time.Millisecond)

	if active.Peek() == 0 {
		t.Fatalf("expected scrubbing drag to advance active index, still 0")
	}

	// Wheel scroll over the strip should not panic and should keep rendering cleanly.
	tt.Scroll(ui.Point{X: 260, Y: 50}, 0, 180)
	tt.Frame()
	if tt.Image() == nil {
		t.Fatal("nil image after wheel scroll")
	}
}

func TestAverageColorAndAdaptiveFramelessArrows(t *testing.T) {
	brightImg := image.NewRGBA(image.Rect(0, 0, 64, 64))
	darkImg := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			brightImg.SetRGBA(x, y, color.RGBA{R: 245, G: 242, B: 235, A: 255})
			darkImg.SetRGBA(x, y, color.RGBA{R: 16, G: 22, B: 30, A: 255})
		}
	}
	brightTone := filmstrip.AverageColor(brightImg)
	darkTone := filmstrip.AverageColor(darkImg)
	if brightTone.R < 230 || darkTone.R > 30 {
		t.Fatalf("unexpected AverageColor: bright=%+v dark=%+v", brightTone, darkTone)
	}

	active := ui.NewSignal(0)
	items := []filmstrip.Item{
		{Image: ui.NewBitmap(brightImg), Tone: brightTone},
		{Image: ui.NewBitmap(darkImg), Tone: darkTone},
	}
	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			filmstrip.New(active, len(items), func(i int) filmstrip.Item {
				return items[i]
			}, filmstrip.Frameless(true)).Style(sty.Width(420))
		})
	}
	tt := ui.NewTester(view, 460, 140)
	tt.Frame()
	active.Set(1)
	tt.Advance(200 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("nil image after switching active photo tone")
	}
}

func TestCurvedWheelMode(t *testing.T) {
	thumb := sampleThumb(80, 110, 150)
	active := ui.NewSignal(5)
	curved := ui.NewSignal(true)

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			filmstrip.New(active, 30, func(i int) filmstrip.Item {
				return filmstrip.Item{Image: thumb, Badge: "RAW"}
			},
				filmstrip.Curved(curved),
				filmstrip.ArcDrop(28),
				filmstrip.Frameless(true),
			).Style(sty.Width(560))
		})
	}
	tt := ui.NewTester(view, 600, 180)
	tt.Frame()
	active.Set(8)
	tt.Advance(200 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("nil image in curved wheel mode")
	}
	// Toggle curved off -> straight smoothly.
	curved.Set(false)
	tt.Advance(200 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("nil image after straightening curved wheel")
	}
}

func TestCustomizationOptionsAndCallbacks(t *testing.T) {
	thumb := sampleThumb(75, 105, 145)
	active := ui.NewSignal(2)
	hovered := -99
	scrubStarted := false
	scrubEnded := false
	placeholderDrawn := false

	opt := filmstrip.DefaultOptics()
	opt.Refraction = 22
	opt.Dispersion = 0.12

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			filmstrip.New(active, 16, func(i int) filmstrip.Item {
				if i == 0 {
					return filmstrip.Item{Label: "Empty"}
				}
				return filmstrip.Item{Image: thumb, Badge: "RAW"}
			},
				filmstrip.ThumbHeight(52),
				filmstrip.ThumbAspect(1.5),
				filmstrip.ThumbGap(8),
				filmstrip.ThumbRadius(10),
				filmstrip.TrayPadding(8),
				filmstrip.ActiveGap(6),
				filmstrip.ActiveScale(1.18),
				filmstrip.CurvedActiveScale(1.36),
				filmstrip.RimWidth(2),
				filmstrip.InactiveDim(0.35),
				filmstrip.ShowBadges(false),
				filmstrip.EdgeFadeWidth(30),
				filmstrip.ArrowSize(38),
				filmstrip.QuietOpacity(0.6),
				filmstrip.Optics(opt),
				filmstrip.CurvedMinimal(false),
				filmstrip.WheelScroll(false),
				filmstrip.KeyboardNav(false),
				filmstrip.Placeholder(func(p *ui.Painter, r ui.Rect) {
					placeholderDrawn = true
					p.Fill(r, sty.RGB(40, 44, 52), 4)
				}),
				filmstrip.OnHover(func(idx int) { hovered = idx }),
				filmstrip.OnScrubStart(func(int) { scrubStarted = true }),
				filmstrip.OnScrubEnd(func(int) { scrubEnded = true }),
			).Style(sty.Width(540))
		})
	}
	tt := ui.NewTester(view, 580, 160)
	tt.Frame()
	if !placeholderDrawn {
		t.Error("expected custom Placeholder painter to be called for nil image")
	}

	// KeyboardNav(false) should ignore arrow keys.
	if err := tt.Focus("Filmstrip"); err != nil {
		t.Fatalf("Focus: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if active.Peek() != 2 {
		t.Fatalf("expected KeyboardNav(false) to ignore KeyRight, got active=%d", active.Peek())
	}

	// Hover should invoke OnHover.
	tt.MoveTo(ui.Point{X: 260, Y: 56})
	if hovered < 0 {
		t.Fatalf("expected OnHover to fire with valid index, got %d", hovered)
	}

	// Drag should fire OnScrubStart and OnScrubEnd.
	tt.Drag(ui.Point{X: 140, Y: 56}, ui.Point{X: 380, Y: 56})
	tt.Advance(200 * time.Millisecond)
	if !scrubStarted || !scrubEnded {
		t.Fatalf("expected scrub callbacks to fire: start=%v end=%v", scrubStarted, scrubEnded)
	}
}
