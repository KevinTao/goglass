package face_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/checkbox"
	"github.com/kevintao/goglass/components/radio"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/lifted"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Changing a token unrelated to the control must not restart the native
// glass animation. Sample during the press, before both tweens settle.
func TestEquivalentGlassKeepsMotion(t *testing.T) {
	for _, name := range []string{"button", "checkbox", "radio"} {
		t.Run(name, func(t *testing.T) {
			render := func(change bool) []byte {
				local := ui.NewSignal(theme.Light().UI())
				var el ui.Element
				tt := ui.NewTester(func() {
					ui.Themed(local).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Start), sty.Padding(18)).Children(func() {
						// Exercise the opposite return type to each built-in Liquid face.
						switch name {
						case "button":
							el = button.New("Go", button.Primary, button.LiquidWith(func(theme.Theme, button.Variant, bool) ui.Material {
								return glass.Glass{Interactive: true, Tint: sty.RGB(220, 70, 30)}
							})).Element
						case "checkbox":
							el = checkbox.New(ui.NewSignal(true), checkbox.LiquidWith(func(theme.Theme, bool) ui.Material {
								return &glass.Glass{Interactive: true}
							})).Element
						case "radio":
							el = radio.New(ui.NewSignal(0), []radio.Item{{Label: "Alpha"}}, radio.LiquidWith(func(theme.Theme, bool) ui.Material {
								return &glass.Glass{Interactive: true}
							})).Element
						}
					})
				}, 200, 90)
				defer tt.Close()
				tt.SetScale(2)
				tt.Advance(time.Second)
				r := el.Bounds()
				pos := ui.Point{X: r.X + 10, Y: r.Y + r.H/2}
				if name == "button" {
					tt.MoveTo(pos)
					tt.Advance(time.Second)
				}
				tt.Press(pos, 0)
				tt.Advance(16 * time.Millisecond)
				next := theme.Light()
				if change {
					next.Radius = 55
				}
				local.Set(next.UI())
				tt.Frame()
				return tt.Image().Pix
			}
			if !bytes.Equal(render(false), render(true)) {
				t.Fatal("unchanged glass jumped during a press")
			}
		})
	}
}

// A contrasting stripe near the middle must not be mirrored at the lower
// lip of a large Liquid pane. The band itself should remain visible.
func TestLiquidPanelKeepsDistantColorsOutOfRim(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, sty.RGB(15, 15, 15), 0)
			p.Fill(ui.Rect{X: 0, Y: 40, W: r.W, H: 30}, sty.RGB(60, 90, 175), 0)
			face.Liquid{}.PaintMaterial(p, ui.Rect{X: 10, Y: 10, W: 160, H: 90}, [4]float32{20, 20, 20, 20})
		})
	}, 180, 110)
	defer tt.Close()
	tt.SetScale(2)
	tt.Frame()
	img := tt.Image()
	inside, rim := img.RGBAAt(180, 110), img.RGBAAt(180, 196)
	if int(inside.B)-int(inside.R) < 20 || int(rim.B)-int(rim.R) > 8 {
		t.Errorf("panel stripe=%v lower rim=%v", inside, rim)
	}
}

func TestLiquidLiftKeepsStyleAndTint(t *testing.T) {
	tint := sty.RGB(120, 180, 255)
	base := face.Liquid{Style: glass.Regular, Tint: tint}
	m := liquid.LiftedLens(base, .6)
	if !m.Nested || m.Style != liquid.Regular || m.Tint.R != tint.R || m.Tint.B != tint.B || m.Tint.A == 0 {
		t.Errorf("lift lost base properties: %+v", m)
	}
}

// Exercise both built-in base materials with the full lens shader, including
// the pass over foreground ink. Even the very last nonzero weight should look
// like rest, on both the label and the frosted background.
func TestGlassHandoffConvergesToRest(t *testing.T) {
	for name, base := range map[string]ui.Material{
		"Liquid": face.Liquid{Style: glass.Regular},
		"Lens":   liquid.Material{Style: liquid.Regular, Specular: true, Nested: true, SoftwareLens: true},
	} {
		t.Run(name, func(t *testing.T) {
			strength := ui.NewSignal(float32(0))
			tt := ui.NewTester(func() {
				box := ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill))
				ui.Effect(func() { strength.Get(); box.Repaint() })
				box.Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, sty.RGB(20, 20, 20), 0)
					p.Fill(ui.Rect{X: 8, Y: 0, W: 12, H: r.H}, sty.RGB(80, 140, 240), 0)
					b := ui.Rect{X: 4, Y: 4, W: 52, H: 24}
					radii := [4]float32{12, 12, 12, 12}
					v := strength.Peek()
					lifted.PaintBase(p, base, b, radii, v)
					p.Fill(ui.Rect{X: 28, Y: 8, W: 4, H: 16}, sty.RGB(255, 255, 255), 0)
					lm := liquid.LiftedLens(base, v)
					lm.SoftwareLens = true
					lm.PaintStrength(p, b, radii, v)
				})
			}, 60, 32)
			defer tt.Close()
			tt.Frame()
			rest := tt.Image()
			strength.Set(1)
			tt.Frame()
			if bytes.Equal(rest.Pix, tt.Image().Pix) {
				t.Fatal("held glass did not change")
			}
			strength.Set(.001)
			tt.Frame()
			near := tt.Image()
			sum := 0
			for i, c := range rest.Pix {
				sum += max(int(c), int(near.Pix[i])) - min(int(c), int(near.Pix[i]))
			}
			if sum > len(rest.Pix) {
				t.Fatalf("near-rest mean channel delta %.2f", float64(sum)/float64(len(rest.Pix)))
			}
			strength.Set(0)
			tt.Frame()
			if !bytes.Equal(rest.Pix, tt.Image().Pix) {
				t.Fatal("remaining lens after release")
			}
		})
	}
}

// A control retinted during a press must match a control that started with
// the target tint at both the same animation time and the end of the press.
func TestLiquidTintKeepsMotion(t *testing.T) {
	for _, name := range []string{"button", "dynamic-button", "checkbox", "radio"} {
		t.Run(name, func(t *testing.T) {
			from, to := theme.Light(), theme.Light()
			from.Primary, from.Progress = sty.RGB(220, 40, 20), sty.RGB(220, 40, 20)
			to.Primary, to.Progress = sty.RGB(20, 60, 230), sty.RGB(20, 60, 230)
			render := func(initial, target theme.Theme) ([]byte, []byte) {
				local := ui.NewSignal(initial.UI())
				var el ui.Element
				tt := ui.NewTester(func() {
					ui.Themed(local).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Start), sty.Padding(18)).Children(func() {
						switch name {
						case "button":
							el = button.New("Go", button.Primary, button.Liquid(true)).Element
						case "dynamic-button":
							el = button.New("Go", button.Primary, button.Liquid(ui.NewSignal(true))).Element
						case "checkbox":
							el = checkbox.New(ui.NewSignal(true), checkbox.Liquid(true)).Element
						case "radio":
							el = radio.New(ui.NewSignal(0), []radio.Item{{Label: "Alpha"}}, radio.Liquid(true)).Element
						}
					})
				}, 200, 90)
				defer tt.Close()
				tt.SetScale(2)
				tt.Advance(time.Second)
				r := el.Bounds()
				pos := ui.Point{X: r.X + 10, Y: r.Y + r.H/2}
				tt.MoveTo(pos)
				tt.Advance(time.Second)
				tt.Press(pos, 0)
				tt.Advance(16 * time.Millisecond)
				local.Set(target.UI())
				tt.Frame()
				mid := bytes.Clone(tt.Image().Pix)
				tt.Advance(time.Second)
				return mid, bytes.Clone(tt.Image().Pix)
			}
			wantMid, wantEnd := render(to, to)
			_, oldEnd := render(from, from)
			if bytes.Equal(wantMid, wantEnd) || bytes.Equal(wantEnd, oldEnd) {
				t.Fatal("control did not exercise both motion and tint")
			}
			mid, end := render(from, to)
			if !bytes.Equal(mid, wantMid) || !bytes.Equal(end, wantEnd) {
				t.Fatalf("retint changed animation or final color: mid matches %v, settled matches %v",
					bytes.Equal(mid, wantMid), bytes.Equal(end, wantEnd))
			}
		})
	}
}
