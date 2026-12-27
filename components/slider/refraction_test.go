package slider

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Measure the filled rail in both the full lens and the software fallback.
// Dragging the thumb must move the bend with it, even on a mirrored track.
func TestTrackRefractsUnderThumb(t *testing.T) {
	const scale = 4
	for _, full := range []bool{false, true} {
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			for _, size := range []Size{SM, MD, LG} {
				v := ui.NewSignal(.5)
				tt := ui.NewTester(func() {
					ui.Column().Style(sty.Padding(20), sty.Background(sty.RGB(235, 235, 235))).Children(func() {
						New(v, 0, 1, size, Label("Volume"), Tint(sty.RGB(18, 125, 240)), Highlight(Flat),
							LiquidWith(func(theme.Theme) (ui.Material, ui.Material, ui.Material) {
								return nil, nil, liquid.Material{SoftwareLens: full}
							})).Style(sty.Width(200))
					})
				}, 240, 90)
				tt.SetScale(scale)
				tt.SetDirection(dir)
				tt.Advance(time.Second)
				node, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
				if !ok {
					t.Fatal("missing slider")
				}
				at := node.Bounds.Center()
				tt.Press(at, 0)
				m := metricsFor(size)
				w, h := knobSize(m.knobW, m.knobH, m.height, 1, 0)
				side := float32(-1)
				if dir == ui.RightToLeft {
					side = 1
				}
				check := func() {
					t.Helper()
					tt.Advance(450 * time.Millisecond)
					img := tt.Image()
					// Sample above and below the straight rail. The fill should
					// be confined to a narrow strip along the curved end.
					blue := func(dx, dy float32) bool {
						x := int((at.X + side*dx) * scale)
						y := int((at.Y + dy) * scale)
						c := img.RGBAAt(x, y)
						return int(c.B)-int(c.R) > 55
					}
					for _, sign := range []float32{-1, 1} {
						var arc int
						for i := 0; i < int(h*scale/2); i++ {
							depth := float32(i) / scale
							if blue(w/2-depth, sign*h*.21) {
								arc++
								if depth > h*.24 {
									t.Errorf("size=%v full=%v dir=%v at %v: arc extends %.2f into thumb", size, full, dir, at, depth)
									break
								}
							}
						}
						if width := float32(arc) / scale; width < h*.025 || width > h*.16 {
							t.Errorf("size=%v full=%v dir=%v at %v: arc width %.2f at sign %v", size, full, dir, at, width, sign)
						}
					}
					for _, x := range []float32{w * .7, w * .33, w * .15} {
						if !blue(x, 0) || blue(x, m.track*.62) || blue(x, -m.track*.62) {
							t.Errorf("size=%v full=%v dir=%v: rail distorted away from rim at %.2f", size, full, dir, x)
						}
					}
					if blue(-w*.15, 0) {
						t.Fatal("progress passed the value marker")
					}
				}
				check()
				at.X += 32
				tt.MoveTo(at)
				check()
				tt.Release(at)
				tt.Close()
			}
		}
	}
}
