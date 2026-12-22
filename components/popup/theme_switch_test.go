package popup_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/theme"
)

func TestOpenPopupHeadingFollowsTheme(t *testing.T) {
	for name, opt := range map[string]popup.Option{"Liquid": popup.LiquidMorph(), "Drop": popup.DropMorph(), "iOS": popup.IOSMorph()} {
		t.Run(name, func(t *testing.T) {
			var ctx *ui.Context
			a, b := theme.Light(), theme.Light()
			a.Foreground = s.RGB(255, 0, 0)
			b.Foreground = s.RGB(0, 0, 255)
			tt := ui.NewTester(func() {
				ctx = ui.Current()
				ctx.SetTheme(a.UI())
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(32)).Children(func() {
					btn := button.New("Go", button.Primary, button.Lens(true))
					btn.Style(s.Width(120))
					popup.New(btn, ui.NewSignal(true), func() { ui.Text("Demo") }, opt, popup.Width(230), popup.Title("Heading"), popup.ManualProgress(1.0))
				})
			}, 420, 320)
			defer tt.Close()
			tt.SetScale(1)
			sample := func() (int, int) {
				tt.Advance(time.Second)
				box, ok := tt.Find("Heading")
				if !ok {
					t.Fatal("missing heading")
				}
				img := tt.Image()
				red, blue := 0, 0
				for y := int(box.Y); y < int(box.Y+box.H); y++ {
					for x := int(box.X); x < int(box.X+box.W); x++ {
						c := img.RGBAAt(x, y)
						if int(c.R)-int(c.B) > 140 {
							red++
						}
						if int(c.B)-int(c.R) > 140 {
							blue++
						}
					}
				}

				return red, blue
			}
			before, _ := sample()
			if before < 5 {
				t.Fatalf("expected a red title, got %d red pixels", before)
			}
			ctx.SetTheme(b.UI())
			_, after := sample()
			if after < 5 {
				t.Fatalf("expected a blue title after theme change, got %d blue pixels", after)
			}
		})
	}
}

func TestIOSAnchorTracksThemeAtFixedProgress(t *testing.T) {
	var ctx *ui.Context
	a, b := theme.Light(), theme.Dark()
	a.ControlRadius = 3
	b.ControlRadius = 6
	var rad float32
	var tint s.Color

	tt := ui.NewTester(func() {
		ctx = ui.Current()
		ctx.SetTheme(a.UI())
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			btn := button.New("Go", button.Primary, button.Lens(true))
			getRadius, getTint := btn.TrackCornerRadius(), btn.TrackSurfaceTint()
			popup.NewAnchor(popup.Anchor{
				Element: btn.Element,
				CornerRadiusFunc: func() float32 {
					rad = getRadius()
					return rad
				},
				SurfaceTintFunc: func() s.Color {
					tint = getTint()
					return tint
				},
				SurfaceTint: a.Primary,
			}, ui.NewSignal(true), func() { ui.Text("Content") }, popup.IOSMorph(), popup.ManualProgress(0.45))
		})
	}, 420, 320)
	defer tt.Close()
	tt.Advance(time.Second)
	ctx.SetTheme(b.UI())
	tt.Advance(time.Second)
	if rad != b.ControlRadius || tint != b.Primary {
		t.Fatalf("anchor got radius %v and tint %v, want %v and %v", rad, tint, b.ControlRadius, b.Primary)
	}
}
