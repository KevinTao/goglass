package liquid_test

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// stripes paints vertical black and white bands, so a displacement moves a
// sample from one band into the other and a blur softens the edge between them.
func stripes(p *ui.Painter, r ui.Rect) {
	for i, x := 0, r.X; x < r.X+r.W; i, x = i+1, x+8 {
		c := ui.RGB(245, 245, 245)
		if i%2 == 1 {
			c = ui.RGB(12, 12, 12)
		}
		p.Fill(ui.Rect{X: x, Y: r.Y, W: 8, H: r.H}, c, 0)
	}
}

// pane renders a pane of glass over stripes, with refraction set as given.
func pane(t *testing.T, refraction float32) *image.RGBA {
	t.Helper()
	m := liquid.Material{Style: liquid.Clear, SoftwareLens: true, Refraction: refraction, Bezel: 20}
	view := func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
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

// TestReduceTransparencyIsOpaque checks that the fallback is the same opaque
// pane over black and over white. goglass's Card is translucent, so filling it
// as it is would let each background through differently.
func TestReduceTransparencyIsOpaque(t *testing.T) {
	render := func(bg ui.Color) *image.RGBA {
		m := liquid.Material{Style: liquid.Regular}
		view := func(c *ui.Context) {
			ui.Themed(c, theme.Light().UI()).Fill().Children(func() {
				ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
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
	black, white := render(ui.RGB(0, 0, 0)), render(ui.RGB(255, 255, 255))
	if a, b := black.RGBAAt(80, 60), white.RGBAAt(80, 60); a != b {
		t.Errorf("Reduce Transparency differs over black and white: %v then %v", a, b)
	}
	if _, _, _, a := white.RGBAAt(80, 60).RGBA(); a != 0xffff {
		t.Errorf("Reduce Transparency pane is not opaque: alpha %v", a)
	}
}

// renderMaterial puts the test surface over a real hole in the frame so the
// resulting alpha is observable. The pane occupies [10,90) in both axes.
func renderMaterial(m liquid.Material, radii [4]float32, prefs ui.Preferences, bg ui.Color, th *ui.Theme) *image.RGBA {
	view := func(c *ui.Context) {
		ui.Themed(c, th).Fill().Children(func() {
			ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
				p.Hole(r, [4]float32{})
				p.Fill(r, bg, 0)
			}).Children(func() {
				ui.Box(c).Absolute().Left(10).Top(10).Size(80, 80).Radius(radii[:]...).Material(m)
			})
		})
	}
	return ui.NewTesterWith(view, 100, 100, ui.TesterOptions{Preferences: prefs}).Image()
}

func TestBackdropAlpha(t *testing.T) {
	bg := ui.RGB(204, 102, 51)
	for _, full := range []bool{false, true} {
		m := liquid.Material{Style: liquid.Regular, SoftwareLens: full}
		pixel := func(bg ui.Color) color.RGBA {
			return renderMaterial(m, [4]float32{}, ui.Preferences{}, bg, ui.LightTheme()).RGBAAt(50, 50)
		}
		if got := pixel(ui.Transparent); got != (color.RGBA{}) {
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
		m := liquid.Material{Style: liquid.Regular, SoftwareLens: full, Tint: ui.RGB(255, 255, 255)}
		corners := []image.Point{{11, 11}, {88, 11}, {88, 88}, {11, 88}}
		for rounded := range corners {
			var radii [4]float32
			radii[rounded] = 28
			img := renderMaterial(m, radii, ui.Preferences{}, ui.RGB(0, 0, 0), ui.LightTheme())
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
	m := liquid.Material{Style: liquid.Regular, SoftwareLens: true, Tint: ui.RGB(255, 255, 255)}
	img := renderMaterial(m, [4]float32{70, 0, 0, 0}, ui.Preferences{}, ui.RGB(0, 0, 0), ui.LightTheme())
	if outside, inside := img.RGBAAt(44, 14).R, img.RGBAAt(44, 24).R; outside != 0 || inside < 150 {
		t.Errorf("large arc: outside gray level %d, inside %d", outside, inside)
	}
}

func TestLensCornerCoverage(t *testing.T) {
	m := liquid.Material{Style: liquid.Regular, SoftwareLens: true, Tint: ui.RGB(255, 255, 255)}
	img := renderMaterial(m, [4]float32{20, 20, 20, 20}, ui.Preferences{}, ui.RGB(0, 0, 0), ui.LightTheme())
	// The sample at (15.5,16.5) lies on the arc centered at (30,30).
	coverage := 0.5 + 20 - math.Hypot(14.5, 13.5)
	want := coverage * float64(img.RGBAAt(50, 50).R)
	if got := img.RGBAAt(15, 16).R; math.Abs(float64(got)-want) > 2 {
		t.Errorf("edge gray level %d, want %.1f from a single coverage mask", got, want)
	}
}

func TestHighContrastOutline(t *testing.T) {
	for _, full := range []bool{false, true} {
		m := liquid.Material{Style: liquid.Regular, SoftwareLens: full}
		th := ui.LightTheme()
		th.Text = ui.RGB(0, 0, 0)
		bg := ui.RGB(230, 230, 230)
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
	th.Surface, th.Background = ui.RGB(255, 255, 255).Alpha(0.25), ui.RGB(0, 0, 0)
	for _, bg := range []ui.Color{ui.Transparent, ui.RGB(255, 255, 255)} {
		got := renderMaterial(liquid.Material{Style: liquid.Regular}, [4]float32{}, ui.Preferences{ReduceTransparency: true}, bg, th).RGBAAt(50, 50)
		if got != (color.RGBA{64, 64, 64, 255}) {
			t.Errorf("over %v: got %v, want opaque gray 64", bg, got)
		}
	}
}

func TestSoftwareRegularUsesBackdropBlur(t *testing.T) {
	render := func(m ui.Material) *image.RGBA {
		return ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, ui.RGB(red, 0, 0), 0)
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
