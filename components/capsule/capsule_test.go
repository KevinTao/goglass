package capsule_test

import (
	"image"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/capsule"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

func TestCapsule_RendersPercentagesCaptionsAndFaces(t *testing.T) {
	items := []struct {
		frac    float64
		caption string
		phase   float64
		opt     capsule.Option
	}{
		{0.89, "T", 0.3, capsule.Solid(true)},
		{0.67, "W", 1.7, capsule.Liquid(true)},
		{0.83, "T", 3.1, capsule.Lens(true)},
		{0.18, "Quota", 4.2, capsule.AutoTint(true)},
		{0.79, "F", 5.0, capsule.LiquidWith(func(theme.Theme) ui.Material {
			return liquid.Material{Style: liquid.Clear, Refraction: 16, Bezel: 10, Specular: true}
		})},
	}

	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(func() {
			c := ui.Current()

			if dark {
				c.SetTheme(theme.Dark().UI())
			} else {
				c.SetTheme(theme.Light().UI())
			}
			ui.Row().Style(sty.Padding(16), sty.Gap(12)).Children(func() {
				for _, item := range items {
					capsule.New(item.frac,
						capsule.Caption(item.caption),
						capsule.Phase(item.phase),
						capsule.Animated(false),
						item.opt,
					)
				}
			})
		}, 460, 180)

		for _, want := range []string{"89%", "67%", "83%", "18%", "79%", "W", "Quota", "F"} {
			if !tt.HasText(want) {
				t.Errorf("dark=%v missing text %q", dark, want)
			}
		}
	}
}

func TestSolidShellAndWaveHighlights(t *testing.T) {
	for _, th := range []theme.Theme{theme.Light(), theme.Dark()} {
		level := ui.NewSignal(0.0)
		tt := ui.NewTester(func() {
			ui.Current().SetTheme(th.UI())
			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(th.Background),
				sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
				capsule.New(level, capsule.Solid(true), capsule.Animated(false), capsule.ValueText(""))
			})
		}, 120, 140)
		for _, scale := range []int{1, 2, 3} {
			tt.SetScale(float32(scale))
			for _, v := range []float64{0, .5, 1} {
				level.Set(v)
				tt.Frame()
				img := tt.Image()
				// The centered MD shell spans y=23..117. Its contact edge is
				// one device pixel wide, followed by the shared Solid rim.
				red := func(y int) int { return int(img.RGBAAt(60*scale, y).R) }
				top, bottom := 23*scale+1, 117*scale-2
				if red(top) <= red(top+4*scale)+15 || red(bottom) <= red(bottom-4*scale)+15 {
					t.Errorf("dark=%v %dx level=%g: missing shell reflection at top or bottom", th.Dark, scale, v)
				}
				if v == .5 {
					// Sample a patch so subpixel coverage at a single point on
					// the curved crest doesn't mask its one-pixel highlight.
					peak := 0
					for y := 64 * scale; y < 76*scale; y++ {
						for x := 50 * scale; x < 70*scale; x++ {
							peak = max(peak, int(img.RGBAAt(x, y).R))
						}
					}
					if peak <= max(red(60*scale), red(80*scale)) {
						t.Errorf("dark=%v %dx: missing wave highlight", th.Dark, scale)
					}
				}
			}
		}
		tt.Close()
	}
}

func TestCapsule_WaveClipsTheFillForEveryFace(t *testing.T) {
	for _, f := range []struct {
		name string
		opt  capsule.Option
	}{
		{"Solid", capsule.Solid(true)},
		{"Liquid", capsule.Liquid(true)},
		{"Lens", capsule.Lens(true)},
		{"OpticalLens", capsule.LiquidWith(func(theme.Theme) ui.Material {
			return liquid.Material{Style: liquid.Clear, Specular: true, SoftwareLens: true}
		})},
	} {
		t.Run(f.name, func(t *testing.T) {
			render := func(v, phase float64) *image.RGBA {
				return ui.NewTester(func() {
					c := ui.Current()

					c.SetTheme(theme.Dark().UI())
					ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGBA(18, 44, 56, 1)), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
						capsule.New(v, f.opt, capsule.Animated(false), capsule.ValueText(""), capsule.Phase(phase))
					})
				}, 120, 140).Image()
			}
			empty := render(0, 0)
			wave := render(0.5, 0)
			shifted := render(0.5, math.Pi)
			if empty.RGBAAt(60, 44) != wave.RGBAAt(60, 44) {
				t.Error("fill reached above the wave")
			}
			if empty.RGBAAt(60, 92) == wave.RGBAAt(60, 92) {
				t.Error("fill is missing below the wave")
			}
			if empty.RGBAAt(34, 111) != wave.RGBAAt(34, 111) {
				t.Error("fill spilled outside the rounded capsule")
			}
			if wave.RGBAAt(60, 70) == shifted.RGBAAt(60, 70) {
				t.Error("wave phase did not move the fill boundary")
			}
		})
	}
}

func TestCapsule_WaveAnimatesOverTime(t *testing.T) {
	tt := ui.NewTester(func() {
		c := ui.Current()

		c.SetTheme(theme.Dark().UI())
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGBA(18, 44, 56, 1)), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
			capsule.New(0.55, capsule.Animated(true), capsule.ValueText(""))
		})
	}, 120, 140)

	before := cloneRGBA(tt.Image())
	tt.Advance(450 * time.Millisecond)
	after := tt.Image()

	if imagesEqual(before, after) {
		t.Fatal("animated wave should advance pixels over time")
	}
}

func TestCapsule_LevelSpringAnimates(t *testing.T) {
	val := ui.NewSignal(0.20)
	tt := ui.NewTester(func() {
		c := ui.Current()

		c.SetTheme(theme.Dark().UI())
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Gap(8)).Children(func() {
			capsule.New(val, capsule.Animated(true))
			ui.Button("Bump").OnClick(func() { val.Set(.85) })
		})
	}, 160, 180)

	if !tt.HasText("20%") {
		t.Fatal("expected initial 20% readout")
	}
	if err := tt.Click("Bump"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(140 * time.Millisecond)
	if tt.HasText("20%") {
		t.Fatal("expected animated readout to move off 20% during spring transition")
	}
	tt.Advance(900 * time.Millisecond)
	if !tt.HasText("85%") {
		t.Fatal("expected settled 85% readout after spring completes")
	}
}

func TestCapsule_AutoTintDiffersByThreshold(t *testing.T) {
	render := func(v float64) *image.RGBA {
		tt := ui.NewTester(func() {
			c := ui.Current()

			c.SetTheme(theme.Dark().UI())
			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGBA(18, 44, 56, 1)), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
				capsule.New(v, capsule.AutoTint(true), capsule.Animated(false), capsule.ValueText(""))
			})
		}, 120, 140)
		return cloneRGBA(tt.Image())
	}
	warn := render(0.18)
	crit := render(0.05)
	if warn.At(60, 114) == crit.At(60, 114) {
		t.Fatal("warning (18%) and critical (5%) AutoTint should render distinct liquid colors")
	}
}

func TestCapsule_ClampsHandlesNaNAndAccess(t *testing.T) {
	tt := ui.NewTester(func() {
		c := ui.Current()

		c.SetTheme(theme.Dark().UI())
		ui.Row().Style(sty.Gap(10)).Children(func() {
			capsule.New(-0.5, capsule.SM, capsule.Label("Empty"), capsule.Animated(false))

			capsule.New(1.5, capsule.LG, capsule.Label("Full"), capsule.Animated(false))

			capsule.New(math.NaN(),
				capsule.Dimensions(60, 100),
				capsule.Caption("N/A"),
				capsule.Label("Remaining quota"),
				capsule.Tooltip("Unavailable"),
				capsule.Animated(false),
			)
		})
	}, 320, 180)

	for _, want := range []string{"0%", "100%", "—", "N/A"} {
		if !tt.HasText(want) {
			t.Errorf("missing text %q", want)
		}
	}
	for _, want := range []struct {
		name string
		now  float64
	}{
		{"Empty", 0},
		{"Full", 1},
		{"Remaining quota", -1},
	} {
		info, ok := tt.AccessByRole(ui.RoleProgress, want.name)
		if !ok {
			t.Errorf("missing progress role for %q", want.name)
			continue
		}
		if info.Min != 0 || info.Max != 1 || info.Now != want.now {
			t.Errorf("%s range = %v..%v at %v; want 0..1 at %v",
				want.name, info.Min, info.Max, info.Now, want.now)
		}
	}
}

func TestCapsule_HoverPressAndDragDeform(t *testing.T) {
	tt := ui.NewTester(func() {
		c := ui.Current()

		c.SetTheme(theme.Dark().UI())
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGBA(18, 44, 56, 1)), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
			capsule.New(0.72, capsule.Label("Interactive"), capsule.Animated(false))
		})
	}, 180, 180)

	info, ok := tt.AccessByRole(ui.RoleProgress, "Interactive")
	if !ok {
		t.Fatal("missing progress role for Interactive")
	}
	cx := info.Bounds.X + info.Bounds.W/2
	cy := info.Bounds.Y + info.Bounds.H/2

	rest := cloneRGBA(tt.Image())

	// Hover lifts, scales slightly and lights the glass around the pointer.
	tt.MoveTo(ui.Point{X: cx, Y: cy})
	tt.Advance(200 * time.Millisecond)
	hovered := cloneRGBA(tt.Image())
	if imagesEqual(rest, hovered) {
		t.Fatal("hovering over capsule should animate visual state")
	}

	// Press grows the capsule and brightens the pointer glow.
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.Advance(140 * time.Millisecond)
	pressed := cloneRGBA(tt.Image())
	if imagesEqual(hovered, pressed) {
		t.Fatal("pressing capsule should grow and brighten glow")
	}

	// Dragging while held stretches/deforms the capsule and sloshes the liquid.
	tt.MoveTo(ui.Point{X: cx + 26, Y: cy + 10})
	tt.Advance(120 * time.Millisecond)
	dragged := cloneRGBA(tt.Image())
	if imagesEqual(pressed, dragged) {
		t.Fatal("dragging held capsule should deform and follow pointer")
	}

	// Releasing springs back to rest.
	tt.Release(ui.Point{X: cx + 26, Y: cy + 10})
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Advance(700 * time.Millisecond)
	settled := tt.Image()
	if imagesEqual(dragged, settled) {
		t.Fatal("releasing capsule should spring back from dragged deformation")
	}
}

func TestCapsule_Sizes(t *testing.T) {
	want := []string{"sm", "md", "lg"}
	if len(capsule.Sizes) != len(want) {
		t.Fatalf("len(Sizes) = %d; want %d", len(capsule.Sizes), len(want))
	}
	for i, s := range capsule.Sizes {
		if s.String() != want[i] {
			t.Errorf("Sizes[%d].String() = %q; want %q", i, s.String(), want[i])
		}
	}
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}

func imagesEqual(a, b *image.RGBA) bool {
	if a.Bounds() != b.Bounds() || len(a.Pix) != len(b.Pix) {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

func TestTooltipFollowsSignal(t *testing.T) {
	message := ui.NewSignal("One")
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(64, 50)).Children(func() {
			capsule.New(.5, capsule.Caption("Quota"), capsule.Tooltip(func() string { return "Remaining " + message.Get() }))
		})
	}, 320, 260)
	for _, s := range []string{"One", "Two"} {
		message.Set(s)
		tt.Frame()
		if err := tt.Hover("Quota"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if !tt.HasText("Remaining " + s) {
			t.Fatalf("tooltip for %q missing in %v", s, tt.Texts())
		}
		tt.MoveTo(ui.Point{})
		tt.Advance(time.Second)
	}
}
