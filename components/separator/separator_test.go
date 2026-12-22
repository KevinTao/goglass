package separator_test

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/separator"
)

func TestHorizontalLabeledAndVertical(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(12)).Children(func() {
			separator.New()
			separator.New(separator.Label("OR"))
			ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
				ui.Text("Left")
				separator.New(separator.Vertical(true), separator.Length(20))
				ui.Text("Right")
			})
		})
	}, 320, 140)
	if !tt.HasText("OR") || tt.Image() == nil {
		t.Fatalf("separator failed: texts=%v", tt.Texts())
	}
}

func TestSeparatorLightEffects(t *testing.T) {
	effects := []separator.LightEffect{
		separator.LightNone,
		separator.LightGlow,
		separator.LightSweep,
		separator.LightPointer,
		separator.LightIridescent,
		separator.LightSpecular,
	}
	for _, eff := range effects {
		t.Run(eff.String(), func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(14)).Children(func() {
					separator.New(eff, separator.LightColor(sty.Oklch(0.72, 0.16, 210)), separator.LightIntensity(1.1))
					separator.New(separator.Label(eff.String()), separator.Light(eff), separator.Animated(true))
					ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
						ui.Text("A")
						separator.New(separator.Vertical(true), separator.Length(24), separator.Light(eff))
						ui.Text("B")
					})
				})
			}, 320, 160)
			if eff == separator.LightPointer {
				tt.MoveTo(ui.Point{X: 120, Y: 21})
			}
			tt.Frame()
			if !tt.HasText(eff.String()) || tt.Image() == nil {
				t.Fatalf("separator with light %s drew nothing", eff)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
			tt.Frame()
		})
	}
}
