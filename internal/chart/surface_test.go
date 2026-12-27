package chart_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/components/barchart"
	"github.com/kevintao/goglass/components/gauge"
	"github.com/kevintao/goglass/theme"
)

// Compare opt-ins with the default at identical geometry, time and scale.
// A frameless bar is a standalone surface; a frameless dial owns one cover.
func TestChartGlassLayers(t *testing.T) {
	for _, name := range []string{"bars", "dial", "arc"} {
		t.Run(name, func(t *testing.T) {
			for _, sk := range []theme.Skin{theme.SkinLiquid, theme.SkinLens} {
				for _, frameless := range []bool{false, true} {
					render := func(mode string, prefs ui.Preferences) []byte {
						tt := ui.NewTester(func() {
							if name == "bars" {
								opts := []barchart.Option{barchart.Skin(sk), barchart.Frameless(frameless), barchart.Animated(false)}
								if mode != "" {
									opts = append(opts, barchart.GlassBars(mode == "glass"))
								}
								barchart.New([]barchart.Series{{Name: "A", Values: []float64{1, 2, 3}}}, opts...)
								return
							}
							opts := []gauge.Option{gauge.Skin(sk), gauge.Frameless(frameless), gauge.Animated(false), gauge.Needle(true)}
							if name == "arc" {
								opts = append(opts, gauge.Arc)
							}
							if mode != "" {
								opts = append(opts, gauge.GlassDetails(mode == "glass"))
							}
							gauge.New(ui.NewSignal(42.), 0, 100, opts...)
						}, 320, 295)
						defer tt.Close()
						tt.SetScale(1)
						tt.SetPreferences(prefs)
						tt.Advance(time.Second)
						return tt.Image().Pix
					}
					prefs := ui.Preferences{ReduceMotion: true}
					base, flat, glass := render("", prefs), render("flat", prefs), render("glass", prefs)
					want := flat
					if name == "bars" && frameless {
						want = glass
					}
					if !bytes.Equal(base, want) || bytes.Equal(flat, glass) {
						t.Errorf("invalid default or ineffective opt-in: %v frameless=%t", sk, frameless)
					}
					for _, pr := range []ui.Preferences{{HighContrast: true}, {ReduceTransparency: true}} {
						if !bytes.Equal(render("flat", pr), render("glass", pr)) {
							t.Errorf("extra glass under %+v, %v frameless=%t", pr, sk, frameless)
						}
					}
				}
			}
		})
	}
}
