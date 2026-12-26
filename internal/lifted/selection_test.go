package lifted_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/theme"
)

// Sample the straight top of each capsule, clear of text and rounded ends.
// A rim, a highlight or a second material would interrupt the uniform fill.
func TestStripSelectionAtRest(t *testing.T) {
	for _, kind := range []string{"tabs", "segmented"} {
		t.Run(kind, func(t *testing.T) {
			skin := ui.NewSignal(theme.SkinDefault)
			selected := ui.NewSignal(0)
			role := ui.RoleTab
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24), sty.Background(sty.RGB(140, 140, 140))).Children(func() {
					if kind == "tabs" {
						tabs.New(selected, tabs.Labels("One", "Two"), tabs.Equal(true), tabs.Skin(skin)).Style(sty.Width(246))
					} else {
						role = ui.RoleRadio
						segmented.New(selected, []segmented.Item{{Label: "One", Tint: sty.RGB(0, 200, 0)}, {Label: "Two"}},
							segmented.Equal(true), segmented.Skin(skin)).Style(sty.Width(246))
					}
				})
			}, 300, 96)
			defer tt.Close()
			tt.SetScale(2)
			bounds := func(name string) ui.Rect {
				item, ok := tt.AccessByRole(role, name)
				if !ok {
					t.Fatal("missing", name)
				}
				return item.Bounds
			}
			for _, dark := range []bool{false, true} {
				tt.SetDark(dark)
				for _, sk := range []theme.Skin{theme.SkinDefault, theme.SkinLiquid, theme.SkinLens} {
					skin.Set(sk)
					tt.Advance(time.Second)
					first, second := bounds("One"), bounds("Two")
					img := tt.Image()
					x, y := int(first.Center().X*2), int(first.Y*2)
					body := img.RGBAAt(x, y+6)
					tray := img.RGBAAt(int(second.Center().X*2), y+6)
					if dark && body.R >= tray.R || !dark && body.G <= tray.G {
						t.Fatalf("%s dark=%v: wrong contrast, fill %v tray %v", sk, dark, body, tray)
					}
					if kind == "segmented" && body.G <= body.R {
						t.Fatalf("%s dark=%v: missing green tint in %v", sk, dark, body)
					}
					for dy := 0; dy < 6; dy++ {
						if edge := img.RGBAAt(x, y+dy); edge != body {
							t.Fatalf("%s dark=%v: edge at %d = %v, body %v", sk, dark, dy, edge, body)
						}
					}
					tt.Press(first.Center(), 0)
					tt.Advance(350 * time.Millisecond)
					// Only the built-in Lens has an optical overlay on the
					// software renderer. Its upper edge extends past the tray.
					if dark {
						held := tt.Image().RGBAAt(x, y-10)
						bg := img.RGBAAt(x, y-10)
						if sk == theme.SkinLens && held.G <= bg.G || sk != theme.SkinLens && held.G >= bg.G {
							t.Fatalf("%s: expected a light lens or dark fallback above tray, got %v over %v", sk, held, bg)
						}
					}
					tt.CancelPress()
					tt.MoveTo(ui.Point{})
					tt.Advance(2 * time.Second)
					if after := tt.Image().RGBAAt(x, y+6); after != body || tt.FrameRequested() {
						t.Fatalf("%s dark=%v: rest %v after cancel %v, frame requested=%v", sk, dark, body, after, tt.FrameRequested())
					}
				}
			}
			// Switch preferences on the same mounted Lens. The opaque
			// selection must remain visible even at full press.
			for _, prefs := range []ui.Preferences{{HighContrast: true}, {ReduceTransparency: true}} {
				tt.SetPreferences(prefs)
				tt.Advance(time.Second)
				first := bounds("One")
				x, y := int(first.Center().X*2), int(first.Y*2)
				body := tt.Image().RGBAAt(x, y+6)
				tt.Press(first.Center(), 0)
				tt.Advance(350 * time.Millisecond)
				if got := tt.Image().RGBAAt(x, y-10); got != body {
					t.Errorf("opaque selection changed on press: got %v, want %v", got, body)
				}
				tt.CancelPress()
				tt.Advance(time.Second)
			}
		})
	}
}
