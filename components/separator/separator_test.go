package separator_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/separator"
)

func TestHorizontalLabeledAndVertical(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
			separator.New(c)
			separator.New(c, separator.Label("OR"))
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Left")
				separator.New(c, separator.Vertical(true), separator.Length(20))
				ui.Text(c, "Right")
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
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Gap(14).Children(func() {
					separator.New(c, eff, separator.LightColor(ui.Oklch(0.72, 0.16, 210)), separator.LightIntensity(1.1))
					separator.New(c, separator.Label(eff.String()), separator.Light(eff), separator.Animated(true))
					ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
						ui.Text(c, "A")
						separator.New(c, separator.Vertical(true), separator.Length(24), separator.Light(eff))
						ui.Text(c, "B")
					})
				})
			}, 320, 160)
			if eff == separator.LightPointer {
				tt.Move(120, 21)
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
