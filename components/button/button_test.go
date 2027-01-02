package button_test

import (
	"image"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// page is the backdrop the pixel tests draw on, in daylight.
var page = sty.RGB(200, 210, 220)

// gallery is a view with one button of each shape, for the tests to reach.
func gallery(app *app) func() {
	return func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10), sty.Gap(8)).Children(func() {
			ui.Row().Style(sty.Gap(8)).Children(func() {
				button.New("Save", button.Primary, button.MD, button.OnClick(app.save))
				button.New("Later", button.Outline, button.MD, button.Disabled(true), button.OnClick(app.later))
				button.New("", button.Icon, button.Name("Delete"), button.Leading(trash))
				button.New("Glass", button.Glass, button.MD)
			})
			ui.Row().Style(sty.Gap(8)).Children(func() {
				for _, s := range button.Sizes {
					button.New("Size", button.Outline, s)
				}
				for _, s := range button.IconSizes {
					button.New("", s, button.Name("Settings"), button.Outline, button.Leading(gear))
				}
			})
		})
	}
}

type app struct {
	saved, late int
}

func (a *app) save()  { a.saved++ }
func (a *app) later() { a.late++ }

// trash and gear are the icons of the tests, parsed once.
var (
	trash = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 6h18"/><path d="M19 6v14H5V6"/></svg>`))
	gear  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="3"/></svg>`))
)

func newTester(app *app, w, h int) *ui.Tester {
	return ui.NewTester(gallery(app), float32(w), float32(h))
}

func TestClickRunsTheAction(t *testing.T) {
	app := &app{}
	tt := newTester(app, 420, 140)
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if app.saved != 1 {
		t.Errorf("Save ran %d times; want 1", app.saved)
	}
}

func TestDisabledTakesNoClick(t *testing.T) {
	app := &app{}
	tt := newTester(app, 420, 140)
	// The click lands on the button, and the button does nothing with it.
	if err := tt.Click("Later"); err != nil {
		t.Fatal(err)
	}
	if app.late != 0 {
		t.Errorf("a disabled button ran its action %d times", app.late)
	}
	info, ok := tt.AccessByRole(ui.RoleButton, "Later")
	if !ok || !info.Disabled {
		t.Errorf("the disabled button reads as %+v, found %v", info, ok)
	}
}

func TestEveryButtonHasAName(t *testing.T) {
	tt := newTester(&app{}, 420, 140)
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == "" {
			t.Errorf("a button at %v has no name", a.Bounds)
		}
	}
	// An icon button is named by its Label, as the design system asks.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Delete"); !ok {
		t.Error("the icon button named Delete is missing")
	}
}

func TestSizes(t *testing.T) {
	tt := newTester(&app{}, 420, 140)
	want := map[string]float32{"Size": 0} // heights read below, in order
	_ = want

	heights := []float32{24, 28, 32, 36}
	for _, h := range heights {
		// Sizes are 24, 28, 32 and 36 DIPs tall, up to rounding.
		found := false
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton && a.Name == "Size" && math.Abs(float64(a.Bounds.H-h)) < 0.01 {
				found = true
			}
		}
		if !found {
			t.Errorf("no button of height %v", h)
		}
	}
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == "Settings" && math.Abs(float64(a.Bounds.W-a.Bounds.H)) > 0.01 {
			t.Errorf("an icon button is %v wide and %v tall; want a square", a.Bounds.W, a.Bounds.H)
		}
	}
}

// pixel reads a pixel of a tester's frame at DIP coordinates, the scale 1.
func pixel(img *image.RGBA, x, y int) (r, g, b uint8) {
	i := img.PixOffset(x, y)
	return img.Pix[i], img.Pix[i+1], img.Pix[i+2]
}

func near(got uint8, want float64) bool { return math.Abs(float64(got)-want) <= 2 }

// TestGlassFace checks the material composites as the stylesheet does: clear
// glass is 55% white over what is behind it, its text sits on top and stays
// sharp, and the pointer thins the pane rather than recoloring it.
func TestGlassFace(t *testing.T) {
	tt := ui.NewTester(gallery(&app{}), 420, 140)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)

	info, ok := tt.AccessByRole(ui.RoleButton, "Glass")
	if !ok {
		t.Fatal("no Glass button")
	}
	b := info.Bounds
	img := tt.Image()
	r, g, bl := pixel(img, int(b.X+b.W/2), int(b.Y+8))
	// 0.549 * 255 + 0.451 * page
	for i, got := range []uint8{r, g, bl} {
		want := 0.549*255 + 0.451*float64([]uint8{200, 210, 220}[i])
		if !near(got, want) {
			t.Errorf("glass face channel %d = %d; want %.0f", i, got, want)
		}
	}

	// The label is painted over the face, in the ink, and is not blurred by
	// the backdrop blur: the bug a layer above the content would cause.
	darkest := uint8(255)
	for y := int(b.Y); y < int(b.Y+b.H); y++ {
		for x := int(b.X); x < int(b.X+b.W); x++ {
			if v, _, _ := pixel(img, x, y); v < darkest {
				darkest = v
			}
		}
	}
	if darkest > 60 {
		t.Errorf("the label's darkest pixel is %d; the ink is 13, so the text is washed out", darkest)
	}

	// Under the pointer the pane becomes a 12% tint of the ink.
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(250 * time.Millisecond)
	img = tt.Image()
	r, _, _ = pixel(img, int(b.X+b.W/2), int(b.Y+8))
	want := 0.12*13 + 0.88*200
	if !near(r, want) {
		t.Errorf("hovered glass = %d; want %.0f, a 12%% tint of the ink over the page", r, want)
	}
}

// TestPrimaryFace checks the solid pane: the ink at 88%, over the page.
func TestPrimaryFace(t *testing.T) {
	tt := ui.NewTester(gallery(&app{}), 420, 140)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)

	info, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("no Save button")
	}
	b := info.Bounds
	r, _, _ := pixel(tt.Image(), int(b.X+b.W/2), int(b.Y+8))
	want := 0.878*22 + 0.122*200
	if !near(r, want) {
		t.Errorf("primary face = %d; want %.0f", r, want)
	}
}

// TestFocusRing checks that focusing a button draws the ring without moving
// what is inside it: the stylesheet reserves the border, so recoloring it
// changes no layout.
func TestFocusRing(t *testing.T) {
	tt := ui.NewTester(gallery(&app{}), 420, 140)
	tt.SetScale(1)
	before, ok := tt.Find("Save")
	if !ok {
		t.Fatal("no Save button")
	}
	info, _ := tt.AccessByRole(ui.RoleButton, "Save")
	r0, g0, b0 := pixel(tt.Image(), int(info.Bounds.X+info.Bounds.W/2), int(info.Bounds.Y-2))

	tt.Key(0, ui.KeyTab) // the first button takes the focus
	tt.Advance(250 * time.Millisecond)
	after, ok := tt.Find("Save")
	if !ok || before != after {
		t.Errorf("the label moved on focus: %v -> %v", before, after)
	}
	r1, g1, b1 := pixel(tt.Image(), int(info.Bounds.X+info.Bounds.W/2), int(info.Bounds.Y-2))
	if r0 == r1 && g0 == g1 && b0 == b1 {
		t.Error("no focus ring is drawn outside the button")
	}
}

func TestFocusRingBands(t *testing.T) {
	backdrop := sty.RGB(96, 108, 120)
	for _, tokens := range []theme.Theme{theme.Light(), theme.Dark()} {
		u := tokens.UI()
		tt := ui.NewTester(func() {
			ui.Themed(u).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(backdrop), sty.Padding(12)).Children(func() {
				button.New("Focus", button.Ghost)
			})
		}, 180, 80)
		tt.SetScale(2)
		b, ok := tt.AccessByRole(ui.RoleButton, "Focus")
		if !ok {
			t.Fatal("missing button")
		}
		tt.Key(0, ui.KeyTab)
		tt.Advance(300 * time.Millisecond)
		x, top := int((b.Bounds.X+b.Bounds.W/2)*2), int(b.Bounds.Y*2)
		// Sample every device pixel outward from the edge at 2x scale.
		outer := tokens.FocusLine.Over(backdrop)
		for i, want := range []sty.Color{tokens.Background, tokens.Background, outer, outer, outer, outer, backdrop} {
			got := tt.Image().RGBAAt(x, top-1-i)
			if !near(got.R, float64(want.R)) || !near(got.G, float64(want.G)) || !near(got.B, float64(want.B)) {
				t.Errorf("dark=%v, pixel %d outside button: got %v, want %v", tokens.Dark, i+1, got, want)
			}
		}
	}
}

// TestPrimaryStandsOnAShadow checks the shadow under the solid pane.
func TestPrimaryStandsOnAShadow(t *testing.T) {
	tt := ui.NewTester(gallery(&app{}), 420, 140)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)
	info, _ := tt.AccessByRole(ui.RoleButton, "Save")
	b := info.Bounds
	img := tt.Image()
	under, _, _ := pixel(img, int(b.X+b.W/2), int(b.Y+b.H+3))
	page, _, _ := pixel(img, int(b.X+b.W/2), int(b.Y+b.H+16))
	if under >= page {
		t.Errorf("no shadow under the primary button: %d under it, %d on the page", under, page)
	}
}

// TestBorderSitsOnThePage checks background-clip: padding-box: the hairline
// is composited over what is behind the button, not over its fill, which is
// what keeps the edge light and the border apart instead of one heavy outline.
func TestBorderSitsOnThePage(t *testing.T) {
	tt := ui.NewTester(gallery(&app{}), 420, 140)
	tt.SetScale(2)
	tt.Advance(250 * time.Millisecond)

	info, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("no Save button")
	}
	b := info.Bounds
	img := tt.Image()
	// The primary hairline is the ink mixed with the edge at 68.6% alpha.
	r, _, _ := pixel(img, int(b.X*2), int((b.Y+b.H/2)*2))
	overPage := 0.686*22 + 0.314*200
	overFill := 0.686*22 + 0.314*(0.878*22+0.122*200)
	if math.Abs(float64(r)-overPage) >= math.Abs(float64(r)-overFill) {
		t.Errorf("border reads %d; it sits over the fill (%.0f) rather than the page (%.0f)",
			r, overFill, overPage)
	}
}

// TestEdgeQuietsTheLines checks that Edge scales the line of light, and only
// it: the fill and the hairline stay as they are.
func TestEdgeQuietsTheLines(t *testing.T) {
	view := func(edge float32) func() {
		return func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10)).Children(func() {
				button.New("Save", button.Primary, button.MD, button.Edge(edge))
			})
		}
	}
	rim := func(edge float32) uint8 {
		tt := ui.NewTester(view(edge), 200, 80)
		tt.SetScale(2)
		tt.Advance(250 * time.Millisecond)
		info, ok := tt.AccessByRole(ui.RoleButton, "Save")
		if !ok {
			t.Fatal("no Save button")
		}
		b := info.Bounds
		r, _, _ := pixel(tt.Image(), int((b.X+b.W/2)*2), int(b.Y*2)+1)
		return r
	}

	fill := 0.878*22 + 0.122*200
	// The rim lies over the inner line, which Edge scales with it.
	line := func(edge float64) float64 {
		inner := (0.07 * edge) * 255
		over := inner + (1-0.07*edge)*fill
		return (0.30*edge)*255 + (1-0.30*edge)*over
	}
	if got := rim(1); !near(got, line(1)) {
		t.Errorf("Edge(1) rim = %d; want %.0f, the stylesheet's", got, line(1))
	}
	if got := rim(0.5); !near(got, line(0.5)) {
		t.Errorf("Edge(0.5) rim = %d; want %.0f", got, line(0.5))
	}
	if got := rim(0); !near(got, fill) {
		t.Errorf("Edge(0) rim = %d; want the bare fill, %.0f", got, fill)
	}
}

// Straight sections are evenly lit. Explicit taper profiles remain available.
func TestEdgeEnds(t *testing.T) {
	rim := func(opts ...button.Option) (ends, middle uint8) {
		view := func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10)).Children(func() {
				button.New("Save the document now", append([]button.Option{button.Primary, button.MD}, opts...)...)
			})
		}
		tt := ui.NewTester(view, 420, 80)
		tt.SetScale(2)
		tt.Advance(250 * time.Millisecond)
		info, ok := tt.AccessByRole(ui.RoleButton, "Save the document now")
		if !ok {
			t.Fatal("no button")
		}
		b := info.Bounds
		img := tt.Image()
		at := func(k float32) uint8 {
			r, _, _ := pixel(img, int((b.X+b.W*k)*2), int(b.Y*2)+1)
			return r
		}
		return at(0.15), at(0.5)
	}

	ends, middle := rim()
	explicitEnd, explicitMiddle := rim(button.EdgeEnds(0.55))
	flatEnd, flatMiddle := rim(button.EdgeEnds(1))
	if ends != middle || flatEnd != flatMiddle || !near(middle, float64(flatMiddle)) {
		t.Errorf("default rim (%d, %d), explicit flat rim (%d, %d)", ends, middle, flatEnd, flatMiddle)
	}
	if explicitEnd >= ends || !near(explicitMiddle, float64(middle)) {
		t.Errorf("explicit 55%% taper (%d,%d), default (%d,%d)", explicitEnd, explicitMiddle, ends, middle)
	}
	if want := 0.30*255 + 0.70*(0.07*255+0.93*(0.878*22+0.122*200)); !near(middle, want) {
		t.Errorf("center of rim = %d; want %.0f", middle, want)
	}
	tapered, center := rim(button.EdgeEnds(0.45))
	if tapered >= explicitEnd || !near(center, float64(middle)) {
		t.Errorf("45%% rim (%d, %d), default rim (%d, %d)", tapered, center, ends, middle)
	}
}

// TestCircle checks Circle: the corners fall outside the face, so a square icon
// button reads as a circle, while a button without it keeps its square corners.
func TestCircle(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10), sty.Gap(8)).Children(func() {
			button.New("", button.IconLG, button.Primary, button.Circle(true),
				button.Name("Round"), button.Leading(gear))
			button.New("", button.IconLG, button.Primary,
				button.Name("Square"), button.Leading(gear))
		})
	}, 120, 130)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)

	img := tt.Image()
	corner := func(name string) (uint8, ui.Rect) {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("no %s button", name)
		}
		b := info.Bounds
		// Four DIPs in from the corner: inside a square button's rounded
		// corner, outside a circle of half its height.
		r, _, _ := pixel(img, int(b.X+4), int(b.Y+4))
		return r, b
	}

	round, rb := corner("Round")
	if math.Abs(float64(rb.W-rb.H)) > 0.01 {
		t.Errorf("the round button is %v by %v; want a square", rb.W, rb.H)
	}
	if !near(round, 200) {
		t.Errorf("the round button's corner is %d; want the page's 200 outside the circle", round)
	}

	square, _ := corner("Square")
	if square >= 150 {
		t.Errorf("the square button's corner is %d; it should be its face, not the page", square)
	}

	// The middle is still the face: Circle changes the shape, not the fill.
	r, _, _ := pixel(img, int(rb.X+4), int(rb.Y+rb.H/2))
	if near(r, 200) {
		t.Errorf("the round button's middle is the page (%d); the face did not paint", r)
	}
}

// TestPill checks Pill: corners take half the height for a capsule shape,
// labeled buttons gain capsule horizontal padding, icon buttons stay square,
// and Pill(false) restores the default rounded rectangle.
func TestPill(t *testing.T) {
	var pillR, rectR, resetR, iconPillR float32
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Start), sty.Background(page), sty.Padding(10), sty.Gap(8)).Children(func() {
			pillR = button.New("Save", button.Primary, button.LG, button.Pill(true), button.Name("Capsule")).CornerRadius()
			rectR = button.New("Save", button.Primary, button.LG, button.Name("Rect")).CornerRadius()
			resetR = button.New("Save", button.Primary, button.LG, button.Pill(true), button.Pill(false), button.Name("Reset")).CornerRadius()
			iconPillR = button.New("", button.IconLG, button.Primary, button.Pill(true),
				button.Name("IconPill"), button.Leading(gear)).CornerRadius()
		})
	}, 220, 220)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)

	if pillR != 18 {
		t.Errorf("LG pill radius = %v; want 18 (height/2)", pillR)
	}
	if iconPillR != 18 {
		t.Errorf("IconLG pill radius = %v; want 18 (height/2)", iconPillR)
	}
	if resetR != rectR {
		t.Errorf("Pill(false) radius = %v; want default %v", resetR, rectR)
	}

	img := tt.Image()
	cornerPixel := func(name string) (uint8, ui.Rect) {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("no %s button", name)
		}
		b := info.Bounds
		r, _, _ := pixel(img, int(b.X+4), int(b.Y+4))
		return r, b
	}

	pillCorner, pb := cornerPixel("Capsule")
	rectCorner, rb := cornerPixel("Rect")
	if !near(pillCorner, 200) {
		t.Errorf("pill corner = %d; want the page's 200 outside the capsule cap", pillCorner)
	}
	if rectCorner >= 150 {
		t.Errorf("rect corner = %d; want the button face, not the page", rectCorner)
	}
	if math.Abs(float64(pb.H-rb.H)) > 0.01 {
		t.Errorf("pill height = %v; want %v", pb.H, rb.H)
	}
	if pb.W <= rb.W {
		t.Errorf("pill width = %v; want wider than rounded-rect width %v due to capsule padding", pb.W, rb.W)
	}
	// Middle of the pill button still paints the face.
	midR, _, _ := pixel(img, int(pb.X+pb.W/2), int(pb.Y+pb.H/2))
	if near(midR, 200) {
		t.Errorf("pill middle = %d; the face did not paint", midR)
	}

	// Icon button with Pill(true) stays square.
	iconInfo, ok := tt.AccessByRole(ui.RoleButton, "IconPill")
	if !ok {
		t.Fatal("no IconPill button")
	}
	if math.Abs(float64(iconInfo.Bounds.W-iconInfo.Bounds.H)) > 0.01 {
		t.Errorf("IconPill is %v by %v; want square", iconInfo.Bounds.W, iconInfo.Bounds.H)
	}

	// Pill works across all sizes and skins.
	for _, s := range button.Sizes {
		var got float32
		st := ui.NewTester(func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(8), sty.Gap(6)).Children(func() {
				got = button.New("Go", button.Outline, s, button.Pill(true)).CornerRadius()
				button.New("Liquid", button.Primary, s, button.Pill(true), button.Liquid(true))
				button.New("Lens", button.Glass, s, button.Pill(true), button.Lens(true))
			})
		}, 320, 80)
		info, ok := st.AccessByRole(ui.RoleButton, "Go")
		if !ok {
			t.Fatalf("size %s: missing Go button", s)
		}
		if math.Abs(float64(got-info.Bounds.H/2)) > 0.01 {
			t.Errorf("size %s: pill radius = %v; want %v", s, got, info.Bounds.H/2)
		}
		if st.Image() == nil {
			t.Errorf("size %s: nil image", s)
		}
	}
}

// TestLensGlowReachesTheGrownEdge checks that the press light follows an
// interactive Liquid Glass pane as it grows: the ring the pane gains under the
// press is lit, rather than left as a dark band between the face and the rim.
func TestLensGlowReachesTheGrownEdge(t *testing.T) {
	face := func(theme.Theme, button.Variant, bool) ui.Material {
		return liquid.Material{
			Style: liquid.Clear, Tint: sty.RGB(0, 0, 0),
			Refraction: 30, Bezel: 16, Interactive: true, SoftwareLens: true,
		}
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			button.New("", button.IconLG, button.Primary, button.Circle(true),
				button.LiquidWith(face), button.Name("Round"))
		})
	}, 120, 100)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)

	info, ok := tt.AccessByRole(ui.RoleButton, "Round")
	if !ok {
		t.Fatal("no round button")
	}
	b := info.Bounds
	tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
	tt.Advance(400 * time.Millisecond)

	img := tt.Image()
	cx, cy := int(b.X+b.W/2), int(b.Y+b.H/2)
	// Find the pane's outer edge on its middle row: the first dark pixel
	// walking in from the page.
	edge := -1
	for x := cx + 40; x > cx; x-- {
		r, g, bl := pixel(img, x, cy)
		if r < 100 && g < 100 && bl < 100 {
			edge = x
			break
		}
	}
	if edge < 0 {
		t.Fatal("no dark lens edge")
	}
	// Two DIPs inside it: outside the element's layout box, which is where
	// the light stopped before it followed the pane.
	r, g, bl := pixel(img, edge-2, cy)
	if r <= 10 || g <= 10 || bl <= 10 {
		t.Errorf("the grown ring is unlit: %d, %d, %d at %d", r, g, bl, edge-2)
	}
}

// TestLiquidFace checks the glass plugin's face: it draws, it reads as its own
// material, and it takes a click.
func TestLiquidFace(t *testing.T) {
	app := &app{}
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10), sty.Gap(8)).Children(func() {
			button.New("Save", button.Primary, button.MD, button.Liquid(true), button.OnClick(app.save))
			button.New("Save", button.Primary, button.MD)
		})
	}
	tt := ui.NewTester(view, 200, 100)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)

	all := tt.AccessAll()
	var liquid, solid ui.Rect
	for _, a := range all {
		if a.Role == ui.RoleButton && a.Name == "Save" {
			if liquid == (ui.Rect{}) {
				liquid = a.Bounds
			} else {
				solid = a.Bounds
			}
		}
	}
	if liquid == (ui.Rect{}) || solid == (ui.Rect{}) {
		t.Fatalf("found %v and %v", liquid, solid)
	}
	img := tt.Image()
	// The plugin's pane is not the stylesheet's: its face differs by more than
	// antialiasing, and it is what shows through the glass, not plain ink.
	lr, _, _ := pixel(img, int(liquid.X+liquid.W/2), int(liquid.Y+8))
	sr, _, _ := pixel(img, int(solid.X+solid.W/2), int(solid.Y+8))
	if lr == sr {
		t.Errorf("the liquid face is the solid one: %d", lr)
	}

	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if app.saved != 1 {
		t.Errorf("clicking a liquid button ran its action %d times", app.saved)
	}
}

// TestPressEases checks that pressing moves the button over the transition
// rather than jumping: half way through it has moved part of the DIP, and it
// settles on one.
func TestPressEases(t *testing.T) {
	tt := ui.NewTester(gallery(&app{}), 420, 140)
	tt.SetScale(1)
	info, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("no Save button")
	}
	before := info.Bounds
	tt.Press(ui.Point{X: before.X + before.W/2, Y: before.Y + before.H/2}, 0)
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	mid, _ := tt.AccessByRole(ui.RoleButton, "Save")
	tt.Advance(250 * time.Millisecond)
	after, _ := tt.AccessByRole(ui.RoleButton, "Save")

	// The button's middle: the press growth scales around it, which leaves it
	// where it is, while the press moves it down.
	drop := func(r ui.Rect) float32 {
		return (r.Y + r.H/2) - (before.Y + before.H/2)
	}
	if drop(mid.Bounds) <= 0 {
		t.Errorf("after 40 ms the button had not moved: %v -> %v", before, mid.Bounds)
	}
	if drop(mid.Bounds) >= drop(after.Bounds) {
		t.Errorf("the press did not ease: %v at 40 ms, %v settled", drop(mid.Bounds), drop(after.Bounds))
	}
	// The press moves it a DIP, and the press growth scales that step with
	// the rest of the button.
	if drop := drop(after.Bounds); drop < 0.9 || drop > 1.3 {
		t.Errorf("the button settled %v DIPs down; want about 1", drop)
	}
}

// TestDisabledFades checks that a button that becomes unavailable fades to half
// its opacity over the transition, as the stylesheet's does, instead of dimming
// at once.
func TestDisabledFades(t *testing.T) {
	off := ui.NewSignal(false)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10), sty.Gap(8)).Children(func() {
			button.New("Toggle", button.Outline, button.MD).OnClick(func() { off.Set(!off.Peek()) })
			button.New("Target", button.Primary, button.MD, button.Disabled(off))
		})
	}
	tt := ui.NewTester(view, 240, 120)
	tt.SetScale(2)
	tt.Advance(250 * time.Millisecond)

	info, _ := tt.AccessByRole(ui.RoleButton, "Target")
	b := info.Bounds
	face := func() uint8 {
		r, _, _ := pixel(tt.Image(), int((b.X+b.W/2)*2), int(b.Y*2)+16)
		return r
	}
	full := face()
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(40 * time.Millisecond)
	mid := face()
	tt.Advance(300 * time.Millisecond)
	done := face()

	if full >= mid || mid >= done {
		t.Fatalf("the button dimmed in one step: %d, %d, %d", full, mid, done)
	}
	// Half its opacity over the page, as the stylesheet has it.
	if want := 0.5*float64(full) + 0.5*200; math.Abs(float64(done)-want) > 3 {
		t.Errorf("disabled face = %d; want %.0f", done, want)
	}
}

// TestFocusRingEases checks that the focus ring fades in over the transition.
func TestFocusRingEases(t *testing.T) {
	tt := ui.NewTester(gallery(&app{}), 420, 140)
	tt.SetScale(2)
	tt.Advance(250 * time.Millisecond)

	info, _ := tt.AccessByRole(ui.RoleButton, "Save")
	b := info.Bounds
	ring := func() uint8 {
		r, _, _ := pixel(tt.Image(), int((b.X+b.W/2)*2), int(b.Y*2)-4)
		return r
	}
	none := ring()
	tt.Key(0, ui.KeyTab) // Key presents a frame 16 ms into the transition.
	atOnce := ring()
	tt.Advance(40 * time.Millisecond)
	mid := ring()
	tt.Advance(300 * time.Millisecond)
	settled := ring()

	if atOnce > none || atOnce <= mid {
		t.Errorf("unexpected first frame of ring fade: %d, was %d, next %d", atOnce, none, mid)
	}
	if settled >= mid || mid >= none {
		t.Errorf("the ring did not fade in: %d, %d, %d", none, mid, settled)
	}
}

// TestPressScaleShrinks checks the optional shrink: pressed, the button gives up
// the pixels at its edge, and not before.
func TestPressScaleShrinks(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10)).Children(func() {
			button.New("Wide button", button.Outline, button.MD, button.PressScale(0.8))
		})
	}
	tt := ui.NewTester(view, 240, 80)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)

	info, _ := tt.AccessByRole(ui.RoleButton, "Wide button")
	b := info.Bounds
	// A few DIPs inside the left edge, half way up: the face at rest.
	edge := func() uint8 {
		r, _, _ := pixel(tt.Image(), int(b.X+6), int(b.Y+b.H/2))
		return r
	}
	rest := edge()
	tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
	tt.Advance(250 * time.Millisecond)
	pressed := edge()

	if rest == pressed {
		t.Errorf("the button did not shrink: %d at rest and pressed", rest)
	}
	// Shrunk by a fifth, its left edge moved in by a tenth of its width, so
	// the pixel there is the page again.
	if !near(pressed, 200) {
		t.Errorf("pressed edge = %d; want the page's 200", pressed)
	}
}

func TestLiquidLinkKeepsContentOnHover(t *testing.T) {
	for _, custom := range []bool{false, true} {
		label := "Read more"
		tt := ui.NewTester(func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
				opts := []button.Option{button.Link, button.Liquid(true), button.Name("link"), button.Leading(gear), button.Trailing(trash)}
				if custom {
					opts = append(opts, button.Content(func() { ui.Text("Custom content") }))
				}
				button.New(label, opts...)
			})
		}, 320, 100)
		link, ok := tt.AccessByRole(ui.RoleButton, "link")
		if !ok {
			t.Fatal("missing link")
		}
		before := link.Bounds
		tt.MoveTo(ui.Point{X: before.X + before.W/2, Y: before.Y + before.H/2})
		tt.Advance(250 * time.Millisecond)
		link, ok = tt.AccessByRole(ui.RoleButton, "link")
		if !ok || link.Bounds != before || tt.HasText("Custom content") != custom || tt.HasText(label) == custom {
			t.Errorf("custom=%v: after hover got %v, %v; initial bounds %v", custom, tt.Texts(), link.Bounds, before)
		}
	}
}

func TestGrowIncludesButtonHitArea(t *testing.T) {
	for _, liquid := range []bool{false, true} {
		clicks := 0
		tt := ui.NewTester(func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
				button.New("Save", button.Liquid(liquid), button.OnClick(func() { clicks++ })).Style(sty.Grow(1))
			})
		}, 320, 80)
		b, ok := tt.AccessByRole(ui.RoleButton, "Save")
		if !ok || b.Bounds.W != 320 {
			t.Fatalf("liquid=%v: button bounds %v", liquid, b.Bounds)
		}
		tt.ClickAt(ui.Point{X: 310, Y: b.Bounds.Y + b.Bounds.H/2})
		if clicks != 1 {
			t.Errorf("liquid=%v: far edge received %d clicks", liquid, clicks)
		}
	}
}

func TestKeyedFocusSurvivesContentSurfaceAndOrderChanges(t *testing.T) {
	items := ui.NewSignalFunc([]string{"Save"}, nil)
	label := ui.NewSignal("Save")
	var save button.Button
	builds, clicks := 0, 0
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10), sty.Gap(8)).Children(func() {
			ui.For(items, func(id string) string { return id }, func(id string) {
				if id != "Save" {
					button.New(id)
					return
				}
				builds++
				save = button.New(label, button.Secondary, button.OnClick(func() { clicks++ }))
			})
		})
	}, 320, 100)

	tt.SetScale(1)
	info, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("missing Save button")
	}
	ringPixel := func(r ui.Rect) uint8 {
		return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)-2).R
	}
	idle := ringPixel(info.Bounds)
	tt.Key(0, ui.KeyTab)
	tt.Advance(250 * time.Millisecond)
	if !tt.Focused("Save") || ringPixel(info.Bounds) == idle {
		t.Fatal("keyed button failed to show keyboard focus")
	}
	items.Set([]string{"Other", "Save"})
	label.Set("Save file")
	tt.Frame()
	if target, ok := tt.AccessByRole(ui.RoleButton, "Save file"); !ok || !target.Focused || target.Bounds.X <= info.Bounds.X {
		t.Fatal("changing the label and inserting a sibling lost focus or did not move the button")
	}
	painted := false
	save.ReplaceSurface(func(p *ui.Painter, r ui.Rect) { painted = true; p.Fill(r, sty.RGB(60, 70, 80), save.CornerRadius()) })
	tt.Frame()
	if !painted || !tt.Focused("Save file") {
		t.Fatal("replacement surface did not draw or lost focus")
	}
	painted = false
	save.ReplaceSurface(nil)
	tt.Frame()
	if painted || builds != 1 || !tt.Focused("Save file") {
		t.Fatal("restoring the original skin repainted the temporary surface or replaced the button")
	}

	tt.Key(0, ui.KeyEnter)
	if clicks != 1 {
		t.Fatalf("keyboard activation ran %d times", clicks)
	}
}

func TestCustomControlBlurReachesButton(t *testing.T) {
	tokens := theme.Light()
	// A sharp black/white boundary behind a clear face shows the blur directly.
	tokens.Control = sty.Transparent
	render := func(blur float32) uint8 {
		tokens.ControlBlur = blur
		u := tokens.UI()
		tt := ui.NewTester(func() {
			ui.Themed(u).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(255, 255, 255)), sty.Padding(10)).
				Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W / 2, H: r.H}, sty.RGB(0, 0, 0), 0)
				}).Children(func() {
				button.New("", button.Outline, button.Name("blur"))
			})
		}, 160, 80)
		tt.SetScale(1)
		return tt.Image().RGBAAt(78, 26).R
	}
	clear, blurred := render(0), render(14)
	if clear != 0 || blurred < 20 {
		t.Fatalf("at backdrop boundary: blur 0 = %d, blur 14 = %d", clear, blurred)
	}
}

// TestFollowsThePointer checks that a button pressed and moved follows the
// pointer a little, and springs back when let go.
func TestFollowsThePointer(t *testing.T) {
	tt := newTester(&app{}, 420, 140)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("no Save button")
	}
	before := info.Bounds
	x, y := before.X+before.W/2, before.Y+before.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x + 30*float32(i)/6, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	info, _ = tt.AccessByRole(ui.RoleButton, "Save")
	beforeCenter := before.X + before.W/2
	if center := info.Bounds.X + info.Bounds.W/2; center <= beforeCenter+0.1 {
		t.Errorf("the button's middle is at %v after a 30 DIP drag from %v; want it to follow", center, beforeCenter)
	}
	if info.Bounds.W <= before.W+0.3 {
		t.Errorf("the button is %v wide after the drag; want it stretched from %v", info.Bounds.W, before.W)
	}
	tt.Release(ui.Point{X: x + 30, Y: y})
	tt.Advance(700 * time.Millisecond)
	info, _ = tt.AccessByRole(ui.RoleButton, "Save")
	if math.Abs(float64(info.Bounds.X+info.Bounds.W/2-beforeCenter)) > 0.75 {
		t.Errorf("the button settled at %v; want its place %v", info.Bounds.X+info.Bounds.W/2, beforeCenter)
	}
}

// TestFollowStopsWithReduceMotion checks that less motion leaves the button
// still while it is pressed and dragged.
func TestFollowStopsWithReduceMotion(t *testing.T) {
	tt := newTester(&app{}, 420, 140)
	tt.SetScale(1)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(200 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("no Save button")
	}
	before := info.Bounds
	x, y := before.X+before.W/2, before.Y+before.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x + 30*float32(i)/6, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	info, _ = tt.AccessByRole(ui.RoleButton, "Save")
	if math.Abs(float64(info.Bounds.X-before.X)) > 0.5 {
		t.Errorf("the button moved to %v from %v under reduce motion", info.Bounds.X, before.X)
	}
}

// TestPressedButtonLightsThePointer checks the highlight on a pressed button:
// the face at the pointer is brighter than at rest, on either face.
func TestPressedButtonLightsThePointer(t *testing.T) {
	for _, liquid := range []bool{false, true} {
		view := func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10)).Children(func() {
				button.New("Save", button.Primary, button.MD, button.Liquid(liquid))
			})
		}
		tt := ui.NewTester(view, 240, 100)
		tt.SetScale(1)
		tt.Advance(250 * time.Millisecond)
		info, ok := tt.AccessByRole(ui.RoleButton, "Save")
		if !ok {
			t.Fatal("no Save button")
		}
		b := info.Bounds
		at := func(r ui.Rect) uint8 {
			img := tt.Image()
			i := img.PixOffset(int(r.X+5), int(r.Y+r.H/2))
			return img.Pix[i]
		}
		rest := at(b)
		tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
		tt.Advance(200 * time.Millisecond)
		pressed, _ := tt.AccessByRole(ui.RoleButton, "Save")
		if lit := at(pressed.Bounds); lit <= rest+3 {
			t.Errorf("liquid=%v: the pressed button is %d at the pointer; want more than %d", liquid, lit, rest+3)
		}
	}
}

// TestPressGrowthCarriesTheLabel checks that the press grows the whole button,
// its label with it.
func TestPressGrowthCarriesTheLabel(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10)).Children(func() {
			button.New("Wide button", button.Outline, button.MD)
		})
	}
	tt := ui.NewTester(view, 240, 80)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)
	info, _ := tt.AccessByRole(ui.RoleButton, "Wide button")
	b := info.Bounds
	glyphs := func(r ui.Rect) (int, int) {
		img := tt.Image()
		x0, y0, x1, y1 := 10000, 10000, -1, -1
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if img.RGBAAt(x, y).R < 80 {
					x0, y0 = min(x0, x), min(y0, y)
					x1, y1 = max(x1, x), max(y1, y)
				}
			}
		}
		return x1 - x0 + 1, y1 - y0 + 1
	}
	w0, h0 := glyphs(b)
	tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
	tt.Advance(800 * time.Millisecond)
	info, _ = tt.AccessByRole(ui.RoleButton, "Wide button")
	w1, h1 := glyphs(info.Bounds)
	if w1 <= w0 {
		t.Errorf("the label is %d wide pressed, was %d; want it to grow with the button", w1, w0)
	}
	if h1 <= h0 {
		t.Errorf("the label is %d tall pressed, was %d; want it to grow with the button", h1, h0)
	}
}

// TestHairlinesAreOnePixel checks a control's finish is hairline work: the
// border round a clear pane and the line of light inside it are one device
// pixel each at 2x, so a control reads as sharply as the pane under it rather
// than as a band two pixels thick.
func TestHairlinesAreOnePixel(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10)).Children(func() {
			button.New("Outline", button.Outline, button.MD)
		})
	}
	tt := ui.NewTester(view, 240, 80)
	tt.SetScale(2)
	tt.Advance(250 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleButton, "Outline")
	if !ok {
		t.Fatal("no Outline button")
	}
	b := info.Bounds
	x := int((b.X + b.W/2) * 2)
	at := func(row int) int {
		r, _, _ := pixel(tt.Image(), x, int(b.Y*2)+row)
		return int(r)
	}
	border, rim, shoulder, fill := at(0), at(1), at(2), at(10)
	if border >= 190 {
		t.Errorf("the border reads %d over a page of 200; want the hairline, darker", border)
	}
	if rim <= 240 {
		t.Errorf("the line of light reads %d; want a full hairline of it", rim)
	}
	if shoulder >= rim || shoulder <= fill || fill > 235 {
		t.Errorf("expected a single crest with an inward falloff, got %d %d %d", rim, shoulder, fill)
	}
}

// TestClearGlassEdge checks that a pane of clear glass has an edge that reads
// against the page: the hairline is the theme's Border, and it is firmer than
// the stylesheet's so that a pane on a busy page still shows where it ends.
func TestClearGlassEdge(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10)).Children(func() {
			button.New("Outline", button.Outline, button.MD)
		})
	}
	tt := ui.NewTester(view, 240, 80)
	tt.SetScale(2)
	tt.Advance(250 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleButton, "Outline")
	if !ok {
		t.Fatal("no Outline button")
	}
	b := info.Bounds
	// The left border, over the page rather than over the fill.
	r, _, _ := pixel(tt.Image(), int(b.X*2), int((b.Y+b.H/2)*2))
	if int(200)-int(r) < 20 {
		t.Errorf("the outline's hairline reads %d over a page of 200; want at least 20 darker", r)
	}
}

// TestFaces checks Solid, Liquid and Lens skins across variants.
func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []button.Option
	}{
		{"solid", []button.Option{button.Lens(true), button.Solid(true)}},
		{"liquid", []button.Option{button.Liquid(true)}},
		{"lens", []button.Option{button.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clicks := 0
			tt := ui.NewTester(func() {
				ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(10), sty.Gap(8)).Children(func() {
					for _, v := range button.Variants {
						opts := append([]button.Option{v, button.MD, button.Strong(true), button.OnClick(func() { clicks++ })}, tc.opts...)
						button.New(v.String(), opts...)
					}
				})
			}, 640, 80)
			tt.Advance(200 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s buttons drew nothing", tc.name)
			}
			if err := tt.Click("primary"); err != nil {
				t.Fatal(err)
			}
			if clicks != 1 {
				t.Errorf("%s primary click ran %d times; want 1", tc.name, clicks)
			}
		})
	}
}

// TestLoading checks that a loading button disables clicks and shows
// LoadingLabel when provided.
func TestLoading(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(10)).Children(func() {
			button.New("Save", button.Loading(true), button.LoadingLabel("Saving…"),
				button.OnClick(func() { clicks++ }))
		})
	}, 240, 80)
	if !tt.HasText("Saving…") {
		t.Fatalf("expected loading label Saving…, got %v", tt.Texts())
	}
	if err := tt.Click("Saving…"); err == nil && clicks > 0 {
		t.Errorf("loading button ran OnClick %d times; want 0", clicks)
	}
}

func TestThemeUpdatesInPlace(t *testing.T) {
	builds := 0
	var btn button.Button
	tt := ui.NewTester(func() {
		builds++
		ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(128, 128, 128)), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
			btn = button.New("", button.Primary, button.LG, button.Name("Save"))
			btn.Style(sty.Width(120))
		})
	}, 240, 100)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)
	b := btn.Bounds()
	cx, cy := int(b.X+b.W/2), int(b.Y+b.H/2)
	lightPx := tt.Image().RGBAAt(cx, cy)

	tt.SetDark(true)
	tt.Advance(250 * time.Millisecond)
	darkPx := tt.Image().RGBAAt(cx, cy)

	if builds != 1 {
		t.Fatalf("view rebuilt on theme switch: builds = %d, want 1", builds)
	}
	if int(darkPx.R)-int(lightPx.R) < 100 {
		t.Fatalf("primary button did not follow theme in place: light=%v dark=%v", lightPx, darkPx)
	}
}

func TestScopedLightThemeInDarkWindow(t *testing.T) {
	lightUI := theme.Light().UI()
	show := ui.NewSignal(false)
	var btn button.Button
	tt := ui.NewTester(func() {
		ui.Show(show, func() {
			ui.Themed(lightUI).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(245, 245, 248)), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
				btn = button.New("Save", button.Outline, button.LG)
			})
		})
	}, 240, 100)
	tt.SetScale(1)
	tt.SetDark(true)
	show.Set(true)
	tt.Advance(250 * time.Millisecond)

	// Hovering triggers look()/AnimateColorTo to re-run outside construction (c.parent == 0).
	b := btn.Bounds()
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(250 * time.Millisecond)

	img := tt.Image()
	minLum := uint8(255)
	for y := int(b.Y) + 4; y < int(b.Y+b.H)-4; y++ {
		for x := int(b.X) + 4; x < int(b.X+b.W)-4; x++ {
			px := img.RGBAAt(x, y)
			if px.R < minLum {
				minLum = px.R
			}
		}
	}
	if minLum > 90 {
		t.Fatalf("solid outline button text inside ui.Themed(Light) turned light in dark window: minR=%d, want <= 90", minLum)
	}
}

// The same dark, idle Glass button should have two crisp highlights,
// a weaker inner shoulder and no white side rail on any built-in skin.
func TestGlassPillRimAcrossSkins(t *testing.T) {
	for _, tc := range []struct {
		name   string
		option button.Option
	}{
		{"Solid", button.Solid(true)}, {"Liquid", button.Liquid(true)}, {"Lens", button.Lens(true)},
		{"LensShader", button.LiquidWith(func(theme.Theme, button.Variant, bool) ui.Material {
			return liquid.Material{Style: liquid.Clear, Refraction: 20, Bezel: 16, Specular: true, SoftwareLens: true}
		})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(0, 0, 0)), sty.Padding(8)).Children(func() {
					button.New("", button.Glass, button.MD, button.Pill(true), tc.option).Style(sty.Width(118))
				})
			}, 134, 48)
			defer tt.Close()
			tt.SetScale(3)
			tt.Frame()
			im := tt.Image()
			at := func(x, y int) int { return int(im.RGBAAt(x, y).R) }
			const x, top, bottom = 67 * 3, 8 * 3, 40*3 - 1
			body := at(x, 72)
			if a, b := at(x, top), at(x, bottom); a < 75 || a > 100 || b < a-6 || b > a+6 {
				t.Fatalf("unbalanced or overexposed rim: top=%d bottom=%d", a, b)
			}
			for _, dir := range []int{1, -1} {
				y := top
				if dir < 0 {
					y = bottom
				}
				crest, inner, tail := at(x, y), at(x, y+dir), at(x, y+2*dir)
				if at(x, y-dir) != 0 || inner >= crest || inner <= tail || tail <= body || at(x, y+14*dir) > body+5 {
					t.Errorf("unexpected edge profile: outside=%d crest=%d shoulder=%d tail=%d body=%d", at(x, y-dir), crest, inner, tail, body)
				}
				if delta := at(x-60, y) - crest; delta > 3 || delta < -3 {
					t.Errorf("straight section changes by %d", delta)
				}
			}
			if at(24, 72) > body+6 || at(377, 72) > body+6 {
				t.Error("unexpected bright sidewall")
			}
		})
	}
}

func TestPrimaryDarkSFSymbolUsesVariantInk(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Themed(theme.Dark().UI()).Children(func() {
			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
				button.New("", button.Primary, button.Icon, button.Name("Add"), button.LeadingIcon(icon.SF("plus")))
			})
		})
	}, 120, 120)
	defer tt.Close()

	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("nil image")
	}
	// Dark Primary button has a light/white fill and dark ink. Inspect the
	// button center for dark icon strokes; if Color wasn't propagated, the SF
	// symbol would fall back to dark theme.Foreground (white) and vanish.
	minLuma := 255
	for y := 48; y <= 72; y++ {
		for x := 48; x <= 72; x++ {
			c := img.RGBAAt(x, y)
			luma := (int(c.R) + int(c.G) + int(c.B)) / 3
			if luma < minLuma {
				minLuma = luma
			}
		}
	}
	if minLuma > 160 {
		t.Fatalf("dark Primary button SF symbol blended into light fill: min center luma=%d, want dark ink stroke", minLuma)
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
