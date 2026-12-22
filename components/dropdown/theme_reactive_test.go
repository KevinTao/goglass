package dropdown_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/dropdown"
	"github.com/kevintao/goglass/theme"
)

func TestCustomMaterialPressGrowthFollowsTheme(t *testing.T) {
	local := ui.NewSignal(theme.Light().UI())
	var el ui.Element
	tt := ui.NewTester(func() {
		ui.Themed(local).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			el = dropdown.New(ui.NewSignal(0), []dropdown.Item{{Label: "Alpha"}},
				dropdown.LiquidWith(func(t theme.Theme) (ui.Material, ui.Material, ui.Material) {
					if t.Dark {
						return glass.Glass{Style: glass.Clear, Interactive: true}, nil, nil
					}
					return nil, nil, nil
				}),
			).Style(sty.Width(160))
		})
	}, 260, 120)
	defer tt.Close()
	tt.Advance(time.Second)

	// Switch from nil -> interactive glass material: follow should disable extra press growth.
	local.Set(theme.Dark().UI())
	tt.Advance(time.Second)
	rest := el.Bounds()
	tt.Press(ui.Point{X: rest.X + rest.W/2, Y: rest.Y + rest.H/2}, 0)
	tt.Advance(250 * time.Millisecond)
	if pressed := el.Bounds(); pressed.W > rest.W+0.1 {
		t.Fatalf("dropdown grew on press despite switching to interactive material: rest=%v pressed=%v", rest.W, pressed.W)
	}
}

// A themed trigger must use the same border as a fresh mount, in both
// directions. A strong field edge makes a stale transparent border visible.
func TestCustomTriggerBorderFollowsTheme(t *testing.T) {
	for _, dark := range []bool{false, true} {
		render := func(change bool) []byte {
			from, to := theme.Light(), theme.Dark()
			if !dark {
				from, to = to, from
			}
			to.FieldEdge = sty.RGB(245, 0, 0)
			to.Hairline = 2
			if !change {
				from = to
			}
			local := ui.NewSignal(from.UI())
			tt := ui.NewTester(func() {
				ui.Themed(local).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					dropdown.New(ui.NewSignal(0), []dropdown.Item{{Label: "Alpha"}}, dropdown.LiquidWith(func(t theme.Theme) (ui.Material, ui.Material, ui.Material) {
						if t.Dark {
							return glass.Glass{Style: glass.Clear}, nil, nil
						}
						return nil, nil, nil
					})).Style(sty.Width(160))
				})
			}, 220, 90)
			defer tt.Close()
			tt.Advance(time.Second)
			if change {
				local.Set(to.UI())
			}
			tt.Advance(time.Second)
			return tt.Image().Pix
		}
		if !bytes.Equal(render(false), render(true)) {
			t.Errorf("trigger border differs from a fresh mount with dark=%v", dark)
		}
	}
}
