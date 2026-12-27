package liquid_test

import (
	"math"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
)

// Encode horizontal position in the background, so a sampled channel
// measures the ray's intersection with the backdrop in device pixels.
func TestAsphericRayIntersection(t *testing.T) {
	const size, scale, bezel = 32, 4, 6
	for _, full := range []bool{false, true} {
		for _, gap := range []float64{0, 3, 6} {
			for _, radius := range []float32{0, 6} {
				m := liquid.Material{
					Style: liquid.Clear, BezelProfile: liquid.BezelAspheric, Bezel: bezel,
					OpticalGap: float32(gap), Dispersion: -1, SoftwareLens: full,
				}
				tt := ui.NewTester(func() {
					ui.Box().Style(sty.Width(size), sty.Height(size)).Draw(func(p *ui.Painter, r ui.Rect) {
						for i := range size * scale {
							v := uint8(128 + i)
							p.Fill(ui.Rect{X: float32(i) / scale, W: 1.0 / scale, H: size}, sty.RGB(v, v, v), 0)
						}
						m.PaintMaterial(p, r, [4]float32{radius, radius, radius, radius})
					})
				}, size, size)
				tt.SetScale(scale)
				img := tt.Image()
				// Independently solve both interfaces using angles. Include
				// the flat centre, where the gap must have no effect.
				for _, x := range []int{1, 6, 13, 23, 32, 64} {
					depth := (float64(x) + .5) / scale
					u := math.Max(0, 1-depth/bezel)
					h := .55*size + (2.0/3)*bezel*(1-u*u*u)
					theta := math.Atan(2 * u * u)
					glass := theta - math.Asin(math.Sin(theta)/1.5)
					air := math.Asin(1.5 * math.Sin(glass))
					shift := h*math.Tan(glass) + gap*math.Tan(air)
					want := 128 + float64(x) + shift*scale
					if full {
						// Clear light-mode tone curve.
						want = .94*(want+255*.18*math.Pow(1-want/255, 3)) + .06*(.78*want+.26*255)
					}
					got := img.RGBAAt(x, size*scale/2).G
					if math.Abs(float64(got)-want) > 1.5 {
						t.Errorf("full=%v gap=%v radius=%v x=%d: sampled %d, want %.2f", full, gap, radius, x, got, want)
					}
				}
				tt.Close()
			}
		}
	}
}
