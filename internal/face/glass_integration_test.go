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
