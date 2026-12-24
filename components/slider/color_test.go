package slider

import (
	"testing"

	sty "github.com/egoist/mygo/style"

	finish "github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// TestKnobTakesTheFillTint checks that the knob wears the fill's tint, at the
// solid pane's opacity, in every face the slider draws itself.
func TestKnobTakesTheFillTint(t *testing.T) {
	for _, appearance := range []struct {
		name string
		t    theme.Theme
	}{{"light", theme.Light()}, {"dark", theme.Dark()}} {
		t.Run(appearance.name, func(t *testing.T) {
			tk := appearance.t
			for _, tint := range []struct {
				name string
				c    sty.Color
			}{{"the progress azure", tk.Progress}, {"a product's", tk.Destructive}} {
				ink := knobInk(tk, tint.c)
				if ink.R != tint.c.R || ink.G != tint.c.G || ink.B != tint.c.B {
					t.Errorf("with %s, the knob's ink is %v; want the fill's %v", tint.name, ink, tint.c)
				}
				if want := uint8(tk.PrimarySolid*255 + 0.5); ink.A != want {
					t.Errorf("with %s, the knob's ink is %d%% opaque; want the solid pane's %d%%", tint.name, ink.A, want)
				}
				for _, face := range []struct {
					name string
					skin skin
				}{{"Liquid", skinLiquid}, {"Lens", skinLens}} {
					_, _, knob := materials(tk, config{skin: face.skin}, metricsFor(MD), tint.c)
					var got sty.Color
					switch m := knob.(type) {
					case finish.Liquid:
						got = m.Tint
					case liquid.Material:
						got = m.Tint
					default:
						t.Errorf("%s: the knob is a %T; want a tinted glass", face.name, knob)
						continue
					}
					if got.R != tint.c.R || got.G != tint.c.G || got.B != tint.c.B {
						t.Errorf("%s: with %s, the knob's glass is tinted %v; want the fill's %v",
							face.name, tint.name, got, tint.c)
					}
				}
			}
		})
	}
}
