package toggle

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Two fine marks on the page just outside the track must move through
// the raised lens. An opaque thumb or a lens confined to the track fails.
func TestLiftRefractsBeyondTrack(t *testing.T) {
	const scale, pad, gap = 4, 18, 1.5
	for _, size := range Sizes {
		m := metricsFor(size)
		for _, full := range []bool{false, true} {
			on := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				view := ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(pad), sty.Background(sty.RGB(230, 230, 230)))
				view.Draw(func(p *ui.Painter, r ui.Rect) {
					for _, y := range []float32{pad - gap, pad + m.height + gap - 1.0/scale} {
						p.Fill(ui.Rect{Y: y, W: r.W, H: 1.0 / scale}, sty.RGB(10, 10, 10), 0)
					}
				})
				view.Children(func() {
					New(on, size, Label("Power"), Highlight(Flat), Tint(sty.RGB(0, 125, 255)),
						LiquidWith(func(theme.Theme, bool) (ui.Material, ui.Material) {
							return nil, liquid.Material{SoftwareLens: full}
						}))
				})
			}, m.width+2*pad, m.height+2*pad)
			tt.SetScale(scale)
			tt.Advance(time.Second)
			node, ok := tt.AccessByRole(ui.RoleSwitch, "Power")
			if !ok {
				t.Fatal("missing switch")
			}
			x := pad + m.width - m.inset - m.knobW/2
			start := ui.Point{X: x, Y: node.Bounds.Center().Y}
			check := func(phase string, x float32, raised bool) {
				t.Helper()
				img := tt.Image()
				above := img.RGBAAt(int(x*scale), int((pad-gap)*scale)).R
				below := img.RGBAAt(int(x*scale), int((pad+m.height+gap)*scale)-1).R
				if raised && min(above, below) < 55 || !raised && max(above, below) > 30 {
					t.Errorf("%s %s full=%t: marker brightness above=%d below=%d, raised=%t", size, phase, full, above, below, raised)
				}
			}
			check("rest", x, false)
			tt.Press(start, 0)
			tt.Advance(450 * time.Millisecond)
			check("held", x, true)
			track := tt.Image().RGBAAt(int(x*scale), int(start.Y*scale))
			if int(track.B)-int(track.R) < 80 {
				t.Errorf("%s full=%t: raised thumb obscures active track: %v", size, full, track)
			}
			end := ui.Point{X: pad + m.inset + m.knobW/2, Y: start.Y}
			tt.MoveTo(end)
			tt.Advance(350 * time.Millisecond)
			check("drag", end.X, true)
			check("vacated end", x, false)
			tt.CancelPress()
			tt.MoveTo(ui.Point{})
			tt.Advance(time.Second)
			check("cancel", x, false)
			if !on.Peek() {
				t.Fatal("cancel changed value")
			}
			tt.Close()
		}
	}
}
