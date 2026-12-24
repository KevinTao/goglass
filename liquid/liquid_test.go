package liquid_test

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// stripes paints vertical black and white bands, so a displacement moves a
// sample from one band into the other and a blur softens the edge between them.
func stripes(p *ui.Painter, r ui.Rect) {
	for i, x := 0, r.X; x < r.X+r.W; i, x = i+1, x+8 {
		c := sty.RGB(245, 245, 245)
		if i%2 == 1 {
			c = sty.RGB(12, 12, 12)
		}
		p.Fill(ui.Rect{X: x, Y: r.Y, W: 8, H: r.H}, c, 0)
	}
}

// pane renders a pane of glass over stripes, with refraction set as given.
func pane(t *testing.T, refraction float32) *image.RGBA {
	t.Helper()
	m := liquid.Material{Style: liquid.Clear, SoftwareLens: true, Refraction: refraction, Bezel: 20}
	view := func() {

		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			stripes(p, r)
			m.PaintMaterial(p, ui.Rect{X: 40, Y: 40, W: 160, H: 100}, [4]float32{20, 20, 20, 20})
		})
	}
	tt := ui.NewTester(view, 240, 180)
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	return img
}

// TestRefractionMovesTheEdgeOnly checks that the lens bends the backdrop in its
// bezel and leaves the middle of the pane on the backdrop it sampled.
func TestRefractionMovesTheEdgeOnly(t *testing.T) {
	flat, bent := pane(t, 0.001), pane(t, 60)
	// The middle of the pane is 50 DIPs inside its edge, beyond the 20 DIP
	// bezel: the lens leaves it on the backdrop it sampled.
	for y := 70; y < 110; y++ {
		for x := 100; x < 140; x++ {
			if a, b := flat.RGBAAt(x, y), bent.RGBAAt(x, y); a != b {
				t.Fatalf("the middle changed with refraction at (%d, %d): %v then %v", x, y, a, b)
			}
		}
	}
	// A 20 DIP band along the left edge moves: count pixels that changed
	// there, rather than trusting one sample that may land on the same band.
	changed := 0
	for y := 45; y < 135; y++ {
		for x := 40; x < 60; x++ {
			a, b := flat.RGBAAt(x, y), bent.RGBAAt(x, y)
			if a != b {
				changed++
			}
		}
	}
	if changed == 0 {
		t.Error("the 20 DIP edge band did not move with refraction")
	}
}

// TestGlowBoxFollowsThePress checks that an interactive pane reports the box
// it grows into, so a highlight drawn over it can reach the grown edge: a light
// on the element's own box would leave a ring of unlit glass between them.
func TestGlowBoxFollowsThePress(t *testing.T) {
	m := liquid.Material{Style: liquid.Clear, SoftwareLens: true}.WithInteraction()
	const radius = float32(20)
	phase := 0
	var rest, pressed, still, boxAtPress ui.Rect
	var restRadius, pressedRadius, stillRadius float32
	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			el := ui.ButtonBase().Style(sty.Width(40), sty.Height(40), sty.Radius(radius)).Material(m)
			el.Draw(func(p *ui.Painter, box ui.Rect) {
				if phase == 0 {
					rest, restRadius = m.GlowBox(p, box, radius)
					return
				}
				boxAtPress = box
				pressed, pressedRadius = m.GlowBox(p, box, radius)
				// A pane that does not grow keeps its box, whatever the element
				// does.
				still, stillRadius = liquid.Material{Style: liquid.Clear}.GlowBox(p, box, radius)
			})
		})
	}, 100, 100)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if rest.W <= 0 || rest.H <= 0 {
		t.Fatalf("no box at rest: %v", rest)
	}
	if restRadius != radius {
		t.Errorf("at rest GlowBox radius = %v; want %v", restRadius, radius)
	}

	phase = 1
	tt.Press(ui.Point{X: rest.X + rest.W/2, Y: rest.Y + rest.H/2}, 0)
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if pressed.W <= rest.W || pressed.H <= rest.H {
		t.Errorf("pressed GlowBox = %v; want more than %v", pressed, rest)
	}
	if pressedRadius <= radius {
		t.Errorf("pressed GlowBox radius = %v; want more than %v", pressedRadius, radius)
	}
	// The pane grows around its middle, as PaintMaterial draws it.
	if dx := (pressed.X + pressed.W/2) - (rest.X + rest.W/2); math.Abs(float64(dx)) > 0.01 {
		t.Errorf("the grown box moved %v DIPs sideways from the middle", dx)
	}
	if still != boxAtPress || stillRadius != radius {
		t.Errorf("a still pane's GlowBox = %v by %v; want the element's box, %v by %v", still, stillRadius, boxAtPress, radius)
	}
}

func TestInteractiveReboundBouncesSlightly(t *testing.T) {
	m := liquid.Material{Style: liquid.Clear, SoftwareLens: true}.WithInteraction()
	const radius = float32(20)
	var rest, cur ui.Rect
	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			el := ui.ButtonBase().Style(sty.Width(40), sty.Height(40), sty.Radius(radius)).Material(m)
			el.Draw(func(p *ui.Painter, box ui.Rect) {
				if rest.W == 0 {
					rest = box
				}
				cur, _ = m.GlowBox(p, box, radius)
			})
		})
	}, 100, 100)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	tt.Frame()

	cx, cy := rest.X+rest.W/2, rest.Y+rest.H/2
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if cur.W <= rest.W {
		t.Fatalf("pressed GlowBox W = %v; want > %v", cur.W, rest.W)
	}

	tt.Release(ui.Point{X: cx, Y: cy})
	minW := rest.W
	for range 30 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		if cur.W < minW {
			minW = cur.W
		}
	}
	if minW >= rest.W {
		t.Errorf("rebound GlowBox min W = %v; want slight undershoot below %v", minW, rest.W)
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if math.Abs(float64(cur.W-rest.W)) > 0.05 {
		t.Errorf("rebound GlowBox did not settle: W = %v, want %v", cur.W, rest.W)
	}
}

// TestSpecularIsAHairlineTopAndBottom checks the lens's light: the first
// device pixel of the pane along its top and bottom edges, and nothing on the
// sides, which keep the pane's shade. It is drawn that way by the shader and by
// the software fallback, so a snapshot matches an accelerated frame.
func TestSpecularIsAHairlineTopAndBottom(t *testing.T) {
	render := func(m liquid.Material) *image.RGBA {
		view := func() {

			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, sty.RGB(120, 120, 120), 0)
				m.PaintMaterial(p, ui.Rect{X: 20, Y: 20, W: 80, H: 60}, [4]float32{12, 12, 12, 12})
			})
		}
		tt := ui.NewTester(view, 120, 100)
		tt.SetScale(2)
		return tt.Image()
	}
	for _, tt := range []struct {
		name string
		m    liquid.Material
	}{
		{"the lens", liquid.Material{Style: liquid.Clear, Specular: true, SoftwareLens: true, Refraction: 8, Bezel: 8}},
		{"the fallback", liquid.Material{Style: liquid.Clear, Specular: true, Refraction: 8, Bezel: 8}},
	} {
		img := render(tt.m)
		at := func(x, y int) int { return int(img.RGBAAt(x, y).R) }
		// The pane covers [40, 200) by [40, 160) in device pixels.
		mid, top, underTop := at(120, 100), at(120, 40), at(120, 41)
		bottom, overBottom := at(120, 159), at(120, 158)
		left := at(40, 100)
		if top < mid+30 || bottom < mid+30 {
			t.Errorf("%s: the light reads %d at the top and %d at the bottom over a pane of %d; want a lit hairline on both",
				tt.name, top, bottom, mid)
		}
		if underTop >= top || overBottom >= bottom || underTop <= mid || overBottom <= mid || at(120, 49) != mid || at(120, 150) != mid {
			t.Errorf("%s: expected a sharp crest fading inside 4 DIPs, got %d %d ... %d ... %d %d", tt.name, top, underTop, mid, overBottom, bottom)
		}
		if left > mid {
			t.Errorf("%s: the side reads %d over a pane of %d; want the shade, not the light", tt.name, left, mid)
		}
	}
}

// TestReduceTransparencyIsOpaque checks that the fallback is the same opaque
// pane over black and over white. goglass's Card is translucent, so filling it
// as it is would let each background through differently.
func TestReduceTransparencyIsOpaque(t *testing.T) {
	render := func(bg sty.Color) *image.RGBA {
		m := liquid.Material{Style: liquid.Regular}
		view := func() {

			ui.Themed(theme.Light().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, bg, 0)
					m.PaintMaterial(p, ui.Rect{X: 20, Y: 20, W: 120, H: 80}, [4]float32{16, 16, 16, 16})
				})
			})
		}
		tt := ui.NewTesterWith(view, 160, 120, ui.TesterOptions{
			Preferences: ui.Preferences{ReduceTransparency: true},
		})
		img := tt.Image()
		if img == nil {
			t.Fatal("no frame")
		}
		return img
	}
	black, white := render(sty.RGB(0, 0, 0)), render(sty.RGB(255, 255, 255))
	if a, b := black.RGBAAt(80, 60), white.RGBAAt(80, 60); a != b {
		t.Errorf("Reduce Transparency differs over black and white: %v then %v", a, b)
	}
	if _, _, _, a := white.RGBAAt(80, 60).RGBA(); a != 0xffff {
		t.Errorf("Reduce Transparency pane is not opaque: alpha %v", a)
	}
}

// renderMaterial puts the test surface over a real hole in the frame so the
// resulting alpha is observable. The pane occupies [10,90) in both axes.
func renderMaterial(m liquid.Material, radii [4]float32, prefs ui.Preferences, bg sty.Color, th *ui.Theme) *image.RGBA {
	view := func() {

		ui.Themed(th).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Hole(r, [4]float32{})
				p.Fill(r, bg, 0)
			}).Children(func() {
				ui.Box().Style(sty.Position(sty.Absolute), sty.Left(10), sty.Top(10), sty.Width(80), sty.Height(80), sty.Radius(radii[0], radii[1:]...)).Material(m)
			})
		})
	}
	return ui.NewTesterWith(view, 100, 100, ui.TesterOptions{Preferences: prefs}).Image()
}

func TestSoftwareRimLightContactStaysInside(t *testing.T) {
	m := liquid.Material{Style: liquid.Clear, Specular: true}
	img := renderMaterial(m, [4]float32{8, 8, 8, 8}, ui.Preferences{}, sty.RGB(255, 255, 255), ui.LightTheme())
	for _, x := range []int{10, 89} {
		if side := img.RGBAAt(x, 50).R; side >= 250 || side < 205 {
			t.Errorf("expected faint contact at x=%d, got %d", x, side)
		}
	}
	for _, x := range []int{9, 11, 88, 90} {
		if v := img.RGBAAt(x, 50).R; v != 255 {
			t.Errorf("contact spread beyond one pixel at x=%d, got %d", x, v)
		}
	}
}

func TestBackdropAlpha(t *testing.T) {
	bg := sty.RGB(204, 102, 51)
	for _, full := range []bool{false, true} {
		m := liquid.Material{Style: liquid.Regular, SoftwareLens: full}
		pixel := func(bg sty.Color) color.RGBA {
			return renderMaterial(m, [4]float32{}, ui.Preferences{}, bg, ui.LightTheme()).RGBAAt(50, 50)
		}
		if got := pixel(sty.Transparent); got != (color.RGBA{}) {
			t.Errorf("full lens %t: transparent backdrop became %v", full, got)
		}
		// Both renderers composite the sampled premultiplied color over the
		// frame. Toning a half-opaque color should use its straight RGB.
		opaque, half := pixel(bg), pixel(bg.Alpha(0.5))
		const a = 128.0 / 255
		composite := func(material, background uint8) uint8 {
			return uint8(math.Round(a*float64(material) + (1-a)*a*float64(background)))
		}
		want := color.RGBA{composite(opaque.R, bg.R), composite(opaque.G, bg.G), composite(opaque.B, bg.B), 192}
		for _, pair := range [][2]uint8{{half.R, want.R}, {half.G, want.G}, {half.B, want.B}, {half.A, want.A}} {
			if math.Abs(float64(pair[0])-float64(pair[1])) > 2 {
				t.Errorf("full lens %t: half-opaque backdrop got %v, want %v", full, half, want)
				break
			}
		}
	}
}

func TestIndependentCorners(t *testing.T) {
	for _, full := range []bool{false, true} {
		m := liquid.Material{Style: liquid.Regular, SoftwareLens: full, Tint: sty.RGB(255, 255, 255)}
		corners := []image.Point{{11, 11}, {88, 11}, {88, 88}, {11, 88}}
		for rounded := range corners {
			var radii [4]float32
			radii[rounded] = 28
			img := renderMaterial(m, radii, ui.Preferences{}, sty.RGB(0, 0, 0), ui.LightTheme())
			for i, pt := range corners {
				value := img.RGBAAt(pt.X, pt.Y).R
				if i == rounded && value != 0 || i != rounded && value < 150 {
					t.Errorf("full lens %t, rounded corner %d: corner %d gray level %d", full, rounded, i, value)
				}
			}
		}
	}
}

func TestLensLargeSingleCorner(t *testing.T) {
	// A 70 DIP corner fits an 80 DIP square when its neighbours are square.
	// Its arc reaches past the midline; clamping it to 40 would fill (44,14).
	m := liquid.Material{Style: liquid.Regular, SoftwareLens: true, Tint: sty.RGB(255, 255, 255)}
	img := renderMaterial(m, [4]float32{70, 0, 0, 0}, ui.Preferences{}, sty.RGB(0, 0, 0), ui.LightTheme())
	if outside, inside := img.RGBAAt(44, 14).R, img.RGBAAt(44, 24).R; outside != 0 || inside < 150 {
		t.Errorf("large arc: outside gray level %d, inside %d", outside, inside)
	}
}

func TestLensCornerCoverage(t *testing.T) {
	m := liquid.Material{Style: liquid.Regular, SoftwareLens: true, Tint: sty.RGB(255, 255, 255)}
	img := renderMaterial(m, [4]float32{20, 20, 20, 20}, ui.Preferences{}, sty.RGB(0, 0, 0), ui.LightTheme())
	// The sample at (15.5,16.5) lies on the arc centered at (30,30), which is
	// in the circular middle of the Apple squircle (phi <= pa).
	coverage := 0.5 + 20 - math.Hypot(14.5, 13.5)
	want := coverage * float64(img.RGBAAt(50, 50).R)
	if got := img.RGBAAt(15, 16).R; math.Abs(float64(got)-want) > 2 {
		t.Errorf("edge gray level %d, want %.1f from a single coverage mask", got, want)
	}
}

func TestLensContinuousCornerTransition(t *testing.T) {
	// With box [10,90)x[10,90) and r=20, the circular arc ends at x=30 (20 DIPs
	// from the top-left corner), whereas the Apple continuous corner (SQUIRCLE =
	// 0.8125) eases into the top edge all the way to x = 10 + 1.8125*20 = 46.25.
	// Just inside the top edge along that transition (x=28, y=10), the squircle
	// curves further inward than a circular arc.
	radii := [4]float32{20, 20, 20, 20}
	squircleImg := renderMaterial(
		liquid.Material{Style: liquid.Regular, SoftwareLens: true, Tint: sty.RGB(255, 255, 255)},
		radii, ui.Preferences{}, sty.RGB(0, 0, 0), ui.LightTheme(),
	)
	circularImg := renderMaterial(
		liquid.Material{Style: liquid.Regular, SoftwareLens: true, Circular: true, Tint: sty.RGB(255, 255, 255)},
		radii, ui.Preferences{}, sty.RGB(0, 0, 0), ui.LightTheme(),
	)
	if sq, circ := squircleImg.RGBAAt(28, 10).R, circularImg.RGBAAt(28, 10).R; sq >= circ {
		t.Errorf("squircle shoulder at (28,10): squircle=%d, circular=%d; want squircle to ease inward earlier", sq, circ)
	}
}

func TestConcentricRadiiExport(t *testing.T) {
	got := liquid.ConcentricRadii(
		ui.Rect{X: 4, Y: 4, W: 192, H: 40},
		200, 200,
		[4]float32{28, 28, 28, 28},
		[4]float32{8, 8, 8, 8},
	)
	want := [4]float32{24, 24, 8, 8}
	if got != want {
		t.Errorf("liquid.ConcentricRadii = %v; want %v", got, want)
	}
}

func TestHighContrastOutline(t *testing.T) {
	for _, full := range []bool{false, true} {
		m := liquid.Material{Style: liquid.Regular, SoftwareLens: full}
		th := ui.LightTheme()
		th.Text = sty.RGB(0, 0, 0)
		bg := sty.RGB(230, 230, 230)
		radii := [4]float32{0, 28, 4, 12}
		normal := renderMaterial(m, radii, ui.Preferences{}, bg, th)
		contrast := renderMaterial(m, radii, ui.Preferences{HighContrast: true}, bg, th)
		if contrast.RGBAAt(50, 11).R >= normal.RGBAAt(50, 11).R/2 {
			t.Errorf("full lens %t: high contrast did not darken the outline", full)
		}
		if contrast.RGBAAt(50, 50) != normal.RGBAAt(50, 50) || contrast.RGBAAt(88, 11) != normal.RGBAAt(88, 11) {
			t.Errorf("full lens %t: outline changed the center or leaked through the top-right corner", full)
		}
	}
}

func TestReduceTransparencyCompositesThemeSurface(t *testing.T) {
	th := ui.LightTheme()
	th.Surface, th.Background = sty.RGB(255, 255, 255).Alpha(0.25), sty.RGB(0, 0, 0)
	for _, bg := range []sty.Color{sty.Transparent, sty.RGB(255, 255, 255)} {
		got := renderMaterial(liquid.Material{Style: liquid.Regular}, [4]float32{}, ui.Preferences{ReduceTransparency: true}, bg, th).RGBAAt(50, 50)
		if got != (color.RGBA{64, 64, 64, 255}) {
			t.Errorf("over %v: got %v, want opaque gray 64", bg, got)
		}
	}
}

func TestSoftwareRegularUsesBackdropBlur(t *testing.T) {
	render := func(m ui.Material) *image.RGBA {
		return ui.NewTester(func() {

			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				stripes(p, r)
				m.PaintMaterial(p, r, [4]float32{})
			})
		}, 80, 60).Image()
	}
	got := render(liquid.Material{Style: liquid.Regular})
	want := render(glass.Blur{Radius: 7.33})
	for x := 16; x < 64; x++ {
		if got.RGBAAt(x, 30) != want.RGBAAt(x, 30) {
			t.Fatalf("software pane at x=%d: got %v, want fast blur %v", x, got.RGBAAt(x, 30), want.RGBAAt(x, 30))
		}
	}
}

// Each frame changes the backdrop so the software renderer must redraw the
// full 400x200 device-pixel pane. Run with -benchtime=20x for fixed samples.
func BenchmarkSoftwareRegularFrame(b *testing.B) {
	var red uint8
	m := liquid.Material{Style: liquid.Regular, Specular: true}
	tt := ui.NewTester(func() {

		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, sty.RGB(red, 0, 0), 0)
			m.PaintMaterial(p, r, [4]float32{12, 12, 12, 12})
		})
	}, 200, 100)
	tt.SetScale(2)
	draw := func() {
		red += 7
		tt.Frame()
	}
	for range 5 {
		draw()
	}
	durations := make([]time.Duration, b.N)
	b.ResetTimer()
	for i := range b.N {
		start := time.Now()
		draw()
		durations[i] = time.Since(start)
	}
	b.StopTimer()
	if got := tt.Image().RGBAAt(200, 100).R; got != red {
		b.Fatalf("last frame shows red %d, want updated backdrop %d", got, red)
	}
	slices.Sort(durations)
	b.ReportMetric(float64(durations[b.N/2])/float64(time.Millisecond), "ms/p50")
	b.ReportMetric(float64(durations[b.N-1-b.N/20])/float64(time.Millisecond), "ms/p95")
}

// TestDispersionSplitsChannelsInBezelOnly verifies that default (0) and
// positive Dispersion separate R and B channels inside the curved bezel while
// leaving the flat interior achromatic and identical to Dispersion<0 (disabled).
func TestDispersionSplitsChannelsInBezelOnly(t *testing.T) {
	render := func(disp float32) *image.RGBA {
		m := liquid.Material{
			Style:        liquid.Clear,
			SoftwareLens: true,
			Refraction:   40,
			Bezel:        20,
			Dispersion:   disp,
		}
		tt := ui.NewTester(func() {

			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				stripes(p, r)
				m.PaintMaterial(p, ui.Rect{X: 40, Y: 40, W: 160, H: 100}, [4]float32{20, 20, 20, 20})
			})
		}, 240, 180)
		tt.SetScale(1)
		return tt.Image()
	}

	disabled := render(-1)
	defaultDisp := render(0)
	dispersed := render(0.6)

	// Center [90..150, 75..105] is well inside the 20 DIP bezel: must remain untouched.
	for y := 75; y < 105; y++ {
		for x := 90; x < 150; x++ {
			a, b, c := disabled.RGBAAt(x, y), defaultDisp.RGBAAt(x, y), dispersed.RGBAAt(x, y)
			if a != b || a != c {
				t.Fatalf("center changed with Dispersion at (%d,%d): disabled=%v default=%v disp=%v", x, y, a, b, c)
			}
		}
	}

	countChromatic := func(img *image.RGBA) int {
		n := 0
		for y := 50; y < 130; y++ {
			for x := 41; x < 58; x++ {
				c := img.RGBAAt(x, y)
				diff := int(c.R) - int(c.B)
				if diff < 0 {
					diff = -diff
				}
				if diff > 20 {
					n++
				}
			}
		}
		return n
	}

	if n := countChromatic(disabled); n != 0 {
		t.Fatalf("Dispersion=-1 should disable chromatic separation, got %d chromatic bezel pixels", n)
	}
	if n := countChromatic(defaultDisp); n == 0 {
		t.Fatal("default Dispersion=0 produced no chromatic R/B separation in the bezel")
	}
	if n := countChromatic(dispersed); n == 0 {
		t.Fatal("Dispersion=0.6 produced no chromatic R/B separation in the bezel")
	}
}

// TestFresnelDiagonalSpecularAndTint verifies that Fresnel produces smooth
// angle-dependent bevel reflectivity and respects SpecularTint.
func TestFresnelDiagonalSpecularAndTint(t *testing.T) {
	render := func(angle float32, tint sty.Color) *image.RGBA {
		m := liquid.Material{
			Style:        liquid.Clear,
			SoftwareLens: true,
			Specular:     true,
			Refraction:   16,
			Bezel:        16,
			Fresnel:      0.85,
			LightAngle:   angle,
			SpecularTint: tint,
		}
		tt := ui.NewTester(func() {

			ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, sty.RGB(24, 28, 36), 0)
					m.PaintMaterial(p, ui.Rect{X: 20, Y: 20, W: 120, H: 80}, [4]float32{18, 18, 18, 18})
				})
			})
		}, 160, 120)
		tt.SetScale(1)
		return tt.Image()
	}
	lum := func(img *image.RGBA, x, y int) int {
		c := img.RGBAAt(x, y)
		return int(c.R) + int(c.G) + int(c.B)
	}

	tl := render(-135, sty.Transparent)
	tr := render(-45, sty.Transparent)
	// Top-left corner area (28,28) vs top-right corner area (131,28).
	if lum(tl, 28, 28) <= lum(tr, 28, 28) {
		t.Errorf("LightAngle=-135 should light top-left brighter than -45: got %d vs %d",
			lum(tl, 28, 28), lum(tr, 28, 28))
	}
	if lum(tr, 131, 28) <= lum(tl, 131, 28) {
		t.Errorf("LightAngle=-45 should light top-right brighter than -135: got %d vs %d",
			lum(tr, 131, 28), lum(tl, 131, 28))
	}

	cyan := render(-135, sty.RGB(80, 220, 255))
	c := cyan.RGBAAt(25, 25)
	if c.B <= c.R {
		t.Errorf("SpecularTint cyan should have B > R on lit corner, got %v", c)
	}
}

// TestAdaptiveRimContrastOnBrightBackdrop checks that AdaptiveRim adds a
// subtle contact edge on pure white backgrounds so the rim stays legible.
func TestAdaptiveRimContrastOnBrightBackdrop(t *testing.T) {
	render := func(adaptive bool) *image.RGBA {
		m := liquid.Material{
			Style:        liquid.Clear,
			SoftwareLens: true,
			Specular:     true,
			Refraction:   12,
			Bezel:        12,
			Fresnel:      0.6,
			AdaptiveRim:  adaptive,
		}
		tt := ui.NewTester(func() {

			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, sty.RGB(255, 255, 255), 0)
				m.PaintMaterial(p, ui.Rect{X: 20, Y: 20, W: 100, H: 60}, [4]float32{14, 14, 14, 14})
			})
		}, 140, 100)
		tt.SetScale(1)
		return tt.Image()
	}

	plain := render(false)
	adaptive := render(true)
	// Top rim pixel at (70, 20): over pure white, AdaptiveRim adds contact
	// darkening so it reads darker than pure white-on-white.
	pRim := plain.RGBAAt(70, 20)
	aRim := adaptive.RGBAAt(70, 20)
	if aRim.R >= pRim.R {
		t.Errorf("AdaptiveRim on white backdrop should darken rim for contrast: adaptive=%v plain=%v", aRim, pRim)
	}
}

func TestEnhancedDefaultsAndOverrides(t *testing.T) {
	base := liquid.Material{Style: liquid.Regular, Specular: true}.Enhanced()
	if base.Dispersion <= 0 || !base.AdaptiveRim {
		t.Errorf("Enhanced() did not populate P0 optics: %+v", base)
	}
	custom := liquid.Material{Style: liquid.Regular, Specular: true, Dispersion: 0.7, Fresnel: 0.9}.Enhanced()
	if custom.Dispersion != 0.7 || custom.Fresnel != 0.9 || !custom.AdaptiveRim {
		t.Errorf("Enhanced() overwrote explicit values: %+v", custom)
	}
}

func TestBezelProfilesDifferInBezelOnly(t *testing.T) {
	if liquid.BezelCircle.String() != "Circle" || liquid.BezelSoft.String() != "Soft" || liquid.BezelConcave.String() != "Concave" {
		t.Errorf("unexpected BezelProfile names: %q, %q, %q",
			liquid.BezelCircle, liquid.BezelSoft, liquid.BezelConcave)
	}

	render := func(profile liquid.BezelProfile) *image.RGBA {
		m := liquid.Material{
			Style:        liquid.Clear,
			SoftwareLens: true,
			Refraction:   42,
			Bezel:        20,
			BezelProfile: profile,
		}
		tt := ui.NewTester(func() {

			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				stripes(p, r)
				m.PaintMaterial(p, ui.Rect{X: 40, Y: 40, W: 160, H: 100}, [4]float32{20, 20, 20, 20})
			})
		}, 240, 180)
		tt.SetScale(1)
		return tt.Image()
	}

	circle := render(liquid.BezelCircle)
	soft := render(liquid.BezelSoft)
	concave := render(liquid.BezelConcave)

	// Center [90..150, 75..105] must remain identical across all bezel profiles.
	for y := 75; y < 105; y++ {
		for x := 90; x < 150; x++ {
			a, b, c := circle.RGBAAt(x, y), soft.RGBAAt(x, y), concave.RGBAAt(x, y)
			if a != b || a != c {
				t.Fatalf("center differed across bezel profiles at (%d,%d): circle=%v soft=%v concave=%v", x, y, a, b, c)
			}
		}
	}

	diffCount := func(a, b *image.RGBA) int {
		n := 0
		for y := 50; y < 130; y++ {
			for x := 41; x < 59; x++ {
				if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
					n++
				}
			}
		}
		return n
	}
	if diffCount(circle, soft) == 0 {
		t.Error("BezelSoft produced identical bezel pixels to BezelCircle")
	}
	if diffCount(circle, concave) == 0 {
		t.Error("BezelConcave produced identical bezel pixels to BezelCircle")
	}
}

func TestNestedGlassElevation(t *testing.T) {
	if !((liquid.Material{Style: liquid.Clear}).AsNested().Nested) {
		t.Fatal("AsNested() did not set Nested=true")
	}
	render := func(full, nested bool) color.RGBA {
		m := liquid.Material{
			Style:        liquid.Regular,
			SoftwareLens: full,
			Specular:     true,
			Refraction:   24,
			Bezel:        14,
			Nested:       nested,
		}
		tt := ui.NewTester(func() {

			ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, sty.RGB(28, 34, 46), 0)
					m.PaintMaterial(p, ui.Rect{X: 20, Y: 20, W: 100, H: 60}, [4]float32{14, 14, 14, 14})
				})
			})
		}, 140, 100)
		tt.SetScale(1)
		return tt.Image().RGBAAt(70, 50)
	}
	for _, full := range []bool{false, true} {
		plain := render(full, false)
		nested := render(full, true)
		if int(nested.R)+int(nested.G)+int(nested.B) <= int(plain.R)+int(plain.G)+int(plain.B) {
			t.Errorf("full=%v: Nested glass should lift center brightness over plain glass: nested=%v plain=%v",
				full, nested, plain)
		}
	}
}

// TestSubpixelEdgeContinuity verifies that at fractional layout bounds, the
// specular rim does not jump discontinuously in brightness where a straight
// edge transitions into a continuous squircle corner.
func TestSubpixelEdgeContinuity(t *testing.T) {
	m := liquid.Material{
		Style:        liquid.Regular,
		SoftwareLens: true,
		Specular:     true,
		Refraction:   30,
		Bezel:        16,
	}
	tt := ui.NewTester(func() {

		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, sty.RGB(20, 24, 32), 0)
				m.PaintMaterial(p, ui.Rect{X: 20, Y: 20.3, W: 140, H: 60.4}, [4]float32{16, 16, 16, 16})
			})
		})
	}, 180, 100)
	tt.SetScale(2)
	img := tt.Image()
	// Scan along the bottom rim row (y = int(80.7*2) = 161) from the corner
	// transition (x = 80) into the straight middle (x = 180): adjacent pixels
	// must transition smoothly without a sudden >20 jump.
	const y = 161
	prev := int(img.RGBAAt(80, y).R)
	for x := 81; x <= 180; x++ {
		cur := int(img.RGBAAt(x, y).R)
		diff := cur - prev
		if diff < 0 {
			diff = -diff
		}
		if diff > 20 {
			t.Fatalf("abrupt brightness jump along subpixel bottom rim at x=%d: %d -> %d", x, prev, cur)
		}
		prev = cur
	}
}

func TestLiftedLensEnablesOpticalGlassDefaults(t *testing.T) {
	lm := liquid.LiftedLens(nil, 1)
	if lm.Style != liquid.Clear {
		t.Fatalf("Style = %v; want Clear", lm.Style)
	}
	if !lm.Specular || !lm.AdaptiveRim {
		t.Fatalf("expected Specular and AdaptiveRim enabled, got Specular=%v AdaptiveRim=%v", lm.Specular, lm.AdaptiveRim)
	}
	if lm.Fresnel <= 0 || lm.Dispersion <= 0 {
		t.Fatalf("expected positive Fresnel and Dispersion on lifted lens, got Fresnel=%v Dispersion=%v", lm.Fresnel, lm.Dispersion)
	}
	if lm.Magnify <= 1 {
		t.Fatalf("expected Magnify > 1, got %v", lm.Magnify)
	}
}

func TestLensResolvesThemeColorsBeforeShading(t *testing.T) {
	for _, th := range []*ui.Theme{ui.LightTheme(), ui.DarkTheme()} {
		m := liquid.Material{SoftwareLens: true, Specular: true, Style: liquid.Clear,
			Tint: sty.LightDark(sty.RGB(210, 20, 10), sty.RGB(10, 20, 210)), SpecularTint: sty.Palette.Text}
		render := func(m liquid.Material) []byte {
			return renderMaterial(m, [4]float32{12, 12, 12, 12}, ui.Preferences{}, sty.RGB(128, 128, 128), th).Pix
		}
		got := render(m)
		m.Tint = th.Resolve(m.Tint)
		m.SpecularTint = th.Resolve(m.SpecularTint)
		if !slices.Equal(got, render(m)) {
			t.Errorf("shader did not resolve scoped colors, dark=%t", th.Dark)
		}
	}
}
